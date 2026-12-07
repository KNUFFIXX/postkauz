package drafts

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/store"
	"github.com/KNUFFIXX/postkauz/internal/timefmt"
)

// Vorlagedatum (A13 Teil 1, Befund B1/B3): Ein gehaltener Entwurf ist ein
// offener, noch nie abgelegter Entwurf, dessen Vorlagedatum in der Zukunft
// liegt. PostKauz legt ihn bis dahin nicht im Entwürfe-Ordner ab und am
// Zeitpunkt ab wie einen neuen Entwurf. Gesendet wird nie etwas. Keine
// neue Ausnahme zu ADR-009/E2/E3: Ein schon abgelegter Entwurf wird nicht
// gehalten (copy_in_drafts), und der Ersatz durch einen gehaltenen
// Nachfolger ist gesperrt (successor_held). Vermerk: store.DraftHold.

// Gründe und Ereignisse des Vorlagedatums.
const (
	// RemoteHeld: abgeleiteter Stand der Kopie in den Ausgaben (A13 Teil 1
	// (e); gespeichert bleibt pending).
	RemoteHeld = "held"
	// ReasonCopyInDrafts: Der Entwurf hat (oder hatte) eine Kopie im
	// Entwürfe-Ordner; nur ein nie abgelegter Entwurf kann gehalten werden.
	ReasonCopyInDrafts = "copy_in_drafts"
	// ReasonDraftHeld: drafts.approve an einem gehaltenen Entwurf.
	ReasonDraftHeld = "draft_held"
	// ReasonSuccessorHeld: drafts.supersede mit gehaltenem Nachfolger.
	ReasonSuccessorHeld = "successor_held"
	// OpHoldReleased ist das Systemereignis am Ende des Haltens.
	OpHoldReleased = "drafts.hold_released"
)

// Ausgänge in drafts.hold_released (outcome).
const (
	HoldOutcomePushed       = "pushed"        // abgelegt
	HoldOutcomeLifted       = "lifted"        // aufgehoben (hold_until "")
	HoldOutcomeKeyDenied    = "key_denied"    // Schlüssel ungültig (HoldForKey, CloseForKey)
	HoldOutcomePushFailed   = "push_failed"   // Neubau gescheitert
	HoldOutcomeAttachDenied = "attach_denied" // Anhang-Sperre
	HoldOutcomeRejected     = "rejected"      // der Server lehnte die Ablage ab
)

// Grenzen des Vorlagedatums (A13 Teil 1 (a)).
const (
	// HoldDateHour: Ein Datum ohne Uhrzeit (JJJJ-MM-TT) gilt um 06:00 in der
	// Zeitzone des Prozesses, der den Aufruf annimmt.
	HoldDateHour = 6
	// HoldMaxAhead: höchstens 366 Tage voraus.
	HoldMaxAhead = 366 * 24 * time.Hour
	// HoldPastTolerance: so weit darf ein Datum in der Vergangenheit liegen
	// (Uhren zweier Rechner, Tippzeit).
	HoldPastTolerance = 60 * time.Second
	// HoldOverdue: seit so langer Zeit fällig und nicht abgelegt zählt
	// doctor als überfällig (drafts_hold_overdue).
	HoldOverdue = time.Hour
)

// ErrHeld: Der Entwurf ist gehalten; Attempt schreibt nichts, der Push
// überspringt ihn (kein APPEND, kein push_failed).
var ErrHeld = errors.New("drafts: the draft is held until its hold date")

// Held meldet, ob d zur Zeit now gehalten ist (gültiger Vermerk, Datum
// danach).
func Held(d store.Draft, now time.Time) bool {
	return store.HoldValid(d) && d.Hold.Until.After(now)
}

// HoldDue meldet, ob d einen gültigen, fälligen Vermerk hat (der nächste
// Push legt ihn ab und beendet den Vermerk).
func HoldDue(d store.Draft, now time.Time) bool {
	return store.HoldValid(d) && !d.Hold.Until.After(now)
}

// HoldChange ist eine Änderung des Vorlagedatums (drafts.create,
// drafts.update): Until = neues Datum, Lift = aufheben.
type HoldChange struct {
	Until time.Time
	Lift  bool
}

