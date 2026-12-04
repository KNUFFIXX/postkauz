package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/ops"
)

// A09 Teil 1: draft show nennt bei sent_by_human die im Mailprogramm
// ergänzten Empfänger (closed_note), sonst keine Zeile „closed:“.
func TestA09CLIShowsRecipientsAdded(t *testing.T) {
	var b bytes.Buffer
	d := ops.DraftDetail{DraftID: 7, Kind: "reply", Account: "demo", Status: "sent_by_human", Remote: "missing",
		ClosedAt: "2026-11-17T10:00:00Z", ClosedNote: ops.RecipientsAddedNote(1)}
	if err := renderDraftShow(&b, d); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "closed:      2026-11-17T10:00:00Z, sent: recipients added in the mail client (1)\n") {
		t.Fatalf("draft show:\n%s", b.String())
	}
	b.Reset()
	d.ClosedNote = ""
	if err := renderDraftShow(&b, d); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "closed:") {
		t.Fatalf("draft show without note:\n%s", b.String())
	}
}

// A09 Teil 2 (b): Hat die Papierkorb-Aktion die Kopie nicht verschoben,
// nennt draft show das statt „queued for the trash“.
func TestA09CLIShowsSupersedeNotMoved(t *testing.T) {
	var b bytes.Buffer
	if err := renderDraftShow(&b, ops.DraftDetail{DraftID: 3, Kind: "reply", Account: "demo", Status: "abandoned", Remote: "pushed",
		ClosedAt: "2026-11-17T10:00:00Z", ClosedReason: "superseded_by_draft", SupersededByDraftID: 5, SupersedeActionID: 12,
		ClosedNote: ops.SupersedeNotMovedNote(12)}); err != nil {
		t.Fatal(err)
	}
	s := b.String()
	if !strings.Contains(s, "superseded by draft 5; copy still in the Drafts folder; action 12 did not move it (remove with drafts.cleanup_copies)\n") ||
		strings.Contains(s, "queued for the trash") {
		t.Fatalf("draft show:\n%s", s)
	}
}

// A14 Teil 2 (a): draft show nennt den Erkennungsweg.
func TestA14CLIShowsSentDetectedBy(t *testing.T) {
	var b bytes.Buffer
	d := ops.DraftDetail{DraftID: 7, Kind: "new", Account: "demo", Status: "sent_by_human", Remote: "pushed",
		ClosedAt: "2026-12-01T10:00:00Z", SentDetectedBy: "fallback"}
	if err := renderDraftShow(&b, d); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "closed:      2026-12-01T10:00:00Z, sent (detected by fallback)\n") {
		t.Fatalf("draft show:\n%s", b.String())
	}
	b.Reset()
	d.SentDetectedBy, d.ClosedNote = ops.SentByMarkSent, ""
	if err := renderDraftShow(&b, d); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "closed:      2026-12-01T10:00:00Z, sent (marked by the human)\n") {
		t.Fatalf("draft show:\n%s", b.String())
	}
}

// A14 Teil 2 (b): draft show nennt copy_trashed.
func TestA14CLIShowsCopyTrashed(t *testing.T) {
	var b bytes.Buffer
	d := ops.DraftDetail{DraftID: 8, Kind: "new", Account: "demo", Status: "abandoned", Remote: "missing",
		ClosedAt: "2026-12-01T10:00:00Z", ClosedReason: drafts.ReasonCopyTrashed}
	if err := renderDraftShow(&b, d); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "closed:      2026-12-01T10:00:00Z, abandoned: the copy in the Drafts folder was moved to the trash "+
		"in the mail client (copy_trashed); no sent message was detected\n") {
		t.Fatalf("draft show:\n%s", b.String())
	}
}

// A14 Teil 2 (b): die Zeile des Syncs nennt copy_trashed.
func TestA14CLISyncLineCopyTrashed(t *testing.T) {
	var b bytes.Buffer
	renderDraftCheck(&b, &drafts.CheckReport{CopyTrashed: 1, CopyTrashedDraftIDs: []int64{7}})
	if !strings.Contains(b.String(), "1 with the copy moved to the trash in the mail client, now abandoned (copy_trashed; draft 7)") {
		t.Fatalf("sync line: %s", b.String())
	}
}
