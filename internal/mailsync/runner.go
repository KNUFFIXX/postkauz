package mailsync

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/actions"
	"github.com/KNUFFIXX/postkauz/internal/blob"
	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/extract"
	"github.com/KNUFFIXX/postkauz/internal/flock"
	"github.com/KNUFFIXX/postkauz/internal/imapx"
	"github.com/KNUFFIXX/postkauz/internal/jobs"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/provider"
	imapprov "github.com/KNUFFIXX/postkauz/internal/provider/imap"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// Runner implementiert ops.SyncRunner: Er verbindet das Konto (IMAP),
// baut die Engine und führt einen Lauf bzw. den Dauerbetrieb aus.
type Runner struct {
	Store *store.SQLite
	Blobs *blob.Store
	Log   *slog.Logger
	// LockDir ist der Ordner der Sperrdateien je Konto; leer = neben der
	// Datenbank (bei :memory: ohne Sperre).
	LockDir string
	// CommandTimeout und CommandMaxDuration steuern den Watchdog des
	// IMAP-Providers (0 = Standard; Konfiguration [imap]).
	CommandTimeout     time.Duration
	CommandMaxDuration time.Duration
	// MaxMessageBytes begrenzt eine Rohmail (0 = 256 MiB; [imap]
	// max_message_bytes). Größere zählen als Fehler je Nachricht.
	MaxMessageBytes int64
	// Extractor gewinnt Text aus Anhängen (nil = Standard: pdftotext wenn
	// vorhanden, eigener Kindprozess für DOCX).
	Extractor *extract.Extractor
	// Connect ersetzt den Verbindungsaufbau (Tests); nil = IMAP-Provider.
	Connect func(ctx context.Context, a store.Account, cred provider.Credential, idleRestart time.Duration) (RemoteCloser, error)
	// Pusher legt wartende Entwürfe im Entwürfe-Ordner ab (Job draft_push,
	// S2.5; ops.NewDraftPusher); nil = kein Push.
	Pusher DraftPusher
	// DraftMailbox ist [draft] mailbox der Konfiguration (leer = Ordner mit
	// Rolle drafts).
	DraftMailbox string
	// Actions wendet Postfach-Aktionen an (Job mailbox_action, T2;
	// actions.Runner); nil = nicht.
	Actions ActionRunner
	// Requests führt angeforderte Syncs aus (Job sync, T2;
	// ops.NewSyncJobs); nil = keine.
	Requests SyncJobRunner
	// queryTemplates ersetzt die Abfrage der Gmail-Vorlagen (Tests); nil =
	// am Server (templates.go).
	queryTemplates templateQueryFunc
}

// draftsMailbox wählt den Entwürfe-Ordner (A5.1): Konto
// (account set --drafts-mailbox), sonst [draft] mailbox, sonst Rolle drafts.
func (r *Runner) draftsMailbox(a store.Account) string {
	if a.DraftsMailbox != "" {
		return a.DraftsMailbox
	}
	return r.DraftMailbox
}

// RemoteCloser ist ein Remote mit Close und Strategie.
type RemoteCloser interface {
	Remote
	Close() error
}

var _ ops.SyncRunner = (*Runner)(nil)

type stratRemote interface{ Strategy() string }

// imapRemote passt den IMAP-Provider an (Strategy als Text).
type imapRemote struct{ *imapprov.Provider }

func (r imapRemote) Strategy() string { return string(r.Provider.Strategy()) }

func (r *Runner) connectIMAP(ctx context.Context, a store.Account, cred provider.Credential, idleRestart time.Duration) (RemoteCloser, error) {
	p, err := imapprov.ConnectWith(ctx, imapprov.Config{Host: a.Host, Port: a.Port, TLS: a.TLS, Username: a.Username,
		InsecureTestServer: a.InsecureTestServer, IdleRestart: idleRestart,
		CommandTimeout: r.CommandTimeout, CommandMaxDuration: r.CommandMaxDuration, MaxMessageBytes: r.MaxMessageBytes}, cred)
	if err != nil {
		return nil, err
	}
	return imapRemote{p}, nil
}

