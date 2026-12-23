package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Versanderkennung (S2.6, A02 E5): Abfragen über den Spiegel. Die Regeln
// (Message-ID, Rückfall-Abgleich) stehen in internal/drafts.
//
// Als gesendet zählt eine Nachricht des Kontos, die
//   - in einem Ordner mit Rolle sent liegt; seit A10 Teil 1 nur noch dort,
//     wenn das Konto Gesendet hat (einen Ordner mit Rolle sent und
//     virtual_view = 0). Hat es keins (für IMAP ausgeblendet), genügt wie
//     bisher ein Ordner mit Rolle all; den eigenen Absender und den
//     Zeitpunkt (INTERNALDATE höchstens 2 Minuten nach dem Lauf) prüft
//     internal/drafts. Ordner mit virtual_view = 1 (Gmail „Wichtig“,
//     „Markiert“) zählen nie,
//   - in keinem Ordner das Flag \Draft trägt und in keinem Entwürfe-Ordner
//     liegt (Rolle drafts oder ein Ordner, in den PostKauz Entwürfe abgelegt
//     hat; Befund K8: Gmail führt jede Entwurfskopie auch in „All Mail"),
//   - und noch keinem Entwurf als gesendete Nachricht zugeordnet ist
//     (drafts.sent_message_id).
//
// Dazu schließt die Versanderkennung Nachrichten aus, deren Inhalts-Hash
// der einer von PostKauz abgelegten Entwurfskopie ist (DraftCopyHashes,
// K3).
//
// Befund A10 (B4, B5): Gmail legt eine geplante Nachricht nur in „Alle
// Nachrichten“ ab (kein \Draft, Datum = künftiger Termin), ebenso eine
// Zwischenfassung eines bearbeiteten Entwurfs, die der Spiegel kurz nur
// dort sieht (alle Nachrichten werden vor den Entwürfen gespiegelt). Beide
// galten als gesendet.

// hasSentCond: Das Konto der Nachricht m hat Gesendet (A10 Teil 1).
const hasSentCond = `EXISTS (SELECT 1 FROM mailboxes hs WHERE hs.account_id = m.account_id AND hs.role = 'sent' AND hs.virtual_view = 0)`

// sentOrAllCond ist die Bedingung oben ohne die letzte (Zuordnung zu einem
// Entwurf): in Gesendet (ohne Gesendet im Konto: in „Alle Nachrichten“),
// nirgends \Draft, in keinem Entwürfe-Ordner. Für ersetzte Entwürfe (A06
// Teil 4) zählt auch eine Nachricht, die schon einem anderen Entwurf als
// gesendet zugeordnet ist.
const sentOrAllCond = `EXISTS (SELECT 1 FROM message_mailboxes sl JOIN mailboxes sb ON sb.id = sl.mailbox_id
		WHERE sl.message_id = m.id AND sb.virtual_view = 0 AND (sb.role = 'sent' OR (sb.role = 'all' AND NOT ` + hasSentCond + `)))
	AND NOT EXISTS (SELECT 1 FROM message_mailboxes dl JOIN mailboxes db ON db.id = dl.mailbox_id
		WHERE dl.message_id = m.id AND (dl.flag_draft = 1 OR db.role = 'drafts'
			OR db.id IN (SELECT remote_mailbox_id FROM drafts WHERE account_id = m.account_id AND remote_mailbox_id IS NOT NULL)))`

// sentMessageCond ist die Bedingung oben für die Nachricht m.
const sentMessageCond = sentOrAllCond + `
	AND NOT EXISTS (SELECT 1 FROM drafts cd WHERE cd.sent_message_id = m.id)`

// SentByMessageID liefert die kleinste ID einer gesendeten Nachricht (siehe
// oben) des Kontos mit dieser Message-ID (ohne <>), deren Inhalts-Hash
// nicht in exclude steht (Kopien, die PostKauz abgelegt hat; K3); ok false
// = keine. Liegt sie nicht in Gesendet (Konto ohne Gesendet, nur „Alle
// Nachrichten“), darf ihr INTERNALDATE nicht nach notAfter liegen (A10
// Teil 1 (c): Lauf + 2 Minuten; eine geplante Nachricht ist nicht
// gesendet). skip: lokale IDs, die nicht zählen (A10 Teil 2: vermerkte
// geplante Nachrichten).
func (s *SQLite) SentByMessageID(ctx context.Context, accountID int64, messageID string, exclude []string, notAfter time.Time,
	skip []int64) (id int64, ok bool, err error) {
	if exclude == nil {
		exclude = []string{}
	}
	ex, err := json.Marshal(exclude)
	if err != nil {
		return 0, false, err
	}
	// Zeitpunkt und gesperrte IDs in Go: Die Abfrage bleibt so, wie sie
	// vor A10 über den Index messages_message_id lief (mit beiden Prüfungen
	// in SQL kostete sie im Benchmark ein Drittel mehr).
	rows, err := s.db.QueryContext(ctx, `SELECT m.id, `+inSentCond+`, COALESCE(m.internal_date, 0) FROM messages m
		WHERE m.account_id = ? AND m.message_id_header = ?
		AND COALESCE(m.content_hash, '') NOT IN (SELECT value FROM json_each(?))
		AND `+sentMessageCond+` ORDER BY m.id`, accountID, messageID, string(ex))
	if err != nil {
		return 0, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var mid, internal int64
		var inSent bool
		if err := rows.Scan(&mid, &inSent, &internal); err != nil {
			return 0, false, err
		}
		if slices.Contains(skip, mid) || (!inSent && internal > notAfter.UnixMilli()) {
			continue
		}
		return mid, true, nil
	}
	return 0, false, rows.Err()
}

