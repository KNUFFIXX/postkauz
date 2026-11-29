package ops

import (
	"context"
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
