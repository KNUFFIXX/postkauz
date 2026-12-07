package ops

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/mailaddr"
	"github.com/KNUFFIXX/postkauz/internal/oauth"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/provider"
	"github.com/KNUFFIXX/postkauz/internal/secrets"
	"github.com/KNUFFIXX/postkauz/internal/store"
	"github.com/KNUFFIXX/postkauz/internal/timefmt"
)

// AccountInfo ist die Ausgabe von accounts.list je Konto. Enthält nie
// Zugangsdaten.
type AccountInfo struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Provider    string `json:"provider"`
	LastSyncAt  string `json:"last_sync_at,omitempty"` // RFC 3339, UTC
	UnreadTotal int    `json:"unread_total"`
	// Aliases: weitere eigene Adressen (accounts.set; S2.0/A6).
	Aliases []string `json:"aliases"`
}

// AccountDetail beschreibt ein Konto ausführlich (accounts.add). Statt des
// Passworts steht nur, woher es kommt (secret_source) und unter welchem
// Verweis es liegt.
type AccountDetail struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	Email              string `json:"email"`
	Provider           string `json:"provider"`
	Host               string `json:"host"`
	Port               int    `json:"port"`
	TLS                string `json:"tls"`
	Username           string `json:"username"`
	AuthType           string `json:"auth_type"`
	CredentialRef      string `json:"credential_ref"`
	SecretSource       string `json:"secret_source"`
	InsecureTestServer bool   `json:"insecure_test_server"`
	Status             string `json:"status"`
	// ClientID und Tenant: öffentlicher OAuth2-Client (nur auth_type
	// oauth2, S3.7); kein Geheimnis.
	ClientID string `json:"client_id,omitempty"`
	Tenant   string `json:"tenant,omitempty"`
}

// AccountRepo ist der Teil des Stores, den die Kontenoperationen brauchen.
type AccountRepo interface {
	ListAccounts(ctx context.Context) ([]store.AccountSummary, error)
	AccountByName(ctx context.Context, name string) (store.Account, error)
	CreateAccount(ctx context.Context, a store.Account) (int64, error)
	DeleteAccount(ctx context.Context, id int64) error
	// RemoveAccount und OpenWork: Entfernen mit Prüfung auf offene Entwürfe
	// und Aktionen (A14).
	RemoveAccount(ctx context.Context, id int64, force bool) error
	OpenWork(ctx context.Context, accountID int64) (drafts, actions int, err error)
	CountMessages(ctx context.Context, accountID int64) (int, error)
	UpdateAccountProbe(ctx context.Context, id int64, capabilities, status, lastError string) error
	// SetAccountStatus setzt Status und letzten Fehler ohne die Fähigkeiten
	// (sync --watch --all nach einem Anmeldefehler, V10).
	SetAccountStatus(ctx context.Context, id int64, status, lastError string) error
	// ClearAccountError setzt Status error zurück auf ok (erste
	// erfolgreiche Runde unter --all; Nachprüfung zu fd70f19, Punkt 3).
	ClearAccountError(ctx context.Context, id int64) (bool, error)
	// DataDirID ist die Kennung des Datenverzeichnisses im
	// Schlüsselbund-Verweis (S2.0/A2).
	DataDirID(ctx context.Context) (string, error)
	// SetAccountAliases ersetzt die weiteren eigenen Adressen (S2.0/A6).
	SetAccountAliases(ctx context.Context, id int64, aliases []string) error
	// SetCredentialRef stellt den Schlüsselbund-Verweis um (S2.0/A2,
	// accounts.set mit neuem Passwort, Entscheid 36).
	SetCredentialRef(ctx context.Context, id int64, ref string) error
	// SetAccountDraftsMailbox setzt den Entwürfe-Ordner (A5.1, T2).
	SetAccountDraftsMailbox(ctx context.Context, id int64, path string) error
}

// ProbeMailbox ist ein Ordner im Ergebnis von accounts.test.
type ProbeMailbox struct {
	Path string `json:"path"`
	Role string `json:"role"`
}

// ProbeResult ist das Ergebnis einer Verbindungsprüfung.
type ProbeResult struct {
	Capabilities []string       `json:"capabilities"`
	SyncStrategy string         `json:"sync_strategy"`
	Mailboxes    []ProbeMailbox `json:"mailboxes"`
	// CapabilitiesJSON ist provider.Capabilities als JSON für accounts.capabilities.
	CapabilitiesJSON string `json:"-"`
	// AuthMechanism: LOGIN, OAUTHBEARER oder XOAUTH2 (S3.7).
	AuthMechanism string `json:"auth_mechanism,omitempty"`
}

// AccountProber meldet sich an einem Konto an und liest Fähigkeiten und
// Ordner, ohne etwas zu verändern. Implementierung: internal/provider/imap.
type AccountProber interface {
	Probe(ctx context.Context, a store.Account, cred provider.Credential) (ProbeResult, error)
}

// InputError ist eine ungültige Eingabe (CLI: Exit-Code 2).
type InputError struct{ Msg string }

func (e *InputError) Error() string { return e.Msg }

func inputErr(format string, args ...any) error {
	return &InputError{Msg: fmt.Sprintf(format, args...)}
}

