package ops

import (
	"testing"
	"time"
	_ "time/tzdata" // Europe/Berlin auch ohne Zeitzonendaten des Systems

	"github.com/KNUFFIXX/postkauz/internal/drafts"
)

// A14 Teil 0 (b), K1: JJJJ-MM-TT ist 06:00 Uhr Wanduhr dieses Tages, auch
// an den Sonntagen mit Zeitumstellung (sonst Mitternacht plus sechs
// Stunden: 07:00 im März, 05:00 im Oktober).
func TestA14HoldDateWallClock(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		date string
		now  time.Time
	}{
		{"2027-03-28", time.Date(2027, 3, 20, 9, 0, 0, 0, time.UTC)},
		{"2026-10-25", time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC)},
	} {
		v := c.date
		hc, err := parseHoldUntil(&v, berlin, c.now)
		if err != nil {
			t.Fatalf("%s: %v", c.date, err)
		}
		local := hc.Until.In(berlin)
		if local.Format("2006-01-02") != c.date || local.Hour() != drafts.HoldDateHour || local.Minute() != 0 {
			t.Fatalf("%s: until = %s (local %s)", c.date, hc.Until, local)
		}
	}
	// Datum in der Vergangenheit bleibt ein Eingabefehler.
	v := "2026-10-25"
	if _, err := parseHoldUntil(&v, berlin, time.Date(2026, 10, 26, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("past date accepted")
	}
}

// A14 Teil 1 (b) über den Pusher: Die Ablage am Zeitpunkt vermerkt das Ende
// des Haltens (draft_hold_ended), Aufheben ebenso; vor dem Zeitpunkt nicht.
func TestA14HoldEndNoteThroughPush(t *testing.T) {
	e := newHoldEnv(t)
	out := e.create(t, assistant, map[string]any{"hold_until": e.at(time.Hour)})
	if d := e.draft(t, out.DraftID); !d.HoldEnded.IsZero() {
		t.Fatalf("end note while held: %v", d.HoldEnded)
	}
	e.clock = e.clock.Add(time.Hour + time.Minute)
	if rep := e.push(t); rep.Pushed != 1 {
		t.Fatalf("push = %+v", rep)
	}
	d := e.draft(t, out.DraftID)
	if d.Hold != nil || !d.HoldEnded.Equal(e.clock) || d.RemoteState != drafts.RemotePushed {
		t.Fatalf("after push: hold %+v ended %v remote %s", d.Hold, d.HoldEnded, d.RemoteState)
	}
	if n, _ := e.st.QueryIntForTest(`SELECT count(*) FROM meta WHERE key = 'draft_hold_ended/' || ?`, out.DraftID); n != 1 {
		t.Fatalf("end notes = %d", n)
	}
	// Aufheben eines zweiten Entwurfs vermerkt das Ende zum Zeitpunkt des
	// Aufhebens.
	two := e.create(t, assistant, map[string]any{"hold_until": e.at(48 * time.Hour), "subject": "Zweiter Termin"})
	e.clock = e.clock.Add(10 * time.Minute)
	e.must(t, assistant, "drafts.update", map[string]any{"draft_id": two.DraftID, "hold_until": ""})
	if d := e.draft(t, two.DraftID); d.Hold != nil || !d.HoldEnded.Equal(e.clock) {
		t.Fatalf("lifted: hold %+v ended %v", d.Hold, d.HoldEnded)
	}
}