// DraftCopyHashes liefert die Inhalts-Hashes aller Kopien, die PostKauz für
// Entwürfe des Kontos abgelegt hat oder gerade ablegt: die zuletzt
// abgelegte (pushed_content_hash), frühere (remote_previous, seit K3 mit
// Hash) und die eines Ablageversuchs mit offenem Ausgang (push_attempt).
// Eine Nachricht mit einem dieser Hashes ist eine Entwurfskopie, keine
// gesendete Nachricht, auch wenn der Spiegel sie (noch) nicht im
// Entwürfe-Ordner sieht, etwa nur in Gmail „Alle Nachrichten"
// (Gegenprüfung S2.6–S2.8, K3).
func (s *SQLite) DraftCopyHashes(ctx context.Context, accountID int64) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT pushed_content_hash FROM drafts
			WHERE account_id = ? AND COALESCE(pushed_content_hash, '') != ''
		UNION SELECT json_extract(push_attempt, '$.content_hash') FROM drafts
			WHERE account_id = ? AND push_attempt IS NOT NULL AND COALESCE(json_extract(push_attempt, '$.content_hash'), '') != ''
		UNION SELECT json_extract(p.value, '$.content_hash') FROM drafts d, json_each(d.remote_previous) p
			WHERE d.account_id = ? AND COALESCE(json_extract(p.value, '$.content_hash'), '') != ''`, accountID, accountID, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// SentMessage ist eine gesendete Nachricht als Kandidat des
// Rückfall-Abgleichs: Kopffelder ohne Text (den liest MessageBody nur für
// Kandidaten, deren Empfänger und Betreff passen).
type SentMessage struct {
	ID      int64
	Subject string
	// From wie messages.from_addr („Name <adresse>" oder nur die Adresse).
	From   string
	To, Cc []Addr
	// Date: Date-Kopfzeile, sonst INTERNALDATE.
	Date time.Time
	// InSent: Die Nachricht liegt in einem Ordner mit Rolle sent und
	// virtual_view = 0 (sonst nur in einem mit Rolle all; das gibt es seit
	// A10 Teil 1 nur noch bei Konten ohne Gesendet).
	InSent bool
	// InternalDate: INTERNALDATE (A10 Teil 1 (c); Nullwert = unbekannt).
	InternalDate time.Time
	// ContentHash wie messages.content_hash ("" = unbekannt).
	ContentHash string
	// InReplyTo wie messages.in_reply_to ohne Spitzklammern und Leerraum
	// ("" = keins; A07 Teil 3, Weg über den Betreff).
	InReplyTo string
}

// inSentCond: Die Nachricht m liegt in Gesendet (Rolle sent,
// virtual_view = 0).
const inSentCond = `EXISTS (SELECT 1 FROM message_mailboxes il JOIN mailboxes ib ON ib.id = il.mailbox_id
		WHERE il.message_id = m.id AND ib.role = 'sent' AND ib.virtual_view = 0)`

// sentCandidateCols sind die Spalten eines Kandidaten (scanSentMessages).
const sentCandidateCols = `m.id, m.subject, m.from_addr, m.to_addrs, m.cc_addrs,
	COALESCE(m.date_header, m.internal_date, 0),
	` + inSentCond + `,
	COALESCE(m.content_hash, ''),
	trim(COALESCE(m.in_reply_to, ''), ` + trimIDChars + `),
	COALESCE(m.internal_date, 0)`

// SentCandidates liefert die gesendeten Nachrichten (siehe oben) des
// Kontos mit Datum (Date-Kopfzeile, sonst INTERNALDATE) zwischen from und
// to einschließlich, älteste zuerst. Die Auswahl nach Datum läuft über den
// Index messages_account_date (zwei Teilabfragen statt OR, sonst liest
// SQLite alle Nachrichten des Kontos). Seit der Gegenprüfung S2.6–S2.8
// (W2) nur noch für das Zeitfenster eines neuen oder geänderten Entwurfs;
// sonst prüft der Sync nur neue Nachrichten (NewSentCandidates).
func (s *SQLite) SentCandidates(ctx context.Context, accountID int64, from, to time.Time) ([]SentMessage, error) {
	f, t := from.UnixMilli(), to.UnixMilli()
	rows, err := s.db.QueryContext(ctx, `SELECT `+sentCandidateCols+`
		FROM messages m WHERE m.id IN (
			SELECT id FROM messages WHERE account_id = ? AND date_header BETWEEN ? AND ?
			UNION ALL
			SELECT id FROM messages WHERE account_id = ? AND date_header IS NULL AND internal_date BETWEEN ? AND ?)
		AND `+sentMessageCond+` ORDER BY COALESCE(m.date_header, m.internal_date, 0), m.id`, accountID, f, t, accountID, f, t)
	if err != nil {
		return nil, err
	}
	return scanSentMessages(rows)
}

// SubjectRow ist eine Nachricht mit Betreff für den Vorfilter des Wegs
// über den Betreff (A07 Teil 3): nur ID und roher Betreff.
type SubjectRow struct {
	ID      int64
	Subject string
}

// NewMailSubjects liefert ID und Betreff der Nachrichten des Kontos ohne
// In-Reply-To mit Datum (Date-Kopfzeile, sonst INTERNALDATE) zwischen from
// und to einschließlich (A07 Teil 3, Weg über den Betreff). Bewusst ohne
// die Bedingung „gesendet“ (sentMessageCond) und ohne Adresslisten: Der
// Aufrufer filtert erst nach dem Betreff und prüft den Rest nur für die
// wenigen Treffer mit SentMessagesByID (sonst kostete jeder Lauf mit einer
// fehlenden Kopie die Prüfung aller Nachrichten im Fenster).
func (s *SQLite) NewMailSubjects(ctx context.Context, accountID int64, from, to time.Time) ([]SubjectRow, error) {
	f, t := from.UnixMilli(), to.UnixMilli()
	// Zwei Teilabfragen über den Index messages_account_date (wie
	// SentCandidates), ohne Umweg über eine ID-Liste.
	rows, err := s.db.QueryContext(ctx, `SELECT id, subject FROM messages WHERE account_id = ? AND date_header BETWEEN ? AND ?
			AND trim(COALESCE(in_reply_to, ''), `+trimIDChars+`) = ''
		UNION ALL
		SELECT id, subject FROM messages WHERE account_id = ? AND date_header IS NULL AND internal_date BETWEEN ? AND ?
			AND trim(COALESCE(in_reply_to, ''), `+trimIDChars+`) = ''`, accountID, f, t, accountID, f, t)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SubjectRow
	for rows.Next() {
		var r SubjectRow
		if err := rows.Scan(&r.ID, &r.Subject); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SentMessagesByID liefert von den Nachrichten ids die gesendeten (siehe
// oben: Gesendet bzw. „Alle Nachrichten“, nirgends \Draft, in keinem
// Entwürfe-Ordner, noch keinem Entwurf zugeordnet) des Kontos, älteste
// zuerst (A07 Teil 3).
func (s *SQLite) SentMessagesByID(ctx context.Context, accountID int64, ids []int64) ([]SentMessage, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	b, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+sentCandidateCols+`
		FROM messages m WHERE m.id IN (SELECT value FROM json_each(?)) AND m.account_id = ?
		AND `+sentMessageCond+` ORDER BY COALESCE(m.date_header, m.internal_date, 0), m.id`, string(b), accountID)
	if err != nil {
		return nil, err
	}
	return scanSentMessages(rows)
}

// NewSentCandidates liefert die gesendeten Nachrichten (siehe oben) des
// Kontos mit after < messages.id <= upto, älteste zuerst (W2: nur, was seit
// der letzten Prüfung neu gespiegelt wurde; Auswahl über den Primärschlüssel).
func (s *SQLite) NewSentCandidates(ctx context.Context, accountID, after, upto int64) ([]SentMessage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+sentCandidateCols+`
		FROM messages m WHERE m.id > ? AND m.id <= ? AND m.account_id = ?
		AND `+sentMessageCond+` ORDER BY COALESCE(m.date_header, m.internal_date, 0), m.id`, after, upto, accountID)
	if err != nil {
		return nil, err
	}
	return scanSentMessages(rows)
}

func scanSentMessages(rows *sql.Rows) ([]SentMessage, error) {
	defer rows.Close()
	var out []SentMessage
	for rows.Next() {
		var m SentMessage
		var to, cc string
		var date, internal int64
		if err := rows.Scan(&m.ID, &m.Subject, &m.From, &to, &cc, &date, &m.InSent, &m.ContentHash, &m.InReplyTo, &internal); err != nil {
			return nil, err
		}
		if internal != 0 {
			m.InternalDate = time.UnixMilli(internal).UTC()
		}
		// Unlesbare Adresslisten zählen als leer (der Abgleich passt dann nicht).
		_ = json.Unmarshal([]byte(to), &m.To)
		_ = json.Unmarshal([]byte(cc), &m.Cc)
		m.Date = time.UnixMilli(date).UTC()
		out = append(out, m)
	}
	return out, rows.Err()
}

// trimIDChars sind die Zeichen, die beim Vergleich einer Message-ID mit
// In-Reply-To wegfallen: Spitzklammern und Leerraum (A05 Teil 2).
const trimIDChars = `' <>' || char(9,10,13)`

// SentReplies liefert die gesendeten Nachrichten (siehe oben) des Kontos,
// deren In-Reply-To die Message-ID der Nachricht original ist (ohne <> und
// Leerraum verglichen), älteste zuerst (A05 Teil 2, Weg über den Verlauf).
// Gesucht wird ohne eigenen Index über thread_refs (Konto, Message-ID des
// Originals) → Thread → Index messages_thread, gefiltert auf In-Reply-To;
// gelesen werden also nur Nachrichten aus dem Verlauf des Originals. Hat
// das Original keine Message-ID oder fehlt es, ist die Liste leer.
func (s *SQLite) SentReplies(ctx context.Context, accountID, original int64) ([]SentMessage, error) {
	return s.replies(ctx, accountID, original, sentRepliesQuery)
}

// OwnReplies liefert wie SentReplies die eigenen Antworten auf original,
// aber auch solche, die schon einem Entwurf als gesendet zugeordnet sind
// (A06 Teil 4: Eine gesendete Antwort ersetzt auch die übrigen Fassungen
// desselben Entwurfs).
func (s *SQLite) OwnReplies(ctx context.Context, accountID, original int64) ([]SentMessage, error) {
	return s.replies(ctx, accountID, original, ownRepliesQuery)
}

// repliesQuery ist die Abfrage von replies ohne die Bedingung „gesendet“;
// sentRepliesQuery und ownRepliesQuery hängen die beiden Konstanten an.
// Seit A07 Teil 6 (Sammelpunkt 0e, golangci-lint G202) als Konstanten
// gebaut statt im Aufruf verkettet: Die Abfrage enthält nie einen Wert,
// nur feste Teile und Platzhalter.
//
// CROSS JOIN legt die Reihenfolge fest: erst der Thread über thread_refs,
// dann seine Nachrichten über messages_thread (sonst nahm SQLite den Index
// über das Konto und las alle seine Nachrichten).
const repliesQuery = `SELECT ` + sentCandidateCols + ` FROM thread_refs r CROSS JOIN messages m ON m.thread_id = r.thread_id
		WHERE r.account_id = ? AND r.ref_id = ? AND m.account_id = r.account_id
		AND trim(COALESCE(m.in_reply_to, ''), ` + trimIDChars + `) = ?
		AND `

const (
	sentRepliesQuery = repliesQuery + sentMessageCond + ` ORDER BY COALESCE(m.date_header, m.internal_date, 0), m.id`
	ownRepliesQuery  = repliesQuery + sentOrAllCond + ` ORDER BY COALESCE(m.date_header, m.internal_date, 0), m.id`
)

func (s *SQLite) replies(ctx context.Context, accountID, original int64, query string) ([]SentMessage, error) {
	// Zwei Schritte mit gebundenem Wert: Eine Verknüpfung mit der
	// Message-ID des Originals in derselben Abfrage ließ SQLite alle
	// Nachrichten des Kontos lesen (BenchmarkCheckAfterSync22k,
	// steady_replies: 1,8 s je Lauf).
	var h string
	err := s.db.QueryRowContext(ctx, `SELECT trim(COALESCE(message_id_header, ''), `+trimIDChars+`) FROM messages
		WHERE id = ? AND account_id = ?`, original, accountID).Scan(&h)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && h == "") {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, query, accountID, h, h)
	if err != nil {
		return nil, err
	}
	return scanSentMessages(rows)
}

// SentBox ist ein Gesendet-Ordner eines Kontos (Rolle sent,
// virtual_view = 0; A10 Teil 1) mit seinem Stand im Spiegel.
type SentBox struct {
	ID          int64
	UIDValidity uint32
	Phase       string
	// MaxUID: höchste gespiegelte UID im Ordner (0 = leer).
	MaxUID uint32
}

// SentBoxes liefert die Gesendet-Ordner des Kontos (A10 Teil 1). Leer: Das
// Konto hat kein Gesendet.
func (s *SQLite) SentBoxes(ctx context.Context, accountID int64) ([]SentBox, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT b.id, COALESCE(b.uidvalidity, 0), b.sync_phase,
		COALESCE((SELECT max(uid) FROM message_mailboxes WHERE mailbox_id = b.id), 0)
		FROM mailboxes b WHERE b.account_id = ? AND b.role = 'sent' AND b.virtual_view = 0 ORDER BY b.id`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SentBox
	for rows.Next() {
		var b SentBox
		var uv, maxUID int64
		if err := rows.Scan(&b.ID, &uv, &b.Phase, &maxUID); err != nil {
			return nil, err
		}
		b.UIDValidity, b.MaxUID = uint32(uv), uint32(maxUID)
		out = append(out, b)
	}
	return out, rows.Err()
}

