package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/brand"
	"github.com/KNUFFIXX/postkauz/internal/config"
	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/extract"
	"github.com/KNUFFIXX/postkauz/internal/flock"
	"github.com/KNUFFIXX/postkauz/internal/httpmcp"
	"github.com/KNUFFIXX/postkauz/internal/oauth"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/secrets"
	"github.com/KNUFFIXX/postkauz/internal/store"
	"github.com/KNUFFIXX/postkauz/internal/timefmt"
)

// DoctorReport ist die Ausgabe von `doctor`. Sie enthält Pfade, Zustände und
// Verweise, nie Geheimnisse.
type DoctorReport struct {
	Version      string `json:"version"`
	ConfigPath   string `json:"config_path"`
	ConfigExists bool   `json:"config_exists"`
	ConfigError  string `json:"config_error,omitempty"`
	// OutputTimeZone: [output] time_zone, wie das Programm ausgibt (A15
	// Teil 1): fehlt ohne Schlüssel (dann UTC wie bisher), sonst "UTC",
	// "Local" oder der IANA-Name.
	OutputTimeZone string `json:"output_time_zone,omitempty"`
	DataDir        string `json:"data_dir"`
	// Windows (A7): echter Pfad, wenn Windows Datenverzeichnis bzw.
	// Konfigurationsdatei in den Ordner eines App-Pakets umleitet, und der
	// Name des Pakets, in dem doctor läuft. Leer = nicht umgeleitet.
	DataDirReal    string `json:"data_dir_real,omitempty"`
	ConfigPathReal string `json:"config_path_real,omitempty"`
	AppPackage     string `json:"app_package,omitempty"`
	// DataDirShadow: Datenverzeichnis gleichen Namens mit Datenbank im
	// Paketordner, das doctor nicht sieht (A7, Gegenprüfung).
	DataDirShadow  string `json:"data_dir_shadow,omitempty"`
	DatabasePath   string `json:"database_path"`
	LogPath        string `json:"log_path"`
	Database       string `json:"database"` // ok | missing | needs_migration | too_new | error
	SchemaVersion  int    `json:"schema_version"`
	SchemaKnown    int    `json:"schema_known"`
	SecretsBackend string `json:"secrets_backend"` // Konfiguration: auto | keyring | insecure-file
	Keyring        string `json:"keyring"`         // available | unavailable | insecure
	KeyringDetail  string `json:"keyring_detail,omitempty"`
	// PDFToText: das PDF-Programm (A12 Teil 3 (b); bis 0.3.0-rc9 nur der
	// Pfad als Zeichenkette): Pfad ("" = nicht gefunden oder abgeschaltet),
	// Einstellung ([extract] pdftotext: path, off oder PATH), erste Zeile
	// von -v und das Ergebnis der Probe (ok, failed, transient, not_run).
	PDFToText DoctorPDF `json:"pdftotext"`
	// Suchindex (S1.7): wartende Nachrichten und Stand von Normalisierer
	// und Stemmer (meta.fts_version).
	IndexPending int `json:"index_pending"`
	FTSVersion   int `json:"fts_version"`
	// ExtractPending: Anhänge, deren Text der nächste Sync noch extrahiert.
	ExtractPending int `json:"extract_pending"`
	// Audit-Export (S1.11): Ziel aus der Konfiguration, letzter Export,
	// Tage mit Einträgen ohne Export. Der tägliche Export läuft als
	// Windows-Aufgabe bzw. systemd-Timer (README, "Daily audit export").
	AuditExportDir       string `json:"audit_export_dir"`
	AuditLastExport      string `json:"audit_last_export,omitempty"`
	AuditExportLocation  string `json:"audit_export_location,omitempty"`
	AuditDaysNotExported int    `json:"audit_days_not_exported"`
	// AuditUnfinished: Aufrufe, deren Start-Eintrag älter als
	// auditUnfinishedAge ist und keinen Abschluss hat (A1: Absturz im
	// Handler oder gescheiterter Abschluss-Eintrag).
	AuditUnfinished int `json:"audit_unfinished_calls"`
	// AuditArchivesUnregistered: Dateien audit-archive-*.db neben der
	// Datenbank ohne Eintrag in audit_archives (T3-Nachbesserung 3b).
	AuditArchivesUnregistered []string `json:"audit_archives_unregistered,omitempty"`
	// AuditRotateRunning: Ein audit rotate hält gerade seine Sperre; Dateien
	// ohne Eintrag gehören wohl zu ihm (Zweite Nachbesserung T3, Punkt 14).
	AuditRotateRunning bool `json:"audit_rotate_running,omitempty"`
	// RestoreLeftovers: Arbeitsordner abgebrochener Wiederherstellungen
	// neben dem Datenverzeichnis (T3-Nachbesserung 4).
	RestoreLeftovers []string        `json:"restore_leftovers,omitempty"`
	Accounts         []DoctorAccount `json:"accounts"`
	// Policy-Datei (S2.1, A02 E8): Pfad, Zustand (ok | default = keine
	// Datei, eingebaute Standards | invalid), SHA-256, Version in der
	// Tabelle policies (0 = noch nicht eingetragen; das nächste Kommando
	// trägt sie ein) und der Fehler einer ungültigen Datei.
	PolicyPath    string `json:"policy_path"`
	Policy        string `json:"policy"`
	PolicySHA256  string `json:"policy_sha256,omitempty"`
	PolicyVersion int64  `json:"policy_version"`
	PolicyError   string `json:"policy_error,omitempty"`
	// AttachDir: Ordner für Dateianhänge von Entwürfen ([paths] attach_dir).
	AttachDir string `json:"attach_dir"`
	// ExportDir: Ziel von attach save ([paths] export_dir, S3.3).
	ExportDir string `json:"export_dir"`
	// AttachGuard: Zahl der Regeln der Anhang-Sperre (A08), fest
	// eingebaut plus [draft] attach_deny_dirs/attach_deny_files.
	AttachGuard *doctorAttachGuard `json:"attach_guard,omitempty"`
	// HTTP: Einstellungen für mcp --http ([http], T5); nie Geheimnisse
	// (Principals nur als Zahl).
	HTTP *DoctorHTTP `json:"http,omitempty"`
	// HTTPError: Fehler in [http] (Nachbesserung T5, Punkt 9h); dann fehlt
	// HTTP. Nur mcp --http startet nicht, doctor endet mit Exit 1.
	HTTPError string `json:"http_error,omitempty"`
	// Remotes: Namen der Ziele von mcp --remote ([remote.<name>], A04
	// Teil 4; Adresse und Schlüssel zeigt remote list). RemoteError: Fehler
	// dort; nur remote … und mcp --remote halten an, doctor endet mit Exit 1.
	Remotes     []string `json:"remotes,omitempty"`
	RemoteError string   `json:"remote_error,omitempty"`
	// DatabaseBusy: belegte Schreibsperre laut Log und die Wartezeiten
	// (A17 Teil 4 (b)); ohne Wirkung auf den Exit-Code.
	DatabaseBusy *DoctorBusy `json:"database_busy,omitempty"`
	// Secrets nur mit --secrets, Blobs nur mit --blobs.
	Secrets  *DoctorSecrets `json:"secrets,omitempty"`
	Blobs    *DoctorBlobs   `json:"blobs,omitempty"`
	Warnings []string       `json:"warnings"`
	// Notes: Hinweise ohne Wirkung auf den Exit-Code (A12 Teil 3 (d)):
	// liegengebliebene Anhänge und Entwurfskopien.
	Notes []string `json:"notes"`
}

