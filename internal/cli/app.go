package cli

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/actions"
	"github.com/KNUFFIXX/postkauz/internal/backup"
	"github.com/KNUFFIXX/postkauz/internal/blob"
	"github.com/KNUFFIXX/postkauz/internal/brand"
	"github.com/KNUFFIXX/postkauz/internal/compose"
	"github.com/KNUFFIXX/postkauz/internal/config"
	"github.com/KNUFFIXX/postkauz/internal/contacts"
	"github.com/KNUFFIXX/postkauz/internal/crash"
	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/extract"
	"github.com/KNUFFIXX/postkauz/internal/importer"
	"github.com/KNUFFIXX/postkauz/internal/mailsync"
	"github.com/KNUFFIXX/postkauz/internal/oauth"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/procguard"
	imapprov "github.com/KNUFFIXX/postkauz/internal/provider/imap"
	"github.com/KNUFFIXX/postkauz/internal/retention"
	"github.com/KNUFFIXX/postkauz/internal/secrets"
	"github.com/KNUFFIXX/postkauz/internal/store"
	"github.com/KNUFFIXX/postkauz/internal/timefmt"
)

// openSecrets ist in Tests ersetzbar (Schlüsselbund im Speicher).
var openSecrets = secrets.Open

// newProber ist in Tests ersetzbar.
var newProber = func(c config.IMAP) ops.AccountProber {
	return imapprov.Prober{CommandTimeout: c.CommandTimeout, CommandMaxDuration: c.CommandMaxDuration}
}

// newOAuth liefert die Microsoft-Anmeldung (echte Endpunkte, Browser des
// Systems); in Tests ersetzbar (Fake-AS).
var newOAuth = func() oauth.Microsoft { return oauth.Microsoft{} }

// newImporter ist in Tests ersetzbar.
var newImporter = func(st *store.SQLite, b *blob.Store, log *slog.Logger, ex *extract.Extractor) ops.ImportRunner {
	return &importer.Runner{Store: st, Blobs: b, Log: log, Extractor: ex}
}

// newSyncRunner ist in Tests ersetzbar.
var newSyncRunner = func(st *store.SQLite, b *blob.Store, log *slog.Logger, c config.IMAP, ex *extract.Extractor) ops.SyncRunner {
	return &mailsync.Runner{Store: st, Blobs: b, Log: log, CommandTimeout: c.CommandTimeout, CommandMaxDuration: c.CommandMaxDuration,
		MaxMessageBytes: c.MaxMessageBytes, Extractor: ex}
}

// extractor ist der Extraktor aus [extract] (A12 Teil 3 (a)): ein
// Extraktor für Sync, Import, attachments.text und doctor.
func (a *app) extractor() *extract.Extractor {
	if a.ex == nil {
		a.ex = extract.New(extract.ConfigOptions(a.cfg.Extract.PDFToText))
	}
	return a.ex
}

// newDraftChecker liefert den Prüf-Hook vor der Vorlage eines Entwurfs
// (A02 E4, S2.4): [draft] check_hook und check_hook_timeout der
// Policy-Datei; leere Liste = keiner (nil = „pass"). In Tests ersetzbar.
var newDraftChecker = func(a *app) ops.DraftChecker {
	return ops.NewHookChecker(a.policy.Doc.Draft.CheckHook, a.policy.Doc.Draft.CheckHookTimeout, a.log)
}

