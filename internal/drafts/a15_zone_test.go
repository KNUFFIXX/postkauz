package drafts

import (
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A15 Teil 1 (b): Ablehnungen und Notizen mit Zeit folgen OutputZone; ohne
// Zone bleiben sie wie bisher (UTC mit „Z“). Der gespeicherte Text
// (FailedAt) bleibt UTC.
func TestA15ZoneInTexts(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 7, 15, 10, 30, 0, 0, time.UTC)
	d := store.Draft{ID: 4, Hold: &store.DraftHold{Until: at}}
	sc := store.Scheduled{At: at, State: store.ScheduledActive}
	a := &store.PushAttempt{FailedAt: "2026-01-15T10:30:00Z"}
	for _, c := range []struct {
		loc                  *time.Location
		summer, winter, held string
	}{
		{nil, "2026-07-15T10:30:00Z", "2026-01-15T10:30:00Z", "2026-07-15T10:30:00Z"},
		{berlin, "2026-07-15T12:30:00+02:00", "2026-01-15T11:30:00+01:00", "2026-07-15T12:30:00+02:00"},
	} {
		s := &Service{OutputZone: c.loc}
		if got := s.heldText(d); got != c.held {
			t.Errorf("heldText = %q", got)
		}
		if err := s.humanHoldDenied(d); !strings.Contains(err.Error(), "until "+c.held+";") {
			t.Errorf("humanHoldDenied = %v", err)
		}
		if err := s.scheduledDenied(4, sc); !strings.Contains(err.Error(), "for "+c.summer+" ") {
			t.Errorf("scheduledDenied = %v", err)
		}
		if got := AttemptFailureNoteIn(c.loc, a); !strings.Contains(got, "failed at "+c.winter+" (") {
			t.Errorf("AttemptFailureNoteIn = %q", got)
		}
	}
	if a.FailedAt != "2026-01-15T10:30:00Z" {
		t.Fatalf("stored text changed: %q", a.FailedAt)
	}
}

// „approval … ran out at“ folgt OutputZone; ohne Zone wie bisher.
func TestA15ZoneApprovalRanOut(t *testing.T) {
	berlin, _ := time.LoadLocation("Europe/Berlin")
	for _, loc := range []*time.Location{nil, berlin} {
		e := newEnv(t)
		e.svc.ApprovalTTL = time.Hour
		e.svc.OutputZone = loc
		p := e.reach(StatusPendingApproval)
		a, err := e.st.Approval(t.Context(), p.ApprovalID)
		if err != nil {
			t.Fatal(err)
		}
		e.now = e.now.Add(time.Hour)
		_, err = e.svc.Approve(t.Context(), p.ApprovalID, "Demo Operator", testMessageHash)
		want := "ran out at " + a.ExpiresAt.Format(time.RFC3339)
		if loc != nil {
			want = "ran out at " + a.ExpiresAt.In(loc).Format(time.RFC3339)
		}
		if ReasonOf(err) != ReasonApprovalExpired || !strings.Contains(err.Error(), want) {
			t.Fatalf("zone %v: %v, want %q", loc, err, want)
		}
	}
}