// decodeInput liest die Eingabe streng (unbekannte Felder sind ein Fehler).
func decodeInput(raw json.RawMessage, v any) error {
	if len(raw) == 0 {
		raw = json.RawMessage(`{}`)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		// Die Meldung von encoding/json nennt unbekannte Feldnamen und Teile
		// der Eingabe; sie kommt weder in Fehler noch ins Log (B1).
		return inputErr("invalid input: does not match the input schema of the operation")
	}
	return nil
}

// AccountNameRE: Kleinbuchstaben, Ziffern, Bindestrich. Kein Unterstrich,
// damit die Umgebungsvariable POSTKAUZ_PASSWORD_<NAME> eindeutig bleibt.
var AccountNameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

func validAccountName(name string) error {
	if !AccountNameRE.MatchString(name) {
		return inputErr("invalid account name: use lowercase letters, digits and '-' (max 63)")
	}
	return nil
}

// redactAccountInput: Feldnamen und Kontoname, nie Werte wie Host oder Nutzer.
func redactAccountInput(raw json.RawMessage) (json.RawMessage, []string) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return json.RawMessage(`{"invalid_input":true}`), nil
	}
	var targets []string
	var name string
	if v, ok := m["name"]; ok && json.Unmarshal(v, &name) == nil && AccountNameRE.MatchString(name) {
		targets = []string{"account:" + name}
	}
	b, _ := json.Marshal(redactFields(m))
	return b, targets
}

// inputFieldNames ist die Menge aller Feldnamen der obersten Ebene in den
// Eingabeschemas des Katalogs (einmal berechnet). Nur solche Namen kommen
// ins Audit; sie stammen aus dem Schema, nicht vom Aufrufer (K1).
// (Kein Paket-Initialisierer: Catalog verweist über die Redact-Funktionen
// zurück hierher.)
var (
	inputFieldsOnce sync.Once
	inputFields     map[string]bool
)

func inputFieldNames() map[string]bool {
	inputFieldsOnce.Do(func() {
		known := map[string]bool{}
		for _, op := range Catalog(Deps{}) {
			var s struct {
				Properties map[string]json.RawMessage `json:"properties"`
			}
			if json.Unmarshal(op.InputSchema, &s) == nil {
				for k := range s.Properties {
					known[k] = true
				}
			}
		}
		inputFields = known
	})
	return inputFields
}

// redactFields liefert die Parameter eines Audit-Eintrags mit den
// genannten Feldnamen: nur bekannte (sortiert); unbekannte nur gezählt
// (unknown_fields). Ein Schlüssel der Eingabe stammt vom Aufrufer und
// kann Inhalt tragen; ins Audit kommt er deshalb nie (Gegenprüfung S2.3, K1).
func redactFields(m map[string]json.RawMessage) map[string]any {
	known := inputFieldNames()
	fields := make([]string, 0, len(m))
	unknown := 0
	for k := range m {
		if known[k] {
			fields = append(fields, k)
		} else {
			unknown++
		}
	}
	sort.Strings(fields)
	params := map[string]any{"fields": fields}
	if unknown > 0 {
		params["unknown_fields"] = unknown
	}
	return params
}

const accountNameSchema = `{
  "type": "object",
  "properties": {"name": {"type": "string", "pattern": "^[a-z0-9][a-z0-9-]{0,62}$"}},
  "required": ["name"],
  "additionalProperties": false
}`

// --- accounts.list ---------------------------------------------------------

