package ops

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A15 Teil 0 (c): Scheitert die Prüfung similar_sent, ist die Antwort
// trotzdem ein Erfolg mit draft_id, ohne Hinweis; ins Log geht ein Eintrag
// mit Entwurfs-ID und Fehlerart, kein Inhalt.
func TestA15SimilarSentErrorIsLogged(t *testing.T) {
	e := newHoldEnv(t)
	box := a14SentBox(t, e)
	a14PutSent(t, e, box, 1, "b@example.org", "Termin Dezember", a14Text, e.clock.Add(-time.Hour))
	out := e.create(t, assistant, map[string]any{"body_markdown": a14Text})
	if a14Similar(out.Warnings) == "" {
		t.Fatalf("precondition: warnings = %q", out.Warnings)
	}
	d := e.draft(t, out.DraftID)
	var buf bytes.Buffer
	o := newDraftOps(e.deps)
	o.log = slog.New(slog.NewJSONHandler(&buf, nil))
	o.similarSent = func(context.Context, store.Draft) (drafts.SimilarSentMessage, bool, error) {
		return drafts.SimilarSentMessage{}, false, errors.New("database is locked: secret subject")
	}
	got, err := o.writeOutput(context.Background(), "demo", drafts.Result{Draft: d, To: drafts.StatusDraft, Changed: true}, nil, false)
	if err != nil {
		t.Fatalf("writeOutput: %v", err)
	}
	if got.DraftID != out.DraftID || a14Similar(got.Warnings) != "" {
		t.Fatalf("out = %d, warnings %q", got.DraftID, got.Warnings)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], `"similar_sent check failed"`) ||
		!strings.Contains(lines[0], `"draft_id":`+itoa(out.DraftID)) || strings.Contains(lines[0], "secret") {
		t.Fatalf("log = %q", buf.String())
	}
	// Ohne Log (nil) kein Absturz.
	o.log = nil
	if _, err := o.writeOutput(context.Background(), "demo", drafts.Result{Draft: d, To: drafts.StatusDraft, Changed: true}, nil, false); err != nil {
		t.Fatal(err)
	}
}
