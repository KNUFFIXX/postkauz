package ops

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A13 Teil 1: Entwurf mit Vorlagedatum (hold_until), über den Executor.

// holdEnv ist pushEnv mit einer gemeinsamen Uhr für Dienst und Pusher.
type holdEnv struct {
	*pushEnv
	clock time.Time
}

func newHoldEnv(t *testing.T) *holdEnv {
	t.Helper()
	e := &holdEnv{pushEnv: newPushEnv(t), clock: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}
	e.deps.Drafts.Now = func() time.Time { return e.clock }
	e.pusher.Now = func() time.Time { return e.clock }
	e.now = e.clock
	e.push(t) // Entwürfe der Umgebung zuerst ablegen
	return e
}

func (e *holdEnv) at(d time.Duration) string { return e.clock.Add(d).Format(time.RFC3339) }

func (e *holdEnv) create(t *testing.T, key policy.Key, extra map[string]any) DraftsWriteOutput {
	t.Helper()
	in := map[string]any{"kind": "new", "account": "demo", "to": []string{"b@example.org"}, "subject": "Termin Dezember",
		"body_markdown": "Hallo"}
	for k, v := range extra {
		in[k] = v
	}
	return e.must(t, key, "drafts.create", in).(DraftsWriteOutput)
}

func (e *holdEnv) holdEvents(t *testing.T, id int64) []store.AuditRecord {
	t.Helper()
	recs, err := e.st.AuditQuery(context.Background(), store.AuditFilter{Operation: drafts.OpHoldReleased})
	if err != nil {
		t.Fatal(err)
	}
	var out []store.AuditRecord
	for _, r := range recs {
		if strings.Contains(string(r.ParamsRedacted), `"draft_id":`+itoa(id)) {
			out = append(out, r)
		}
	}
	return out
}

