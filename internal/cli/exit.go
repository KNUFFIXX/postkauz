// Package cli enthält die Kommandozeilen-Adapter. Jede Operation wird über
// eine ausdrückliche Bindung (bindings.go) als Kommando bereitgestellt; die
// Fachlogik, Scope-Prüfung, Policy und Audit liegen im Operationsregister.
package cli

import (
	"errors"
	"fmt"

	"github.com/KNUFFIXX/postkauz/internal/backup"
	"github.com/KNUFFIXX/postkauz/internal/blob"
	"github.com/KNUFFIXX/postkauz/internal/oauth"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/prompt"
	"github.com/KNUFFIXX/postkauz/internal/provider"
	"github.com/KNUFFIXX/postkauz/internal/remote"
	"github.com/KNUFFIXX/postkauz/internal/secrets"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// Exit-Codes (docs/cli.md). Skripte und Agenten dürfen sich darauf verlassen.
const (
	ExitOK            = 0
	ExitError         = 1 // allgemeiner Fehler
	ExitUsage         = 2 // Eingabefehler (unbekanntes Kommando, falsche Flags)
	ExitDenied        = 3 // Policy oder Scope verweigert
	ExitNeedsApproval = 4 // Freigabe nötig
	ExitConnection    = 5 // Verbindung zum Server fehlgeschlagen
	// ExitAuth (seit T2): Der Server hat die Anmeldung abgelehnt bzw. das
	// OAuth2-Token ließ sich nicht erneuern. Ein Wiederholen hilft nicht
	// und kann das Konto beim Anbieter sperren; Dauerläufer
	// (Run-SyncWatch.ps1) warten dann lange, statt neu zu starten.
	ExitAuth = 6
)

// usageError markiert Eingabefehler.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

// ErrorInfo ist die maschinenlesbare Fehlerdarstellung (--json, stderr).
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
}

// internalHint steht bei jedem abgefangenen Panic (Code internal).
const internalHint = "this is a bug in postkauz; the log (see doctor) has a cleaned stack trace without message content; please report it"

