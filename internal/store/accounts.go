package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/flock"
)

// Fehler der Kontenablage.
var (
	ErrAccountExists   = errors.New("store: account already exists")
	ErrAccountNotFound = errors.New("store: account not found")
)

// Account ist eine Zeile der Tabelle accounts. Sie enthält nie ein Passwort
// oder Token, nur CredentialRef (Name im Schlüsselbund).
type Account struct {
	ID                 int64
	Name               string
	Email              string
	Provider           string // imap | jmap
	Host               string
	Port               int
	TLS                string // tls | starttls | none
	Username           string
	AuthType           string // password | app_password | oauth2
	CredentialRef      string
	InsecureTestServer bool
	Capabilities       string // JSON
	Status             string // new | ok | error | disabled
	LastError          string
	CreatedAt          time.Time
	// Aliases sind weitere eigene Adressen (klein, ohne Namen; seit
	// Migration 0008, S2.0/A6).
	Aliases []string
	// OAuth ist der öffentliche OAuth2-Client eines Kontos mit auth_type
	// oauth2 (S3.7): Client-ID und Mandant, kein Geheimnis. Gespeichert
	// ohne Migration im JSON der Spalte sync_policy unter "oauth2"
	// (Festlegung T4; die Spalte war bis dahin unbenutzt, '{}').
	OAuth *OAuthClient
	// DraftsMailbox ist der Entwürfe-Ordner dieses Kontos (A5.1, Migration
	// 0020; "" = [draft] mailbox der Konfiguration, sonst Rolle drafts).
	DraftsMailbox string
}

// OAuthClient ist der öffentliche Client eines OAuth2-Kontos.
type OAuthClient struct {
	ClientID string `json:"client_id"`
	Tenant   string `json:"tenant"`
}

// syncPolicy ist das JSON der Spalte accounts.sync_policy.
type syncPolicy struct {
	OAuth2 *OAuthClient `json:"oauth2,omitempty"`
}

func syncPolicyJSON(a Account) (string, error) {
	b, err := json.Marshal(syncPolicy{OAuth2: a.OAuth})
	return string(b), err
}

// AccountSummary ergänzt ein Konto um Zähler aus Ordnern und Nachrichten.
type AccountSummary struct {
	Account
	LastSyncAt  time.Time // Nullzeit = nie
	UnreadTotal int
}

const accountCols = `id, name, email, provider_type, host, port, tls, username, auth_type, credential_ref,
	insecure_test_server, capabilities, status, COALESCE(last_error,''), created_at, aliases, sync_policy, COALESCE(drafts_mailbox,'')`

func scanAccount(sc interface{ Scan(...any) error }, a *Account, extra ...any) error {
	var created int64
	var insecure int
	var aliases, policy string
	dest := append([]any{&a.ID, &a.Name, &a.Email, &a.Provider, &a.Host, &a.Port, &a.TLS, &a.Username,
		&a.AuthType, &a.CredentialRef, &insecure, &a.Capabilities, &a.Status, &a.LastError, &created, &aliases, &policy, &a.DraftsMailbox}, extra...)
	if err := sc.Scan(dest...); err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(aliases), &a.Aliases); err != nil {
		return fmt.Errorf("store: account %s: aliases are corrupt", a.Name)
	}
	var sp syncPolicy
	if err := json.Unmarshal([]byte(policy), &sp); err != nil {
		return fmt.Errorf("store: account %s: sync_policy is corrupt", a.Name)
	}
	a.OAuth = sp.OAuth2
	a.InsecureTestServer = insecure == 1
	a.CreatedAt = time.UnixMilli(created).UTC()
	return nil
}

// CreateAccount legt ein Konto an und liefert seine ID.
func (s *SQLite) CreateAccount(ctx context.Context, a Account) (int64, error) {
	if a.Provider == "" {
		a.Provider = "imap"
	}
	if a.Capabilities == "" {
		a.Capabilities = "{}"
	}
	if a.Status == "" {
		a.Status = "new"
	}
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now()
	}
	aliases, err := aliasesJSON(a.Aliases)
	if err != nil {
		return 0, err
	}
	policy, err := syncPolicyJSON(a)
	if err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO accounts(name, email, provider_type, host, port, tls, username,
		auth_type, credential_ref, insecure_test_server, capabilities, status, created_at, aliases, sync_policy)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.Name, a.Email, a.Provider, a.Host, a.Port, a.TLS, a.Username, a.AuthType, a.CredentialRef,
		boolInt(a.InsecureTestServer), a.Capabilities, a.Status, a.CreatedAt.UnixMilli(), aliases, policy)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed: accounts.name") {
			return 0, fmt.Errorf("%w: %s", ErrAccountExists, a.Name)
		}
		return 0, fmt.Errorf("store: create account: %w", err)
	}
	return res.LastInsertId()
}

// AccountByName liefert ein Konto per Name.
func (s *SQLite) AccountByName(ctx context.Context, name string) (Account, error) {
	var a Account
	err := scanAccount(s.db.QueryRowContext(ctx, `SELECT `+accountCols+` FROM accounts WHERE name = ?`, name), &a)
	if errors.Is(err, sql.ErrNoRows) {
		return a, fmt.Errorf("%w: %s", ErrAccountNotFound, name)
	}
	return a, err
}