// AccountsList listet die Konten aus der Datenbank (R0, idempotent).
func AccountsList(repo AccountRepo) Operation {
	return Operation{
		Name:       "accounts.list",
		Scope:      policy.ScopeMailRead,
		Risk:       policy.R0,
		Idempotent: true,
		Summary:    "List configured accounts with their sync state.",
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "accounts": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "id": {"type": "integer"},
          "name": {"type": "string"},
          "email": {"type": "string"},
          "provider": {"type": "string"},
          "last_sync_at": {"type": "string", "format": "date-time"},
          "unread_total": {"type": "integer"},
          "aliases": {"type": "array", "items": {"type": "string"}}
        },
        "required": ["id", "name", "email", "provider", "unread_total", "aliases"]
      }
    }
  },
  "required": ["accounts"]
}`),
		Handler: func(ctx context.Context, call Call) (any, error) {
			if err := decodeInput(call.Input, &struct{}{}); err != nil {
				return nil, err
			}
			list, err := repo.ListAccounts(ctx)
			if err != nil {
				return nil, err
			}
			out := AccountsListOutput{Accounts: []AccountInfo{}} // JSON: [] statt null
			for _, a := range list {
				info := AccountInfo{ID: a.ID, Name: a.Name, Email: a.Email, Provider: a.Provider, UnreadTotal: a.UnreadTotal,
					Aliases: a.Aliases}
				if info.Aliases == nil {
					info.Aliases = []string{}
				}
				if !a.LastSyncAt.IsZero() {
					info.LastSyncAt = timefmt.Format(a.LastSyncAt.UTC(), time.RFC3339)
				}
				out.Accounts = append(out.Accounts, info)
			}
			return out, nil
		},
	}
}

// AccountsListOutput ist die Ausgabe von accounts.list.
type AccountsListOutput struct {
	Accounts []AccountInfo `json:"accounts"`
}

// --- accounts.add ----------------------------------------------------------

// AccountsAddInput ist die Eingabe von accounts.add. Das Passwort steht
// nicht hier, sondern in Call.Secret.
type AccountsAddInput struct {
	Name               string `json:"name"`
	Email              string `json:"email,omitempty"`
	Host               string `json:"host"`
	Port               int    `json:"port"`
	TLS                string `json:"tls"`
	Username           string `json:"username"`
	AuthType           string `json:"auth_type,omitempty"`
	InsecureTestServer bool   `json:"insecure_test_server,omitempty"`
	// PasswordFromEnv: Das Passwort steht in der Umgebungsvariable
	// POSTKAUZ_PASSWORD_<NAME> und wird nicht gespeichert (Server, Docker).
	PasswordFromEnv bool `json:"password_from_env,omitempty"`
	// ClientID und Tenant: öffentlicher OAuth2-Client des Nutzers (nur mit
	// auth_type oauth2, S3.7, E11). Tenant: common (Standard), consumers,
	// organizations oder eine Mandanten-ID.
	ClientID string `json:"client_id,omitempty"`
	Tenant   string `json:"tenant,omitempty"`
}

// AccountsAddOutput ist die Ausgabe von accounts.add.
type AccountsAddOutput struct {
	Account AccountDetail `json:"account"`
	DryRun  bool          `json:"dry_run"`
}

// IsLoopbackHost meldet, ob host auf den eigenen Rechner zeigt.
func IsLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (in *AccountsAddInput) normalize() error {
	if err := validAccountName(in.Name); err != nil {
		return err
	}
	in.Host = strings.TrimSpace(in.Host)
	if in.Host == "" || strings.ContainsAny(in.Host, " /\\@") {
		return inputErr("invalid host: give a host name or IP address, without spaces, '/', '\\' or '@'")
	}
	if in.Port < 1 || in.Port > 65535 {
		return inputErr("invalid port %d", in.Port)
	}
	if strings.TrimSpace(in.Username) == "" {
		return inputErr("username is required")
	}
	switch in.TLS {
	case "tls", "starttls":
	case "none":
		if !in.InsecureTestServer {
			return inputErr("tls=none sends the password in plain text; only allowed with insecure_test_server for a local test server")
		}
	default:
		return inputErr("invalid tls mode (expected tls, starttls or none)")
	}
	if in.InsecureTestServer && !IsLoopbackHost(in.Host) {
		return inputErr("insecure_test_server is only allowed for localhost test servers (localhost, 127.0.0.1, ::1)")
	}
	if in.AuthType == "" {
		in.AuthType = "password"
	}
	switch in.AuthType {
	case "password", "app_password":
		if in.ClientID != "" || in.Tenant != "" {
			return inputErr("client_id and tenant only apply with auth_type oauth2")
		}
	case AuthOAuth2:
		if in.PasswordFromEnv {
			return inputErr("auth_type oauth2 uses no password; password_from_env does not apply")
		}
		if in.Tenant == "" {
			in.Tenant = oauth.DefaultTenant
		}
		if in.ClientID == "" {
			return inputErr("auth_type oauth2 needs client_id: the Application (client) ID of your own app registration (see docs/betrieb_microsoft.md)")
		}
		if err := (oauth.Client{ClientID: in.ClientID, Tenant: in.Tenant}).Validate(); err != nil {
			return inputErr("%s", err.Error())
		}
	default:
		return inputErr("invalid auth_type (expected password, app_password or oauth2)")
	}
	if in.Email == "" && strings.Contains(in.Username, "@") {
		in.Email = in.Username
	}
	return nil
}

// AccountsAdd legt ein Konto an; das Passwort landet im Schlüsselbund (bzw.
// dem gewählten Speicher), in der Datenbank nur der Verweis. R1, Scope admin.
// ms liefert die Anmeldeadressen für OAuth2-Konten (insecure-file nur mit
// lokalem Fake-AS, Gegenprüfung T4 K3).
func AccountsAdd(repo AccountRepo, sec secrets.Store, ms oauth.Microsoft) Operation {
	return Operation{
		Name:    "accounts.add",
		Scope:   policy.ScopeAdmin,
		Risk:    policy.R1,
		Summary: "Add a mail account; the password goes to the OS keyring, never into the database.",
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "pattern": "^[a-z0-9][a-z0-9-]{0,62}$"},
    "email": {"type": "string"},
    "host": {"type": "string"},
    "port": {"type": "integer", "minimum": 1, "maximum": 65535},
    "tls": {"type": "string", "enum": ["tls", "starttls", "none"]},
    "username": {"type": "string"},
    "auth_type": {"type": "string", "enum": ["password", "app_password", "oauth2"]},
    "insecure_test_server": {"type": "boolean"},
    "password_from_env": {"type": "boolean"},
    "client_id": {"type": "string", "description": "oauth2 only: Application (client) ID of your own app registration"},
    "tenant": {"type": "string", "description": "oauth2 only: common (default), consumers, organizations or a tenant id"}
  },
  "required": ["name", "host", "port", "tls", "username"],
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "account": {
      "type": "object",
      "properties": {
        "id": {"type": "integer"}, "name": {"type": "string"}, "email": {"type": "string"},
        "provider": {"type": "string"}, "host": {"type": "string"}, "port": {"type": "integer"},
        "tls": {"type": "string"}, "username": {"type": "string"}, "auth_type": {"type": "string"},
        "credential_ref": {"type": "string"},
        "secret_source": {"type": "string", "enum": ["keyring", "insecure-file", "environment"]},
        "insecure_test_server": {"type": "boolean"}, "status": {"type": "string"},
        "client_id": {"type": "string"}, "tenant": {"type": "string"}
      },
      "required": ["name", "host", "port", "tls", "username", "credential_ref", "secret_source"]
    },
    "dry_run": {"type": "boolean"}
  },
  "required": ["account", "dry_run"]
}`),
		Redact: redactAccountInput,
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in AccountsAddInput
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			if err := in.normalize(); err != nil {
				return nil, err
			}
			dirID, err := repo.DataDirID(ctx)
			if err != nil {
				return nil, err
			}
			ref := secrets.AccountRef(dirID, in.Name)
			if _, err := repo.AccountByName(ctx, in.Name); err == nil {
				return nil, fmt.Errorf("%w: %s", store.ErrAccountExists, in.Name)
			} else if !errors.Is(err, store.ErrAccountNotFound) {
				return nil, err
			}
			source := sec.Status().Backend
			oauth2 := in.AuthType == AuthOAuth2
			if oauth2 {
				// Rückfrage R2: nur mit Schlüsselbund (insecure-file nur für
				// lokale Testserver); das Token kommt erst mit account login,
				// hier wird nichts gespeichert.
				if !call.Secret.IsZero() {
					return nil, inputErr("auth_type oauth2 uses no password; sign in with account login after adding the account")
				}
				if _, err := oauthStoreAllowed(sec, in.InsecureTestServer, ms, oauth.Client{ClientID: in.ClientID, Tenant: in.Tenant}); err != nil {
					return nil, err
				}
			} else if in.PasswordFromEnv {
				source = "environment"
				if !call.Secret.IsZero() {
					return nil, inputErr("password_from_env and a password must not be combined")
				}
				if _, err := sec.Get(ref); err != nil {
					return nil, inputErr("password_from_env: neither environment variable nor systemd credential %s is set", secrets.EnvName(ref))
				}
			} else if call.Secret.IsZero() {
				return nil, inputErr("password is required")
			}
			acct := store.Account{Name: in.Name, Email: in.Email, Provider: "imap", Host: in.Host, Port: in.Port,
				TLS: in.TLS, Username: in.Username, AuthType: in.AuthType, CredentialRef: ref,
				InsecureTestServer: in.InsecureTestServer, Status: "new"}
			if oauth2 {
				acct.OAuth = &store.OAuthClient{ClientID: in.ClientID, Tenant: in.Tenant}
			}
			out := AccountsAddOutput{DryRun: call.DryRun, Account: detail(acct, source)}
			if call.DryRun {
				return out, nil
			}
			stored := false
			if !in.PasswordFromEnv && !oauth2 {
				if err := sec.Set(ref, call.Secret); err != nil {
					return nil, err
				}
				stored = true
			}
			id, err := repo.CreateAccount(ctx, acct)
			if err != nil {
				if stored {
					_ = sec.Delete(ref) // kein verwaister Eintrag im Schlüsselbund
				}
				return nil, err
			}
			out.Account.ID = id
			return out, nil
		},
	}
}