func (e *holdEnv) pushJobs(t *testing.T) int {
	t.Helper()
	n, err := e.st.QueryIntForTest(`SELECT count(*) FROM jobs WHERE type = 'draft_push' AND state IN ('queued','running')`)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestA13HoldCreateAndRelease(t *testing.T) {
	e := newHoldEnv(t)
	// An der echten Zeit: store.CompleteJob (unten) vergleicht mit
	// time.Now(); mit dem festen Datum der Umgebung wäre der Test nach dem
	// Ende des Haltens (15.12.2026) immer rot.
	e.clock = time.Now().UTC().Truncate(time.Second)
	ctx := context.Background()
	jobsBefore := e.pushJobs(t)
	out := e.create(t, assistant, map[string]any{"hold_until": e.at(14 * 24 * time.Hour)})
	if out.Remote != "held" || out.HoldUntil != e.at(14*24*time.Hour) || out.HoldBy != assistant.ID || out.PushJobID != 0 ||
		!strings.HasPrefix(out.RemoteNote, "held until ") || !strings.Contains(out.RemoteNote, "nothing is sent") {
		t.Fatalf("create = %+v", out)
	}
	if e.pushJobs(t) != jobsBefore {
		t.Fatalf("push job queued for a held draft")
	}
	appends := len(e.app.raws)
	if rep := e.push(t); rep.Pushed != 0 || len(e.app.raws) != appends {
		t.Fatalf("pushed a held draft: %+v", rep)
	}
	// Der Job draft_push endet done, obwohl der gehaltene Entwurf wartet,
	// und kein neuer wird eingereiht.
	e.exec(t, `DELETE FROM jobs WHERE type = 'draft_push'`)
	if more, err := e.st.EnsureDraftPushJob(ctx, e.acct, e.clock); err != nil || more {
		t.Fatalf("ensure job = %v %v", more, err)
	}
	e.exec(t, `INSERT INTO jobs(type, payload, run_at, key_id) VALUES ('draft_push', json_object('account_id', ?), 0, 'system')`, e.acct)
	j, ok, err := e.st.ClaimJob(ctx, store.JobDraftPush, e.acct, "test", time.Minute, true)
	if err != nil || !ok {
		t.Fatalf("claim = %v %v", ok, err)
	}
	if done, err := e.st.CompleteJob(ctx, j, "test"); err != nil || !done {
		t.Fatalf("complete = %v %v", done, err)
	}
	g := e.must(t, assistant, "drafts.get", map[string]any{"draft_id": out.DraftID}).(DraftDetail)
	if g.Remote != "held" || g.HoldBy != assistant.ID {
		t.Fatalf("get = %s %s", g.Remote, g.HoldBy)
	}
	l := e.must(t, assistant, "drafts.list", map[string]any{"account": "demo"}).(DraftsListOutput)
	found := false
	for _, s := range l.Drafts {
		found = found || (s.DraftID == out.DraftID && s.Remote == "held" && s.HoldUntil != "")
	}
	if !found {
		t.Fatalf("list = %+v", l.Drafts)
	}
	// Zeitpunkt erreicht: abgelegt wie ein neuer Entwurf, Vermerk weg.
	e.clock = e.clock.Add(14*24*time.Hour + time.Minute)
	if more, err := e.st.EnsureDraftPushJob(ctx, e.acct, e.clock); err != nil || !more {
		t.Fatalf("ensure job at the time = %v %v", more, err)
	}
	if rep := e.push(t); rep.Pushed != 1 {
		t.Fatalf("push at the time = %+v", rep)
	}
	d := e.draft(t, out.DraftID)
	if d.RemoteState != drafts.RemotePushed || d.Hold != nil {
		t.Fatalf("after the time: %s hold %+v", d.RemoteState, d.Hold)
	}
	evs := e.holdEvents(t, out.DraftID)
	if len(evs) != 1 || evs[0].Reason != drafts.HoldOutcomePushed || evs[0].ActorType != audit.ActorSystem ||
		!strings.Contains(string(evs[0].ParamsRedacted), `"by":"key:assistent"`) || strings.Contains(string(evs[0].ParamsRedacted), "Termin") {
		t.Fatalf("events = %+v", evs)
	}
	if n, _ := e.st.QueryIntForTest(`SELECT count(*) FROM meta WHERE key LIKE 'draft_hold/%'`); n != 0 {
		t.Fatalf("hold notes left: %d", n)
	}
}

func TestA13HoldInput(t *testing.T) {
	e := newHoldEnv(t)
	var ie *InputError
	for _, v := range []string{e.at(-2 * time.Minute), e.at(367 * 24 * time.Hour), "morgen", "2026-13-01"} {
		if _, err := e.do(t, assistant, "drafts.create", map[string]any{"kind": "new", "account": "demo", "to": []string{"b@example.org"},
			"subject": "x", "body_markdown": "x", "hold_until": v}, false); !errors.As(err, &ie) {
			t.Fatalf("hold_until %q: %v", v, err)
		}
	}
	// Datum ohne Uhrzeit: 06:00 in der Zeitzone des Prozesses.
	day := e.clock.In(time.Local).AddDate(0, 0, 3).Format("2006-01-02")
	out := e.create(t, assistant, map[string]any{"hold_until": day})
	want, _ := time.ParseInLocation("2006-01-02", day, time.Local)
	if out.HoldUntil != want.Add(6*time.Hour).UTC().Format(time.RFC3339) {
		t.Fatalf("date only: %s, want 06:00 local of %s", out.HoldUntil, day)
	}
	// Toleranz 60 s.
	if _, err := e.do(t, assistant, "drafts.create", map[string]any{"kind": "new", "account": "demo", "to": []string{"b@example.org"},
		"subject": "x", "body_markdown": "x", "hold_until": e.at(-30 * time.Second)}, false); err != nil {
		t.Fatalf("within the tolerance: %v", err)
	}
	// Trockenlauf: nichts gespeichert, Ausgabe gehalten.
	notes := func() int {
		n, _ := e.st.QueryIntForTest(`SELECT count(*) FROM meta WHERE key LIKE 'draft_hold/%'`)
		return n
	}
	before := notes()
	dry, err := e.do(t, assistant, "drafts.create", map[string]any{"kind": "new", "account": "demo", "to": []string{"b@example.org"},
		"subject": "x", "body_markdown": "x", "hold_until": e.at(time.Hour)}, true)
	if err != nil || notes() != before || dry.(DraftsWriteOutput).Remote != "held" {
		t.Fatalf("dry run: %+v %v, notes %d → %d", dry, err, before, notes())
	}
	// Ein Schlüssel ohne mail:draft darf nicht.
	reader := policy.Key{ID: "key:leser", Scopes: policy.Roles["reader"]}
	if _, err := e.do(t, reader, "drafts.create", map[string]any{"kind": "new", "account": "demo", "hold_until": e.at(time.Hour)}, false); deniedReason(err) != "missing_scope" {
		t.Fatalf("reader: %v", err)
	}
}

func TestA13HoldUpdate(t *testing.T) {
	e := newHoldEnv(t)
	out := e.create(t, assistant, map[string]any{"hold_until": e.at(time.Hour)})
	// Nie abgelegt: jetzt schon pending ohne Kopie; der Push hat ihn
	// nicht angefasst. Nur das Halten ändern: Inhalt, updated_by,
	// content_changed_at und Fingerabdruck bleiben.
	before := e.draft(t, out.DraftID)
	up := e.must(t, assistant, "drafts.update", map[string]any{"draft_id": out.DraftID, "hold_until": e.at(48 * time.Hour)}).(DraftsWriteOutput)
	after := e.draft(t, out.DraftID)
	if up.Remote != "held" || up.HoldUntil != e.at(48*time.Hour) || after.UpdatedBy != before.UpdatedBy ||
		!after.ContentChangedAt.Equal(before.ContentChangedAt) || drafts.Fingerprint(after) != drafts.Fingerprint(before) ||
		!after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("hold only: %+v\nbefore %+v\nafter %+v", up, before, after)
	}
	// Inhaltsänderung eines gehaltenen Entwurfs: bleibt gehalten, kein Job.
	jobs := e.pushJobs(t)
	ch := e.must(t, assistant, "drafts.update", map[string]any{"draft_id": out.DraftID, "subject": "Termin neu"}).(DraftsWriteOutput)
	if ch.Remote != "held" || !ch.Changed || ch.PushJobID != 0 || e.pushJobs(t) != jobs {
		t.Fatalf("content change: %+v", ch)
	}
	// Aufheben: sofort ein Job, Audit lifted.
	lift := e.must(t, assistant, "drafts.update", map[string]any{"draft_id": out.DraftID, "hold_until": ""}).(DraftsWriteOutput)
	if lift.Remote != "pending" || lift.HoldUntil != "" || lift.PushJobID == 0 {
		t.Fatalf("lift: %+v", lift)
	}
	if evs := e.holdEvents(t, out.DraftID); len(evs) != 1 || evs[0].Reason != drafts.HoldOutcomeLifted {
		t.Fatalf("lift events = %+v", evs)
	}
	// hold_until "" an einem nicht gehaltenen Entwurf: ohne Wirkung.
	none := e.must(t, assistant, "drafts.update", map[string]any{"draft_id": out.DraftID, "hold_until": ""}).(DraftsWriteOutput)
	if none.Changed || len(e.holdEvents(t, out.DraftID)) != 1 {
		t.Fatalf("lift without hold: %+v", none)
	}
	// Abgelegt: copy_in_drafts, auch mit einer Inhaltsänderung, nichts geändert.
	e.push(t)
	pushed := e.draft(t, out.DraftID)
	if pushed.RemoteState != drafts.RemotePushed {
		t.Fatalf("not pushed: %s", pushed.RemoteState)
	}
	e.mirror(t, []store.NewMessage{mirrored(pushed)}, nil, uint32(pushed.RemoteUID)+1)
	for _, in := range []map[string]any{{"hold_until": e.at(time.Hour)}, {"hold_until": e.at(time.Hour), "subject": "anders"}} {
		in["draft_id"] = out.DraftID
		_, err := e.do(t, assistant, "drafts.update", in, false)
		wantDenied(t, err, drafts.ReasonCopyInDrafts)
		if d := e.draft(t, out.DraftID); d.Subject != pushed.Subject || d.Hold != nil || d.RemoteState != drafts.RemotePushed {
			t.Fatalf("changed after copy_in_drafts: %+v", d)
		}
	}
	// pending nach einer Änderung, missing, taken_over: copy_in_drafts
	// (vor draft_taken_over).
	for _, st := range []string{"pending", "missing", "taken_over"} {
		e.exec(t, `UPDATE drafts SET remote_state = ? WHERE id = ?`, st, out.DraftID)
		_, err := e.do(t, assistant, "drafts.update", map[string]any{"draft_id": out.DraftID, "hold_until": e.at(time.Hour)}, false)
		wantDenied(t, err, drafts.ReasonCopyInDrafts)
	}
	// Kopie und laufender Versuch: copy_in_drafts, nicht push_in_progress.
	e.exec(t, `UPDATE drafts SET remote_state = 'pending', push_attempt = '{"mailbox_id":1,"content_hash":"x"}' WHERE id = ?`, out.DraftID)
	_, err := e.do(t, assistant, "drafts.update", map[string]any{"draft_id": out.DraftID, "hold_until": e.at(time.Hour)}, false)
	wantDenied(t, err, drafts.ReasonCopyInDrafts)
	// Nie abgelegt mit laufendem APPEND: push_in_progress.
	fresh := e.create(t, assistant, nil)
	e.exec(t, `UPDATE drafts SET push_attempt = '{"mailbox_id":1,"content_hash":"x"}' WHERE id = ?`, fresh.DraftID)
	_, err = e.do(t, assistant, "drafts.update", map[string]any{"draft_id": fresh.DraftID, "hold_until": e.at(time.Hour)}, false)
	wantDenied(t, err, drafts.ReasonPushInProgress)
	// Veralteter Vermerk an einem abgelegten Entwurf: gilt nicht und wird
	// beim nächsten Schreiben gelöscht.
	e.exec(t, `UPDATE drafts SET remote_state = 'pushed', push_attempt = NULL WHERE id = ?`, out.DraftID)
	e.exec(t, `INSERT INTO meta(key, value) VALUES (?, ?)`, "draft_hold/"+itoa(out.DraftID),
		`{"until":"`+e.at(time.Hour)+`","by":"key:assistent","set_at":"`+e.at(0)+`"}`)
	if g := e.must(t, assistant, "drafts.get", map[string]any{"draft_id": out.DraftID}).(DraftDetail); g.Remote == "held" {
		t.Fatalf("stale note counts: %+v", g.Remote)
	}
	e.must(t, humanCLI, "drafts.abandon", map[string]any{"draft_id": out.DraftID})
	if n, _ := e.st.QueryIntForTest(`SELECT count(*) FROM meta WHERE key = ?`, "draft_hold/"+itoa(out.DraftID)); n != 0 {
		t.Fatalf("stale note not deleted")
	}
}