// DoctorPDF ist das PDF-Programm in doctor (A12 Teil 3 (b)).
type DoctorPDF struct {
	Path    string `json:"path"`
	Setting string `json:"setting"` // path | off | PATH
	Version string `json:"version,omitempty"`
	Probe   string `json:"probe"` // ok | failed | transient | not_run
	Detail  string `json:"detail,omitempty"`
}

// DoctorHTTP zeigt [http] ohne Geheimnisse (S3.8: doctor zeigt die
// HTTP-Konfiguration).
type DoctorHTTP struct {
	Listen            string   `json:"listen"`
	ListenAllowed     bool     `json:"listen_allowed"`
	ListenProblem     string   `json:"listen_problem,omitempty"`
	AllowNonLoopback  bool     `json:"allow_non_loopback"`
	Auth              string   `json:"auth"`
	Resource          string   `json:"resource"`
	Issuer            string   `json:"issuer,omitempty"`
	AllowedHosts      []string `json:"allowed_hosts,omitempty"`
	Principals        int      `json:"principals"`
	MaxRequestsPerMin int      `json:"max_requests_per_minute"`
}

// DoctorAccount meldet je Konto, woher das Passwort käme.
type DoctorAccount struct {
	Name     string `json:"name"`
	Password string `json:"password"` // stored | environment | credential (systemd) | missing | unknown | oauth2 (kein Passwort)
	EnvVar   string `json:"env_var"`
	Status   string `json:"status"`
	// LastError: letzter Fehler am Konto bei Status error (account test;
	// sync --watch --all nach einem Anmeldefehler, V10). Nie ein Geheimnis.
	LastError string `json:"last_error,omitempty"`
	// OAuth2-Konten (S3.7): Token stored | missing | unreadable | unknown;
	// Ablauf des zuletzt ausgegebenen Access-Tokens (es bleibt im Speicher
	// und wird erneuert) und Zeitpunkt der letzten Anmeldung bzw. des
	// letzten Refresh (RFC 3339, UTC). Nie ein Token.
	Auth           string `json:"auth,omitempty"`
	Token          string `json:"token,omitempty"`
	TokenExpiry    string `json:"token_expiry,omitempty"`
	TokenUpdatedAt string `json:"token_updated_at,omitempty"`
	// TokenRefresh: letzter Refresh-Versuch laut Audit (oauth.refresh;
	// B-M4, E11), nil = keiner.
	TokenRefresh *DoctorTokenRefresh `json:"token_refresh,omitempty"`
	// IncompleteAnswers: leere oder unvollständige Serverantworten bisher
	// (LIST ohne INBOX, UID-Liste passt nicht zu EXISTS; K2), Last und
	// LastAt die des letzten Laufs mit solchen Antworten.
	IncompleteAnswers     int        `json:"incomplete_answers"`
	IncompleteAnswersLast int        `json:"incomplete_answers_last,omitempty"`
	IncompleteAnswersAt   *time.Time `json:"incomplete_answers_at,omitempty"`
	// Textauszug und Entwurfskopien (A12 Teil 3 (d)): failed (davon nach
	// mehreren vorübergehenden Versuchen), pending in der Wartezeit,
	// skipped wegen des PDF-Programms; offene Entwürfe mit einer früheren
	// Kopie, die der Nachlauf nach drei Versuchen liegen ließ.
	ExtractFailed          int     `json:"extract_failed"`
	ExtractFailedExhausted int     `json:"extract_failed_exhausted"`
	ExtractWaiting         int     `json:"extract_waiting"`
	ExtractSkippedTool     int     `json:"extract_skipped_tool"`
	DraftCopiesGivenUp     []int64 `json:"draft_copies_given_up"`
	// DraftCopiesRestored (A13 Teil 3 (b)): Entwürfe mit einer Kopie, die
	// PostKauz in den Papierkorb gelegt und der Mensch zurückgeholt hat
	// (Vermerke draft_restored/…); nur der Mensch entfernt sie.
	DraftCopiesRestored []int64 `json:"draft_copies_restored"`
	// CapabilitiesProbed (A13 Teil 3 (a)): Es gibt ein gespeichertes
	// Ergebnis der Probe (account test oder Sync); ohne gilt als Gmail, was
	// einen Ordner der Rolle all unter [Gmail]/ hat.
	CapabilitiesProbed bool `json:"capabilities_probed"`
	// DraftsHeld, DraftsHoldOverdue (A13 Teil 1 (e)): gehaltene Entwürfe
	// (Vorlagedatum in der Zukunft) und solche, deren Datum seit mehr als
	// einer Stunde verstrichen ist, ohne dass sie abgelegt sind (Entwürfe
	// mit push_hold zählen dort nicht).
	DraftsHeld        int `json:"drafts_held"`
	DraftsHoldOverdue int `json:"drafts_hold_overdue"`
	// DuplicateGroups (A14 Teil 3 (c)): Gruppen von Zeilen mit gleicher
	// Message-ID, Größe und gleichem Inhalt (vor A14 nach „weg und wieder
	// da“ entstanden; die Suche zeigt solche Mails doppelt). Nicht
	// zusammengeführt; nur die Zahl.
	DuplicateGroups int `json:"duplicate_groups"`
	// GmailTemplates (A16): Stand der Vorlagen-Abfrage, nur bei Gmail-Konten.
	GmailTemplates *DoctorGmailTemplates `json:"gmail_templates,omitempty"`
	// Contacts (A20): die Kontaktdatei des Kontos; fehlt ohne Datei.
	Contacts *DoctorContacts `json:"contacts,omitempty"`
}

