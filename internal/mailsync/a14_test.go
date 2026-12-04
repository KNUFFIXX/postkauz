package mailsync

import (
	"bytes"
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"

	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/ops"
)

// A14 Teil 3 (b): keine zweite Zeile nach „weg und wieder da“ (Befund B6).

const a14ID = "a14-stern@example.org"

// a14Mail ist eine gewöhnliche Mail (kein Entwurf); body bestimmt die Größe.
func a14Mail(body string) []byte {
	return []byte("Message-ID: <" + a14ID + ">\r\nFrom: Demo <demo@example.org>\r\nTo: <demo@example.org>\r\n" +
		"Subject: Probe Stern\r\nDate: Mon, 30 Nov 2026 08:00:00 +0100\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n\r\n" + body + "\r\n")
}

// a14Rows: Zeilen mit der Message-ID der Probe.
func (e *pushEnv) a14Rows(t *testing.T) int {
	t.Helper()
	return e.count(t, `SELECT count(*) FROM messages WHERE message_id_header = ?`, a14ID)
}

// a14Start: Mail im Posteingang und in „Markiert“ (mit \Flagged), ein Lauf.
func a14Start(t *testing.T) (*pushEnv, imap.UID) {
	t.Helper()
	e := newPushEnv(t, "Markiert")
	raw := a14Mail("Hallo, bitte die Abrechnung prüfen.")
	e.appendRaw(t, "INBOX", raw, imap.FlagFlagged)
	uid := e.appendRaw(t, "Markiert", raw, imap.FlagFlagged)
	if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := e.a14Rows(t); n != 1 {
		t.Fatalf("rows after the first run = %d", n)
	}
	return e, uid
}

// Stern weg und neu zwischen zwei Läufen: eine Zeile, die neue UID hängt an
// der alten Zeile, Posteingang und Kennzeichen stimmen.
func TestA14StarAgainSameRun(t *testing.T) {
	e, old := a14Start(t)
	c := imapSession(t, e.addr)
	raw := rawOf(t, c, "Markiert", old)
	expunge(t, c, "Markiert", old)
	nu := e.appendRaw(t, "Markiert", raw, imap.FlagFlagged)
	if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := e.a14Rows(t); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
	if n := e.count(t, `SELECT count(*) FROM message_mailboxes mm JOIN mailboxes b ON b.id = mm.mailbox_id JOIN messages m ON m.id = mm.message_id
		WHERE m.message_id_header = ? AND b.path = 'Markiert' AND mm.uid = ? AND mm.flag_flagged = 1`, a14ID, int64(nu)); n != 1 {
		t.Fatalf("new uid in Markiert: %d", n)
	}
	if n := e.count(t, `SELECT count(*) FROM message_mailboxes mm JOIN mailboxes b ON b.id = mm.mailbox_id JOIN messages m ON m.id = mm.message_id
		WHERE m.message_id_header = ? AND ((b.path = 'Markiert' AND mm.uid = ?) OR b.path = 'INBOX')`, a14ID, int64(old)); n != 1 {
		t.Fatalf("old uid gone and INBOX kept: %d", n)
	}
	if n := e.count(t, `SELECT count(*) FROM messages WHERE message_id_header = ? AND deleted_remote_at IS NOT NULL`, a14ID); n != 0 {
		t.Fatalf("row marked deleted: %d", n)
	}
}

// Gegenprobe über zwei Läufe (vor A14 schon eine Zeile).
func TestA14StarAgainTwoRuns(t *testing.T) {
	e, old := a14Start(t)
	c := imapSession(t, e.addr)
	raw := rawOf(t, c, "Markiert", old)
	expunge(t, c, "Markiert", old)
	if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
		t.Fatal(err)
	}
	e.appendRaw(t, "Markiert", raw, imap.FlagFlagged)
	if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := e.a14Rows(t); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
}

// Eine wirklich andere Nachricht mit gleicher Message-ID (kleiner bzw. um
// mehr als MaxLinkSizeExtra größer) bleibt eine eigene Zeile (Entscheid
// 25.10.2026).
func TestA14StarAgainOtherMessageStaysApart(t *testing.T) {
	for _, c := range []struct {
		name string
		body string
	}{
		{"smaller", "Kurz."},
		{"larger", "Hallo, bitte die Abrechnung prüfen. " + strings.Repeat("Ein ganz anderer Text. ", 3+MaxLinkSizeExtra/20)},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, old := a14Start(t)
			s := imapSession(t, e.addr)
			before := rawOf(t, s, "Markiert", old)
			other := a14Mail(c.body)
			if d := int64(len(other)) - int64(len(before)); d >= 0 && d <= MaxLinkSizeExtra {
				t.Fatalf("size difference %d within the tolerance", d)
			}
			expunge(t, s, "Markiert", old)
			e.appendRaw(t, "Markiert", other, imap.FlagFlagged)
			if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
				t.Fatal(err)
			}
			if n := e.a14Rows(t); n != 2 {
				t.Fatalf("rows = %d, want 2", n)
			}
		})
	}
}

