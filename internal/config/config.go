// Package config lädt die Konfiguration (TOML) und bestimmt die Pfade für
// Konfiguration, Datenverzeichnis, Datenbank, Blob-Store und Log.
//
// Reihenfolge je Wert: Kommandozeile (--config, --data-dir) vor
// Umgebungsvariable vor Konfigurationsdatei vor Standard. Die Konfigurationsdatei enthält nie Geheimnisse, nur Verweise
// (docs/sicherheit.md, Abschnitt 4).
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/KNUFFIXX/postkauz/internal/brand"
)

// Umgebungsvariablen (Präfix aus internal/brand).
var (
	EnvConfig         = brand.EnvPrefix + "_CONFIG"
	EnvDataDir        = brand.EnvPrefix + "_DATA_DIR"
	EnvSecretsBackend = brand.EnvPrefix + "_SECRETS_BACKEND"
)

// Werte für secrets.backend.
const (
	// BackendAuto: Schlüsselbund des Betriebssystems; fehlt er, schlägt das
	// Speichern mit einem Hinweis fehl (kein stiller Rückfall auf eine Datei).
	BackendAuto = "auto"
	// BackendKeyring: ausdrücklich nur der Schlüsselbund.
	BackendKeyring = "keyring"
	// BackendInsecureFile: verschlüsselte Datei im Datenverzeichnis, deren
	// Schlüssel daneben liegt. UNSICHER, nur für Tests und Testserver.
	BackendInsecureFile = "insecure-file"
)

// Config ist der Inhalt der Konfigurationsdatei.
type Config struct {
	// DataDir überschreibt das Datenverzeichnis (Datenbank, Blobs, Log).
	DataDir string `toml:"data_dir"`
	// LogLevel: debug, info (Standard), warn, error.
	LogLevel string  `toml:"log_level"`
	Secrets  Secrets `toml:"secrets"`
	IMAP     IMAP    `toml:"imap"`
	Audit    Audit   `toml:"audit"`
	// Paths: weitere Ordner (seit S2.1: attach_dir).
	Paths    PathsConfig `toml:"paths"`
	Operator Operator    `toml:"operator"`
	Draft    Draft       `toml:"draft"`
	// Extract: Abschnitt [extract] (seit A12 Teil 3 (a)): das PDF-Programm.
	Extract Extract `toml:"extract"`
	// Approval: Abschnitt [approval] (seit T2, E3): ttl gilt für Anträge
	// auf Entwürfe und Aktionen; neuer Name für [draft] approval_ttl, der
	// alte Schlüssel bleibt gültig.
	Approval Approval `toml:"approval"`
	// Tags: Abschnitt [tags] (seit T2, E5).
	Tags Tags `toml:"tags"`
	// Retention: Abschnitt [retention] (seit T3, E8: Löschkonzept).
	Retention Retention `toml:"retention"`
	// HTTP: Abschnitt [http] (seit T5, ADR-010: mcp --http).
	HTTP HTTP `toml:"http"`
	// Database: Abschnitt [database] (seit A17): Wartezeiten auf die
	// Schreibsperre der Datenbank.
	Database Database `toml:"database"`
	// Output: Abschnitt [output] (seit A15 Teil 1): Zeitzone der Ausgaben.
	Output Output `toml:"output"`
	// HTTPErr: Fehler in [http] beim Laden (unbekannter Schlüssel unter
	// http., falscher Typ, Prüfung von CheckHTTP; Nachbesserung T5,
	// Punkt 9h, und zweite Nachbesserung, Punkt 5a). Er hält
	// nur `mcp --http` auf und steht in `doctor`; alle anderen Kommandos
	// laufen, damit ein Tippfehler den Dauerbetrieb (sync --watch) beim
	// nächsten Start nicht stoppt. HTTP ist dann nicht verlässlich.
	HTTPErr error `toml:"-" json:"-"`
	// Remote: Abschnitte [remote.<name>] (A04 Teil 4): Ziele von
	// mcp --remote. RemoteErr wie HTTPErr: Ein Fehler dort hält nur
	// remote … und mcp --remote auf.
	Remote    map[string]Remote `toml:"-" json:"-"`
	RemoteErr error             `toml:"-" json:"-"`
}

// fileConfig ist die Form beim Lesen der Datei: [http] erst als
// toml.Primitive (das äußere Feld verdeckt Config.HTTP), damit ein Fehler
// dort nur HTTPErr setzt.
// Extract ist der Abschnitt [extract] (A12 Teil 3 (a), Befund B6: im PATH
// stand zuerst das pdftotext von Git für Windows, Xpdf, das nicht von stdin
// liest).
type Extract struct {
	// PDFToText: absoluter Pfad zu pdftotext (Poppler), "off" (keine PDFs
	// extrahieren) oder leer (erstes pdftotext im PATH, wie bisher).
	// Windows-Pfade in TOML als literal string:
	// pdftotext = 'C:\Tools\Poppler\bin\pdftotext.exe'. Eine fehlende Datei ist
	// kein Ladefehler (doctor warnt, PDFs werden übersprungen).
	PDFToText string `toml:"pdftotext"`
}

// checkExtract prüft [extract]: Ladefehler nur für eindeutig Falsches
// (relativer Pfad, .bat/.cmd wie beim Prüf-Hook).
func checkExtract(e *Extract) error {
	v := strings.TrimSpace(e.PDFToText)
	e.PDFToText = v
	switch {
	case v == "" || v == "off":
		return nil
	case strings.ContainsAny(v, "\r\n\x00"):
		return fmt.Errorf("config: extract.pdftotext contains a line break")
	case !filepath.IsAbs(v):
		return fmt.Errorf("config: extract.pdftotext %q is not an absolute path (use the full path, \"off\" or leave it out)", v)
	}
	switch strings.ToLower(filepath.Ext(v)) {
	case ".bat", ".cmd":
		return fmt.Errorf("config: extract.pdftotext must be the program itself, not a .bat or .cmd file")
	}
	return nil
}