// classify bildet einen Fehler auf Exit-Code und ErrorInfo ab.
func classify(err error) (int, ErrorInfo) {
	var ue usageError
	var ie *ops.InputError
	var de *ops.DeniedError
	var pe *ops.PolicyError
	switch {
	case errors.As(err, &ue):
		return ExitUsage, ErrorInfo{Code: "usage", Message: err.Error(), Hint: "see --help"}
	case errors.As(err, &ie):
		return ExitUsage, ErrorInfo{Code: "invalid_input", Message: err.Error(), Hint: "see --help"}
	case errors.Is(err, prompt.ErrTimeout):
		// A3: Die verdeckte Abfrage nahm in 120 s nichts an (Befund D5).
		// Der Hinweis gilt für jede Abfrage (account add, account set) und
		// jedes System; die Einzelheiten stehen im README (K7).
		return ExitError, ErrorInfo{Code: "prompt_timeout", Message: fmt.Sprintf("no input at the hidden prompt within %s", prompt.DefaultTimeout),
			Hint: "if the prompt takes no input, pass the password on standard input with --password-stdin; see README, Troubleshooting (prompt_timeout)"}
	case errors.Is(err, store.ErrAccountExists):
		return ExitError, ErrorInfo{Code: "exists", Message: err.Error(), Hint: "choose another name or remove the account first"}
	case errors.Is(err, store.ErrAccountNotFound):
		return ExitError, ErrorInfo{Code: "not_found", Message: err.Error(), Hint: "list accounts with: accounts list"}
	case errors.Is(err, store.ErrMessageNotFound):
		return ExitError, ErrorInfo{Code: "not_found", Message: "message not found", Hint: "the id is the local id shown by sync/search, or give the Message-ID"}
	case errors.Is(err, store.ErrThreadNotFound):
		return ExitError, ErrorInfo{Code: "not_found", Message: "thread not found", Hint: "the thread id is shown by show <message-id>; or use thread --message <message-id>"}
	case errors.Is(err, store.ErrMailboxNotFound):
		return ExitError, ErrorInfo{Code: "not_found", Message: "mailbox not found", Hint: "list mailbox ids with: mailbox list -a <account> --json"}
	case errors.Is(err, store.ErrAttachmentNotFound):
		return ExitError, ErrorInfo{Code: "not_found", Message: "attachment not found", Hint: "list attachment ids with: attach list <message-id>"}
	case errors.Is(err, store.ErrDraftNotFound):
		return ExitError, ErrorInfo{Code: "not_found", Message: "draft not found", Hint: "list drafts with: draft list"}
	case errors.Is(err, store.ErrApprovalNotFound):
		return ExitError, ErrorInfo{Code: "not_found", Message: "approval not found", Hint: "the approval id is shown by draft request and draft list"}
	case errors.Is(err, store.ErrIdentityNotFound):
		return ExitError, ErrorInfo{Code: "not_found", Message: "identity not found", Hint: "list identities with: identity list"}
	case errors.Is(err, store.ErrActionNotFound):
		// Befund D7a-1: vorher Code error mit dem Text des Stores.
		return ExitError, ErrorInfo{Code: "not_found", Message: "action not found", Hint: "list actions with: action list"}
	case errors.Is(err, ops.ErrRemoteNotFound):
		return ExitError, ErrorInfo{Code: "not_found", Message: err.Error(), Hint: "list remotes with: remote list; add one with: remote add <name> --url <https-url> --key-stdin"}
	case errors.As(err, new(*ops.RemoteCheckError)):
		var re *ops.RemoteCheckError
		errors.As(err, &re)
		return ExitError, ErrorInfo{Code: remoteErrCode(re.Code), Message: re.Msg, Hint: "see docs/betrieb.md, section 4.9"}
	case errors.Is(err, store.ErrKeyExists):
		return ExitError, ErrorInfo{Code: "exists", Message: err.Error(), Hint: "key names stay reserved, also after revoke; choose another name"}
	case errors.Is(err, store.ErrKeyNotFound):
		// Ohne den Namen (S2.7: keine Eingabewerte in Fehlermeldungen).
		return ExitError, ErrorInfo{Code: "not_found", Message: "api key not found", Hint: "list keys with: key list"}
	case errors.Is(err, ops.ErrKeyMissing), errors.Is(err, ops.ErrKeyInvalid), errors.Is(err, ops.ErrKeyRevoked),
		errors.Is(err, ops.ErrKeyExpired):
		return ExitDenied, ErrorInfo{Code: "denied", Message: err.Error(), Hint: "create a key with: key create --name <name> --role reader"}
	case errors.Is(err, errAuditMismatch), errors.Is(err, ops.ErrAuditExportChanged):
		return ExitError, ErrorInfo{Code: "mismatch", Message: err.Error(), Hint: "the audit log or its export was changed; see audit verify"}
	case errors.Is(err, ops.ErrAuditExportRunning):
		return ExitError, ErrorInfo{Code: "audit_export_running", Message: err.Error(),
			Hint: "wait until the other audit export (e.g. the daily task) or audit rotate has finished, then run the command again"}
	case errors.Is(err, ops.ErrAuditExportSourceChanged):
		return ExitError, ErrorInfo{Code: "audit_export_source_changed", Message: err.Error(),
			Hint: "nothing was written; run audit verify, then audit export again"}
	case errors.Is(err, ops.ErrAuditRotateRunning):
		return ExitError, ErrorInfo{Code: "audit_rotate_running", Message: err.Error(),
			Hint: "nothing was moved; wait until the other audit rotate has finished, run audit verify, then try again"}
	case errors.Is(err, ops.ErrAuditExportOtherInstance):
		return ExitError, ErrorInfo{Code: "audit_export_other_instance", Message: err.Error(),
			Hint: "nothing was written; the folder belongs to another data directory, to another copy of this one, or this database has no export recorded there; see the message, and use an export directory of its own if in doubt (audit export --to <dir>, docs/betrieb.md)"}
	case errors.Is(err, ops.ErrAuditExportForeign):
		return ExitError, ErrorInfo{Code: "audit_export_foreign", Message: err.Error(),
			Hint: "nothing was written; move the named file out of the export directory or choose another one"}
	case errors.Is(err, policy.ErrInvalidFile):
		return ExitError, ErrorInfo{Code: "policy_invalid", Message: err.Error(), Hint: "fix the policy file (see docs/sicherheit.md, section 5) or check it with: doctor"}
	case errors.Is(err, backup.ErrTarget):
		return ExitError, ErrorInfo{Code: "backup_target", Message: err.Error(),
			Hint: "nothing was written; choose a new or empty folder outside the data directory (see docs/betrieb.md, backup and restore)"}
	case errors.Is(err, backup.ErrManifest):
		return ExitError, ErrorInfo{Code: "backup_invalid", Message: err.Error(),
			Hint: "the backup is incomplete or was changed; nothing was restored; use another backup or run backup create again"}
	case errors.Is(err, backup.ErrCorruptSource):
		return ExitError, ErrorInfo{Code: "blob_corrupt", Message: err.Error(),
			Hint: "a file in the blob store does not match its hash; check the data directory with: doctor --blobs=all"}
	case errors.Is(err, backup.ErrIncomplete):
		return ExitError, ErrorInfo{Code: "backup_incomplete", Message: err.Error(),
			Hint: "no new backup was recorded (an earlier one in the folder stays valid); run backup create again; " +
				"if it fails again, check the data directory with: doctor --blobs=all"}
	case errors.Is(err, backup.ErrBusy):
		return ExitError, ErrorInfo{Code: "backup_running", Message: err.Error(),
			Hint: "nothing was written; wait until the other backup (e.g. a scheduled task) has finished, then run backup create again"}
	case errors.Is(err, blob.ErrBusy):
		// Nachbesserung 2, Punkt 8: Die Sperre des Blob-Ordners war in der
		// Wartezeit nicht zu bekommen (blob gc löscht, oder ein anderes
		// Programm hält gc.lock offen).
		return ExitError, ErrorInfo{Code: "blob_busy", Message: err.Error(),
			Hint: "the blob store is locked by blob gc, a running write or another program (e.g. a virus scanner or backup software); wait a moment, then run the command again"}
	case errors.Is(err, store.ErrSchemaTooNew):
		return ExitError, ErrorInfo{Code: "schema_too_new", Message: err.Error()}
	case errors.Is(err, store.ErrMigrationBlocked):
		return ExitError, ErrorInfo{Code: "migration_blocked", Message: err.Error(),
			Hint: "stop the other processes of this data directory (sync --watch and audit export tasks, the MCP server in the Claude app, imports), then run the command again"}
	case errors.Is(err, store.ErrDatabaseBusy):
		return ExitError, ErrorInfo{Code: "database_busy", Message: err.Error(),
			Hint: "another process is migrating the database; wait until it has finished, then run the command again"}
	case errors.Is(err, store.ErrMigrationMismatch):
		return ExitError, ErrorInfo{Code: "schema_mismatch", Message: err.Error(),
			Hint: "this database belongs to another build of the program; use that build or restore the snapshot taken before its migration"}
	case errors.Is(err, secrets.ErrUnavailable):
		return ExitError, ErrorInfo{Code: "secret_store_unavailable", Message: err.Error(), Hint: "run doctor"}
	case errors.Is(err, ops.ErrNoToken):
		return ExitError, ErrorInfo{Code: "no_token", Message: err.Error(), Hint: "sign in with: account login <name>"}
	case errors.Is(err, oauth.ErrTokenNotStored):
		return ExitError, ErrorInfo{Code: "token_not_stored", Message: err.Error(), Hint: "the renewed OAuth2 token could not be written to the keyring; check it with doctor, then run the command again (sign in again with account login if that fails)"}
	case errors.Is(err, oauth.ErrRefresh), errors.Is(err, oauth.ErrTokenCorrupt):
		return ExitAuth, ErrorInfo{Code: "oauth_refresh", Message: err.Error(), Hint: "the OAuth2 token could not be renewed; sign in again with: account login <name> (no automatic retry)"}
	case errors.Is(err, oauth.ErrLoginTimeout), errors.Is(err, oauth.ErrLoginDenied):
		return ExitError, ErrorInfo{Code: "login_failed", Message: err.Error(), Hint: "run account login again; without a browser on this computer use --device-code"}
	case errors.Is(err, ops.ErrNoSecret):
		return ExitError, ErrorInfo{Code: "no_secret", Message: err.Error(), Hint: "add the account again or set the environment variable"}
	case errors.Is(err, provider.ErrAuth):
		return ExitAuth, ErrorInfo{Code: "auth", Message: err.Error(), Hint: "check user name and password; the server rejected the login (no automatic retry)"}
	case errors.Is(err, provider.ErrConnection):
		return ExitConnection, ErrorInfo{Code: "connection", Message: err.Error(), Hint: "check host, port, TLS mode and network"}
	case store.IsBusy(err):
		// A17 Teil 3 (b): nach auth, oauth_refresh und connection, damit
		// Exit 5 und 6 bleiben, wenn beides in der Kette steht.
		var be *ops.BusyError
		msg := "the mail database is busy; the operation did not finish; check the current state before you repeat it"
		if errors.As(err, &be) && be.NothingDone {
			msg = "the mail database is busy; nothing was done; try again in 1 to 2 minutes"
		}
		return ExitError, ErrorInfo{Code: "busy", Message: msg,
			Hint: "another process holds the write lock of the database; the log (see doctor) names slow write transactions"}
	case errors.Is(err, ops.ErrSyncRunning):
		return ExitError, ErrorInfo{Code: "sync_running", Message: err.Error(), Hint: "wait for the other sync or import of this account (e.g. sync --watch) to finish or stop it with Ctrl+C, then try again; a running sync --watch also puts queued drafts into the Drafts folder"}
	case errors.As(err, &de):
		return ExitDenied, ErrorInfo{Code: "denied", Message: err.Error(), Hint: deniedHint(de.Reason)}
	case errors.As(err, &pe) && pe.Decision.Reason == "human_only":
		// A02 E2 (D4.5): nur der Mensch ohne --key.
		return ExitDenied, ErrorInfo{Code: "denied", Message: err.Error(),
			Hint: "run it without --key; no API key may do this, whatever its role"}
	case errors.As(err, &pe) && pe.Decision.Reason == "missing_scope":
		return ExitDenied, ErrorInfo{Code: "denied", Message: err.Error(),
			Hint: "the key lacks the required scope; see what it may do with: policy show --key <name>"}
	case errors.Is(err, ops.ErrDenied):
		return ExitDenied, ErrorInfo{Code: "denied", Message: err.Error(), Hint: "the key lacks the required scope or the policy forbids this"}
	case errors.Is(err, ops.ErrNeedsApproval):
		return ExitNeedsApproval, ErrorInfo{Code: "needs_approval", Message: err.Error(), Hint: "a human must approve this action"}
	case errors.Is(err, ops.ErrInternal):
		return ExitError, ErrorInfo{Code: "internal", Message: err.Error(), Hint: internalHint}
	case errors.Is(err, ops.ErrUnknownOperation):
		return ExitError, ErrorInfo{Code: "unknown_operation", Message: err.Error()}
	default:
		return ExitError, ErrorInfo{Code: "error", Message: err.Error()}
	}
}