// app hält die Laufzeitumgebung einer CLI-Ausführung. Datenverzeichnis,
// Datenbank, Log und Schlüsselbund werden erst geöffnet, wenn ein Kommando
// sie braucht (version, doctor und --help legen nichts an).
type app struct {
	version string
	stdin   io.Reader
	stdout  io.Writer
	stderr  io.Writer

	cfg    config.Config
	paths  config.Paths
	cfgErr error
	// ex: Extraktor aus [extract] (extractor()).
	ex *extract.Extractor

	st      *store.SQLite
	sec     secrets.Store
	log     *slog.Logger
	logFile *os.File
	exec    *ops.Executor
	// policy ist die geladene Policy-Datei (A02 E8), policyVersion ihre
	// Version in der Tabelle policies; beides setzt open.
	policy        policy.File
	policyVersion int64
	// noCredentials: Der Prozess fasst keine Passwörter an (MCP-Server,
	// docs/sicherheit.md, Abschnitt 4); open zieht dann auch keine
	// Schlüsselbund-Einträge um.
	noCredentials bool
	// op ist die Operation des Kommandos (runBinding); leer bei mcp, doctor
	// und restore. Aus ihr folgt die Rolle beim Warten auf die
	// Schreibsperre (storeOptions).
	op string
	// cmd ist der Name des Kommandos ohne Argumente ("sync", "mcp",
	// "draft push"); er steht in jeder Zeile des Logs (A17 Teil 4 (a)).
	cmd string
}

// backgroundOps sind die Hintergrundläufe (A17 Teil 1 (b)): Sie warten bis
// [database] busy_timeout_background auf die Schreibsperre. Alles andere,
// auch mcp (stdio und HTTP) und doctor, ist ein Werkzeug und gibt nach
// busy_timeout auf.
var backgroundOps = []string{"audit.export", "backup.create", "import.run", "sync.run"}

// storeOptions sind die Wartezeiten der Rolle dieses Prozesses.
func (a *app) storeOptions() store.Options {
	o := store.Options{BusyTimeout: a.cfg.Database.BusyTimeout, Log: a.log}
	if slices.Contains(backgroundOps, a.op) {
		o.Wait = a.cfg.Database.BusyTimeoutBackground
	}
	return o
}

// denyInspection schützt Prozesse mit Zugangsdaten (procguard); Tests
// ersetzen es, damit der Testprozess unverändert bleibt.
var denyInspection = procguard.DenyInspection

func newApp(version string, stdin io.Reader, stdout, stderr io.Writer) *app {
	a := &app{version: version, stdin: stdin, stdout: stdout, stderr: stderr,
		log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	a.cfg, a.paths, a.cfgErr = config.Load()
	return a
}

// setOutputZone stellt die Zone der Ausgaben aus [output] time_zone ein
// (A15 Teil 1); ohne Schlüssel, mit "UTC" oder bei einem Ladefehler keine
// (Verhalten wie vor A15).
func (a *app) setOutputZone() {
	var loc *time.Location
	if a.cfgErr == nil {
		loc = a.cfg.Output.TimeZone.Loc
	}
	timefmt.SetZone(loc)
}

func parseLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	}
	return slog.LevelInfo
}

// open legt Datenverzeichnis, Log, Datenbank (mit Migration) und
// Schlüsselbund an und baut den Executor mit SQLite-Audit.
func (a *app) open(ctx context.Context) (*ops.Executor, error) {
	x, err := a.openAll(ctx)
	return x, ops.AsBusy(err, true) // der Handler lief noch nicht (A17 Teil 3)
}