type fileConfig struct {
	Config
	HTTP   toml.Primitive `toml:"http"`
	Remote toml.Primitive `toml:"remote"`
}

// Retention: Abschnitt [retention] der Konfiguration (E8, A11). Gelöscht
// wird nur über die ausdrücklichen Operationen purge und blob gc, nie
// nebenbei.
type Retention struct {
	// DeletedRemoteAfter: Standardfrist von purge für Nachrichten, die auf
	// dem Server gelöscht wurden (0 = nie; dann braucht purge
	// --older-than).
	DeletedRemoteAfter Duration `toml:"deleted_remote_after"`
	// BlobGCMinAge: blob gc löscht nur Dateien ohne Verweis, die älter sind
	// (0 = Standard 24h; mindestens 1h).
	BlobGCMinAge Duration `toml:"blob_gc_min_age"`
}

// Standards und Grenzen für [retention] und [audit] retain.
const (
	DefaultBlobGCMinAge = 24 * time.Hour
	MinBlobGCMinAge     = time.Hour
	DefaultAuditRetain  = 365 * 24 * time.Hour
	MinAuditRetain      = 24 * time.Hour
	// MaxDurationDays: größte Tagesangabe einer Dauer (wie ops.ParseSince;
	// time.Duration läuft bei rund 106.751 Tagen über).
	MaxDurationDays = 100000
)

// Duration ist eine Dauer in der Konfiguration: wie Go ("90m", "24h"),
// zusätzlich in Tagen ("365d") oder als Zahl 0. Negative Werte sind ein
// Fehler.
type Duration time.Duration

// D liefert den Wert als time.Duration.
func (d Duration) D() time.Duration { return time.Duration(d) }

// UnmarshalTOML liest eine Dauer (Zeichenkette oder die Zahl 0).
func (d *Duration) UnmarshalTOML(v any) error {
	switch x := v.(type) {
	case int64:
		if x != 0 {
			return fmt.Errorf("a duration needs a unit, e.g. \"%dd\" or \"%dh\" (only 0 may stand alone)", x, x)
		}
		*d = 0
		return nil
	case string:
		p, err := ParseDuration(x)
		if err != nil {
			return err
		}
		*d = Duration(p)
		return nil
	}
	return fmt.Errorf("a duration must be a string like \"365d\" or \"24h\"")
}

// ParseDuration liest "<n>d" oder eine Go-Dauer ("24h", "90m", "0s");
// negativ oder über MaxDurationDays ist ein Fehler.
func ParseDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if n, ok := strings.CutSuffix(s, "d"); ok {
		days, err := strconv.ParseInt(n, 10, 64)
		if err != nil || days < 0 || days > MaxDurationDays {
			return 0, fmt.Errorf("invalid duration %q: use whole days from 0 to %dd", s, MaxDurationDays)
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("invalid duration %q: use e.g. 365d, 24h or 90m", s)
	}
	return d, nil
}

// Approval: Abschnitt [approval] der Konfiguration.
type Approval struct {
	// TTL: so lange gilt ein offener Antrag bzw. eine erteilte Freigabe
	// (0 = [draft] approval_ttl bzw. 168h). Nach dem Laden steht hier immer
	// der wirksame Wert (wie Draft.ApprovalTTL).
	TTL time.Duration `toml:"ttl"`
}

// Tags: Abschnitt [tags] der Konfiguration.
type Tags struct {
	// SyncKeywords: Tags zusätzlich als IMAP-Keywords auf den Server
	// schreiben (nur in Ordnern mit PERMANENTFLAGS \*; Standard false).
	SyncKeywords bool `toml:"sync_keywords"`
}

// PathsConfig: Abschnitt [paths] der Konfiguration.
type PathsConfig struct {
	// AttachDir: Dateianhänge von Entwürfen nur von hier (A02 E10;
	// Standard <Datenverzeichnis>/attach). Relativ = zum Datenverzeichnis.
	AttachDir string `toml:"attach_dir"`
	// ExportDir: Ziel von attachments.save und Basis relativer Ziele von
	// messages.export (S3.3, E6; Standard <Datenverzeichnis>/export).
	// Relativ = zum Datenverzeichnis.
	ExportDir string `toml:"export_dir"`
}

// Operator: Abschnitt [operator]. Name ist, wer im MVP freigibt
// (approvals.decided_by; Entschiedene Frage 20); leer = Benutzername des
// Betriebssystems.
type Operator struct {
	Name string `toml:"name"`
}

