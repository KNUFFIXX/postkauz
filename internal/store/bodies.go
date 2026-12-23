package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Bereinigte Texte und Anhänge (S1.6).

// upsertBody schreibt den Text einer Nachricht (neu oder überschreibend).
func upsertBody(ctx context.Context, q querier, mid int64, n NewMessage) error {
	_, err := q.ExecContext(ctx, `INSERT INTO bodies(message_id, text_plain, text_from_html, hidden_text, charset, text_unquoted,
		links, clean_version, alternative_mismatch) VALUES (?,?,?,?,?,?,?,?,?)
		ON CONFLICT(message_id) DO UPDATE SET text_plain = excluded.text_plain, text_from_html = excluded.text_from_html,
		hidden_text = excluded.hidden_text, charset = excluded.charset, text_unquoted = excluded.text_unquoted,
		links = excluded.links, clean_version = excluded.clean_version, alternative_mismatch = excluded.alternative_mismatch`,
		mid, n.TextPlain, n.TextHTML, b2i(n.HiddenText), nullStr(n.TextCharset), n.TextUnquoted, jsonOr(n.Links, "[]"), n.CleanVersion,
		b2i(n.AlternativeMismatch))
	if err != nil {
		return fmt.Errorf("store: body %d: %w", mid, err)
	}
	return nil
}

// upsertAttachments schreibt die Anhänge einer Nachricht. replace: Teile,
// die es nicht mehr gibt, werden gelöscht; ein Teil mit unverändertem
// Inhalt behält sein Extraktionsergebnis.
func upsertAttachments(ctx context.Context, q querier, mid int64, atts []NewAttachment, now int64, replace bool) error {
	keep := make([]any, 0, len(atts)+1)
	keep = append(keep, mid)
	for _, a := range atts {
		if a.SHA256 != "" {
			if _, err := q.ExecContext(ctx, `INSERT INTO blobs(sha256, size, compressed, created_at) VALUES (?,?,?,?)
				ON CONFLICT(sha256) DO NOTHING`, a.SHA256, a.BlobSize, b2i(a.BlobCompressed), now); err != nil {
				return fmt.Errorf("store: attachment blob: %w", err)
			}
		}
		status := a.ExtractStatus
		if status == "" {
			status = "pending"
		}
		// Neue Zeilen bekommen eine ID oberhalb des Höchststands (A14,
		// store/ids.go); ein Konflikt behält die vorhandene ID.
		if _, err := q.ExecContext(ctx, `INSERT INTO attachments(id, message_id, part_id, filename, content_type, declared_type, size,
			sha256, inline, content_id, truncated, type_mismatch, mismatch_reason, executable, extract_status, extract_error)
			VALUES (`+nextAttachmentID+`,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT(message_id, part_id) DO UPDATE SET filename = excluded.filename, content_type = excluded.content_type,
			declared_type = excluded.declared_type, size = excluded.size, inline = excluded.inline, content_id = excluded.content_id,
			truncated = excluded.truncated, type_mismatch = excluded.type_mismatch, mismatch_reason = excluded.mismatch_reason,
			executable = excluded.executable,
			extract_status = CASE WHEN attachments.sha256 IS excluded.sha256 AND attachments.extract_status IN ('ok','failed')
				THEN attachments.extract_status ELSE excluded.extract_status END,
			extracted_text = CASE WHEN attachments.sha256 IS excluded.sha256 THEN attachments.extracted_text ELSE NULL END,
			extract_error = CASE WHEN attachments.sha256 IS excluded.sha256 AND attachments.extract_status IN ('ok','failed')
				THEN attachments.extract_error ELSE excluded.extract_error END,
			hidden_text = CASE WHEN attachments.sha256 IS excluded.sha256 THEN attachments.hidden_text ELSE 0 END,
			sha256 = excluded.sha256`,
			mid, a.PartID, nullStr(a.Filename), a.ContentType, nullStr(a.DeclaredType), a.Size, nullStr(a.SHA256),
			b2i(a.Inline), nullStr(a.ContentID), b2i(a.Truncated), b2i(a.TypeMismatch), nullStr(a.MismatchReason),
			b2i(a.Executable), status, nullStr(a.ExtractError)); err != nil {
			return fmt.Errorf("store: attachment %s: %w", a.PartID, err)
		}
		keep = append(keep, a.PartID)
	}
	if replace {
		cond := ""
		if len(keep) > 1 {
			cond = ` AND part_id NOT IN (` + placeholders(len(keep)-1) + `)`
		}
		if _, err := q.ExecContext(ctx, `DELETE FROM attachments WHERE message_id = ?`+cond, keep...); err != nil {
			return err
		}
	}
	return nil
}

