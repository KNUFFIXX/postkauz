package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"

	"github.com/KNUFFIXX/postkauz/internal/contacts"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// putContacts legt die Kontaktdatei eines Kontos an (Paare Name, Adresse).
func putContacts(t *testing.T, dataDir, account string, pairs ...string) string {
	t.Helper()
	var b strings.Builder
	for i := 0; i+1 < len(pairs); i += 2 {
		b.WriteString("BEGIN:VCARD\r\nVERSION:3.0\r\nFN:" + pairs[i] + "\r\nEMAIL;TYPE=INTERNET:" + pairs[i+1] + "\r\nEND:VCARD\r\n")
	}
	p := filepath.Join(dataDir, contacts.DirName, account+contacts.Ext)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func okRun(t *testing.T, args ...string) string {
	t.Helper()
	code, out, errs := run(t, args...)
	if code != ExitOK {
		t.Fatalf("%v: exit %d\nstdout: %s\nstderr: %s", args, code, out, errs)
	}
	return out
}

// Textausgabe mit Kontakten (Teil 2 (c)): Name, ganze Adresse, Marke; niemand
// ohne Kontakt kann die Marke nachmachen.
func TestA20ContactMark(t *testing.T) {
	dataDir, _ := setupEnv(t)
	addTestAccount(t, "demo")
	seedA20(t, "demo", a20Senders)
	const long = "lang@example.org"
	longName := strings.Repeat("Annegret ", 6) + "Muster"
	putContacts(t, dataDir, "demo", "Anna Beispiel", "anna@example.org", longName, long)

	search := okRun(t, "search", "after:2025-01-01")
	overview := okRun(t, "mailbox", "overview", "1")
	thread := okRun(t, "thread", "--message", "1", "--strip-quotes")
	for what, out := range map[string]string{"search": search, "overview": overview, "thread": thread} {
		n := strings.Count(out, "[contact]")
		if want := map[string]int{"search": 2, "overview": 2, "thread": 6}[what]; n != want { // thread: Liste, participants, Trennzeile
			t.Errorf("%s: %d marks, want %d\n%s", what, n, want, out)
		}
		for _, want := range []string{"Anna Beispiel <anna@example.org> [contact]", "<" + long + "> [contact]", "Anna (contact) <x@evil.invalid>"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s lacks %q:\n%s", what, want, out)
			}
		}
		if strings.Contains(out, "xX_anna_Xx") {
			t.Errorf("%s shows the sender's own name beside the contact:\n%s", what, out)
		}
	}
	// In Listen auf 40 Zeichen gekürzt, die Adresse nie; im Thread ganz.
	if !strings.Contains(search, "Annegret Annegret Annegret Annegret Ann… <"+long+">") || !strings.Contains(search, "Anna <anna@example.org> (contact) <x@ev…") {
		t.Errorf("search shortens wrongly:\n%s", search)
	}
	if !strings.Contains(thread, "--- 1: Anna Beispiel <anna@example.org> [contact] ---") || !strings.Contains(thread, "--- 4: "+longName+" <"+long+"> [contact] ---") ||
		!strings.Contains(thread, "--- 3: Anna <anna@example.org> (contact) <x@evil.invalid> ---") {
		t.Errorf("thread:\n%s", thread)
	}
	// show: from bleibt, darunter der Kontakt.
	show := okRun(t, "show", "1")
	if !strings.Contains(show, "from:              xX_anna_Xx <anna@example.org>\ncontact:           Anna Beispiel\n") {
		t.Errorf("show:\n%s", show)
	}
	if out := okRun(t, "show", "3"); strings.Contains(out, "contact:  ") {
		t.Errorf("show with a forged sender:\n%s", out)
	}
	if out := okRun(t, "search", "from:beispiel", "--json", "--fields", "id,from_contact"); strings.TrimSpace(out) != `{"from_contact":"Anna Beispiel","id":1,"source":"email","untrusted":true}` {
		t.Errorf("--fields: %s", out)
	}
	if out := okRun(t, "search", "-a", "demo", "from:beispiel", "--explain"); !strings.Contains(out, "contacts: from:beispiel: 1 messages found only by a contact name") {
		t.Errorf("explain:\n%s", out)
	}
}