// Sync führt sync.run aus.
func (r *Runner) Sync(ctx context.Context, a store.Account, cred provider.Credential, o ops.SyncOptions, progress func(ops.Progress)) (ops.SyncOutput, error) {
	out := ops.SyncOutput{Account: a.Name, Mode: "incremental", Mailboxes: []ops.SyncMailbox{}}
	if o.Full {
		out.Mode = "full"
	}
	if o.Watch {
		out.Mode = "watch"
	}
	connect := r.Connect
	if connect == nil {
		connect = r.connectIMAP
	}
	idleRestart := imapx.DefaultIdleRestart
	if o.IdleRestart > 0 {
		idleRestart = ClampIdleRestart(o.IdleRestart)
	}
	locked := false
	if !o.DryRun {
		// Vor dem Verbindungsaufbau: Ein zweiter Sync desselben Kontos
		// meldet sich gar nicht erst am Server an.
		lock, err := r.lock(a)
		if err != nil {
			return out, err
		}
		defer lock.release()
		locked = lock != nil
		if locked {
			r.closeDeadStarts(ctx, a, o.AuditID)
		}
	}
	start := time.Now()
	remote, err := connect(ctx, a, cred, idleRestart)
	if err != nil {
		return out, err
	}
	defer remote.Close()
	if s, ok := remote.(stratRemote); ok {
		out.Strategy = s.Strategy()
	}
	if o.DryRun {
		return r.dryRun(ctx, a, remote, out)
	}
	ex := r.Extractor
	if ex == nil {
		ex = extract.New(extract.Options{})
	}
	// Jede Zeile aus Lauf und Takt nennt das Konto (A17 Teil 4 (a)); r.log()
	// selbst bleibt ohne, dessen Zeilen tragen es schon.
	log := r.log().With("account", a.Name)
	eng := &Engine{Store: r.Store, Blobs: r.Blobs, Remote: remote, AccountID: a.ID, Log: log, MaxMessageBytes: r.MaxMessageBytes}
	if progress != nil {
		eng.Progress = func(ev Event) {
			progress(ops.Progress{Event: ev.Kind, Mailbox: ev.Mailbox, Done: ev.Done, Total: ev.Total, Message: ev.Message})
		}
	}
	// Die Kontosperre schließt einen zweiten Sync dieses Kontos aus; ein
	// laufender Job des Kontos stammt dann von einem abgebrochenen Prozess.
	jr := &jobs.Runner{Store: r.Store, Blobs: r.Blobs, Extractor: ex, Log: log, TakeOver: locked,
		Progress: func(ev jobs.Event) { eng.emit(Event{Kind: ev.Kind, Done: ev.Done, Total: ev.Total}) }}
	eng.Jobs = jr
	if r.Pusher != nil {
		// draft_push (A02 E1): Dieser Prozess hat die Zugangsdaten und hält
		// die Kontosperre; er legt die Entwürfe ab.
		eng.Drafts = &Drafts{Pusher: r.Pusher, Jobs: jr, Account: a, Mailbox: r.draftsMailbox(a)}
	}
	if r.Actions != nil {
		// mailbox_action (T2, E1): ebenso nur dieser Prozess.
		// Unter --all teilen sich alle Konten r.Actions: je Konto eine Kopie
		// mit eigenem Log, kein umgesetztes Feld.
		act := r.Actions
		if x, ok := act.(*actions.Runner); ok {
			act = x.WithLog(log)
		}
		eng.Actions = &Actions{Runner: act, Jobs: jr, Ensure: func(ctx context.Context, id int64) error {
			_, err := r.Store.EnsureActionJob(ctx, id, time.Now())
			return err
		}}
	}
	if r.Requests != nil {
		// Job sync (T2): angeforderte Syncs dieses Kontos.
		eng.Requests = &SyncRequests{Jobs: r.Requests, Account: a, TakeOver: locked}
	}
	so := Options{Window: o.Window, Full: o.Full, Mailboxes: o.Mailboxes, RetryDrafts: !o.Watch}
	if !o.Watch {
		runStart := time.Now()
		rep, err := eng.SyncAll(ctx, so)
		if err == nil && rep.failedMailboxes() == 0 {
			// Ein einmaliger Lauf erledigt die angeforderten Syncs, die er
			// abdeckt (T2).
			eng.settleRequests(ctx, so.Mailboxes, runStart)
			// Gmail-Vorlagen (A16) nach jedem ganzen Lauf; der Ausgang ändert
			// das Ergebnis des Syncs nicht.
			if len(so.Mailboxes) == 0 {
				p := r.templates(a, cred, log)
				if box, ok, err := p.target(ctx); err != nil {
					p.warn("Gmail templates: state not readable", err)
				} else if ok {
					p.run(ctx, box)
				}
			}
		}
		fill(&out, rep)
		out.DurationMS = time.Since(start).Milliseconds()
		return out, err
	}
	// Gmail-Vorlagen (A16) im Dauerbetrieb nebenläufig. Endet Watch, wird
	// eine laufende Abfrage abgebrochen und abgewartet, solange die
	// Kontosperre noch gehalten ist.
	tctx, stopTemplates := context.WithCancel(ctx)
	tw := &templateWatch{pass: r.templates(a, cred, log)}
	defer func() { stopTemplates(); tw.wait() }()
	err = eng.Watch(ctx, WatchOptions{Options: so, Interval: o.Interval, FullCheckInterval: o.FullCheckInterval, JobsInterval: o.JobsInterval,
		// Tote Starts, die beim Holen der Sperre noch jünger als
		// store.DeadStartAge waren, später erneut prüfen (T2 Punkt 7); den
		// eigenen Start nie.
		BeforeFullRound: func(ctx context.Context) {
			if locked {
				r.closeDeadStarts(ctx, a, o.AuditID)
			}
		},
		AfterFullRound: func() { tw.kick(tctx) },
		// Fortschritt der Ablage meldet die Engine selbst (Event drafts).
		OnDrafts:  func(d ops.SyncDrafts, _ error) { addDrafts(&out, &d) },
		OnActions: func(x ops.SyncActions, _ error) { addActions(&out, &x) },
		OnRound: func(rep Report, err error) {
			out.Rounds++
			round := ops.SyncOutput{Account: a.Name, Mode: "watch", Strategy: out.Strategy, Mailboxes: []ops.SyncMailbox{}}
			fill(&round, rep)
			round.DurationMS = rep.Duration.Milliseconds()
			addRound(&out, &round)
			if err != nil {
				out.Errors++
			}
			if progress != nil {
				msg := ""
				if err != nil {
					msg = err.Error()
				}
				progress(ops.Progress{Event: "round", Message: msg, Round: &round})
			}
		}})
	out.DurationMS = time.Since(start).Milliseconds()
	return out, err
}

