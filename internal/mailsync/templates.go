package mailsync

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	netmail "net/mail"
	"slices"
	"strings"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/crash"
	"github.com/KNUFFIXX/postkauz/internal/imapx"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/provider"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// Gmail-Vorlagen (A16, ADR-011): Nach einem fehlerfreien Lauf über alle
// Ordner fragt der Sync-Prozess auf einer eigenen kurzen Verbindung nach den
// Vorlagen des Kontos und vermerkt sie (store.TemplateState). Nur er hat
// Kontosperre und Zugangsdaten; ein MCP-Prozess fragt nie. Ein Fehler hält
// weder sync noch sync --watch auf und ändert den Status des Kontos nicht.

// TemplateInterval ist im Dauerbetrieb der Mindestabstand zweier Versuche
// je Konto, auch nach einem Fehler und über Neustarts (Anmeldungen am
// Server). sync ohne --watch fragt jedes Mal.
const TemplateInterval = 6 * time.Hour

// OpTemplatesRefresh ist das Systemereignis im Audit.
const OpTemplatesRefresh = "templates.refresh"

// Weitere Gründe zu denen aus imapx (gmailtemplates.go).
const (
	templateSkipOAuth2 = store.TemplateSkipPrefix + "oauth2"
	templateSkipNoAll  = store.TemplateSkipPrefix + "no_all_mailbox"
	templateErrUIDs    = "uidvalidity"    // Ordner am Server passt nicht zum Spiegel
	templateErrIntern  = "internal_error" // Panic oder Fehler der Datenbank
)

// templateQueryFunc fragt den Server; imapx.QueryGmailTemplates oder ein
// Ersatz im Test.
type templateQueryFunc func(ctx context.Context, a store.Account, cred provider.Credential, mailbox string) (imapx.GmailTemplates, error)

func queryTemplates(ctx context.Context, a store.Account, cred provider.Credential, mailbox string) (imapx.GmailTemplates, error) {
	return imapx.QueryGmailTemplates(ctx, imapx.Config{Host: a.Host, Port: a.Port, TLS: imapx.TLSMode(a.TLS),
		InsecureTestServer: a.InsecureTestServer}, a.Username, cred.Password, mailbox)
}

// templatePass ist die Vorlagen-Abfrage eines Kontos.
type templatePass struct {
	store *store.SQLite
	blobs blobGetter
	log   *slog.Logger
	acct  store.Account
	cred  provider.Credential
	query templateQueryFunc
}

type blobGetter interface {
	Get(sum string) (io.ReadCloser, error)
}

func (r *Runner) templates(a store.Account, cred provider.Credential, log *slog.Logger) *templatePass {
	q := r.queryTemplates
	if q == nil {
		q = queryTemplates
	}
	return &templatePass{store: r.Store, blobs: r.Blobs, log: log, acct: a, cred: cred, query: q}
}

// target prüft, was schon ohne Verbindung feststeht, und liefert den Ordner
// „Alle Nachrichten" im Spiegel; ok false: nicht fragen. Der Grund steht
// dann im Vermerk (außer bei Konten, die nicht Gmail sind).
func (p *templatePass) target(ctx context.Context) (box store.Mailbox, ok bool, err error) {
	gmail, _, err := p.store.AccountGmail(ctx, p.acct.ID)
	if err != nil || !gmail {
		return box, false, err
	}
	skip := ""
	switch {
	case p.cred.IsOAuth() || p.acct.AuthType == ops.AuthOAuth2:
		skip = templateSkipOAuth2
	case imapx.TLSMode(p.acct.TLS) != imapx.TLSImplicit:
		skip = imapx.TemplateSkipNoTLS
	default:
		boxes, err := p.store.Mailboxes(ctx, p.acct.ID)
		if err != nil {
			return box, false, err
		}
		i := slices.IndexFunc(boxes, func(m store.Mailbox) bool { return m.Role == string(provider.RoleAll) })
		if i < 0 {
			skip = templateSkipNoAll
			break
		}
		return boxes[i], true, nil
	}
	return box, false, p.store.NoteTemplateSkip(ctx, p.acct.ID, skip)
}

// due: Ist im Dauerbetrieb wieder ein Versuch fällig? Ein Zeitpunkt in der
// Zukunft (Uhr verstellt) zählt als fällig.
func (p *templatePass) due(ctx context.Context, now time.Time) (bool, error) {
	st, _, err := p.store.TemplateState(ctx, p.acct.ID)
	if err != nil {
		return false, err
	}
	age := now.Sub(time.UnixMilli(st.LastAttempt))
	return age < 0 || age >= TemplateInterval, nil
}