// ReprocessItem ist eine Nachricht, deren Aufbereitung älter ist als die
// des Programms (oder die noch keine hat).
type ReprocessItem struct {
	ID           int64
	BlobSHA256   string
	InternalDate time.Time
	// Version: clean_version (-1 = noch keine Aufbereitung). Affected: Eine
	// Änderung der Aufbereitung seit Stand 3 kann diese Nachricht betreffen
	// (reprocessCond).
	Version  int
	Affected bool
}

// plainHTMLCond ist die Vorauswahl der Regel sanitize.PlainIsHTML in SQL
// für bodies b: Der Klartext beginnt nach Leerzeichen, Tabulator, LF und CR
// (ltrim mit char(32,9,10,13), nicht ltrim(x): das nähme nur Leerzeichen)
// mit <html, <head, <body, <meta, <?xml oder <!doctype, Groß/Klein egal.
// Sie fasst etwas weiter als die Regel (etwa <header, <?xml ohne HTML);
// solche Nachrichten werden nur unnötig neu aufbereitet, mit demselben
// Ergebnis.
const plainHTMLCond = `(lower(substr(ltrim(COALESCE(b.text_plain, ''), char(32,9,10,13)), 1, 5)) IN ('<html', '<head', '<body', '<meta', '<?xml')
	OR lower(substr(ltrim(COALESCE(b.text_plain, ''), char(32,9,10,13)), 1, 9)) = '<!doctype')`

// reprocessCond wählt für bodies b, was ab Stand 3 neu aufzubereiten ist:
// Es wurde versteckter Text entfernt (Stand 5, A19: font-size:0 am Rahmen
// verwarf auch lesbaren Text), oder der Klartext kann HTML-Quelltext sein
// (Stand 4, A05). ReprocessCandidates und BumpCleanVersion benutzen dieselbe
// Bedingung, sonst bliebe eine Nachricht zwischen beiden liegen.
const reprocessCond = `(b.hidden_text = 1 OR ` + plainHTMLCond + `)`

