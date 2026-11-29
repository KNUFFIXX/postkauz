package store

import (
	"context"
	"encoding/json"
	"strings"
)

// ThreadTrash beschreibt, was vom Verlauf eines Originals im Papierkorb
// liegt (A13 Teil 3 (a), Befund B5): Gmail kann die gesendete Antwort in
// eine Konversation im Papierkorb einordnen; dann liegt sie nicht unter
// Gesendet, und die Versanderkennung findet sie nicht.
type ThreadTrash struct {
	// Gmail: das Konto ist ein Gmail-Konto (gespeicherte Probe
	// GmailExtensions; ohne gespeicherte Probe: ein Ordner der Rolle all
	// unter [Gmail]/ bzw. [Google Mail]/). Probed: es gibt ein gespeichertes
	// Ergebnis der Probe.
	Gmail, Probed bool
	// Original: das Original liegt in einem Ordner mit Rolle trash.
	Original bool
	// Others: andere Nachrichten seines Verlaufs dort, ohne eigene Kopien
	// von PostKauz; OwnCopies: eigene Kopien (Message-ID eines Entwurfs des
	// Kontos oder Inhalts-Hash einer abgelegten Kopie).
	Others, OwnCopies int
}

// AccountGmail meldet, ob ein Konto als Gmail gilt, und ob es ein
// gespeichertes Ergebnis der Probe gibt (A13 Teil 3 (a)).
func (s *SQLite) AccountGmail(ctx context.Context, accountID int64) (gmail, probed bool, err error) {
	var caps string
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(capabilities, '{}') FROM accounts WHERE id = ?`, accountID).Scan(&caps); err != nil {
		return false, false, err
	}
	var m map[string]any
	if json.Unmarshal([]byte(caps), &m) == nil {
		if v, ok := m["GmailExtensions"].(bool); ok {
			return v, true, nil
		}
	}
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM mailboxes WHERE account_id = ? AND role = 'all'
		AND (path LIKE '[Gmail]/%' OR path LIKE '[Google Mail]/%'))`, accountID).Scan(&gmail)
	return gmail, false, err
}

// inTrashSQL: Die Nachricht id liegt in einem Ordner mit Rolle trash
// (keine virtuelle Sicht).
func inTrashSQL(id string) string {
	return strings.ReplaceAll(`EXISTS (SELECT 1 FROM message_mailboxes mm JOIN mailboxes b ON b.id = mm.mailbox_id
	WHERE mm.message_id = $ID AND b.role = 'trash' AND b.virtual_view = 0)`, "$ID", id)
}

// ThreadTrashOf liefert ThreadTrash für das Original originalID eines
// Entwurfs des Kontos accountID.
func (s *SQLite) ThreadTrashOf(ctx context.Context, accountID, originalID int64) (ThreadTrash, error) {
	var t ThreadTrash
	var err error
	if t.Gmail, t.Probed, err = s.AccountGmail(ctx, accountID); err != nil || !t.Gmail {
		return t, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT `+inTrashSQL("?"), originalID).Scan(&t.Original); err != nil {
		return t, err
	}
	hashes, err := s.DraftCopyHashes(ctx, accountID)
	if err != nil {
		return t, err
	}
	b, _ := json.Marshal(hashes)
	err = s.db.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN own THEN 0 ELSE 1 END), 0), COALESCE(SUM(CASE WHEN own THEN 1 ELSE 0 END), 0)
		FROM (SELECT (m.message_id_header IN (SELECT message_id_header FROM drafts WHERE account_id = ?1)
				OR m.content_hash IN (SELECT value FROM json_each(?2))) AS own
			FROM messages m WHERE m.thread_id = (SELECT thread_id FROM messages WHERE id = ?3) AND m.id <> ?3
			AND `+inTrashSQL("m.id")+`)`, accountID, string(b), originalID).Scan(&t.Others, &t.OwnCopies)
	return t, err
}