// DoctorGmailTemplates ist der Stand der Gmail-Vorlagen eines Kontos (A16,
// ADR-011).
type DoctorGmailTemplates struct {
	// LastAttempt, LastSuccess (RFC 3339, UTC); fehlen vor dem ersten Mal.
	LastAttempt string `json:"last_attempt,omitempty"`
	LastSuccess string `json:"last_success,omitempty"`
	// Result: ok, Fehlergrund, skipped_<Grund> oder never (noch nie gefragt).
	Result string `json:"result"`
	// ServerHits: Treffer am Server bei der letzten gelungenen Abfrage;
	// Templates: Nachrichten, die jetzt als Vorlage gelten; EmptiedLeft:
	// frühere Vorlagen, die der Server nicht mehr nennt, obwohl sie noch im
	// Entwürfe-Ordner liegen.
	ServerHits  int `json:"server_hits"`
	Templates   int `json:"templates"`
	EmptiedLeft int `json:"emptied_left,omitempty"`
}

// DoctorTokenRefresh ist der letzte Refresh-Versuch eines OAuth2-Kontos:
// Ergebnis ok | error, Code (nie Text des Anbieters), Zeit (RFC 3339, UTC).
// Failed: Der Fehler ist jünger als das gespeicherte Token (kein späteres
// ok, keine neue Anmeldung); dann warnt doctor.
type DoctorTokenRefresh struct {
	Result string `json:"result"`
	Reason string `json:"reason,omitempty"`
	At     string `json:"at"`
	Failed bool   `json:"failed"`
}

func doctorCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check the installation: paths, keyring, database, schema version, audit export",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			flag, _ := cmd.Flags().GetString("blobs")
			blobMode, err := parseBlobsFlag(flag)
			if err != nil {
				return err
			}
			rep := doctor(cmd.Context(), a)
			if withSecrets, _ := cmd.Flags().GetBool("secrets"); withSecrets {
				rep.Secrets = doctorSecrets(cmd.Context(), a, rep)
			}
			if blobMode != "" {
				rep.Blobs = doctorBlobs(cmd.Context(), a, rep, blobMode)
			}
			if asJSON, _ := cmd.Flags().GetBool("json"); asJSON {
				if err := json.NewEncoder(a.stdout).Encode(rep); err != nil {
					return err
				}
			} else {
				printDoctor(a.stdout, rep)
				if rep.Secrets != nil {
					printDoctorSecrets(a.stdout, rep.Secrets)
				}
				if rep.Blobs != nil {
					printDoctorBlobs(a.stdout, rep.Blobs)
				}
			}
			if rep.ConfigError != "" {
				return errors.New("configuration is invalid: " + rep.ConfigError)
			}
			if rep.PolicyError != "" {
				return errors.New(rep.PolicyError)
			}
			if rep.Secrets != nil && rep.Secrets.Problems > 0 {
				return fmt.Errorf("%w: %d problems (see the lines marked fail)", errSecretCheck, rep.Secrets.Problems)
			}
			if rep.Blobs != nil && rep.Blobs.Problems > 0 {
				return fmt.Errorf("%w: %d problems (see the section blobs)", errBlobCheck, rep.Blobs.Problems)
			}
			if rep.HTTPError != "" {
				return errors.New("[http] is invalid (mcp --http does not start; other commands are not affected): " + rep.HTTPError)
			}
			if rep.RemoteError != "" {
				return errors.New("[remote] is invalid (mcp --remote does not start; other commands are not affected): " + rep.RemoteError)
			}
			return nil
		},
	}
	cmd.Flags().Bool("secrets", false, "also check file permissions and search log, audit, audit exports and configuration for stored passwords and API keys")
	cmd.Flags().String("blobs", "", "also verify the blob store against the database: a 1% sample of the files (hash and size), or every file with --blobs=all; counts rows without file and files without reference, never shows content")
	cmd.Flags().Lookup("blobs").NoOptDefVal = "sample"
	return cmd
}

