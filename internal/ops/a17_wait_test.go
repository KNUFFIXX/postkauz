package ops

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// a17Store öffnet eine Kopie der Vorlage mit eigenen Wartezeiten.
func a17Store(t *testing.T, o store.Options) *store.SQLite {
	t.Helper()
	openTestStore(t) // füllt die Vorlage
	p := filepath.Join(t.TempDir(), "pk.db")
	if err := os.WriteFile(p, dbTemplate, 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := store.OpenWith(p, o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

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

func a17Op(name string, risk policy.Risk, h Handler) Operation {
	return Operation{Name: name, Scope: policy.ScopeMailRead, Risk: risk, Summary: "test",
		InputSchema: json.RawMessage(`{"type":"object"}`), OutputSchema: json.RawMessage(`{"type":"object"}`), Handler: h}
}

// Teil 1 (g): Start- und Abschluss-Eintrag überstehen im Hintergrund eine
// fremde Sperre über zwei Stücke; je genau ein Eintrag.
func TestA17AuditEntriesOutlastForeignLock(t *testing.T) {
	const piece = 150 * time.Millisecond
	st := a17Store(t, store.Options{BusyTimeout: piece, Wait: 2500 * time.Millisecond})
	reg := NewRegistry()
	if err := reg.Register(a17Op("a17.run", policy.R1, func(context.Context, Call) (any, error) {
		time.AfterFunc(5*piece/2, a17Lock(t, st.Path())) // Sperre für den Abschluss
		return map[string]any{}, nil
	})); err != nil {
		t.Fatal(err)
	}
	x := &Executor{Registry: reg, Audit: st.AuditWriter(), OnAuditError: func(_ string, _ int64, err error) { t.Errorf("end entry: %v", err) }}
	time.AfterFunc(5*piece/2, a17Lock(t, st.Path())) // Sperre für den Start
	if _, err := x.Execute(context.Background(), Request{Key: policy.Key{ID: "cli", Human: true, Scopes: []policy.Scope{policy.ScopeMailRead}},
		Actor: audit.ActorHuman, Operation: "a17.run"}); err != nil {
		t.Fatal(err)
	}
	for _, r := range []string{"started", "ok"} {
		if n, err := st.QueryIntForTest(`SELECT count(*) FROM audit_events WHERE operation = 'a17.run' AND result = ?`, r); err != nil || n != 1 {
			t.Errorf("%s entries = %d (%v), want 1", r, n, err)
		}
	}
}
