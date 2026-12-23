package drafts

import (
	"context"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A16 Teil 3 (d): Eine bekannte Gmail-Vorlage mit gleichem Betreff und
// jüngerem Datum gilt nicht als weiterbearbeitete Fassung.

func (e *thEnv) noteTemplates(ids ...int64) {
	e.t.Helper()
	if err := e.st.FinishTemplates(context.Background(), e.acc, store.TemplateOutcome{IDs: ids, Hits: len(ids)}, e.now, func(n int) audit.Event {
		return audit.Event{TS: e.now, ActorType: audit.ActorSystem, Operation: "templates.refresh", Result: audit.ResultOK}
	}); err != nil {
		e.t.Fatal(err)
	}
}

var a16None = []store.Addr{}

func (e *thEnv) template(to []store.Addr) int64 {
	return e.send(thSent{role: "drafts", inReplyTo: " ", subject: sjSubject, to: to, text: "Vorlagentext"})
}

func TestA16TemplateIsNoEditedVersion(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(e *thEnv)
		taken bool
	}{
		{"known template", func(e *thEnv) { e.noteTemplates(e.template(a16None)) }, false},
		{"not noted", func(e *thEnv) { e.template(a16None) }, true},
		{"noted, but with a recipient", func(e *thEnv) { e.noteTemplates(e.template(sjTo)) }, true},
		{"note older than 48 h", func(e *thEnv) {
			id := e.template(a16None)
			now := e.now
			e.now = now.Add(-store.TemplateMaxAge - time.Minute)
			e.noteTemplates(id)
			e.now = now
		}, true},
		{"edited version next to a template", func(e *thEnv) {
			e.noteTemplates(e.template(a16None))
			e.send(thSent{role: "drafts", inReplyTo: " ", subject: sjSubject, to: sjTo, text: sjOwn + sjAdded})
		}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newThEnv(t)
			d := e.draftTo(KindNew, sjOwn, sjTo, sjSubject, true)
			e.dropCopy(d)
			c.setup(e)
			rep := e.check()
			want := RemoteMissing
			if c.taken {
				want = RemoteTakenOver
			}
			if got := e.draft(d.ID); got.RemoteState != want || got.Status != string(StatusDraft) {
				t.Fatalf("draft = %s/%s, report %+v, want %s", got.Status, got.RemoteState, rep, want)
			}
			// Auch die Sicherung vor „Kopie weg“ sieht es so.
			e.now = e.now.Add(25 * time.Hour)
			if rep := e.check(); (rep.CopyGone == 1) == c.taken {
				t.Fatalf("after 25 h: %+v", rep)
			}
		})
	}
}

// Ein Entwurf, der nur wegen einer Vorlage taken_over war, wird im nächsten
// Lauf wieder nach den bestehenden Regeln eingeordnet; Antworten bleiben
// unverändert.
func TestA16TakenOverByTemplateRecovers(t *testing.T) {
	e := newThEnv(t)
	d := e.draftTo(KindNew, sjOwn, sjTo, sjSubject, true)
	e.dropCopy(d)
	id := e.template(a16None)
	if e.check(); e.draft(d.ID).RemoteState != RemoteTakenOver {
		t.Fatal("not taken over without a note")
	}
	e.noteTemplates(id)
	e.check()
	if got := e.draft(d.ID); got.RemoteState != RemoteMissing || got.EditedMessageID != 0 {
		t.Fatalf("draft = %s, edited %d", got.RemoteState, got.EditedMessageID)
	}

	r := newThEnv(t)
	d = r.draftOf(KindReply, thOwn, true)
	r.dropCopy(d)
	r.noteTemplates(r.send(thSent{role: "drafts", to: a16None, text: thOwn + " Nachtrag."}))
	if r.check(); r.draft(d.ID).RemoteState != RemoteTakenOver {
		t.Fatal("reply: rule changed")
	}
}