// run fragt einmal und vermerkt das Ergebnis. Bricht ctx die Abfrage ab,
// bleibt der Vermerk (bis auf den Versuch), wie er war.
func (p *templatePass) run(ctx context.Context, box store.Mailbox) {
	// Der Versuch steht vor dem Verbindungsaufbau im Vermerk; geht das
	// nicht, wird auch nicht gefragt (sonst hielte der Takt nicht).
	if err := p.store.NoteTemplateAttempt(ctx, p.acct.ID, time.Now()); err != nil {
		p.warn("Gmail templates: attempt not noted, not querying", err)
		return
	}
	var o store.TemplateOutcome
	err := crash.Do("gmail templates", func() error {
		var err error
		o, err = p.ask(ctx, box)
		return err
	})
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		o = store.TemplateOutcome{Reason: templateErrIntern}
		var te *imapx.TemplateError
		if errors.As(err, &te) {
			o.Reason = te.Reason
		}
	}
	if o.Reason != "" {
		p.log.Warn("Gmail templates not refreshed; keeping the last known list", "reason", o.Reason)
	}
	if err := p.store.FinishTemplates(store.Detach(ctx), p.acct.ID, o, time.Now(), func(count int) audit.Event {
		return p.event(o.Reason, count)
	}); err != nil {
		p.warn("Gmail templates: result not saved", err)
	}
}

// ask fragt den Server und ordnet die Treffer dem Spiegel zu.
func (p *templatePass) ask(ctx context.Context, box store.Mailbox) (store.TemplateOutcome, error) {
	var none store.TemplateOutcome
	res, err := p.query(ctx, p.acct, p.cred, box.Path)
	if err != nil {
		return none, err
	}
	msgs, ok, err := p.store.TemplateMessages(ctx, box.ID, res.UIDValidity, res.UIDs)
	if err != nil {
		return none, err
	}
	if !ok {
		return store.TemplateOutcome{Reason: templateErrUIDs}, nil
	}
	o := store.TemplateOutcome{Hits: len(res.UIDs)}
	for _, m := range msgs {
		if noRecipients(p.blobs, m.Blob) {
			o.IDs = append(o.IDs, m.ID)
		}
	}
	return o, nil
}

// event ist das Systemereignis (Teil 2 (f)): Konto, Zahl und Grund, kein
// Betreff, keine IDs.
func (p *templatePass) event(reason string, count int) audit.Event {
	params, _ := json.Marshal(map[string]any{"account": p.acct.Name, "templates": count})
	e := audit.Event{TS: time.Now(), ActorType: audit.ActorSystem, KeyID: "system", Scope: string(policy.ScopeMailSync),
		Operation: OpTemplatesRefresh, ParamsRedacted: params, Targets: []string{"account:" + p.acct.Name}, Result: audit.ResultOK}
	if reason != "" {
		e.Result, e.Reason = audit.ResultError, reason
	}
	return e
}

func (p *templatePass) warn(msg string, err error) {
	p.log.Warn(msg, "error", ops.ErrorKinds(err))
}

// maxHeader begrenzt, was noRecipients von einer Rohmail liest.
const maxHeader = 1 << 20

// noRecipients: Hat die Rohmail nachweislich weder To noch Cc noch Bcc? Die
// Datenbank kennt Bcc nicht, deshalb der Blick in den Kopf. Ohne lesbaren
// Kopf gilt die Nachricht als Entwurf (vorsichtige Seite).
func noRecipients(blobs blobGetter, sum string) bool {
	if sum == "" {
		return false
	}
	f, err := blobs.Get(sum)
	if err != nil {
		return false
	}
	defer f.Close()
	m, err := netmail.ReadMessage(bufio.NewReader(io.LimitReader(f, maxHeader)))
	if err != nil {
		return false
	}
	for _, h := range []string{"To", "Cc", "Bcc"} {
		if slices.ContainsFunc(m.Header[h], func(v string) bool { return strings.TrimSpace(v) != "" }) {
			return false
		}
	}
	return true
}

// templateWatch startet die Abfrage im Dauerbetrieb nebenläufig, damit
// Ablage und Postfach-Aktionen nicht warten; nie zwei zugleich. kick läuft
// nur in der Goroutine von Watch.
type templateWatch struct {
	pass *templatePass
	done <-chan error // nil = keine Abfrage unterwegs
}

func (w *templateWatch) kick(ctx context.Context) {
	if w.done != nil {
		select {
		case err := <-w.done:
			w.finish(err)
		default:
			return
		}
	}
	box, ok, err := w.pass.target(ctx)
	if ok && err == nil {
		ok, err = w.pass.due(ctx, time.Now())
	}
	if err != nil {
		w.pass.warn("Gmail templates: state not readable", err)
		return
	}
	if ok {
		w.done = crash.Go("gmail templates", func() error { w.pass.run(ctx, box); return nil })
	}
}

// wait wartet auf eine laufende Abfrage (vorher deren Kontext beenden).
func (w *templateWatch) wait() {
	if w.done != nil {
		w.finish(<-w.done)
	}
}

// finish nimmt das Ende einer Abfrage entgegen; err ist nur nach einer Panic
// gesetzt (run meldet alles andere selbst).
func (w *templateWatch) finish(err error) {
	w.done = nil
	if err != nil {
		w.pass.warn("Gmail templates: query ended unexpectedly", err)
	}
}
