package store

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/KNUFFIXX/postkauz/internal/mailaddr"
	"github.com/KNUFFIXX/postkauz/internal/search"
)

// Suche nach Kontaktnamen (A20 Teil 3): from:<wert> findet auch Mails, deren
// Absender ein Kontakt mit passendem Namen ist. Die Kontakte stehen nie in
// der Datenbank; die Dienste geben je Term die Adressschlüssel herein
// (search.Term.Contacts), und der Store vergleicht sie mit der Adresse jeder
// Nachricht.
//
// Genau statt über den Volltextindex: Eine Phrase „anna example org“ träfe
// auch anna@example.org.evil.invalid, b-anna@example.org und eine Adresse im
// Anzeigenamen. Der Durchlauf liest drei Spalten je Nachricht und nur, wenn
// ein Term mindestens einen Kontakt trifft.

// contactHits liefert je Term der Anfrage die IDs der Nachrichten (aufsteigend),
// deren Absender zu den Kontakten des Terms gehört; nil ohne Kontakte. Jede
// Nachricht wird nur mit den Kontakten ihres eigenen Kontos verglichen.
func (s *SQLite) contactHits(ctx context.Context, terms []search.Term, accountID int64) ([][]int64, error) {
	out := make([][]int64, len(terms))
	var active []int
	for i, t := range terms {
		for _, set := range t.Contacts {
			if len(set) > 0 {
				active = append(active, i)
				break
			}
		}
	}
	if len(active) == 0 {
		return out, nil
	}
	q, args := `SELECT id, account_id, from_addr FROM messages`, []any{}
	if accountID > 0 {
		q, args = q+` WHERE account_id = ?`, append(args, accountID)
	}
	rows, err := s.db.QueryContext(ctx, q+` ORDER BY id`, args...)
	if err != nil {
		return nil, fmt.Errorf("store: search contacts: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, acct int64
		var from string
		if err := rows.Scan(&id, &acct, &from); err != nil {
			return nil, err
		}
		addr := mailaddr.Strict(from)
		if addr == "" {
			continue
		}
		key := mailaddr.Key(addr)
		for _, i := range active {
			if terms[i].Contacts[acct][key] {
				out[i] = append(out[i], id)
			}
		}
	}
	return out, rows.Err()
}

// notContactsSQL schließt bei -from: die Mails passender Kontakte aus. Die
// IDs stehen in einem JSON-Parameter: Weder ihre Zahl noch die der Kontakte
// ist an der Anweisung abzulesen (explain).
const notContactsSQL = `m.id NOT IN (SELECT value FROM json_each(?))`

// jsonIDs schreibt IDs als JSON-Array.
func jsonIDs(ids []int64) string {
	var b strings.Builder
	b.Grow(len(ids)*7 + 2)
	b.WriteByte('[')
	for i, id := range ids {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatInt(id, 10))
	}
	b.WriteByte(']')
	return b.String()
}

// countNotIn zählt die IDs aus a, die nicht in b stehen (beide sortiert).
func countNotIn(a, b []int64) int {
	n, k := 0, 0
	for _, id := range a {
		for k < len(b) && b[k] < id {
			k++
		}
		if k == len(b) || b[k] != id {
			n++
		}
	}
	return n
}

// contactOnly zählt für explain je Term die Nachrichten, die nur über einen
// Kontakt dazukommen: Der Index trifft sie für diesen Term nicht. Terme ohne
// Kontaktsuche bekommen -1.
func contactOnly(terms []search.Term, hits [][]int64, indexed func(i int) []int64) []int {
	out := make([]int, len(terms))
	for i, t := range terms {
		out[i] = -1
		if t.Contacts != nil {
			out[i] = countNotIn(hits[i], indexed(i))
		}
	}
	return out
}

// contactOnlyNegative zählt für Anfragen ohne positiven Term (dort wertet
// SQL den Ausschluss aus); nur für explain.
func (s *SQLite) contactOnlyNegative(ctx context.Context, p SearchParams) ([]int, error) {
	jobs := make([][2]*ftsJob, len(p.Query.Terms))
	var all []*ftsJob
	for i, t := range p.Query.Terms {
		if t.Contacts != nil {
			jobs[i] = termJobs(t, false)
			for _, j := range jobs[i] {
				if j != nil {
					all = append(all, j)
				}
			}
		}
	}
	if len(all) > 0 {
		if err := s.runAll(ctx, all); err != nil {
			return nil, err
		}
	}
	return contactOnly(p.Query.Terms, p.contactIDs, func(i int) []int64 {
		return mergeIDs(jobOut(jobs[i][0]).ids, jobOut(jobs[i][1]).ids)
	}), nil
}
