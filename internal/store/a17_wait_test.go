package store

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
)

// A17: Warten auf die Schreibsperre. Alle Zeiten sind klein; ein Stück ist
// piece.
const piece = 150 * time.Millisecond

func openA17(t *testing.T, o Options) *SQLite {
	t.Helper()
	st, err := OpenWith(filepath.Join(t.TempDir(), "pk.db"), o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return st
}

// foreignLock hält die Schreibsperre wie ein anderer Prozess (eigene
// Verbindung, BEGIN IMMEDIATE), bis release läuft.
func foreignLock(t *testing.T, path string) (release func()) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path+"?_txlock=immediate&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	done := false
	release = func() {
		if !done {
			done = true
			_ = tx.Rollback()
			_ = db.Close()
		}
	}
	t.Cleanup(release)
	return release
}

// writes sind die Wege, die der Hintergrund wiederholt.
func writes(st *SQLite) map[string]func(context.Context) error {
	return map[string]func(context.Context) error{
		"transaction": func(ctx context.Context) error {
			return st.DraftTx(ctx, func(x *DraftTx) error {
				_, err := x.tx.ExecContext(ctx, `INSERT INTO meta(key, value) VALUES ('a17/tx', '1')`)
				return err
			})
		},
		"single statement": func(ctx context.Context) error {
			_, err := st.db.ExecContext(ctx, `INSERT INTO meta(key, value) VALUES ('a17/exec', '1')`)
			return err
		},
		"audit entry": func(ctx context.Context) error {
			return st.AuditWriter().Append(ctx, audit.Event{TS: time.Now(), ActorType: audit.ActorSystem, KeyID: "system",
				Operation: "a17.test", Result: audit.ResultOK})
		},
	}
}

func TestA17BackgroundOutlastsTwoPieces(t *testing.T) {
	st := openA17(t, Options{BusyTimeout: piece, Wait: 2500 * time.Millisecond})
	for name, w := range writes(st) {
		t.Run(name, func(t *testing.T) {
			release := foreignLock(t, st.Path())
			time.AfterFunc(2*piece+piece/2, release)
			start := time.Now()
			if err := w(context.Background()); err != nil {
				t.Fatalf("after %s: %v", time.Since(start), err)
			}
			if d := time.Since(start); d < 2*piece {
				t.Fatalf("finished after %s, the lock was held longer", d)
			}
		})
	}
	// Je genau einmal geschrieben.
	for q, want := range map[string]int{`SELECT count(*) FROM meta WHERE key LIKE 'a17/%'`: 2,
		`SELECT count(*) FROM audit_events WHERE operation = 'a17.test'`: 1} {
		if n, err := st.QueryIntForTest(q); err != nil || n != want {
			t.Errorf("%s = %d (%v), want %d", q, n, err, want)
		}
	}
}

func TestA17GivesUpWithBusy(t *testing.T) {
	for _, c := range []struct {
		name     string
		wait     time.Duration
		ctx      context.Context
		min, max time.Duration
	}{
		{"tool: one piece", 0, context.Background(), piece / 2, 2 * piece},
		{"background: whole wait", 3 * piece, context.Background(), 2 * piece, 6 * piece},
		{"background, OnePiece", 10 * piece, OnePiece(context.Background()), piece / 2, 2 * piece},
	} {
		t.Run(c.name, func(t *testing.T) {
			st := openA17(t, Options{BusyTimeout: piece, Wait: c.wait})
			defer foreignLock(t, st.Path())()
			for name, w := range writes(st) {
				start := time.Now()
				err := w(c.ctx)
				d := time.Since(start)
				if !IsBusy(err) {
					t.Errorf("%s: err = %v, want busy", name, err)
				}
				if d < c.min || d > c.max {
					t.Errorf("%s: gave up after %s, want %s to %s", name, d, c.min, c.max)
				}
			}
		})
	}
}

// Abbruch während des Wartens: nach dem laufenden Stück ist Schluss, auch
// hinter Detach.
func TestA17CancelEndsWaiting(t *testing.T) {
	st := openA17(t, Options{BusyTimeout: piece, Wait: 20 * time.Second})
	defer foreignLock(t, st.Path())()
	for name, w := range writes(st) {
		for kind, wrap := range map[string]func(context.Context) context.Context{
			"plain":           func(c context.Context) context.Context { return c },
			"detached":        Detach,
			"detached twice":  func(c context.Context) context.Context { return Detach(Detach(c)) },
			"derived from it": func(c context.Context) context.Context { return context.WithValue(Detach(c), struct{}{}, 1) },
		} {
			ctx, cancel := context.WithCancel(context.Background())
			time.AfterFunc(piece/2, cancel)
			start := time.Now()
			if err := w(wrap(ctx)); err == nil {
				t.Errorf("%s, %s: no error although the lock was held", name, kind)
			}
			if d := time.Since(start); d > 2*piece {
				t.Errorf("%s, %s: ended %s after the start, want at most one piece (%s)", name, kind, d, piece)
			}
			cancel()
		}
	}
}