func (e *holdEnv) svc() *drafts.Service { return e.deps.Drafts }

func TestA13HoldWhoMay(t *testing.T) {
	e := newHoldEnv(t)
	other := policy.Key{ID: "key:nacht", Scopes: policy.Roles["assistant"]}
	// Ein Agent: nur am eigenen, zuletzt selbst geänderten Entwurf.
	d := e.create(t, assistant, nil)
	_, err := e.do(t, other, "drafts.update", map[string]any{"draft_id": d.DraftID, "hold_until": e.at(time.Hour)}, false)
	wantDenied(t, err, drafts.ReasonNotOwnDraft)
	e.exec(t, `UPDATE drafts SET updated_by = 'cli' WHERE id = ?`, d.DraftID)
	_, err = e.do(t, assistant, "drafts.update", map[string]any{"draft_id": d.DraftID, "hold_until": e.at(time.Hour)}, false)
	wantDenied(t, err, drafts.ReasonChangedByOther)
	// Der Mensch darf jeden; ein von ihm gesetztes Halten ändert, hebt,
	// verwirft oder ersetzt kein Agent.
	h := e.must(t, humanCLI, "drafts.update", map[string]any{"draft_id": d.DraftID, "hold_until": e.at(time.Hour)}).(DraftsWriteOutput)
	if h.HoldBy != "cli" {
		t.Fatalf("human hold: %+v", h)
	}
	e.exec(t, `UPDATE drafts SET updated_by = created_by WHERE id = ?`, d.DraftID)
	for _, in := range []map[string]any{{"hold_until": ""}, {"hold_until": e.at(2 * time.Hour)}, {"subject": "anders"}} {
		in["draft_id"] = d.DraftID
		_, err := e.do(t, assistant, "drafts.update", in, false)
		wantDenied(t, err, drafts.ReasonChangedByOther)
	}
	rules := policy.DefaultRules()
	e.x.Rules = &rules
	_, err = e.do(t, assistant, "drafts.discard", map[string]any{"draft_id": d.DraftID}, false)
	wantDenied(t, err, drafts.ReasonChangedByOther)
	newer := e.create(t, assistant, nil)
	_, err = e.do(t, assistant, "drafts.supersede", map[string]any{"draft_id": d.DraftID, "by_draft_id": newer.DraftID}, false)
	wantDenied(t, err, drafts.ReasonChangedByOther)
	// ready ist nicht haltbar; geschlossen: draft_closed.
	r := e.create(t, assistant, nil)
	e.exec(t, `UPDATE drafts SET status = 'ready' WHERE id = ?`, r.DraftID)
	_, err = e.do(t, humanCLI, "drafts.update", map[string]any{"draft_id": r.DraftID, "hold_until": e.at(time.Hour)}, false)
	wantDenied(t, err, drafts.ReasonApprovedByHuman)
	e.exec(t, `UPDATE drafts SET status = 'abandoned', closed_at = 1 WHERE id = ?`, r.DraftID)
	_, err = e.do(t, humanCLI, "drafts.update", map[string]any{"draft_id": r.DraftID, "hold_until": e.at(time.Hour)}, false)
	wantDenied(t, err, drafts.ReasonDraftClosed)
}

