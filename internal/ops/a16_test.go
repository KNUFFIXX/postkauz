package ops

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/search"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// a16Mirror ist der Spiegel aus A10, dazu im Entwürfe-Ordner eine Vorlage
// (template) und ein Entwurf ohne Empfänger (empty). Im Vermerk stehen
// template, gdraft (mit Empfänger) und inbox (kein Entwürfe-Ordner).
func newA16Mirror(t *testing.T) *a10Mirror {
	t.Helper()
	m := newA10Mirror(t)
	ctx := context.Background()
	boxes, err := m.st.Mailboxes(ctx, m.acct)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(boxes, func(b store.Mailbox) bool { return b.Role == "drafts" })
	for n, name := range []string{"template", "empty"} {
		uid := uint32(100 + n)
		at := time.Now().Add(-time.Duration(20+n) * time.Hour)
		if _, err := m.st.ApplyBatch(ctx, store.MirrorBatch{AccountID: m.acct, MailboxID: boxes[i].ID,
			State: &store.MailboxState{UIDValidity: 1, UIDNext: uid + 1, Phase: store.PhaseReady},
			New: []store.NewMessage{{Link: store.LinkFlags{UID: uid, Seen: true}, MessageID: name + "@example.org", Subject: "Probe " + name,
				From: "Tester <tester@example.invalid>", Size: int64(200 + n), TextPlain: "Text " + name, TextUnquoted: "Text " + name,
				CleanVersion: 1, Links: json.RawMessage("[]"), DateHeader: at, InternalDate: at}}}); err != nil {
			t.Fatal(err)
		}
		ids, _ := m.st.MessageIDsByHeader(ctx, m.acct, name+"@example.org")
		m.ids[name] = ids[0]
	}
	if _, err := m.st.IndexBatch(ctx, 0, 100, search.NewStemmer().Build); err != nil { // für die Fälle mit Suchwort
		t.Fatal(err)
	}
	m.note(t, time.Now())
	return m
}

func (m *a10Mirror) note(t *testing.T, at time.Time) {
	t.Helper()
	if err := m.st.FinishTemplates(context.Background(), m.acct,
		store.TemplateOutcome{IDs: []int64{m.ids["template"], m.ids["gdraft"], m.ids["inbox"]}, Hits: 3}, at, func(int) audit.Event {
			return audit.Event{TS: at, ActorType: audit.ActorSystem, Operation: "templates.refresh", Result: audit.ResultOK}
		}); err != nil {
		t.Fatal(err)
	}
}

func (m *a10Mirror) names(t *testing.T, q string) (names []string, templates []string) {
	t.Helper()
	o := m.search(t, map[string]any{"query": q, "limit": 50})
	for _, h := range o.Hits {
		for name, id := range m.ids {
			if id == h.ID {
				names = append(names, name)
				if h.Template {
					templates = append(templates, name)
				}
			}
		}
	}
	slices.Sort(names)
	if o.Total != len(names) {
		t.Fatalf("%s: total %d, %d hits", q, o.Total, len(names))
	}
	return names, templates
}

func TestA16SearchTemplates(t *testing.T) {
	m := newA16Mirror(t)
	all := []string{"empty", "gdraft", "gone", "inbox", "scheduled", "sent", "template"}
	without := func(x ...string) []string {
		return slices.DeleteFunc(slices.Clone(all), func(s string) bool { return slices.Contains(x, s) })
	}
	check := func(when string, cases map[string][]string) {
		t.Helper()
		for q, want := range cases {
			got, marked := m.names(t, q)
			if !slices.Equal(got, want) {
				t.Errorf("%s: %s = %v, want %v", when, q, got, want)
			}
			if known := when == "known" && slices.Contains(want, "template"); known != slices.Equal(marked, []string{"template"}) || (!known && len(marked) > 0) {
				t.Errorf("%s: %s: marked %v", when, q, marked)
			}
		}
	}
	check("known", map[string][]string{
		"is:template":               {"template"},
		"-is:template":              without("template"),
		"is:draft":                  {"empty", "gdraft"},
		"-is:draft":                 without("empty", "gdraft"),
		"in:drafts":                 {"empty", "gdraft", "template"},
		"in:drafts -is:template":    {"empty", "gdraft"},
		"Probe is:template":         {"template"},
		"Probe is:draft":            {"empty", "gdraft"},
		"Probe -is:draft in:drafts": {"template"},
	})
	// Stand älter als 48 h: nichts gilt mehr als Vorlage.
	m.note(t, time.Now().Add(-store.TemplateMaxAge-time.Minute))
	check("stale", map[string][]string{
		"is:template": nil,
		"is:draft":    {"empty", "gdraft", "template"},
		"in:drafts":   {"empty", "gdraft", "template"},
	})
}

func TestA16TemplateFlagInOutputs(t *testing.T) {
	m := newA16Mirror(t)
	for name, want := range map[string]bool{"template": true, "empty": false, "gdraft": false, "inbox": false} {
		g, err := m.run("messages.get", map[string]any{"id": m.ids[name]}, "", false)
		if err != nil {
			t.Fatal(err)
		}
		th, err := m.run("threads.get", map[string]any{"message": m.ids[name]}, "", false)
		if err != nil {
			t.Fatal(err)
		}
		mo := g.(MessageOutput)
		i := slices.IndexFunc(th.(ThreadOutput).Messages, func(x ThreadMessageOutput) bool { return x.ID == m.ids[name] })
		tm := th.(ThreadOutput).Messages[i]
		if mo.Template != want || tm.Template != want {
			t.Errorf("%s: get %v, thread %v", name, mo.Template, tm.Template)
		}
		for _, o := range []any{mo, tm} { // sonst weggelassen
			if b, _ := json.Marshal(o); strings.Contains(string(b), `"template"`) != want {
				t.Errorf("%s: %s", name, b)
			}
		}
	}
	_, err := m.run("messages.search", map[string]any{"query": "is:vorlage"}, "", false)
	var ie *InputError
	if !errors.As(err, &ie) || !strings.Contains(ie.Error(), "is:template") {
		t.Fatalf("is:vorlage = %v", err)
	}
}