// ReprocessCandidates liefert bis zu limit Nachrichten des Kontos mit
// Rohmail, deren clean_version kleiner als version ist.
func (s *SQLite) ReprocessCandidates(ctx context.Context, accountID int64, version, limit int) ([]ReprocessItem, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT m.id, m.blob_sha256, m.internal_date, COALESCE(b.clean_version, -1),
		COALESCE(`+reprocessCond+`, 0) FROM messages m
		LEFT JOIN bodies b ON b.message_id = m.id
		WHERE m.account_id = ? AND m.blob_sha256 IS NOT NULL AND COALESCE(b.clean_version, -1) < ?
		ORDER BY m.id LIMIT ?`, accountID, version, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ReprocessItem
	for rows.Next() {
		var it ReprocessItem
		var idate sql.NullInt64
		if err := rows.Scan(&it.ID, &it.BlobSHA256, &idate, &it.Version, &it.Affected); err != nil {
			return nil, err
		}
		if idate.Valid {
			it.InternalDate = time.UnixMilli(idate.Int64).UTC()
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// BumpPackage: so viele Nachrichten hebt BumpCleanVersion höchstens je
// Transaktion (A19 Teil 2). Im Betrieb schreiben mehrere Sync-Prozesse in
// dieselbe Datenbank; keiner soll lange auf die Schreibsperre warten.
const BumpPackage = 5000

// BumpCleanVersion hebt clean_version aller Nachrichten des Kontos mit
// Stand from bis unter to auf to, auf die reprocessCond nicht zutrifft, ohne
// Neuaufbereitung (ihr Text bliebe gleich). Gearbeitet wird nach ID in
// Paketen von höchstens BumpPackage Zeilen, jedes in einer eigenen
// Transaktion; ein Abbruch verliert nur das laufende Paket. Liefert die Zahl
// der gehobenen Nachrichten.
func (s *SQLite) BumpCleanVersion(ctx context.Context, accountID int64, from, to int) (int64, error) {
	const cond = `b.clean_version >= ? AND b.clean_version < ? AND NOT ` + reprocessCond
	total, after := int64(0), int64(0)
	for {
		// Ende des nächsten Pakets lesend bestimmen (ohne Schreibsperre);
		// das UPDATE prüft dieselbe Bedingung noch einmal.
		var last sql.NullInt64
		if err := s.db.QueryRowContext(ctx, `SELECT max(id) FROM (SELECT m.id AS id FROM messages m JOIN bodies b ON b.message_id = m.id
			WHERE m.account_id = ? AND m.blob_sha256 IS NOT NULL AND m.id > ? AND `+cond+` ORDER BY m.id LIMIT ?)`,
			accountID, after, from, to, BumpPackage).Scan(&last); err != nil {
			return total, err
		}
		if !last.Valid {
			return total, nil
		}
		res, err := s.db.ExecContext(ctx, `UPDATE bodies AS b SET clean_version = ?
			WHERE b.message_id > ? AND b.message_id <= ? AND `+cond+`
			AND b.message_id IN (SELECT id FROM messages WHERE account_id = ? AND blob_sha256 IS NOT NULL AND id > ? AND id <= ?)`,
			to, after, last.Int64, from, to, accountID, after, last.Int64)
		if err != nil {
			return total, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return total, err
		}
		total += n
		after = last.Int64
	}
}

// Reprocessed ist eine neu aufbereitete Nachricht. Body enthält die
// Textfelder und Anhänge (TextPlain … Attachments, CleanVersion); ist
// KeepBody gesetzt (Rohmail unlesbar), wird nur clean_version gesetzt.
// Headers: zusätzlich Betreff, Absender, Empfänger und Reply-To aus Body
// übernehmen (nur geänderte Felder; der Trigger reiht dann neu in den
// Index ein).
type Reprocessed struct {
	MessageID int64
	Body      NewMessage
	KeepBody  bool
	Headers   bool
}

// SaveReprocessed schreibt neu aufbereitete Nachrichten in einer
// Transaktion.
func (s *SQLite) SaveReprocessed(ctx context.Context, items []Reprocessed) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	now := time.Now().UnixMilli()
	for _, it := range items {
		if it.KeepBody {
			if _, err := tx.ExecContext(ctx, `INSERT INTO bodies(message_id, clean_version) VALUES (?, ?)
				ON CONFLICT(message_id) DO UPDATE SET clean_version = excluded.clean_version`, it.MessageID, it.Body.CleanVersion); err != nil {
				return err
			}
			continue
		}
		if err := upsertBody(ctx, tx, it.MessageID, it.Body); err != nil {
			return err
		}
		if err := upsertAttachments(ctx, tx, it.MessageID, it.Body.Attachments, now, true); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE messages SET has_attachments = ?, snippet = ? WHERE id = ?`,
			b2i(hasRealAttachments(it.Body.Attachments)), it.Body.Snippet, it.MessageID); err != nil {
			return err
		}
		if it.Headers {
			b := it.Body
			if _, err := tx.ExecContext(ctx, `UPDATE messages SET subject = ?, from_addr = ?, to_addrs = ?, cc_addrs = ?, reply_to = ?
				WHERE id = ? AND (subject IS NOT ? OR from_addr IS NOT ? OR to_addrs IS NOT ? OR cc_addrs IS NOT ? OR reply_to IS NOT ?)`,
				b.Subject, b.From, jsonOr(b.To, "[]"), jsonOr(b.Cc, "[]"), nullStr(b.ReplyTo), it.MessageID,
				b.Subject, b.From, jsonOr(b.To, "[]"), jsonOr(b.Cc, "[]"), nullStr(b.ReplyTo)); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func hasRealAttachments(atts []NewAttachment) bool {
	for _, a := range atts {
		if !a.Inline {
			return true
		}
	}
	return false
}

// ExtractItem ist ein Anhang, dessen Text noch aussteht.
type ExtractItem struct {
	ID int64
	// MessageID: lokale ID der Nachricht (Log bei gescheitertem Auszug,
	// A11 Teil 3 (c)).
	MessageID   int64
	SHA256      string
	ContentType string
	Size        int64
}

// PendingExtractions liefert bis zu limit Anhänge des Kontos mit Status
// pending (älteste zuerst), ohne die in der Wartezeit nach einem
// vorübergehenden Fehler (PendingExtractionsAt mit der Uhrzeit jetzt).
func (s *SQLite) PendingExtractions(ctx context.Context, accountID int64, limit int) ([]ExtractItem, error) {
	return s.PendingExtractionsAt(ctx, accountID, limit, time.Now())
}

// RequeueSkipped setzt übersprungene Anhänge des Kontos mit genau diesem
// Grund wieder auf pending (z. B. „pdftotext is not installed", nachdem
// das Werkzeug installiert wurde); der Trigger legt den extract-Job an.
func (s *SQLite) RequeueSkipped(ctx context.Context, accountID int64, reason string) (int, error) {
	const skipped = `extract_status = 'skipped' AND extract_error = ?
		  AND message_id IN (SELECT id FROM messages WHERE account_id = ?)`
	args := []any{reason, accountID}
	n, err := s.db.execIf(ctx, `EXISTS (SELECT 1 FROM attachments WHERE `+skipped+`)`, args,
		`UPDATE attachments SET extract_status = 'pending', extract_error = NULL WHERE `+skipped, args...)
	return int(n), err
}

// SetExtraction speichert das Ergebnis einer Extraktion.
func (s *SQLite) SetExtraction(ctx context.Context, id int64, status, text, errText string, hidden bool) error {
	var t any
	if status == "ok" {
		t = text
	}
	_, err := s.db.ExecContext(ctx, `UPDATE attachments SET extract_status = ?, extracted_text = ?, extract_error = ?,
		hidden_text = ? WHERE id = ?`, status, t, nullStr(errText), b2i(hidden), id)
	if err != nil || status == "pending" {
		return err
	}
	// A11 Teil 3: Mit dem Abschluss endet der Vermerk eines vorübergehenden
	// Fehlers.
	_, err = s.db.ExecContext(ctx, `DELETE FROM meta WHERE key = ?`, extractRetryKey(id))
	return err
}

// ErrAttachmentNotFound: Anhang unbekannt.
var ErrAttachmentNotFound = errors.New("store: attachment not found")

// Attachment ist ein gespeicherter Anhang (ohne Text).
type Attachment struct {
	ID             int64
	MessageID      int64
	AccountID      int64
	PartID         string
	Filename       string
	ContentType    string
	DeclaredType   string
	Size           int64
	SHA256         string
	Inline         bool
	Truncated      bool
	TypeMismatch   bool
	MismatchReason string
	Executable     bool
	ExtractStatus  string
	ExtractError   string
	HiddenText     bool
	// Image: ImagePhoto, ImageOther oder "" (kein Bild; A13 Teil 2).
	Image string
}

var attachmentCols = `a.id, a.message_id, m.account_id, a.part_id, COALESCE(a.filename, ''), a.content_type,
	COALESCE(a.declared_type, ''), a.size, COALESCE(a.sha256, ''), a.inline, a.truncated, a.type_mismatch,
	COALESCE(a.mismatch_reason, ''), a.executable, a.extract_status, COALESCE(a.extract_error, ''), a.hidden_text, ` +
	imageClassSQL

func scanAttachment(sc interface{ Scan(...any) error }) (Attachment, error) {
	var a Attachment
	var inline, trunc, mism, exe, hidden int
	err := sc.Scan(&a.ID, &a.MessageID, &a.AccountID, &a.PartID, &a.Filename, &a.ContentType, &a.DeclaredType, &a.Size,
		&a.SHA256, &inline, &trunc, &mism, &a.MismatchReason, &exe, &a.ExtractStatus, &a.ExtractError, &hidden, &a.Image)
	a.Inline, a.Truncated, a.TypeMismatch, a.Executable, a.HiddenText = inline == 1, trunc == 1, mism == 1, exe == 1, hidden == 1
	return a, err
}

// AttachmentsByMessage liefert die Anhänge einer Nachricht nach Teilnummer.
func (s *SQLite) AttachmentsByMessage(ctx context.Context, messageID int64) ([]Attachment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+attachmentCols+` FROM attachments a JOIN messages m ON m.id = a.message_id
		WHERE a.message_id = ? ORDER BY a.id`, messageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Attachment
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AttachmentByID liefert einen Anhang und, falls extrahiert, seinen Text.
func (s *SQLite) AttachmentByID(ctx context.Context, id int64) (Attachment, string, error) {
	var text sql.NullString
	row := s.db.QueryRowContext(ctx, `SELECT `+attachmentCols+`, a.extracted_text FROM attachments a
		JOIN messages m ON m.id = a.message_id WHERE a.id = ?`, id)
	var a Attachment
	var inline, trunc, mism, exe, hidden int
	err := row.Scan(&a.ID, &a.MessageID, &a.AccountID, &a.PartID, &a.Filename, &a.ContentType, &a.DeclaredType, &a.Size,
		&a.SHA256, &inline, &trunc, &mism, &a.MismatchReason, &exe, &a.ExtractStatus, &a.ExtractError, &hidden, &a.Image, &text)
	if errors.Is(err, sql.ErrNoRows) {
		return a, "", fmt.Errorf("%w: id %d", ErrAttachmentNotFound, id)
	}
	a.Inline, a.Truncated, a.TypeMismatch, a.Executable, a.HiddenText = inline == 1, trunc == 1, mism == 1, exe == 1, hidden == 1
	return a, text.String, err
}

// Body ist der gespeicherte Text einer Nachricht.
type Body struct {
	TextPlain    string
	TextHTML     string
	TextUnquoted string
	Links        json.RawMessage
	HiddenText   bool
	CleanVersion int
	// AlternativeMismatch: Klartext und HTML weichen ab (seit CleanVersion 3).
	AlternativeMismatch bool
}

// MessageBody liefert den gespeicherten Text (leer, wenn es keinen gibt).
func (s *SQLite) MessageBody(ctx context.Context, id int64) (Body, error) {
	var b Body
	var links string
	var hidden, mismatch int
	err := s.db.QueryRowContext(ctx, `SELECT text_plain, text_from_html, text_unquoted, links, hidden_text, clean_version,
		alternative_mismatch FROM bodies WHERE message_id = ?`, id).Scan(&b.TextPlain, &b.TextHTML, &b.TextUnquoted, &links,
		&hidden, &b.CleanVersion, &mismatch)
	if errors.Is(err, sql.ErrNoRows) {
		return Body{Links: json.RawMessage("[]")}, nil
	}
	b.Links, b.HiddenText, b.AlternativeMismatch = json.RawMessage(links), hidden == 1, mismatch == 1
	if strings.TrimSpace(links) == "" {
		b.Links = json.RawMessage("[]")
	}
	return b, err
}
