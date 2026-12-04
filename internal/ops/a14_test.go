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