func (a *app) openAll(ctx context.Context) (*ops.Executor, error) {
	if a.exec != nil {
		return a.exec, nil
	}
	if a.cfgErr != nil {
		return nil, a.cfgErr
	}
	a.setOutputZone()
	if err := config.EnsureDataDir(a.paths); err != nil {
		return nil, err
	}
	lf, err := os.OpenFile(a.paths.Log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("log file: %w", err)
	}
	a.logFile = lf
	a.log = slog.New(slog.NewJSONHandler(lf, &slog.HandlerOptions{Level: parseLevel(a.cfg.LogLevel)})).
		With("pid", os.Getpid(), "cmd", a.cmd)
	// Panics in Hilfsgoroutinen (crash.Go/Do) bereinigt ins Log (A02 A5).
	crash.SetLogger(a.log)
	// Vorhandenes Datenverzeichnis und Log nur für den Nutzer (A02 A3);
	// scheitert das, läuft das Kommando trotzdem, mit Warnung im Log.
	for _, c := range config.RestrictPermissions(a.paths) {
		if c.Err != nil {
			a.log.Warn("could not restrict permissions", "path", c.Path, "error", c.Err.Error())
			continue
		}
		if c.Skip != "" {
			a.log.Warn("did not restrict permissions", "path", c.Path, "reason", c.Skip, "mode", config.OctalMode(c.Old))
			continue
		}
		a.log.Info("restricted permissions", "path", c.Path, "from", config.OctalMode(c.Old), "to", config.OctalMode(c.New))
	}

	st, err := store.OpenWith(a.paths.Database, a.storeOptions())
	if err != nil {
		return nil, err
	}
	if err := st.Migrate(ctx); err != nil {
		_ = st.Close()
		return nil, err
	}
	a.st = st
	// Policy-Datei: laden, prüfen, Version eintragen (A02 E8). Eine
	// ungültige Datei hält jedes Kommando auf (fail closed).
	if err := a.loadPolicy(ctx); err != nil {
		return nil, err
	}
	// Ohne Zugangsdaten (MCP-Server, stdio und HTTP) ein Speicher, der jeden
	// Zugriff verweigert (Nachbesserung T5 Punkt 6): Der Prozess fasst
	// weder Schlüsselbund noch Datei noch POSTKAUZ_PASSWORD_* an, auch
	// nicht über einen Fehler im Code. Kein MCP-Tool braucht sie.
	var sec secrets.Store = secrets.Denied{}
	// Unter Linux nicht auslesbar für andere Prozesse desselben Nutzers
	// (/proc/<pid>/environ, ptrace), etwa für mcp --http auf demselben VPS
	// (Nachbesserung T5 Punkt 6). Gesetzt schon als erste Anweisung in
	// main (zweite Nachbesserung, Punkt 4a); hier für jedes Kommando noch
	// einmal, damit ein Fehler im Log steht.
	if err := denyInspection(); err != nil {
		a.log.Warn("could not protect the process from inspection", "error", err.Error())
	}
	if !a.noCredentials {
		if sec, err = openSecrets(a.cfg.Secrets.Backend, a.paths.SecretsDir); err != nil {
			return nil, err
		}
	}
	a.sec = sec
	if !a.noCredentials {
		a.moveCredentialRefs(ctx)
	}
	blobs, err := blob.Open(a.paths.Blobs, blob.Options{})
	if err != nil {
		return nil, err
	}
	guard, err := a.attachGuard()
	if err != nil {
		return nil, err
	}
	deps := ops.Deps{Accounts: st, Secrets: sec, Prober: newProber(a.cfg.IMAP), Mailboxes: st,
		Messages: st, Blobs: blobs, Runner: newSyncRunner(st, blobs, a.log, a.cfg.IMAP, a.extractor()),
		Importer: newImporter(st, blobs, a.log, a.extractor()), Search: st, Contacts: contacts.New(a.paths.DataDir, a.log), Extractor: a.extractor(), ExtractRetry: st,
		Keys: st, Audit: st, AuditExportDir: a.cfg.Audit.ExportDir, MaxChars: a.policy.MaxChars(),
		Drafts: &drafts.Service{Store: st, ApprovalTTL: a.cfg.Draft.ApprovalTTL, CopyGoneAfter: a.cfg.Draft.CopyGoneAfter.Effective(),
			OutputZone:     a.cfg.Output.TimeZone.Loc,
			PreviousCopies: a.cfg.Draft.PreviousCopies, PolicyVersion: a.policyVersion},
		DraftBlobs: blobs,
		Draft: ops.DraftConfig{AttachDir: a.paths.AttachDir, AttachGuard: guard, MaxAttachmentBytes: a.cfg.Draft.MaxAttachmentBytes,
			QuoteLine: a.cfg.Draft.QuoteLine, Operator: a.cfg.Operator.Name},
		DraftCheck: newDraftChecker(a), OAuth: newOAuth(), SystemAudit: st.AuditWriter(), Log: a.log,
		Actions: st, SyncKeywords: a.cfg.Tags.SyncKeywords, ExportDir: a.paths.ExportDir, Export: st,
		// backup.create (S3.4): Schnappschuss, Blobs, Audit-Archive; der
		// Tar-Strom geht auf die Standardausgabe.
		Backup:       &backup.Runner{Store: st, Blobs: blobs, DataDir: a.paths.DataDir, Version: a.version},
		BackupStdout: a.stdout,
		// Fernziele für mcp --remote (A04 Teil 4) in der Konfigurationsdatei.
		Remotes: config.RemoteFile{Path: a.paths.ConfigFile}, ConfigFile: a.paths.ConfigFile}
	// E4 (T2): Standard für key create ohne --dry-run-default.
	dryDefault := a.policy.DryRunDefault()
	deps.KeyDryRunDefault = &dryDefault
	deps.Policy = &a.policy
	// Sperrdateien beim Speichern eines OAuth2-Tokens neben der Datenbank,
	// wie die Sperren je Konto (K2, zweite Nachbesserung T4).
	if p := st.Path(); p != "" {
		deps.TokenLockDir = filepath.Dir(p)
	}
	// Löschkonzept (T3, E8): purge und blob gc halten die Kontosperren
	// neben der Datenbank.
	deps.Retention = &retention.Service{Store: st, Blobs: blobs, LockDir: deps.TokenLockDir}
	deps.RetentionConfig = ops.RetentionConfig{DeletedRemoteAfter: a.cfg.Retention.DeletedRemoteAfter.D(),
		BlobGCMinAge: a.cfg.Retention.BlobGCMinAge.D(), AuditRetain: a.cfg.Audit.Retain.D()}
	// draft_push (A02 E1, S2.5): Der Sync legt wartende Entwürfe im
	// Entwürfe-Ordner ab; nur er hat die Zugangsdaten (der MCP-Server ruft
	// sync.run nie auf).
	if r, ok := deps.Runner.(*mailsync.Runner); ok {
		r.Pusher, r.DraftMailbox = ops.NewDraftPusher(deps), a.cfg.Draft.Mailbox
		// mailbox_action (T2, E1): ebenso nur der Sync.
		// V3: Vor der Ausführung gelten die Regeln der Policy, die dieser
		// Prozess geladen hat (ein Dauerläufer sieht eine geänderte
		// policy.toml erst nach seinem Neustart).
		runRules := a.policy.Rules()
		r.Actions = &actions.Runner{Store: st, Blobs: blobs, Origin: ops.ActionOriginCheck(st, &runRules), Log: a.log}
		// A11 Teil 1 (c), (d): Bevor der Sync eigene Entwurfskopien in den
		// Papierkorb legt, gelten Schlüssel und Regeln wie bei der
		// Ausführung ([delete] agent_may = none: keine Aktion).
		deps.Drafts.CleanupCheck = ops.DraftCleanupCheck(st, &runRules)
		// Job sync (T2, sync.request/mail_sync_now): Der Sync führt
		// angeforderte Läufe aus bzw. erledigt sie mit.
		if sj := ops.NewSyncJobs(deps); sj != nil {
			r.Requests = sj
		}
	}
	reg, err := ops.NewDefaultRegistry(deps)
	if err != nil {
		return nil, err
	}
	rules := a.policy.Rules()
	a.exec = &ops.Executor{Registry: reg, Audit: st.AuditWriter(), Keys: &ops.KeyGuard{Repo: st}, PolicyVersion: a.policyVersion,
		Rules: &rules,
		OnPanic: func(op string, r crash.Report) {
			a.log.Error("panic in operation", "op", op, "message", r.Message, "stack", r.Stack)
		},
		// A1: Das Ergebnis geht trotzdem an den Aufrufer; doctor zählt den
		// Start ohne Abschluss. Nur Operation, ID und Fehlerart, kein Text
		// der Datenbank mit Eingaben.
		OnAuditError: func(op string, startID int64, err error) {
			a.log.Error("audit end entry not written", "op", op, "start_id", startID, "error_type", ops.ErrorKinds(err))
		}}
	return a.exec, nil
}