// sentBoxMarkKey ist der Schlüssel in meta für die Marke eines
// Gesendet-Ordners (A10 Teil 1 (d), ohne Migration).
func sentBoxMarkKey(mailboxID int64) string { return fmt.Sprintf("sent_check_box/%d", mailboxID) }

// SentBoxMark liefert die Marke eines Gesendet-Ordners: UIDVALIDITY und
// höchste UID, die eine vollständige Prüfung gesehen hat. ok false = noch
// keine (oder unlesbar).
func (s *SQLite) SentBoxMark(ctx context.Context, mailboxID int64) (uidValidity, uid uint32, ok bool, err error) {
	var v string
	err = s.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, sentBoxMarkKey(mailboxID)).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, false, nil
	}
	if err != nil {
		return 0, 0, false, err
	}
	a, b, found := strings.Cut(v, ":")
	uv, err1 := strconv.ParseUint(a, 10, 32)
	u, err2 := strconv.ParseUint(b, 10, 32)
	if !found || err1 != nil || err2 != nil {
		return 0, 0, false, nil // unlesbar: wie keine Marke
	}
	return uint32(uv), uint32(u), true, nil
}

// SetSentBoxMark setzt die Marke eines Gesendet-Ordners (nur einen neuen
// Wert).
func (s *SQLite) SetSentBoxMark(ctx context.Context, mailboxID int64, uidValidity, uid uint32) error {
	key, val := sentBoxMarkKey(mailboxID), fmt.Sprintf("%d:%d", uidValidity, uid)
	_, err := s.db.execIf(ctx, `NOT EXISTS (SELECT 1 FROM meta WHERE key = ? AND value = ?)`, []any{key, val},
		`INSERT INTO meta(key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, val)
	return err
}

// NewSentInBox liefert die gesendeten Nachrichten (siehe oben), deren
// Kopie im Gesendet-Ordner mailboxID eine UID mit after < uid <= upto hat,
// älteste zuerst (A10 Teil 1 (d)): Der Spiegel hängt eine Kopie in Gesendet
// an eine schon bekannte Zeile (gleiche Message-ID und Größe); über die
// Hochwassermarke der messages.id fände der Rückfall sie nie. Auswahl über
// den Index UNIQUE (mailbox_id, uid).
func (s *SQLite) NewSentInBox(ctx context.Context, accountID, mailboxID int64, after, upto uint32) ([]SentMessage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+sentCandidateCols+`
		FROM message_mailboxes nb CROSS JOIN messages m ON m.id = nb.message_id
		WHERE nb.mailbox_id = ? AND nb.uid > ? AND nb.uid <= ? AND m.account_id = ?
		AND `+sentMessageCond+` ORDER BY COALESCE(m.date_header, m.internal_date, 0), m.id`, mailboxID, after, upto, accountID)
	if err != nil {
		return nil, err
	}
	return scanSentMessages(rows)
}

// MaxMessageID liefert die höchste messages.id (aller Konten; 0 = keine).
// Nachrichten werden nie gelöscht, die IDs steigen: Alles bis zu dieser ID
// ist gespiegelt (W2, Hochwassermarke).
func (s *SQLite) MaxMessageID(ctx context.Context) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(max(id), 0) FROM messages`).Scan(&id)
	return id, err
}