// doctor legt nichts an: Fehlt die Datenbank, meldet er das nur.
func doctor(ctx context.Context, a *app) DoctorReport {
	rep := DoctorReport{Version: a.version, ConfigPath: a.paths.ConfigFile, ConfigExists: a.paths.ConfigExists,
		DataDir: a.paths.DataDir, DatabasePath: a.paths.Database, LogPath: a.paths.Log,
		SchemaKnown: store.KnownSchemaVersion(), SecretsBackend: a.cfg.Secrets.Backend, AuditExportDir: a.cfg.Audit.ExportDir,
		Accounts: []DoctorAccount{}, Warnings: []string{}, Notes: []string{}, PDFToText: DoctorPDF{Probe: extract.ProbeNotRun}}
	if a.cfgErr != nil {
		rep.ConfigError = a.cfgErr.Error()
		if rep.ConfigPath == "" {
			rep.ConfigPath, _ = config.ConfigPath()
		}
		rep.Database, rep.Keyring = "not_checked", "not_checked"
		return rep
	}
	rep.OutputTimeZone = a.cfg.Output.TimeZone.Name
	rep.DatabaseBusy = doctorBusy(a.paths.Log, a.cfg.Database, time.Now())
	doctorPDF(ctx, a, &rep)
	rep.AttachDir = a.paths.AttachDir
	rep.ExportDir = a.paths.ExportDir
	if g, err := a.attachGuard(); err == nil {
		d, f := g.Rules()
		rep.AttachGuard = &doctorAttachGuard{DirRules: d, FileRules: f,
			ExtraDirs: len(a.cfg.Draft.AttachDenyDirs), ExtraFiles: len(a.cfg.Draft.AttachDenyFiles)}
	}
	if a.cfg.HTTPErr != nil {
		rep.HTTPError = a.cfg.HTTPErr.Error()
	} else {
		rep.HTTP = doctorHTTP(a.cfg.HTTP)
	}
	if a.cfg.RemoteErr != nil {
		rep.RemoteError = a.cfg.RemoteErr.Error()
	}
	for n := range a.cfg.Remote {
		rep.Remotes = append(rep.Remotes, n)
	}
	sort.Strings(rep.Remotes)
	pf := doctorPolicy(&rep, a.paths.ConfigFile)
	if w := config.CloudSyncWarning(a.paths.DataDir); w != "" {
		rep.Warnings = append(rep.Warnings, w)
	}
	redir := config.CheckRedirects(a.paths)
	rep.DataDirReal, rep.ConfigPathReal, rep.AppPackage = redir.DataDirReal, redir.ConfigReal, redir.Package
	rep.DataDirShadow = redir.DataDirShadow
	rep.Warnings = append(rep.Warnings, redir.Warnings...)
	doctorRestoreLeftovers(&rep, a.paths.DataDir)

	sec, err := openSecrets(a.cfg.Secrets.Backend, a.paths.SecretsDir)
	switch {
	case err != nil:
		rep.Keyring, rep.KeyringDetail = "unavailable", err.Error()
	default:
		st := sec.Status()
		rep.KeyringDetail = st.Detail
		switch {
		case st.Insecure:
			rep.Keyring = "insecure"
			rep.Warnings = append(rep.Warnings, "secrets.backend = insecure-file: passwords are only obfuscated; use it for test servers only")
		case st.Available:
			rep.Keyring = "available"
		default:
			rep.Keyring = "unavailable"
			rep.Warnings = append(rep.Warnings, "no OS keyring: `account add` cannot store passwords; set POSTKAUZ_PASSWORD_<NAME> and use --password-from-env, or secrets.backend = \"insecure-file\" for test servers")
		}
	}

	if _, err := os.Stat(a.paths.Database); errors.Is(err, os.ErrNotExist) {
		rep.Database = "missing"
		return rep
	}
	db, err := store.OpenWith(a.paths.Database, a.storeOptions())
	if err != nil {
		rep.Database = "error"
		rep.Warnings = append(rep.Warnings, "database: "+err.Error())
		return rep
	}
	defer db.Close()
	v, err := db.SchemaVersion(ctx)
	rep.SchemaVersion = v
	switch {
	case err != nil:
		rep.Database = "error"
		rep.Warnings = append(rep.Warnings, "database: "+err.Error())
		return rep
	case v > rep.SchemaKnown:
		rep.Database = "too_new"
		rep.Warnings = append(rep.Warnings, "database schema is newer than this program; use a newer version")
		return rep
	case v < rep.SchemaKnown:
		rep.Database = "needs_migration" // wird beim nächsten Kommando angewendet
		if v == 0 {
			return rep
		}
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("database schema %d is older than this program (%d); the next command that opens it (e.g. accounts list) migrates it, with a backup copy next to the database",
			v, rep.SchemaKnown))
	default:
		rep.Database = "ok"
	}
	rep.IndexPending, _ = db.IndexPending(ctx, 0)
	rep.FTSVersion, _ = db.FTSVersion(ctx)
	rep.ExtractPending, _ = db.ExtractPending(ctx, 0)
	doctorAudit(ctx, db, &rep, time.Now())
	doctorArchiveFiles(ctx, db, &rep)
	if v >= 10 && rep.Policy != "invalid" {
		if last, ok, err := db.LatestPolicy(ctx); err != nil {
			rep.Warnings = append(rep.Warnings, "policy: "+err.Error())
		} else if ok && last.SHA256 == pf.SHA256 && last.Document == pf.Document() {
			rep.PolicyVersion = last.Version
		}
	}
	// Nur Spalten, die jedes Schema hat: doctor migriert nicht und muss die
	// Konten auch bei needs_migration lesen können.
	list, err := db.AccountRefs(ctx)
	if err != nil {
		rep.Warnings = append(rep.Warnings, "accounts: "+err.Error())
		return rep
	}
	incomplete, err := db.IncompleteAnswersByAccount(ctx)
	if err != nil {
		rep.Warnings = append(rep.Warnings, "incomplete server answers: "+err.Error())
	}
	for _, acc := range list {
		da := DoctorAccount{Name: acc.Name, EnvVar: secrets.EnvName(acc.CredentialRef), Status: acc.Status, Password: "unknown"}
		if acc.Status == "error" {
			da.LastError = acc.LastError
			switch {
			case strings.HasPrefix(acc.LastError, "sync --watch --all: stopped"):
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s: %s (this account is not mirrored until then; the reason is in the log)",
					acc.Name, acc.LastError))
			case strings.HasPrefix(acc.LastError, "sync --watch --all:"):
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s: %s (fix the password with account set %s --password-stdin, or account login %s for OAuth2)",
					acc.Name, acc.LastError, acc.Name, acc.Name))
			}
		}
		if ia, ok := incomplete[acc.Name]; ok {
			// A15 Teil 1: im JSON in der Zone der Ausgaben (ohne Schlüssel UTC).
			at := timefmt.Out(ia.LastAt)
			da.IncompleteAnswers, da.IncompleteAnswersLast, da.IncompleteAnswersAt = ia.Total, ia.Last, &at
			if time.Since(at) < 7*24*time.Hour {
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s: %d incomplete server answers in the sync of %s (%d in total); nothing was removed, the next sync retries; if this repeats every day, the server answers inconsistently (see the log)",
					acc.Name, ia.Last, timefmt.UTCText(at), ia.Total))
			}
		}
		doctorExtractCounts(ctx, db, acc, &da, &rep)
		if acc.AuthType == ops.AuthOAuth2 {
			doctorOAuthAccount(ctx, db, sec, acc, &da, &rep)
			rep.Accounts = append(rep.Accounts, da)
			continue
		}
		if _, src, ok, _ := secrets.FromEnvironment(acc.CredentialRef); ok {
			da.Password = src // environment | credential
		} else if sec != nil {
			switch _, err := sec.Get(acc.CredentialRef); {
			case err == nil:
				da.Password = "stored"
			case errors.Is(err, secrets.ErrNotFound):
				da.Password = "missing"
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s has no password (keyring entry %s or %s)", acc.Name, acc.CredentialRef, da.EnvVar))
			}
		}
		rep.Accounts = append(rep.Accounts, da)
	}
	doctorCredentialRefs(ctx, db, sec, list, &rep)
	doctorContacts(a.paths.DataDir, &rep, time.Now())
	return rep
}

// doctorPDF prüft das PDF-Programm (A12 Teil 3 (a), (b)): Pfad,
// Einstellung, Version und Probe. Fehlt die konfigurierte Datei oder
// scheitert die Probe endgültig, ist das eine Warnung.
func doctorPDF(ctx context.Context, a *app, rep *DoctorReport) {
	ex := a.extractor()
	p := DoctorPDF{Path: ex.PDFTool(), Setting: "PATH", Probe: extract.ProbeNotRun}
	switch v := a.cfg.Extract.PDFToText; v {
	case "":
	case "off":
		p.Setting = "off"
	default:
		p.Setting, p.Path = "path", v
	}
	if p.Path != "" {
		pr := ex.Probe(ctx)
		p.Probe, p.Detail = pr.State, pr.Detail
		p.Version = ex.Version(ctx)
		switch {
		case pr.Detail == extract.ReasonPDFToolMissing:
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("pdftotext not found at the configured path %s ([extract] pdftotext); "+
				"PDF attachments are skipped until the file is there", p.Path))
		case pr.State == extract.ProbeFailed:
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("pdftotext at %s cannot read a PDF from stdin (%s); PDF attachments are skipped. "+
				"Use the pdftotext of Poppler: set [extract] pdftotext = '<full path to pdftotext.exe>'", p.Path, p.Detail))
		}
	}
	rep.PDFToText = p
}