// Entwurf: gleich lange Änderung, neue Kopie im Entwürfe-Ordner, in „Alle“
// die alte Kopie weg und die neue da (beides vor demselben Lauf): Die neue
// Kopie hängt in „Alle“ an keiner Zeile der alten Fassung. Mit und ohne
// \Draft am Kopf (ohne greift die Abfrage: Message-ID eines Entwurfs).
func TestA14DraftCopyNotLinkedToOldVersion(t *testing.T) {
	for _, flag := range []bool{true, false} {
		name := "without draft flag"
		if flag {
			name = "with draft flag"
		}
		t.Run(name, func(t *testing.T) {
			var flags []imap.Flag
			if flag {
				flags = append(flags, imap.FlagDraft)
			}
			e := newPushEnv(t, "Drafts", "Alle")
			d := e.pushed(t, "Groß")
			c := imapSession(t, e.addr)
			rawA := rawOf(t, c, "Drafts", imap.UID(d.RemoteUID))
			uidA := e.appendRaw(t, "Alle", rawA, flags...)
			if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
				t.Fatal(err)
			}
			hashA := d.PushedContentHash
			// Gleich lange Änderung („Hallo“ → „Hullo“; gleiche Größe der
			// Kopie unten geprüft).
			cur := e.draft(t, d.ID)
			if _, err := e.svc.Update(context.Background(), d.ID, drafts.Content{To: cur.To, Subject: cur.Subject,
				BodyMarkdown: strings.Replace(cur.BodyMarkdown, "Hallo", "Hullo", 1)}, ""); err != nil {
				t.Fatal(err)
			}
			e.settle(t)
			if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
				t.Fatal(err)
			}
			nd := e.draft(t, d.ID)
			if nd.PushedContentHash == hashA || nd.RemoteState != drafts.RemotePushed {
				t.Fatalf("no new copy: %s %s", nd.RemoteState, nd.PushedContentHash)
			}
			rawB := rawOf(t, c, "Drafts", imap.UID(nd.RemoteUID))
			if len(rawB) != len(rawA) || bytes.Equal(rawA, rawB) {
				t.Fatalf("copies: %d and %d bytes; the test needs the same size", len(rawA), len(rawB))
			}
			expunge(t, c, "Alle", uidA)
			uidB := e.appendRaw(t, "Alle", rawB, flags...)
			if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
				t.Fatal(err)
			}
			if n := e.count(t, `SELECT count(*) FROM message_mailboxes mm JOIN mailboxes b ON b.id = mm.mailbox_id JOIN messages m ON m.id = mm.message_id
				WHERE b.path = 'Alle' AND mm.uid = ? AND m.content_hash = ?`, int64(uidB), hashA); n != 0 {
				t.Fatal("new copy in Alle hangs on the row of the old version")
			}
			if n := e.count(t, `SELECT count(*) FROM message_mailboxes mm JOIN mailboxes b ON b.id = mm.mailbox_id
				WHERE b.path = 'Alle' AND mm.uid = ?`, int64(uidB)); n != 1 {
				t.Fatalf("new copy in Alle not mirrored: %d", n)
			}
		})
	}
}

// Wie TestA14StarAgainSameRun, aber die neue UID landet in einem früheren
// Speicherschritt des Ordners als dem letzten: Die Entfernungen gelten
// schon im ersten Schritt, sonst stünde die Zeile zweimal im Ordner
// (Primärschlüssel message_id, mailbox_id).
func TestA14StarAgainEarlyBatch(t *testing.T) {
	old := maxBatchBytes
	maxBatchBytes = 1
	t.Cleanup(func() { maxBatchBytes = old })
	e, uid := a14Start(t)
	c := imapSession(t, e.addr)
	raw := rawOf(t, c, "Markiert", uid)
	expunge(t, c, "Markiert", uid)
	e.appendRaw(t, "Markiert", raw, imap.FlagFlagged)
	for i := range DefaultWindow + 5 { // danach: ein zweiter Abschnitt im selben Fenster
		e.appendRaw(t, "Markiert", a05Raw("a14-viele-"+strconv.Itoa(i), "Text "+strconv.Itoa(i), ""))
	}
	if _, err := e.sync(t, ops.SyncOptions{Window: 1000}); err != nil {
		t.Fatal(err)
	}
	if n := e.a14Rows(t); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
	if n := e.count(t, `SELECT count(*) FROM message_mailboxes mm JOIN mailboxes b ON b.id = mm.mailbox_id WHERE b.path = 'Markiert'`); n != DefaultWindow+6 {
		t.Fatalf("copies in Markiert = %d", n)
	}
}