// SentCheckMark liefert die Hochwassermarke der Versanderkennung eines
// Kontos (sent_check_marks; Migration 0016, W2): die höchste messages.id,
// die eine vollständige Prüfung gesehen hat. ok false = noch keine.
func (s *SQLite) SentCheckMark(ctx context.Context, accountID int64) (last int64, ok bool, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT last_message_id FROM sent_check_marks WHERE account_id = ?`, accountID).Scan(&last)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return last, err == nil, err
}

// SetSentCheckMark setzt die Hochwassermarke eines Kontos; sie sinkt nie.
func (s *SQLite) SetSentCheckMark(ctx context.Context, accountID, last int64) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO sent_check_marks(account_id, last_message_id) VALUES (?, ?)
		ON CONFLICT(account_id) DO UPDATE SET last_message_id = max(last_message_id, excluded.last_message_id)`, accountID, last)
	return err
}

// SetFallbackChecked vermerkt, dass das ganze Zeitfenster eines Entwurfs
// im Stand contentChangedAt geprüft ist (drafts.fallback_checked_at; W2).
// Hat sich der Inhalt inzwischen geändert (content_changed_at weicht ab),
// bleibt der Vermerk aus: Die nächste Prüfung prüft das neue Fenster.
func (s *SQLite) SetFallbackChecked(ctx context.Context, draftID int64, contentChangedAt time.Time) error {
	ms := contentChangedAt.UnixMilli()
	_, err := s.db.ExecContext(ctx, `UPDATE drafts SET fallback_checked_at = ? WHERE id = ? AND content_changed_at = ?`, ms, draftID, ms)
	return err
}