// Draft: Abschnitt [draft] der Konfiguration (A02 E7, E10, E11, E12). Nicht
// zu verwechseln mit [draft] der Policy-Datei (Prüf-Hook, Freigabepflicht).
type Draft struct {
	// ApprovalTTL: so lange gilt eine offene oder erteilte Freigabe
	// (Standard 168h; mindestens 1m, höchstens 365 Tage).
	ApprovalTTL time.Duration `toml:"approval_ttl"`
	// MaxAttachmentBytes: Summe der Anhänge eines Entwurfs (Standard 25 MiB).
	MaxAttachmentBytes int64 `toml:"max_attachment_bytes"`
	// Mailbox: Ordner für die Entwurfskopien; leer = Ordner mit Rolle drafts.
	Mailbox string `toml:"mailbox"`
	// QuoteLine: Einleitungszeile des Zitats mit {date}, {date_numeric}
	// (21.10.2026 09:15) und {from}; leer = "On {date}, {from} wrote:".
	QuoteLine string `toml:"quote_line"`
	// CopyGoneAfter: Auffangregel „Kopie weg“ (A07 Teil 4): Ein offener
	// Entwurf, dessen Kopie seit mehr als dieser Dauer aus dem
	// Entwürfe-Ordner fehlt und den kein Weg der Versanderkennung
	// geschlossen hat, wird abandoned (Grund copy_gone). Nur als
	// Zeichenkette: "off" oder "0" schaltet ab, sonst eine Dauer ("24h",
	// "2d"); fehlt der Schlüssel, gilt 24h. Nach dem Laden steht hier der
	// wirksame Wert (Off oder Value > 0).
	CopyGoneAfter CopyGoneAfter `toml:"copy_gone_after"`
	// AttachDenyDirs, AttachDenyFiles: Erweiterung der Anhang-Sperre (A08)
	// um Ordnernamen bzw. Muster für Dateinamen (wie path.Match, ohne
	// Groß-/Kleinschreibung). Nur zusätzlich zu den fest eingebauten
	// Listen in internal/compose; fehlen sie, gelten nur diese. Ein leerer
	// Eintrag, ein Pfadtrenner oder „..“ ist ein Fehler.
	AttachDenyDirs  []string `toml:"attach_deny_dirs"`
	AttachDenyFiles []string `toml:"attach_deny_files"`
	// PreviousCopies: frühere eigene, unveränderte Kopien eines Entwurfs
	// nach einer Änderung (A11 Teil 1 (c)): "trash" (Standard, auch ohne
	// Schlüssel) legt sie in den Papierkorb, "keep" lässt sie liegen (wie
	// bis 0.3.0-rc8). Ältere Programme starten mit dem Schlüssel nicht.
	PreviousCopies string `toml:"previous_copies"`
}

// Werte von [draft] previous_copies (A11 Teil 1 (c)).
const (
	PreviousCopiesTrash = "trash"
	PreviousCopiesKeep  = "keep"
)

// DefaultCopyGoneAfter ist der Standard von [draft] copy_gone_after,
// MinCopyGoneAfter die kleinste erlaubte Dauer (Nachtrag 1 zu A07, B7).
const (
	DefaultCopyGoneAfter = 24 * time.Hour
	MinCopyGoneAfter     = time.Hour
)

// Output ist der Abschnitt [output] (A15 Teil 1).
type Output struct {
	// TimeZone: Zeitzone aller Zeitstempel in Ausgaben von CLI (Text und
	// --json) und MCP. Fehlt der Schlüssel oder ist er "UTC", bleibt alles
	// wie bisher; "Local" nimmt die Zeitzone des Rechners, sonst ein
	// IANA-Name ("Europe/Berlin"). Gespeichert wird weiter UTC.
	TimeZone OutputTimeZone `toml:"time_zone"`
}

// OutputTimeZone ist der Wert von [output] time_zone (A15 Teil 1).
type OutputTimeZone struct {
	// Name wie in der Datei ("" = nicht gesetzt).
	Name string
	// Loc: die Zone der Ausgaben; nil = keine (Schlüssel fehlt oder "UTC",
	// Verhalten wie vor A15).
	Loc *time.Location
}

// UnmarshalTOML liest nur Zeichenketten: "UTC", "Local" oder einen
// IANA-Namen. Ein unbekannter Name ist ein Fehler beim Start (die
// Zeitzonendaten liegen im Programm, time/tzdata in cmd/postkauz).
func (z *OutputTimeZone) UnmarshalTOML(v any) error {
	const hint = `use "UTC", "Local" or an IANA name such as "Europe/Berlin"`
	x, ok := v.(string)
	if !ok {
		return fmt.Errorf("output.time_zone must be a string: %s", hint)
	}
	name := strings.TrimSpace(x)
	switch {
	case name == "":
		return fmt.Errorf("output.time_zone is empty: %s (or leave the key out)", hint)
	case strings.EqualFold(name, "UTC"):
		z.Name, z.Loc = "UTC", nil
		return nil
	case strings.EqualFold(name, "Local"):
		z.Name, z.Loc = "Local", time.Local
		return nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return fmt.Errorf("output.time_zone %q is not a known time zone: %s", name, hint)
	}
	z.Name, z.Loc = name, loc
	return nil
}

// String nennt die Zone wie in doctor ("UTC" ohne Schlüssel).
func (z OutputTimeZone) String() string {
	if z.Name == "" {
		return "UTC"
	}
	return z.Name
}

// CopyGoneAfter ist der Wert von [draft] copy_gone_after (A07 Teil 4).
type CopyGoneAfter struct {
	// Value: wirksame Dauer (> 0), wenn nicht Off.
	Value time.Duration
	// Off: abgeschaltet ("off" oder "0").
	Off bool
	set bool
}

// UnmarshalTOML liest nur Zeichenketten: "off", "0" oder eine Dauer wie
// "24h" bzw. "2d". Eine Zahl ist ein Fehler mit Hinweis (sonst wäre
// unklar, ob Stunden oder Sekunden gemeint sind).
func (c *CopyGoneAfter) UnmarshalTOML(v any) error {
	x, ok := v.(string)
	if !ok {
		return fmt.Errorf(`draft.copy_gone_after must be a string: "off", "0" or a duration such as "24h"`)
	}
	c.set = true
	switch strings.ToLower(strings.TrimSpace(x)) {
	case "off", "0":
		c.Off, c.Value = true, 0
		return nil
	}
	if strings.HasPrefix(strings.TrimSpace(x), "-") {
		return fmt.Errorf(`draft.copy_gone_after %q is negative: use "off", "0" or a duration of at least %s`, x, MinCopyGoneAfter)
	}
	d, err := ParseDuration(x)
	if err != nil {
		return fmt.Errorf("draft.copy_gone_after: %w", err)
	}
	if d == 0 {
		c.Off, c.Value = true, 0
		return nil
	}
	if d < MinCopyGoneAfter {
		// Nachtrag 1 zu A07, B7: kürzer schlösse Entwürfe, deren Kopie nur
		// zwischen zwei Läufen kurz fehlt.
		return fmt.Errorf(`draft.copy_gone_after %q is too short: at least %s (or "off")`, x, MinCopyGoneAfter)
	}
	c.Off, c.Value = false, d
	return nil
}