// lock sperrt das Konto für einen schreibenden Sync (siehe lock.go).
// closeDeadStarts schließt unter der Kontosperre die offenen Starts früherer,
// hart beendeter Läufe des Kontos ab (A-F9; store.CloseDeadStarts). Ein
// Fehler hält den Lauf nicht auf (doctor zählt den Start dann weiter).
func (r *Runner) closeDeadStarts(ctx context.Context, a store.Account, auditID int64) {
	n, err := r.Store.CloseDeadStarts(ctx, a.Name, auditID, time.Now(), r.otherBusy(ctx))
	switch {
	case err != nil:
		r.log().Warn("could not close audit entries of earlier runs", "account", a.Name, "error", ops.ErrorKinds(err))
	case n > 0:
		r.log().Info("audit: earlier runs of this account ended without an end entry; closed as process_ended", "account", a.Name, "count", n)
	}
}

func (r *Runner) log() *slog.Logger { return (&Engine{Log: r.Log}).log() }

// lockDir ist der Ordner der Sperrdateien ("" = ohne Sperre, :memory:).
func (r *Runner) lockDir() string {
	dir := r.LockDir
	if dir == "" && r.Store != nil && r.Store.Path() != "" {
		dir = filepath.Dir(r.Store.Path())
	}
	return dir
}

// otherBusy liefert für store.CloseDeadStarts die Prüfung, ob ein anderes
// Konto eines Starts mit mehreren Konten (sync --watch --all) gerade von
// einem anderen Prozess gesperrt ist. Sperren dieses Prozesses zählen
// nicht (ein neu gestarteter --all-Prozess schließt den Start seines
// abgestürzten Vorgängers ab); ein unbekanntes Konto (gelöscht) auch
// nicht; jeder andere Fehler zählt als belegt (im Zweifel nicht schließen).
func (r *Runner) otherBusy(ctx context.Context) func(string) bool {
	dir := r.lockDir()
	return func(name string) bool {
		if dir == "" {
			return false
		}
		acc, err := r.Store.AccountByName(ctx, name)
		if errors.Is(err, store.ErrAccountNotFound) {
			return false
		}
		if err != nil {
			return true
		}
		return lockedElsewhere(dir, acc.ID)
	}
}

func (r *Runner) lock(a store.Account) (*accountLock, error) {
	dir := r.lockDir()
	if dir == "" {
		return nil, nil
	}
	l, err := lockAccount(dir, a.ID)
	if errors.Is(err, flock.ErrLocked) {
		return nil, fmt.Errorf("%w: account %s", ops.ErrSyncRunning, a.Name)
	}
	return l, err
}

