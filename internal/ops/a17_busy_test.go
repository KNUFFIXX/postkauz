package ops

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// busyWriter liefert für die ersten fail Einträge ein echtes SQLITE_BUSY,
// danach schreibt er wirklich.
type busyWriter struct {
	audit.IDWriter
	busy  error
	fail  int
	tries int
}

func (w *busyWriter) AppendID(ctx context.Context, ev audit.Event) (int64, error) {
	w.tries++
	if w.tries <= w.fail {
		return 0, w.busy
	}
	return w.IDWriter.AppendID(ctx, ev)
}

// realBusy erzeugt SQLITE_BUSY aus einer fremden Schreibsperre.
func realBusy(t *testing.T) error {
	t.Helper()
	st := a17Store(t, store.Options{BusyTimeout: 20 * time.Millisecond})
	defer a17Lock(t, st.Path())()
	err := st.AuditWriter().Append(context.Background(), audit.Event{TS: time.Now(), ActorType: audit.ActorSystem, KeyID: "system",
		Operation: "a17.busy", Result: audit.ResultOK})
	if !store.IsBusy(err) {
		t.Fatalf("no BUSY from a foreign lock: %v", err)
	}
	return err
}

// Teil 3 (a), (b): R0 versucht den Start-Eintrag genau einmal erneut, ab R1
// gar nicht; ohne Start-Eintrag läuft kein Handler.
func TestA17StartEntryBusy(t *testing.T) {
	busy := realBusy(t)
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name  string
		risk  policy.Risk
		fail  int
		ctx   context.Context
		tries int // Einträge versucht (Start, ggf. erneut, Abschluss)
		ok    bool
	}{
		{"R0 busy once", policy.R0, 1, context.Background(), 3, true},
		{"R0 busy twice", policy.R0, 2, context.Background(), 2, false},
		{"R0 canceled", policy.R0, 1, canceled, 1, false},
		{"R2 busy once", policy.R2, 1, context.Background(), 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := a17Store(t, store.Options{})
			ran := 0
			reg := NewRegistry()
			if err := reg.Register(a17Op("a17.run", tc.risk, func(context.Context, Call) (any, error) {
				ran++
				return map[string]any{}, nil
			})); err != nil {
				t.Fatal(err)
			}
			w := &busyWriter{IDWriter: st.AuditWriter().(audit.IDWriter), busy: busy, fail: tc.fail}
			x := &Executor{Registry: reg, Audit: w}
			_, err := x.Execute(tc.ctx, Request{Key: policy.Key{ID: "cli", Human: true, Scopes: []policy.Scope{policy.ScopeMailRead}},
				Actor: audit.ActorHuman, Operation: "a17.run"})
			if w.tries != tc.tries {
				t.Errorf("%d audit writes tried, want %d", w.tries, tc.tries)
			}
			if tc.ok {
				if err != nil || ran != 1 {
					t.Fatalf("ran %d, %v", ran, err)
				}
				for _, r := range []string{"started", "ok"} {
					if n, err := st.QueryIntForTest(`SELECT count(*) FROM audit_events WHERE operation = 'a17.run' AND result = ?`, r); err != nil || n != 1 {
						t.Errorf("%s entries = %d (%v), want 1", r, n, err)
					}
				}
				return
			}
			var be *BusyError
			if ran != 0 || !errors.As(err, &be) || !be.NothingDone || !store.IsBusy(err) {
				t.Fatalf("ran %d, error %#v; want no handler and BusyError{NothingDone: true}", ran, err)
			}
		})
	}
}

// Scheitert der Handler an BUSY, ist nur bei R0 sicher nichts getan. Auch
// eine Ablehnung, deren Eintrag scheitert, ist busy.
func TestA17HandlerAndDenialBusy(t *testing.T) {
	busy := realBusy(t)
	human := policy.Key{ID: "cli", Human: true, Scopes: []policy.Scope{policy.ScopeMailRead}}
	for risk, nothing := range map[policy.Risk]bool{policy.R0: true, policy.R1: false, policy.R2: false} {
		st := a17Store(t, store.Options{})
		reg := NewRegistry()
		if err := reg.Register(a17Op("a17.run", risk, func(context.Context, Call) (any, error) {
			return nil, fmt.Errorf("store: write: %w", busy)
		})); err != nil {
			t.Fatal(err)
		}
		x := &Executor{Registry: reg, Audit: st.AuditWriter()}
		_, err := x.Execute(context.Background(), Request{Key: human, Actor: audit.ActorHuman, Operation: "a17.run"})
		var be *BusyError
		if !errors.As(err, &be) || be.NothingDone != nothing {
			t.Errorf("%v: %#v, want NothingDone %v", risk, err, nothing)
		}
		x.Audit = &busyWriter{IDWriter: st.AuditWriter().(audit.IDWriter), busy: busy, fail: 1}
		_, err = x.Execute(context.Background(), Request{Key: policy.Key{ID: "key:x"}, Actor: audit.ActorAgent, Operation: "a17.run"})
		if be = nil; !errors.As(err, &be) || !be.NothingDone || errors.Is(err, ErrDenied) {
			t.Errorf("denial without an entry: %#v, want busy", err)
		}
	}
}

func TestA17ErrorKindsNamesBusy(t *testing.T) {
	if k := ErrorKinds(fmt.Errorf("x: %w", realBusy(t))); !strings.HasSuffix(k, " > busy") {
		t.Fatalf("kinds = %q", k)
	}
	if k := ErrorKinds(errors.New("busy")); strings.Contains(k, "busy") {
		t.Fatalf("kinds = %q, taken from the text", k)
	}
}
