package mailsync

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"

	"github.com/KNUFFIXX/postkauz/internal/blob"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A19: font-size:0 am Rahmen; alles erfunden.

const (
	a19Text = "Bitte die neue Anmeldung bestätigen."
	a19Link = "https://portal.example.org/anmeldung"
	a19HTML = `<html><body><table width="100%"><tr><td style="font-size:0px;padding:20px 0;"> ` +
		`<div style="font-family:Ubuntu, 'Helvetica Neue', Arial;font-size:16px;line-height:24px;">` + a19Text + `</div> ` +
		`<a href="` + a19Link + `" style="background:#2a7d4f;color:#ffffff;font-size:15px;">Anmeldung öffnen</a></td></tr></table></body></html>`
	a19Plain = a19Text + "\r\nAnmeldung öffnen: " + a19Link
)

func a19HTMLOnly(id string) []byte {
	return []byte("Message-ID: <" + id + "@example.org>\r\nFrom: Portal <info@portal.example.org>\r\nTo: <demo@example.org>\r\n" +
		"Subject: Anmeldung " + id + "\r\nDate: Wed, 04 Nov 2026 08:00:00 +0100\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=utf-8\r\n\r\n" + a19HTML + "\r\n")
}

// Beim Spiegeln: ohne Klartextteil kommt der Text aus dem HTML, als
// multipart/alternative weichen die Teile nicht ab.
func TestA19MirrorMJML(t *testing.T) {
	addr, u := memServer(t, false)
	for _, raw := range [][]byte{a19HTMLOnly("html"), a05Raw("both", a19Plain, a19HTML)} {
		if _, err := u.Append("INBOX", lit(raw), &imap.AppendOptions{Time: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	e := newEnv(t, addr)
	rep, err := e.engine(t, connect(t, addr, 0)).SyncAll(context.Background(), Options{})
	if err != nil || rep.Cleaned != 0 || rep.CleanupDeferred {
		t.Fatalf("sync: cleaned %d, deferred %v, %v", rep.Cleaned, rep.CleanupDeferred, err)
	}
	for id, plain := range map[string]bool{"html": false, "both": true} {
		b := e.a05Body(t, id)
		if !strings.Contains(b.fromHTML, a19Text) || !strings.Contains(b.links, a19Link) || b.hidden || b.mismatch ||
			(b.plain != "") != plain || !strings.Contains(b.snippet, a19Text) || b.version != CleanVersion {
			t.Errorf("%s: %+v", id, b)
		}
	}
}

// Neuaufbereitung (A19 Teil 2, Muster TestA05ReprocessOnlyPlainHTML): Stand 4
// oder 3 mit entferntem Text und Stand 3 mit HTML im Klartext werden neu
// aufbereitet, alle übrigen nur gehoben, ein zweiter Lauf tut nichts. Was
// rc16 nach einem Rückweg mit Stand 4 spiegelt, holt der nächste Lauf nach.
func TestA19ReprocessHiddenText(t *testing.T) {
	addr, u := memServer(t, false)
	for _, id := range []string{"v4-hidden", "v3-hidden", "v4-other", "v3-other", "later"} {
		if _, err := u.Append("INBOX", lit(a19HTMLOnly(id)), &imap.AppendOptions{Time: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := u.Append("INBOX", lit(a05Raw("v3-source", a05HTMLSource, a05HTMLSource)), &imap.AppendOptions{Time: time.Now()}); err != nil {
		t.Fatal(err)
	}
	e := newEnv(t, addr)
	eng := e.engine(t, connect(t, addr, 0))
	ctx := context.Background()
	if _, err := eng.SyncAll(ctx, Options{}); err != nil {
		t.Fatal(err)
	}
	db := e.st.DBForTest()
	set := func(id string, version int, hidden bool, plain string) {
		t.Helper()
		h := 0
		if hidden {
			h = 1
		}
		if _, err := db.Exec(`UPDATE bodies SET clean_version = ?, hidden_text = ?, text_plain = ?, text_from_html = '', text_unquoted = '', links = '[]'
			WHERE message_id = (SELECT id FROM messages WHERE message_id_header = ?)`, version, h, plain, id+"@example.org"); err != nil {
			t.Fatal(err)
		}
	}
	set("v4-hidden", 4, true, "")
	set("v3-hidden", 3, true, "")
	set("v4-other", 4, false, "")
	set("v3-other", 3, false, "")
	set("v3-source", 3, false, "\r\n"+a05HTMLSource)
	rep, err := eng.SyncAll(ctx, Options{})
	if err != nil || rep.Cleaned != 3 || rep.CleanupDeferred {
		t.Fatalf("first run: cleaned %d, deferred %v, %v; want 3", rep.Cleaned, rep.CleanupDeferred, err)
	}
	for _, id := range []string{"v4-hidden", "v3-hidden"} {
		if b := e.a05Body(t, id); !strings.Contains(b.fromHTML, a19Text) || b.hidden || !strings.Contains(b.links, a19Link) {
			t.Errorf("%s not cleaned: %+v", id, b)
		}
	}
	for _, id := range []string{"v4-other", "v3-other"} {
		if b := e.a05Body(t, id); b.fromHTML != "" {
			t.Errorf("%s cleaned, want only raised: %+v", id, b)
		}
	}
	if b := e.a05Body(t, "v3-source"); b.plain != "" || !b.hidden || b.fromHTML == "" {
		t.Errorf("v3-source: %+v", b)
	}
	if n := e.count(t, `SELECT count(*) FROM bodies WHERE clean_version != ?`, CleanVersion); n != 0 {
		t.Fatalf("%d bodies with an old version", n)
	}
	for run, want := range []int{0, 1, 0} {
		if run == 1 {
			set("later", 4, true, "")
		}
		if rep, err := eng.SyncAll(ctx, Options{}); err != nil || rep.Cleaned != want {
			t.Fatalf("run %d: cleaned %d, %v; want %d", run+2, rep.Cleaned, err, want)
		}
	}
}

// BumpCleanVersion hebt in Paketen: mehr als BumpPackage Nachrichten in
// mehreren Transaktionen, nur die des Kontos, nie die mit entferntem Text.
func TestA19BumpInPackages(t *testing.T) {
	addr, _ := memServer(t, false)
	e := newEnv(t, addr)
	ctx := context.Background()
	other, err := e.st.CreateAccount(ctx, store.Account{Name: "zwei", Email: "zwei@example.org", Host: "127.0.0.1", Port: 1, TLS: "none",
		Username: "zwei", AuthType: "password", CredentialRef: "account/zwei", InsecureTestServer: true})
	if err != nil {
		t.Fatal(err)
	}
	const total = 2*store.BumpPackage + 10
	for _, q := range []string{
		`INSERT INTO blobs(sha256, size, created_at) VALUES ('x', 1, 1)`,
		fmt.Sprintf(`WITH RECURSIVE c(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM c WHERE i < %d)
			INSERT INTO messages(id, account_id, blob_sha256, created_at) SELECT i, CASE WHEN i %% 1000 = 7 THEN %d ELSE %d END, 'x', 1 FROM c`, total, other, e.acct),
		`INSERT INTO bodies(message_id, clean_version, hidden_text) SELECT id, 3 + id % 2, id % 1000 = 5 FROM messages`,
	} {
		if err := e.st.ExecForTest(q); err != nil {
			t.Fatal(err)
		}
	}
	hidden := e.count(t, `SELECT count(*) FROM bodies WHERE hidden_text = 1`)
	foreign := e.count(t, `SELECT count(*) FROM messages WHERE account_id = ?`, other)
	// Scheitert die letzte Zeile, bleibt das erste Paket gehoben; ohne
	// Paketgrenze nähme die eine Transaktion alles zurück.
	raised := func() int { return e.count(t, `SELECT count(*) FROM bodies WHERE clean_version = 5`) }
	if err := e.st.ExecForTest(fmt.Sprintf(`CREATE TRIGGER a19_stop BEFORE UPDATE ON bodies WHEN OLD.message_id = %d
		BEGIN SELECT RAISE(ABORT, 'stop'); END`, total)); err != nil {
		t.Fatal(err)
	}
	first, err := e.st.BumpCleanVersion(ctx, e.acct, 3, 5)
	if err == nil || first != store.BumpPackage || raised() != store.BumpPackage {
		t.Fatalf("stopped in the second package: reported %d, raised %d, %v; want %d", first, raised(), err, store.BumpPackage)
	}
	if err := e.st.ExecForTest(`DROP TRIGGER a19_stop`); err != nil {
		t.Fatal(err)
	}
	n, err := e.st.BumpCleanVersion(ctx, e.acct, 3, 5)
	if err != nil || int(first+n) != total-hidden-foreign || raised() != int(first+n) {
		t.Fatalf("raised %d after %d, %d rows, %v; want %d", n, first, raised(), err, total-hidden-foreign)
	}
	if n, err := e.st.BumpCleanVersion(ctx, e.acct, 3, 5); err != nil || n != 0 {
		t.Fatalf("second call: %d, %v", n, err)
	}
}

// Die Ausgabe von sync nennt cleaned immer und cleanup_deferred nach einem
// vorzeitigen Ende (Sperre des Blob-Ordners belegt).
func TestA19SyncOutput(t *testing.T) {
	e := newPushEnv(t)
	bs, err := blob.Open(filepath.Join(e.dir, "blobs"), blob.Options{LockWait: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	e.runner.Blobs = bs
	raw := strings.ReplaceAll("From: a@example.org\nTo: demo@example.org\nSubject: Anhang\nMessage-ID: <att@example.org>\nMIME-Version: 1.0\n"+
		"Content-Type: multipart/mixed; boundary=B\n\n--B\nContent-Type: text/html; charset=utf-8\n\n"+a19HTML+"\n"+
		"--B\nContent-Type: application/pdf\nContent-Disposition: attachment; filename=r.pdf\n\n%PDF-1.4 x\n--B--\n", "\n", "\r\n")
	if _, err := e.u.Append("INBOX", lit([]byte(raw)), &imap.AppendOptions{}); err != nil {
		t.Fatal(err)
	}
	check := func(step string, cleaned int, deferred bool) {
		t.Helper()
		out, err := e.sync(t, ops.SyncOptions{})
		if err != nil || out.Cleaned != cleaned || out.CleanupDeferred != deferred {
			t.Fatalf("%s: cleaned %d, deferred %v, %v; want %d, %v", step, out.Cleaned, out.CleanupDeferred, err, cleaned, deferred)
		}
	}
	check("first sync", 0, false)
	if err := e.st.ExecForTest(`UPDATE bodies SET clean_version = 4, hidden_text = 1`); err != nil {
		t.Fatal(err)
	}
	lock, err := bs.LockForGC(context.Background(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	out, err := e.sync(t, ops.SyncOptions{})
	lock.Release()
	if err != nil || out.Cleaned != 0 || !out.CleanupDeferred {
		t.Fatalf("locked: cleaned %d, deferred %v, %v", out.Cleaned, out.CleanupDeferred, err)
	}
	check("after the lock", 1, false)
	check("last", 0, false)
}

// sync --watch: cleaned summiert sich über die Runden, cleanup_deferred
// zeigt den Stand nach der letzten.
func TestA19AddRound(t *testing.T) {
	var out ops.SyncOutput
	addRound(&out, &ops.SyncOutput{Cleaned: 5, CleanupDeferred: true})
	if out.Cleaned != 5 || !out.CleanupDeferred {
		t.Fatalf("first round: %+v", out)
	}
	addRound(&out, &ops.SyncOutput{Cleaned: 2})
	if out.Cleaned != 7 || out.CleanupDeferred {
		t.Fatalf("second round: %+v", out)
	}
}
