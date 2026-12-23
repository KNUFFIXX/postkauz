package mailsync

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/gmailtest"
	"github.com/KNUFFIXX/postkauz/internal/imapx"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/provider"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A16: Abfrage der Gmail-Vorlagen im Sync-Prozess. Der Spiegel kommt vom
// IMAP-Server im Prozess, die Abfrage geht über TLS an die Attrappe
// (internal/gmailtest).

const (
	a16All = "[Gmail]/Alle Nachrichten"
	// a16Password bräche eine Zeile auf, wenn es roh hineingeriete.
	a16Password = `Pw "7731" \x ü`
)

type a16Env struct {
	*pushEnv
	gmail *gmailtest.Server
	log   *syncBuffer
}

// newA16: Gmail-Konto mit Entwürfe-Ordner und „Alle Nachrichten".
func newA16(t *testing.T) *a16Env {
	t.Helper()
	e := &a16Env{pushEnv: newPushEnv(t, "Drafts", a16All), gmail: gmailtest.New(t), log: &syncBuffer{}}
	e.runner.Log = slog.New(slog.NewJSONHandler(e.log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	e.sql(t, `UPDATE accounts SET host = '%s', port = %d, tls = 'tls', capabilities = '{"GmailExtensions":true}'`, e.gmail.Host, e.gmail.Port)
	return e
}

func (e *a16Env) sql(t *testing.T, q string, args ...any) {
	t.Helper()
	if err := e.st.ExecForTest(fmt.Sprintf(q, args...)); err != nil {
		t.Fatal(err)
	}
}

func a16Mail(id, header string) []byte {
	return []byte("Message-ID: <" + id + "@example.org>\r\nFrom: Demo <demo@example.org>\r\n" + header +
		"Subject: Vorlage " + id + "\r\nDate: Mon, 30 Nov 2026 08:00:00 +0100\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n\r\nText " + id + "\r\n")
}

// put legt eine Mail in beide Ordner und liefert ihre UID in „Alle".
func (e *a16Env) put(t *testing.T, id, header string) uint32 {
	t.Helper()
	e.appendRaw(t, "Drafts", a16Mail(id, header))
	return uint32(e.appendRaw(t, a16All, a16Mail(id, header)))
}

func (e *a16Env) names(t *testing.T, uids ...uint32) {
	t.Helper()
	v := uint32(e.count(t, `SELECT COALESCE(max(uidvalidity), 0) FROM mailboxes WHERE path = ?`, a16All))
	e.gmail.Set(func(s *gmailtest.State) { s.UIDValidity, s.UIDs = v, uids })
}

func (e *a16Env) run(t *testing.T, o ops.SyncOptions) ops.SyncOutput {
	t.Helper()
	out, err := e.runner.Sync(context.Background(), e.account(t), provider.PasswordCredential(a16Password), o, nil)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (e *a16Env) state(t *testing.T) store.TemplateState {
	t.Helper()
	st, _, err := e.st.TemplateState(context.Background(), e.acct)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func (e *a16Env) id(t *testing.T, id string) int64 {
	t.Helper()
	return int64(e.count(t, `SELECT id FROM messages WHERE message_id_header = ?`, id+"@example.org"))
}

// current: Welche Nachrichten gelten zum Zeitpunkt now als Vorlage?
func (e *a16Env) current(t *testing.T, now time.Time) []int64 {
	t.Helper()
	var all []int64
	for i := range int64(50) {
		all = append(all, i+1)
	}
	m, err := e.st.TemplatesAmong(context.Background(), all, now)
	if err != nil {
		t.Fatal(err)
	}
	out := []int64{}
	for id := range m {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// events: „Ergebnis/Grund/Zahl" der Systemereignisse.
func (e *a16Env) events(t *testing.T) []string {
	t.Helper()
	all, err := e.st.AuditEvents(context.Background(), 0, 1000)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, ev := range all {
		if ev.Operation != OpTemplatesRefresh {
			continue
		}
		var p struct {
			Account   string
			Templates int
		}
		if err := json.Unmarshal(ev.ParamsRedacted, &p); err != nil || p.Account != "demo" || ev.ActorType != audit.ActorSystem {
			t.Fatalf("event = %+v %s", ev, ev.ParamsRedacted)
		}
		if strings.Contains(string(ev.ParamsRedacted), "Vorlage") {
			t.Fatalf("subject in audit: %s", ev.ParamsRedacted)
		}
		out = append(out, fmt.Sprintf("%s/%s/%d", ev.Result, ev.Reason, p.Templates))
	}
	return out
}

func (e *a16Env) wantEvents(t *testing.T, want ...string) {
	t.Helper()
	if got := e.events(t); !slices.Equal(got, want) {
		t.Fatalf("audit = %q, want %q", got, want)
	}
}

func TestA16SyncFindsTemplates(t *testing.T) {
	e := newA16(t)
	a, b := e.put(t, "v1", ""), e.put(t, "v2", "")
	to := e.put(t, "to", "To: b@example.org\r\n")
	cc := e.put(t, "cc", "Cc: b@example.org\r\n")
	bcc := e.put(t, "bcc", "Bcc: b@example.org\r\n")
	e.put(t, "draft", "")
	e.appendRaw(t, "INBOX", a16Mail("inbox", ""))
	in := uint32(e.appendRaw(t, a16All, a16Mail("inbox", "")))
	e.run(t, ops.SyncOptions{Mailboxes: []string{"INBOX", "Drafts", a16All}}) // nur einige Ordner: keine Abfrage
	if n := e.gmail.Connections(); n != 0 {
		t.Fatalf("%d connections after sync --mailbox", n)
	}
	e.names(t, a, b, to, cc, bcc, in, 9999)
	e.run(t, ops.SyncOptions{DryRun: true})
	if n := e.gmail.Connections(); n != 0 {
		t.Fatalf("%d connections after a dry run", n)
	}
	before := time.Now()
	e.run(t, ops.SyncOptions{})
	v1, v2 := e.id(t, "v1"), e.id(t, "v2")
	st := e.state(t)
	// „inbox" steht im Vermerk (keine Empfänger), gilt aber nicht: Sie liegt
	// in keinem Entwürfe-Ordner.
	if want := []int64{v1, v2, e.id(t, "inbox")}; !slices.Equal(st.IDs, sorted(want)) || st.Hits != 7 || st.Result != store.TemplateResultOK {
		t.Fatalf("state = %+v, want ids %v", st, want)
	}
	if st.LastAttempt < before.UnixMilli() || st.LastSuccess < st.LastAttempt {
		t.Fatalf("times = %+v", st)
	}
	if got := e.current(t, time.Now()); !slices.Equal(got, sorted([]int64{v1, v2})) {
		t.Fatalf("current = %v", got)
	}
	want := []string{"CAPABILITY", "AUTHENTICATE PLAIN <credentials>", `EXAMINE "[Gmail]/Alle Nachrichten"`, `UID SEARCH X-GM-RAW "label:^cr"`, "LOGOUT"}
	if got := e.gmail.Commands(); !slices.Equal(got, want) {
		t.Fatalf("commands = %q", got)
	}
	if u, p := e.gmail.Login(); u != testUser || p != a16Password {
		t.Fatalf("login = %q %q", u, p)
	}
	// Ohne --watch jedes Mal; gleiche Menge, kein zweites Ereignis.
	e.run(t, ops.SyncOptions{})
	if n := e.gmail.Connections(); n != 2 {
		t.Fatalf("%d connections", n)
	}
	e.wantEvents(t, "ok//3")
}

func sorted(x []int64) []int64 { return slices.Sorted(slices.Values(x)) }

// Leere Antwort: Das Kennzeichen fällt sofort, der Hinweis bleibt, solange
// die Nachrichten im Entwürfe-Ordner liegen und die Liste leer ist.
func TestA16EmptyAnswer(t *testing.T) {
	e := newA16(t)
	a, b := e.put(t, "v1", ""), e.put(t, "v2", "")
	e.run(t, ops.SyncOptions{Mailboxes: []string{"Drafts", a16All}})
	e.names(t, a, b)
	e.run(t, ops.SyncOptions{})
	ids := sorted([]int64{e.id(t, "v1"), e.id(t, "v2")})
	e.names(t)
	left := func(want int) {
		t.Helper()
		s, err := e.st.TemplateStatusOf(context.Background(), e.acct, time.Now())
		if err != nil || s.EmptiedLeft != want {
			t.Fatalf("status = %+v, %v; want %d left", s, err, want)
		}
	}
	for range 2 { // auch die zweite leere Antwort behält den Hinweis
		e.run(t, ops.SyncOptions{})
		if st := e.state(t); len(st.IDs) != 0 || !slices.Equal(st.Emptied, ids) || st.Result != "ok" {
			t.Fatalf("state = %+v", st)
		}
		left(2)
	}
	if got := e.current(t, time.Now()); len(got) != 0 {
		t.Fatalf("current = %v", got)
	}
	// Eine ist weg: Der Hinweis zählt nur noch die andere.
	c := imapSession(t, e.addr)
	expunge(t, c, "Drafts", 1)
	e.names(t) // unverändert leer
	e.run(t, ops.SyncOptions{})
	left(1)
	// Wieder gefüllt: Hinweis weg.
	e.names(t, b)
	e.run(t, ops.SyncOptions{})
	if st := e.state(t); len(st.Emptied) != 0 || !slices.Equal(st.IDs, []int64{e.id(t, "v2")}) {
		t.Fatalf("state = %+v", st)
	}
	left(0)
	e.wantEvents(t, "ok//2", "ok//0", "ok//1")
}

// Fehler: der alte Stand gilt 48 Stunden, dann nichts mehr; Sync und Konto
// bleiben ohne Fehler; nur ein neuer Grund kommt ins Audit.
func TestA16FailuresKeepLastState(t *testing.T) {
	const text = "SERVERTEXT-5519"
	e := newA16(t)
	a := e.put(t, "v1", "")
	e.run(t, ops.SyncOptions{Mailboxes: []string{"Drafts", a16All}})
	e.names(t, a)
	e.run(t, ops.SyncOptions{})
	ok := e.state(t)
	want := []string{"ok//1"}
	for _, c := range []struct {
		reason string
		set    func(*gmailtest.State)
	}{
		{"uidvalidity", func(s *gmailtest.State) { s.UIDValidity++; s.UIDs = nil }},
		{"auth", func(s *gmailtest.State) {
			s.Raw = map[string]string{"AUTHENTICATE": "{tag} NO [AUTHENTICATIONFAILED] " + text + "\r\n"}
		}},
		{"rejected", func(s *gmailtest.State) { s.Raw = map[string]string{"UID SEARCH": "{tag} NO " + text + "\r\n"} }},
		{"protocol", func(s *gmailtest.State) {
			s.Raw = map[string]string{"UID SEARCH": "* SEARCH {9}\r\n" + text + "\r\n{tag} OK\r\n"}
		}},
		{"connection", func(s *gmailtest.State) { s.Raw = map[string]string{"UID SEARCH": gmailtest.Drop} }},
		{"skipped_no_gmail_extension", func(s *gmailtest.State) { s.Raw = nil; s.Caps = "IMAP4rev1 AUTH=PLAIN" }},
		{"skipped_no_auth_plain", func(s *gmailtest.State) { s.Caps = "IMAP4rev1 X-GM-EXT-1 AUTH=XOAUTH2" }},
	} {
		e.gmail.Set(c.set)
		for range 2 {
			if out := e.run(t, ops.SyncOptions{}); out.Errors != 0 {
				t.Fatalf("%s: sync reports %d errors", c.reason, out.Errors)
			}
		}
		want = append(want, "error/"+c.reason+"/1")
		st := e.state(t)
		if st.Result != c.reason || !slices.Equal(st.IDs, ok.IDs) || st.LastSuccess != ok.LastSuccess || len(st.Emptied) != 0 || st.LastAttempt <= ok.LastAttempt {
			t.Fatalf("%s: state = %+v", c.reason, st)
		}
	}
	e.wantEvents(t, want...)
	last := time.UnixMilli(ok.LastSuccess)
	if got := e.current(t, last.Add(48*time.Hour)); !slices.Equal(got, ok.IDs) {
		t.Fatalf("after 48 h: %v", got)
	}
	if got := e.current(t, last.Add(48*time.Hour+time.Millisecond)); len(got) != 0 {
		t.Fatalf("after more than 48 h: %v", got)
	}
	if s := e.account(t); s.Status == "error" || s.LastError != "" {
		t.Fatalf("account = %s %q", s.Status, s.LastError)
	}
	if strings.Contains(e.logText(), text) || e.count(t, `SELECT count(*) FROM audit_events WHERE params_redacted LIKE ? OR reason LIKE ?`, "%"+text+"%", "%"+text+"%") != 0 {
		t.Fatalf("server text leaked:\n%s", e.logText())
	}
}

// Auslassungen, die schon ohne Verbindung feststehen (Teil 1 (c)).
func TestA16SkippedWithoutConnection(t *testing.T) {
	for _, c := range []struct{ name, sql, reason string }{
		{"no gmail", `UPDATE accounts SET capabilities = '{"GmailExtensions":false}'`, ""},
		{"starttls", `UPDATE accounts SET tls = 'starttls'`, "skipped_no_implicit_tls"},
		{"plain", `UPDATE accounts SET tls = 'none'`, "skipped_no_implicit_tls"},
		{"oauth2", `UPDATE accounts SET auth_type = 'oauth2'`, "skipped_oauth2"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newA16(t)
			e.sql(t, "%s", c.sql)
			e.run(t, ops.SyncOptions{})
			if st, found, err := e.st.TemplateState(context.Background(), e.acct); err != nil || st.Result != c.reason || found != (c.reason != "") || st.LastAttempt != 0 {
				t.Fatalf("state = %+v %v %v", st, found, err)
			}
			if n := e.gmail.Connections(); n != 0 {
				t.Fatalf("%d connections", n)
			}
			e.wantEvents(t)
		})
	}
	t.Run("no all mailbox", func(t *testing.T) {
		e := newA16(t)
		if err := e.u.Delete(a16All); err != nil {
			t.Fatal(err)
		}
		e.run(t, ops.SyncOptions{})
		if st := e.state(t); st.Result != "skipped_no_all_mailbox" || e.gmail.Connections() != 0 {
			t.Fatalf("state = %+v, %d connections", st, e.gmail.Connections())
		}
	})
}

// Das Passwort steht weder in Log noch Audit noch Vermerk, auch nicht in der
// Base64-Form der PLAIN-Zeile, wenn der Server sie zurückschickt.
func TestA16PasswordNowhere(t *testing.T) {
	e := newA16(t)
	plain := base64.StdEncoding.EncodeToString([]byte("\x00" + testUser + "\x00" + a16Password))
	for _, raw := range []string{"{tag} NO " + plain + " " + a16Password + "\r\n", "* " + a16Password + "\r\n+ " + plain + "\r\n", plain + "\r\n"} {
		e.gmail.Set(func(s *gmailtest.State) { s.Raw = map[string]string{"AUTHENTICATE": raw} })
		e.run(t, ops.SyncOptions{})
		if st := e.state(t); st.Result != "auth" && st.Result != "protocol" {
			t.Fatalf("state = %+v", st)
		}
	}
	evs, _ := e.st.AuditEvents(context.Background(), 0, 1000)
	all, _ := json.Marshal(evs)
	for _, bad := range []string{a16Password, "7731", plain, plain[:24], strings.TrimRight(base64.StdEncoding.EncodeToString([]byte(a16Password)), "=")} {
		if strings.Contains(e.logText()+string(all), bad) ||
			e.count(t, `SELECT count(*) FROM meta WHERE instr(value, ?) > 0`, bad) != 0 ||
			e.count(t, `SELECT count(*) FROM audit_events WHERE instr(params_redacted || COALESCE(reason, ''), ?) > 0`, bad) != 0 {
			t.Fatalf("password leaked (%q)", bad)
		}
	}
}

// watchA16 startet sync --watch mit kurzem Takt; stop beendet ihn.
func (e *a16Env) watch(t *testing.T) (rounds func(n int), stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan struct{}, 1000)
	done := make(chan error, 1)
	a := e.account(t)
	go func() {
		_, err := e.runner.Sync(ctx, a, provider.PasswordCredential(a16Password), ops.SyncOptions{Watch: true, Interval: 20 * time.Millisecond},
			func(p ops.Progress) {
				if p.Event == "round" {
					ch <- struct{}{}
				}
			})
		done <- err
	}()
	var once sync.Once
	stop = func() {
		once.Do(func() {
			cancel()
			if err := <-done; err != nil {
				t.Errorf("watch ended with %v", err)
			}
		})
	}
	t.Cleanup(stop)
	return func(n int) {
		t.Helper()
		for range n {
			select {
			case <-ch:
			case <-time.After(20 * time.Second):
				t.Fatal("no round")
			}
		}
	}, stop
}

func (e *a16Env) logText() string {
	e.log.mu.Lock()
	defer e.log.mu.Unlock()
	return e.log.b.String()
}

// Dauerbetrieb: höchstens alle 6 Stunden ein Versuch, auch bei Dauerfehler
// und über Neustarts; ein Zeitpunkt in der Zukunft zählt als fällig.
func TestA16WatchInterval(t *testing.T) {
	e := newA16(t)
	e.gmail.Set(func(s *gmailtest.State) { s.Raw = map[string]string{"AUTHENTICATE": "{tag} NO\r\n"} })
	attempt := func(age time.Duration) {
		e.sql(t, `UPDATE meta SET value = json_set(value, '$.last_attempt', %d) WHERE key = 'gmail_templates/%d'`, time.Now().Add(-age).UnixMilli(), e.acct)
	}
	for i, c := range []struct {
		age  time.Duration
		want int
	}{{-1, 1}, {0, 1}, {6*time.Hour - time.Minute, 1}, {6 * time.Hour, 2}, {-24 * time.Hour, 3}} {
		if i > 0 {
			attempt(c.age)
		}
		rounds, stop := e.watch(t)
		waitFor(t, 20*time.Second, func() bool { return e.gmail.Connections() >= c.want })
		rounds(5)
		stop()
		if n := e.gmail.Connections(); n != c.want {
			t.Fatalf("age %s: %d connections, want %d", c.age, n, c.want)
		}
	}
	if st := e.state(t); st.Result != "auth" {
		t.Fatalf("state = %+v", st)
	}
	e.wantEvents(t, "error/auth/0")
}

// Eine hängende Abfrage hält die Läufe nicht auf, läuft nie doppelt und
// endet mit dem Dauerbetrieb, ohne Fehler zu vermerken und ohne Goroutinen
// zurückzulassen.
func TestA16WatchHangingQuery(t *testing.T) {
	e := newA16(t)
	e.gmail.Set(func(s *gmailtest.State) { s.Raw = map[string]string{"UID SEARCH": gmailtest.Hang} })
	checkNoLeaks(t, func() {
		rounds, stop := e.watch(t)
		waitFor(t, 20*time.Second, func() bool { return len(e.gmail.Commands()) == 4 })
		// Selbst wenn der nächste Versuch fällig wäre: nie zwei zugleich.
		e.sql(t, `UPDATE meta SET value = json_set(value, '$.last_attempt', 1) WHERE key = 'gmail_templates/%d'`, e.acct)
		rounds(5)
		start := time.Now()
		stop()
		if d := time.Since(start); d > 5*time.Second {
			t.Fatalf("stop took %s", d)
		}
	})
	if n := e.gmail.Connections(); n != 1 {
		t.Fatalf("%d connections", n)
	}
	if st := e.state(t); st.Result != "" || st.LastSuccess != 0 {
		t.Fatalf("state = %+v", st)
	}
	e.wantEvents(t)
}

// Ein Panic zählt als gescheiterte Abfrage und beendet den Dauerbetrieb nicht.
func TestA16WatchPanic(t *testing.T) {
	e := newA16(t)
	e.runner.queryTemplates = func(context.Context, store.Account, provider.Credential, string) (imapx.GmailTemplates, error) {
		panic("geheim " + a16Password)
	}
	rounds, stop := e.watch(t)
	waitFor(t, 20*time.Second, func() bool { return e.state(t).Result != "" })
	rounds(3)
	stop()
	if st := e.state(t); st.Result != "internal_error" {
		t.Fatalf("state = %+v", st)
	}
	e.wantEvents(t, "error/internal_error/0")
}

// Kann der Versuch nicht vermerkt werden, wird nicht gefragt.
func TestA16NoAttemptNoConnection(t *testing.T) {
	e := newA16(t)
	e.sql(t, `CREATE TRIGGER a16_block BEFORE INSERT ON meta WHEN NEW.key LIKE 'gmail_templates/%%' BEGIN SELECT RAISE(ABORT, 'blocked'); END`)
	e.run(t, ops.SyncOptions{})
	if n := e.gmail.Connections(); n != 0 {
		t.Fatalf("%d connections", n)
	}
	if !strings.Contains(e.logText(), "attempt not noted") {
		t.Fatalf("log:\n%s", e.logText())
	}
}

// Ein übersprungener Ordner macht den Lauf nicht zu einem ganzen Lauf; ein
// Lauf mit Fehler fragt nicht.
func TestA16NotAfterFailedRun(t *testing.T) {
	e := newA16(t)
	e.offline.Store(true)
	if _, err := e.runner.Sync(context.Background(), e.account(t), provider.PasswordCredential(a16Password), ops.SyncOptions{}, nil); !errors.Is(err, provider.ErrConnection) {
		t.Fatalf("err = %v", err)
	}
	if n := e.gmail.Connections(); n != 0 {
		t.Fatalf("%d connections", n)
	}
}

func TestA16NoRecipients(t *testing.T) {
	e := newA16(t)
	for raw, want := range map[string]bool{
		"Subject: x\r\n\r\nTo: im Text\r\n":                  true,
		"To: \r\nCc:\r\nSubject: x\r\n\r\n":                  true,
		"to: a@example.org\r\n\r\n":                          false,
		"BCC: a@example.org\r\n\r\n":                         false,
		"Subject: x\r\nTo:\r\nTo: a@example.org\r\n\r\n":     false,
		"To: undisclosed-recipients:;\r\nSubject: x\r\n\r\n": false,
		"kein Kopf": false,
	} {
		info, err := e.blobs.Put(strings.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if got := noRecipients(e.blobs, info.SHA256); got != want {
			t.Errorf("%q = %v", raw, got)
		}
	}
	if noRecipients(e.blobs, "") || noRecipients(e.blobs, strings.Repeat("a", 64)) {
		t.Error("unreadable blob counts as template")
	}
}
