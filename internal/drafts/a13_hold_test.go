package drafts

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A13 Teil 1 im Dienst: Attempt an einem gehaltenen Entwurf, Ausschluss
// aus dem Rückfall der Versanderkennung, Wiederherstellung.

func (e *env) holdDraft(subject string, until time.Time) store.Draft {
	e.t.Helper()
	r, err := e.svc.Create(context.Background(), NewDraft{AccountID: e.acc, Kind: KindReply, CreatedBy: "key:agent", HoldUntil: until,
		Content: Content{To: []store.Addr{{Name: "Anna", Address: "anna@example.org"}}, Cc: []store.Addr{{Address: "bob@example.org"}},
			Subject: subject, BodyMarkdown: fbBody}})
	if err != nil {
		e.t.Fatal(err)
	}
	return r.Draft
}

// Wird der Entwurf zwischen dem Lesen der Warteschlange und dem APPEND
// gehalten, schreibt Attempt nichts (kein push_attempt, kein Audit
// started) und meldet ErrHeld.
func TestA13AttemptHeld(t *testing.T) {
	e := newEnv(t)
	d := e.holdDraft("Re: Termin", e.now.Add(time.Hour))
	count := func() int {
		recs, err := e.st.AuditQuery(context.Background(), store.AuditFilter{Operation: OpPush})
		if err != nil {
			t.Fatal(err)
		}
		return len(recs)
	}
	before := count()
	err := e.svc.Attempt(context.Background(), d.ID, store.PushAttempt{MailboxID: 1, ContentHash: "h"})
	if !errors.Is(err, ErrHeld) {
		t.Fatalf("attempt = %v", err)
	}
	if got := e.draft(d.ID); got.PushAttempt != nil || got.PushNote != "" {
		t.Fatalf("draft = %+v", got)
	}
	if count() != before {
		t.Fatal("audit started written")
	}
	if !Held(e.draft(d.ID), e.now) || Pending(e.draft(d.ID), e.now) {
		t.Fatal("not held")
	}
	// Am Zeitpunkt gilt der Versuch wieder.
	e.now = e.now.Add(2 * time.Hour)
	if err := e.svc.Attempt(context.Background(), d.ID, store.PushAttempt{MailboxID: 1, ContentHash: "h"}); err != nil {
		t.Fatal(err)
	}
}

// Ein gehaltener Entwurf und eine passende, vom Menschen gesendete Mail
// (gleiche Empfänger, gleicher Betreff, gleicher Text): Der Rückfall
// schließt ihn nicht; am Zeitpunkt ist er gewöhnlich offen.
func TestA13HeldNotClosedByFallback(t *testing.T) {
	e := newEnv(t)
	m := newMirror(e)
	held := e.holdDraft("Re: Termin am Montag", e.now.Add(48*time.Hour))
	open := e.fallbackDraft("Re: Termin am Dienstag")
	to := []store.Addr{{Address: "anna@example.org"}}
	cc := []store.Addr{{Address: "bob@example.org"}}
	at := e.now.Add(10 * time.Minute)
	m.put("sent", sentMsg{messageID: "s1@example.org", subject: "Re: Termin am Montag", from: "demo@example.org", to: to, cc: cc, date: at,
		text: fbBody})
	m.put("sent", sentMsg{messageID: "s2@example.org", subject: "Re: Termin am Dienstag", from: "demo@example.org", to: to, cc: cc, date: at,
		text: fbBody})
	rep := e.check()
	if got := e.draft(held.ID); got.Status != string(StatusDraft) {
		t.Fatalf("held draft closed: %s (report %+v)", got.Status, rep)
	}
	if got := e.draft(open.ID); got.Status != string(StatusSentByHuman) {
		t.Fatalf("open draft = %s (control)", got.Status)
	}
}

// Die Wiederherstellung hält auch gehaltene Entwürfe zurück (push_hold
// restored), sonst legte ein wiederhergestellter gehaltener Entwurf am
// Datum ohne den Menschen ab; doctor zählt ihn nicht als überfällig.
func TestA13RestoreHoldsHeldDrafts(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	d := e.holdDraft("Re: Termin", e.now.Add(time.Hour))
	if _, err := e.st.PrepareRestored(ctx, store.RestorePrep{Now: e.now}); err != nil {
		t.Fatal(err)
	}
	if got := e.draft(d.ID); got.PushHold != store.RestoreReason {
		t.Fatalf("push_hold = %q", got.PushHold)
	}
	held, late, err := e.st.HoldCounts(ctx, e.acc, e.now.Add(3*time.Hour), HoldOverdue)
	if err != nil || held != 0 || late != 0 {
		t.Fatalf("counts = %d %d %v", held, late, err)
	}
	held, _, _ = e.st.HoldCounts(ctx, e.acc, e.now, HoldOverdue)
	if held != 1 {
		t.Fatalf("held = %d", held)
	}
}