// Effective liefert die Dauer für drafts.Service.CopyGoneAfter: < 0 =
// abgeschaltet, sonst die Dauer (ohne Laden: der Standard).
func (c CopyGoneAfter) Effective() time.Duration {
	switch {
	case c.Off:
		return -1
	case c.Value > 0:
		return c.Value
	}
	return DefaultCopyGoneAfter
}

// String nennt den Wert wie in der Datei ("off" oder die Dauer).
func (c CopyGoneAfter) String() string {
	if c.Off {
		return "off"
	}
	return c.Effective().String()
}

// Standards für [draft] und [paths].
const (
	DefaultApprovalTTL        = 168 * time.Hour
	MinApprovalTTL            = time.Minute
	MaxApprovalTTL            = 365 * 24 * time.Hour
	DefaultMaxAttachmentBytes = 25 << 20
	// MaxAttachmentBytesLimit: größer nimmt der Blob-Store nichts an.
	MaxAttachmentBytesLimit = 256 << 20
	DefaultQuoteLine        = "On {date}, {from} wrote:"
	DefaultAttachDirName    = "attach"
	DefaultExportDirName    = "export"
)

// Audit steuert den Export des Audit-Logs (docs/sicherheit.md, Abschnitt 6).
type Audit struct {
	// ExportDir ist das Standardziel von `audit export`: ein zweiter Ort
	// (anderer Datenträger oder Rechner), nicht das Datenverzeichnis.
	ExportDir string `toml:"export_dir"`
	// Retain: `audit rotate` verschiebt nur exportierte und bestätigte
	// Tage, die älter sind, in eine Archivdatenbank (E8; 0 = Standard
	// 365d, mindestens 1d). Nach dem Laden steht hier der wirksame Wert.
	Retain Duration `toml:"retain"`
}

// IMAP steuert den Watchdog der IMAP-Verbindungen (ADR-007, Nachtrag
// 16.10.2026). Werte als Dauer, z. B. "30s" oder "10m"; leer = Standard.
type IMAP struct {
	// CommandTimeout: so lange darf der Server während eines Kommandos
	// schweigen (Standard 30s).
	CommandTimeout time.Duration `toml:"command_timeout"`
	// CommandMaxDuration: Obergrenze je Kommando (Standard 10m).
	CommandMaxDuration time.Duration `toml:"command_max_duration"`
	// MaxMessageBytes: größte Rohmail, die der Sync annimmt (Standard
	// 256 MiB = MaxMessageBytesLimit, mindestens 1 MiB; A02 A4). Größere
	// zählen als Fehler je Nachricht, der Sync läuft weiter.
	MaxMessageBytes int64 `toml:"max_message_bytes"`
}

// Database: Abschnitt [database] (A17 Teil 1): So lange wartet ein Prozess,
// wenn ein anderer die Schreibsperre der Datenbank hält. Nach dem Laden
// stehen hier die wirksamen Werte.
type Database struct {
	// BusyTimeout: Werkzeuge (CLI-Kommandos, MCP-Server, doctor) und ein
	// einzelnes Stück im Hintergrund; es lässt sich nicht abbrechen,
	// deshalb höchstens 5s.
	BusyTimeout time.Duration `toml:"busy_timeout"`
	// BusyTimeoutBackground: gesamte Wartezeit der Hintergrundläufe (sync,
	// import, audit export, backup create), nicht kürzer als BusyTimeout.
	BusyTimeoutBackground time.Duration `toml:"busy_timeout_background"`
}

// Standards und Grenzen für [database].
const (
	DefaultBusyTimeout           = 5 * time.Second
	MinBusyTimeout               = time.Second
	MaxBusyTimeout               = 5 * time.Second
	DefaultBusyTimeoutBackground = 60 * time.Second
	MaxBusyTimeoutBackground     = 90 * time.Second
)

// checkDatabase prüft [database] und setzt die Standards. set meldet, ob
// ein Schlüssel in der Datei steht: Eine ausdrückliche 0 ist ein Fehler,
// kein Standard.
func checkDatabase(d *Database, set func(key string) bool) error {
	for _, v := range []struct {
		key      string
		val      *time.Duration
		def, max time.Duration
	}{{"busy_timeout", &d.BusyTimeout, DefaultBusyTimeout, MaxBusyTimeout},
		{"busy_timeout_background", &d.BusyTimeoutBackground, DefaultBusyTimeoutBackground, MaxBusyTimeoutBackground}} {
		if !set(v.key) {
			*v.val = v.def
		} else if *v.val < MinBusyTimeout || *v.val > v.max {
			return fmt.Errorf("config: database.%s %s is out of range (%s to %s; default %s)", v.key, *v.val, MinBusyTimeout, v.max, v.def)
		}
	}
	if d.BusyTimeoutBackground < d.BusyTimeout {
		return fmt.Errorf("config: database.busy_timeout_background %s is shorter than database.busy_timeout %s (defaults: %s and %s)",
			d.BusyTimeoutBackground, d.BusyTimeout, DefaultBusyTimeoutBackground, DefaultBusyTimeout)
	}
	return nil
}

// MaxMessageBytesLimit ist Standard und Obergrenze von
// imap.max_message_bytes: Größere Nachrichten nimmt auch der Blob-Store
// nicht an (blob.DefaultMaxSize).
const MaxMessageBytesLimit int64 = 256 << 20