func fill(out *ops.SyncOutput, rep Report) {
	for _, m := range rep.Mailboxes {
		out.Mailboxes = append(out.Mailboxes, ops.SyncMailbox{Path: m.Path, Role: m.Role, New: m.New, Updated: m.Updated,
			Removed: m.Removed, Errors: m.Errors, Reset: m.Reset, Total: m.Total, Mirrored: m.Mirrored, Problems: m.Problems})
	}
	out.New, out.Updated, out.Removed, out.Errors, out.MessagesMirrored = rep.New, rep.Updated, rep.Removed, rep.Errors, rep.Mirrored
	out.AlreadyKnownDownloaded, out.AlreadyKnownDownloadedBytes = rep.KnownDownloaded, rep.KnownDownloadedBytes
	out.LinkedDespiteSizeDifference = rep.LinkedSizeDiff
	out.IncompleteAnswers = rep.Incomplete
	if rep.SkippedTooLarge > 0 {
		out.SkippedTooLarge, out.MaxMessageBytes = rep.SkippedTooLarge, rep.MaxMessageBytes
	}
	out.AttachmentsExtracted = rep.Extracted
	out.MessagesIndexed, out.IndexPending = rep.Indexed, rep.IndexPending
	out.Cleaned, out.CleanupDeferred = rep.Cleaned, rep.CleanupDeferred
	if rep.Drafts != nil {
		d := *rep.Drafts
		out.Drafts = &d
	}
	if rep.DraftCheck != nil {
		c := *rep.DraftCheck
		out.DraftCheck = &c
	}
	if rep.Actions != nil {
		x := *rep.Actions
		out.Actions = &x
	}
}

// addRound zählt eine Runde von sync --watch in die Gesamtausgabe.
func addRound(out, round *ops.SyncOutput) {
	out.New += round.New
	out.Updated += round.Updated
	out.Removed += round.Removed
	out.Errors += round.Errors
	out.MessagesMirrored = round.MessagesMirrored
	out.AlreadyKnownDownloaded += round.AlreadyKnownDownloaded
	out.AlreadyKnownDownloadedBytes += round.AlreadyKnownDownloadedBytes
	out.LinkedDespiteSizeDifference += round.LinkedDespiteSizeDifference
	out.IncompleteAnswers += round.IncompleteAnswers
	// Die Grenze steht nur neben übersprungenen Nachrichten (wie fill;
	// Gegenprüfung K9), nicht nach einer Runde ohne solche.
	if round.SkippedTooLarge > 0 {
		out.SkippedTooLarge += round.SkippedTooLarge
		out.MaxMessageBytes = round.MaxMessageBytes
	}
	out.AttachmentsExtracted += round.AttachmentsExtracted
	out.MessagesIndexed += round.MessagesIndexed
	out.IndexPending = round.IndexPending
	out.Cleaned += round.Cleaned
	out.CleanupDeferred = round.CleanupDeferred // Stand nach der letzten Runde
	addDrafts(out, round.Drafts)
	addDraftCheck(out, round.DraftCheck)
	addActions(out, round.Actions)
}

// addActions zählt die Postfach-Aktionen einer Runde dazu.
func addActions(out *ops.SyncOutput, x *ops.SyncActions) {
	if x == nil {
		return
	}
	if out.Actions == nil {
		out.Actions = &ops.SyncActions{}
	}
	out.Actions.Add(*x)
}

// addDraftCheck zählt die Prüfung einer Runde zum Gesamtergebnis des
// Dauerbetriebs.
func addDraftCheck(out *ops.SyncOutput, c *drafts.CheckReport) {
	if c == nil {
		return
	}
	if out.DraftCheck == nil {
		out.DraftCheck = &drafts.CheckReport{}
	}
	out.DraftCheck.Add(*c)
}

// addDrafts zählt das Ergebnis einer Ablage zum Gesamtergebnis des
// Dauerbetriebs (der letzte Fehler und Ordner gelten).
func addDrafts(out *ops.SyncOutput, d *ops.SyncDrafts) {
	if d == nil {
		return
	}
	if out.Drafts == nil {
		out.Drafts = &ops.SyncDrafts{}
	}
	out.Drafts.Add(d.DraftPushReport)
	if d.Mailbox != "" {
		out.Drafts.Mailbox = d.Mailbox
	}
	out.Drafts.Error = d.Error
}

// dryRun meldet Ordner des Servers und den lokalen Stand, ohne zu schreiben.
func (r *Runner) dryRun(ctx context.Context, a store.Account, remote Remote, out ops.SyncOutput) (ops.SyncOutput, error) {
	boxes, err := remote.ListMailboxes(ctx)
	if err != nil {
		return out, err
	}
	local, err := r.Store.Mailboxes(ctx, a.ID)
	if err != nil {
		return out, err
	}
	mirrored := map[string]int{}
	for _, m := range local {
		mirrored[m.Path] = m.Mirrored
	}
	for _, b := range boxes {
		out.Mailboxes = append(out.Mailboxes, ops.SyncMailbox{Path: b.Path, Role: string(b.Role), Mirrored: mirrored[b.Path]})
	}
	if out.MessagesMirrored, err = r.Store.CountPresentMessages(ctx, a.ID); err != nil {
		return out, err
	}
	return out, nil
}
