package drafts

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A14 Teil 1: gesendet nie vor dem Entwurf (Untergrenze U in inWindow) und
// Ende des Haltens (Vermerk draft_hold_ended).

// a14Sent legt eine gesendete neue Mail mit Datum date und Serverzeit
// server ab (Nullzeit = wie date).
func (e *thEnv) a14Sent(subject, text string, date, server time.Time) int64 {
	e.t.Helper()
	return e.send(thSent{subject: subject, text: text, to: sjTo, inReplyTo: " ", date: date, server: server})
}

func (e *thEnv) sentDetected(id int64) int {
	e.t.Helper()
	recs, err := e.st.AuditQuery(context.Background(), store.AuditFilter{Operation: OpSentDetected})
	if err != nil {
		e.t.Fatal(err)
	}
	n := 0
	for _, r := range recs {
		for _, tg := range r.Targets {
			if tg == "draft:"+strconv.FormatInt(id, 10) {
				n++
			}
		}
	}
	return n
}

// B1 nachgestellt: S gesendet zum Zeitpunkt t0, D (kind new, gleiche
// Empfänger, gleicher Betreff, gleicher Text) 6 Minuten später angelegt und
// abgelegt → D bleibt offen, pushed, kein drafts.sent_detected. Danach
// Kopie weg → missing, nach copy_gone_after abandoned wie bisher.
func TestA14B1OlderMailDoesNotCloseNewDraft(t *testing.T) {
	e := newThEnv(t)
	t0 := e.now
	e.a14Sent(sjSubject, sjOwn, t0, time.Time{})
	e.now = t0.Add(6 * time.Minute)
	d := e.draftTo(KindNew, sjOwn, sjTo, sjSubject, true)
	e.now = e.now.Add(7 * time.Second)
	rep := e.check()
	got := e.draft(d.ID)
	if got.Status != string(StatusDraft) || got.RemoteState != RemotePushed || len(rep.SentDraftIDs) != 0 || e.sentDetected(d.ID) != 0 {
		t.Fatalf("draft = %s/%s, report %+v", got.Status, got.RemoteState, rep)
	}
	e.dropCopy(got)
	if rep := e.check(); rep.Missing != 1 || len(rep.SentDraftIDs) != 0 {
		t.Fatalf("missing run = %+v", rep)
	}
	e.now = e.now.Add(25 * time.Hour)
	if rep := e.check(); rep.CopyGone != 1 || len(rep.SentDraftIDs) != 0 {
		t.Fatalf("copy gone run = %+v", rep)
	}
	if got := e.draft(d.ID); got.Status != string(StatusAbandoned) {
		t.Fatalf("status = %s", got.Status)
	}
}

// Toleranz: Serverzeit created_at − 90 s → gesendet; − 3 min → offen.
func TestA14Tolerance(t *testing.T) {
	for _, c := range []struct {
		before time.Duration
		sent   bool
	}{{90 * time.Second, true}, {3 * time.Minute, false}} {
		t.Run(c.before.String(), func(t *testing.T) {
			e := newThEnv(t)
			d := e.draftTo(KindNew, sjOwn, sjTo, sjSubject, true)
			at := d.CreatedAt.Add(-c.before)
			id := e.a14Sent(sjSubject, sjOwn, at, at)
			rep := e.check()
			got := e.draft(d.ID)
			if (got.Status == string(StatusSentByHuman)) != c.sent || (c.sent && (got.SentMessageID != id || rep.SentByFallback != 1)) {
				t.Fatalf("draft = %s, report %+v", got.Status, rep)
			}
		})
	}
}

// Bestand: Entwurf t0, Versand t0 + 2 min (gleichlautend, neue Message-ID),
// drafts.update t0 + 3 min → sent_by_human über den Rückfall.
func TestA14SentThenUpdated(t *testing.T) {
	e := newThEnv(t)
	t0 := e.now
	d := e.draftTo(KindNew, sjOwn, sjTo, sjSubject, true)
	sent := e.a14Sent(sjSubject, sjOwn, t0.Add(2*time.Minute), time.Time{})
	e.now = t0.Add(3 * time.Minute)
	c := ContentOf(e.draft(d.ID))
	c.BodyMarkdown, c.BodyText = sjOwn+" schön", sjOwn+" schön"
	if _, err := e.svc.Update(context.Background(), d.ID, c, ""); err != nil {
		t.Fatal(err)
	}
	rep := e.check()
	if got := e.draft(d.ID); got.Status != string(StatusSentByHuman) || got.SentMessageID != sent || rep.SentByFallback != 1 {
		t.Fatalf("draft = %s, report %+v", got.Status, rep)
	}
}