// doctorExtractCounts zählt je Konto liegengebliebene Anhänge und
// Entwurfskopien (A12 Teil 3 (d)); Hinweise (notes) ohne Wirkung auf den
// Exit-Code.
func doctorExtractCounts(ctx context.Context, db *store.SQLite, acc store.AccountRef, da *DoctorAccount, rep *DoctorReport) {
	da.DraftCopiesGivenUp, da.DraftCopiesRestored = []int64{}, []int64{}
	doctorA13Counts(ctx, db, acc, da, rep)
	c, err := db.ExtractCountsOf(ctx, acc.ID, extract.ToolReasons, time.Now())
	if err != nil {
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: attachment counts: %v", acc.Name, err))
	} else {
		da.ExtractFailed, da.ExtractFailedExhausted, da.ExtractWaiting, da.ExtractSkippedTool = c.Failed, c.FailedExhausted, c.Waiting, c.SkippedTool
		if c.Failed > 0 {
			rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: text extraction failed for %d attachments (%d after several attempts); "+
				"retry with: %s attach retry --account %s --all-failed", acc.Name, c.Failed, c.FailedExhausted, brand.Name, acc.Name))
		}
		if c.SkippedTool > 0 && rep.PDFToText.Probe != extract.ProbeOK {
			rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: %d PDF attachments wait for a working pdftotext (see pdftotext above)",
				acc.Name, c.SkippedTool))
		}
	}
	ids, err := db.GivenUpCopies(ctx, acc.ID, drafts.CleanupMaxAttempts)
	if err != nil {
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: draft copies: %v", acc.Name, err))
		return
	}
	if len(ids) > 0 {
		da.DraftCopiesGivenUp = ids
		parts := make([]string, len(ids))
		for i, id := range ids {
			parts[i] = strconv.FormatInt(id, 10)
		}
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: earlier copies of drafts %s stay in the Drafts folder after %d attempts; "+
			"remove them in the mail client or with: %s draft cleanup <draft-id>", acc.Name, strings.Join(parts, ", "),
			drafts.CleanupMaxAttempts, brand.Name))
	}
}

// doctorA13Counts: zurückgeholte Kopien und gespeicherte Probe (A13 Teil 3);
// Hinweise ohne Wirkung auf den Exit-Code.
func doctorA13Counts(ctx context.Context, db *store.SQLite, acc store.AccountRef, da *DoctorAccount, rep *DoctorReport) {
	ids, err := db.RestoredDraftIDs(ctx, acc.ID)
	if err != nil {
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: restored draft copies: %v", acc.Name, err))
	} else if len(ids) > 0 {
		da.DraftCopiesRestored = ids
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: earlier copies of drafts %s came back from the trash in the mail client; "+
			"PostKauz leaves them; remove them in the mail client or with: %s draft cleanup <draft-id>", acc.Name, joinIDs(ids), brand.Name))
	}
	held, late, err := db.HoldCounts(ctx, acc.ID, time.Now(), drafts.HoldOverdue)
	if err != nil {
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: held drafts: %v", acc.Name, err))
	} else {
		da.DraftsHeld, da.DraftsHoldOverdue = held, late
		if late > 0 {
			rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: %d held drafts are due for more than an hour and not in the Drafts "+
				"folder yet; is sync --watch running? (see draft list)", acc.Name, late))
		}
	}
	if n, err := db.DuplicateGroups(ctx, acc.ID); err != nil {
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: duplicate rows: %v", acc.Name, err))
	} else if da.DuplicateGroups = n; n > 0 {
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: %d messages are stored twice or more (same Message-ID, size and content; "+
			"search lists them more than once); nothing is merged automatically", acc.Name, n))
	}
	gmail, probed, err := db.AccountGmail(ctx, acc.ID)
	if err != nil {
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: capabilities: %v", acc.Name, err))
		return
	}
	da.CapabilitiesProbed = probed
	if !probed {
		guess := "not taken for Gmail"
		if gmail {
			guess = "taken for Gmail by its [Gmail]/ folders"
		}
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: no stored result of the server check (%s); run: %s account test %s",
			acc.Name, guess, brand.Name, acc.Name))
	}
	if gmail {
		doctorTemplates(ctx, db, acc, da, rep)
	}
}

// doctorTemplates meldet den Stand der Gmail-Vorlagen (A16 Teil 3 (f)).
// Fehler und Auffälligkeiten sind Hinweise, sie ändern den Exit-Code nicht.
func doctorTemplates(ctx context.Context, db *store.SQLite, acc store.AccountRef, da *DoctorAccount, rep *DoctorReport) {
	st, err := db.TemplateStatusOf(ctx, acc.ID, time.Now())
	if err != nil {
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: Gmail templates: %v", acc.Name, err))
		return
	}
	at := func(ms int64) string {
		if ms == 0 {
			return ""
		}
		return timefmt.Format(time.UnixMilli(ms).UTC(), time.RFC3339)
	}
	t := &DoctorGmailTemplates{LastAttempt: at(st.LastAttempt), LastSuccess: at(st.LastSuccess), Result: st.Result,
		ServerHits: st.Hits, Templates: st.Current, EmptiedLeft: st.EmptiedLeft}
	da.GmailTemplates = t
	switch {
	case t.Result == "":
		t.Result = "never"
	case t.Result != store.TemplateResultOK && !strings.HasPrefix(t.Result, store.TemplateSkipPrefix):
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: the last query for Gmail templates failed (%s); the last known templates "+
			"count for %d hours after the last success, then none", acc.Name, t.Result, int(store.TemplateMaxAge.Hours())))
	}
	if t.EmptiedLeft > 0 {
		rep.Notes = append(rep.Notes, fmt.Sprintf("account %s: Gmail names no templates any more, but %s still in the Drafts folder; "+
			"Google may have changed the undocumented label ^cr", acc.Name, plural(t.EmptiedLeft, "earlier template is", "earlier templates are")))
	}
}

