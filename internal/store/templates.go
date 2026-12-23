package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
)

// Vermerk über Gmail-Vorlagen (A16, ADR-011): in meta je Konto unter
// gmail_templates/<Konto-ID>. Geschrieben nur vom Sync-Prozess nach der
// Abfrage am Server (internal/mailsync/templates.go), gelesen von Suche,
// Anzeige, Entwurfsprüfung und doctor. RemoveAccount löscht ihn.
const templateKeyPrefix = "gmail_templates/"

// TemplateMaxAge: so lange gilt der letzte erfolgreiche Stand, wenn die
// Abfrage scheitert (A16 Teil 2 (d)).
const TemplateMaxAge = 48 * time.Hour

// TemplateResultOK ist TemplateState.Result nach einer gelungenen Abfrage;
// sonst steht dort der Grund.
const TemplateResultOK = "ok"

// TemplateSkipPrefix steht vor den Gründen, aus denen gar nicht erst
// angemeldet wird (kein Fehler, die Abfrage passt nicht zum Konto).
const TemplateSkipPrefix = "skipped_"

// TemplateState ist der Vermerk eines Kontos.
type TemplateState struct {
	// LastAttempt und LastSuccess in Unix-Millisekunden (0 = nie).
	LastAttempt int64 `json:"last_attempt"`
	LastSuccess int64 `json:"last_success"`
	// IDs: lokale Nachrichten, die der Server zuletzt als Vorlage nannte und
	// die weder To noch Cc noch Bcc haben.
	IDs []int64 `json:"ids"`
	// Hits: Zahl der Treffer am Server bei der letzten gelungenen Abfrage,
	// auch die nicht gespiegelten und die mit Empfänger.
	Hits int `json:"hits"`
	// Result: TemplateResultOK oder Grund; leer vor dem ersten Ergebnis.
	Result string `json:"result"`
	// Emptied: Vorlagen, die beim Leerwerden der Liste darin standen und
	// noch im Entwürfe-Ordner liegen (Teil 2 (e)).
	Emptied []int64 `json:"emptied"`
}

// templateIDsSQL liefert die IDs aller geltenden Vorlagen: im Vermerk, der
// Vermerk nicht älter als TemplateMaxAge (Platzhalter: templateSince), ohne
// To und Cc (Bcc prüft der Sync beim Schreiben) und laut Spiegel noch in
// einem Entwürfe-Ordner.
const templateIDsSQL = `SELECT m.id FROM meta tmeta, json_each(CASE WHEN json_valid(tmeta.value) THEN tmeta.value ELSE '{}' END, '$.ids') tv
	JOIN messages m ON m.id = tv.value AND tmeta.key = '` + templateKeyPrefix + `' || m.account_id
	WHERE tmeta.key >= '` + templateKeyPrefix + `' AND tmeta.key < 'gmail_templates0'
	AND json_extract(CASE WHEN json_valid(tmeta.value) THEN tmeta.value ELSE '{}' END, '$.last_success') >= ?
	AND json_array_length(m.to_addrs) = 0 AND json_array_length(m.cc_addrs) = 0
	AND ` + DraftsFolderSQL

// templateSQL ist die Bedingung „ist eine Gmail-Vorlage" für die Nachricht m.
const templateSQL = `m.id IN (` + templateIDsSQL + `)`

func templateSince(now time.Time) int64 { return now.Add(-TemplateMaxAge).UnixMilli() }

func templateKey(accountID int64) string { return templateKeyPrefix + strconv.FormatInt(accountID, 10) }

func templateState(ctx context.Context, q rowQuerier, accountID int64) (st TemplateState, found bool, err error) {
	var v string
	err = q.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, templateKey(accountID)).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return st, false, nil
	}
	if err != nil {
		return st, false, fmt.Errorf("store: read template note: %w", err)
	}
	if json.Unmarshal([]byte(v), &st) != nil {
		// Unlesbar gilt wie „nie gefragt"; die nächste Abfrage überschreibt ihn.
		return TemplateState{}, true, nil
	}
	return st, true, nil
}

