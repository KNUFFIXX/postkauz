package store

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
)

func a16Event(int) audit.Event {
	return audit.Event{TS: time.Now(), ActorType: audit.ActorSystem, KeyID: "system", Operation: "templates.refresh", Result: audit.ResultOK}
}

// A16 Teil 2 (c): accounts.remove löscht den Vermerk des Kontos, nur seinen.
func TestA16RemoveAccountDropsNote(t *testing.T) {
	ctx := context.Background()
	s := openMem(t)
	var ids []int64
	for _, n := range []string{"eins", "zwei"} {
		id, err := s.CreateAccount(ctx, Account{Name: n, Email: n + "@example.org", Host: "127.0.0.1", Port: 1, TLS: "tls",
			Username: n, AuthType: "password", CredentialRef: "account/" + n})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.NoteTemplateAttempt(ctx, id, time.Now()); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err := s.RemoveAccount(ctx, ids[0], false); err != nil {
		t.Fatal(err)
	}
	if _, found, err := s.TemplateState(ctx, ids[0]); err != nil || found {
		t.Fatalf("note of the removed account: %v %v", found, err)
	}
	if _, found, err := s.TemplateState(ctx, ids[1]); err != nil || !found {
		t.Fatalf("note of the other account: %v %v", found, err)
	}
}

// Ein beschädigter Vermerk stört keine Suche und wird überschrieben.
func TestA16BrokenNote(t *testing.T) {
	ctx := context.Background()
	s := openMem(t)
	for _, v := range []string{`kaputt`, `[]`, `{"ids":"x","last_success":"y"}`, `{"ids":{"a":1},"last_success":9e15}`, `null`} {
		if err := s.ExecForTest(`INSERT INTO meta(key, value) VALUES ('gmail_templates/1', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, v); err != nil {
			t.Fatal(err)
		}
		if m, err := s.TemplatesAmong(ctx, []int64{1, 2}, time.Now()); err != nil || len(m) != 0 {
			t.Fatalf("%s: %v, %v", v, m, err)
		}
		if err := s.FinishTemplates(ctx, 1, TemplateOutcome{}, time.Now(), a16Event); err != nil {
			t.Fatalf("%s: %v", v, err)
		}
		if st, _, err := s.TemplateState(ctx, 1); err != nil || st.Result != TemplateResultOK {
			t.Fatalf("%s: %+v, %v", v, st, err)
		}
	}
}

// Die Felder des Vermerks (Teil 2 (c), docs/datenmodell.md): Listen nie null.
func TestA16NoteFormat(t *testing.T) {
	ctx := context.Background()
	s := openMem(t)
	if err := s.NoteTemplateAttempt(ctx, 7, time.UnixMilli(5)); err != nil {
		t.Fatal(err)
	}
	var v string
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = 'gmail_templates/7'`).Scan(&v); err != nil {
		t.Fatal(err)
	}
	if want := `{"last_attempt":5,"last_success":0,"ids":[],"hits":0,"result":"","emptied":[]}`; v != want || !json.Valid([]byte(v)) {
		t.Fatalf("note = %s", v)
	}
}

// Die Vorlagen-Bedingung geht über den Vermerk, nicht über alle Nachrichten.
func TestA16TemplatePlan(t *testing.T) {
	s := openMem(t)
	rows, err := s.db.QueryContext(context.Background(), `EXPLAIN QUERY PLAN SELECT m.id FROM messages m WHERE m.id = 1 AND NOT `+templateSQL, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var a, b, c int
		var d string
		if err := rows.Scan(&a, &b, &c, &d); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(d + "\n")
	}
	if p := plan.String(); strings.Contains(p, "SCAN m\n") || strings.Contains(p, "SCAN tmeta") || !strings.Contains(p, "SEARCH tmeta") {
		t.Fatalf("plan:\n%s", p)
	}
}
