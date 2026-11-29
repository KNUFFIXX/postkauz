package ops

import (
	"strings"
	"testing"
)

// A13 Teil 0 (c), N8: remote_note im Stand pending nach einer Änderung sagt
// „goes to the trash“ nur, wenn der Nachlauf nach der Ablage für den
// Entwurf gälte; sonst den Satz von kept.
func TestA13RemoteNotePendingKept(t *testing.T) {
	e, x := supEnv(t, assistantKey)
	e.exec(t, `UPDATE drafts SET remote_state = 'pending' WHERE id = 1`)
	note := func() string {
		t.Helper()
		g, err := execJSON(t, x, assistantKey, "drafts.get", `{"draft_id":1}`, false)
		if err != nil {
			t.Fatal(err)
		}
		return g.Output.(DraftDetail).RemoteNote
	}
	if n := note(); !strings.Contains(n, "once it is stored, the earlier copy (uid 9) goes to the trash") {
		t.Fatalf("own change: %q", n)
	}
	// Zuletzt vom Menschen geändert: der Nachlauf räumt nie auf.
	e.exec(t, `UPDATE drafts SET updated_by = 'cli' WHERE id = 1`)
	if n := note(); !strings.Contains(n, "the earlier copy (uid 9) stays in the Drafts folder; only the human removes it (draft cleanup)") ||
		strings.Contains(n, "goes to the trash") {
		t.Fatalf("changed by the human: %q", n)
	}
	// Freigegeben (ready): ebenso.
	e.exec(t, `UPDATE drafts SET updated_by = created_by, status = 'ready' WHERE id = 1`)
	if n := note(); !strings.Contains(n, "stays in the Drafts folder; only the human removes it") {
		t.Fatalf("ready: %q", n)
	}
}