// MinMessageBytes ist der kleinste erlaubte Wert von
// imap.max_message_bytes (1 MiB): Darunter fiele schon gewöhnliche Post
// ohne Anhang heraus; ein Tippfehler (etwa 256 statt 256 MiB) soll nicht
// still fast jede Nachricht überspringen.
const MinMessageBytes int64 = 1 << 20

// Secrets wählt, wo Zugangsdaten liegen.
type Secrets struct {
	Backend string `toml:"backend"`
}

// Paths sind die aufgelösten Pfade einer Instanz.
type Paths struct {
	ConfigFile   string `json:"config_file"`
	ConfigExists bool   `json:"config_exists"`
	DataDir      string `json:"data_dir"`
	Database     string `json:"database"`
	Blobs        string `json:"blobs"`
	Log          string `json:"log"`
	SecretsDir   string `json:"secrets_dir"`
	// AttachDir: aufgelöster [paths] attach_dir (absolut).
	AttachDir string `json:"attach_dir"`
	// ExportDir: aufgelöster [paths] export_dir (absolut).
	ExportDir string `json:"export_dir"`
}

// ConfigPath liefert den Pfad der Konfigurationsdatei: POSTKAUZ_CONFIG, sonst
// <Konfigurationsordner des Betriebssystems>/postkauz/config.toml.
func ConfigPath() (string, error) {
	if p := os.Getenv(EnvConfig); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("config: no config directory: %w", err)
	}
	return filepath.Join(dir, brand.ConfigDir, "config.toml"), nil
}

// DefaultDataDir liefert das Standard-Datenverzeichnis des Betriebssystems:
//
//	Linux/BSD: $XDG_DATA_HOME/postkauz, sonst ~/.local/share/postkauz
//	Windows:   %LOCALAPPDATA%\postkauz (lokal, nicht „Roaming“: wird nicht synchronisiert)
//	macOS:     ~/Library/Application Support/postkauz
func DefaultDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, brand.ConfigDir), nil
		}
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Application Support", brand.ConfigDir), nil
	default:
		if d := os.Getenv("XDG_DATA_HOME"); d != "" && filepath.IsAbs(d) {
			return filepath.Join(d, brand.ConfigDir), nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("config: no home directory: %w", err)
	}
	return filepath.Join(home, ".local", "share", brand.ConfigDir), nil
}

// Load liest die Konfigurationsdatei (falls vorhanden), wendet
// Umgebungsvariablen und Standards an und bestimmt die Pfade. Unbekannte
// Schlüssel in der Datei sind ein Fehler (Tippfehler sollen auffallen);
// ein Fehler nur in [http] ist es erst für mcp --http (Config.HTTPErr).
func Load() (Config, Paths, error) { return LoadWith(LoadOptions{}) }

// LoadOptions übersteuert die Pfade für einen Aufruf (globale Flags
// --profile, --config, --data-dir). Leere Felder = nicht gesetzt.
type LoadOptions struct {
	// Profile: getrennte Instanz (siehe LoadProfile).
	Profile string
	// ConfigFile ersetzt POSTKAUZ_CONFIG bzw. den Standardpfad der
	// Konfigurationsdatei (gleiche Bedeutung, höhere Priorität).
	ConfigFile string
	// DataDir ersetzt POSTKAUZ_DATA_DIR (gleiche Bedeutung, höhere
	// Priorität; mit Profil also <DataDir>/profiles/<name>).
	DataDir string
}

// ProfileRE: erlaubte Profilnamen (wie Kontonamen).
var ProfileRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// LoadProfile ist Load für eine getrennte Instanz (--profile): Konfiguration
// und Daten liegen in einem Unterordner profiles/<name> des normalen
// Konfigurations- bzw. Datenordners (auch unter POSTKAUZ_CONFIG und
// POSTKAUZ_DATA_DIR). data_dir in der Profil-Konfiguration ersetzt den
// Datenordner ganz. Leerer Name = ohne Profil.
func LoadProfile(profile string) (Config, Paths, error) {
	return LoadWith(LoadOptions{Profile: profile})
}