// Verlauf und Betreff: Kopie weg, passende gesendete Nachricht mit
// Serverzeit vor U → nicht zugeordnet; nach U → zugeordnet wie bisher.
func TestA14ThreadAndSubjectLowerBound(t *testing.T) {
	for _, c := range []struct {
		name  string
		shift time.Duration
		hit   bool
	}{{"before", -10 * time.Minute, false}, {"after", 10 * time.Minute, true}} {
		t.Run("thread "+c.name, func(t *testing.T) {
			e := newThEnv(t)
			d := e.draftOf(KindReply, thOwn, true)
			e.dropCopy(d)
			e.send(thSent{date: d.CreatedAt.Add(c.shift)})
			rep := e.check()
			if (rep.SentByThread == 1) != c.hit || (e.status(d) == string(StatusSentByHuman)) != c.hit {
				t.Fatalf("report = %+v, status %s", rep, e.status(d))
			}
		})
		t.Run("subject "+c.name, func(t *testing.T) {
			e := newThEnv(t)
			d := e.draftTo(KindNew, sjOwn, sjTo, sjSubject, true)
			e.dropCopy(d)
			e.a14Sent(sjSubject, sjOwn+sjAdded, d.CreatedAt.Add(c.shift), time.Time{})
			rep := e.check()
			if (rep.SentBySubject == 1) != c.hit || (e.status(d) == string(StatusSentByHuman)) != c.hit {
				t.Fatalf("report = %+v, status %s", rep, e.status(d))
			}
		})
	}
}

// Serverzeit fehlt (0) → es gilt Date, ein Fall je Seite der Grenze; die
// Serverzeit geht Date vor (Date nach U, Serverzeit davor → nicht
// zugeordnet; Date davor, Serverzeit nach U → zugeordnet).
func TestA14ServerTimeOrDate(t *testing.T) {
	for _, c := range []struct {
		name         string
		date, server time.Duration
		none, sent   bool
	}{
		{"no server time, date before", -5 * time.Minute, 0, true, false},
		{"no server time, date after", time.Minute, 0, true, true},
		{"server time before, date after", time.Minute, -5 * time.Minute, false, false},
		{"server time after, date before", -5 * time.Minute, time.Minute, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newThEnv(t)
			d := e.draftTo(KindNew, sjOwn, sjTo, sjSubject, true)
			msg := sentMsg{messageID: "s-" + c.name + "@example.org", subject: sjSubject, from: "demo@example.org", to: sjTo,
				date: d.CreatedAt.Add(c.date), text: sjOwn, noServer: c.none}
			if !c.none {
				msg.server = d.CreatedAt.Add(c.server)
			}
			e.m.put("sent", msg)
			rep := e.check()
			if (e.status(d) == string(StatusSentByHuman)) != c.sent {
				t.Fatalf("status = %s, report %+v", e.status(d), rep)
			}
		})
	}
}

// Wege „ersetzt“ und „geplant“: eine Nachricht mit Serverzeit vor U wird
// nicht zugeordnet (beide haben schon strengere Grenzen; kein Umbau).
func TestA14ReplacedAndScheduledLowerBound(t *testing.T) {
	t.Run("replaced", func(t *testing.T) {
		e := newThEnv(t)
		d := e.draftOf(KindReply, thOwn, true)
		e.dropCopy(d)
		at := d.CreatedAt.Add(-10 * time.Minute)
		e.send(thSent{text: thRewritten, date: at})
		ctx := context.Background()
		for i := 0; i < 2; i++ {
			before, err := e.svc.MissingDrafts(ctx, e.acc)
			if err != nil {
				t.Fatal(err)
			}
			rep, err := e.svc.CheckAfterSync(ctx, e.acc, CheckOptions{MissingBefore: before})
			if err != nil || rep.ReplacedInThread != 0 || len(rep.SentDraftIDs) != 0 {
				t.Fatalf("run %d = %+v, %v", i, rep, err)
			}
		}
		if e.status(d) != string(StatusDraft) {
			t.Fatalf("status = %s", e.status(d))
		}
	})
	t.Run("scheduled", func(t *testing.T) {
		e := newThEnv(t)
		d := e.draftOf(KindReply, thOwn, true)
		e.dropCopy(d)
		e.schedule(d.CreatedAt.Add(-10*time.Minute), "Re: Abrechnung", thOwn, thAnna, "", "")
		rep := e.check()
		if rep.Scheduled != 0 || rep.SentByScheduled != 0 || len(rep.SentDraftIDs) != 0 || e.status(d) != string(StatusDraft) {
			t.Fatalf("report = %+v, status %s", rep, e.status(d))
		}
	})
}