// Schreiben nach dem Abbruch (B9): läuft bei freier Sperre durch und
// wartet sonst genau ein Stück.
func TestA17DetachedWriteAfterCancel(t *testing.T) {
	st := openA17(t, Options{BusyTimeout: piece, Wait: 20 * time.Second})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	gctx, stop := DetachGrace(ctx, time.Second)
	defer stop()
	if err := st.SetAccountStatus(Detach(ctx), 1, "ok", ""); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	if err := st.SetAccountStatus(gctx, 1, "ok", ""); err != nil {
		t.Fatalf("DetachGrace: %v", err)
	}
	release := foreignLock(t, st.Path())
	start := time.Now()
	err := st.SetAccountStatus(Detach(ctx), 1, "ok", "")
	if d := time.Since(start); !IsBusy(err) || d < piece/2 || d > 2*piece {
		t.Fatalf("held lock: %v after %s, want busy after one piece", err, d)
	}
	time.AfterFunc(piece/3, release)
	if err := st.SetAccountStatus(Detach(ctx), 1, "ok", ""); err != nil {
		t.Fatalf("lock released within the piece: %v", err)
	}
}

func TestA17DetachGraceStartsWithCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	g, stop := DetachGrace(ctx, 100*time.Millisecond)
	defer stop()
	select {
	case <-g.Done():
		t.Fatal("the grace period ran before the cancellation")
	case <-time.After(200 * time.Millisecond):
	}
	cancel()
	if g.Err() != nil {
		t.Fatal("ended together with the parent")
	}
	select {
	case <-g.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("no end after the grace period")
	}
}

// Innerhalb einer Transaktion und beim Commit wird nichts wiederholt.
func TestA17NoRetryInsideTransaction(t *testing.T) {
	st := openA17(t, Options{BusyTimeout: piece, Wait: 20 * time.Second})
	defer foreignLock(t, st.Path())()
	busy := func() error {
		_, err := st.db.DB.Exec(`INSERT INTO meta(key, value) VALUES ('x', '1')`)
		return err
	}
	// Ein BUSY aus fn (nach dem Beginn) kommt unverändert zurück.
	calls := 0
	st2 := openA17(t, Options{BusyTimeout: piece, Wait: 20 * time.Second})
	err := st2.DraftTx(context.Background(), func(*DraftTx) error { calls++; return busy() })
	if !IsBusy(err) || calls != 1 {
		t.Fatalf("err = %v, calls = %d, want busy after one call", err, calls)
	}
}

func TestA17IsBusy(t *testing.T) {
	st := openA17(t, Options{BusyTimeout: time.Millisecond})
	release := foreignLock(t, st.Path())
	err := st.SetAccountStatus(context.Background(), 1, "ok", "")
	release()
	if !IsBusy(err) || !IsBusy(fmt.Errorf("outer: %w", err)) || !IsBusy(errors.Join(errors.New("other"), err)) {
		t.Fatalf("not recognised: %v", err)
	}
	_, other := st.db.ExecContext(context.Background(), `INSERT INTO nowhere VALUES (1)`)
	if other == nil || IsBusy(other) || IsBusy(nil) || IsBusy(errors.New("database is locked (5) (SQLITE_BUSY)")) || IsBusy(ErrDatabaseBusy) {
		t.Fatalf("wrongly recognised as busy (%v)", other)
	}
}

// Teil 4 (c), (d): Langes Halten und langes Warten geben je genau eine
// Zeile mit Funktion und Zeiten, ohne SQL und ohne Werte; kurze Zugriffe
// keine.
func TestA17SlowWriteTransactionLogged(t *testing.T) {
	var buf bytes.Buffer
	st := openA17(t, Options{BusyTimeout: 2 * time.Second, SlowWrite: 200 * time.Millisecond, Log: slog.New(slog.NewJSONHandler(&buf, nil))})
	ctx := context.Background()
	buf.Reset()
	write := func(hold time.Duration) {
		t.Helper()
		if err := st.DraftTx(ctx, func(x *DraftTx) error {
			_, err := x.tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key, value) VALUES ('a17/slow', 'KANARIE')`)
			time.Sleep(hold)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	line := func(what string) (m struct {
		Msg    string `json:"msg"`
		Func   string `json:"func"`
		WaitMS int64  `json:"wait_ms"`
		HoldMS int64  `json:"hold_ms"`
	}) {
		t.Helper()
		if n := bytes.Count(buf.Bytes(), []byte("\n")); n != 1 {
			t.Fatalf("%s: %d lines, want 1: %s", what, n, buf.String())
		}
		if s := buf.String(); strings.Contains(s, "INSERT") || strings.Contains(s, "KANARIE") {
			t.Fatalf("%s: SQL or a value in the log: %s", what, s)
		}
		if err := json.Unmarshal(buf.Bytes(), &m); err != nil || m.Msg != "slow write transaction" {
			t.Fatalf("%s: %s (%v)", what, buf.String(), err)
		}
		buf.Reset()
		return m
	}
	write(0)
	if buf.Len() > 0 {
		t.Fatalf("a short transaction is logged: %s", buf.String())
	}
	write(300 * time.Millisecond)
	if m := line("hold"); m.HoldMS < 300 || m.WaitMS >= 200 || !strings.HasPrefix(m.Func, "store.TestA17SlowWriteTransactionLogged") {
		t.Errorf("hold: %+v", m)
	}
	time.AfterFunc(300*time.Millisecond, foreignLock(t, st.Path()))
	write(0)
	if m := line("wait"); m.WaitMS < 200 || m.HoldMS >= 200 {
		t.Errorf("wait: %+v", m)
	}
	time.AfterFunc(300*time.Millisecond, foreignLock(t, st.Path()))
	if err := st.SetSentBoxMark(ctx, 1, 1, 1); err != nil {
		t.Fatal(err)
	}
	if m := line("single statement"); m.WaitMS < 200 || m.Func != "store.(*SQLite).SetSentBoxMark" {
		t.Errorf("single statement: %+v", m)
	}
}
