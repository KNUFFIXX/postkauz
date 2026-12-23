package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/gmailtest"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

type a16Doctor struct {
	Accounts []struct {
		Name      string                `json:"name"`
		Templates *DoctorGmailTemplates `json:"gmail_templates"`
	} `json:"accounts"`
	Notes []string `json:"notes"`
}

func a16DoctorRun(t *testing.T) (*DoctorGmailTemplates, string, string) {
	t.Helper()
	code, out, errs := run(t, "doctor", "--json")
	if code != ExitOK {
		t.Fatalf("doctor = %d %s", code, errs)
	}
	var rep a16Doctor
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	code, text, errs := run(t, "doctor")
	if code != ExitOK {
		t.Fatalf("doctor = %d %s", code, errs)
	}
	return rep.Accounts[0].Templates, strings.Join(rep.Notes, "\n"), text
}

// A16 Teil 3 (f), Teil 2 (e): doctor nennt je Gmail-Konto den Stand der
// Abfrage; Fehler und Leerwerden sind Hinweise ohne Wirkung auf den Exit-Code.
func TestA16DoctorTemplates(t *testing.T) {
	setupEnv(t)
	addTestAccount(t, "demo")
	ctx := context.Background()
	st, acc := a13Store(t)
	defer st.Close()
	if d, _, text := a16DoctorRun(t); d != nil || strings.Contains(text, "Gmail templates") {
		t.Fatalf("account without Gmail: %+v", d)
	}
	if err := st.ExecForTest(`UPDATE accounts SET capabilities = '{"GmailExtensions":true}' WHERE id = ?`, acc); err != nil {
		t.Fatal(err)
	}
	if d, notes, text := a16DoctorRun(t); d == nil || d.Result != "never" || strings.Contains(notes, "emplates") || !strings.Contains(text, "last result never, last attempt -") {
		t.Fatalf("never asked: %+v, %s", d, notes)
	}
	if _, _, err := st.SyncMailboxes(ctx, acc, []store.MailboxSpec{{Path: "[Gmail]/Entwürfe", Name: "Entwürfe", Role: "drafts"}}); err != nil {
		t.Fatal(err)
	}
	boxes, _ := st.Mailboxes(ctx, acc)
	at := time.Now().Truncate(time.Second)
	if _, err := st.ApplyBatch(ctx, store.MirrorBatch{AccountID: acc, MailboxID: boxes[0].ID,
		State: &store.MailboxState{UIDValidity: 1, UIDNext: 2, Phase: store.PhaseReady},
		New: []store.NewMessage{{Link: store.LinkFlags{UID: 1}, MessageID: "v@example.org", Subject: "Probe-Vorlage", From: "demo@example.org",
			Size: 100, TextPlain: "Text", TextUnquoted: "Text", CleanVersion: 1, Links: json.RawMessage("[]"), DateHeader: at, InternalDate: at}}}); err != nil {
		t.Fatal(err)
	}
	ids, _ := st.MessageIDsByHeader(ctx, acc, "v@example.org")
	finish := func(o store.TemplateOutcome) {
		t.Helper()
		if err := st.NoteTemplateAttempt(ctx, acc, at); err != nil {
			t.Fatal(err)
		}
		if err := st.FinishTemplates(ctx, acc, o, at, func(int) audit.Event {
			return audit.Event{TS: at, ActorType: audit.ActorSystem, Operation: "templates.refresh", Result: audit.ResultOK}
		}); err != nil {
			t.Fatal(err)
		}
	}
	finish(store.TemplateOutcome{IDs: ids, Hits: 2})
	stamp := at.UTC().Format(time.RFC3339)
	d, notes, text := a16DoctorRun(t)
	if d.Result != "ok" || d.ServerHits != 2 || d.Templates != 1 || d.LastAttempt == "" || d.LastSuccess != d.LastAttempt || d.EmptiedLeft != 0 ||
		strings.Contains(notes, "emplates") || !strings.Contains(text, "Gmail templates: 1 (server hits: 2), last result ok") {
		t.Fatalf("ok: %+v (want %s), %s\n%s", d, stamp, notes, text)
	}
	if _, out, _ := run(t, "search", "in:drafts"); !strings.Contains(out, "Probe-Vorlage [template]") || strings.Contains(out, "[draft]") {
		t.Fatalf("search text:\n%s", out)
	}
	if _, out, _ := run(t, "show", "1"); !strings.Contains(out, "yes (Gmail template, not a draft)") {
		t.Fatalf("show text:\n%s", out)
	}
	finish(store.TemplateOutcome{Reason: "auth"})
	if d, notes, _ := a16DoctorRun(t); d.Result != "auth" || d.Templates != 1 || !strings.Contains(notes, "the last query for Gmail templates failed (auth)") {
		t.Fatalf("failed: %+v, %s", d, notes)
	}
	finish(store.TemplateOutcome{Reason: "skipped_no_auth_plain"})
	if d, notes, _ := a16DoctorRun(t); d.Result != "skipped_no_auth_plain" || strings.Contains(notes, "emplates failed") {
		t.Fatalf("skipped: %+v, %s", d, notes)
	}
	finish(store.TemplateOutcome{})
	if d, notes, _ := a16DoctorRun(t); d.Result != "ok" || d.Templates != 0 || d.EmptiedLeft != 1 || !strings.Contains(notes, "1 earlier template is still in the Drafts folder") {
		t.Fatalf("emptied: %+v, %s", d, notes)
	}
}

// A16 Teil 1 (b): Ein MCP-Prozess fragt nie am Server, auch nicht, wenn nach
// Vorlagen gesucht wird.
func TestA16MCPNeverQueries(t *testing.T) {
	setupEnv(t)
	addTestAccount(t, "demo")
	srv := gmailtest.New(t)
	st, acc := a13Store(t)
	if err := st.ExecForTest(`UPDATE accounts SET capabilities = '{"GmailExtensions":true}', host = ?, port = ?, tls = 'tls' WHERE id = ?`,
		srv.Host, srv.Port, acc); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.SyncMailboxes(context.Background(), acc, []store.MailboxSpec{{Path: "[Gmail]/Alle Nachrichten", Name: "Alle", Role: "all"}}); err != nil {
		t.Fatal(err)
	}
	_ = st.Close()
	cs, _ := mcpSession(t, newKey(t, "--name", "leser", "--role", "reader"))
	for _, q := range []string{"is:template", "-is:template", "is:draft", "in:drafts"} {
		if v, res := callTool(t, cs, "mail_search", map[string]any{"query": q}); res.IsError {
			t.Fatalf("%s: %v", q, v)
		}
	}
	if n := srv.Connections(); n != 0 {
		t.Fatalf("%d connections from the MCP process", n)
	}
	st, _ = a13Store(t)
	defer st.Close()
	if _, found, err := st.TemplateState(context.Background(), acc); err != nil || found {
		t.Fatalf("note written: %v %v", found, err)
	}
}