func detail(a store.Account, source string) AccountDetail {
	d := AccountDetail{ID: a.ID, Name: a.Name, Email: a.Email, Provider: a.Provider, Host: a.Host, Port: a.Port,
		TLS: a.TLS, Username: a.Username, AuthType: a.AuthType, CredentialRef: a.CredentialRef,
		SecretSource: source, InsecureTestServer: a.InsecureTestServer, Status: a.Status}
	if a.OAuth != nil {
		d.ClientID, d.Tenant = a.OAuth.ClientID, a.OAuth.Tenant
	}
	return d
}

// --- accounts.set ----------------------------------------------------------

// MaxAliases begrenzt die weiteren eigenen Adressen je Konto, gezählt nach
// dem Entfernen von Dubletten und eigenen Adressen. Die Eingabe selbst darf
// mehr Einträge haben, höchstens 200 (maxItems im Schema, Schutz vor
// Riesenlisten); vorher griff maxItems 50 schon vor dem Entfernen.
const MaxAliases = 50

// AccountsSetInput ist die Eingabe von accounts.set. Fehlt ein Feld, bleibt
// der Wert, wie er ist; mindestens ein Feld außer name ist nötig.
type AccountsSetInput struct {
	Name string `json:"name"`
	// Aliases ersetzt die Liste vollständig ([] leert sie).
	Aliases *[]string `json:"aliases,omitempty"`
	// ReplacePassword: Das neue Passwort steht in Call.Secret (CLI:
	// --password-stdin) und ersetzt das gespeicherte (Entscheid 36). Das
	// Passwort selbst steht nie in der Eingabe.
	ReplacePassword bool `json:"replace_password,omitempty"`
	// DraftsMailbox setzt den Entwürfe-Ordner dieses Kontos (A5.1, T2;
	// "" = keiner, dann [draft] mailbox bzw. Rolle drafts).
	DraftsMailbox *string `json:"drafts_mailbox,omitempty"`
}

