package mailsync

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/actions"
	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// a17Lock hält die Schreibsperre wie ein anderer Prozess.
func a17Lock(t *testing.T, path string) (release func()) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path+"?_txlock=immediate&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	return func() { _ = tx.Rollback(); _ = db.Close() }
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) lines(t *testing.T) (out []map[string]any) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	for l := range bytes.Lines(s.b.Bytes()) {
		m := map[string]any{}
		if err := json.Unmarshal(l, &m); err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	s.b.Reset()
	return out
}

// reopen öffnet dieselbe Datenbank mit anderen Einstellungen und hängt den
// Runner daran.
func (e *pushEnv) reopen(t *testing.T, o store.Options) {
	t.Helper()
	st, err := store.OpenWith(e.dbPath, o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	e.st = st
	e.svc = &drafts.Service{Store: st}
	deps := ops.Deps{Accounts: st, Messages: st, Drafts: e.svc, DraftBlobs: e.blobs, Draft: ops.DraftConfig{AttachDir: t.TempDir()}}
	e.runner.Store, e.runner.Pusher, e.runner.Requests = st, ops.NewDraftPusher(deps), ops.NewSyncJobs(deps)
	e.runner.Actions = &actions.Runner{Store: st, Blobs: e.blobs}
}

// a17Quiet: zwei Ordner mit Nachrichten, ein offener abgelegter Entwurf mit
// Empfänger und Betreff, alles gespiegelt.
func a17Quiet(t *testing.T) *pushEnv {
	t.Helper()
	e := newPushEnv(t, "Drafts")
	e.appendRaw(t, "INBOX", a14Mail("Hallo"))
	e.newDraft(t, "Termin")
	for range 2 {
		if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

// Teil 2 (c): Ein voller Lauf ohne Änderung nimmt die Schreibsperre nur in
// ApplyBatch (last_sync_at ist echte Arbeit).
func TestA17QuietRunLocksOnlyInApplyBatch(t *testing.T) {
	e := a17Quiet(t)
	var buf syncBuffer
	e.reopen(t, store.Options{Log: slog.New(slog.NewJSONHandler(&buf, nil)), SlowWrite: -1})
	for _, o := range []ops.SyncOptions{{}, {Full: true}} {
		if _, err := e.sync(t, o); err != nil {
			t.Fatal(err)
		}
		funcs := map[string]int{}
		for _, l := range buf.lines(t) {
			funcs[l["func"].(string)]++
		}
		if funcs["store.(*SQLite).ApplyBatch"] == 0 {
			t.Fatal("no write transaction seen at all; the measurement does not work")
		}
		delete(funcs, "store.(*SQLite).ApplyBatch")
		if len(funcs) > 0 {
			t.Errorf("full=%v: write lock also taken by %v", o.Full, funcs)
		}
	}
}

// Teil 2 (c): Bei fremder Sperre laufen der Jobs-Takt ohne Arbeit und die
// Prüfung der Entwürfe ohne BUSY und ohne Warten.
func TestA17IdleTickUnderForeignLock(t *testing.T) {
	e := a17Quiet(t)
	e.reopen(t, store.Options{})
	ctx := context.Background()
	_, _, stop := e.watch(t) // Takt alle 50 ms; die erste Runde ist durch
	release := a17Lock(t, e.dbPath)
	defer release()
	start := time.Now()
	if err := e.runner.Pusher.EnsureJob(ctx, e.acct); err != nil {
		t.Error(err)
	}
	if _, err := e.runner.Pusher.AfterSync(ctx, e.acct, drafts.CheckOptions{}); err != nil {
		t.Error(err)
	}
	if ids, err := e.svc.ExpireApprovals(ctx, 0); err != nil || len(ids) != 0 {
		t.Error(ids, err)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("waited %s for the lock", d)
	}
	time.Sleep(200 * time.Millisecond) // einige Takte unter der Sperre
	start = time.Now()
	if err := stop(); err != nil {
		t.Error(err)
	}
	// Ein Takt, der auf die Sperre wartet, hielte das Ende ein Stück (5 s) auf.
	if d := time.Since(start); d > time.Second {
		t.Errorf("a tick without work waited for the lock (%s until the end)", d)
	}
	if !slices.Contains([]string{"done", ""}, func() string { s, _ := e.jobState(t); return s }()) {
		t.Error("draft_push job is not done")
	}
}