func (x *DraftTx) putTemplateState(accountID int64, st TemplateState) error {
	if st.IDs == nil {
		st.IDs = []int64{}
	}
	if st.Emptied == nil {
		st.Emptied = []int64{}
	}
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	if _, err := x.tx.ExecContext(x.ctx, `INSERT INTO meta(key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		templateKey(accountID), string(b)); err != nil {
		return fmt.Errorf("store: write template note: %w", err)
	}
	return nil
}

// TemplateState liefert den Vermerk des Kontos; found false: keiner.
func (s *SQLite) TemplateState(ctx context.Context, accountID int64) (st TemplateState, found bool, err error) {
	return templateState(ctx, s.db, accountID)
}

// NoteTemplateAttempt vermerkt den Versuch, vor dem Verbindungsaufbau: Der
// Takt zählt ab hier, auch wenn der Prozess danach endet.
func (s *SQLite) NoteTemplateAttempt(ctx context.Context, accountID int64, now time.Time) error {
	return s.DraftTx(ctx, func(x *DraftTx) error {
		st, _, err := templateState(x.ctx, x.tx, accountID)
		if err != nil {
			return err
		}
		st.LastAttempt = now.UnixMilli()
		return x.putTemplateState(accountID, st)
	})
}

// NoteTemplateSkip vermerkt, warum gar nicht erst gefragt wurde (kein
// Versuch, kein Audit). Geschrieben wird nur bei geändertem Grund.
func (s *SQLite) NoteTemplateSkip(ctx context.Context, accountID int64, reason string) error {
	st, _, err := s.TemplateState(ctx, accountID)
	if err != nil || st.Result == reason {
		return err
	}
	return s.DraftTx(ctx, func(x *DraftTx) error {
		st, _, err := templateState(x.ctx, x.tx, accountID)
		if err != nil {
			return err
		}
		st.Result = reason
		return x.putTemplateState(accountID, st)
	})
}

// TemplateMessage ist eine gespiegelte Nachricht hinter einem Treffer.
type TemplateMessage struct {
	ID   int64
	Blob string // SHA-256 der Rohmail; leer = nur Kopf gespiegelt
}

// TemplateMessages ordnet UIDs des Ordners den gespiegelten Nachrichten zu.
// ok false: Der Ordner ist im Spiegel unbekannt oder hat eine andere
// UIDVALIDITY. Unbekannte UIDs fehlen in der Antwort.
func (s *SQLite) TemplateMessages(ctx context.Context, mailboxID int64, uidValidity uint32, uids []uint32) (msgs []TemplateMessage, ok bool, err error) {
	if uids == nil {
		uids = []uint32{}
	}
	b, err := json.Marshal(uids)
	if err != nil {
		return nil, false, err
	}
	err = s.DraftReadTx(ctx, func(x *DraftTx) error {
		c, err := x.MailboxCursor(mailboxID)
		if err != nil || !c.Found || c.UIDValidity != uidValidity {
			return err
		}
		ok = true
		rows, err := x.tx.QueryContext(x.ctx, `SELECT m.id, COALESCE(m.blob_sha256, '') FROM message_mailboxes mm
			JOIN messages m ON m.id = mm.message_id
			WHERE mm.mailbox_id = ? AND mm.uid IN (SELECT value FROM json_each(?)) ORDER BY m.id`, mailboxID, string(b))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var t TemplateMessage
			if err := rows.Scan(&t.ID, &t.Blob); err != nil {
				return err
			}
			msgs = append(msgs, t)
		}
		return rows.Err()
	})
	return msgs, ok, err
}

// TemplateOutcome ist das Ergebnis einer Abfrage.
type TemplateOutcome struct {
	// Reason ist der Fehlergrund; leer = gelungen.
	Reason string
	// IDs (lokal, ohne Empfänger) und Hits (Treffer am Server) nur bei Erfolg.
	IDs  []int64
	Hits int
}

// FinishTemplates schreibt das Ergebnis einer Abfrage in den Vermerk. Bei
// einem Fehler ändert sich nur der Grund; IDs, LastSuccess und Emptied
// bleiben, der alte Stand gilt bis TemplateMaxAge. Hat sich die Menge
// geändert oder ist der Fehlergrund neu, entsteht event in derselben
// Transaktion; count ist die neue Zahl der Vorlagen.
func (s *SQLite) FinishTemplates(ctx context.Context, accountID int64, o TemplateOutcome, now time.Time, event func(count int) audit.Event) error {
	return s.DraftTx(ctx, func(x *DraftTx) error {
		st, _, err := templateState(x.ctx, x.tx, accountID)
		if err != nil {
			return err
		}
		note := false
		if o.Reason != "" {
			note = st.Result != o.Reason
			st.Result = o.Reason
		} else {
			ids := slices.Compact(slices.Sorted(slices.Values(o.IDs)))
			note = !slices.Equal(ids, st.IDs)
			if o.Hits == 0 {
				// Leere Antwort: gilt, aber was noch im Entwürfe-Ordner liegt,
				// bleibt als Hinweis stehen (label:^cr könnte geändert sein).
				if st.Emptied, err = inDraftsFolder(x.ctx, x.tx, slices.Concat(st.IDs, st.Emptied)); err != nil {
					return err
				}
			} else {
				st.Emptied = nil
			}
			st.IDs, st.Hits, st.LastSuccess, st.Result = ids, o.Hits, now.UnixMilli(), TemplateResultOK
		}
		if err := x.putTemplateState(accountID, st); err != nil {
			return err
		}
		if !note {
			return nil
		}
		_, err = x.AppendAudit(event(len(st.IDs)))
		return err
	})
}

type rowsQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func queryIDs(ctx context.Context, q rowsQuerier, query string, args ...any) ([]int64, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// inDraftsFolder liefert aus ids die, die noch in einem Entwürfe-Ordner liegen.
func inDraftsFolder(ctx context.Context, q rowsQuerier, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	b, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	return queryIDs(ctx, q, `SELECT m.id FROM messages m WHERE m.id IN (SELECT value FROM json_each(?)) AND `+DraftsFolderSQL+` ORDER BY m.id`, string(b))
}

// TemplatesAmong liefert aus ids die Nachrichten, die jetzt als Vorlage
// gelten (Kennzeichen template der Anzeige).
func (s *SQLite) TemplatesAmong(ctx context.Context, ids []int64, now time.Time) (map[int64]bool, error) {
	out := map[int64]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	b, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	found, err := queryIDs(ctx, s.db, templateIDsSQL+` AND m.id IN (SELECT value FROM json_each(?))`, templateSince(now), string(b))
	if err != nil {
		return nil, fmt.Errorf("store: templates: %w", err)
	}
	for _, id := range found {
		out[id] = true
	}
	return out, nil
}

// TemplateStatus ist der Stand eines Kontos für doctor.
type TemplateStatus struct {
	TemplateState
	// Noted: Es gibt einen Vermerk.
	Noted bool
	// Current: Vorlagen, die jetzt gelten. EmptiedLeft: aus Emptied, was noch
	// in einem Entwürfe-Ordner liegt.
	Current, EmptiedLeft int
}

// TemplateStatusOf liefert den Stand des Kontos.
func (s *SQLite) TemplateStatusOf(ctx context.Context, accountID int64, now time.Time) (TemplateStatus, error) {
	var t TemplateStatus
	var err error
	if t.TemplateState, t.Noted, err = s.TemplateState(ctx, accountID); err != nil || !t.Noted {
		return t, err
	}
	current, err := s.TemplatesAmong(ctx, t.IDs, now)
	if err != nil {
		return t, err
	}
	t.Current = len(current)
	left, err := inDraftsFolder(ctx, s.db, t.Emptied)
	t.EmptiedLeft = len(left)
	return t, err
}
