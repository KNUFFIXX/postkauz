package store

import (
	"context"
	"encoding/json"
	"strconv"
	"time"
)

// Vorlagedatum (A13 Teil 1): Ein gehaltener Entwurf ist ein offener, noch
// nie abgelegter Entwurf mit einem Vorlagedatum in der Zukunft. Vermerk in
// meta draft_hold/<Entwurf-ID> = {"until", "by", "set_at"} (UTC), gepflegt
// von DraftTx.UpdateDraft wie draft_edited/…: Er gilt nur, solange der
// Entwurf offen, pending und ohne Kopie ist (HoldValid), und wird sonst
// beim nächsten Schreiben gelöscht. Kein Schema-Upgrade; 0.3.0-rc10 kennt
// den Vermerk nicht (es legt gehaltene Entwürfe beim ersten Lauf ab).

// DraftHold ist der Vermerk eines Vorlagedatums.
type DraftHold struct {
	// Until: Vorlagedatum (UTC, auf Sekunden).
	Until time.Time `json:"until"`
	// By: wer es gesetzt hat ("cli" | "key:<name>").
	By string `json:"by"`
	// SetAt: wann (UTC).
	SetAt time.Time `json:"set_at"`
}

func holdKey(draftID int64) string { return "draft_hold/" + strconv.FormatInt(draftID, 10) }

// holdTime ist die Form, in der Until im Vermerk steht und verglichen wird
// (RFC 3339, UTC, ohne Bruchteile: lexikalisch geordnet).
func holdTime(t time.Time) string { return t.UTC().Truncate(time.Second).Format(time.RFC3339) }

// MarshalJSON schreibt die Zeiten in der festen Form (holdTime).
func (h DraftHold) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Until string `json:"until"`
		By    string `json:"by"`
		SetAt string `json:"set_at"`
	}{holdTime(h.Until), h.By, holdTime(h.SetAt)})
}

func parseHold(v string) *DraftHold {
	if v == "" {
		return nil
	}
	var h DraftHold
	if json.Unmarshal([]byte(v), &h) != nil || h.Until.IsZero() {
		return nil
	}
	h.Until, h.SetAt = h.Until.UTC(), h.SetAt.UTC()
	return &h
}

// HoldValid meldet, ob der Vermerk an d gilt: offen, remote pending und
// nie abgelegt (kein pushed_content_hash, keine remote_uid, keine frühere
// Kopie). Ein Vermerk an einem Entwurf mit Kopie (etwa weil ein älteres
// Programm ihn nach einem Rückweg abgelegt hat) gilt nicht.
func HoldValid(d Draft) bool {
	return d.Hold != nil && d.Status != "sent_by_human" && d.Status != "abandoned" && d.RemoteState == "pending" &&
		d.PushedContentHash == "" && d.RemoteUID <= 0 && len(d.RemotePrevious) == 0
}

// heldSQL ist die Bedingung „gehalten zur Zeit now“ für Zeilen von drafts
// (gültiger Vermerk, Vorlagedatum nach now). now ist eine Zeit, kein
// Nutzertext; sie steht als fester Text in der Anweisung.
func heldSQL(now time.Time) string {
	return `(EXISTS (SELECT 1 FROM meta h WHERE h.key = 'draft_hold/' || drafts.id AND json_extract(h.value, '$.until') > '` +
		holdTime(now) + `') AND COALESCE(drafts.pushed_content_hash, '') = '' AND COALESCE(drafts.remote_uid, 0) = 0
		AND COALESCE(json_array_length(drafts.remote_previous), 0) = 0)`
}

// draftPushPendingAt ist draftPushPending ohne gehaltene Entwürfe (A13
// Teil 1 (b)); die Wiederherstellung benutzt die Fassung ohne Ausschluss.
func draftPushPendingAt(now time.Time) string {
	return draftPushPending + ` AND NOT ` + heldSQL(now)
}

// draftPushDueAt ist draftPushDue ohne gehaltene Entwürfe.
func draftPushDueAt(now time.Time) string {
	return draftPushDue + ` AND NOT ` + heldSQL(now)
}