// ValidateHold prüft ein Vorlagedatum gegen now (Vergangenheit mit
// Toleranz, höchstens HoldMaxAhead voraus); "" = in Ordnung.
func ValidateHold(until, now time.Time) string {
	switch {
	case until.Before(now.Add(-HoldPastTolerance)):
		return "hold_until is in the past"
	case until.After(now.Add(HoldMaxAhead)):
		return "hold_until is more than 366 days ahead"
	}
	return ""
}

// heldText ist das Vorlagedatum für Meldungen (RFC 3339, UTC; mit
// OutputZone in dieser Zone, A15 Teil 1).
func (s *Service) heldText(d store.Draft) string {
	if d.Hold == nil {
		return ""
	}
	return timefmt.FormatIn(s.OutputZone, d.Hold.Until.UTC(), time.RFC3339)
}

// humanHold: Der Mensch hat das Halten gesetzt (by = cli); dann lehnen
// Aufrufe eines Agenten ab (A13 Teil 1 (a), W-B).
func humanHold(d store.Draft) bool {
	return store.HoldValid(d) && d.Hold.By == HumanKeyID
}

// humanHoldDenied ist die Ablehnung eines Agenten an einem vom Menschen
// gehaltenen Entwurf.
func (s *Service) humanHoldDenied(d store.Draft) error {
	return denied(ReasonChangedByOther, "draft %d is held by the human until %s; only the human changes or closes it", d.ID, s.heldText(d))
}

// holdChecks sind die Bedingungen für eine Änderung des Haltens, in dieser
// Reihenfolge: Schlüssel, Halten des Menschen, geplant, Status, Kopie
// (copy_in_drafts), dann laufender Versuch (push_in_progress). agent:
// Aufruf eines Agenten mit keyID.
func (s *Service) holdChecks(x *store.DraftTx, d store.Draft, agent bool, keyID string) error {
	if agent {
		if d.CreatedBy != keyID {
			return denied(ReasonNotOwnDraft, "draft %d was not created with this key", d.ID)
		}
		if updatedBy(d) != keyID {
			return denied(ReasonChangedByOther, "draft %d was changed last by someone else; only the human closes it", d.ID)
		}
		if humanHold(d) {
			return s.humanHoldDenied(d)
		}
	}
	if !Status(d.Status).Closed() {
		if err := s.checkScheduled(x, d.ID); err != nil {
			return err
		}
	}
	switch Status(d.Status) {
	case StatusDraft, StatusPendingApproval:
	case StatusReady:
		return denied(ReasonApprovedByHuman, "draft %d was approved by the human (ready); a draft can only be held before approval", d.ID)
	default:
		return denied(ReasonDraftClosed, "draft %d is already %s", d.ID, d.Status)
	}
	if d.PushedContentHash != "" || d.RemoteUID > 0 || len(d.RemotePrevious) > 0 {
		return denied(ReasonCopyInDrafts, "draft %d already has (or had) a copy in the Drafts folder; only a draft that was never put there can be held", d.ID)
	}
	if d.PushAttempt != nil {
		return denied(ReasonPushInProgress, "a copy of draft %d is being put into the Drafts folder; try again after the next sync", d.ID)
	}
	return nil
}

// applyHold setzt oder hebt das Halten in der Transaktion (ohne Inhalt,
// updated_by, content_changed_at oder updated_at zu ändern; der
// Fingerabdruck bleibt). Aufheben eines gültigen Haltens schreibt
// drafts.hold_released mit Ausgang lifted und reiht den Push ein.
func (s *Service) applyHold(x *store.DraftTx, d *store.Draft, hc HoldChange, now time.Time, res *Result) error {
	if hc.Lift {
		if d.Hold == nil {
			return nil
		}
		old, valid := *d.Hold, store.HoldValid(*d)
		d.Hold = nil
		if err := x.UpdateDraft(*d); err != nil {
			return err
		}
		res.HoldChanged = valid
		if !valid {
			return nil // veralteter Vermerk: nur gelöscht
		}
		if err := s.holdReleased(x, *d, old, HoldOutcomeLifted, now); err != nil {
			return err
		}
		// A14 Teil 1 (b): Ende des Haltens vermerken (Untergrenze der Wege
		// ohne Message-ID).
		if err := x.SetHoldEnded(d.ID, now); err != nil {
			return err
		}
		return s.enqueuePush(x, *d, now, res)
	}
	by := HumanKeyID
	if s.who != nil && s.who.KeyID != "" {
		by = s.who.KeyID
	}
	d.Hold = &store.DraftHold{Until: hc.Until.UTC().Truncate(time.Second), By: by, SetAt: now}
	res.HoldChanged = true
	return x.UpdateDraft(*d)
}