// --- Vorlagedatum (B2, W1 der Gegenprüfung von A13) ---

// a14Held legt einen gehaltenen Entwurf (kind new, sj*) an.
func (e *thEnv) a14Held(until time.Time) store.Draft {
	e.t.Helper()
	r, err := e.svc.Create(context.Background(), NewDraft{AccountID: e.acc, Kind: KindNew, CreatedBy: "key:agent", HoldUntil: until,
		Content: Content{To: sjTo, Subject: sjSubject, BodyMarkdown: sjOwn, BodyText: sjOwn}})
	if err != nil {
		e.t.Fatal(err)
	}
	return r.Draft
}

// a14Release legt den fälligen Entwurf ab (push=true) oder lässt die
// Ablage scheitern (push_failed) und beendet das Halten wie pushOne.
func (e *thEnv) a14Release(d store.Draft, push bool) {
	e.t.Helper()
	ctx := context.Background()
	d = e.draft(d.ID)
	if !HoldDue(d, e.now) {
		e.t.Fatalf("hold not due: %+v", d.Hold)
	}
	h := *d.Hold
	outcome := HoldOutcomePushFailed
	if push {
		e.pushAt(d, e.now)
		outcome = HoldOutcomePushed
	} else if err := e.svc.NotePush(ctx, d.AccountID, d.ID, PushNotePushFailed); err != nil {
		e.t.Fatal(err)
	}
	if err := e.svc.ReleaseHold(ctx, d.ID, h, outcome); err != nil {
		e.t.Fatal(err)
	}
}

// W1 nachgestellt: Entwurf mit Vorlagedatum, während des Haltens
// gleichlautende Mail gesendet, Ablage am Zeitpunkt gelingt → offen,
// pushed, kein sent_detected; auch nach einem weiteren Lauf und nach einer
// erzwungenen Neuprüfung (UIDVALIDITY des Gesendet-Ordners). Dasselbe mit
// scheiternder Ablage → offen.
func TestA14HeldSentDuringHold(t *testing.T) {
	for _, push := range []bool{true, false} {
		name := "push_failed"
		if push {
			name = "pushed"
		}
		t.Run(name, func(t *testing.T) {
			e := newThEnv(t)
			until := e.now.Add(time.Hour)
			d := e.a14Held(until)
			e.now = e.now.Add(10 * time.Minute)
			e.a14Sent(sjSubject, sjOwn, e.now, time.Time{})
			if rep := e.check(); len(rep.SentDraftIDs) != 0 {
				t.Fatalf("run while held = %+v", rep)
			}
			e.now = until.Add(time.Minute)
			e.a14Release(d, push)
			got := e.draft(d.ID)
			if got.Hold != nil || !got.HoldEnded.Equal(e.now.Truncate(time.Second)) {
				t.Fatalf("hold = %+v, ended %v", got.Hold, got.HoldEnded)
			}
			wantRemote := RemotePushed
			if !push {
				wantRemote = RemotePending
			}
			for i := 0; i < 3; i++ {
				if i == 2 {
					e.exec(`UPDATE mailboxes SET uidvalidity = 7 WHERE id = ?`, e.m.boxes["sent"])
				}
				rep := e.check()
				got := e.draft(d.ID)
				if got.Status != string(StatusDraft) || got.RemoteState != wantRemote || len(rep.SentDraftIDs) != 0 || e.sentDetected(d.ID) != 0 {
					t.Fatalf("run %d: %s/%s, report %+v", i, got.Status, got.RemoteState, rep)
				}
				e.now = e.now.Add(time.Minute)
			}
		})
	}
}

// Halten aufgehoben statt abgelaufen → gleiche Untergrenze (Ende = Zeitpunkt
// des Aufhebens).
func TestA14HeldLifted(t *testing.T) {
	e := newThEnv(t)
	d := e.a14Held(e.now.Add(48 * time.Hour))
	e.now = e.now.Add(10 * time.Minute)
	e.a14Sent(sjSubject, sjOwn, e.now, time.Time{})
	e.now = e.now.Add(20 * time.Minute)
	if _, err := e.svc.UpdateHold(context.Background(), d.ID, ContentOf(e.draft(d.ID)), "", &HoldChange{Lift: true}); err != nil {
		t.Fatal(err)
	}
	got := e.draft(d.ID)
	if got.Hold != nil || !got.HoldEnded.Equal(e.now) {
		t.Fatalf("hold = %+v, ended %v", got.Hold, got.HoldEnded)
	}
	e.pushAt(got, e.now)
	for i := 0; i < 2; i++ {
		if rep := e.check(); len(rep.SentDraftIDs) != 0 || e.status(d) != string(StatusDraft) {
			t.Fatalf("run %d = %+v", i, rep)
		}
	}
}