// loadPolicy lädt die Policy-Datei neben der Konfiguration (oder aus
// POSTKAUZ_POLICY) und trägt sie in die Tabelle policies ein.
func (a *app) loadPolicy(ctx context.Context) error {
	path, explicit := policy.FilePath(a.paths.ConfigFile)
	f, err := policy.LoadFile(path, explicit)
	if err != nil {
		return err
	}
	v, err := a.st.RecordPolicy(ctx, f.SHA256, f.Document(), time.Now())
	if err != nil {
		return fmt.Errorf("policy: %w", err)
	}
	a.policy, a.policyVersion = f, v
	a.log.Info("policy loaded", "path", f.Path, "exists", f.Exists, "version", v)
	return nil
}

// moveCredentialRefs zieht Schlüsselbund-Einträge auf den Verweis mit der
// Kennung des Datenverzeichnisses um (S2.0/A2). Ein Fehler hält kein
// Kommando auf: Der alte Verweis gilt dann weiter, der nächste Start
// versucht es erneut, und `doctor` warnt.
func (a *app) moveCredentialRefs(ctx context.Context) {
	moves, err := ops.MoveCredentialRefs(ctx, a.st, a.sec)
	if err != nil {
		a.log.Warn("keyring entries not moved", "error", err.Error())
		fmt.Fprintf(a.stderr, "warning: keyring entries not moved to the new names: %v\n", err)
		return
	}
	for _, m := range moves {
		args := []any{"account", m.Account, "from", m.From, "to", m.To, "result", m.Result}
		if m.Err != nil {
			args = append(args, "error", m.Err.Error())
		}
		a.log.Info("keyring entry moved", args...)
		switch m.Result {
		case "failed":
			fmt.Fprintf(a.stderr, "warning: keyring entry %s of account %s not moved to %s (%v); the old name stays in use, the next start tries again\n",
				m.From, m.Account, m.To, m.Err)
		case "moved_old_left":
			fmt.Fprintf(a.stderr, "warning: keyring entry of account %s moved to %s, but the old entry %s could not be deleted (%v); delete it yourself (see: %s doctor)\n",
				m.Account, m.To, m.From, m.Err, brand.Name)
		}
	}
}

