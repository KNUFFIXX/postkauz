package drafts

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A14 Teil 2 (b): „Kopie im Papierkorb“.

// addTrash legt den Papierkorb (Rolle trash) im Spiegel an.
func (e *thEnv) addTrash() {
	e.t.Helper()
	e.exec(`INSERT INTO mailboxes(account_id, path, name, role, sync_phase, uidvalidity) VALUES (?, 'Trash', 'Trash', 'trash', 'ready', 1)`, e.acc)
	tr, err := e.st.QueryIntForTest(`SELECT id FROM mailboxes WHERE role = 'trash'`)
	if err != nil {
		e.t.Fatal(err)
	}
	e.m.boxes["trash"] = int64(tr)
}

// copyWithHash ist die lokale ID der Kopie mit Message-ID und Inhalts-Hash.
func (e *thEnv) copyWithHash(d store.Draft, hash string) int64 {
	e.t.Helper()
	n, err := e.st.QueryIntForTest(`SELECT id FROM messages WHERE message_id_header = ? AND content_hash = ?`, d.MessageIDHeader, hash)
	if err != nil || n == 0 {
		e.t.Fatalf("copy with hash: %d, %v", n, err)
	}
	return int64(n)
}

// trash verschiebt die Kopie id aus dem Entwürfe-Ordner in den Papierkorb
// (so spiegelt der Sync ein Löschen im Mailprogramm).
func (e *thEnv) trash(id int64) {
	e.t.Helper()
	e.exec(`DELETE FROM message_mailboxes WHERE mailbox_id = ? AND message_id = ?`, e.m.boxes["drafts"], id)
	e.m.link("trash", id, true)
}

// trashedDraft legt eine abgelegte Antwort an und legt ihre aktuelle Kopie
// in den Papierkorb.
func (e *thEnv) trashedDraft() (store.Draft, int64) {
	e.t.Helper()
	e.addTrash()
	d := e.draftOf(KindReply, thOwn, true)
	id := e.copyWithHash(d, d.PushedContentHash)
	e.trash(id)
	return d, id
}

// Erster vollständiger Lauf: missing; zweiter: abandoned mit copy_trashed.
func TestA14CopyTrashedSecondRun(t *testing.T) {
	e := newThEnv(t)
	d, tid := e.trashedDraft()
	rep := e.check()
	if rep.Missing != 1 || rep.CopyTrashed != 0 || e.status(d) != string(StatusDraft) {
		t.Fatalf("first run = %+v, %s", rep, e.status(d))
	}
	e.later()
	rep = e.check()
	if rep.CopyTrashed != 1 || len(rep.CopyTrashedDraftIDs) != 1 || rep.CopyTrashedDraftIDs[0] != d.ID || rep.CopyGone != 0 || rep.Empty() {
		t.Fatalf("second run = %+v", rep)
	}
	got := e.draft(d.ID)
	if got.Status != string(StatusAbandoned) || got.SentMessageID != 0 || got.ClosedAt.IsZero() {
		t.Fatalf("draft = %s, sent %d", got.Status, got.SentMessageID)
	}
	r, ok := e.lastAudit(OpCopyGoneDetected)
	if !ok || r.Reason != ReasonCopyTrashed || r.ActorType != "system" {
		t.Fatalf("audit = %+v", r)
	}
	if p := string(r.ParamsRedacted); !strings.Contains(p, `"trash_message_id":`+strconv.FormatInt(tid, 10)) {
		t.Fatalf("audit params = %s", p)
	}
	ev, ok, err := e.st.DraftClosedBy(context.Background(), d.ID, got.ClosedAt)
	if err != nil || !ok || ev.Reason != ReasonCopyTrashed {
		t.Fatalf("DraftClosedBy = %+v, %v, %v", ev, ok, err)
	}
	if rep := e.check(); !rep.Empty() {
		t.Fatalf("run after = %+v", rep)
	}
}

// Eine frühere Kopie (anderer Hash) im Papierkorb nach drafts.update
// schließt nichts; es bleibt bei missing und später „Kopie weg“.
func TestA14CopyTrashedEarlierCopy(t *testing.T) {
	ctx := context.Background()
	e := newThEnv(t)
	e.addTrash()
	d := e.draftOf(KindReply, thOwn, true)
	old := e.copyWithHash(d, d.PushedContentHash)
	c := Content{To: d.To, Cc: d.Cc, Subject: d.Subject, BodyMarkdown: thOwn + " Danke.", BodyText: d.BodyText + " Danke."}
	if _, err := e.svc.Update(ctx, d.ID, c, Fingerprint(d)); err != nil {
		t.Fatal(err)
	}
	e.later()
	d = e.pushAt(e.draft(d.ID), e.now)
	if d.PushedContentHash == "" || e.copyWithHash(d, d.PushedContentHash) == old {
		t.Fatal("no second copy")
	}
	e.trash(old)  // die frühere Kopie (wie der Nachlauf von PostKauz)
	e.dropCopy(d) // die aktuelle Kopie ist weg, aber nicht im Papierkorb
	if rep := e.check(); rep.Missing != 1 {
		t.Fatalf("first run = %+v", rep)
	}
	e.later()
	if rep := e.check(); rep.CopyTrashed != 0 || e.status(d) != string(StatusDraft) {
		t.Fatalf("second run = %+v, %s", rep, e.status(d))
	}
	e.now = e.now.Add(25 * time.Hour)
	if rep := e.check(); rep.CopyGone != 1 || rep.CopyTrashed != 0 {
		t.Fatalf("after 25 h = %+v", rep)
	}
}