// sentCheckRevKey ist der Schlüssel in meta, unter dem steht, nach welchem
// Stand der Regeln die offenen Entwürfe eines Kontos zuletzt vollständig
// im Rückfall geprüft wurden (A05 Teil 1, ohne Migration).
func sentCheckRevKey(accountID int64) string { return fmt.Sprintf("sent_check_rev/%d", accountID) }

// SentCheckRev liefert den Stand der Regeln, nach dem der Rückfall die
// offenen Entwürfe des Kontos zuletzt vollständig geprüft hat (0 = nie,
// also vor A05).
func (s *SQLite) SentCheckRev(ctx context.Context, accountID int64) (int, error) {
	var v string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, sentCheckRevKey(accountID)).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	n, _ := strconv.Atoi(v) // unlesbar: 0, die nächste Prüfung prüft neu
	return n, nil
}

// SetSentCheckRev vermerkt den Stand der Regeln nach einer vollständigen
// Prüfung.
func (s *SQLite) SetSentCheckRev(ctx context.Context, accountID int64, rev int) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO meta(key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, sentCheckRevKey(accountID), strconv.Itoa(rev))
	return err
}

// DraftReplacedBy liefert die lokale ID der eigenen Antwort, durch die die
// Versanderkennung den Entwurf draftID als ersetzt geschlossen hat (A06
// Teil 4), aus dem Audit (drafts.replaced_detected), ohne Migration. Das
// Audit-Ereignis trägt denselben Zeitpunkt wie closed_at; gesucht wird über
// den Index audit_events_ts in ±1 s. ok false: keins (anders geschlossen
// oder schon aus dem Audit rotiert).
func (s *SQLite) DraftReplacedBy(ctx context.Context, draftID int64, closedAt time.Time) (replyID int64, ok bool, err error) {
	if closedAt.IsZero() {
		return 0, false, nil
	}
	var params string
	err = s.db.QueryRowContext(ctx, `SELECT params_redacted FROM audit_events WHERE ts BETWEEN ? AND ?
		AND operation = 'drafts.replaced_detected' AND result = 'ok'
		AND EXISTS (SELECT 1 FROM json_each(CASE WHEN json_valid(audit_events.targets) THEN audit_events.targets ELSE '[]' END)
		WHERE value = ?) ORDER BY id DESC LIMIT 1`,
		closedAt.UnixMilli()-1000, closedAt.UnixMilli()+1000, "draft:"+strconv.FormatInt(draftID, 10)).Scan(&params)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	var p struct {
		Reply int64 `json:"reply_message_id"`
	}
	if err := json.Unmarshal([]byte(params), &p); err != nil {
		return 0, false, fmt.Errorf("store: audit params of a replaced draft: %w", err)
	}
	return p.Reply, true, nil
}