func (a *app) close() {
	if a.st != nil {
		_ = a.st.Close()
	}
	if a.logFile != nil {
		_ = a.logFile.Close()
	}
}

// attachGuard baut die Anhang-Sperre (A08): Standardlisten, Erweiterung aus
// [draft] attach_deny_dirs/attach_deny_files und die Orte von PostKauz
// (Datenverzeichnis, Ordner der Konfigurationsdatei, export_dir; einzeln
// immer: Datenbank samt WAL, Blobs, Log, Datei-Secrets, Profile,
// Kontaktdateien, Konfigurationsdatei, Ziel von audit export). [paths] export_dir ist nur
// eine breite Ordnerregel (Entschiedene Frage 80(c)): Liegt attach_dir darin
// oder ist es gleich, bleiben harmlose Dateien darunter erlaubt.
func (a *app) attachGuard() (*compose.AttachGuard, error) {
	p := a.paths
	own := compose.OwnPaths{DataDir: p.DataDir, ExportDir: p.ExportDir}
	if p.ConfigFile != "" {
		own.ConfigDir = filepath.Dir(p.ConfigFile)
		own.Entries = append(own.Entries, p.ConfigFile)
	}
	if p.Database != "" {
		own.Entries = append(own.Entries, p.Database, p.Database+"-wal", p.Database+"-shm", p.Database+"-journal")
	}
	own.Entries = append(own.Entries, p.Blobs, p.Log, p.SecretsDir)
	if p.DataDir != "" {
		// contacts (A20): Kontaktdateien gehen nie als Anhang hinaus, auch
		// wenn attach_dir der Datenordner ist.
		own.Entries = append(own.Entries, filepath.Join(p.DataDir, "profiles"), filepath.Join(p.DataDir, contacts.DirName))
	}
	if d := strings.TrimSpace(a.cfg.Audit.ExportDir); d != "" {
		own.Entries = append(own.Entries, d)
	}
	g, err := compose.NewAttachGuard(a.cfg.Draft.AttachDenyDirs, a.cfg.Draft.AttachDenyFiles, own)
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return g, nil
}