// LoadWith ist Load mit Übersteuerung durch die Kommandozeile. Damit kann
// eine geplante Aufgabe (Windows-Aufgabenplanung, systemd) genau das
// Datenverzeichnis und die Konfigurationsdatei benutzen, die `doctor` im
// interaktiven Fenster gezeigt hat (A7, Befund D3.3c).
func LoadWith(opts LoadOptions) (Config, Paths, error) {
	var cfg Config
	var p Paths
	profile := opts.Profile
	if profile != "" && !ProfileRE.MatchString(profile) {
		return cfg, p, fmt.Errorf("config: invalid profile name %q: use lowercase letters, digits and '-' (max 63)", profile)
	}
	path := opts.ConfigFile
	if path == "" {
		var err error
		if path, err = ConfigPath(); err != nil {
			return cfg, p, err
		}
	}
	if !filepath.IsAbs(path) {
		abs, err := filepath.Abs(path)
		if err != nil {
			return cfg, p, err
		}
		path = abs
	}
	// Clean auch absolut: ein abschließender Trenner (C:\x\) zerstört unter
	// Windows das Quoting in der Kommandozeile einer Aufgabe (Gegenprüfung A7).
	path = filepath.Clean(path)
	if profile != "" {
		path = filepath.Join(filepath.Dir(path), "profiles", profile, "config.toml")
	}
	p.ConfigFile = path
	// [http] als toml.Primitive lesen und gesondert dekodieren: Ein
	// falscher Typ dort (max_requests_per_minute = "60") hält nur
	// mcp --http auf (HTTPErr), nicht jedes Kommando (zweite Nachbesserung
	// T5, Punkt 5a). Syntaxfehler der Datei bleiben global.
	var fc fileConfig
	md, err := toml.DecodeFile(path, &fc)
	cfg = fc.Config
	if err == nil && md.IsDefined("http") {
		if herr := md.PrimitiveDecode(fc.HTTP, &cfg.HTTP); herr != nil {
			cfg.HTTP = HTTP{}
			cfg.HTTPErr = fmt.Errorf("config: %s: [http]: %w", path, herr)
		}
	}
	if err == nil && md.IsDefined("remote") {
		if rerr := md.PrimitiveDecode(fc.Remote, &cfg.Remote); rerr != nil {
			cfg.Remote = nil
			cfg.RemoteErr = fmt.Errorf("config: %s: [remote]: %w", path, rerr)
		} else if rerr := checkRemotes(cfg.Remote); rerr != nil {
			cfg.RemoteErr = fmt.Errorf("config: %s: %w", path, rerr)
		}
	}
	switch {
	case err == nil:
		p.ConfigExists = true
		if und := md.Undecoded(); len(und) > 0 {
			// Unbekannte Schlüssel nur unter [http] halten allein mcp --http
			// auf (HTTPErr); jeder andere hält jedes Kommando auf.
			var keys, httpKeys, remoteKeys []string
			for _, k := range und {
				switch {
				case len(k) > 0 && k[0] == "http":
					httpKeys = append(httpKeys, k.String())
				case len(k) > 0 && k[0] == "remote":
					remoteKeys = append(remoteKeys, k.String())
				default:
					keys = append(keys, k.String())
				}
			}
			if len(keys) > 0 {
				keys = append(keys, httpKeys...)
				keys = append(keys, remoteKeys...)
				sort.Strings(keys)
				return cfg, p, fmt.Errorf("config: %s: unknown keys: %s", path, strings.Join(keys, ", "))
			}
			sort.Strings(httpKeys)
			if cfg.HTTPErr == nil && len(httpKeys) > 0 {
				cfg.HTTPErr = fmt.Errorf("config: %s: unknown keys: %s", path, strings.Join(httpKeys, ", "))
			}
			sort.Strings(remoteKeys)
			if cfg.RemoteErr == nil && len(remoteKeys) > 0 {
				cfg.RemoteErr = fmt.Errorf("config: %s: unknown keys: %s", path, strings.Join(remoteKeys, ", "))
			}
		}
	case errors.Is(err, fs.ErrNotExist):
		// keine Datei: Standards
	default:
		return cfg, p, fmt.Errorf("config: %s: %w", path, err)
	}

	fileDataDir := cfg.DataDir
	overridden := false
	if d := os.Getenv(EnvDataDir); d != "" {
		cfg.DataDir, overridden = d, true
	}
	if opts.DataDir != "" {
		cfg.DataDir, overridden = opts.DataDir, true
	}
	if b := os.Getenv(EnvSecretsBackend); b != "" {
		cfg.Secrets.Backend = b
	}
	if cfg.Secrets.Backend == "" {
		cfg.Secrets.Backend = BackendAuto
	}
	switch cfg.Secrets.Backend {
	case BackendAuto, BackendKeyring, BackendInsecureFile:
	default:
		return cfg, p, fmt.Errorf("config: secrets.backend %q is invalid (expected auto, keyring or insecure-file)", cfg.Secrets.Backend)
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}
	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return cfg, p, fmt.Errorf("config: log_level %q is invalid (expected debug, info, warn or error)", cfg.LogLevel)
	}
	if cfg.IMAP.CommandTimeout < 0 || cfg.IMAP.CommandMaxDuration < 0 {
		return cfg, p, fmt.Errorf("config: imap timeouts must not be negative")
	}
	if cfg.IMAP.CommandTimeout != 0 && cfg.IMAP.CommandTimeout < time.Second {
		return cfg, p, fmt.Errorf("config: imap.command_timeout %s is too short (at least 1s)", cfg.IMAP.CommandTimeout)
	}
	if cfg.IMAP.CommandMaxDuration != 0 && cfg.IMAP.CommandMaxDuration < cfg.IMAP.CommandTimeout {
		return cfg, p, fmt.Errorf("config: imap.command_max_duration %s is shorter than imap.command_timeout %s",
			cfg.IMAP.CommandMaxDuration, cfg.IMAP.CommandTimeout)
	}
	if v := cfg.IMAP.MaxMessageBytes; v != 0 && (v < MinMessageBytes || v > MaxMessageBytesLimit) {
		return cfg, p, fmt.Errorf("config: imap.max_message_bytes %d is out of range (%d to %d; 0 = default)", v, MinMessageBytes, MaxMessageBytesLimit)
	}
	if err := checkDatabase(&cfg.Database, func(k string) bool { return md.IsDefined("database", k) }); err != nil {
		return cfg, p, err
	}
	// [approval] ttl ist der neue Name für [draft] approval_ttl (E3); beide
	// verschieden gesetzt ist mehrdeutig.
	if a, d := cfg.Approval.TTL, cfg.Draft.ApprovalTTL; a != 0 && d != 0 && a != d {
		return cfg, p, fmt.Errorf("config: approval.ttl and draft.approval_ttl are both set and differ; keep only approval.ttl")
	} else if a != 0 {
		cfg.Draft.ApprovalTTL = a
	}
	if err := checkDraft(&cfg.Draft); err != nil {
		return cfg, p, err
	}
	if err := checkExtract(&cfg.Extract); err != nil {
		return cfg, p, err
	}
	if err := checkRetention(&cfg); err != nil {
		return cfg, p, err
	}
	if cfg.HTTPErr == nil {
		cfg.HTTPErr = CheckHTTP(&cfg.HTTP)
	}
	cfg.Approval.TTL = cfg.Draft.ApprovalTTL
	if cfg.DataDir == "" {
		var err error
		if cfg.DataDir, err = DefaultDataDir(); err != nil {
			return cfg, p, err
		}
	}
	if profile != "" && (fileDataDir == "" || overridden) {
		cfg.DataDir = filepath.Join(cfg.DataDir, "profiles", profile)
	}
	if !filepath.IsAbs(cfg.DataDir) {
		abs, err := filepath.Abs(cfg.DataDir)
		if err != nil {
			return cfg, p, err
		}
		cfg.DataDir = abs
	}
	cfg.DataDir = filepath.Clean(cfg.DataDir)
	p.DataDir = cfg.DataDir
	p.Database = filepath.Join(p.DataDir, brand.Name+".db")
	p.Blobs = filepath.Join(p.DataDir, "blobs")
	p.Log = filepath.Join(p.DataDir, brand.Name+".log")
	p.SecretsDir = filepath.Join(p.DataDir, "insecure-secrets")
	p.AttachDir = filepath.Join(p.DataDir, DefaultAttachDirName)
	if d := strings.TrimSpace(cfg.Paths.AttachDir); d != "" {
		if !filepath.IsAbs(d) {
			d = filepath.Join(p.DataDir, d)
		}
		p.AttachDir = filepath.Clean(d)
	}
	cfg.Paths.AttachDir = p.AttachDir
	p.ExportDir = filepath.Join(p.DataDir, DefaultExportDirName)
	if d := strings.TrimSpace(cfg.Paths.ExportDir); d != "" {
		if !filepath.IsAbs(d) {
			d = filepath.Join(p.DataDir, d)
		}
		p.ExportDir = filepath.Clean(d)
	}
	cfg.Paths.ExportDir = p.ExportDir
	return cfg, p, nil
}

