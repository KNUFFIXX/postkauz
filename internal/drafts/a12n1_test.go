package drafts

import (
	"context"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/policy"
)

// Nachbesserung 1 zu A12, W1: Lehnt discard bzw. supersede ohnehin ab
// (Kopie nicht gespiegelt, laufende Ablage), fragt die Policy nicht mit
// 1+len(remote_previous); ein Entwurf mit 61 Ablagen bekommt den
// eigentlichen Grund, nicht confirm_count_required.
func TestA12N1PolicyTargetsOnDenial(t *testing.T) {
	for _, c := range []struct {
		name, want string
		prep       func(e *cuEnv, id int64)
	}{
		{"not mirrored", ReasonCopyNotMirrored, nil},
		{"push in progress", ReasonPushInProgress, func(e *cuEnv, id int64) {
			e.exec(`UPDATE drafts SET push_attempt = json_object('mailbox_id', ?, 'content_hash', 'h', 'message_hash', 'mh', 'date', '', 'fingerprint', 'f')
				WHERE id = ?`, e.m.boxes["drafts"], id)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newCuEnv(t)
			ctx := context.Background()
			e.svc.PreviousCopies = PreviousCopiesKeep
			d := e.newDraft("Probe")
			e.push(d, "v0", true)
			for i := 1; i < 61; i++ {
				d = e.update(d, "Probe")
				e.push(d, "v"+itoa(int64(i)), true)
			}
			d = e.update(d, "Probe")
			e.push(d, "v61", false) // die letzte Kopie kennt der Spiegel noch nicht
			e.svc.PreviousCopies = ""
			if got := e.draft(d.ID); len(got.RemotePrevious) != 61 {
				t.Fatalf("remote_previous = %d", len(got.RemotePrevious))
			}
			if c.prep != nil {
				c.prep(e, d.ID)
			}
			k := policy.Key{ID: cuKey, Scopes: policy.Roles["assistant"]}
			for op, floor := range map[string]int{OpDiscard: 0, OpSupersede: 1} {
				n, err := e.svc.PolicyTargets(ctx, d.ID, op)
				if err != nil || n != floor {
					t.Fatalf("%s: targets %d %v, want %d", op, n, err, floor)
				}
				if dec := policy.CheckInput(k, policy.Facts{Action: policy.ActionTrash, Targets: n}, e.rules); !dec.Allowed() {
					t.Fatalf("%s: policy = %+v", op, dec)
				}
			}
			_, err := e.svc.Discard(ctx, DiscardRequest{ID: d.ID, KeyID: cuKey, PolicyChecked: true, PolicyTargets: 0})
			if ReasonOf(err) != c.want {
				t.Fatalf("discard = %v, want %s", err, c.want)
			}
			e.now = e.now.Add(time.Minute)
			nw := e.newDraft("Probe")
			_, err = e.svc.Supersede(ctx, SupersedeRequest{OldID: d.ID, NewID: nw.ID, KeyID: cuKey, PolicyChecked: true, PolicyTargets: 1})
			if ReasonOf(err) != c.want {
				t.Fatalf("supersede = %v, want %s", err, c.want)
			}
		})
	}
}

// Nachbesserung 1, W2: Räumt der Nachlauf den Entwurf nie auf (ready,
// zuletzt von jemand anderem geändert, geplant), heißt eine eigene Kopie
// „kept“, nicht „pending“ (kein „goes to the trash“).
func TestA12N1PreviousCopyKept(t *testing.T) {
	for _, c := range []struct {
		name string
		prep func(e *cuEnv, id int64)
	}{
		{"ready", func(e *cuEnv, id int64) { e.exec(`UPDATE drafts SET status = 'ready' WHERE id = ?`, id) }},
		{"changed by someone else", func(e *cuEnv, id int64) { e.exec(`UPDATE drafts SET updated_by = 'cli' WHERE id = ?`, id) }},
		{"scheduled", func(e *cuEnv, id int64) {
			e.exec(`INSERT INTO meta(key, value) VALUES ('scheduled/' || ?, '{"message_id":1,"scheduled_for":"2026-12-01T09:00:00Z","state":"scheduled"}')`, id)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newCuEnv(t)
			ctx := context.Background()
			d := e.newDraft("Probe")
			u1 := e.push(d, "eins", true)
			d = e.update(d, "Probe")
			e.push(d, "zwei", true)
			e.exec(`UPDATE actions SET state = 'failed'`)
			e.exec(`UPDATE action_targets SET result = 'stale'`)
			if l, _ := e.svc.PreviousCopyStates(ctx, e.draft(d.ID)); len(l) != 1 || l[0].State != PrevPending {
				t.Fatalf("before: %+v", l)
			}
			c.prep(e, d.ID)
			l, err := e.svc.PreviousCopyStates(ctx, e.draft(d.ID))
			if err != nil || len(l) != 1 || l[0].UID != u1 || l[0].State != PrevKept {
				t.Fatalf("states = %+v %v", l, err)
			}
		})
	}
}

// Nachbesserung 1, KLEIN (4): Zwei frühere Kopien mit demselben Inhalt
// ziehen auf dieselbe neue UID um; die Aufräum-Aktion hat ein Ziel, die
// Transaktion bricht nicht am PRIMARY KEY von action_targets ab.
func TestA12N1MovedDuplicateTarget(t *testing.T) {
	e := newCuEnv(t)
	ctx := context.Background()
	e.svc.PreviousCopies = PreviousCopiesKeep
	d := e.newDraft("Probe")
	u1 := e.push(d, "eins", true)
	d = e.update(d, "Probe")
	u2 := e.push(d, "eins", true)
	d = e.update(d, "Probe")
	e.push(d, "zwei", true)
	e.svc.PreviousCopies = ""
	box := e.m.boxes["drafts"]
	e.exec(`DELETE FROM message_mailboxes WHERE mailbox_id = ? AND uid IN (?, ?)`, box, u1, u2)
	e.m.put("drafts", sentMsg{messageID: d.MessageIDHeader, subject: d.Subject, from: "demo@example.org", text: "eins", date: e.now, draftFlag: true})
	nu := int64(e.m.uid[box])
	rep, err := e.svc.RetryCleanup(ctx, e.acc)
	if err != nil || rep.Actions != 1 || rep.Copies != 1 {
		t.Fatalf("retry = %+v %v", rep, err)
	}
	acts := e.actionsOf(d.ID)
	if len(acts) != 1 || len(acts[0].Targets) != 1 || int64(acts[0].Targets[0].UID) != nu {
		t.Fatalf("actions = %+v", acts)
	}
}