// EditedReplyInDrafts meldet, ob im Entwürfe-Ordner eine Nachricht des
// Kontos liegt, die nach after datiert ist, deren In-Reply-To die
// Message-ID des Originals original ist und die keine von PostKauz
// abgelegte Kopie ist (Message-ID keines Entwurfs des Kontos): Der Mensch
// bearbeitet die Antwort dann in Gmail unter neuer Message-ID weiter (A06
// Nachbesserung 1, Sicherung c für ersetzte Entwürfe). „Im Entwürfe-Ordner“
// heißt hier vorsichtig: in irgendeinem Ordner mit \Draft, mit Rolle
// drafts oder im Ablageordner eines Entwurfs. Gesucht wird wie bei
// SentReplies nur im Verlauf des Originals (thread_refs → messages_thread);
// Gmail führt eine weiterbearbeitete Antwort dort, weil sie References auf
// das Original trägt.
//
// A12 Teil 1: Geliefert wird die lokale ID der jüngsten solchen Nachricht
// (0 = keine), damit der Stand der Serverkopie sie nennen kann.
func (x *DraftTx) EditedReplyInDrafts(accountID, original int64, after time.Time) (int64, error) {
	var h string
	err := x.tx.QueryRowContext(x.ctx, `SELECT trim(COALESCE(message_id_header, ''), `+trimIDChars+`) FROM messages
		WHERE id = ? AND account_id = ?`, original, accountID).Scan(&h)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && h == "") {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	// Wie replies(): erst der Thread des Originals über thread_refs, dann
	// seine Nachrichten über messages_thread (Nachbesserung 2; vorher alle
	// Nachrichten des Kontos).
	var found int64
	err = x.tx.QueryRowContext(x.ctx, `SELECT COALESCE((SELECT m.id FROM thread_refs r CROSS JOIN messages m ON m.thread_id = r.thread_id
		WHERE r.account_id = ? AND r.ref_id = ? AND m.account_id = r.account_id
		AND trim(COALESCE(m.in_reply_to, ''), `+trimIDChars+`) = ?
		AND COALESCE(m.date_header, m.internal_date, 0) > ?
		AND EXISTS (SELECT 1 FROM message_mailboxes dl JOIN mailboxes db ON db.id = dl.mailbox_id
			WHERE dl.message_id = m.id AND (dl.flag_draft = 1 OR db.role = 'drafts'
				OR db.id IN (SELECT remote_mailbox_id FROM drafts WHERE account_id = m.account_id AND remote_mailbox_id IS NOT NULL)))
		AND NOT EXISTS (SELECT 1 FROM drafts od WHERE od.account_id = m.account_id AND od.message_id_header = m.message_id_header)
		ORDER BY COALESCE(m.date_header, m.internal_date, 0) DESC, m.id DESC LIMIT 1), 0)`,
		accountID, h, h, after.UnixMilli()).Scan(&found)
	return found, err
}