// checkDraft prüft [draft] und setzt die Standards.
func checkDraft(d *Draft) error {
	switch {
	case d.ApprovalTTL == 0:
		d.ApprovalTTL = DefaultApprovalTTL
	case d.ApprovalTTL < MinApprovalTTL || d.ApprovalTTL > MaxApprovalTTL:
		return fmt.Errorf("config: draft.approval_ttl %s is out of range (%s to %s; 0 = default %s)", d.ApprovalTTL, MinApprovalTTL, MaxApprovalTTL, DefaultApprovalTTL)
	}
	switch v := d.MaxAttachmentBytes; {
	case v == 0:
		d.MaxAttachmentBytes = DefaultMaxAttachmentBytes
	case v < 1 || v > MaxAttachmentBytesLimit:
		return fmt.Errorf("config: draft.max_attachment_bytes %d is out of range (1 to %d; 0 = default %d)", v, MaxAttachmentBytesLimit, DefaultMaxAttachmentBytes)
	}
	d.Mailbox = strings.TrimSpace(d.Mailbox)
	if strings.ContainsAny(d.Mailbox, "\r\n\x00") {
		return fmt.Errorf("config: draft.mailbox contains a line break")
	}
	if d.QuoteLine == "" {
		d.QuoteLine = DefaultQuoteLine
	}
	if strings.ContainsAny(d.QuoteLine, "\r\n") {
		return fmt.Errorf("config: draft.quote_line must be one line")
	}
	if !d.CopyGoneAfter.set && !d.CopyGoneAfter.Off && d.CopyGoneAfter.Value == 0 {
		d.CopyGoneAfter.Value = DefaultCopyGoneAfter // Schlüssel fehlt: 24h
	}
	switch strings.TrimSpace(d.PreviousCopies) {
	case "", PreviousCopiesTrash:
		d.PreviousCopies = PreviousCopiesTrash
	case PreviousCopiesKeep:
		d.PreviousCopies = PreviousCopiesKeep
	default:
		return fmt.Errorf(`config: draft.previous_copies %q is not valid: use "trash" (default) or "keep"`, d.PreviousCopies)
	}
	rest := strings.NewReplacer("{date}", "", "{date_numeric}", "", "{from}", "").Replace(d.QuoteLine)
	if strings.ContainsAny(rest, "{}") {
		return fmt.Errorf("config: draft.quote_line knows only the placeholders {date}, {date_numeric} and {from}")
	}
	if err := checkDenyList("attach_deny_dirs", d.AttachDenyDirs, false); err != nil {
		return err
	}
	return checkDenyList("attach_deny_files", d.AttachDenyFiles, true)
}

