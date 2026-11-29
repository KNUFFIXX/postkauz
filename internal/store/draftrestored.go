package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// Zurückgeholte eigene Kopien (A13 Teil 3 (b), Befund B6): Hat PostKauz eine
// eigene Kopie mit einer Aktion einer Herkunft eines Entwurfs erfolgreich in
// den Papierkorb gelegt und liegt sie danach mit denselben Bytes unter
// neuer UID wieder in einem Entwürfe-Ordner, hat der Mensch sie im
// Mailprogramm zurückgeholt. Vermerk in meta unter
// draft_restored/<Ordner>/<UIDVALIDITY>/<alte UID> = {"uid": <neue UID>,
// "draft_id": …}; remote_previous bleibt unverändert (sonst fände
// LastCopyResult unter der neuen UID nichts, und die Kopie ginge wieder in
// den Papierkorb). Ohne Migration; 0.3.0-rc10 kennt den Vermerk nicht und
// lässt ihn liegen.
const restoredKeyPrefix = "draft_restored/"

// RestoredCopy ist ein Vermerk: die alte Stelle (Old, ohne Hash), die neue
// UID im selben Ordner unter derselben UIDVALIDITY und der Entwurf.
type RestoredCopy struct {
	Old     RemoteCopy `json:"-"`
	UID     int64      `json:"uid"`
	DraftID int64      `json:"draft_id"`
}

// New ist die neue Stelle der Kopie (ContentHash von Old, falls gesetzt).
func (r RestoredCopy) New() RemoteCopy {
	return RemoteCopy{MailboxID: r.Old.MailboxID, UIDValidity: r.Old.UIDValidity, UID: r.UID, ContentHash: r.Old.ContentHash}
}

func restoredKey(c RemoteCopy) string {
	return restoredKeyPrefix + strconv.FormatInt(c.MailboxID, 10) + "/" + strconv.FormatUint(uint64(c.UIDValidity), 10) + "/" +
		strconv.FormatInt(c.UID, 10)
}

// parseRestoredKey liest den UID-Teil wie parseCleanupKey (32 Bit,
// ValidUID); ein ungültiger Schlüssel wird übergangen.
func parseRestoredKey(key string) (RemoteCopy, bool) {
	rest, ok := strings.CutPrefix(key, restoredKeyPrefix)
	if !ok {
		return RemoteCopy{}, false
	}
	return parseCleanupKey(cleanupKeyPrefix + rest)
}

func decodeRestored(old RemoteCopy, v string) (RestoredCopy, bool) {
	var r RestoredCopy
	if json.Unmarshal([]byte(v), &r) != nil || !ValidUID(r.UID) || r.UID == old.UID || r.DraftID <= 0 {
		return RestoredCopy{}, false
	}
	r.Old = old
	return r, true
}

// RestoredOf liefert den Vermerk zur alten Stelle c (Ordner, UIDVALIDITY,
// UID); ok false: keiner oder unlesbar.
func (x *DraftTx) RestoredOf(c RemoteCopy) (RestoredCopy, bool, error) {
	return restoredOf(x.ctx, x.tx, c)
}

// RestoredOf wie DraftTx.RestoredOf, außerhalb einer Transaktion.
func (s *SQLite) RestoredOf(ctx context.Context, c RemoteCopy) (RestoredCopy, bool, error) {
	return restoredOf(ctx, s.db, c)
}

func restoredOf(ctx context.Context, q rowQuerier, c RemoteCopy) (RestoredCopy, bool, error) {
	if c.MailboxID <= 0 || !ValidUID(c.UID) {
		return RestoredCopy{}, false, nil
	}
	var v string
	err := q.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, restoredKey(c)).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return RestoredCopy{}, false, nil
	}
	if err != nil {
		return RestoredCopy{}, false, err
	}
	old := RemoteCopy{MailboxID: c.MailboxID, UIDValidity: c.UIDValidity, UID: c.UID, ContentHash: c.ContentHash}
	r, ok := decodeRestored(old, v)
	return r, ok, nil
}

// SetRestored schreibt den Vermerk (überschreibt einen älteren).
func (x *DraftTx) SetRestored(r RestoredCopy) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	_, err = x.tx.ExecContext(x.ctx, `INSERT INTO meta(key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		restoredKey(r.Old), string(b))
	return err
}

// DeleteRestored löscht den Vermerk zur alten Stelle c.
func (s *SQLite) DeleteRestored(ctx context.Context, c RemoteCopy) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM meta WHERE key = ?`, restoredKey(c))
	return err
}

// RestoredCopies liefert alle gültigen Vermerke (Schlüssel mit ungültigem
// UID-Teil oder unlesbarem Wert werden übergangen), nach Schlüssel.
func (s *SQLite) RestoredCopies(ctx context.Context) ([]RestoredCopy, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM meta WHERE key LIKE '`+restoredKeyPrefix+`%' ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RestoredCopy
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		c, ok := parseRestoredKey(k)
		if !ok {
			continue
		}
		if r, ok := decodeRestored(c, v); ok {
			out = append(out, r)
		}
	}
	return out, rows.Err()
}

// LastCopyResult wie SQLite.LastCopyResult, in der Transaktion.
func (x *DraftTx) LastCopyResult(c RemoteCopy) (actionID int64, state, result string, ok bool, err error) {
	return lastCopyResult(x.ctx, x.tx, c)
}

// RestoredDraftIDs liefert die Entwürfe eines Kontos mit Vermerken
// zurückgeholter Kopien, aufsteigend (doctor, A13 Teil 3 (b); nur über die
// Vermerke, keine Einordnung aller geschlossenen Entwürfe).
func (s *SQLite) RestoredDraftIDs(ctx context.Context, accountID int64) ([]int64, error) {
	list, err := s.RestoredCopies(ctx)
	if err != nil || len(list) == 0 {
		return []int64{}, err
	}
	ids := make([]string, 0, len(list))
	for _, r := range list {
		ids = append(ids, strconv.FormatInt(r.DraftID, 10))
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM drafts WHERE account_id = ? AND id IN (`+strings.Join(ids, ",")+`) ORDER BY id`,
		accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