// ListAccounts liefert alle Konten, nach Namen sortiert, mit Ungelesen-Summe
// und letztem Sync-Zeitpunkt aus den Ordnern.
func (s *SQLite) ListAccounts(ctx context.Context) ([]AccountSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+accountCols+`,
		COALESCE((SELECT MAX(last_sync_at) FROM mailboxes m WHERE m.account_id = accounts.id), 0),
		COALESCE((SELECT SUM(unread) FROM mailboxes m WHERE m.account_id = accounts.id), 0)
		FROM accounts ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccountSummary
	for rows.Next() {
		var sum AccountSummary
		var lastSync int64
		if err := scanAccount(rows, &sum.Account, &lastSync, &sum.UnreadTotal); err != nil {
			return nil, err
		}
		if lastSync > 0 {
			sum.LastSyncAt = time.UnixMilli(lastSync).UTC()
		}
		out = append(out, sum)
	}
	return out, rows.Err()
}

// AccountRef ist die schmale Sicht eines Kontos für `doctor`: Name,
// Schlüsselbund-Verweis und Status. Diese Spalten gibt es seit Schema 1.
type AccountRef struct {
	ID            int64
	Name          string
	CredentialRef string
	Status        string
	// AuthType: password | app_password | oauth2 (Spalte seit 0001).
	AuthType string
	// LastError: letzter Fehler laut Konto (account test, sync --watch
	// --all nach einem Anmeldefehler; Spalte seit 0001).
	LastError string
}

// AccountRefs liefert Name, Verweis und Status aller Konten, nach Namen
// sortiert. Anders als ListAccounts liest sie nur Spalten, die jedes Schema
// hat: `doctor` öffnet die Datenbank ohne Migration und meldet auch für
// einen Bestand mit älterem Schema die Konten (vorher: „no such column:
// aliases" bei Schema 7).
func (s *SQLite) AccountRefs(ctx context.Context) ([]AccountRef, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, credential_ref, status, auth_type, COALESCE(last_error,'') FROM accounts ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccountRef
	for rows.Next() {
		var a AccountRef
		if err := rows.Scan(&a.ID, &a.Name, &a.CredentialRef, &a.Status, &a.AuthType, &a.LastError); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountMessages zählt die lokal archivierten Nachrichten eines Kontos.
func (s *SQLite) CountMessages(ctx context.Context, accountID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM messages WHERE account_id = ?`, accountID).Scan(&n)
	return n, err
}

// ErrAccountHasMessages: Das Konto hat archivierte Nachrichten; es wird
// nicht entfernt (ADR-003, Löschkonzept S3).
var ErrAccountHasMessages = errors.New("store: account has archived messages")

// ErrAccountHasOpenWork: Das Konto hat offene Entwürfe (nicht
// sent_by_human, nicht abandoned) oder offene Postfach-Aktionen
// (requested, queued, running); entfernt wird es nur mit force (A14).
var ErrAccountHasOpenWork = errors.New("store: account has open drafts or actions")

// OpenWork zählt, was mit dem Konto per ON DELETE CASCADE verloren ginge,
// aber noch nicht abgeschlossen ist: offene Entwürfe und offene Aktionen.
func (s *SQLite) OpenWork(ctx context.Context, accountID int64) (drafts, actions int, err error) {
	return openWork(ctx, s.db, accountID)
}