// checkDenyList prüft eine Erweiterung der Anhang-Sperre (A08): je Eintrag
// ein einzelner Ordner- bzw. Dateiname (Muster), nicht leer, ohne
// Pfadtrenner und ohne „..“. Dieselben Regeln prüft
// compose.NewAttachGuard noch einmal.
func checkDenyList(key string, list []string, pattern bool) error {
	const hint = "give a single folder or file name such as \"Steuer\" or \"*.xlsm\"; the list only adds to the built-in rules"
	for i, e := range list {
		v := strings.TrimSpace(e)
		switch {
		case v == "":
			return fmt.Errorf("config: draft.%s[%d] is empty; %s", key, i, hint)
		case strings.ContainsAny(v, `/\`):
			return fmt.Errorf("config: draft.%s[%d] %q contains a path separator; %s", key, i, e, hint)
		case strings.Contains(v, ".."):
			return fmt.Errorf("config: draft.%s[%d] %q contains \"..\"; %s", key, i, e, hint)
		case strings.ContainsAny(v, "\x00\r\n"):
			return fmt.Errorf("config: draft.%s[%d] contains a control character; %s", key, i, hint)
		}
		if pattern {
			if _, err := path.Match(strings.ToLower(v), ""); err != nil {
				return fmt.Errorf("config: draft.%s[%d] %q is not a valid pattern (* and ? as in \"*.xlsm\"); %s", key, i, e, hint)
			}
		}
	}
	return nil
}

// checkRetention prüft [retention] und [audit] retain und setzt die
// Standards (T3, E8, A11).
func checkRetention(cfg *Config) error {
	switch v := cfg.Retention.BlobGCMinAge.D(); {
	case v == 0:
		cfg.Retention.BlobGCMinAge = Duration(DefaultBlobGCMinAge)
	case v < MinBlobGCMinAge:
		return fmt.Errorf("config: retention.blob_gc_min_age %s is too short (at least %s; 0 = default %s)", v, MinBlobGCMinAge, DefaultBlobGCMinAge)
	}
	switch v := cfg.Audit.Retain.D(); {
	case v == 0:
		cfg.Audit.Retain = Duration(DefaultAuditRetain)
	case v < MinAuditRetain:
		return fmt.Errorf("config: audit.retain %s is too short (at least 1d; 0 = default 365d)", v)
	}
	return nil
}

// EnsureDataDir legt das Datenverzeichnis nur für den Nutzer lesbar an
// (0700, docs/sicherheit.md, Abschnitt 10). Ein schon vorhandenes
// Verzeichnis mit weiteren Rechten verschärft RestrictPermissions.
func EnsureDataDir(p Paths) error {
	if err := os.MkdirAll(p.DataDir, 0o700); err != nil {
		return fmt.Errorf("config: data directory: %w", err)
	}
	return nil
}

// chmod und euid sind in Tests ersetzbar (ein Fehler bzw. ein fremder
// Besitzer lässt sich sonst als Besitzer kaum auslösen).
var (
	chmod = os.Chmod
	euid  = os.Geteuid
)

// PermChange meldet eine Verschärfung durch RestrictPermissions: vorher
// (Old) und nachher (New), oder den Fehler, an dem sie scheiterte. Skip
// nennt den Grund, aus dem der Pfad bewusst nicht geändert wurde
// (symlink | foreign_owner); der Aufrufer schreibt dann eine Warnung ins
// Log.
type PermChange struct {
	Path string
	Old  fs.FileMode
	New  fs.FileMode
	Err  error
	Skip string
}

// permBits sind die Rechte samt Sonderbits (Setuid, Setgid, Sticky), wie
// os.Chmod sie setzt.
const permBits = fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky

// RestrictPermissions nimmt Datenverzeichnis und Log die Rechte für Gruppe
// und andere (Datenverzeichnis danach 0700, Log 0600; A02 A3, Frage 6c).
// Die Datenbank setzt store.Open selbst auf 0600. Rechte des Besitzers und
// Sonderbits (etwa Setgid eines Verzeichnisses) bleiben, wie sie sind; nur
// die Bits für Gruppe und andere fallen weg. Ein Symlink (das Ziel kann ein
// fremdes, geteiltes Verzeichnis sein) und ein Pfad, der einem anderen
// Nutzer gehört, bleiben unverändert (Skip; Lstat, folgt keinem Symlink).
// Unter Windows gilt der Profilordner, dort geschieht nichts. Fehler
// brechen nichts ab: Der Aufrufer schreibt sie als Warnung ins Log (doctor
// --secrets meldet die Rechte dann als fail).
func RestrictPermissions(p Paths) []PermChange {
	if runtime.GOOS == "windows" {
		return nil
	}
	var out []PermChange
	for _, path := range []string{p.DataDir, p.Log} {
		if path == "" {
			continue
		}
		fi, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			out = append(out, PermChange{Path: path, Err: err})
			continue
		}
		if fi.Mode()&fs.ModeSymlink != 0 {
			// Nie dem Symlink folgen; warnen nur, wenn das Ziel zu offen ist.
			if t, err := os.Stat(path); err == nil && t.Mode().Perm()&0o077 != 0 {
				m := t.Mode() & permBits
				out = append(out, PermChange{Path: path, Old: m, New: m, Skip: "symlink"})
			}
			continue
		}
		mode := fi.Mode() & permBits
		if mode.Perm()&0o077 == 0 {
			continue
		}
		c := PermChange{Path: path, Old: mode, New: mode &^ 0o077}
		if uid, ok := fileOwner(fi); ok && uid != euid() {
			c.Skip, c.New = "foreign_owner", c.Old
			out = append(out, c)
			continue
		}
		c.Err = chmod(path, c.New)
		out = append(out, c)
	}
	return out
}

// OctalMode schreibt Rechte samt Sonderbits wie chmod (z. B. "2700").
func OctalMode(m fs.FileMode) string {
	v := uint32(m.Perm())
	if m&fs.ModeSetuid != 0 {
		v |= 0o4000
	}
	if m&fs.ModeSetgid != 0 {
		v |= 0o2000
	}
	if m&fs.ModeSticky != 0 {
		v |= 0o1000
	}
	return fmt.Sprintf("%04o", v)
}

// cloudMarkers sind Namensteile typischer Cloud-Sync-Ordner. SQLite im
// WAL-Modus und Synchronisierung vertragen sich nicht (datenmodell.md).
var cloudMarkers = []string{"onedrive", "dropbox", "google drive", "googledrive", "icloud", "mobile documents", "nextcloud", "owncloud", "pcloud"}

// CloudSyncWarning liefert einen Hinweis, wenn der Pfad nach einem
// Cloud-synchronisierten Ordner aussieht, sonst "".
func CloudSyncWarning(path string) string {
	low := strings.ToLower(filepath.ToSlash(path))
	for _, m := range cloudMarkers {
		if strings.Contains(low, m) {
			return fmt.Sprintf("data directory looks like a cloud-synced folder (%q); move it, SQLite in WAL mode gets corrupted by sync tools", m)
		}
	}
	return ""
}
