package ops

import (
	"bytes"
	"context"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/KNUFFIXX/postkauz/internal/drafts"
)

// Teil 5 (a): Der Entwurf ist gespeichert; scheitert danach jedes Lesen für
// die Antwort (hier: beendeter Kontext), bleibt sie ein Erfolg mit draft_id
// ohne diese Teile. Ins Log geht je Teil eine Zeile ohne Inhalt.
func TestA17ReadErrorsAfterSavingAreLogged(t *testing.T) {
	e := newHoldEnv(t)
	orig := e.addOriginalAt(t, 77, "a17-orig@example.org", "Anna Beispiel <anna@example.org>", "Termin",
		"From: Anna Beispiel <anna@example.org>\r\nTo: Demo <demo@example.org>\r\nMessage-ID: <a17-orig@example.org>\r\nSubject: Termin\r\n\r\nText")
	out := e.must(t, assistant, "drafts.create", map[string]any{"kind": "reply", "in_reply_to": orig, "signature": true, "subject": "Ganz anders",
		"to": []string{"b@example.org"}, "body_markdown": "Geheimer Text"}).(DraftsWriteOutput)
	if !slices.Contains(out.Warnings, SubjectDiffersWarning) || out.Original == nil || out.Preview.Text == "" {
		t.Fatalf("precondition: %+v", out)
	}
	d := e.draft(t, out.DraftID)
	var buf bytes.Buffer
	o := newDraftOps(e.deps)
	o.log = slog.New(slog.NewJSONHandler(&buf, nil))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := o.writeOutput(ctx, "demo", drafts.Result{Draft: d, To: drafts.StatusDraft, Changed: true}, nil, false)
	if err != nil {
		t.Fatalf("writeOutput: %v", err)
	}
	if got.DraftID != out.DraftID || slices.Contains(got.Warnings, SubjectDiffersWarning) || got.ThreadInTrash != nil ||
		got.Preview.Text != "" || got.Original != nil || !slices.Contains(got.Notes, PreviewMissingNote) {
		t.Fatalf("out = %+v", got)
	}
	log := buf.String()
	for _, what := range []string{"preview text", "subject", "thread_in_trash", "similar_sent"} {
		if strings.Count(log, `"`+what+` check failed","draft_id":`+itoa(out.DraftID)+`,"error_kinds":`) != 1 {
			t.Errorf("no single line for %s: %s", what, log)
		}
	}
	if strings.Contains(log, "Geheim") || strings.Contains(log, "anders") {
		t.Errorf("content in the log: %s", log)
	}
}