// DraftMissingSince liefert den Zeitpunkt, zu dem der Sync zuletzt bemerkt
// hat, dass die Kopie des Entwurfs draftID aus dem Entwürfe-Ordner fehlt
// (A07 Teil 4, Auffangregel „Kopie weg“): ts des jüngsten Audit-Eintrags
// drafts.remote_check mit Grund missing und Ziel draft:<id>, nicht vor
// since (der letzten Ablage). Ohne Migration aus dem Audit, über den Index
// audit_events_ts (Bereich since bis heute). ok false: keiner (etwa nach
// einer Rotation des Audits); dann gilt die Regel nicht.
func (s *SQLite) DraftMissingSince(ctx context.Context, draftID int64, since time.Time) (at time.Time, ok bool, err error) {
	// Nachtrag 1, B2: Der jüngste Eintrag mit Grund missing oder present
	// zählt; ist es present (die Kopie kam nachweisbar zurück), fehlt sie
	// seitdem nicht, und missing-Einträge davor zählen nicht mehr. A12
	// Teil 1 (d) (iv): moved (die aktuelle Kopie liegt unter neuer UID)
	// zählt wie present; moved einer früheren Kopie (previous) nicht.
	var ts int64
	var reason string
	err = s.db.QueryRowContext(ctx, `SELECT ts, reason FROM audit_events WHERE ts >= ?
		AND operation = 'drafts.remote_check' AND reason IN ('missing', 'present', 'moved') AND result = 'ok'
		AND (reason != 'moved' OR NOT COALESCE(json_extract(params_redacted, '$.previous'), 0))
		AND EXISTS (SELECT 1 FROM json_each(CASE WHEN json_valid(audit_events.targets) THEN audit_events.targets ELSE '[]' END)
		WHERE value = ?) ORDER BY ts DESC, id DESC LIMIT 1`,
		since.UnixMilli(), "draft:"+strconv.FormatInt(draftID, 10)).Scan(&ts, &reason)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && reason != "missing") {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return time.UnixMilli(ts).UTC(), true, nil
}

// DraftCloseEvent ist der Audit-Eintrag, mit dem das System bzw. ein Agent
// einen Entwurf geschlossen hat (Grund und Parameter, ohne Inhalt).
type DraftCloseEvent struct {
	Operation string
	Reason    string
	Params    json.RawMessage
	// KeyID: wer geschlossen hat ("cli", "key:<name>" oder "system"; A11
	// Teil 1 (d): requested_by einer erneuten Papierkorb-Aktion).
	KeyID string
}

// DraftClosedBy liefert den Audit-Eintrag, der den Entwurf draftID zum
// Zeitpunkt closedAt geschlossen hat, soweit er einen eigenen Grund trägt
// (A06 Teil 4 replaced, A07 Teil 4 copy_gone, A07 Teil 5
// superseded_by_draft, A11 Teil 2 discarded); ohne Migration, gesucht wie DraftReplacedBy in ±1 s
// über den Index audit_events_ts. Bei drafts.supersede muss draftID der
// alte Entwurf (params.draft_id) sein, nie der Nachfolger, der im selben
// Eintrag als Ziel steht (Nachtrag 1 zu A07, B6). ok false: anders geschlossen oder schon
// aus dem Audit rotiert.
func (s *SQLite) DraftClosedBy(ctx context.Context, draftID int64, closedAt time.Time) (ev DraftCloseEvent, ok bool, err error) {
	if closedAt.IsZero() {
		return ev, false, nil
	}
	var params string
	err = s.db.QueryRowContext(ctx, `SELECT operation, COALESCE(reason, ''), params_redacted, COALESCE(api_key_id, '') FROM audit_events
		WHERE ts BETWEEN ? AND ?
		AND operation IN ('drafts.replaced_detected', 'drafts.copy_gone_detected', 'drafts.supersede', 'drafts.discard') AND result = 'ok'
		AND reason IN ('replaced', 'copy_gone', 'copy_trashed', 'superseded_by_draft', 'discarded')
		AND EXISTS (SELECT 1 FROM json_each(CASE WHEN json_valid(audit_events.targets) THEN audit_events.targets ELSE '[]' END)
		WHERE value = ?)
		AND (operation != 'drafts.supersede' OR (json_valid(params_redacted) AND json_extract(params_redacted, '$.draft_id') = ?))
		ORDER BY id DESC LIMIT 1`,
		closedAt.UnixMilli()-1000, closedAt.UnixMilli()+1000, "draft:"+strconv.FormatInt(draftID, 10), draftID).Scan(&ev.Operation, &ev.Reason,
		&params, &ev.KeyID)
	if errors.Is(err, sql.ErrNoRows) {
		return DraftCloseEvent{}, false, nil
	}
	if err != nil {
		return DraftCloseEvent{}, false, err
	}
	ev.Params = json.RawMessage(params)
	return ev, true, nil
}