// AccountsSetOutput ist die Ausgabe von accounts.set. Sie enthält nie ein
// Passwort, nur wohin es geschrieben wurde.
type AccountsSetOutput struct {
	Account string   `json:"account"`
	Aliases []string `json:"aliases"`
	// AliasesChanged: Die Eingabe enthielt aliases.
	AliasesChanged bool `json:"aliases_changed"`
	// DraftsMailbox: Entwürfe-Ordner des Kontos nach dem Aufruf ("" =
	// keiner eigener); DraftsMailboxChanged: Die Eingabe enthielt ihn.
	DraftsMailbox        string `json:"drafts_mailbox"`
	DraftsMailboxChanged bool   `json:"drafts_mailbox_changed"`
	// Password: "" (unverändert) | replaced | would_replace (Trockenlauf).
	Password string `json:"password,omitempty"`
	// CredentialRef und SecretStore: wohin das Passwort ging (Verweis im
	// Schlüsselbund; keyring | insecure-file).
	CredentialRef string `json:"credential_ref,omitempty"`
	SecretStore   string `json:"secret_store,omitempty"`
	// EnvOverride nennt POSTKAUZ_PASSWORD_<NAME>, wenn die Variable gesetzt
	// ist: Sie geht dem gespeicherten Passwort zur Laufzeit vor.
	EnvOverride string `json:"env_override,omitempty"`
	DryRun      bool   `json:"dry_run"`
}

// normalizeAliases prüft die Adressen (RFC 5322, nur die Adresse ohne
// Namen), schreibt sie klein, entfernt Dubletten und die schon eigenen
// Adressen des Kontos (Kontoadresse, Anmeldename; ohne Rücksicht auf
// Groß- und Kleinschreibung, bei Gmail auch auf Punkte, Zusatz ab „+“ und
// googlemail.com, mailaddr.Key; Nachbesserung T3, Punkt 15). Die Grenze
// MaxAliases gilt danach.
func normalizeAliases(in []string, own ...string) ([]string, error) {
	out := []string{}
	seen := mailaddr.NewSet(own...)
	for i, raw := range in {
		s := strings.TrimSpace(raw)
		addr, err := mail.ParseAddress(s)
		if err != nil || addr.Name != "" || addr.Address != s || !strings.Contains(s, "@") {
			// Nie die Adresse selbst nennen (B1), nur ihre Stelle.
			return nil, inputErr("invalid alias (aliases[%d]): give a plain e-mail address such as alias@example.org", i)
		}
		// Nur ASCII klein (mailaddr.Lower): strings.ToLower machte aus dem
		// Kelvin-Zeichen ein „k“ und damit aus einer fremden Adresse eine
		// eigene (zweite Nachbesserung T3, Punkt 9).
		a := mailaddr.Lower(addr.Address)
		if seen.Has(a) {
			continue
		}
		seen[mailaddr.Key(a)] = true
		out = append(out, a)
	}
	if len(out) > MaxAliases {
		return nil, inputErr("too many aliases (%d, at most %d)", len(out), MaxAliases)
	}
	sort.Strings(out)
	return out, nil
}

// redactAccountSet: Feldnamen, Zahl der Aliasse und das Konto als Ziel,
// nie die Adressen.
func redactAccountSet(raw json.RawMessage) (json.RawMessage, []string) {
	params, targets := redactAccountInput(raw)
	var in struct {
		Aliases *[]string `json:"aliases"`
	}
	if json.Unmarshal(raw, &in) == nil && in.Aliases != nil {
		var m map[string]any
		_ = json.Unmarshal(params, &m)
		m["aliases_count"] = len(*in.Aliases)
		params, _ = json.Marshal(m)
	}
	return params, targets
}