// Ein zweites Konto ohne Datei: Steht es in derselben Liste, gilt der Schutz
// der Marke auch für seine Absender; allein bleibt alles wie vorher.
func TestA20MarkAcrossAccounts(t *testing.T) {
	dataDir, _ := setupEnv(t)
	addTestAccount(t, "demo")
	addTestAccount(t, "zweites")
	seedA20(t, "demo", []string{"nick <anna@example.org>"})
	seedA20(t, "zweites", []string{"Anna <anna@example.org> [contact]", "Bert [x] <b@example.org>"})
	putContacts(t, dataDir, "demo", "Anna Beispiel", "anna@example.org")
	if out := okRun(t, "search", "after:2025-01-01"); strings.Count(out, "[contact]") != 1 || !strings.Contains(out, "Bert (x) <b@example.org>") {
		t.Errorf("all accounts:\n%s", out)
	}
	if out := okRun(t, "search", "after:2025-01-01", "-a", "zweites"); !strings.Contains(out, "Bert [x] <b@example.org>") {
		t.Errorf("account without a file:\n%s", out)
	}
}

// Kaputte Köpfe durch den ganzen Weg ab dem Sync (Teil 2 (b), (b2)): Keine
// dieser Mails bekommt Annas Kontaktnamen, auch nicht in der Suche.
func TestA20ForgedSendersFromSync(t *testing.T) {
	dataDir, _ := setupEnv(t)
	forged := []string{
		"anna@example.org <x@evil.invalid>",
		"Anna <anna@example.org> <x@evil.invalid>",
		"<anna@example.org> <x@evil.invalid>",
		"\"anna@example.org, M\xfcller\" <x@evil.invalid>",
		"M\xfcller (anna@example.org, x) <x@evil.invalid>",
		"anna@example.org <\"m x\"@evil.invalid>",
		"Anna <anna@example.org> <x@evil.invalid",
		"M\xfcller <x@evil.invalid> (<anna@example.org>)",
		"M\xfcller <\"x anna@example.org\"@evil.invalid>",
		"\"x <anna@example.org> M\xfcller\"@evil.invalid",
		"\"anna@example.org M\xfcller\"@evil.invalid",
		"M\xfcller (a (b), anna@example.org, c) <x@evil.invalid>",
		"\"x <anna@example.org>\"@evil.invalid",
		"M\xfcller <\"x>\"@evil.invalid> <anna@example.org>",
		"M\xfcller <x <anna@example.org>@evil.invalid>",
		"M\xfcller :( <\"x <anna@example.org>\"@evil.invalid>",
		"M\xfcller :( <\"x>\"@evil.invalid> <anna@example.org>",
		"Anna \"x <anna@example.org>\"@evil.invalid",
		"Anna <\"x <anna@example.org>\"@evil.invalid>",
		"\"Anna <anna@example.org>\" <x@evil.invalid>",
		"=?utf-8?q?Anna_=3Canna=40example=2Eorg=3E?= <x@evil.invalid>",
		"\u212aim@example.org",
		"=?utf-8?q?A=3Canna?= <anna@example.org>", // „<“ im Namen: im Zweifel keiner
	}
	real := []string{"anna@example.org", "M\xfcller <anna@example.org>", "=?utf-8?q?A=2C_nna?= <Anna@Example.org>"}
	const pw = "geheim-a20"
	u := imapmemserver.NewUser("tester@example.invalid", pw)
	_ = u.Create("INBOX", nil)
	for i, from := range append(append([]string{}, forged...), real...) {
		raw := "Message-ID: <kopf" + itoa(i) + "@example.org>\r\nFrom: " + from + "\r\nTo: a@example.org; b@example.org\r\n" +
			"Subject: Kopf " + itoa(i) + "\r\nDate: Mon, 05 Jan 2026 10:00:00 +0100\r\n\r\nInhalt\r\n"
		if _, err := u.Append("INBOX", litReader{bytes.NewReader([]byte(raw))}, &imap.AppendOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	srv := imapserver.New(&imapserver.Options{
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return imapmemserver.NewUserSession(u), nil, nil
		},
		Caps: imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapIMAP4rev2: {}}, InsecureAuth: true, Logger: log.New(io.Discard, "", 0)})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	t.Setenv("POSTKAUZ_PASSWORD_DEMO", pw)
	okRun(t, "account", "add", "demo", "--imap", ln.Addr().String(), "--user", "tester@example.invalid", "--tls", "none",
		"--insecure-test-server", "--password-from-env")
	okRun(t, "sync", "-a", "demo")
	putContacts(t, dataDir, "demo", "Annegret Beispiel", "anna@example.org", "Kim Muster", "kim@example.org")

	hits := map[string]ops.SearchHitOutput{}
	for _, line := range strings.Split(strings.TrimSpace(okRun(t, "search", "after:2025-01-01", "--limit", "200", "--json")), "\n") {
		var h ops.SearchHitOutput
		if err := json.Unmarshal([]byte(line), &h); err != nil {
			t.Fatal(err)
		}
		hits[h.Subject] = h
	}
	if len(hits) != len(forged)+len(real) {
		t.Fatalf("%d hits", len(hits))
	}
	for i := range forged {
		if h := hits["Kopf "+itoa(i)]; h.FromContact != "" {
			t.Errorf("%q (stored %q) shown as %q", forged[i], h.From, h.FromContact)
		}
	}
	for i := range real {
		if h := hits["Kopf "+itoa(len(forged)+i)]; h.FromContact != "Annegret Beispiel" {
			t.Errorf("%q (stored %q) shown as %q", real[i], h.From, h.FromContact)
		}
	}
	if out := okRun(t, "search", "from:annegret", "--limit", "200"); !strings.Contains(out, itoa(len(real))+" of "+itoa(len(real))+" results") {
		t.Errorf("search by contact name:\n%s", out)
	}
	// To liest sich wie bisher.
	if out := okRun(t, "show", "1"); !strings.Contains(out, "to:                a@example.org\n") {
		t.Errorf("to:\n%s", out)
	}
}

