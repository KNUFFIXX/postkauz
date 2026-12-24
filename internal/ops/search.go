package ops

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/contacts"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/search"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// Volltextsuche (S1.7): Abfragesprache in docs/cli.md, Abschnitt 2d;
// Index und Ranking in docs/datenmodell.md, „Volltextsuche".

// SearchRepo führt übersetzte Suchen aus (internal/store).
type SearchRepo interface {
	Search(ctx context.Context, p store.SearchParams) (store.SearchResult, error)
	IndexPending(ctx context.Context, accountID int64) (int, error)
	// A10 Teil 3: Rollen der Ordner, Termin geplanter Nachrichten und
	// eigene Adressen (für is:scheduled).
	MessageRoles(ctx context.Context, ids []int64) (map[int64][]string, error)
	ScheduledAt(ctx context.Context, ids []int64, notBefore time.Time) (map[int64]time.Time, error)
	// A16: welche davon jetzt als Gmail-Vorlage gelten.
	TemplatesAmong(ctx context.Context, ids []int64, now time.Time) (map[int64]bool, error)
	OwnAddrs(ctx context.Context, accountID int64) ([]store.OwnAddr, error)
}

// SearchHitOutput ist ein Treffer von messages.search: Kopf und Snippet,
// keine Bodies (Scope mail:search, docs/sicherheit.md).
type SearchHitOutput struct {
	ID       int64  `json:"id"`
	Account  string `json:"account"`
	ThreadID int64  `json:"thread_id,omitempty"`
	Date     string `json:"date,omitempty"`
	From     string `json:"from"`
	// FromContact: Name des Absenders aus den Kontakten des Betreibers
	// (A20); fehlt ohne Kontakt.
	FromContact    string   `json:"from_contact,omitempty"`
	Subject        string   `json:"subject"`
	Snippet        string   `json:"snippet"`
	Flags          []string `json:"flags"`
	HasAttachments bool     `json:"has_attachments"`
	// HasPhotos: mindestens ein Foto, inline oder als Anhang (A13 Teil 2).
	HasPhotos     bool     `json:"has_photos"`
	DeletedRemote bool     `json:"deleted_remote"`
	RemoteStatus  string   `json:"remote_status"` // A4: present | imported_only | deleted_remote
	Tags          []string `json:"tags"`          // lokale Tags (E5, T2)
	// Roles: sortierte Rollen der Ordner, in denen die Nachricht liegt,
	// wie mailboxes in messages.get, ohne virtuelle Sichten; importierte
	// Ordner als „import“; leer ohne Serverkopie und Importordner. Gesendet
	// ist, was die Rolle sent trägt (A10 Teil 3).
	Roles []string `json:"roles"`
	// ScheduledFor: im Mailprogramm zum Senden geplant, noch nicht gesendet.
	ScheduledFor string `json:"scheduled_for,omitempty"`
	// Template: bekannte Gmail-Vorlage (A16), kein Entwurf.
	Template bool    `json:"template,omitempty"`
	Score    float64 `json:"score"`
	// ContactsOn: Das Konto hat eine Kontaktdatei; nur für die Textausgabe
	// der CLI (Schutz der Marke [contact]).
	ContactsOn bool `json:"-"`
	// Cursor ist die Position nach diesem Treffer: Mit ihm setzt eine
	// Folgeanfrage genau dahinter fort (auch mitten in einer NDJSON-Liste).
	Cursor string `json:"cursor"`
}

// SearchExplain zeigt die Übersetzung der Anfrage (--explain).
type SearchExplain struct {
	Query   string          `json:"query"`
	Scope   string          `json:"scope"` // Konto oder "all accounts"
	Order   string          `json:"order"` // relevance | date
	Terms   []search.Term   `json:"terms"`
	Filters []search.Filter `json:"filters"`
	Ignored []string        `json:"ignored,omitempty"`
	SQL     string          `json:"sql"` // Anweisung mit Parametern (?), ohne Nutzertext
}

