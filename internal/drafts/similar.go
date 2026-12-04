package drafts

import (
	"context"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/compose"
	"github.com/KNUFFIXX/postkauz/internal/mailaddr"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// Hinweis beim Anlegen (A14 Teil 1 (e)): Wurde in den letzten 24 Stunden
// schon eine Nachricht mit denselben Empfängern (To und Cc), demselben
// normalisierten Betreff und einer Textähnlichkeit ab 0,9 gesendet,
// meldet drafts.create/drafts.update das als Hinweis (similar_sent). Nur
// ein Hinweis: kein Status ändert sich, keine Policy-Regel. Dieselben
// Funktionen wie der Rückfall (RecipientKey, NormalizeSubject,
// NewFallbackDraft, NewSentWords); Kandidaten auch, wenn sie schon einem
// anderen Entwurf zugeordnet sind. Ohne Gesendet-Ordner gelten wie im
// Rückfall nur Nachrichten mit eigener Absenderadresse und ohne künftigen
// Termin.

// SimilarSentWindow ist das Zeitfenster des Hinweises (nach Date).
const SimilarSentWindow = 24 * time.Hour

// SimilarSentMessage ist eine gesendete Nachricht, die einem Entwurf
// gleicht.
type SimilarSentMessage struct {
	ID   int64
	Date time.Time
}

// SimilarSent sucht die jüngste gesendete Nachricht der letzten 24 Stunden,
// die d gleicht (siehe oben); ok false = keine. Ohne Empfänger in To/Cc
// oder ohne eigenen Text keine Prüfung.
func (s *Service) SimilarSent(ctx context.Context, d store.Draft) (m SimilarSentMessage, ok bool, err error) {
	rk := RecipientKey(d.To, d.Cc)
	if rk == "" {
		return m, false, nil
	}
	now := s.now()
	notAfter := now.Add(ScheduledLead)
	cands, err := s.Store.SimilarSentCandidates(ctx, d.AccountID, now.Add(-SimilarSentWindow), notAfter)
	if err != nil || len(cands) == 0 {
		return m, false, err
	}
	subject := NormalizeSubject(d.Subject)
	var fd *FallbackDraft
	var own mailaddr.Set
	for _, c := range cands {
		if RecipientKey(c.To, c.Cc) != rk || NormalizeSubject(c.Subject) != subject {
			continue
		}
		if !c.InSent {
			if c.InternalDate.After(notAfter) {
				continue // geplant, nicht gesendet
			}
			if own == nil {
				addrs, err := s.Store.OwnAddresses(ctx, d.AccountID)
				if err != nil {
					return m, false, err
				}
				own = mailaddr.NewSet(addrs...)
			}
			if !own.Has(fromAddress(c.From)) {
				continue
			}
		}
		if fd == nil {
			sig := ""
			if d.IdentityID > 0 {
				id, err := s.Store.Identity(ctx, d.IdentityID)
				if err != nil && !IsNotFound(err) {
					return m, false, err
				}
				if err == nil {
					sig = compose.SignatureText(id.SignatureText, id.SignatureHTML)
				}
			}
			f := NewFallbackDraft(d, compose.OwnText(d.BodyMarkdown, d.BodyHTML), sig)
			if len(f.Words) == 0 {
				return m, false, nil
			}
			fd = &f
		}
		b, err := s.Store.MessageBody(ctx, c.ID)
		if err != nil {
			return m, false, err
		}
		if fd.ScoreSent(NewSentWords(sentText(b))) >= FallbackMinJaccard {
			return SimilarSentMessage{ID: c.ID, Date: c.Date}, true, nil
		}
	}
	return m, false, nil
}