// holdReleased schreibt das Systemereignis drafts.hold_released (ohne
// Inhalt).
func (s *Service) holdReleased(x *store.DraftTx, d store.Draft, h store.DraftHold, outcome string, now time.Time) error {
	b, _ := json.Marshal(map[string]any{"draft_id": d.ID, "hold_until": h.Until.UTC().Format(time.RFC3339), "by": h.By, "outcome": outcome})
	_, err := x.AppendAudit(audit.Event{TS: now, ActorType: audit.ActorSystem, KeyID: "system", Scope: "mail:draft", Operation: OpHoldReleased,
		ParamsRedacted: b, Targets: []string{"draft:" + strconv.FormatInt(d.ID, 10)}, Result: audit.ResultOK, Reason: outcome,
		PolicyVersion: s.PolicyVersion})
	return err
}

// ReleaseHold beendet das Halten eines fälligen Entwurfs, nachdem der Push
// ihn behandelt hat (A13 Teil 1 (c): in jedem Ausgang; h ist der Vermerk
// vor der Behandlung). Den Vermerk löscht es nur, wenn er noch h ist oder
// UpdateDraft ihn schon entfernt hat (abgelegt, geschlossen); ein inzwischen
// neu gesetztes Vorlagedatum bleibt (A14 Teil 0 (c)), das Audit nennt den
// Ausgang wie bisher. Endet das Halten, vermerkt es das Ende (A14 Teil 1
// (b); an einem offenen Entwurf).
func (s *Service) ReleaseHold(ctx context.Context, id int64, h store.DraftHold, outcome string) error {
	now := s.now()
	return s.tx(ctx, func(x *store.DraftTx) error {
		d, err := x.Draft(id)
		if err != nil {
			return err
		}
		if d.Hold == nil || store.SameHold(*d.Hold, h) {
			if err := x.DeleteHold(id); err != nil {
				return err
			}
			if !Status(d.Status).Closed() {
				if err := x.SetHoldEnded(id, now); err != nil {
					return err
				}
			}
		}
		return s.holdReleased(x, d, h, outcome, now)
	})
}

// noteHoldEnd vermerkt das Ende des Haltens, wenn before gehalten war
// (gültiger Vermerk) und after es nicht mehr ist und offen bleibt (A14
// Teil 1 (b); Ablage in recordCopy: UpdateDraft hat den Vermerk dort schon
// entfernt, bevor ReleaseHold läuft).
func noteHoldEnd(x *store.DraftTx, before bool, after store.Draft, now time.Time) error {
	if !before || store.HoldValid(after) || Status(after.Status).Closed() {
		return nil
	}
	return x.SetHoldEnded(after.ID, now)
}

// Clock ist die Uhr des Dienstes (UTC; Prüfung von hold_until in den
// Operationen).
func (s *Service) Clock() time.Time { return s.now() }

// CheckUpdate prüft vor drafts.update außerhalb der Schreibtransaktion
// (die Operation baut die Nachricht vorher): Halten des Menschen gegen
// einen Agenten (changed_by_other) und, mit hc, die Bedingungen des
// Haltens (holdChecks), damit sie vor geplant und draft_taken_over gelten.
// Aufheben ohne gültiges Halten prüft nichts (ohne Wirkung). Der Dienst
// prüft in UpdateHold erneut.
func (s *Service) CheckUpdate(ctx context.Context, id int64, agent bool, keyID string, hc *HoldChange) error {
	return s.Store.DraftTx(ctx, func(x *store.DraftTx) error {
		d, err := x.Draft(id)
		if err != nil {
			return err
		}
		if Status(d.Status).Closed() {
			return nil
		}
		if agent && humanHold(d) {
			return s.humanHoldDenied(d)
		}
		if hc == nil || (hc.Lift && !store.HoldValid(d)) {
			return nil
		}
		return s.holdChecks(x, d, agent, keyID)
	})
}