// SearchOutput ist die Ausgabe von messages.search (Betreff, Absender und
// Snippet stammen aus Mails: Untrusted-Hülle).
type SearchOutput struct {
	Envelope
	Hits []SearchHitOutput `json:"hits"`
	// Total zählt alle Treffer der Anfrage (0 auf einer leeren Folgeseite).
	Total      int    `json:"total"`
	NextCursor string `json:"next_cursor,omitempty"`
	Order      string `json:"order"`
	// IndexPending: so viele Nachrichten warten noch auf den Index (der
	// nächste Sync nimmt sie auf); sie fehlen in den Treffern.
	IndexPending int            `json:"index_pending"`
	Explain      *SearchExplain `json:"explain,omitempty"`
}

// searchOutputSchema ist das Ausgabeschema von messages.search (auch Teil
// von mailboxes.overview).
const searchOutputSchema = `{
  "type": "object",
  "properties": {
    ` + envelopeProps + `,
    "hits": {"type": "array", "items": {"type": "object", "properties": {
      "id": {"type": "integer"}, "account": {"type": "string"}, "thread_id": {"type": "integer"},
      "date": {"type": "string", "format": "date-time"}, "from": {"type": "string"}, ` + fromContactSchema + `, "subject": {"type": "string"},
      "snippet": {"type": "string"},
      "flags": {"type": "array", "items": {"type": "string", "enum": ["seen", "flagged", "answered", "draft"]}},
      "has_attachments": {"type": "boolean", "description": "Content-Disposition attachment only; photos from phone apps often come inline, see has_photos"}, "has_photos": {"type": "boolean", "description": "at least one photo, inline or attached (not a logo or icon)"}, "deleted_remote": {"type": "boolean"}, "remote_status": {"type": "string", "enum": ["present", "imported_only", "deleted_remote"]}, "score": {"type": "number"},
      "tags": {"type": "array", "items": {"type": "string"}},
      "roles": {"type": "array", "items": {"type": "string"}, "description": "roles of the mailboxes holding the message, sorted (sent = sent; import = imported folder)"},
      "scheduled_for": {"type": "string", "format": "date-time", "description": "scheduled in the mail client for this time; not sent yet"},
      "template": {"type": "boolean", "description": "true: a Gmail template, not a draft; left out otherwise"},
      "cursor": {"type": "string"}},
      "required": ["id", "account", "from", "subject", "snippet", "flags", "has_attachments", "has_photos", "deleted_remote", "remote_status", "tags", "roles", "score", "cursor"]}},
    "total": {"type": "integer"}, "next_cursor": {"type": "string"},
    "order": {"type": "string", "enum": ["relevance", "date"]}, "index_pending": {"type": "integer"},
    "explain": {"type": "object", "properties": {
      "query": {"type": "string"}, "scope": {"type": "string"}, "order": {"type": "string"},
      "terms": {"type": "array"}, "filters": {"type": "array"}, "ignored": {"type": "array"}, "sql": {"type": "string"}},
      "required": ["query", "scope", "order", "terms", "filters", "sql"]}
  },
  "required": ["untrusted", "source", "notice", "hits", "total", "order", "index_pending"]
}`

// Grenzen von messages.search.
const (
	DefaultSearchLimit = 20
	MaxSearchLimit     = 500
)