// Kopie im Papierkorb und passende gesendete Nachricht: die
// Versanderkennung geht vor.
func TestA14CopyTrashedSentWins(t *testing.T) {
	e := newThEnv(t)
	d, _ := e.trashedDraft()
	e.check()
	e.later()
	e.send(thSent{text: thOwn, date: e.now})
	rep := e.check()
	if rep.SentByThread != 1 || rep.CopyTrashed != 0 || e.status(d) != string(StatusSentByHuman) {
		t.Fatalf("report = %+v, %s", rep, e.status(d))
	}
}

// Pflicht-Ausnahme: Hat eine Aktion der Art trash die Kopie mit Ergebnis
// ok in den Papierkorb gelegt (messages.trash nach Freigabe), kein
// copy_trashed; ein anderes Ergebnis hindert nicht. Seit A15 Teil 0 (b)
// sperren auch not_found und ein Ziel ohne Ergebnis einer Aktion, die
// queued oder running ist; requested und failed sperren nicht.
func TestA14CopyTrashedByAction(t *testing.T) {
	for _, c := range []struct {
		name   string
		state  string
		result any
		closes bool
	}{
		{"ok", "done", "ok", false},
		{"failed", "done", "failed", true},
		{"queued", "queued", nil, false},
		{"running without result", "running", nil, false},
		{"not_found", "done", "not_found", false},
		{"running not_found", "running", "not_found", false},
		{"requested", "requested", nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newThEnv(t)
			d, tid := e.trashedDraft()
			e.exec(`INSERT INTO actions(id, account_id, kind, params, state, target_count, ids_hash, requested_by, created_at, updated_at)
				VALUES (77, ?, 'trash', '{}', ?, 1, 'x', 'key:agent', 1, 1)`, e.acc, c.state)
			e.exec(`INSERT INTO action_targets(action_id, message_id, mailbox_id, uid, uidvalidity, result) VALUES (77, ?, ?, ?, 1, ?)`,
				tid, e.m.boxes["drafts"], d.RemoteUID, c.result)
			e.check()
			e.later()
			rep := e.check()
			if (rep.CopyTrashed == 1) != c.closes {
				t.Fatalf("report = %+v", rep)
			}
			if c.closes {
				return
			}
			if e.status(d) != string(StatusDraft) || e.draft(d.ID).RemoteState != RemoteMissing {
				t.Fatalf("draft = %s, remote %s", e.status(d), e.draft(d.ID).RemoteState)
			}
			e.now = e.now.Add(25 * time.Hour)
			if rep := e.check(); rep.CopyGone != 1 {
				t.Fatalf("after 25 h = %+v", rep)
			}
		})
	}
}

// Bei KeepMark nichts; eine weiterbearbeitete Fassung im Entwürfe-Ordner
// macht den Entwurf taken_over, er bleibt offen.
func TestA14CopyTrashedStaysOpen(t *testing.T) {
	t.Run("keep mark", func(t *testing.T) {
		e := newThEnv(t)
		d, _ := e.trashedDraft()
		e.check()
		rep, err := e.svc.CheckAfterSync(context.Background(), e.acc, CheckOptions{KeepMark: true})
		if err != nil || rep.CopyTrashed != 0 || e.status(d) != string(StatusDraft) {
			t.Fatalf("keep mark = %+v, %v", rep, err)
		}
	})
	t.Run("edited version", func(t *testing.T) {
		e := newThEnv(t)
		d, _ := e.trashedDraft()
		e.check()
		e.later()
		e.send(thSent{role: "drafts", draftFlag: true, text: thOwn + " Nachtrag."})
		rep := e.check()
		if rep.CopyTrashed != 0 || rep.TakenOver != 1 || e.status(d) != string(StatusDraft) {
			t.Fatalf("edited version = %+v, %s", rep, e.status(d))
		}
		if got := e.draft(d.ID).RemoteState; got != RemoteTakenOver {
			t.Fatalf("remote = %s", got)
		}
	})
	t.Run("not missing before the run", func(t *testing.T) {
		e := newThEnv(t)
		d, _ := e.trashedDraft()
		// Vermerkt missing, aber MissingBefore sagt: nicht vor diesem Lauf.
		e.exec(`UPDATE drafts SET remote_state = 'missing' WHERE id = ?`, d.ID)
		rep, err := e.svc.CheckAfterSync(context.Background(), e.acc, CheckOptions{MissingBefore: map[int64]bool{}})
		if err != nil || rep.CopyTrashed != 0 {
			t.Fatalf("report = %+v, %v", rep, err)
		}
	})
}
