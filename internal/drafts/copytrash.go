package drafts

import (
	"context"
	"fmt"

	"github.com/KNUFFIXX/postkauz/internal/store"
)

// „Kopie im Papierkorb“ (A14 Teil 2 (b), Befund B5; docs/versanderkennung.md
// Abschnitt 3d). Löscht der Mensch einen Entwurf im Mailprogramm, liegt die
// Kopie im Papierkorb; dann wartet PostKauz nicht CopyGoneAfter, sondern
// schließt den Entwurf als abandoned mit Grund copy_trashed.
//
// Systemregel nach „ersetzt“ und vor „Kopie weg“, nur im vollständigen Lauf
// (nicht bei KeepMark). Bedingungen: remote_state missing schon vor Beginn
// des Laufs (MissingBefore, wie bei „ersetzt“; missing setzt refreshRemote
// erst nach der Erkennung, die Regel greift also frühestens im zweiten
// vollständigen Lauf nach dem Löschen: ein Mailprogramm, das einen
// gesendeten Entwurf in den Papierkorb legt, bekommt so einen Lauf Zeit, bis
// die gesendete Nachricht gespiegelt ist), Ablageordner bekannt, einmal
// abgelegt; im Spiegel liegt in einem Ordner mit Rolle trash eine Nachricht
// mit der Message-ID des Entwurfs und dem Inhalts-Hash der zuletzt
// abgelegten Fassung (Store.TrashedCopy). Pflicht-Ausnahme: Ist eine solche
// Nachricht Ziel einer Aktion der Art trash mit Ergebnis ok (gleich welcher
// Herkunft, auch messages.trash nach Freigabe), gilt die Regel nicht; dann
// bleibt es bei „Kopie weg“. In der Transaktion dieselben Prüfungen wie bei
// „Kopie weg“ (goneChecks) und die Papierkorb-Prüfung noch einmal. Die
// Regel behauptet nie, dass gesendet wurde.

// ReasonCopyTrashed ist der Grund im Audit von drafts.copy_gone_detected,
// wenn die Kopie im Papierkorb liegt.
const ReasonCopyTrashed = "copy_trashed"

// detectCopyTrashed wendet die Regel auf die nach allen Wegen, „geplant“
// und „ersetzt“ noch offenen Entwürfe open an.
func (s *Service) detectCopyTrashed(ctx context.Context, open []store.Draft, missingBefore map[int64]bool, rep *CheckReport) error {
	for _, d := range open {
		if !missingBefore[d.ID] || d.RemoteState != RemoteMissing || d.RemoteMailboxID == 0 || d.PushedContentHash == "" {
			continue
		}
		tid, blocked, err := s.Store.TrashedCopy(ctx, d.AccountID, d.MessageIDHeader, d.PushedContentHash)
		if err != nil {
			return err
		}
		if tid == 0 || blocked {
			continue
		}
		done, err := s.markCopyTrashed(ctx, d.ID, Fingerprint(d))
		if err != nil {
			return err
		}
		if done {
			rep.CopyTrashed++
			rep.CopyTrashedDraftIDs = append(rep.CopyTrashedDraftIDs, d.ID)
		}
	}
	return nil
}

// markCopyTrashed schließt wie markCopyGone; inzwischen abgeschlossen,
// geändert oder nicht mehr im Papierkorb ist kein Fehler.
func (s *Service) markCopyTrashed(ctx context.Context, id int64, expect string) (bool, error) {
	_, err := s.CopyTrashed(ctx, id, expect)
	switch ReasonOf(err) {
	case ReasonDraftClosed, ReasonInvalidTransition, ReasonDraftChanged:
		return false, nil
	}
	return err == nil, err
}

// CopyTrashed schließt einen offenen Entwurf, dessen aktuelle Kopie im
// Papierkorb liegt (siehe oben): abandoned, closed_at gesetzt, Freigabe
// superseded wie bei EvAbandon. In derselben Transaktion geprüft wie bei
// CopyGone, dazu noch einmal Papierkorb und Pflicht-Ausnahme; sonst
// draft_changed, nichts wird geschrieben. Audit drafts.copy_gone_detected,
// Grund copy_trashed, mit trash_message_id (lokale ID der Kopie im
// Papierkorb), ohne Inhalt.
func (s *Service) CopyTrashed(ctx context.Context, id int64, expect string) (Result, error) {
	if expect == "" {
		return Result{}, fmt.Errorf("drafts: copy trashed needs the compared state")
	}
	now := s.now()
	var res Result
	err := s.tx(ctx, func(x *store.DraftTx) error {
		d, err := x.Draft(id)
		if err != nil {
			return err
		}
		from := Status(d.Status)
		t, err := Next(from, EvAbandon)
		if err != nil {
			return err
		}
		if err := s.goneChecks(x, &d, expect, now); err != nil {
			return err
		}
		tid, blocked, err := x.TrashedCopy(d.AccountID, d.MessageIDHeader, d.PushedContentHash)
		if err != nil {
			return err
		}
		if tid == 0 || blocked {
			return changed(d.ID)
		}
		if res.Approval, err = applyApproval(x, &d, t.Approval, now, "", ""); err != nil {
			return err
		}
		d.Status, d.UpdatedAt, d.ClosedAt = string(t.To), now, now
		if err := x.UpdateDraft(d); err != nil {
			return err
		}
		res.Draft, res.From, res.To = d, from, t.To
		_, err = x.AppendAudit(s.systemEvent(now, OpCopyGoneDetected, ReasonCopyTrashed, d, from, t.To,
			map[string]any{"trash_message_id": tid}))
		return err
	})
	return res, err
}
