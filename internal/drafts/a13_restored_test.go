package drafts

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A13 Teil 3 (b), Befund B6: Eine frühere eigene Kopie, die PostKauz mit
// draft_update in den Papierkorb gelegt hat, kommt mit denselben Bytes unter
// neuer UID zurück (der Mensch hat die Konversation im Mailprogramm aus dem
// Papierkorb geholt). Sie ist zurückgeholt: Vermerk, Audit genau einmal,
// nie wieder Ziel, remote_previous unverändert, keine Übernahme.

// restoredScenario: Entwurf mit früherer Kopie u1 (Text eins) und
// aktueller Kopie u2; die Aktion draft_update hat u1 in den Papierkorb
// gelegt; danach liegt u1 mit denselben Bytes als u3 wieder im
// Entwürfe-Ordner.
func restoredScenario(t *testing.T) (e *cuEnv, d store.Draft, u1, u2, u3 int64) {
	t.Helper()
	e = newCuEnv(t)
	d = e.newDraft("Abrechnung")
	u1 = e.push(d, "eins", true)
	d = e.update(d, "Abrechnung neu")
	u2 = e.push(d, "zwei", true)
	e.run()
	if e.inDrafts(u1) || len(e.remote.moves) != 1 {
		t.Fatalf("u1 still in Drafts, moves %v", e.remote.moves)
	}
	if _, err := e.svc.RetryCleanup(context.Background(), e.acc); err != nil {
		t.Fatal(err)
	}
	e.m.put("drafts", sentMsg{messageID: d.MessageIDHeader, subject: "Abrechnung", from: "demo@example.org", text: "eins", date: e.now,
		draftFlag: true})
	u3 = int64(e.m.uid[e.m.boxes["drafts"]])
	e.exec(`UPDATE message_mailboxes SET content_loaded = 1 WHERE mailbox_id = ? AND uid = ?`, e.m.boxes["drafts"], u3)
	return e, e.draft(d.ID), u1, u2, u3
}

func (e *cuEnv) restoredEvents() []map[string]any {
	e.t.Helper()
	recs, err := e.st.AuditQuery(context.Background(), store.AuditFilter{Operation: OpRemoteCheck})
	if err != nil {
		e.t.Fatal(err)
	}
	var out []map[string]any
	for _, r := range recs {
		if r.Reason != ReasonRestored {
			continue
		}
		var p map[string]any
		_ = json.Unmarshal(r.ParamsRedacted, &p)
		out = append(out, p)
	}
	return out
}

func TestA13RestoredCopy(t *testing.T) {
	e, d, u1, u2, u3 := restoredScenario(t)
	ctx := context.Background()
	prevBefore := e.draft(d.ID).RemotePrevious
	for range 3 {
		if _, err := e.svc.RetryCleanup(ctx, e.acc); err != nil {
			t.Fatal(err)
		}
		e.run()
		if rep := e.check(); rep.TakenOver != 0 {
			t.Fatalf("check = %+v", rep)
		}
	}
	if len(e.remote.moves) != 1 {
		t.Fatalf("moved again: %v", e.remote.moves)
	}
	if !e.inDrafts(u3) || !e.inDrafts(u2) {
		t.Fatalf("drafts folder: u2 %v u3 %v", e.inDrafts(u2), e.inDrafts(u3))
	}
	got := e.draft(d.ID)
	if got.RemoteState != RemotePushed || got.RemoteUID != u2 || len(got.RemotePrevious) != len(prevBefore) ||
		got.RemotePrevious[0].UID != u1 {
		t.Fatalf("draft = %s uid %d prev %+v", got.RemoteState, got.RemoteUID, got.RemotePrevious)
	}
	evs := e.restoredEvents()
	if len(evs) != 1 || evs[0]["old_uid"] != float64(u1) || evs[0]["new_uid"] != float64(u3) || evs[0]["draft_id"] != float64(d.ID) {
		t.Fatalf("restored events = %v", evs)
	}
	r, ok, err := e.st.RestoredOf(ctx, store.RemoteCopy{MailboxID: e.m.boxes["drafts"], UIDValidity: 1, UID: u1})
	if err != nil || !ok || r.UID != u3 || r.DraftID != d.ID {
		t.Fatalf("note = %+v %v %v", r, ok, err)
	}
	prev, err := e.svc.PreviousCopyStates(ctx, got)
	if err != nil || len(prev) != 1 || prev[0].State != PrevRestored || prev[0].UID != u3 || prev[0].OldUID != u1 {
		t.Fatalf("states = %+v %v", prev, err)
	}
	// Vorrang vor kept: zuletzt vom Menschen geändert.
	e.exec(`UPDATE drafts SET updated_by = 'cli' WHERE id = ?`, d.ID)
	if prev, _ := e.svc.PreviousCopyStates(ctx, e.draft(d.ID)); len(prev) != 1 || prev[0].State != PrevRestored {
		t.Fatalf("states with the human's change = %+v", prev)
	}
	e.exec(`UPDATE drafts SET updated_by = created_by WHERE id = ?`, d.ID)
	if ids, err := e.st.RestoredDraftIDs(ctx, e.acc); err != nil || len(ids) != 1 || ids[0] != d.ID {
		t.Fatalf("restored drafts = %v %v", ids, err)
	}
	// discard: die aktuelle Kopie geht in den Papierkorb, die
	// zurückgeholte bleibt liegen (übersprungen).
	res, err := e.svc.Discard(ctx, DiscardRequest{ID: d.ID, KeyID: cuKey})
	if err != nil {
		t.Fatal(err)
	}
	if res.Copies != 1 || res.Skipped != 1 {
		t.Fatalf("discard = %+v", res)
	}
	e.run()
	if e.inDrafts(u2) || !e.inDrafts(u3) {
		t.Fatalf("after discard: u2 %v u3 %v", e.inDrafts(u2), e.inDrafts(u3))
	}
	// Geschlossen: die Einordnung nennt die zurückgeholte Kopie weiter.
	closed := e.draft(d.ID)
	if prev, err := e.svc.PreviousCopyStates(ctx, closed); err != nil || len(prev) != 1 || prev[0].State != PrevRestored {
		t.Fatalf("closed states = %+v %v", prev, err)
	}
	// Die Kopie unter der neuen UID verschwindet: der Vermerk endet.
	e.exec(`DELETE FROM message_mailboxes WHERE mailbox_id = ? AND uid = ?`, e.m.boxes["drafts"], u3)
	if _, err := e.svc.RetryCleanup(ctx, e.acc); err != nil {
		t.Fatal(err)
	}
	if n := e.count(`SELECT count(*) FROM meta WHERE key LIKE 'draft_restored/%'`); n != 0 {
		t.Fatalf("notes left: %d", n)
	}
}

// Ein Vermerk mit ungültigem UID-Teil im Schlüssel wird übergangen.
func TestA13RestoredInvalidKey(t *testing.T) {
	e := newCuEnv(t)
	ctx := context.Background()
	e.exec(`INSERT INTO meta(key, value) VALUES ('draft_restored/3/1/99999999999', '{"uid": 5, "draft_id": 1}'),
		('draft_restored/3/1/0', '{"uid": 5, "draft_id": 1}'), ('draft_restored/3/1/x', '{"uid": 5, "draft_id": 1}'),
		('draft_restored/3/1/7', '{"uid": 0, "draft_id": 1}')`)
	if list, err := e.st.RestoredCopies(ctx); err != nil || len(list) != 0 {
		t.Fatalf("notes = %+v %v", list, err)
	}
}
