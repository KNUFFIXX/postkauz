package ops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/provider"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A13 Teil 0 (c), N8: remote_note im Stand pending nach einer Änderung sagt
// „goes to the trash“ nur, wenn der Nachlauf nach der Ablage für den
// Entwurf gälte; sonst den Satz von kept.
func TestA13RemoteNotePendingKept(t *testing.T) {
	e, x := supEnv(t, assistantKey)
	e.exec(t, `UPDATE drafts SET remote_state = 'pending' WHERE id = 1`)
	note := func() string {
		t.Helper()
		g, err := execJSON(t, x, assistantKey, "drafts.get", `{"draft_id":1}`, false)
		if err != nil {
			t.Fatal(err)
		}
		return g.Output.(DraftDetail).RemoteNote
	}
	if n := note(); !strings.Contains(n, "once it is stored, the earlier copy (uid 9) goes to the trash") {
		t.Fatalf("own change: %q", n)
	}
	// Zuletzt vom Menschen geändert: der Nachlauf räumt nie auf.
	e.exec(t, `UPDATE drafts SET updated_by = 'cli' WHERE id = 1`)
	if n := note(); !strings.Contains(n, "the earlier copy (uid 9) stays in the Drafts folder; only the human removes it (draft cleanup)") ||
		strings.Contains(n, "goes to the trash") {
		t.Fatalf("changed by the human: %q", n)
	}
	// Freigegeben (ready): ebenso.
	e.exec(t, `UPDATE drafts SET updated_by = created_by, status = 'ready' WHERE id = 1`)
	if n := note(); !strings.Contains(n, "stays in the Drafts folder; only the human removes it") {
		t.Fatalf("ready: %q", n)
	}
}

// timeoutErr ist ein Fehler wie der des Watchdogs (ErrConnection und
// ErrTimeout).
type timeoutErr struct{}

func (timeoutErr) Error() string {
	return "provider: connection failed: server did not answer within 3m10s (watchdog closed the connection)"
}
func (timeoutErr) Unwrap() []error { return []error{provider.ErrConnection, provider.ErrTimeout} }

// A13 Teil 4 (c): Endet der APPEND mit einem Verbindungsfehler, vermerkt
// der Push failed_at und failure am Versuch und schreibt drafts.push mit
// Ergebnis error, Grund connection_failed, ohne ref_id; remote_note und die
// Ablehnung push_in_progress nennen den Grund; drafts.discard bleibt
// abgelehnt (keine neue Befugnis). Der nächste Versuch schließt den
// Start-Eintrag wie bisher.
func TestA13PushConnectionFailure(t *testing.T) {
	e := newPushEnv(t)
	ctx := context.Background()
	e.push(t)
	id := e.newDraftFor(t, "Gross")
	e.app.err = timeoutErr{}
	if _, err := e.pusher.Push(ctx, e.acc, e.mb, e.app, true); !errors.Is(err, provider.ErrTimeout) {
		t.Fatalf("push = %v", err)
	}
	d := e.draft(t, id)
	if d.PushAttempt == nil || d.PushAttempt.Failure != drafts.AttemptTimeout || d.PushAttempt.FailedAt == "" || d.PushAttempt.AuditID == 0 {
		t.Fatalf("attempt = %+v", d.PushAttempt)
	}
	evs, _ := e.auditJSON(t)
	var failed, started int
	for _, ev := range evs {
		if ev.Operation != drafts.OpPush || !strings.Contains(string(ev.ParamsRedacted), `"draft_id":`+strconv.FormatInt(id, 10)) {
			continue
		}
		switch {
		case ev.Reason == drafts.ReasonConnectionFailed:
			failed++
			if ev.Result != audit.ResultError || ev.RefID != 0 || !strings.Contains(string(ev.ParamsRedacted), `"failure":"timeout"`) ||
				strings.Contains(string(ev.ParamsRedacted), "3m10s") {
				t.Fatalf("failure event = %+v %s", ev, ev.ParamsRedacted)
			}
		case ev.Result == audit.ResultStarted:
			started++
		}
	}
	if failed != 1 || started != 1 {
		t.Fatalf("events: failed %d, started %d", failed, started)
	}
	g := e.must(t, assistant, "drafts.get", map[string]any{"draft_id": id}).(DraftDetail)
	if !strings.Contains(g.RemoteNote, "failed at "+d.PushAttempt.FailedAt+" (the server did not answer in time); PostKauz tries again") {
		t.Fatalf("remote_note = %q", g.RemoteNote)
	}
	rules := policy.DefaultRules()
	e.x.Rules = &rules
	_, err := e.do(t, assistant, "drafts.discard", map[string]any{"draft_id": id}, false)
	wantDenied(t, err, "push_in_progress")
	if !strings.Contains(err.Error(), "the server did not answer in time") || !strings.Contains(err.Error(), "postkauz draft abandon") {
		t.Fatalf("discard: %v", err)
	}
	if d := e.draft(t, id); drafts.Status(d.Status).Closed() {
		t.Fatalf("closed: %s", d.Status)
	}
	// supersede mit dem Entwurf als altem: ebenso.
	newer := e.newDraftFor(t, "Gross")
	_, err = e.do(t, assistant, "drafts.supersede", map[string]any{"draft_id": id, "by_draft_id": newer}, false)
	wantDenied(t, err, "push_in_progress")
	if !strings.Contains(err.Error(), "the server did not answer in time") || !strings.Contains(err.Error(), "postkauz draft abandon") {
		t.Fatalf("supersede: %v", err)
	}
	// Anderer Verbindungsfehler: Art connection.
	e.app.err = fmt.Errorf("%w: reset by peer", provider.ErrConnection)
	if _, err := e.pusher.Push(ctx, e.acc, e.mb, e.app, true); !errors.Is(err, provider.ErrConnection) {
		t.Fatalf("push = %v", err)
	}
	if d := e.draft(t, id); d.PushAttempt == nil || d.PushAttempt.Failure != drafts.AttemptConnection {
		t.Fatalf("attempt = %+v", d.PushAttempt)
	}
	// Der nächste Versuch gelingt: abgelegt, Vermerk weg, remote_note wie
	// sonst.
	e.app.err = nil
	if rep := e.push(t); !slices.Contains(rep.DraftIDs, id) {
		t.Fatalf("push = %+v", rep)
	}
	if d := e.draft(t, id); d.PushAttempt != nil || d.RemoteState != drafts.RemotePushed {
		t.Fatalf("after push = %+v", d)
	}
}