// errLogInfo liefert, was von einem Fehler ins Log darf: der Code wie in
// --json (classify) und der Grund einer Ablehnung (Policy oder fachlich),
// nie die Meldung selbst (sie kann Eingaben des Aufrufers enthalten).
func errLogInfo(err error) (code, reason string) {
	_, info := classify(err)
	var de *ops.DeniedError
	var pe *ops.PolicyError
	switch {
	case errors.As(err, &de):
		reason = de.Reason
	case errors.As(err, &pe):
		reason = pe.Decision.Reason
	}
	return info.Code, reason
}

// deniedHint erklärt eine fachliche Ablehnung (ops.DeniedError) mit dem
// nächsten Schritt; ohne eigenen Text der allgemeine.
func deniedHint(reason string) string {
	if h, ok := deniedHints[reason]; ok {
		return h
	}
	return "nothing was changed; see the reason in the message"
}

var deniedHints = map[string]string{
	"draft_closed":         "the draft is sent or abandoned; create a new one",
	"draft_taken_over":     "the draft was changed in the mail client; change it there",
	"approval_stale":       "the draft changed after it was submitted; submit it again with: draft request <id>",
	"approval_expired":     "the approval ran out; submit the draft again with: draft request <id>",
	"approval_decided":     "this approval was already decided; see: approval show <id>",
	"invalid_transition":   "not possible in the current status; see: draft show <id>",
	"attach_outside_dir":   "attach files only from attach_dir (see: doctor)",
	"attach_not_found":     "the file is not in attach_dir (see: doctor)",
	"attach_denied":        "this file may not be attached: secret, key or settings file (attachment guard, see: doctor)",
	"hidden_text_in_draft": "the HTML contains text a reader would not see; remove it",
	"too_large":            "shorten the field named in the message (limits: docs/cli.md)",
	"draft_changed":        "the draft was changed by someone else meanwhile; check it with: draft show <id>, then try again",
	"no_recipients":        "the draft has no recipient; add one with: draft edit <id> --to <address>, then request again",
	"not_exported":         "export the audit first (audit export), check it (audit verify), then run audit rotate again",
	"not_verified":         "run audit verify and clear what it reports, then run audit rotate again",
	// S3.3 (E6): Anhänge sichern und Export.
	"contacts_dir":          "save into another folder: the contacts folder in the data directory is only for contact files you put there yourself",
	"outside_export_dir":    "save only below export_dir: give --subdir as a relative folder without .. and without symbolic links (see: doctor)",
	"invalid_subdir":        "use plain folder names in --subdir (no reserved names like CON, no : or control characters)",
	"attachment_not_stored": "the attachment was not stored when the message was mirrored; save the message from the mail client instead",
	"target_not_fresh":      "export only into a new or empty folder; choose another --to",
}

// remoteErrCode: fester Code je Fehler der Brücke (A04 Teil 4).
func remoteErrCode(c int64) string {
	switch c {
	case remote.CodeUnreachable:
		return "remote_unreachable"
	case remote.CodeUnauthorized:
		return "remote_key_refused"
	case remote.CodeForbidden:
		return "remote_key_revoked"
	case remote.CodeSessionExpired:
		return "remote_session_expired"
	case remote.CodeRateLimited:
		return "remote_rate_limited"
	case remote.CodeUnavailable:
		return "remote_unavailable"
	}
	return "remote_error"
}