// doctorOAuthAccount meldet den Token-Stand eines OAuth2-Kontos (S3.7):
// gespeichert oder nicht, Ablauf des letzten Access-Tokens, letzte
// Erneuerung, seit B-M4 der letzte Refresh-Versuch aus dem Audit. Liest
// nur; nie ein Token in der Ausgabe.
func doctorOAuthAccount(ctx context.Context, db *store.SQLite, sec secrets.Store, acc store.AccountRef, da *DoctorAccount, rep *DoctorReport) {
	da.Auth, da.Password, da.EnvVar, da.Token = ops.AuthOAuth2, ops.AuthOAuth2, "", "unknown"
	var saved oauth.Saved
	defer func() { doctorTokenRefresh(ctx, db, acc, saved, da, rep) }()
	if sec == nil {
		return
	}
	saved, err := oauth.Load(sec, acc.CredentialRef)
	switch {
	case err == nil:
		da.Token = "stored"
		if !saved.Expiry.IsZero() {
			da.TokenExpiry = timefmt.Format(saved.Expiry.UTC(), time.RFC3339)
		}
		if !saved.UpdatedAt.IsZero() {
			da.TokenUpdatedAt = timefmt.Format(saved.UpdatedAt.UTC(), time.RFC3339)
		}
	case errors.Is(err, secrets.ErrNotFound):
		da.Token = "missing"
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s has no OAuth2 token (keyring entry %s); sign in with: account login %s", acc.Name, acc.CredentialRef, acc.Name))
	case errors.Is(err, oauth.ErrTokenCorrupt):
		da.Token = "unreadable"
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s: the OAuth2 token in the keyring (%s) is unreadable; sign in again with: account login %s", acc.Name, acc.CredentialRef, acc.Name))
	default:
		// B-M4: z. B. Zeitüberschreitung des Schlüsselbunds; nicht still
		// "unknown" lassen.
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s: the OAuth2 token in the keyring (%s) could not be read: %v", acc.Name, acc.CredentialRef, err))
	}
}

// doctorTokenRefresh liest das letzte Systemereignis oauth.refresh des
// Kontos (B-M4, E11 "Hinweis in doctor"). Ist es ein Fehler und nicht älter
// als das gespeicherte Token, warnt doctor; ein späteres ok oder eine neue
// Anmeldung (neueres Token) hebt die Warnung auf.
func doctorTokenRefresh(ctx context.Context, db *store.SQLite, acc store.AccountRef, saved oauth.Saved, da *DoctorAccount, rep *DoctorReport) {
	if db == nil {
		return
	}
	last, ok, err := db.LastAuditEvent(ctx, ops.OpOAuthRefresh, "account:"+acc.Name)
	if err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s: last token refresh unknown (audit: %v)", acc.Name, err))
		return
	}
	if !ok {
		return
	}
	at := timefmt.Format(last.TS.UTC(), time.RFC3339)
	tr := &DoctorTokenRefresh{Result: string(last.Result), Reason: last.Reason, At: at}
	da.TokenRefresh = tr
	if last.Result != audit.ResultError || (!saved.UpdatedAt.IsZero() && last.TS.Before(saved.UpdatedAt)) {
		return
	}
	tr.Failed = true
	code := last.Reason
	if code == "" {
		code = "error"
	}
	rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s: last token refresh failed (%s, %s); sign in again with: %s account login %s",
		acc.Name, code, at, brand.Name, acc.Name))
}

// doctorPolicy lädt die Policy-Datei nur lesend (doctor trägt nichts ein).
func doctorPolicy(rep *DoctorReport, configFile string) policy.File {
	path, explicit := policy.FilePath(configFile)
	rep.PolicyPath = path
	f, err := policy.LoadFile(path, explicit)
	switch {
	case err != nil:
		rep.Policy, rep.PolicyError = "invalid", err.Error()
	case f.Exists:
		rep.Policy, rep.PolicySHA256 = "ok", f.SHA256
	default:
		rep.Policy = "default"
	}
	return f
}

// doctorCredentialRefs meldet den Stand des Umzugs der Schlüsselbund-Einträge
// (S2.0/A2): Konten mit altem Verweis und alte Einträge, die nach dem Umzug
// nicht gelöscht werden konnten und noch bestehen.
func doctorCredentialRefs(ctx context.Context, db *store.SQLite, sec secrets.Store, list []store.AccountRef, rep *DoctorReport) {
	dirID, err := db.DataDirID(ctx)
	if errors.Is(err, store.ErrNoDataDirID) {
		// Schema vor 8 (needs_migration): Jedes Konto hat noch den alten
		// Verweis; das nächste Kommando migriert und zieht dann um. Die
		// Kennung entsteht erst mit der Migration.
		for _, acc := range list {
			if acc.CredentialRef != secrets.LegacyAccountRef(acc.Name) {
				continue
			}
			if rep.Keyring == "unavailable" {
				rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s still uses the old keyring entry %s; it moves to a name with the data directory id once the database is migrated and the OS keyring is reachable (%s is not affected)",
					acc.Name, acc.CredentialRef, secrets.EnvName(acc.CredentialRef)))
				continue
			}
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s still uses the old keyring entry %s; the next command (e.g. accounts list) migrates the database and moves it to a name with the data directory id",
				acc.Name, acc.CredentialRef))
		}
		return
	}
	if err != nil {
		rep.Warnings = append(rep.Warnings, "keyring: "+err.Error())
		return
	}
	pw := map[string]string{}
	for _, da := range rep.Accounts {
		pw[da.Name] = da.Password
	}
	for _, acc := range list {
		want := secrets.AccountRef(dirID, acc.Name)
		switch {
		case acc.CredentialRef == want:
		case rep.Keyring == "unavailable":
			// Ohne Schlüsselbund wird nichts umgezogen (ein gesperrter
			// Schlüsselbund sähe sonst leer aus); die Umgebungsvariable gilt.
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s still uses the old keyring entry %s; it moves to %s once the OS keyring is reachable (%s is not affected)",
				acc.Name, acc.CredentialRef, want, secrets.EnvName(want)))
		case pw[acc.Name] == "missing":
			// Der Umzug lässt den Verweis stehen, solange unter dem alten
			// Namen nichts lesbar und keine Umgebungsvariable gesetzt ist.
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s still uses the old keyring entry %s, which holds no readable password; it moves to %s once the entry can be read (e.g. keyring unlocked) or %s is set",
				acc.Name, acc.CredentialRef, want, secrets.EnvName(want)))
		default:
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s still uses the old keyring entry %s; the next command (e.g. accounts list) moves it to %s",
				acc.Name, acc.CredentialRef, want))
		}
	}
	if sec == nil {
		return
	}
	left, err := db.CredentialRefsLeft(ctx)
	if err != nil {
		rep.Warnings = append(rep.Warnings, "keyring: "+err.Error())
	}
	base := secrets.Stored(sec)
	reported := map[string]bool{}
	for _, ref := range left {
		if _, err := base.Get(ref); err == nil {
			reported[ref] = true
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("old keyring entry %s is still there after the move and could not be deleted; delete it in the OS keyring (service %s, entry %s)",
				ref, brand.KeyringService, ref))
		}
	}
	// Zusätzlich je umgezogenem Konto nur lesend: Besteht der alte Eintrag
	// noch, ohne dass er in meta vermerkt ist (z. B. Abbruch zwischen dem
	// Umstellen des Verweises und dem Löschen), warnt doctor ebenfalls.
	// Vorsicht beim Löschen: Ein anderes, noch nicht umgezogenes
	// Datenverzeichnis mit gleichem Kontonamen (Stand S1) liest denselben
	// Eintrag.
	if rep.Keyring == "unavailable" {
		return
	}
	for _, acc := range list {
		old := secrets.LegacyAccountRef(acc.Name)
		if acc.CredentialRef != secrets.AccountRef(dirID, acc.Name) || reported[old] {
			continue
		}
		if _, err := base.Get(old); err == nil {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("old keyring entry %s is still there, but account %s uses %s; unless another data directory of an older version still uses it, delete it in the OS keyring (service %s, entry %s)",
				old, acc.Name, acc.CredentialRef, brand.KeyringService, old))
		}
	}
}