// AccountsSet ändert Einstellungen eines Kontos: die weiteren eigenen
// Adressen (Aliasse, S2.0) und seit S2.1 das gespeicherte Passwort
// (Entscheid 36). R1 (lokal), Scope admin, nur für Menschen (A02, E2):
// Kein Schlüssel, auch nicht admin, darf eigene Adressen umdefinieren (sie
// steuern ab S2, wen „Allen antworten" weglässt) oder Zugangsdaten setzen.
//
// Das neue Passwort kommt nur über Call.Secret (nie in der Eingabe, also
// nie im Audit) und geht in den Schlüsselbund bzw. den gewählten Speicher
// unter account/<datadir-id>/<name>; danach wird es zurückgelesen und
// verglichen. Hatte das Konto noch einen anderen Verweis (alter Name von
// vor S2.0, Umzug ausstehend), zeigt es danach auf den neuen; der alte
// Eintrag bleibt unangetastet (ein anderes Datenverzeichnis einer älteren
// Version kann ihn noch nutzen; doctor meldet ihn).
func AccountsSet(repo AccountRepo, sec secrets.Store) Operation {
	return Operation{
		Name:       "accounts.set",
		Scope:      policy.ScopeAdmin,
		Risk:       policy.R1,
		Idempotent: true,
		HumanOnly:  true,
		Summary:    "Change account settings: the further own addresses (aliases), the Drafts folder and the stored password. Human only.",
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "pattern": "^[a-z0-9][a-z0-9-]{0,62}$"},
    "aliases": {"type": "array", "items": {"type": "string"}, "maxItems": 200},
    "replace_password": {"type": "boolean", "description": "replace the stored password with the secret passed separately (CLI: --password-stdin); the password is never part of the input"},
    "drafts_mailbox": {"type": "string", "maxLength": 1000, "description": "Drafts folder of this account (path on the server); empty = [draft] mailbox of the configuration, else the mailbox with role drafts"}
  },
  "required": ["name"],
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "account": {"type": "string"},
    "aliases": {"type": "array", "items": {"type": "string"}},
    "aliases_changed": {"type": "boolean"},
    "drafts_mailbox": {"type": "string"}, "drafts_mailbox_changed": {"type": "boolean"},
    "password": {"type": "string", "enum": ["replaced", "would_replace"]},
    "credential_ref": {"type": "string"},
    "secret_store": {"type": "string"},
    "env_override": {"type": "string"},
    "dry_run": {"type": "boolean"}
  },
  "required": ["account", "aliases", "aliases_changed", "drafts_mailbox", "drafts_mailbox_changed", "dry_run"]
}`),
		Redact: redactAccountSet,
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in AccountsSetInput
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			if err := validAccountName(in.Name); err != nil {
				return nil, err
			}
			switch {
			case in.Aliases == nil && !in.ReplacePassword && in.DraftsMailbox == nil:
				return nil, inputErr("nothing to change: give aliases (an empty list removes them), drafts_mailbox or a new password")
			case in.DraftsMailbox != nil && strings.ContainsAny(*in.DraftsMailbox, "\x00\r\n"):
				return nil, inputErr("drafts_mailbox contains a line break or NUL")
			case in.ReplacePassword && call.Secret.IsZero():
				return nil, inputErr("replace_password needs the new password (CLI: --password-stdin)")
			case !in.ReplacePassword && !call.Secret.IsZero():
				return nil, inputErr("a password was passed without replace_password")
			}
			a, err := repo.AccountByName(ctx, in.Name)
			if err != nil {
				return nil, err
			}
			out := AccountsSetOutput{Account: a.Name, Aliases: a.Aliases, DryRun: call.DryRun, DraftsMailbox: a.DraftsMailbox}
			if in.DraftsMailbox != nil {
				out.DraftsMailbox, out.DraftsMailboxChanged = strings.TrimSpace(*in.DraftsMailbox), true
			}
			if out.Aliases == nil {
				out.Aliases = []string{}
			}
			if in.Aliases != nil {
				if out.Aliases, err = normalizeAliases(*in.Aliases, a.Email, a.Username); err != nil {
					return nil, err
				}
				out.AliasesChanged = true
			}
			if in.ReplacePassword && a.AuthType == AuthOAuth2 {
				return nil, inputErr("account %s signs in with OAuth2 and has no password; sign in again with: account login %s", a.Name, a.Name)
			}
			if in.ReplacePassword {
				dirID, err := repo.DataDirID(ctx)
				if err != nil {
					return nil, err
				}
				out.CredentialRef, out.SecretStore, out.Password = secrets.AccountRef(dirID, a.Name), sec.Status().Backend, "would_replace"
				if _, _, ok, _ := secrets.FromEnvironment(out.CredentialRef); ok {
					out.EnvOverride = secrets.EnvName(out.CredentialRef)
				}
			}
			if call.DryRun {
				return out, nil
			}
			// Erst das Passwort (scheitert eher, z. B. ohne Schlüsselbund),
			// dann die Aliasse: Scheitert das Passwort, ändert sich nichts.
			if in.ReplacePassword {
				if err := replacePassword(ctx, repo, sec, a, out.CredentialRef, call.Secret); err != nil {
					return nil, scrub(err, call.Secret)
				}
				out.Password = "replaced"
			}
			if in.Aliases != nil {
				if err := repo.SetAccountAliases(ctx, a.ID, out.Aliases); err != nil {
					return nil, err
				}
			}
			if in.DraftsMailbox != nil {
				if err := repo.SetAccountDraftsMailbox(ctx, a.ID, out.DraftsMailbox); err != nil {
					return nil, err
				}
			}
			return out, nil
		},
	}
}

// replacePassword schreibt das neue Passwort unter ref, liest es zurück
// (unter der Umgebungsschicht, secrets.Stored) und stellt danach den
// Verweis des Kontos um, falls er noch anders lautet.
func replacePassword(ctx context.Context, repo AccountRepo, sec secrets.Store, a store.Account, ref string, pw secrets.Secret) error {
	base := secrets.Stored(sec)
	if err := base.Set(ref, pw); err != nil {
		return fmt.Errorf("account %s: password not stored: %w", a.Name, err)
	}
	if got, err := base.Get(ref); err != nil || got.Reveal() != pw.Reveal() {
		if err == nil {
			err = errors.New("value differs after writing")
		}
		return fmt.Errorf("account %s: stored password could not be verified (%s): %w", a.Name, ref, err)
	}
	if a.CredentialRef != ref {
		if err := repo.SetCredentialRef(ctx, a.ID, ref); err != nil {
			return fmt.Errorf("account %s: password stored as %s, but the account still points to %s: %w", a.Name, ref, a.CredentialRef, err)
		}
	}
	return nil
}

// --- accounts.remove -------------------------------------------------------

// AccountsRemoveOutput ist die Ausgabe von accounts.remove.
type AccountsRemoveOutput struct {
	Removed       string `json:"removed"`
	DryRun        bool   `json:"dry_run"`
	SecretDeleted bool   `json:"secret_deleted"`
	// SecretKind sagt, was im Schlüsselbund steht: password (Passwort-Konto)
	// oder token (OAuth2-Konto, Refresh-Token samt Teilen; T2 Punkt 7).
	SecretKind string `json:"secret_kind"`
}

// AccountsRemove entfernt ein Konto und sein Passwort. Solange Nachrichten
// archiviert sind, verweigert sie das: Der Server löscht, das Archiv behält
// (ADR-003); Archivlöschung ist eine eigene Operation (Löschkonzept, S3).
//
// A14 (T3): Offene Entwürfe (nicht sent_by_human, nicht abandoned) und
// offene Postfach-Aktionen fielen per ON DELETE CASCADE still weg; ohne
// force lehnt die Operation dann ab (open_drafts bzw. open_actions). force
// darf nur der Mensch ohne Schlüssel (sonst human_only), auch im
// Trockenlauf. Seit der Nachbesserung T3 entscheidet das die Policy
// (PolicyInput → policy.CheckInput, A9): ein Eintrag denied, kein Start,
// kein Handler; die Prüfung im Handler bleibt als zweite Absicherung.
func AccountsRemove(repo AccountRepo, sec secrets.Store) Operation {
	return Operation{
		Name:    "accounts.remove",
		Scope:   policy.ScopeAdmin,
		Risk:    policy.R1,
		Summary: "Remove an account without archived messages and delete its stored password; open drafts or actions need force (only a human).",
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "pattern": "^[a-z0-9][a-z0-9-]{0,62}$"},
    "force": {"type": "boolean", "description": "remove even with open drafts or mailbox actions (they are lost); only a human without a key"}
  },
  "required": ["name"],
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "removed": {"type": "string"},
    "dry_run": {"type": "boolean"},
    "secret_deleted": {"type": "boolean"},
    "secret_kind": {"type": "string", "enum": ["password", "token"], "description": "what the keyring held: the password, or the OAuth2 refresh token"}
  },
  "required": ["removed", "dry_run", "secret_deleted", "secret_kind"]
}`),
		Redact: redactAccountInput,
		PolicyInput: func(_ context.Context, raw json.RawMessage) (policy.Facts, error) {
			var in struct {
				Force bool `json:"force"`
			}
			if err := json.Unmarshal(raw, &in); err != nil {
				return policy.Facts{}, inputErr("invalid input")
			}
			return policy.Facts{HumanOnlyOption: in.Force}, nil
		},
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in struct {
				Name  string `json:"name"`
				Force bool   `json:"force"`
			}
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			if err := validAccountName(in.Name); err != nil {
				return nil, err
			}
			if in.Force && !call.Key.IsHuman() {
				return nil, &DeniedError{Reason: "human_only", Msg: "force is for a human without a key"}
			}
			a, err := repo.AccountByName(ctx, in.Name)
			if err != nil {
				return nil, err
			}
			if !in.Force {
				d, n, err := repo.OpenWork(ctx, a.ID)
				if err != nil {
					return nil, err
				}
				if err := openWorkDenied(a.Name, d, n); err != nil {
					return nil, err
				}
			}
			n, err := repo.CountMessages(ctx, a.ID)
			if err != nil {
				return nil, err
			}
			if n > 0 {
				return nil, fmt.Errorf("account %s has %d archived messages; deleting the archive is a separate operation (not available yet)", a.Name, n)
			}
			out := AccountsRemoveOutput{Removed: a.Name, DryRun: call.DryRun, SecretKind: "password"}
			if a.AuthType == AuthOAuth2 {
				out.SecretKind = "token"
			}
			if call.DryRun {
				return out, nil
			}
			// Atomar unter der Kontosperre (A12.4): Läuft ein Sync oder
			// Import, oder kamen inzwischen Nachrichten dazu, bleibt das
			// Konto.
			switch err := repo.RemoveAccount(ctx, a.ID, in.Force); {
			case errors.Is(err, store.ErrAccountHasOpenWork):
				// Seit der Prüfung oben dazugekommen: frisch zählen.
				d, n, cerr := repo.OpenWork(ctx, a.ID)
				if cerr != nil {
					return nil, err
				}
				if derr := openWorkDenied(a.Name, d, n); derr != nil {
					return nil, derr
				}
				return nil, err
			case errors.Is(err, store.ErrAccountBusy):
				return nil, fmt.Errorf("%w: account %s", ErrSyncRunning, a.Name)
			case errors.Is(err, store.ErrAccountHasMessages):
				return nil, fmt.Errorf("account %s has archived messages; deleting the archive is a separate operation (not available yet)", a.Name)
			case err != nil:
				return nil, err
			}
			// Erst die Zeile, dann das Geheimnis: Ein verwaister Eintrag im
			// Schlüsselbund ist harmloser als ein Konto ohne Passwort.
			del := sec.Delete
			if a.AuthType == AuthOAuth2 {
				// Haupteintrag und Teile des Tokens (S3.7).
				del = func(ref string) error { return oauth.Delete(sec, ref) }
			}
			switch err := del(a.CredentialRef); {
			case err == nil:
				out.SecretDeleted = true
			case errors.Is(err, secrets.ErrNotFound):
			default:
				return out, fmt.Errorf("account %s removed, but its keyring entry %s could not be deleted: %w", a.Name, a.CredentialRef, err)
			}
			return out, nil
		},
	}
}