// MessagesSearch durchsucht den lokalen Spiegel: Freitext mit deutscher
// Stammform und Teilwörtern, Phrasen, Ausschluss, Operatoren; Ranking aus
// BM25 und Datum, Cursor-Paginierung. Lesend (R0), Scope mail:search.
func MessagesSearch(accounts AccountRepo, repo SearchRepo, names *contacts.Source) Operation {
	return Operation{
		Name:       "messages.search",
		Scope:      policy.ScopeMailSearch,
		Risk:       policy.R0,
		Idempotent: true,
		Summary:    "Search mirrored messages: words (German word forms, parts of compounds), \"phrases\", -exclusions and operators such as from:, has:attachment, after:.",
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "query": {"type": "string", "minLength": 1, "maxLength": 1024, "description": "query language, see docs/cli.md"},
    "account": {"type": "string", "pattern": "^[a-z0-9][a-z0-9-]{0,62}$", "description": "only this account (default: all)"},
    "mailbox": {"type": "string", "minLength": 1, "description": "only this mailbox: path (with subfolders) or role, like in:"},
    "limit": {"type": "integer", "minimum": 1, "maximum": 500, "description": "hits per page (default 20)"},
    "cursor": {"type": "string", "description": "next_cursor (or a hit's cursor) of the same query"},
    "explain": {"type": "boolean", "description": "include how the query was translated"}
  },
  "required": ["query"],
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(searchOutputSchema),
		// Ins Audit: Zahl der Suchbegriffe und Art der Operatoren, nie der
		// Suchtext (er kann Namen und Inhalte enthalten).
		Redact: func(raw json.RawMessage) (json.RawMessage, []string) {
			var in struct {
				Query   string `json:"query"`
				Account string `json:"account"`
				Mailbox string `json:"mailbox"`
				Limit   int    `json:"limit"`
				Cursor  string `json:"cursor"`
				Explain bool   `json:"explain"`
			}
			if json.Unmarshal(raw, &in) != nil {
				return json.RawMessage(`{"invalid_input":true}`), nil
			}
			p := map[string]any{"limit": in.Limit, "cursor": in.Cursor != "", "explain": in.Explain, "mailbox": in.Mailbox != ""}
			if q, err := search.Parse(in.Query, nil); err == nil {
				kinds := []string{}
				for _, f := range q.Filters {
					kinds = append(kinds, f.Kind)
				}
				for _, t := range q.Terms {
					if t.Field != "" {
						kinds = append(kinds, t.Field)
					}
				}
				p["terms"], p["operators"] = len(q.Terms), kinds
			} else {
				p["query_error"] = true
			}
			b, _ := json.Marshal(p)
			if AccountNameRE.MatchString(in.Account) {
				return b, []string{"account:" + in.Account}
			}
			return b, nil
		},
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in searchInput
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			return runSearch(ctx, accounts, repo, names.View(), in)
		},
	}
}

// searchInput ist die Eingabe von messages.search.
type searchInput struct {
	Query   string `json:"query"`
	Account string `json:"account,omitempty"`
	Mailbox string `json:"mailbox,omitempty"`
	Limit   int    `json:"limit,omitempty"`
	Cursor  string `json:"cursor,omitempty"`
	Explain bool   `json:"explain,omitempty"`
}