func TestA13HoldDiscardSupersede(t *testing.T) {
	e := newHoldEnv(t)
	rules := policy.DefaultRules()
	e.x.Rules = &rules
	// supersede mit gehaltenem Nachfolger: successor_held, nichts geändert.
	old := e.create(t, assistant, nil)
	e.push(t)
	od := e.draft(t, old.DraftID)
	e.mirror(t, []store.NewMessage{mirrored(od)}, nil, uint32(od.RemoteUID)+1)
	e.exec(t, `UPDATE message_mailboxes SET content_loaded = 1`)
	nw := e.create(t, assistant, map[string]any{"hold_until": e.at(time.Hour)})
	_, err := e.do(t, assistant, "drafts.supersede", map[string]any{"draft_id": old.DraftID, "by_draft_id": nw.DraftID}, false)
	wantDenied(t, err, drafts.ReasonSuccessorHeld)
	if d := e.draft(t, old.DraftID); drafts.Status(d.Status).Closed() {
		t.Fatalf("old closed")
	}
	if n, _ := e.st.QueryIntForTest(`SELECT count(*) FROM actions WHERE json_extract(params, '$.draft_id') = ?`, old.DraftID); n != 0 {
		t.Fatalf("action created")
	}
	// supersede mit gehaltenem altem: wie heute abgelehnt.
	e.clock = e.clock.Add(time.Second)
	newer := e.create(t, assistant, nil)
	_, err = e.do(t, assistant, "drafts.supersede", map[string]any{"draft_id": nw.DraftID, "by_draft_id": newer.DraftID}, false)
	wantDenied(t, err, drafts.ReasonPushInProgress)
	// discard: geschlossen ohne Aktion, Vermerk weg.
	res := e.must(t, assistant, "drafts.discard", map[string]any{"draft_id": nw.DraftID}).(DiscardOutput)
	if res.Status != "abandoned" || res.ActionID != 0 {
		t.Fatalf("discard = %+v", res)
	}
	if d := e.draft(t, nw.DraftID); d.Hold != nil {
		t.Fatalf("hold left after discard")
	}
}

