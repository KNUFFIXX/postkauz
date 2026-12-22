package mailsync

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"

	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/ops"
)

// A15 Teil 2 (Befund W1 der Gegenprüfung): Eine aus einem PostKauz-Entwurf
// gesendete Mail (Message-ID des Entwurfs, Entwurf sent_by_human) bekommt
// nach „Stern weg und neu“ zwischen zwei Läufen keine zweite Zeile.
func TestA15StarAgainSentDraft(t *testing.T) {
	e := newPushEnv(t, "Drafts", "Sent", "Markiert")
	c := imapSession(t, e.addr)
	d := e.ready(t, e.pushed(t, "Termin Stern"))
	// Der Client sendet die Kopie mit ihrer Message-ID (eine Kopfzeile
	// mehr, ohne \Draft) und entfernt sie aus den Entwürfen; der Mensch
	// setzt den Stern (Gmail: Kopie in „Markiert“).
	sent := append([]byte("X-Mailer-Sent: yes\r\n"), rawOf(t, c, "Drafts", imap.UID(d.RemoteUID))...)
	e.appendRaw(t, "Sent", sent, imap.FlagSeen)
	old := e.appendRaw(t, "Markiert", sent, imap.FlagSeen, imap.FlagFlagged)
	expunge(t, c, "Drafts", imap.UID(d.RemoteUID))
	if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
		t.Fatal(err)
	}
	got := e.draft(t, d.ID)
	if got.Status != string(drafts.StatusSentByHuman) || got.SentMessageID == 0 {
		t.Fatalf("draft: %s, sent %d", got.Status, got.SentMessageID)
	}
	rows := func() int {
		return e.count(t, `SELECT count(*) FROM messages WHERE message_id_header = ? AND size = ?`,
			got.MessageIDHeader, int64(len(sent)))
	}
	if n := rows(); n != 1 {
		t.Fatalf("rows after the first run = %d", n)
	}
	// Stern weg und sofort wieder, beides vor demselben Lauf.
	expunge(t, c, "Markiert", old)
	nu := e.appendRaw(t, "Markiert", sent, imap.FlagSeen, imap.FlagFlagged)
	if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := rows(); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
	if n := e.count(t, `SELECT count(*) FROM message_mailboxes mm JOIN mailboxes b ON b.id = mm.mailbox_id
		WHERE mm.message_id = ? AND ((b.path = 'Markiert' AND mm.uid = ? AND mm.flag_flagged = 1) OR b.path = 'Sent')`,
		got.SentMessageID, int64(nu)); n != 2 {
		t.Fatalf("new uid in Markiert and Sent on the detected row: %d", n)
	}
	if got := e.draft(t, d.ID); got.Status != string(drafts.StatusSentByHuman) {
		t.Fatalf("draft after the second run: %s", got.Status)
	}
}

// Schutzfall aus A14 Teil 3 (a) in der Reihenfolge, die nur noch die
// Message-ID des offenen Entwurfs schützt: Im selben Lauf verschwindet die
// alte Kopie zuerst im Entwürfe-Ordner (dabei wird m.flag_draft neu
// berechnet) und danach in „Alle Nachrichten“, wo die gleich lange neue
// Kopie auftaucht. Der Ordner „[Gmail]/Alle“ sortiert hinter „Drafts“
// (Store.Mailboxes ordnet nach Pfad), läuft also später.
func TestA15DraftCopyGoneInDraftsFirst(t *testing.T) {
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
			const all = "[Gmail]/Alle"
			e := newPushEnv(t, "Drafts", all)
			d := e.pushed(t, "Groß")
			c := imapSession(t, e.addr)
			rawA := rawOf(t, c, "Drafts", imap.UID(d.RemoteUID))
			uidA := e.appendRaw(t, all, rawA, flags...)
			if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
				t.Fatal(err)
			}
			hashA, uidDraftsA := d.PushedContentHash, imap.UID(d.RemoteUID)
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
			// Die alte Kopie muss vor dem entscheidenden Lauf noch im
			// Entwürfe-Ordner gespiegelt sein; hat der Nachlauf sie schon
			// weggeräumt, legt der Test sie mit gleichem Inhalt wieder
			// hinein und lässt einen Lauf sie spiegeln.
			if e.count(t, `SELECT count(*) FROM message_mailboxes mm JOIN mailboxes b ON b.id = mm.mailbox_id
				WHERE b.path = 'Drafts' AND mm.uid = ?`, int64(uidDraftsA)) == 0 {
				uidDraftsA = e.appendRaw(t, "Drafts", rawA, imap.FlagDraft)
				if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
					t.Fatal(err)
				}
			}
			if n := e.count(t, `SELECT count(*) FROM message_mailboxes mm JOIN mailboxes b ON b.id = mm.mailbox_id JOIN messages m ON m.id = mm.message_id
				WHERE b.path = 'Drafts' AND mm.uid = ? AND m.content_hash = ?`, int64(uidDraftsA), hashA); n != 1 {
				t.Fatalf("old copy not mirrored in Drafts before the run: %d", n)
			}
			// Vor demselben Lauf: alte Kopie aus den Entwürfen und aus
			// „Alle“ weg, die neue in „Alle“ da.
			expunge(t, c, "Drafts", uidDraftsA)
			expunge(t, c, all, uidA)
			uidB := e.appendRaw(t, all, rawB, flags...)
			if _, err := e.sync(t, ops.SyncOptions{}); err != nil {
				t.Fatal(err)
			}
			if n := e.count(t, `SELECT count(*) FROM message_mailboxes mm JOIN mailboxes b ON b.id = mm.mailbox_id JOIN messages m ON m.id = mm.message_id
				WHERE b.path = ? AND mm.uid = ? AND m.content_hash = ?`, all, int64(uidB), hashA); n != 0 {
				t.Fatal("new copy in Alle hangs on the row of the old version")
			}
			if n := e.count(t, `SELECT count(*) FROM message_mailboxes mm JOIN mailboxes b ON b.id = mm.mailbox_id
				WHERE b.path = ? AND mm.uid = ?`, all, int64(uidB)); n != 1 {
				t.Fatalf("new copy in Alle not mirrored: %d", n)
			}
		})
	}
}