// A13 Teil 2 (b): messages.get nennt has_photos und je Bild image,
// attachments.list ebenso, messages.search und threads.get has_photos; die
// Ausgaben passen zu den Schemas (der Executor prüft sie).
func TestA13PhotoOutputs(t *testing.T) {
	e := newDraftEnv(t, false)
	e.exec(t, `INSERT INTO attachments(message_id, part_id, filename, content_type, declared_type, size, inline)
		VALUES (1, '9', 'IMG_1.jpg', 'image/jpeg', 'image/jpeg', 43008, 1), (1, '10', 'logo.png', 'image/png', 'image/png', 3000, 1)`)
	m := e.must(t, assistant, "messages.get", map[string]any{"id": 1}).(MessageOutput)
	var imgs []string
	for _, a := range m.Attachments {
		imgs = append(imgs, a.Image)
	}
	if !m.HasPhotos || !slices.Contains(imgs, "photo") || !slices.Contains(imgs, "other") {
		t.Fatalf("messages.get: has_photos %v, images %q", m.HasPhotos, imgs)
	}
	l := e.must(t, assistant, "attachments.list", map[string]any{"message": 1}).(AttachmentsListOutput)
	n := 0
	for _, a := range l.Attachments {
		if a.Image != "" {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("attachments.list: %+v", l.Attachments)
	}
}

// A13 Teil 3 (a): Liegt das Original oder liegen andere Nachrichten seines
// Verlaufs im Papierkorb (Gmail), warnen drafts.create, drafts.update und
// drafts.get; eigene Kopien zählen nur in own_copies.
func TestA13ThreadInTrashWarning(t *testing.T) {
	e := newDraftEnv(t, false)
	ctx := context.Background()
	boxes, _ := e.st.Mailboxes(ctx, e.acct)
	var inbox, trash int64
	for _, b := range boxes {
		switch b.Role {
		case "inbox":
			inbox = b.ID
		case "trash":
			trash = b.ID
		}
	}
	raw := "Message-ID: <a13orig@example.com>\r\nFrom: Anna <anna@example.org>\r\nTo: demo@example.org\r\nSubject: Frage\r\n" +
		"Date: Thu, 26 Nov 2026 10:00:00 +0100\r\n\r\nText\r\n"
	orig := e.addOriginalAt(t, 60, "a13orig@example.com", "Anna <anna@example.org>", "Frage", raw)
	other := e.addOriginalAt(t, 61, "a13other@example.com", "Bodo <bodo@example.org>", "Re: Frage", raw)
	e.exec(t, `INSERT INTO threads(id, account_id, subject_norm, message_count, participants) VALUES (9001, ?, 'frage', 2, '[]')`, e.acct)
	e.exec(t, `UPDATE messages SET thread_id = 9001 WHERE id IN (?, ?)`, orig, other)
	e.exec(t, `UPDATE accounts SET capabilities = '{"GmailExtensions": true}' WHERE id = ?`, e.acct)
	link := func(id int64, uid uint32) {
		t.Helper()
		if _, err := e.st.ApplyBatch(ctx, store.MirrorBatch{AccountID: e.acct, MailboxID: trash,
			Links: []store.Link{{MessageID: id, Flags: store.LinkFlags{UID: uid}}}}); err != nil {
			t.Fatal(err)
		}
	}
	unlink := func(id int64) {
		t.Helper()
		e.exec(t, `DELETE FROM message_mailboxes WHERE mailbox_id = ? AND message_id = ?`, trash, id)
	}
	warned := func(w []string) bool {
		for _, s := range w {
			if strings.Contains(s, "Gmail may file the sent reply in the trash too") {
				if strings.Contains(s, "whole conversation back") || !strings.Contains(s, "draft cleanup") {
					t.Fatalf("warning = %q", s)
				}
				return true
			}
		}
		return false
	}
	out := e.must(t, assistant, "drafts.create", map[string]any{"kind": "reply", "in_reply_to": orig, "body_markdown": "Antwort"}).(DraftsWriteOutput)
	if out.ThreadInTrash != nil || warned(out.Warnings) {
		t.Fatalf("nothing in the trash: %+v %q", out.ThreadInTrash, out.Warnings)
	}
	id := out.DraftID
	link(orig, 70)
	up := e.must(t, assistant, "drafts.update", map[string]any{"draft_id": id, "body_markdown": "Antwort, neu"}).(DraftsWriteOutput)
	if up.ThreadInTrash == nil || !up.ThreadInTrash.Original || up.ThreadInTrash.Others != 0 || !warned(up.Warnings) {
		t.Fatalf("original in the trash: %+v %q", up.ThreadInTrash, up.Warnings)
	}
	get := func() DraftDetail {
		t.Helper()
		return e.must(t, assistant, "drafts.get", map[string]any{"draft_id": id}).(DraftDetail)
	}
	unlink(orig)
	link(other, 71)
	if g := get(); g.ThreadInTrash == nil || g.ThreadInTrash.Original || g.ThreadInTrash.Others != 1 || !warned(g.Warnings) {
		t.Fatalf("other in the trash: %+v %q", g.ThreadInTrash, g.Warnings)
	}
	// Nur eine eigene frühere Kopie im Papierkorb: keine Warnung.
	unlink(other)
	d, _ := e.st.Draft(ctx, id)
	if _, err := e.st.ApplyBatch(ctx, store.MirrorBatch{AccountID: e.acct, MailboxID: trash, New: []store.NewMessage{{
		Link: store.LinkFlags{UID: 72}, MessageID: d.MessageIDHeader, Subject: "Re: Frage", From: "demo@example.org", Size: 10,
		ContentHash: "hash-eigen"}}}); err != nil {
		t.Fatal(err)
	}
	e.exec(t, `UPDATE messages SET thread_id = 9001 WHERE message_id_header = ?`, d.MessageIDHeader)
	if g := get(); g.ThreadInTrash == nil || g.ThreadInTrash.OwnCopies != 1 || g.ThreadInTrash.Others != 0 || warned(g.Warnings) {
		t.Fatalf("own copy only: %+v %q", g.ThreadInTrash, g.Warnings)
	}
	// Kein Gmail-Konto: nichts.
	link(orig, 73)
	e.exec(t, `UPDATE accounts SET capabilities = '{"GmailExtensions": false}' WHERE id = ?`, e.acct)
	if g := get(); g.ThreadInTrash != nil || warned(g.Warnings) {
		t.Fatalf("not Gmail: %+v %q", g.ThreadInTrash, g.Warnings)
	}
	// Ohne gespeicherte Probe: Gmail an [Gmail]/… mit Rolle all.
	e.exec(t, `UPDATE accounts SET capabilities = '{}' WHERE id = ?`, e.acct)
	if g := get(); g.ThreadInTrash != nil {
		t.Fatalf("no probe, no [Gmail] folder: %+v", g.ThreadInTrash)
	}
	e.exec(t, `INSERT INTO mailboxes(account_id, path, name, role, sync_phase, uidvalidity) VALUES (?, '[Gmail]/Alle Nachrichten', 'Alle Nachrichten', 'all', 'ready', 1)`, e.acct)
	if g := get(); g.ThreadInTrash == nil || !g.ThreadInTrash.Original || !warned(g.Warnings) {
		t.Fatalf("no probe, [Gmail] folder: %+v %q", g.ThreadInTrash, g.Warnings)
	}
	// Zurückgeholt: keine Warnung mehr.
	unlink(orig)
	e.exec(t, `DELETE FROM message_mailboxes WHERE mailbox_id = ?`, trash)
	if g := get(); g.ThreadInTrash != nil || warned(g.Warnings) {
		t.Fatalf("restored: %+v %q", g.ThreadInTrash, g.Warnings)
	}
	_ = inbox
}

// A13 Teil 3 (b), (c): Eine zurückgeholte frühere Kopie (Vermerk) steht in
// remote_note als restored, older_copy_uids nennt sie und nie die aktuelle
// Kopie; draft cleanup des Menschen nimmt sie unter der neuen UID.
func TestA13RestoredCopyDisplay(t *testing.T) {
	e, x := supEnv(t, assistantKey)
	ctx := context.Background()
	box, _ := e.st.QueryIntForTest(`SELECT id FROM mailboxes WHERE path = 'Entwuerfe'`)
	d, _ := e.st.Draft(ctx, 1)
	// Die Kopie unter UID 9 trägt wie im Betrieb die Message-ID des Entwurfs.
	e.exec(t, `UPDATE messages SET message_id_header = ? WHERE message_id_header = 'pk.alt@example.org'`, d.MessageIDHeader)
	e.exec(t, `UPDATE drafts SET remote_previous = ? WHERE id = 1`,
		fmt.Sprintf(`[{"mailbox_id":%d,"uid":5,"uidvalidity":6,"content_hash":"hash-prev"}]`, box))
	if _, err := e.st.ApplyBatch(ctx, store.MirrorBatch{AccountID: e.acct, MailboxID: int64(box), New: []store.NewMessage{{
		Link: store.LinkFlags{UID: 12, Draft: true}, MessageID: d.MessageIDHeader, Subject: "Entwurf", From: "demo@example.org", Size: 11,
		ContentHash: "hash-prev"}}, State: &store.MailboxState{UIDValidity: 6, UIDNext: 13, Phase: store.PhaseReady}}); err != nil {
		t.Fatal(err)
	}
	e.exec(t, `UPDATE message_mailboxes SET content_loaded = 1 WHERE mailbox_id = ? AND uid = 12`, box)
	e.exec(t, `INSERT INTO meta(key, value) VALUES (?, '{"uid": 12, "draft_id": 1}')`, fmt.Sprintf("draft_restored/%d/6/5", box))
	g, err := execJSON(t, x, assistantKey, "drafts.get", `{"draft_id":1}`, false)
	if err != nil {
		t.Fatal(err)
	}
	got := g.Output.(DraftDetail)
	if !strings.Contains(got.RemoteNote, "uid 12 came back from the trash in the mail client; only the human removes it (draft cleanup 1") {
		t.Fatalf("remote_note = %q", got.RemoteNote)
	}
	if slices.Contains(got.OlderCopyUIDs, 9) || !slices.Equal(got.RestoredCopyUIDs, []int64{12}) || !slices.Contains(got.OlderCopyUIDs, 12) {
		t.Fatalf("older %v restored %v", got.OlderCopyUIDs, got.RestoredCopyUIDs)
	}
	res, err := x.Execute(ctx, Request{Key: humanKey, Actor: "human", Operation: "drafts.cleanup_copies", Input: json.RawMessage(`{"draft_id":1}`)})
	if err != nil {
		t.Fatal(err)
	}
	out := res.Output.(CleanupOutput)
	if out.Copies != 1 || out.ActionID == 0 {
		t.Fatalf("cleanup = %+v", out)
	}
	a, _ := e.st.Action(ctx, out.ActionID)
	if len(a.Targets) != 1 || a.Targets[0].UID != 12 {
		t.Fatalf("targets = %+v", a.Targets)
	}
	// Geschlossen (verworfen): closed_note nennt die zurückgeholte Kopie.
	e.exec(t, `DELETE FROM action_targets WHERE action_id = ?`, out.ActionID)
	e.exec(t, `DELETE FROM actions WHERE id = ?`, out.ActionID)
	if _, err := x.Execute(ctx, Request{Key: humanKey, Actor: "human", Operation: "drafts.discard", Input: json.RawMessage(`{"draft_id":1}`)}); err != nil {
		t.Fatal(err)
	}
	g, err = execJSON(t, x, assistantKey, "drafts.get", `{"draft_id":1}`, false)
	if err != nil {
		t.Fatal(err)
	}
	if n := g.Output.(DraftDetail).ClosedNote; !strings.Contains(n, "copy uid 12 came back from the trash in the mail client") {
		t.Fatalf("closed_note = %q", n)
	}
}