// Mail nach dem Ende des Haltens gesendet → wird wie bisher erkannt; mit
// dem Schließen endet der Vermerk.
func TestA14HeldSentAfterEnd(t *testing.T) {
	e := newThEnv(t)
	until := e.now.Add(time.Hour)
	d := e.a14Held(until)
	e.now = until.Add(time.Minute)
	e.a14Release(d, true)
	e.now = e.now.Add(5 * time.Minute)
	sent := e.a14Sent(sjSubject, sjOwn, e.now, time.Time{})
	rep := e.check()
	got := e.draft(d.ID)
	if got.Status != string(StatusSentByHuman) || got.SentMessageID != sent || rep.SentByFallback != 1 {
		t.Fatalf("draft = %s, report %+v", got.Status, rep)
	}
	if !got.HoldEnded.IsZero() {
		t.Fatalf("hold end note left after close: %v", got.HoldEnded)
	}
}

// Fälliges, noch nicht beendetes Halten (F1): Vermerk gültig bis + 1 h,
// gleichlautende Mail bei + 10 min, Uhr auf + 2 h, der Push lief in diesem
// Lauf nicht (bzw. kehrte bei settling ohne Freigabe zurück: derselbe Stand)
// → offen, kein sent_detected; nach dem nächsten Lauf mit Ablage weiter
// offen.
func TestA14HoldDueNotReleased(t *testing.T) {
	e := newThEnv(t)
	until := e.now.Add(time.Hour)
	d := e.a14Held(until)
	e.a14Sent(sjSubject, sjOwn, e.now.Add(10*time.Minute), time.Time{})
	e.now = e.now.Add(2 * time.Hour)
	if got := e.draft(d.ID); !HoldDue(got, e.now) || Held(got, e.now) {
		t.Fatalf("hold not due: %+v", got.Hold)
	}
	if rep := e.check(); len(rep.SentDraftIDs) != 0 || e.status(d) != string(StatusDraft) || e.sentDetected(d.ID) != 0 {
		t.Fatalf("run with due hold = %+v", rep)
	}
	e.a14Release(d, true)
	for i := 0; i < 2; i++ {
		e.now = e.now.Add(time.Minute)
		if rep := e.check(); len(rep.SentDraftIDs) != 0 || e.status(d) != string(StatusDraft) || e.sentDetected(d.ID) != 0 {
			t.Fatalf("run %d after release = %+v", i, rep)
		}
	}
}

// Teil 0 (c), K2: Ein neues Vorlagedatum zwischen Lesen (pushOne) und
// Freigeben bleibt erhalten; kein Ende wird vermerkt; das Audit nennt den
// Ausgang wie bisher.
func TestA14ReleaseKeepsNewHoldNoEnd(t *testing.T) {
	e := newThEnv(t)
	until := e.now.Add(time.Hour)
	d := e.a14Held(until)
	e.now = until.Add(time.Minute)
	old := *e.draft(d.ID).Hold
	// Neues Datum (über den Dienst, wie drafts.update eines Agenten).
	ctx := context.Background()
	next := e.now.Add(24 * time.Hour)
	if _, err := e.svc.UpdateHold(ctx, d.ID, ContentOf(e.draft(d.ID)), "", &HoldChange{Until: next}); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.ReleaseHold(ctx, d.ID, old, HoldOutcomePushFailed); err != nil {
		t.Fatal(err)
	}
	got := e.draft(d.ID)
	if got.Hold == nil || !got.Hold.Until.Equal(next.Truncate(time.Second)) || !got.HoldEnded.IsZero() {
		t.Fatalf("hold = %+v, ended %v", got.Hold, got.HoldEnded)
	}
	if r, ok := e.lastAudit(OpHoldReleased); !ok || r.Reason != HoldOutcomePushFailed {
		t.Fatalf("audit = %+v", r)
	}
	// Derselbe Vermerk wie gelesen: gelöscht, Ende vermerkt.
	e.now = next.Add(time.Minute)
	cur := *e.draft(d.ID).Hold
	if err := e.svc.ReleaseHold(ctx, d.ID, cur, HoldOutcomePushFailed); err != nil {
		t.Fatal(err)
	}
	if got := e.draft(d.ID); got.Hold != nil || !got.HoldEnded.Equal(e.now) {
		t.Fatalf("after release: hold %+v, ended %v", got.Hold, got.HoldEnded)
	}
}