func openWork(ctx context.Context, q querier, accountID int64) (drafts, actions int, err error) {
	err = q.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM drafts WHERE account_id = ? AND status NOT IN ('sent_by_human','abandoned')),
		(SELECT count(*) FROM actions WHERE account_id = ? AND state IN ('requested','queued','running'))`,
		accountID, accountID).Scan(&drafts, &actions)
	return drafts, actions, err
}

// ErrAccountBusy: Ein Sync oder Import des Kontos läuft (Kontosperre).
var ErrAccountBusy = errors.New("store: a sync or import of this account is running")

// DeleteAccount entfernt ein Konto. Ordner, Nachrichten und Entwürfe hängen
// per ON DELETE CASCADE daran; deshalb nur, wenn das Konto keine
// Nachrichten hat (ADR-003). Seit T1a (A12.4) atomar: Prüfen und Löschen
// in einer Transaktion, unter der Kontosperre (internal/flock), damit kein
// Sync oder Import dazwischen Nachrichten einträgt. Hält ein anderer
// Prozess die Sperre, kommt ErrAccountBusy; hat das Konto Nachrichten,
// ErrAccountHasMessages (mit Anzahl). Offene Entwürfe und Aktionen prüft
// es nicht (wie RemoveAccount mit force).
func (s *SQLite) DeleteAccount(ctx context.Context, id int64) (err error) {
	return s.RemoveAccount(ctx, id, true)
}

// RemoveAccount ist DeleteAccount mit der Prüfung auf offene Arbeit (A14):
// Ohne force bricht es mit ErrAccountHasOpenWork ab, wenn offene Entwürfe
// oder Aktionen am Konto hängen (in derselben Transaktion geprüft).
func (s *SQLite) RemoveAccount(ctx context.Context, id int64, force bool) (err error) {
	if s.path != "" {
		l, err := flock.TryLock(filepath.Join(filepath.Dir(s.path), flock.AccountLockName(id)))
		if errors.Is(err, flock.ErrLocked) {
			return ErrAccountBusy
		}
		if err != nil {
			return err
		}
		defer l.Release()
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM messages WHERE account_id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("%w: %d", ErrAccountHasMessages, n)
	}
	if !force {
		d, a, err := openWork(ctx, tx, id)
		if err != nil {
			return err
		}
		if d+a > 0 {
			return fmt.Errorf("%w: %d drafts, %d actions", ErrAccountHasOpenWork, d, a)
		}
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM accounts WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("store: delete account: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("%w: id %d", ErrAccountNotFound, id)
	}
	// Vermerk über Gmail-Vorlagen (A16): Konto-IDs können wiederkehren.
	if _, err := tx.ExecContext(ctx, `DELETE FROM meta WHERE key = ?`, templateKey(id)); err != nil {
		return fmt.Errorf("store: delete template note: %w", err)
	}
	return tx.Commit()
}

// UpdateAccountProbe speichert das Ergebnis einer Verbindungsprüfung:
// erkannte Fähigkeiten (JSON), Status und letzten Fehler (ohne Geheimnisse).
func (s *SQLite) UpdateAccountProbe(ctx context.Context, id int64, capabilities, status, lastError string) error {
	var le any
	if lastError != "" {
		le = lastError
	}
	if capabilities == "" {
		capabilities = "{}"
	}
	_, err := s.db.ExecContext(ctx, `UPDATE accounts SET capabilities = ?, status = ?, last_error = ? WHERE id = ?`,
		capabilities, status, le, id)
	return err
}

// SetAccountStatus setzt Status und letzten Fehler (ohne Geheimnisse), die
// Fähigkeiten bleiben (sync --watch --all, V10).
func (s *SQLite) SetAccountStatus(ctx context.Context, id int64, status, lastError string) error {
	var le any
	if lastError != "" {
		le = lastError
	}
	_, err := s.db.ExecContext(ctx, `UPDATE accounts SET status = ?, last_error = ? WHERE id = ?`, status, le, id)
	return err
}

// ClearAccountError setzt ein Konto mit Status error auf ok und löscht den
// letzten Fehler (sync --watch --all nach einer erfolgreichen Runde; auch
// ein Fehler aus einem früheren Prozess, Nachprüfung zu fd70f19 Punkt 3).
// Andere Status bleiben. changed: Es gab etwas zu löschen.
func (s *SQLite) ClearAccountError(ctx context.Context, id int64) (changed bool, err error) {
	const failed = `id = ? AND status = 'error'`
	n, err := s.db.execIf(ctx, `EXISTS (SELECT 1 FROM accounts WHERE `+failed+`)`, []any{id},
		`UPDATE accounts SET status = 'ok', last_error = NULL WHERE `+failed, id)
	return n > 0, err
}

// aliasesJSON speichert die Aliasse als JSON-Liste (nil = []).
func aliasesJSON(as []string) (string, error) {
	if as == nil {
		as = []string{}
	}
	b, err := json.Marshal(as)
	return string(b), err
}

// SetAccountAliases ersetzt die weiteren eigenen Adressen eines Kontos
// (S2.0/A6). Normalisiert und geprüft hat sie der Aufrufer (accounts.set).
// Bestehende Thread-Zuordnungen bleiben; die Aliasse gelten für neu
// zugeordnete Nachrichten.
func (s *SQLite) SetAccountAliases(ctx context.Context, id int64, aliases []string) error {
	v, err := aliasesJSON(aliases)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `UPDATE accounts SET aliases = ? WHERE id = ?`, v, id)
	if err != nil {
		return fmt.Errorf("store: set aliases: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("%w: id %d", ErrAccountNotFound, id)
	}
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ExecForTest führt rohes SQL aus. Nur für Tests anderer Pakete, die
// Zustände herstellen müssen, für die es (noch) keine Operation gibt.
func (s *SQLite) ExecForTest(query string, args ...any) error {
	_, err := s.db.Exec(query, args...)
	return err
}

// QueryIntForTest liefert das Ergebnis einer Zählabfrage. Nur für Tests
// anderer Pakete.
func (s *SQLite) QueryIntForTest(query string, args ...any) (int, error) {
	var n int
	err := s.db.QueryRow(query, args...).Scan(&n)
	return n, err
}

// MigrateToForTest migriert nur bis einschließlich Version max (Bestand
// mit älterem Schema). Nur für Tests anderer Pakete.
func (s *SQLite) MigrateToForTest(ctx context.Context, max int) error { return s.migrateTo(ctx, max) }

// DBForTest gibt die Datenbank frei. Nur für Tests.
func (s *SQLite) DBForTest() *sql.DB { return s.db.DB }