// DraftSentBy liefert den Audit-Eintrag drafts.sent_detected, mit dem das
// System den Entwurf draftID zum Zeitpunkt closedAt als gesendet erkannt
// hat (A09 Teil 1: Parameter recipients_added beim Weg über den Verlauf),
// seit A14 Teil 2 (a) auch drafts.mark_sent (der Mensch an der CLI; Grund
// im Eintrag leer, Operation entscheidet); ohne Migration, gesucht wie
// DraftClosedBy in ±1 s über den Index audit_events_ts. ok false: anders
// geschlossen oder schon aus dem Audit rotiert.
func (s *SQLite) DraftSentBy(ctx context.Context, draftID int64, closedAt time.Time) (ev DraftCloseEvent, ok bool, err error) {
	if closedAt.IsZero() {
		return ev, false, nil
	}
	var params string
	err = s.db.QueryRowContext(ctx, `SELECT operation, COALESCE(reason, ''), params_redacted FROM audit_events WHERE ts BETWEEN ? AND ?
		AND operation IN ('drafts.sent_detected', 'drafts.mark_sent') AND result = 'ok' AND dry_run = 0
		AND EXISTS (SELECT 1 FROM json_each(CASE WHEN json_valid(audit_events.targets) THEN audit_events.targets ELSE '[]' END)
		WHERE value = ?)
		ORDER BY id DESC LIMIT 1`,
		closedAt.UnixMilli()-1000, closedAt.UnixMilli()+1000, "draft:"+strconv.FormatInt(draftID, 10)).Scan(&ev.Operation, &ev.Reason, &params)
	if errors.Is(err, sql.ErrNoRows) {
		return DraftCloseEvent{}, false, nil
	}
	if err != nil {
		return DraftCloseEvent{}, false, err
	}
	ev.Params = json.RawMessage(params)
	return ev, true, nil
}

// NewMailSubjectsInDrafts liefert die Betreffs der Nachrichten des Kontos,
// die im Entwürfe-Ordner liegen (wie EditedReplyInDrafts: \Draft, Rolle
// drafts oder Ablageordner eines Entwurfs), nach after datiert sind, kein
// In-Reply-To tragen und keine Kopie von PostKauz sind (Message-ID keines
// Entwurfs des Kontos). Nachtrag 1 zu A07, B1: Auffangregel „Kopie weg“ bei
// neuen Mails, die der Mensch im Mailprogramm weiterbearbeitet. Gelesen
// über den Index messages_account_date; die Menge ist klein (Entwürfe).
// A12 Teil 1: mit der lokalen ID je Nachricht, die jüngste zuerst.
// A16 Teil 3 (d): bekannte Gmail-Vorlagen (Stand now) zählen nicht; ist
// nichts darüber bekannt, zählt die Nachricht wie ein Entwurf.
func (x *DraftTx) NewMailSubjectsInDrafts(accountID int64, after, now time.Time) ([]DraftSubject, error) {
	rows, err := x.tx.QueryContext(x.ctx, `SELECT m.id, COALESCE(m.subject, '') FROM messages m WHERE m.account_id = ?
		AND COALESCE(m.date_header, m.internal_date, 0) > ?
		AND trim(COALESCE(m.in_reply_to, ''), `+trimIDChars+`) = ''
		AND EXISTS (SELECT 1 FROM message_mailboxes dl JOIN mailboxes db ON db.id = dl.mailbox_id
			WHERE dl.message_id = m.id AND (dl.flag_draft = 1 OR db.role = 'drafts'
				OR db.id IN (SELECT remote_mailbox_id FROM drafts WHERE account_id = m.account_id AND remote_mailbox_id IS NOT NULL)))
		AND NOT EXISTS (SELECT 1 FROM drafts od WHERE od.account_id = m.account_id AND od.message_id_header = m.message_id_header)
		AND NOT `+templateSQL+`
		ORDER BY COALESCE(m.date_header, m.internal_date, 0) DESC, m.id DESC`,
		accountID, after.UnixMilli(), templateSince(now))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DraftSubject
	for rows.Next() {
		var s DraftSubject
		if err := rows.Scan(&s.ID, &s.Subject); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// DraftSubject ist eine Nachricht im Entwürfe-Ordner mit ihrem Betreff
// (NewMailSubjectsInDrafts).
type DraftSubject struct {
	ID      int64
	Subject string
}