// runSearch führt eine Suche aus (messages.search, mailboxes.overview).
func runSearch(ctx context.Context, accounts AccountRepo, repo SearchRepo, view *contacts.View, in searchInput) (SearchOutput, error) {
	switch {
	case in.Limit == 0:
		in.Limit = DefaultSearchLimit
	case in.Limit < 0 || in.Limit > MaxSearchLimit:
		return SearchOutput{}, inputErr("limit must be between 1 and %d", MaxSearchLimit)
	}
	q, err := search.Parse(in.Query, nil)
	if err != nil {
		return SearchOutput{}, queryErr(err)
	}
	if in.Mailbox != "" {
		// wie in:<mailbox> in der Anfrage (MCP: eigenes Feld)
		q.Filters = append(q.Filters, search.Filter{Kind: "mailbox", Value: in.Mailbox})
	}
	params := store.SearchParams{Limit: in.Limit, Now: time.Now(), Explain: in.Explain}
	scheduled := false
	for _, f := range q.Filters {
		scheduled = scheduled || (f.Kind == "is" && f.Value == "scheduled")
	}
	scope := "all accounts"
	if in.Account != "" {
		a, err := ResolveAccount(ctx, accounts, in.Account)
		if err != nil {
			return SearchOutput{}, err
		}
		params.AccountID, scope = a.ID, "account "+a.Name
	}
	// Der Fingerabdruck hängt nicht von den Kontakten ab: Wechselt die Datei
	// beim Blättern, gilt der Cursor weiter.
	fp := q.Fingerprint(scope)
	if err := contactTerms(ctx, accounts, view, &q, params.AccountID); err != nil {
		return SearchOutput{}, err
	}
	params.Query = q
	if in.Cursor != "" {
		c, err := search.DecodeCursor(in.Cursor, fp)
		if err != nil {
			return SearchOutput{}, queryErr(err)
		}
		params.After, params.Now = &c, time.UnixMilli(c.Now)
	}
	if scheduled {
		// A10 Teil 3: is:scheduled braucht die eigenen Adressen (Absender).
		if params.Own, err = repo.OwnAddrs(ctx, params.AccountID); err != nil {
			return SearchOutput{}, err
		}
	}
	res, err := repo.Search(ctx, params)
	if err != nil {
		return SearchOutput{}, err
	}
	out := SearchOutput{Envelope: emailEnvelope(), Hits: []SearchHitOutput{}, Total: res.Total, Order: q.Order()}
	if out.IndexPending, err = repo.IndexPending(ctx, params.AccountID); err != nil {
		return SearchOutput{}, err
	}
	ids := make([]int64, 0, len(res.Hits))
	for _, h := range res.Hits {
		ids = append(ids, h.ID)
	}
	roles, err := repo.MessageRoles(ctx, ids)
	if err != nil {
		return SearchOutput{}, err
	}
	sched, err := repo.ScheduledAt(ctx, ids, time.Now().Add(store.ScheduledLead))
	if err != nil {
		return SearchOutput{}, err
	}
	// Dasselbe „jetzt" wie die Suche, damit is:template und template
	// zusammenpassen.
	templates, err := repo.TemplatesAmong(ctx, ids, params.Now)
	if err != nil {
		return SearchOutput{}, err
	}
	for _, h := range res.Hits {
		c := search.Cursor{Fingerprint: fp, Now: params.Now.UnixMilli(), Score: h.Score, ID: h.ID}
		o := SearchHitOutput{ID: h.ID, Account: h.Account, ThreadID: h.ThreadID, Date: rfc3339(h.Date), From: h.From,
			FromContact: view.Name(h.Account, h.From), ContactsOn: view.On(h.Account), Subject: h.Subject, Snippet: h.Snippet, Flags: []string{}, HasAttachments: h.HasAttachments,
			HasPhotos: h.HasPhotos, DeletedRemote: h.DeletedRemote, RemoteStatus: h.RemoteStatus, Tags: h.Tags,
			Template: templates[h.ID], Score: h.Score, Cursor: c.Encode()}
		if o.Tags == nil {
			o.Tags = []string{}
		}
		if o.Roles = roles[h.ID]; o.Roles == nil {
			o.Roles = []string{}
		}
		if at, ok := sched[h.ID]; ok {
			o.ScheduledFor = rfc3339(at)
		}
		for _, f := range []struct {
			on   bool
			name string
		}{{h.Seen, "seen"}, {h.Flagged, "flagged"}, {h.Answered, "answered"}, {h.Draft, "draft"}} {
			if f.on {
				o.Flags = append(o.Flags, f.name)
			}
		}
		out.Hits = append(out.Hits, o)
	}
	if len(out.Hits) == in.Limit {
		out.NextCursor = out.Hits[len(out.Hits)-1].Cursor
	}
	if in.Explain {
		out.Explain = &SearchExplain{Query: in.Query, Scope: scope, Order: q.Order(), Terms: explainTerms(q.Terms, res.ContactMessages), Filters: q.Filters,
			Ignored: q.Ignored, SQL: store.SearchSQL(params)}
	}
	return out, nil
}

// queryErr macht aus Fehlern der Abfragesprache Eingabefehler (Exit 2).
func queryErr(err error) error {
	var qe *search.QueryError
	if errors.As(err, &qe) {
		return inputErr("%s", qe.Msg)
	}
	return err
}