// auditExportStale: Ein Tag mit Einträgen, der so lange zurückliegt und noch
// nicht exportiert ist, ergibt eine Warnung (der tägliche Export fehlt).
const auditExportStale = 48 * time.Hour

// auditUnfinishedAge: Ein Start-Eintrag ohne Abschluss, der älter ist,
// zählt als abgebrochener Aufruf (A1). Ausnahme sind Sync und Import eines
// Kontos, dessen Sperre gerade gehalten wird: Ein sync --watch ist ein
// einziger Aufruf über Stunden (store.AuditOpenStarts). Seit T2 derselbe
// Wert, ab dem ein Lauf tote Starts seines Kontos abschließt
// (store.DeadStartAge).
const auditUnfinishedAge = store.DeadStartAge

// doctorAudit meldet den Stand des Audit-Exports und abgebrochene Aufrufe.
func doctorAudit(ctx context.Context, db *store.SQLite, rep *DoctorReport, now time.Time) {
	// Vor Migration 0018 gibt es keine Start-Einträge (Fehler = alte Tabelle).
	// Läuft ein Sync oder Import (Kontosperre gehalten), ist dessen Start
	// noch offen, ohne dass etwas abgestürzt ist.
	// A-F9: je Konto; der tote Start eines anderen Kontos zählt. Hart
	// beendete Läufe schließt der nächste Lauf des Kontos ab.
	var busy []string
	ids, err := flock.BusyAccounts(filepath.Dir(db.Path()))
	if err != nil {
		rep.Warnings = append(rep.Warnings, "audit: "+err.Error())
	}
	if len(ids) > 0 {
		accs, err := db.ListAccounts(ctx)
		if err != nil {
			rep.Warnings = append(rep.Warnings, "audit: "+err.Error())
		}
		for _, a := range accs {
			if slices.Contains(ids, a.ID) {
				busy = append(busy, a.Name)
			}
		}
	}
	if n, err := db.AuditOpenStarts(ctx, now.Add(-auditUnfinishedAge), busy...); err == nil && n > 0 {
		rep.AuditUnfinished = n
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("audit: %s started more than 10 minutes ago without an end entry (crash or a failed audit write); see: audit --result started",
			plural(n, "call", "calls")))
	}
	done, err := db.AuditExports(ctx)
	if err != nil {
		rep.Warnings = append(rep.Warnings, "audit: "+err.Error())
		return
	}
	// Dieselbe Zuordnung der Tage wie audit.export (verspätete Einträge,
	// T1a Punkt 4). Eine noch nicht migrierte Datenbank kennt nicht alle
	// Spalten: dann wie bisher nach Tagen ohne Nachweis.
	days, err := ops.AuditUnexportedDays(ctx, db)
	if err != nil {
		all, derr := db.AuditDays(ctx)
		if derr != nil {
			rep.Warnings = append(rep.Warnings, "audit: "+derr.Error())
			return
		}
		exported := map[string]bool{}
		for _, e := range done {
			exported[e.Day] = true
		}
		days = slices.DeleteFunc(all, func(d string) bool { return exported[d] })
	}
	var last store.AuditExport
	for _, e := range done {
		if e.ExportedAt.After(last.ExportedAt) {
			last = e
		}
	}
	if !last.ExportedAt.IsZero() {
		rep.AuditLastExport = timefmt.Format(last.ExportedAt.UTC(), time.RFC3339)
		rep.AuditExportLocation = last.Location
	}
	stale := false
	for _, d := range days {
		rep.AuditDaysNotExported++
		if t, err := time.Parse("2006-01-02", d); err == nil && now.Sub(t.Add(24*time.Hour)) > auditExportStale {
			stale = true
		}
	}
	if stale {
		rep.Warnings = append(rep.Warnings, "audit: days older than two days are not exported; set up the daily audit export (README, \"Daily audit export\")")
	}
}