// TestA20HookHelper ist im Kindprozess der Freigabe-Hook: Er kopiert, was er
// bekommt, damit der Test darin suchen kann.
func TestA20HookHelper(t *testing.T) {
	for i, v := range os.Args {
		if v != "a20copy" || i+2 >= len(os.Args) {
			continue
		}
		for n, src := range os.Args[i+2:] {
			b, err := os.ReadFile(src)
			if err != nil {
				os.Exit(2)
			}
			_ = os.WriteFile(filepath.Join(os.Args[i+1], "hook-"+itoa(n)), b, 0o600)
		}
		os.Exit(0)
	}
}

// Dichtheit (Teil 4): Der Kontaktname steht in den Ausgaben an den Betreiber
// und sonst nirgends: nicht in Datenbank, Log, Entwurf, Hook, Export, Audit
// oder Sicherung.
func TestA20NameStaysPrivate(t *testing.T) {
	if testing.Short() {
		t.Skip("spawns a child process; skipped with -short")
	}
	const canary = "KontaktKanarieXyloquax"
	dataDir, _ := setupEnv(t)
	base := t.TempDir()
	hookDir, auditDir := filepath.Join(base, "hook"), filepath.Join(base, "audit")
	if err := os.MkdirAll(hookDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(base, "config.toml")
	if err := os.WriteFile(cfg, []byte("[audit]\nexport_dir = '"+auditDir+"'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("POSTKAUZ_CONFIG", cfg)
	self, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	writePolicy(t, base, []string{self, "-test.run=^TestA20HookHelper$", "a20copy", hookDir, "{meta_json}", "{body_text}", "{eml}"})
	const pw = "geheim-a20"
	addr := mailServer(t, pw)
	t.Setenv("POSTKAUZ_PASSWORD_DEMO", pw)
	okRun(t, "account", "add", "demo", "--imap", addr, "--user", "tester@example.invalid", "--tls", "none", "--insecure-test-server", "--password-from-env")
	okRun(t, "sync", "-a", "demo")
	own := putContacts(t, dataDir, "demo", canary, "a@example.org")

	for _, args := range [][]string{{"search", "from:" + canary}, {"search", "from:" + canary, "--json"}, {"thread", "--message", "1"}, {"show", "1"},
		{"mailbox", "overview", "1"}} {
		if out := okRun(t, args...); !strings.Contains(out, canary) {
			t.Fatalf("%v: name missing (the test would prove nothing):\n%s", args, out)
		}
	}
	okRun(t, "search", "after:2025-01-01 -from:"+canary, "--explain")
	okRun(t, "identity", "add", "-a", "demo", "--email", "b@example.org", "--name", "Demo")
	body := filepath.Join(base, "antwort.md")
	if err := os.WriteFile(body, []byte("Guten Tag,\n\nja."), 0o600); err != nil {
		t.Fatal(err)
	}
	outputs := map[string]string{
		"reply":    okRun(t, "draft", "reply", "1", "--body-file", body, "--json"),
		"forward":  okRun(t, "draft", "forward", "1", "--to", "kollege@example.net", "--body-file", body),
		"preview":  okRun(t, "draft", "reply", "1", "--body-file", body, "--dry-run"),
		"show":     okRun(t, "draft", "show", "1"),
		"show fwd": okRun(t, "draft", "show", "2", "--json"),
		"request":  okRun(t, "draft", "request", "1", "--json"),
		"request2": okRun(t, "draft", "request", "2"),
		"approval": okRun(t, "approval", "show", "1", "--json"),
	}
	if !strings.Contains(outputs["show"], "Hallo 1") || !strings.Contains(outputs["show fwd"], "Hallo 1") {
		t.Fatalf("no quote:\n%s\n%s", outputs["show"], outputs["show fwd"])
	}
	if _, err := os.Stat(filepath.Join(hookDir, "hook-2")); err != nil {
		t.Fatalf("the hook did not run: %v", err)
	}
	okRun(t, "export", "mbox", "--to", filepath.Join(base, "mbox"), "--account", "demo")
	okRun(t, "export", "eml", "--to", filepath.Join(base, "eml"), "--account", "demo")
	outputs["audit"] = okRun(t, "audit", "--since", "1h", "--limit", "1000", "--json")
	okRun(t, "audit", "export")
	okRun(t, "backup", "create", "--to", filepath.Join(base, "sicherung"))
	outputs["doctor"] = okRun(t, "doctor", "--json") + okRun(t, "doctor")
	if !strings.Contains(outputs["doctor"], "contacts: 1 address with a name, 0 ambiguous, 0 cards skipped") {
		t.Errorf("doctor:\n%s", outputs["doctor"])
	}

	has := func(b []byte) bool {
		for _, f := range canaryForms(canary) {
			if bytes.Contains(b, []byte(f)) {
				return true
			}
		}
		return bytes.Contains(bytes.ToLower(b), []byte(strings.ToLower(canary)))
	}
	for name, out := range outputs {
		if has([]byte(out)) {
			t.Errorf("%s contains the contact name:\n%s", name, out)
		}
	}
	files := 0
	for _, root := range []string{base, dataDir} {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || p == own {
				return err
			}
			files++
			b, err := os.ReadFile(p)
			if err != nil {
				t.Errorf("%s: %v", p, err)
			}
			if has(b) {
				t.Errorf("%s contains the contact name", p)
			}
			if d.Name() == filepath.Base(own) {
				t.Errorf("the contacts file was copied to %s", p)
			}
			return nil
		})
	}
	if files < 10 {
		t.Errorf("only %d files checked", files)
	}
}

// Anhangsperre (Teil 4): attach_dir ist der Datenordner; contacts/ entsteht
// erst später, und der Datenordner liegt hinter einem Symlink.
func TestA20ContactsNeverAttached(t *testing.T) {
	for _, link := range []bool{false, true} {
		setupEnv(t)
		base := t.TempDir()
		data := filepath.Join(base, "daten")
		if link {
			target := filepath.Join(base, "echt")
			if err := os.MkdirAll(target, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, data); err != nil {
				t.Skipf("no symlinks here: %v", err)
			}
		}
		t.Setenv("POSTKAUZ_DATA_DIR", data)
		cfg := filepath.Join(base, "config.toml")
		if err := os.WriteFile(cfg, []byte("[paths]\nattach_dir = '"+data+"'\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("POSTKAUZ_CONFIG", cfg)
		addTestAccount(t, "demo")
		okRun(t, "identity", "add", "-a", "demo", "--email", "probe@example.org")
		draft := func(file string) (int, string) {
			code, _, errs := run(t, "draft", "new", "-a", "demo", "--to", "b@example.org", "--subject", "Probe", "--attach", file, "--dry-run")
			return code, errs
		}
		if err := os.WriteFile(filepath.Join(data, "Brief.pdf"), []byte("Probe"), 0o600); err != nil {
			t.Fatal(err)
		}
		if code, errs := draft("Brief.pdf"); code != ExitOK { // sonst bewiese die Sperre nichts
			t.Fatalf("link %v, harmless file: %d %s", link, code, errs)
		}
		putContacts(t, data, "demo", "Anna Beispiel", "anna@example.org")
		files := []string{"contacts/demo.vcf", filepath.Join(data, "contacts", "demo.vcf")}
		if runtime.GOOS == "windows" {
			files = append(files, "CONTACTS/Demo.VCF")
		}
		for _, f := range files {
			if code, errs := draft(f); code == ExitOK || !strings.Contains(errs, "attach_denied") {
				t.Errorf("link %v, %s: %d %s", link, f, code, errs)
			}
		}
	}
}

// attachments.save (Teil 4): nichts landet in contacts/, wie auch immer
// export_dir liegt.
func TestA20NothingSavedIntoContacts(t *testing.T) {
	for _, c := range []struct {
		name, export, subdir string // export relativ zum Ordner über dem Datenordner
		denied               bool
	}{
		{"export_dir = data dir", "daten", "contacts", true},
		{"other case", "daten", "Contacts", true},
		{"below", "daten", "contacts/neu", true},
		{"export_dir above", "", "daten/contacts", true},
		{"export_dir inside contacts", "daten/contacts", "", true},
		{"export_dir below contacts", "daten/contacts/x", "y", true},
		{"through a symlink", "zeiger", "contacts", true},
		{"other folder", "daten", "contacts-alt", false},
	} {
		for _, exists := range []bool{false, true} {
			setupEnv(t)
			base := t.TempDir()
			data := filepath.Join(base, "daten")
			if c.export == "zeiger" {
				if err := os.Symlink(data, filepath.Join(base, "zeiger")); err != nil {
					continue
				}
			}
			t.Setenv("POSTKAUZ_DATA_DIR", data)
			cfg := filepath.Join(base, "config.toml")
			if err := os.WriteFile(cfg, []byte("[paths]\nexport_dir = '"+filepath.Join(base, filepath.FromSlash(c.export))+"'\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("POSTKAUZ_CONFIG", cfg)
			addTestAccount(t, "demo")
			if exists {
				putContacts(t, data, "demo", "Anna Beispiel", "anna@example.org")
			}
			id := a20VcfAttachment(t)
			for _, dry := range []bool{true, false} {
				args := []string{"attach", "save", id}
				if c.subdir != "" {
					args = append(args, "--subdir", c.subdir)
				}
				if dry {
					args = append(args, "--dry-run")
				}
				code, out, errs := run(t, args...)
				if c.denied != (code == ExitDenied && strings.Contains(errs, "contacts_dir")) || (!c.denied && code != ExitOK) {
					t.Errorf("%s (exists %v, dry %v): %d %s%s", c.name, exists, dry, code, out, errs)
				}
			}
			entries, _ := os.ReadDir(filepath.Join(data, contacts.DirName))
			if want := map[bool]int{true: 1}[exists]; len(entries) != want {
				t.Errorf("%s (exists %v): %d entries in contacts/", c.name, exists, len(entries))
			}
		}
	}
}

// a20VcfAttachment spiegelt eine Mail mit einer fremden zweites.vcf.
func a20VcfAttachment(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	st, bs := openTestData(t)
	acc, err := st.AccountByName(ctx, "demo")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.SyncMailboxes(ctx, acc.ID, []store.MailboxSpec{{Path: "INBOX", Name: "INBOX", Role: "inbox"}}); err != nil {
		t.Fatal(err)
	}
	boxes, _ := st.Mailboxes(ctx, acc.ID)
	msg, _ := bs.Put(strings.NewReader("Subject: x\r\n\r\nx\r\n"))
	att, _ := bs.Put(strings.NewReader("BEGIN:VCARD\r\nFN:Falsch\r\nEMAIL:x@evil.invalid\r\nEND:VCARD\r\n"))
	if _, err := st.ApplyBatch(ctx, store.MirrorBatch{AccountID: acc.ID, MailboxID: boxes[0].ID, New: []store.NewMessage{{
		Link: store.LinkFlags{UID: 1}, MessageID: "vcf@example.org", Size: msg.Size, BlobSHA256: msg.SHA256, BlobSize: msg.Size,
		Attachments: []store.NewAttachment{{PartID: "2", Filename: "zweites.vcf", ContentType: "text/vcard", DeclaredType: "text/vcard",
			Size: att.Size, SHA256: att.SHA256, BlobSize: att.Size}}}}}); err != nil {
		t.Fatal(err)
	}
	atts, err := st.AttachmentsByMessage(ctx, 1)
	if err != nil || len(atts) != 1 {
		t.Fatal(atts, err)
	}
	return itoa(int(atts[0].ID))
}

// doctor (Teil 1 (g)): Zahlen und Warnungen, nie Inhalt.
func TestA20Doctor(t *testing.T) {
	dataDir, _ := setupEnv(t)
	addTestAccount(t, "demo")
	report := func() (DoctorAccount, []string, string) {
		t.Helper()
		_, out, errs := run(t, "doctor", "--json")
		var r DoctorReport
		if err := json.Unmarshal([]byte(out), &r); err != nil {
			t.Fatalf("%v %s", err, errs)
		}
		if strings.Contains(out, "Geheim") || strings.Contains(out, "@example.org") {
			t.Errorf("doctor shows content:\n%s", out)
		}
		return r.Accounts[0], r.Warnings, out
	}
	warned := func(list []string, part string) bool {
		return strings.Contains(strings.Join(list, "\n"), part)
	}
	if a, w, out := report(); a.Contacts != nil || warned(w, "contacts") || strings.Contains(out, `"contacts"`) {
		t.Errorf("without a file: %+v %v", a.Contacts, w)
	}
	p := putContacts(t, dataDir, "demo", "Anna Geheim", "anna@example.org", "Berta Geheim", "b@example.org", "Bert Geheim", "b@example.org")
	a, w, _ := report()
	if a.Contacts == nil || !a.Contacts.Readable || a.Contacts.Addresses != 1 || a.Contacts.Ambiguous != 1 || a.Contacts.SkippedCards != 0 ||
		a.Contacts.ModifiedAt == "" || warned(w, "contacts") {
		t.Errorf("file: %+v %v", a.Contacts, w)
	}
	old := time.Now().Add(-31 * 24 * time.Hour)
	if err := os.Chtimes(p, old, old); err != nil {
		t.Fatal(err)
	}
	if _, w, _ := report(); !warned(w, "account demo: the contacts file is older than 30 days") {
		t.Errorf("old file: %v", w)
	}
	putContacts(t, dataDir, "demmo", "Anna Geheim", "anna@example.org")
	if _, w, _ := report(); !warned(w, "1 file in the contacts folder belongs to no account") {
		t.Errorf("orphan: %v", w)
	}
	if err := os.WriteFile(p, []byte("BEGIN:VCARD\nFN:Anna Geheim\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if a, w, _ := report(); a.Contacts == nil || a.Contacts.Readable || a.Contacts.Error != "incomplete_card" || !warned(w, "cannot be read (incomplete_card)") {
		t.Errorf("broken file: %+v %v", a.Contacts, w)
	}
	if out := okRunAny(t, "doctor"); !strings.Contains(out, "contacts: not readable (incomplete_card)") {
		t.Errorf("doctor text:\n%s", out)
	}
}

// okRunAny liefert die Ausgabe ohne Blick auf den Exit-Code.
func okRunAny(t *testing.T, args ...string) string {
	t.Helper()
	_, out, _ := run(t, args...)
	return out
}