// openWorkDenied ist die Ablehnung von accounts.remove bei offenen
// Entwürfen oder Aktionen (nil, wenn keine).
func openWorkDenied(name string, drafts, actions int) error {
	if drafts+actions == 0 {
		return nil
	}
	reason := "open_drafts"
	if drafts == 0 {
		reason = "open_actions"
	}
	return &DeniedError{Reason: reason, Msg: fmt.Sprintf("account %s has %d open drafts and %d open mailbox actions; "+
		"send, abandon or reject them first, or remove the account with --force (only a human; they are lost)", name, drafts, actions)}
}

// --- accounts.test ---------------------------------------------------------

// AccountsTestOutput ist die Ausgabe von accounts.test.
type AccountsTestOutput struct {
	Account string `json:"account"`
	Login   string `json:"login"`
	ProbeResult
	DryRun bool `json:"dry_run"`
}

// ErrNoSecret: Für das Konto ist kein Passwort hinterlegt.
var ErrNoSecret = errors.New("no password stored for this account")

// AccountsTest meldet sich am Server an und liest Fähigkeiten und Ordner.
// Sie verändert am Server nichts; lokal speichert sie Fähigkeiten und Status
// am Konto (deshalb R1; im Trockenlauf nicht).
func AccountsTest(repo AccountRepo, creds Credentials, prober AccountProber) Operation {
	return Operation{
		Name:        "accounts.test",
		Scope:       policy.ScopeAdmin,
		Risk:        policy.R1,
		Idempotent:  true,
		Summary:     "Log in to an account and report capabilities and mailboxes (read-only on the server).",
		InputSchema: json.RawMessage(accountNameSchema),
		OutputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "account": {"type": "string"},
    "login": {"type": "string", "enum": ["ok"]},
    "capabilities": {"type": "array", "items": {"type": "string"}},
    "sync_strategy": {"type": "string"},
    "mailboxes": {"type": "array", "items": {"type": "object",
      "properties": {"path": {"type": "string"}, "role": {"type": "string"}}, "required": ["path", "role"]}},
    "auth_mechanism": {"type": "string", "description": "how the login went: LOGIN, OAUTHBEARER or XOAUTH2"},
    "dry_run": {"type": "boolean"}
  },
  "required": ["account", "login", "capabilities", "sync_strategy", "mailboxes", "dry_run"]
}`),
		Redact: redactAccountInput,
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in struct {
				Name string `json:"name"`
			}
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			if err := validAccountName(in.Name); err != nil {
				return nil, err
			}
			a, err := repo.AccountByName(ctx, in.Name)
			if err != nil {
				return nil, err
			}
			cred, err := creds.For(a, call.DryRun)
			if err != nil {
				return nil, err
			}
			res, perr := prober.Probe(ctx, a, cred)
			if perr != nil {
				// Defensiv: Ein Serverfehler darf das Passwort nie weitertragen.
				perr = scrub(perr, cred.Password)
				if !call.DryRun {
					_ = repo.UpdateAccountProbe(ctx, a.ID, a.Capabilities, "error", perr.Error())
				}
				return nil, perr
			}
			if !call.DryRun {
				if err := repo.UpdateAccountProbe(ctx, a.ID, res.CapabilitiesJSON, "ok", ""); err != nil {
					return nil, err
				}
			}
			if res.Capabilities == nil {
				res.Capabilities = []string{}
			}
			if res.Mailboxes == nil {
				res.Mailboxes = []ProbeMailbox{}
			}
			return AccountsTestOutput{Account: a.Name, Login: "ok", ProbeResult: res, DryRun: call.DryRun}, nil
		},
	}
}

// scrubbedError ersetzt den Text eines Fehlers, behält aber die Kette für errors.Is.
type scrubbedError struct {
	msg string
	err error
}

func (e scrubbedError) Error() string { return e.msg }
func (e scrubbedError) Unwrap() error { return e.err }

func scrub(err error, pw secrets.Secret) error {
	if pw.IsZero() || !strings.Contains(err.Error(), pw.Reveal()) {
		return err
	}
	return scrubbedError{msg: strings.ReplaceAll(err.Error(), pw.Reveal(), "[redacted]"), err: err}
}