func printDoctor(w io.Writer, r DoctorReport) {
	fmt.Fprintf(w, "version:   %s\n", r.Version)
	fmt.Fprintf(w, "config:    %s (exists: %v)\n", r.ConfigPath, r.ConfigExists)
	if r.ConfigPathReal != "" {
		fmt.Fprintf(w, "           really: %s (redirected by Windows)\n", r.ConfigPathReal)
	}
	if r.ConfigError != "" {
		fmt.Fprintf(w, "           error: %s\n", r.ConfigError)
	}
	if r.OutputTimeZone != "" {
		fmt.Fprintf(w, "           output time zone: %s\n", r.OutputTimeZone)
	}
	fmt.Fprintf(w, "data dir:  %s\n", r.DataDir)
	if r.DataDirReal != "" {
		fmt.Fprintf(w, "           really: %s (redirected by Windows)\n", r.DataDirReal)
	}
	if r.AppPackage != "" {
		fmt.Fprintf(w, "package:   %s (runs inside a Windows app package)\n", r.AppPackage)
	}
	fmt.Fprintf(w, "log:       %s\n", r.LogPath)
	fmt.Fprintf(w, "database:  %s (%s)\n", r.Database, r.DatabasePath)
	fmt.Fprintf(w, "schema:    %d (program knows %d)\n", r.SchemaVersion, r.SchemaKnown)
	printDoctorBusy(w, r.DatabaseBusy)
	kr := r.Keyring
	if r.KeyringDetail != "" {
		kr += " (" + r.KeyringDetail + ")"
	}
	fmt.Fprintf(w, "keyring:   %s [secrets.backend = %s]\n", kr, r.SecretsBackend)
	switch r.Policy {
	case "ok", "default":
		state := "found"
		if r.Policy == "default" {
			state = "not found, built-in defaults"
		}
		version := "not recorded yet (the next command records it)"
		if r.PolicyVersion > 0 {
			version = fmt.Sprintf("version %d", r.PolicyVersion)
		}
		fmt.Fprintf(w, "policy:    %s (%s; %s)\n", r.PolicyPath, state, version)
	case "invalid":
		fmt.Fprintf(w, "policy:    %s (INVALID: %s)\n", r.PolicyPath, r.PolicyError)
	}
	if r.AttachDir != "" {
		fmt.Fprintf(w, "attach:    %s [paths.attach_dir]\n", r.AttachDir)
	}
	if r.ExportDir != "" {
		fmt.Fprintf(w, "export:    %s [paths.export_dir]\n", r.ExportDir)
	}
	if g := r.AttachGuard; g != nil {
		fmt.Fprintf(w, "attach_guard: %d dir rules, %d file rules\n", g.DirRules, g.FileRules)
	}
	if h := r.HTTP; h != nil {
		listen := h.Listen
		if !h.ListenAllowed {
			listen += " (NOT ALLOWED: " + h.ListenProblem + ")"
		}
		fmt.Fprintf(w, "http:      mcp --http on %s, auth %s, resource %s", listen, h.Auth, h.Resource)
		if h.Auth == config.HTTPAuthOAuth {
			fmt.Fprintf(w, ", issuer %s, %s", h.Issuer, plural(h.Principals, "principal", "principals"))
		}
		fmt.Fprintln(w, " [http]")
	}
	if r.HTTPError != "" {
		fmt.Fprintf(w, "http:      INVALID: %s (mcp --http does not start; other commands are not affected) [http]\n", r.HTTPError)
	}
	if len(r.Remotes) > 0 {
		fmt.Fprintf(w, "remote:    %s (mcp --remote; details: remote list) [remote]\n", strings.Join(r.Remotes, ", "))
	}
	if r.RemoteError != "" {
		fmt.Fprintf(w, "remote:    INVALID: %s (mcp --remote does not start; other commands are not affected) [remote]\n", r.RemoteError)
	}
	switch p := r.PDFToText; {
	case p.Setting == "off":
		fmt.Fprintln(w, "pdftotext: off ([extract] pdftotext = \"off\"; PDF attachments get no text)")
	case p.Path == "":
		fmt.Fprintln(w, "pdftotext: not found (optional; without it PDF attachments get no text, see README)")
	default:
		src := "first in PATH"
		if p.Setting == "path" {
			src = "[extract] pdftotext"
		}
		ver := p.Version
		if ver == "" {
			ver = "version unknown"
		}
		check := p.Probe
		if p.Detail != "" && p.Probe != extract.ProbeOK {
			check += ": " + p.Detail
		}
		// Nachbesserung 1 zu A12: Version und Detail stammen aus der Ausgabe
		// des PDF-Programms (fremder Text) und gehen nur gefiltert ans
		// Terminal.
		fmt.Fprintf(w, "pdftotext: %s (%s; %s; check: %s)\n", termLine(p.Path), src, termLine(ver), termLine(check))
	}
	if r.Database == "ok" {
		fmt.Fprintf(w, "search:    %d messages waiting for the index (index version %d)\n", r.IndexPending, r.FTSVersion)
		fmt.Fprintf(w, "extract:   %d attachments waiting for text extraction\n", r.ExtractPending)
		dir := r.AuditExportDir
		if dir == "" {
			dir = "not set"
		}
		if r.AuditLastExport != "" {
			loc := r.AuditExportLocation
			if loc == "" {
				loc = "the location of the data directory this one was restored from"
			}
			fmt.Fprintf(w, "audit:     last export %s to %s; %s not exported yet [audit.export_dir = %s]\n", r.AuditLastExport, loc, plural(r.AuditDaysNotExported, "day", "days"), dir)
		} else {
			fmt.Fprintf(w, "audit:     never exported; %s not exported yet [audit.export_dir = %s]\n", plural(r.AuditDaysNotExported, "day", "days"), dir)
		}
		if r.AuditUnfinished > 0 {
			fmt.Fprintf(w, "audit:     %s without an end entry\n", plural(r.AuditUnfinished, "call", "calls"))
		}
	}
	if len(r.Accounts) > 0 {
		fmt.Fprintln(w, "accounts:")
		for _, a := range r.Accounts {
			if a.Auth == ops.AuthOAuth2 {
				exp := ""
				if a.TokenExpiry != "" {
					exp = ", last access token valid until " + a.TokenExpiry + " (renewed automatically)"
				}
				if a.TokenUpdatedAt != "" {
					exp += ", last renewed " + a.TokenUpdatedAt
				}
				fmt.Fprintf(w, "  %s: OAuth2 token %s%s, status %s\n", a.Name, a.Token, exp, a.Status)
			} else {
				fmt.Fprintf(w, "  %s: password %s, status %s (env override: %s)\n", a.Name, a.Password, a.Status, a.EnvVar)
			}
			if a.LastError != "" {
				fmt.Fprintf(w, "    last error: %s\n", a.LastError)
			}
			if a.IncompleteAnswersAt != nil {
				fmt.Fprintf(w, "    incomplete server answers: %d (last: %d on %s)\n", a.IncompleteAnswers, a.IncompleteAnswersLast,
					timefmt.UTCText(*a.IncompleteAnswersAt))
			}
			if t := a.GmailTemplates; t != nil {
				fmt.Fprintf(w, "    Gmail templates: %d (server hits: %d), last result %s, last attempt %s, last success %s\n",
					t.Templates, t.ServerHits, t.Result, orDash(t.LastAttempt), orDash(t.LastSuccess))
			}
			printDoctorContacts(w, a.Contacts)
		}
	}
	if len(r.Warnings) > 0 {
		fmt.Fprintln(w, "warnings:")
		for _, x := range r.Warnings {
			fmt.Fprintln(w, "  - "+termLine(strings.TrimSpace(x)))
		}
	}
	if len(r.Notes) > 0 {
		fmt.Fprintln(w, "notes:")
		for _, x := range r.Notes {
			fmt.Fprintln(w, "  - "+termLine(strings.TrimSpace(x)))
		}
	}
}

// doctorHTTP fasst [http] zusammen und prüft die Adresse wie mcp --http.
func doctorHTTP(h config.HTTP) *DoctorHTTP {
	d := &DoctorHTTP{Listen: h.Listen, ListenAllowed: true, AllowNonLoopback: h.AllowNonLoopback, Auth: h.Auth, Resource: h.Resource,
		Issuer: h.Issuer, AllowedHosts: h.AllowedHosts, Principals: len(h.Principals), MaxRequestsPerMin: h.MaxRequestsPerMinute}
	if err := httpmcp.CheckListen(h); err != nil {
		d.ListenAllowed, d.ListenProblem = false, strings.TrimPrefix(err.Error(), httpmcp.ErrListenNotAllowed.Error()+": ")
	}
	return d
}

// doctorAttachGuard: Regeln der Anhang-Sperre (A08), nur Zahlen.
type doctorAttachGuard struct {
	DirRules   int `json:"dir_rules"`
	FileRules  int `json:"file_rules"`
	ExtraDirs  int `json:"extra_dirs"`
	ExtraFiles int `json:"extra_files"`
}
