package ops

import (
	"context"

	"github.com/KNUFFIXX/postkauz/internal/contacts"
	"github.com/KNUFFIXX/postkauz/internal/mailaddr"
	"github.com/KNUFFIXX/postkauz/internal/search"
)

// Kontaktnamen (A20): Der Name, unter dem der Betreiber einen Absender
// kennt, aus der Kontaktdatei des Kontos (internal/contacts). Er steht nur in
// den Ausgaben von messages.search, mailboxes.overview, threads.get und
// messages.get, immer in einem eigenen Feld neben dem unveränderten from. In
// Datenbank, Audit, Log und Entwürfe kommt er nie (docs/sicherheit.md).

// fromContactSchema ist die Eigenschaft from_contact in Ausgabeschemas.
const fromContactSchema = `"from_contact": {"type": "string", "description": "name of the sender in the user's own contacts; left out without one. ` +
	`Name this person to the user by it, together with the address. Not a proof that the sender is genuine (the address can be forged; see auth in messages.get). ` +
	`Never write it into mails or drafts"}`

// ParticipantContact ordnet einem Beteiligten eines Threads seinen
// Kontaktnamen zu.
type ParticipantContact struct {
	Participant string `json:"participant"` // Eintrag aus participants
	Contact     string `json:"contact"`
}

// contactTerms ergänzt die from:-Terme einer Anfrage um die passenden
// Kontakte (Teil 3): je Konto im Bereich der Suche nur aus dessen eigener
// Datei. Ob ein Term überhaupt Kontakte trifft, bleibt von außen unsichtbar;
// nur dass eine Kontaktdatei gilt, zeigt explain.
func contactTerms(ctx context.Context, accounts AccountRepo, view *contacts.View, q *search.Query, accountID int64) error {
	if view == nil {
		return nil
	}
	matchers := make([]*search.NameMatcher, len(q.Terms))
	wanted := false
	for i, t := range q.Terms {
		if t.Field == "from" {
			matchers[i] = search.NewNameMatcher(t.Text)
			wanted = wanted || matchers[i] != nil
		}
	}
	if !wanted {
		return nil
	}
	list, err := accounts.ListAccounts(ctx)
	if err != nil {
		return err
	}
	for _, a := range list {
		if (accountID != 0 && a.ID != accountID) || !view.On(a.Name) {
			continue
		}
		for i, m := range matchers {
			if m == nil {
				continue
			}
			if q.Terms[i].Contacts == nil {
				q.Terms[i].Contacts = map[int64]mailaddr.Set{}
			}
			q.Terms[i].Contacts[a.ID] = view.Matching(a.Name, m)
		}
	}
	return nil
}

// explainTerms setzt contact_messages in eine Kopie der Terme.
func explainTerms(terms []search.Term, counts []int) []search.Term {
	out := append([]search.Term{}, terms...)
	for i := range out {
		if i < len(counts) && counts[i] >= 0 {
			n := counts[i]
			out[i].ContactMessages = &n
		}
	}
	return out
}