func TestA13HoldApprove(t *testing.T) {
	e := newHoldEnv(t)
	d := e.create(t, assistant, map[string]any{"hold_until": e.at(48 * time.Hour)})
	req := e.must(t, assistant, "drafts.request_ready", map[string]any{"draft_id": d.DraftID})
	_ = req
	dr := e.draft(t, d.DraftID)
	if dr.Status != string(drafts.StatusPendingApproval) || dr.ApprovalID == 0 {
		t.Fatalf("request_ready: %s", dr.Status)
	}
	_, err := e.do(t, humanCLI, "drafts.approve", map[string]any{"approval_id": dr.ApprovalID}, false)
	wantDenied(t, err, drafts.ReasonDraftHeld)
	if got := e.draft(t, d.DraftID); got.Status != string(drafts.StatusPendingApproval) {
		t.Fatalf("approve changed the draft: %s", got.Status)
	}
	// Ablauf der Freigabe während des Haltens: zurück auf draft.
	e.clock = e.clock.Add(8 * 24 * time.Hour)
	g := e.must(t, assistant, "drafts.get", map[string]any{"draft_id": d.DraftID}).(DraftDetail)
	if g.Status != string(drafts.StatusDraft) {
		t.Fatalf("after the approval ran out: %s", g.Status)
	}
	// Nach dem Aufheben wieder vorlegbar und freigebbar.
	d2 := e.create(t, assistant, map[string]any{"hold_until": e.at(time.Hour)})
	e.must(t, assistant, "drafts.update", map[string]any{"draft_id": d2.DraftID, "hold_until": ""})
	e.must(t, assistant, "drafts.request_ready", map[string]any{"draft_id": d2.DraftID})
	a := e.draft(t, d2.DraftID).ApprovalID
	if _, err := e.do(t, humanCLI, "drafts.approve", map[string]any{"approval_id": a}, false); err != nil {
		t.Fatalf("approve after lift: %v", err)
	}
}

func TestA13HoldKeyRevoked(t *testing.T) {
	e := newHoldEnv(t)
	ctx := context.Background()
	d := e.create(t, assistant, map[string]any{"hold_until": e.at(time.Hour)})
	k, err := e.st.APIKeyByName(ctx, "assistent")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.RevokeAPIKey(ctx, k.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	e.clock = e.clock.Add(2 * time.Hour)
	rep := e.push(t)
	if rep.KeyRevoked != 1 {
		t.Fatalf("push = %+v", rep)
	}
	got := e.draft(t, d.DraftID)
	if got.Status != string(drafts.StatusAbandoned) || got.Hold != nil {
		t.Fatalf("after revoke: %s %+v", got.Status, got.Hold)
	}
	if evs := e.holdEvents(t, d.DraftID); len(evs) != 1 || evs[0].Reason != drafts.HoldOutcomeKeyDenied {
		t.Fatalf("events = %+v", evs)
	}
}