// writeHold gleicht den Vermerk mit d ab (UpdateDraft): gültig →
// schreiben, sonst löschen.
func (x *DraftTx) writeHold(d Draft) error {
	if !HoldValid(d) {
		_, err := x.tx.ExecContext(x.ctx, `DELETE FROM meta WHERE key = ?`, holdKey(d.ID))
		return err
	}
	b, err := json.Marshal(*d.Hold)
	if err != nil {
		return err
	}
	_, err = x.tx.ExecContext(x.ctx, `INSERT INTO meta(key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		holdKey(d.ID), string(b))
	return err
}

// DeleteHold löscht den Vermerk eines Entwurfs (Ende des Haltens).
func (x *DraftTx) DeleteHold(draftID int64) error {
	_, err := x.tx.ExecContext(x.ctx, `DELETE FROM meta WHERE key = ?`, holdKey(draftID))
	return err
}

// SameHold meldet, ob zwei Vermerke dasselbe Halten sind (Vorlagedatum und
// Zeitpunkt des Setzens, auf Sekunden; A14 Teil 0 (c)).
func SameHold(a, b DraftHold) bool {
	return holdTime(a.Until) == holdTime(b.Until) && holdTime(a.SetAt) == holdTime(b.SetAt)
}

// Ende des Haltens (A14 Teil 1 (b)): Vermerk in meta
// draft_hold_ended/<Entwurf-ID> = Zeitpunkt (RFC 3339, UTC, auf Sekunden),
// geschrieben vom Dienst in der Transaktion, die das Halten beendet
// (Ablage, Freigabe in jedem Ausgang, Aufheben). Ein späteres Halten
// überschreibt ihn bei seinem Ende. Er endet wie draft_edited und
// draft_hold mit dem Schließen des Entwurfs (UpdateDraft). Die Wege ohne
// Message-ID zählen danach nur Nachrichten ab diesem Zeitpunkt (Untergrenze,
// internal/drafts/scheduled.go lowerBound). Kein Schema-Upgrade; ein
// älteres Programm kennt den Vermerk nicht und lässt ihn liegen.

func holdEndedKey(draftID int64) string { return "draft_hold_ended/" + strconv.FormatInt(draftID, 10) }

func parseHoldEnded(v string) time.Time {
	if v == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}

// SetHoldEnded vermerkt das Ende des Haltens eines Entwurfs.
func (x *DraftTx) SetHoldEnded(draftID int64, at time.Time) error {
	_, err := x.tx.ExecContext(x.ctx, `INSERT INTO meta(key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		holdEndedKey(draftID), holdTime(at))
	return err
}

// HoldCounts zählt je Konto gehaltene Entwürfe (Vorlagedatum nach now)
// und solche, deren Datum seit mehr als overdue verstrichen ist und die
// noch nicht abgelegt sind (doctor drafts_held, drafts_hold_overdue; A13
// Teil 1 (e)). Entwürfe mit push_hold zählen nicht als überfällig.
func (s *SQLite) HoldCounts(ctx context.Context, accountID int64, now time.Time, overdue time.Duration) (held, late int, err error) {
	// Ohne Vermerk nichts zu zählen; so liest doctor auch eine Datenbank
	// älteren Schemas, ohne drafts anzufassen.
	var any bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM meta WHERE key LIKE 'draft_hold/%')`).Scan(&any); err != nil || !any {
		return 0, 0, err
	}
	err = s.db.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN json_extract(h.value, '$.until') > ? THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN json_extract(h.value, '$.until') <= ? AND d.push_hold IS NULL THEN 1 ELSE 0 END), 0)
		FROM drafts d JOIN meta h ON h.key = 'draft_hold/' || d.id
		WHERE d.account_id = ? AND d.status IN ('draft','pending_approval','ready') AND d.remote_state = 'pending'
		AND COALESCE(d.pushed_content_hash, '') = '' AND COALESCE(d.remote_uid, 0) = 0
		AND COALESCE(json_array_length(d.remote_previous), 0) = 0`,
		holdTime(now), holdTime(now.Add(-overdue)), accountID).Scan(&held, &late)
	return held, late, err
}
