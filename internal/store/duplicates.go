package store

import "context"

// DuplicateGroups zählt im Konto accountID die Gruppen von Zeilen mit
// gleicher, nicht leerer Message-ID, gleicher Größe und gleichem
// Inhalts-Hash (A14 Teil 3 (c), Befund B6: zweite Zeile nach „weg und
// wieder da“, vor A14 entstanden). Fassungen mit gleicher Message-ID und
// Größe, aber anderem Inhalt hält der Spiegel absichtlich getrennt (A12);
// sie zählen nicht. Nur die Zahl, für doctor --json.
func (s *SQLite) DuplicateGroups(ctx context.Context, accountID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM (SELECT 1 FROM messages
		WHERE account_id = ? AND COALESCE(message_id_header, '') <> '' AND COALESCE(content_hash, '') <> ''
		GROUP BY message_id_header, size, content_hash HAVING count(*) > 1)`, accountID).Scan(&n)
	return n, err
}
