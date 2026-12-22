package timefmt

import (
	"testing"
	"time"
	_ "time/tzdata"
)

// Ein Zeitpunkt im Winter und einer im Sommer, ohne Zone, mit UTC und mit
// einer Zone mit Sommerzeit.
func TestOutputs(t *testing.T) {
	t.Cleanup(func() { SetZone(nil) })
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	winter := time.Date(2026, 11, 30, 23, 40, 25, 0, time.UTC)
	summer := time.Date(2026, 7, 1, 23, 40, 25, 0, time.UTC)
	for _, tc := range []struct {
		name          string
		zone          *time.Location
		at            time.Time
		rfc, utc, day string
	}{
		{"none winter", nil, winter, "2026-11-30T23:40:25Z", "2026-11-30 23:40 UTC", "2026-11-30"},
		{"none summer", nil, summer, "2026-07-01T23:40:25Z", "2026-07-01 23:40 UTC", "2026-07-01"},
		{"UTC", time.UTC, winter, "2026-11-30T23:40:25Z", "2026-11-30 23:40 +00:00", "2026-11-30"},
		{"Berlin winter", berlin, winter, "2026-12-01T00:40:25+01:00", "2026-12-01 00:40 +01:00", "2026-12-01"},
		{"Berlin summer", berlin, summer, "2026-07-02T01:40:25+02:00", "2026-07-02 01:40 +02:00", "2026-07-02"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			SetZone(tc.zone)
			if got := RFC3339(tc.at); got != tc.rfc {
				t.Errorf("RFC3339 = %s, want %s", got, tc.rfc)
			}
			if got := UTCText(tc.at); got != tc.utc {
				t.Errorf("UTCText = %s, want %s", got, tc.utc)
			}
			if got := Format(tc.at, time.DateOnly); got != tc.day {
				t.Errorf("Format = %s, want %s", got, tc.day)
			}
			if got := ReformatRFC3339(tc.zone, tc.at.Format(time.RFC3339)); got != tc.rfc {
				t.Errorf("ReformatRFC3339 = %s, want %s", got, tc.rfc)
			}
			if !Out(tc.at).Equal(tc.at) || !Text(tc.at).Equal(tc.at) {
				t.Error("the zone changed the instant")
			}
			// Gespeicherter Text bleibt UTC, gleich welche Zone gilt.
			if got, want := StoredText(tc.at.In(berlin)), tc.at.Format("2006-01-02 15:04")+" UTC"; got != want {
				t.Errorf("StoredText = %s, want %s", got, want)
			}
		})
	}
}

func TestEmptyAndUnreadable(t *testing.T) {
	if got := RFC3339(time.Time{}); got != "" {
		t.Errorf("zero time = %q", got)
	}
	for _, s := range []string{"", "gestern"} {
		if got := ReformatRFC3339(time.UTC, s); got != s {
			t.Errorf("ReformatRFC3339(%q) = %q", s, got)
		}
	}
}
