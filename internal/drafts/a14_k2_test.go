package drafts

import (
	"context"
	"testing"
	"time"
)

// A14 Teil 0 (c), K2: Ein neues Vorlagedatum zwischen Lesen (pushOne) und
// Freigeben bleibt erhalten; das Audit nennt den Ausgang wie bisher.
func TestA14ReleaseKeepsNewHold(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	until := e.now.Add(time.Hour)
	d := e.holdDraft("Re: Termin", until)
	e.now = until.Add(time.Minute)
	old := *e.draft(d.ID).Hold
	next := e.now.Add(24 * time.Hour)
	if _, err := e.svc.UpdateHold(ctx, d.ID, ContentOf(e.draft(d.ID)), "", &HoldChange{Until: next}); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.ReleaseHold(ctx, d.ID, old, HoldOutcomePushFailed); err != nil {
		t.Fatal(err)
	}
	got := e.draft(d.ID)
	if got.Hold == nil || !got.Hold.Until.Equal(next.Truncate(time.Second)) {
		t.Fatalf("hold = %+v", got.Hold)
	}
	if r, ok := e.lastAudit(OpHoldReleased); !ok || r.Reason != HoldOutcomePushFailed {
		t.Fatalf("audit = %+v", r)
	}
	// Derselbe Vermerk wie gelesen: gelöscht.
	e.now = next.Add(time.Minute)
	if err := e.svc.ReleaseHold(ctx, d.ID, *e.draft(d.ID).Hold, HoldOutcomePushFailed); err != nil {
		t.Fatal(err)
	}
	if got := e.draft(d.ID); got.Hold != nil {
		t.Fatalf("hold after release = %+v", got.Hold)
	}
}
