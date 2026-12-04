package store

import (
	"context"
	"time"
)

// SimilarSentCandidates liefert die gesendeten Nachrichten des Kontos mit
// Datum (Date-Kopfzeile, sonst INTERNALDATE) zwischen from und to
// einschließlich, neueste zuerst: wie SentCandidates, aber **ohne** die
// Bedingung „noch keinem Entwurf zugeordnet“ (A14 Teil 1 (e), Hinweis
// similar_sent beim Anlegen: auch eine Nachricht, die schon zu einem
// anderen Entwurf gehört, ist ein doppeltes Senden wert, gemeldet zu
// werden).
func (s *SQLite) SimilarSentCandidates(ctx context.Context, accountID int64, from, to time.Time) ([]SentMessage, error) {
	f, t := from.UnixMilli(), to.UnixMilli()
	rows, err := s.db.QueryContext(ctx, `SELECT `+sentCandidateCols+`
		FROM messages m WHERE m.id IN (
			SELECT id FROM messages WHERE account_id = ? AND date_header BETWEEN ? AND ?
			UNION ALL
			SELECT id FROM messages WHERE account_id = ? AND date_header IS NULL AND internal_date BETWEEN ? AND ?)
		AND `+sentOrAllCond+` ORDER BY COALESCE(m.date_header, m.internal_date, 0) DESC, m.id DESC`, accountID, f, t, accountID, f, t)
	if err != nil {
		return nil, err
	}
	return scanSentMessages(rows)
}
