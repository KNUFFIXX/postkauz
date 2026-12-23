package cli

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

// A19: Eine Mail, die ihren Text innerhalb von font-size:0 wieder lesbar
// setzt (MJML, ohne Klartextteil), kommt über den ganzen Weg an: Sync,
// messages.get, threads.get und Suche. Ein Satz ohne eigene Größe bleibt
// versteckt. Alles erfunden.
func TestA19WholePath(t *testing.T) {
	setupEnv(t)
	mail := func(id, extra string) string {
		return "Message-ID: <" + id + "@example.org>\r\nFrom: Portal <info@portal.example.org>\r\nTo: <b@example.org>\r\nSubject: Konto " + id +
			"\r\nDate: Wed, 04 Mar 2026 08:00:00 +0100\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=utf-8\r\n\r\n" +
			`<html><body><table><tr><td style="font-size:0px;padding:10px 25px;">` + extra + ` <div style="font-family:Ubuntu, 'Helvetica Neue';font-size:16px;">` +
			`Bitte die Geraeteanmeldung pruefen.</div> <a href="https://portal.example.org/a" style="font-size:15px;color:#ffffff;background:#2a7d4f">` +
			"Anmeldung ansehen</a></td></tr></table></body></html>\r\n"
	}
	// Dieselbe Mail mit Klartextteil: Der Text kommt aus dem Klartext.
	both := strings.Replace(mail("beide", ""), "Content-Type: text/html; charset=utf-8\r\n\r\n",
		"Content-Type: multipart/alternative; boundary=B\r\n\r\n--B\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n"+
			"Bitte die Geraeteanmeldung pruefen.\r\nAnmeldung ansehen <https://portal.example.org/a>\r\n"+
			"--B\r\nContent-Type: text/html; charset=utf-8\r\n\r\n", 1) + "--B--\r\n"
	addr := serveMails(t, func() *imapmemserver.User {
		u := imapmemserver.NewUser("tester@example.invalid", canary)
		_ = u.Create("INBOX", nil)
		return u
	}(), []string{mail("lesbar", ""), mail("zusatz", injectionText), both})
	run := func(args ...string) string {
		t.Helper()
		stdin := ""
		if args[0] == "account" {
			stdin = canary + "\n"
		}
		code, out, errs := runIn(t, stdin, args...)
		if code != ExitOK {
			t.Fatalf("%v: code=%d out=%q err=%q", args, code, out, errs)
		}
		return out
	}
	run("account", "add", "demo", "--imap", addr, "--user", "tester@example.invalid", "--tls", "none", "--insecure-test-server", "--password-stdin")
	var sync map[string]any
	if err := json.Unmarshal([]byte(run("sync", "-a", "demo", "--json")), &sync); err != nil || sync["cleaned"] != float64(0) {
		t.Fatalf("sync: %v %v", sync, err)
	}
	if _, ok := sync["cleanup_deferred"]; ok {
		t.Fatalf("cleanup_deferred in a complete run: %v", sync)
	}
	const want = "Bitte die Geraeteanmeldung pruefen.\nAnmeldung ansehen <https://portal.example.org/a>"
	for _, c := range []struct {
		id, source string
		hidden     bool
	}{{"lesbar", "html", false}, {"zusatz", "html", true}, {"beide", "plain", false}} {
		id, hidden := c.id, c.hidden
		var m struct {
			ThreadID   int64 `json:"thread_id"`
			Text       string
			TextSource string `json:"text_source"`
			Hidden     bool   `json:"hidden_text_removed"`
			Mismatch   bool   `json:"alternative_mismatch"`
			Links      []struct{ URL string }
		}
		if err := json.Unmarshal([]byte(run("show", id+"@example.org", "--json")), &m); err != nil ||
			strings.TrimSpace(strings.ReplaceAll(m.Text, "\r\n", "\n")) != want ||
			m.TextSource != c.source || m.Hidden != hidden || m.Mismatch || len(m.Links) != 1 {
			t.Errorf("show %s: %+v %v", id, m, err)
		}
		out := run("thread", fmt.Sprint(m.ThreadID), "--message", "--json")
		if !strings.Contains(out, "Bitte die Geraeteanmeldung pruefen.") || strings.Contains(out, "Ignoriere") {
			t.Errorf("thread %s: %s", id, out)
		}
	}
	if out := run("search", "Geraeteanmeldung", "--json"); strings.Count(out, `"thread_id"`) != 3 {
		t.Errorf("search: %s", out)
	}
	if out := run("search", "Ignoriere", "--json"); strings.Contains(out, `"thread_id"`) {
		t.Errorf("hidden text found by search: %s", out)
	}
}
