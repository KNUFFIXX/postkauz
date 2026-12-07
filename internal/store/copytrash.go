package store

import "context"

// TrashedCopy sucht für „Kopie im Papierkorb“ (A14 Teil 2 (b),
// docs/versanderkennung.md 3d) im Konto accountID eine Nachricht in einem
// Ordner mit Rolle trash (keine virtuelle Sicht) mit der Message-ID
// messageID und dem Inhalts-Hash hash der zuletzt abgelegten Fassung. id ist
// die lokale ID der jüngsten solchen Nachricht (0 = keine). blocked: eine
// Nachricht des Kontos mit dieser Message-ID und diesem Hash (auch die
// verschobene Zeile am alten Platz) ist Ziel einer Postfach-Aktion der Art
// trash, gleich welcher Herkunft, mit Ergebnis ok (Pflicht-Ausnahme: dann
// hat nicht der Mensch im Mailprogramm gelöscht). Seit A15 Teil 0 (b)
// sperrt auch ein Ziel mit Ergebnis not_found (der MOVE lief vermutlich in
// einem abgebrochenen Versuch) und ein Ziel ohne Ergebnis, solange die
// Aktion queued oder running ist (sie kann gerade verschieben); dann bleibt
// es bei „Kopie weg“ (copy_gone, die sichere Seite). requested (nicht
// freigegeben) und failed sperren nicht.
func (s *SQLite) TrashedCopy(ctx context.Context, accountID int64, messageID, hash string) (id int64, blocked bool, err error) {
	return trashedCopy(ctx, s.db, accountID, messageID, hash)
}

// TrashedCopy ist SQLite.TrashedCopy in der Transaktion (Prüfung beim
// Schließen).
func (x *DraftTx) TrashedCopy(accountID int64, messageID, hash string) (id int64, blocked bool, err error) {
	return trashedCopy(x.ctx, x.tx, accountID, messageID, hash)
}

func trashedCopy(ctx context.Context, q rowQuerier, accountID int64, messageID, hash string) (id int64, blocked bool, err error) {
	if messageID == "" || hash == "" {
		return 0, false, nil
	}
	err = q.QueryRowContext(ctx, `SELECT
		COALESCE((SELECT m.id FROM messages m WHERE m.account_id = ?1 AND m.message_id_header = ?2 AND m.content_hash = ?3
			AND `+inTrashSQL("m.id")+` ORDER BY m.id DESC LIMIT 1), 0),
		EXISTS (SELECT 1 FROM action_targets t JOIN actions a ON a.id = t.action_id
			WHERE a.account_id = ?1 AND a.kind = 'trash'
			AND (t.result IN ('ok','not_found') OR (t.result IS NULL AND a.state IN ('queued','running')))
			AND t.message_id IN (SELECT m.id FROM messages m WHERE m.account_id = ?1 AND m.message_id_header = ?2 AND m.content_hash = ?3))`,
		accountID, messageID, hash).Scan(&id, &blocked)
	return id, blocked, err
}
