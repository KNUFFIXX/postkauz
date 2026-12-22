package ops

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/KNUFFIXX/postkauz/internal/blob"
	"github.com/KNUFFIXX/postkauz/internal/brand"
	"github.com/KNUFFIXX/postkauz/internal/compose"
	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/mailaddr"
	"github.com/KNUFFIXX/postkauz/internal/mimeparse"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/store"
	"github.com/KNUFFIXX/postkauz/internal/timefmt"
)

// Entwürfe im Register (S2.3, A02 E1–E3, E6, E7, E9–E11). Die Handler
// verbinden drei Teile: internal/compose baut aus den Eingaben die
// Nachricht (Kopfzeilen, Zitat, Signatur, Anhänge), internal/drafts prüft
// Grenzen und Zustandsmaschine und speichert in einer kurzen Transaktion
// (mit Audit-Eintrag des Übergangs und dem Job draft_push), und der Prüf-Hook
// (internal/hook, S2.4) prüft vor der Vorlage. Nichts hier berührt
// einen Server: Die Ablage im Entwürfe-Ordner macht der Job draft_push im
// Prozess mit Zugangsdaten (E1, S2.5).
//
// Entwurfsinhalt (Betreff, Adressen, Text, Dateinamen) steht nur in den
// Ausgaben von drafts.create, drafts.update, drafts.get und drafts.list,
// nie in Audit, Log oder Fehlermeldungen (Redact: IDs, Art, Zähler).

// DraftConfig sind die Einstellungen der Entwürfe aus der Konfiguration.
type DraftConfig struct {
	// AttachDir: Dateianhänge nur von hier ([paths] attach_dir, E10).
	AttachDir string
	// AttachGuard: Anhang-Sperre (A08); nil = Standardlisten ohne die
	// Orte von PostKauz (nur in Tests).
	AttachGuard *compose.AttachGuard
	// MaxAttachmentBytes: Summe der Anhänge ([draft] max_attachment_bytes;
	// 0 = 25 MiB).
	MaxAttachmentBytes int64
	// QuoteLine: Einleitung des Zitats ([draft] quote_line; "" = Standard).
	QuoteLine string
	// Operator: [operator] name; wer freigibt (Entschiedene Frage 20).
	Operator string
	// Now und Rand für Tests (nil = time.Now, crypto/rand).
	Now  func() time.Time
	Rand io.Reader
}

func (c DraftConfig) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c DraftConfig) maxBytes() int64 {
	if c.MaxAttachmentBytes > 0 {
		return c.MaxAttachmentBytes
	}
	return compose.DefaultLimits.MaxAttachmentBytes
}

// BlobStore liest und schreibt Blobs (Anhänge von Entwürfen, E10).
type BlobStore interface {
	BlobReader
	PutContext(ctx context.Context, r io.Reader) (blob.Info, error)
}

// DraftChecker ist der Prüf-Hook vor der Vorlage (A02 E4). Die Umsetzung
// ist NewHookChecker (internal/hook, S2.4), eingehängt über
// Deps.DraftCheck; ohne ihn (nil) gilt der Entwurf als geprüft („pass"),
// wie bei leerem check_hook.
type DraftChecker interface {
	CheckDraft(ctx context.Context, in DraftCheckInput) (DraftCheckResult, error)
}

// DraftCheckInput ist, was der Hook prüft: der gespeicherte Entwurf, der
// Kontoname und die fertige Nachricht (EML für {eml}: genau die Bytes,
// deren Hash die Freigabe bindet; Message mit Text, HTML, Kopffeldern und
// Anhängen für {body_html}, {body_text}, {meta_json}).
type DraftCheckInput struct {
	Draft   store.Draft
	Account string
	EML     []byte
	Message *compose.Message
}

// DraftCheckResult ist das Ergebnis des Hooks: pass | fail | timeout |
// error, dazu die ersten 4 KB seiner Ausgabe (nur im Ergebnis, nie im
// Audit; dort steht nur Result).
type DraftCheckResult struct {
	Result string
	Output string
	// Truncated: Der Hook schrieb mehr als 4 KB.
	Truncated bool
}

// RemoteNotePending ist der ehrliche Hinweis zur Serverkopie (A02 E1): Die
// Kopie legt der Prozess mit Zugangsdaten ab, nicht der Aufruf selbst.
const RemoteNotePending = "the copy in the Drafts folder is queued: it appears in the mail client after the next sync; a running sync --watch pushes it within 10 s"

// pushNotes erklärt den Hinweis des Pushs (drafts.push_note, S2.5).
var pushNotes = map[string]string{
	drafts.PushNoteApprovalStale: "not pushed while ready: the message built for the Drafts folder differs from the approved one " +
		"(identity, signature, reply-to, quoted original or attachments changed), so the draft went back to status draft and the approval " +
		"was superseded; check it and submit it again with draft request",
	drafts.PushNoteNoDraftsMailbox: "not pushed: the account has no Drafts folder (no mailbox with role drafts); " +
		"set [draft] mailbox in the configuration",
	drafts.PushNotePushFailed: "not pushed: the message could not be built (original message or attachment missing locally); " +
		"the next sync (a running sync --watch: within the hour) tries again",
	drafts.PushNotePushRejected: "not pushed: the mail server refused to store this draft in the Drafts folder (for example too large " +
		"or mailbox full); the other drafts are pushed, the next sync (a running sync --watch: within the hour) tries this one again, " +
		"a change to it queues it at once",
	drafts.PushNotePushedAfterClose: "a copy reached the Drafts folder just after the draft was closed; it stays there, nothing is " +
		"deleted here (delete it in the mail client if it is not wanted)",
}

// pushHoldNote erklärt, warum der Push einen Entwurf des Menschen
// zurückhält (drafts.push_hold, A-F3).
func pushHoldNote(reason string) string {
	if reason == store.RestoreReason {
		// A10: Eine Wiederherstellung legt nichts still ab.
		return "not pushed: this data directory was restored from a backup, and the original may have stored this draft already; " +
			"check it, then change it (draft edit) or submit it yourself (draft request) to store it from here"
	}
	return "not pushed: an API key changed this draft last and is no longer valid (" + reason + "); " +
		"check the text, then change it (draft edit) or submit it yourself (draft request) to store it again"
}

// remoteNote erklärt den Stand der Serverkopie. Bei einem geschlossenen
// Entwurf gibt es seit A09 Teil 2 (b) keinen Hinweis mehr (außer
// pushed_after_close): remote_state wird nach dem Schließen nicht mehr
// aufgefrischt, und jeder Satz zur Kopie (etwa „in the Drafts folder“ nach
// supersede, „closes the draft as abandoned (copy_gone)“ nach dem Versand)
// stimmte nur für offene Entwürfe. Was nach dem Schließen mit der Kopie
// geschah, sagt closed_note, soweit bekannt.
func remoteNote(d store.Draft) string {
	var earlier []int64
	for _, c := range d.RemotePrevious {
		earlier = append(earlier, c.UID)
	}
	return remoteNoteFor(d, earlier, false)
}

// remoteNoteFor ist remoteNote mit den früheren Kopien, die laut Spiegel
// noch im Entwürfe-Ordner liegen (earlier, UIDs; A11 Teil 1 (c):
// earlierInDrafts), und keep für [draft] previous_copies = "keep" (die
// früheren Kopien bleiben liegen, wie bis 0.3.0-rc8).
func remoteNoteFor(d store.Draft, earlier []int64, keep bool) string {
	return remoteNoteWith(d, earlier, keep, nil)
}

// remoteNoteWith ist remoteNoteFor mit dem Stand der früheren Kopien
// (A12 Teil 2 (b), drafts.Service.PreviousCopyStates): Wartet eine Aktion, hat
// der Nachlauf aufgegeben, ist eine Kopie verändert oder noch nicht
// gespiegelt, sagt remote_note das je Kopie. prev nil: Text wie bis
// 0.3.0-rc9 (auch mit [draft] previous_copies = "keep").
func remoteNoteWith(d store.Draft, earlier []int64, keep bool, prev []drafts.PreviousCopy) string {
	return remoteNoteInfo(d, noteInfo{earlier: earlier, keep: keep, prev: prev})
}

// noteInfo sind die Angaben zu remote_note, die nicht am Entwurf stehen.
type noteInfo struct {
	earlier []int64
	keep    bool
	prev    []drafts.PreviousCopy
	// noCleanup (A13 Teil 0 (c), N8): Der Nachlauf räumt die bisherige
	// Kopie nach der nächsten Ablage nicht auf (drafts.CleanupAfterStore
	// falsch); remote_note im Stand pending sagt dann den Satz von kept.
	noCleanup bool
	// now: Uhr für das Vorlagedatum (A13 Teil 1); Nullzeit = time.Now.
	now time.Time
}

func (in noteInfo) clock() time.Time {
	if in.now.IsZero() {
		return time.Now()
	}
	return in.now
}

// remoteNoteInfo ist remote_note mit allen Angaben aus noteInfo.
func remoteNoteInfo(d store.Draft, in noteInfo) string {
	earlier, keep, prev := in.earlier, in.keep, in.prev
	if d.PushNote == drafts.PushNotePushedAfterClose {
		if d.RemoteUID > 0 {
			return fmt.Sprintf("a copy (uid %d) reached the Drafts folder just after the draft was closed; it stays there, "+
				"nothing is deleted here (delete it in the mail client if it is not wanted)", d.RemoteUID)
		}
		return pushNotes[d.PushNote]
	}
	if drafts.Status(d.Status).Closed() {
		return ""
	}
	switch d.RemoteState {
	case drafts.RemotePending:
		if d.PushHold != "" {
			return pushHoldNote(d.PushHold)
		}
		if drafts.Held(d, in.clock()) {
			return HeldNote(d.Hold.Until)
		}
		if n := drafts.AttemptFailureNote(d.PushAttempt); n != "" {
			// A13 Teil 4 (c): Der letzte APPEND endete mit einem
			// Verbindungsfehler.
			return n + "; PostKauz tries again with the next sync"
		}
		if d.PushAttempt != nil {
			// A12 Teil 1 (d) (vi): Ein APPEND läuft; große Nachrichten
			// brauchen 60–100 s, das ist kein Hänger.
			return "being stored in the Drafts folder (large messages take a minute or two)"
		}
		if n := pushNotes[d.PushNote]; n != "" && d.PushNote != drafts.PushNoteApprovalStale {
			return n
		}
		if d.PushedContentHash != "" {
			prev := "the earlier copy"
			if d.RemoteUID > 0 {
				prev = fmt.Sprintf("the earlier copy (uid %d)", d.RemoteUID)
			}
			head := "changed after the push: a new copy is queued (it is put once the draft has been unchanged for 30 s: " +
				"a running sync --watch does that, otherwise the next sync); "
			if keep {
				return head + prev + " stays in the Drafts folder, nothing is deleted ([draft] previous_copies = \"keep\")"
			}
			if in.noCleanup {
				// A13 Teil 0 (c), N8: approved, last changed by someone else
				// or scheduled: the retry never removes it (state kept).
				return head + prev + " stays in the Drafts folder; only the human removes it (draft cleanup)"
			}
			// A11 Teil 1 (c): Die frühere Kopie geht in den Papierkorb,
			// sobald die neue abgelegt ist (nur eine eigene, unveränderte).
			return head + "once it is stored, " + prev + " goes to the trash (only if it is unchanged; see cleanup_action_ids)"
		}
		return RemoteNotePending
	case drafts.RemotePushed:
		if len(earlier) > 0 {
			if keep {
				return fmt.Sprintf("in the Drafts folder (uid %d; earlier copies %s stay there, nothing is deleted)", d.RemoteUID,
					joinUIDs(earlier))
			}
			if len(prev) > 0 {
				return fmt.Sprintf("in the Drafts folder (uid %d); earlier copies: %s", d.RemoteUID, previousNotes(d.ID, prev))
			}
			return fmt.Sprintf("in the Drafts folder (uid %d; earlier copies %s are still there: own unchanged copies go to the trash "+
				"(see cleanup_action_ids), others only the human removes)", d.RemoteUID, joinUIDs(earlier))
		}
		if len(prev) > 0 {
			return fmt.Sprintf("in the Drafts folder (uid %d); earlier copies: %s", d.RemoteUID, previousNotes(d.ID, prev))
		}
		return fmt.Sprintf("in the Drafts folder (uid %d)", d.RemoteUID)
	case drafts.RemoteTakenOver:
		if d.EditedMessageID > 0 {
			return fmt.Sprintf("changed in the mail client and saved as a new message (message %d); change it there", d.EditedMessageID)
		}
		return "taken over in the mail client; change it there"
	case drafts.RemoteMissing:
		if drafts.RecipientKey(d.To, d.Cc) == "" && d.InReplyToMsg > 0 {
			// A07 Teil 1: ohne Empfänger in To und Cc schließt nur noch der
			// Weg über den Verlauf (bzw. „ersetzt“) automatisch.
			return "the copy in the Drafts folder is gone; this draft has no To or Cc, so it is closed automatically only when " +
				"a sent reply to the original (In-Reply-To) with at least one recipient is found; " +
				"otherwise close it with draft mark-sent or draft abandon"
		}
		return "the copy in the Drafts folder is gone; if no sent message is detected, the sync closes the draft as abandoned " +
			"(copy_gone) once [draft] copy_gone_after (default 24h) has passed; or close it now with draft mark-sent or draft abandon"
	}
	return ""
}

// ScheduledNote ist remote_note eines geplanten Entwurfs (A10 Teil 2).
func ScheduledNote(at time.Time) string {
	return "scheduled in the mail client for " + timefmt.Format(at.UTC(), time.RFC3339) + "; not sent yet"
}

// RestoredNote ist der Satz zu einer zurückgeholten Kopie (A13 Teil 3 (b)).
func RestoredNote(draftID int64) string {
	return fmt.Sprintf("came back from the trash in the mail client; only the human removes it (draft cleanup %d, or in the mail client)",
		draftID)
}

// previousNotes nennt je frühere Kopie ihren Stand (A12 Teil 2 (b)).
func previousNotes(draftID int64, prev []drafts.PreviousCopy) string {
	parts := make([]string, 0, len(prev))
	for _, p := range prev {
		var s string
		switch p.State {
		case drafts.PrevQueued:
			s = "goes to the trash"
			if p.ActionID > 0 {
				s = fmt.Sprintf("goes to the trash (action %d)", p.ActionID)
			}
		case drafts.PrevPending:
			s = "goes to the trash with the next sync (see cleanup_action_ids)"
		case drafts.PrevGivenUp:
			s = "stays in the Drafts folder; remove it in the mail client or with draft cleanup"
		case drafts.PrevChanged:
			s = "changed in the mail client; only the human removes it"
		case drafts.PrevNotMirrored:
			s = "not mirrored yet"
		case drafts.PrevKept:
			// Nachbesserung 1, W2: approved (ready), last changed by someone
			// else or scheduled: the retry never removes it.
			s = "stays in the Drafts folder; only the human removes it (draft cleanup)"
		case drafts.PrevRestored:
			// A13 Teil 3 (b): put in the trash by PostKauz, brought back by
			// the human; never moved again.
			s = RestoredNote(draftID)
		default:
			continue
		}
		parts = append(parts, fmt.Sprintf("uid %d %s", p.UID, s))
	}
	return strings.Join(parts, "; ")
}

// joinUIDs nennt UIDs früherer Kopien ("uid 3, uid 5").
func joinUIDs(l []int64) string {
	parts := make([]string, 0, len(l))
	for _, u := range l {
		parts = append(parts, "uid "+strconv.FormatInt(u, 10))
	}
	return strings.Join(parts, ", ")
}

// earlierInDrafts liefert die UIDs der früheren Kopien eines Entwurfs, die
// laut Spiegel noch im Entwürfe-Ordner liegen (A11 Teil 1 (c): Anzeige in
// remote_note, remote_previous_uids, draft show): unter Ordner und UID
// vorhanden, UIDVALIDITY wie bei der Ablage (0 = unbekannt), Ordner ein
// Entwürfe-Ordner.
func (o *draftOps) earlierInDrafts(ctx context.Context, d store.Draft) ([]int64, error) {
	if len(d.RemotePrevious) == 0 || o.svc == nil {
		return nil, nil
	}
	inDrafts, err := o.svc.Store.DraftMailboxIDs(ctx, d.AccountID)
	if err != nil {
		return nil, err
	}
	var out []int64
	for _, p := range d.RemotePrevious {
		if !store.ValidUID(p.UID) || !inDrafts[p.MailboxID] || slices.Contains(out, p.UID) {
			continue
		}
		c, _, ok, err := o.svc.Store.CopyAt(ctx, p.MailboxID, uint32(p.UID))
		if err != nil {
			return nil, err
		}
		if ok && (p.UIDValidity == 0 || c.UIDValidity == p.UIDValidity) {
			out = append(out, p.UID)
		}
	}
	return out, nil
}

// noteFor ist remote_note mit dem Stand des Spiegels (earlierInDrafts).
func (o *draftOps) noteFor(ctx context.Context, d store.Draft) (string, []int64, error) {
	earlier, err := o.earlierInDrafts(ctx, d)
	if err != nil {
		return "", nil, err
	}
	keep := o.svc != nil && o.svc.PreviousCopies == drafts.PreviousCopiesKeep
	var prev []drafts.PreviousCopy
	if !keep && o.svc != nil && d.RemoteState == drafts.RemotePushed && !drafts.Status(d.Status).Closed() && len(d.RemotePrevious) > 0 {
		if prev, err = o.svc.PreviousCopyStates(ctx, d); err != nil {
			return "", nil, err
		}
	}
	in := noteInfo{earlier: earlier, keep: keep, prev: prev}
	if o.svc != nil {
		in.now = o.svc.Clock()
	}
	if !keep && o.svc != nil && d.RemoteState == drafts.RemotePending && d.PushedContentHash != "" && !drafts.Status(d.Status).Closed() {
		ok, err := o.svc.CleanupAfterStore(ctx, d)
		if err != nil {
			return "", nil, err
		}
		in.noCleanup = !ok
	}
	return remoteNoteInfo(d, in), earlier, nil
}

// draftOps hält die Abhängigkeiten der Entwurfsoperationen.
type draftOps struct {
	svc      *drafts.Service
	accounts AccountRepo
	msgs     MessageRepo
	blobs    BlobStore
	cfg      DraftConfig
	check    DraftChecker
	// log nimmt Fehler auf, die eine Antwort nicht scheitern lassen
	// (readFailed; A15 Teil 0 (c), A17 Teil 5 (a)); nil = keine.
	log *slog.Logger
	// similarSent ist die Prüfung „ähnliche gesendete Nachricht“
	// (Standard svc.SimilarSent; Tests setzen einen Fehler ein, weil
	// drafts.Service.Store der konkrete *store.SQLite ist).
	similarSent func(context.Context, store.Draft) (drafts.SimilarSentMessage, bool, error)
}

func newDraftOps(d Deps) *draftOps {
	o := &draftOps{svc: d.Drafts, accounts: d.Accounts, msgs: d.Messages, blobs: d.DraftBlobs, cfg: d.Draft, check: d.DraftCheck, log: d.Log}
	if d.Drafts != nil {
		o.similarSent = d.Drafts.SimilarSent
	}
	return o
}

// as liefert den Dienst für einen Aufruf: Übergänge mit Akteur des
// Aufrufs auditiert, im Trockenlauf zurückgerollt.
func (o *draftOps) as(call Call, op string, scope policy.Scope) *drafts.Service {
	return o.svc.As(drafts.Who{Actor: call.Actor, KeyID: call.Key.ID, Scope: string(scope), Operation: op, AuditID: call.AuditID}, call.DryRun)
}

// draftErr übersetzt Ablehnungen aus internal/drafts und internal/compose
// in DeniedError (Exit 3, Audit denied mit Grund); widersprüchliche
// Eingaben des Nachrichtenbaus in InputError (Exit 2).
func draftErr(err error) error {
	if err == nil {
		return nil
	}
	var de *drafts.DeniedError
	if errors.As(err, &de) {
		return &DeniedError{Reason: de.Reason, Msg: de.Msg}
	}
	var ce *compose.Error
	if errors.As(err, &ce) {
		msg := ce.Detail
		if ce.Field != "" {
			msg = ce.Field + ": " + msg
		}
		if ce.Reason == compose.ReasonInvalidInput {
			return inputErr("invalid input: %s", msg)
		}
		de := &DeniedError{Reason: string(ce.Reason), Msg: msg}
		if rule, name, ok := compose.GuardOf(ce); ok {
			// A08: Audit mit Regelart und gekürztem Dateinamen, ohne Pfad.
			de.Audit = map[string]string{"field": ce.Field, "rule": rule, "file": name}
		}
		return de
	}
	return err
}

// --- Eingaben -----------------------------------------------------------------

// DraftAttachmentInput nennt einen Anhang: die ID eines Anhangs einer
// gespiegelten Nachricht desselben Kontos (der Blob wird übernommen) oder
// eine Datei unterhalb von attach_dir (E10).
type DraftAttachmentInput struct {
	AttachmentID int64  `json:"attachment_id,omitempty"`
	File         string `json:"file,omitempty"`
	// Filename ersetzt den Namen im Entwurf (optional).
	Filename string `json:"filename,omitempty"`
}

// DraftsCreateInput ist die Eingabe von drafts.create.
type DraftsCreateInput struct {
	Account string `json:"account,omitempty"`
	Kind    string `json:"kind"`
	// InReplyTo ist die lokale ID der Ausgangsnachricht (reply, reply_all,
	// forward), InReplyToMessageID statt dessen ihre Message-ID.
	InReplyTo          int64                  `json:"in_reply_to,omitempty"`
	InReplyToMessageID string                 `json:"in_reply_to_message_id,omitempty"`
	Identity           string                 `json:"identity,omitempty"`
	To                 []string               `json:"to,omitempty"`
	Cc                 []string               `json:"cc,omitempty"`
	Bcc                []string               `json:"bcc,omitempty"`
	Subject            string                 `json:"subject,omitempty"`
	BodyMarkdown       string                 `json:"body_markdown,omitempty"`
	BodyHTML           string                 `json:"body_html,omitempty"`
	Attachments        []DraftAttachmentInput `json:"attachments,omitempty"`
	Quote              *bool                  `json:"quote,omitempty"`
	Signature          *bool                  `json:"signature,omitempty"`
	IncludeAttachments *bool                  `json:"include_attachments,omitempty"`
	// DeriveRecipients (A04 Teil 2): false = bei reply/reply_all keine
	// Empfänger aus der Ausgangsnachricht, nur die genannten To/Cc/Bcc (auch
	// gar keine); nil = true. false bei new und forward ist ein
	// Eingabefehler (Nachbesserung A04, K1: dort wird nie abgeleitet, ein
	// stilles Ignorieren verdeckte einen Irrtum des Aufrufers).
	DeriveRecipients *bool `json:"derive_recipients,omitempty"`
	// HoldUntil (A13 Teil 1): Vorlagedatum (RFC 3339 oder JJJJ-MM-TT =
	// 06:00 Ortszeit); "" = keins.
	HoldUntil *string `json:"hold_until,omitempty"`
}

// DraftsUpdateInput ist die Eingabe von drafts.update. Ein fehlendes Feld
// bleibt; ein genanntes ersetzt den gespeicherten Wert vollständig (to:
// die ganze Liste, attachments: alle Anhänge, body_markdown bzw.
// body_html: den Text).
type DraftsUpdateInput struct {
	DraftID      int64                   `json:"draft_id"`
	To           *[]string               `json:"to,omitempty"`
	Cc           *[]string               `json:"cc,omitempty"`
	Bcc          *[]string               `json:"bcc,omitempty"`
	Subject      *string                 `json:"subject,omitempty"`
	BodyMarkdown *string                 `json:"body_markdown,omitempty"`
	BodyHTML     *string                 `json:"body_html,omitempty"`
	Attachments  *[]DraftAttachmentInput `json:"attachments,omitempty"`
	Quote        *bool                   `json:"quote,omitempty"`
	Signature    *bool                   `json:"signature,omitempty"`
	// HoldUntil (A13 Teil 1): setzt, ändert ("…") oder hebt ("") das
	// Vorlagedatum auf; nur an einem nie abgelegten Entwurf.
	HoldUntil *string `json:"hold_until,omitempty"`
}

// holdUntilSchema beschreibt hold_until in drafts.create/drafts.update.
const holdUntilSchema = `{"type": "string", "maxLength": 40, "description": "hold date: RFC 3339 or YYYY-MM-DD (06:00 local time); the draft stays in PostKauz only and is put into the Drafts folder at that time (nothing is sent); only for a draft that was never put into the Drafts folder; not in the past, at most 366 days ahead; \"\" lifts the hold"}`

// parseHoldUntil liest hold_until (A13 Teil 1 (a)): nil = nicht genannt;
// "" = aufheben; RFC 3339 oder JJJJ-MM-TT (= HoldDateHour Uhr Wanduhr in
// loc, im Betrieb time.Local; A14 Teil 0 (b): an Tagen mit Zeitumstellung
// bleibt es 06:00, nicht Mitternacht plus sechs Stunden). Vergangenheit
// (Toleranz 60 s) oder mehr als 366 Tage voraus: Eingabefehler.
func parseHoldUntil(v *string, loc *time.Location, now time.Time) (*drafts.HoldChange, error) {
	if v == nil {
		return nil, nil
	}
	s := strings.TrimSpace(*v)
	if s == "" {
		return &drafts.HoldChange{Lift: true}, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		d, derr := time.ParseInLocation("2006-01-02", s, loc)
		if derr != nil {
			return nil, inputErr("hold_until: give RFC 3339 (2026-12-15T09:00:00+01:00) or a date (2026-12-15)")
		}
		y, m, day := d.Date()
		t = time.Date(y, m, day, drafts.HoldDateHour, 0, 0, 0, loc)
	}
	if msg := drafts.ValidateHold(t, now); msg != "" {
		return nil, inputErr("%s", msg)
	}
	return &drafts.HoldChange{Until: t.UTC().Truncate(time.Second)}, nil
}

// HeldNote ist remote_note eines gehaltenen Entwurfs (A13 Teil 1 (e)).
func HeldNote(until time.Time) string {
	return "held until " + timefmt.Format(until.UTC(), time.RFC3339) + "; not in the Drafts folder yet; PostKauz puts it there at that time (nothing is sent)"
}

// draftIDInput ist die Eingabe der Operationen mit nur einem Entwurf.
type draftIDInput struct {
	DraftID int64 `json:"draft_id"`
}

// --- Ausgaben -----------------------------------------------------------------

// DraftPreview ist der Kopf eines Entwurfs und der Anfang seines eigenen
// Texts (erste PreviewChars Zeichen von text/plain ohne Zitat und
// Weiterleitung; die stehen in DraftsWriteOutput.Original, S2.8).
type DraftPreview struct {
	From          string   `json:"from"`
	To            []string `json:"to"`
	Cc            []string `json:"cc"`
	Bcc           []string `json:"bcc"`
	Subject       string   `json:"subject"`
	InReplyTo     string   `json:"in_reply_to,omitempty"`
	Text          string   `json:"text"`
	TextTruncated bool     `json:"text_truncated"`
}

// PreviewChars ist die Länge des Textanfangs in der Vorschau (A02 S2.3).
const PreviewChars = 500

// DraftAttachmentOutput beschreibt einen Anhang eines Entwurfs.
type DraftAttachmentOutput struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256"`
	// Origin: Herkunft des gespeicherten Anhangs (A08): file (lokale Datei),
	// blob (Spiegel), forward (Ausgangsnachricht) oder unknown (gespeichert
	// vor A08, ohne Herkunft). Nachbesserung A08, Punkt 4: So lassen sich
	// Altentwürfe finden, bei denen der Neubau nur den Namen prüfen kann.
	Origin string `json:"origin,omitempty"`
	// Warning: Typ-Widerspruch oder ausführbarer Inhalt (Entscheid 39:
	// erlaubt, gesendet wird der erkannte Typ).
	Warning string `json:"warning,omitempty"`
}

// DraftsWriteOutput ist die Ausgabe von drafts.create und drafts.update.
type DraftsWriteOutput struct {
	// Source: "draft" (S2.8): Kopf und Text sind für den Entwurf
	// geschrieben; Text aus der Ausgangsnachricht steht in Original.
	Source         string `json:"source"`
	DraftID        int64  `json:"draft_id,omitempty"` // fehlt im Trockenlauf von create
	Account        string `json:"account"`
	Kind           string `json:"kind"`
	Status         string `json:"status"`
	PreviousStatus string `json:"previous_status,omitempty"`
	// Changed: neu angelegt bzw. Inhalt geändert (false: Änderung ohne Wirkung).
	Changed          bool                    `json:"changed"`
	MessageID        string                  `json:"message_id,omitempty"`
	OriginalID       int64                   `json:"original_id,omitempty"`
	Preview          DraftPreview            `json:"preview"`
	Original         *OriginalEnvelope       `json:"original,omitempty"`
	DerivedFromEmail *DerivedEnvelope        `json:"derived_from_email,omitempty"`
	Attachments      []DraftAttachmentOutput `json:"attachments"`
	Warnings         []string                `json:"warnings"`
	// ThreadInTrash (A13 Teil 3 (a)): Original oder Verlauf liegen im
	// Papierkorb (nur Gmail-Konten); warnings sagt, was daraus folgt.
	ThreadInTrash *ThreadInTrash `json:"thread_in_trash,omitempty"`
	Notes         []string       `json:"notes"`
	Remote        string         `json:"remote"`
	RemoteNote    string         `json:"remote_note,omitempty"`
	// HoldUntil, HoldBy (A13 Teil 1 (e)): Vorlagedatum (remote: held) und
	// wer es gesetzt hat (cli | key:<name>).
	HoldUntil          string `json:"hold_until,omitempty"`
	HoldBy             string `json:"hold_by,omitempty"`
	PushJobID          int64  `json:"push_job_id,omitempty"`
	ApprovalSuperseded int64  `json:"approval_superseded,omitempty"`
	PreviewHash        string `json:"preview_hash"`
	DryRun             bool   `json:"dry_run"`
}

// OriginUnknown: Anhang eines Entwurfs ohne gespeicherte Herkunft (vor A08).
const OriginUnknown = "unknown"

const draftAttachmentsSchema = `{"type": "array", "items": {"type": "object", "properties": {
      "filename": {"type": "string"}, "content_type": {"type": "string"}, "size": {"type": "integer"},
      "sha256": {"type": "string"},
      "origin": {"type": "string", "enum": ["file", "blob", "forward", "unknown"], "description": "where a stored attachment came from: file (local file), blob (mirrored mail), forward (original message), unknown (stored before the attachment guard; a rebuild can only check its name)"},
      "warning": {"type": "string"}},
      "required": ["filename", "content_type", "size", "sha256"]}}`

const draftPreviewSchema = `{"type": "object", "properties": {
      "from": {"type": "string"}, "to": {"type": "array", "items": {"type": "string"}},
      "cc": {"type": "array", "items": {"type": "string"}}, "bcc": {"type": "array", "items": {"type": "string"}},
      "subject": {"type": "string"}, "in_reply_to": {"type": "string"}, "text": {"type": "string"},
      "text_truncated": {"type": "boolean"}},
      "required": ["from", "to", "cc", "bcc", "subject", "text", "text_truncated"]}`

const draftStatusEnum = `["draft", "pending_approval", "ready", "sent_by_human", "abandoned"]`

const draftsWriteOutputSchema = `{
  "type": "object",
  "properties": {
    "source": {"type": "string", "enum": ["draft"]},
    "draft_id": {"type": "integer"}, "account": {"type": "string"},
    "kind": {"type": "string", "enum": ["new", "reply", "reply_all", "forward"]},
    "status": {"type": "string", "enum": ` + draftStatusEnum + `},
    "previous_status": {"type": "string", "enum": ` + draftStatusEnum + `},
    "changed": {"type": "boolean"}, "message_id": {"type": "string"}, "original_id": {"type": "integer"},
    "preview": ` + draftPreviewSchema + `,
    "original": ` + originalEnvelopeSchema + `,
    "derived_from_email": ` + derivedEnvelopeSchema + `,
    "attachments": ` + draftAttachmentsSchema + `,
    "warnings": {"type": "array", "items": {"type": "string"}},
    "thread_in_trash": ` + threadInTrashSchema + `,
    "notes": {"type": "array", "items": {"type": "string"}},
    "remote": {"type": "string", "enum": ["pending", "pushed", "taken_over", "missing", "scheduled", "held"]},
    "remote_note": {"type": "string"}, "push_job_id": {"type": "integer"},
    "hold_until": {"type": "string", "format": "date-time", "description": "held: put into the Drafts folder at this time (nothing is sent)"},
    "hold_by": {"type": "string", "description": "who set the hold date (cli = the human, key:<name>)"},
    "approval_superseded": {"type": "integer"}, "preview_hash": {"type": "string"},
    "dry_run": {"type": "boolean"}
  },
  "required": ["source", "account", "kind", "status", "changed", "preview", "attachments", "warnings", "notes", "remote", "preview_hash", "dry_run"]
}`

// draftAttachmentInputSchema ist das Schema eines Anhangs in der Eingabe.
const draftAttachmentInputSchema = `{"type": "array", "maxItems": 50, "items": {"type": "object", "properties": {
      "attachment_id": {"type": "integer", "minimum": 1, "description": "id of an attachment of a mirrored message of the same account"},
      "file": {"type": "string", "minLength": 1, "description": "file below attach_dir (relative or absolute)"},
      "filename": {"type": "string", "description": "name in the draft (default: the original name)"}},
      "additionalProperties": false}}`

const addrListSchema = `{"type": "array", "maxItems": 50, "items": {"type": "string", "minLength": 1}}`

// --- Hilfen -------------------------------------------------------------------

// formatAddr schreibt eine Adresse RFC-5322-sicher (A06 Teil 1,
// compose.FormatAddress): Der Text geht an Agenten und CLI und kommt in
// drafts.update und im Neubau zurück in den Parser.
func formatAddr(a store.Addr) string {
	return compose.FormatAddress(a.Name, a.Address)
}

func formatAddrs(l []store.Addr) []string {
	out := make([]string, 0, len(l))
	for _, a := range l {
		out = append(out, formatAddr(a))
	}
	return out
}

func toStoreAddrs(l []compose.Address) []store.Addr {
	out := make([]store.Addr, 0, len(l))
	for _, a := range l {
		out = append(out, store.Addr{Name: a.Name, Address: a.Address})
	}
	return out
}

// SubjectDiffersWarning steht in warnings von drafts.create und
// drafts.update, wenn der Betreff einer Antwort (reply, reply_all) nach
// Entfernen der Präfixe (drafts.NormalizeSubject) von dem des Originals
// abweicht (A06 Teil 5, Offene Frage 3): Gmail im Browser sendete eine
// solche Antwort ohne In-Reply-To und References in einen neuen Verlauf,
// und der Weg über den Verlauf der Versanderkennung greift dann nicht.
// Nichts wird verhindert. Ohne Original im Spiegel (purge) keine Warnung.
const SubjectDiffersWarning = "the subject differs from the original; Gmail may start a new conversation and drop In-Reply-To"

// SimilarSentPrefix leitet den Hinweis similar_sent ein (A14 Teil 1 (e)):
// In den letzten 24 Stunden wurde eine Nachricht mit denselben Empfängern
// (To und Cc), demselben Betreff und fast demselben Text (Jaccard ≥ 0,9)
// gesendet. Nur ein Hinweis; der Entwurf wird angelegt und abgelegt wie
// sonst.
const SimilarSentPrefix = "similar_sent:"

// SimilarSentWarning ist der Hinweis similar_sent mit Zeit und lokaler ID
// der gesendeten Nachricht.
func SimilarSentWarning(id int64, at time.Time) string {
	return SimilarSentPrefix + " a message with the same recipients, subject and text was sent at " + rfc3339(at) +
		" (message " + strconv.FormatInt(id, 10) + "); check before this draft is sent"
}

// NoRecipientsWarning steht in warnings von drafts.create und
// drafts.update, solange der Entwurf keinen Empfänger hat (To, Cc und Bcc
// leer): Anlegen und Ändern geht (Entwurf in Arbeit), drafts.request_ready
// lehnt ihn mit no_recipients ab (Gegenprüfung S2.9, B1).
const NoRecipientsWarning = "the draft has no recipient (to, cc and bcc are empty); add one before drafts.request_ready"

// attachmentWarning formuliert Entscheid 39. Der Anhang wird über seine
// Stelle in attachments genannt, nie über den Namen: Der Name kann aus einer
// E-Mail stammen (weitergeleiteter Anhang), und warnings steht ohne Hülle
// (Gegenprüfung S2.8, W3). Der Typ ist der aus dem Inhalt erkannte.
func attachmentWarning(i int, a store.DraftAttachment) string {
	switch {
	case a.Executable:
		return fmt.Sprintf("attachments[%d] is a program or script (%s); mail clients may block it", i, a.ContentType)
	case a.Mismatch:
		return fmt.Sprintf("attachments[%d]: its name or declared type does not match the content; it is sent as %s", i, a.ContentType)
	}
	return ""
}

func attachmentOutputs(atts []store.DraftAttachment) ([]DraftAttachmentOutput, []string) {
	out := []DraftAttachmentOutput{}
	warn := []string{}
	for i, a := range atts {
		w := attachmentWarning(i, a)
		origin := a.Source
		if origin == "" {
			origin = OriginUnknown
		}
		out = append(out, DraftAttachmentOutput{Filename: a.Filename, ContentType: a.ContentType, Size: a.Size, SHA256: a.SHA256,
			Origin: origin, Warning: w})
		if w != "" {
			warn = append(warn, w)
		}
	}
	return out, warn
}

// composeNotes übersetzt die Hinweise des Nachrichtenbaus.
var composeNotes = map[string]string{
	compose.NoteNoIdentity:       drafts.NoteNoIdentity,
	compose.NoteSubjectTruncated: "the derived subject was cut to 500 characters",
	compose.NoteContentRemoved:   "the HTML cleaner removed something (scripts, forms, remote images or links other than https/mailto)",
	compose.NoteRecipientDropped: "an invalid address of the original message was left out",
	compose.NoteQuoteTruncated:   "the quoted or forwarded text of the original message was shortened to 200000 characters",
}

func addNote(notes []string, n string) []string {
	if n == "" || slices.Contains(notes, n) {
		return notes
	}
	return append(notes, n)
}

// headersOf sind die Kopfzeilen, die der Entwurf speichert (headers_json):
// In-Reply-To und References einer Antwort.
func headersOf(m *compose.Message) string {
	h := map[string]string{}
	if m.InReplyTo != "" {
		h[drafts.HeaderInReplyTo] = "<" + m.InReplyTo + ">"
	}
	if len(m.References) > 0 {
		refs := make([]string, len(m.References))
		for i, r := range m.References {
			refs[i] = "<" + r + ">"
		}
		h["References"] = strings.Join(refs, " ")
	}
	b, _ := json.Marshal(h)
	return string(b)
}

// composeOptions ist der Inhalt von drafts.compose_options.
type composeOptions struct {
	Quote     bool `json:"quote"`
	Signature bool `json:"signature"`
	// Derived: Felder, die aus einer E-Mail übernommen wurden
	// (compose.Message.Derived und Anhänge aus dem Spiegel ohne eigenen
	// Namen; Gegenprüfung S2.8, W3). nil = unbekannt (Entwurf von vor
	// dieser Nachbesserung): derivedFields schätzt dann vorsichtig.
	Derived *[]string `json:"derived,omitempty"`
}

func parseOptions(s string) composeOptions {
	o := composeOptions{Quote: true, Signature: true}
	if s != "" {
		_ = json.Unmarshal([]byte(s), &o)
	}
	return o
}

func (o composeOptions) String() string {
	b, _ := json.Marshal(o)
	return string(b)
}

// accountName liefert den Namen eines Kontos per ID.
func (o *draftOps) accountByID(ctx context.Context, id int64) (store.Account, error) {
	list, err := o.accounts.ListAccounts(ctx)
	if err != nil {
		return store.Account{}, err
	}
	for _, a := range list {
		if a.ID == id {
			return a.Account, nil
		}
	}
	return store.Account{}, fmt.Errorf("%w: id %d", store.ErrAccountNotFound, id)
}

// attachBudget ist das Restbudget der Anhänge eines Aufrufs
// ([draft] max_attachment_bytes): Jeder geladene Anhang zieht seine Größe
// ab, der nächste wird höchstens bis zum Rest gelesen. Vorher las jeder
// Anhang einzeln bis zur vollen Grenze, und erst der Nachrichtenbau prüfte
// die Summe (Gegenprüfung S2.3, K2): 50 Anhänge à 25 MiB lagen dann im
// Speicher, bevor die Ablehnung kam.
type attachBudget struct{ left int64 }

func (o *draftOps) newBudget() *attachBudget { return &attachBudget{left: o.cfg.maxBytes()} }

var errAttachTooLarge = &DeniedError{Reason: string(compose.ReasonTooLarge), Msg: "attachments exceed the limit in total"}

// readBlob liest einen Blob vollständig, höchstens bis zum Restbudget, und
// zieht seine Größe davon ab.
func (o *draftOps) readBlob(sha string, b *attachBudget) ([]byte, error) {
	if b.left < 0 {
		return nil, errAttachTooLarge
	}
	rc, err := o.blobs.Get(sha)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	data, err := io.ReadAll(io.LimitReader(rc, b.left+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > b.left {
		return nil, errAttachTooLarge
	}
	b.left -= int64(len(data))
	return data, nil
}

// loadFile liest einen Dateianhang unter attach_dir, höchstens bis zum
// Restbudget.
func (o *draftOps) loadFile(field, file string, b *attachBudget) ([]byte, string, error) {
	if b.left <= 0 {
		return nil, "", errAttachTooLarge
	}
	data, name, err := compose.LoadFile(field, o.cfg.AttachDir, file, b.left, o.cfg.AttachGuard)
	if err != nil {
		return nil, "", draftErr(err)
	}
	b.left -= int64(len(data))
	return data, name, nil
}

// original lädt die Ausgangsnachricht aus dem Spiegel (lokale ID oder
// Message-ID im Konto acc) und parst ihre Rohmail. withAttachments lädt
// ihre Anhänge (nicht inline) für eine Weiterleitung.
func (o *draftOps) original(ctx context.Context, acc *store.Account, id int64, mid string, withAttachments bool, budget *attachBudget) (store.Message, *compose.Original, []string, error) {
	var notes []string
	if id == 0 {
		if acc == nil {
			return store.Message{}, nil, nil, inputErr("give the account of the original message (or its local id)")
		}
		var err error
		if id, err = messageByHeader(ctx, o.msgs, acc.ID, mid); err != nil {
			return store.Message{}, nil, nil, err
		}
	}
	m, err := o.msgs.MessageByID(ctx, id)
	if err != nil {
		return m, nil, nil, err
	}
	if acc != nil && m.AccountID != acc.ID {
		return m, nil, nil, inputErr("message %d belongs to another account", m.ID)
	}
	if m.BlobSHA256 == "" {
		return m, nil, nil, inputErr("message %d has no stored raw message", m.ID)
	}
	rc, err := o.blobs.Get(m.BlobSHA256)
	if err != nil {
		return m, nil, nil, fmt.Errorf("original message %d: %w", m.ID, err)
	}
	pm, err := mimeparse.Parse(rc, mimeparse.Options{InternalDate: m.InternalDate})
	_ = rc.Close()
	if err != nil {
		return m, nil, nil, fmt.Errorf("original message %d: %w", m.ID, err)
	}
	orig := compose.OriginalFrom(pm)
	if withAttachments {
		atts, err := o.msgs.AttachmentsByMessage(ctx, m.ID)
		if err != nil {
			return m, nil, nil, err
		}
		for _, a := range atts {
			if a.Inline {
				continue
			}
			if a.SHA256 == "" || a.Truncated {
				notes = addNote(notes, fmt.Sprintf("attachment %d of the original message is not included (not stored when mirrored)", a.ID))
				continue
			}
			data, err := o.readBlob(a.SHA256, budget)
			if err != nil {
				return m, nil, nil, draftErr(err)
			}
			orig.Attachments = append(orig.Attachments, compose.Attachment{Filename: a.Filename, ContentType: a.DeclaredType, Data: data})
		}
	}
	return m, &orig, notes, nil
}

// loadedAttachment ist ein aufgelöster Anhang der Eingabe.
type loadedAttachment struct {
	att compose.Attachment
}

// attachments löst die Anhänge der Eingabe auf: IDs aus dem Spiegel
// (desselben Kontos), Dateien unter attach_dir.
func (o *draftOps) attachments(ctx context.Context, acc store.Account, in []DraftAttachmentInput, budget *attachBudget) ([]loadedAttachment, error) {
	var out []loadedAttachment
	for i, a := range in {
		field := fmt.Sprintf("attachments[%d]", i)
		switch {
		case (a.AttachmentID > 0) == (a.File != ""):
			return nil, inputErr("%s: give either attachment_id or file", field)
		case a.AttachmentID > 0:
			sa, _, err := o.msgs.AttachmentByID(ctx, a.AttachmentID)
			if err != nil {
				return nil, err
			}
			if sa.AccountID != acc.ID {
				return nil, inputErr("%s: attachment %d belongs to another account", field, a.AttachmentID)
			}
			if sa.SHA256 == "" || sa.Truncated {
				return nil, inputErr("%s: attachment %d was not stored when mirrored", field, a.AttachmentID)
			}
			data, err := o.readBlob(sa.SHA256, budget)
			if err != nil {
				return nil, draftErr(err)
			}
			name := a.Filename
			if name == "" {
				name = sa.Filename
			}
			out = append(out, loadedAttachment{att: compose.Attachment{Filename: name, ContentType: sa.DeclaredType, Data: data}})
		default:
			data, name, err := o.loadFile(field, a.File, budget)
			if err != nil {
				return nil, err
			}
			if a.Filename != "" {
				name = a.Filename
			}
			out = append(out, loadedAttachment{att: compose.Attachment{Filename: name, Data: data, Origin: compose.SourceFile}})
		}
	}
	return out, nil
}

// storedAttachments lädt die gespeicherten Anhänge eines Entwurfs als Daten
// (Neubau bei einer Änderung).
func (o *draftOps) storedAttachments(atts []store.DraftAttachment, budget *attachBudget) ([]loadedAttachment, error) {
	var out []loadedAttachment
	for _, a := range atts {
		data, err := o.readBlob(a.SHA256, budget)
		if err != nil {
			return nil, draftErr(err)
		}
		out = append(out, loadedAttachment{att: compose.Attachment{Filename: a.Filename, ContentType: a.Declared, Data: data,
			Origin: storedOrigin(a.Source)}})
	}
	return out, nil
}

// storedOrigin bildet die gespeicherte Herkunft eines Entwurfsanhangs auf
// compose ab (A08). Ohne Angabe (Entwürfe vor A08) gilt der Anhang als
// Datei: Build prüft dann den Namen gegen die Anhang-Sperre, damit ein
// vorher angelegter Entwurf mit gesperrtem Anhang nicht abgelegt wird.
func storedOrigin(source string) string {
	switch source {
	case compose.SourceBlob:
		return ""
	case compose.SourceForward:
		return compose.SourceForward
	}
	return compose.SourceFile
}

// putFiles legt die Anhänge in den Blob-Store (nicht im Trockenlauf), auch
// die aus dem Spiegel und die schon gespeicherten eines Entwurfs: Put
// erneuert das Dateidatum eines vorhandenen Blobs und legt einen
// inzwischen entfernten neu an. Sonst könnten purge (Quelle weg) und
// blob gc zwischen Einlesen und Speichern den Blob löschen, und der
// Entwurf verwiese ins Leere (zweite Nachbesserung T3, Punkt 5).
func (o *draftOps) putFiles(ctx context.Context, atts []loadedAttachment) error {
	for _, a := range atts {
		if _, err := o.blobs.PutContext(ctx, bytes.NewReader(a.att.Data)); err != nil {
			return fmt.Errorf("store attachment: %w", err)
		}
	}
	return nil
}

// identity wählt die Identität: sel = Adresse oder ID einer Identität des
// Kontos; leer = die Standardidentität (ok = false: keine). Passt sel nur
// als andere Gmail-Schreibweise (mailaddr.Key), nennt note, welche
// Identität mit welcher Adresse genommen wurde (dritte Nachbesserung T3,
// Punkt 9d); sonst ist note leer.
func (o *draftOps) identity(ctx context.Context, accountID int64, sel string) (i store.Identity, ok bool, note string, err error) {
	list, err := o.svc.Store.Identities(ctx, accountID)
	if err != nil {
		return store.Identity{}, false, "", err
	}
	i, ok, err = pickIdentity(list, sel)
	if err != nil {
		return i, ok, "", err
	}
	if ok {
		if sel = strings.TrimSpace(sel); sel != "" && mailaddr.Lower(sel) != mailaddr.Lower(i.Email) && sel != strconv.FormatInt(i.ID, 10) {
			note = fmt.Sprintf("identity %d (%s) was used: %s is another spelling of its Gmail address", i.ID, i.Email, sel)
		}
		return i, true, note, nil
	}
	if strings.TrimSpace(sel) != "" {
		return store.Identity{}, false, "", inputErr("unknown identity for this account; list them with: identity list")
	}
	return store.Identity{}, false, "", nil
}

// pickIdentity wählt aus den Identitäten eines Kontos: sel leer = die
// Standardidentität, sonst nach matchIdentities. Exakte Treffer gehen vor
// (bei Altbestand mit zwei gleichen Schreibweisen der erste, wie bisher);
// passen nur mehrere andere Schreibweisen (Altbestand aus der Zeit vor der
// Dublettenprüfung von identities.add), ist die Wahl mehrdeutig und
// verlangt die ID. ok = false: keine passende Identität.
func pickIdentity(list []store.Identity, sel string) (store.Identity, bool, error) {
	if strings.TrimSpace(sel) == "" {
		for _, i := range list {
			if i.IsDefault {
				return i, true, nil
			}
		}
		return store.Identity{}, false, nil
	}
	found, byKey := matchIdentities(list, sel)
	switch {
	case len(found) == 0:
		return store.Identity{}, false, nil
	case len(found) > 1 && byKey:
		return store.Identity{}, false, errAmbiguousSpelling(len(found))
	}
	return found[0], true, nil
}

// matchIdentities sucht in list die Identitäten zu sel (Adresse oder ID,
// nicht leer): erst exakt (ID oder dieselbe Schreibweise ohne Rücksicht auf
// ASCII-Groß- und Kleinschreibung, mailaddr.Lower), sonst nach mailaddr.Key
// (andere Gmail-Schreibweise derselben Adresse: Punkte, Zusatz ab „+“,
// googlemail.com; zweite Nachbesserung T3, Punkt 9). byKey meldet den
// zweiten Weg.
func matchIdentities(list []store.Identity, sel string) (found []store.Identity, byKey bool) {
	sel = mailaddr.Lower(sel)
	for _, i := range list {
		if mailaddr.Lower(i.Email) == sel || strconv.FormatInt(i.ID, 10) == sel {
			found = append(found, i)
		}
	}
	if len(found) > 0 || !strings.Contains(sel, "@") {
		return found, false
	}
	k := mailaddr.Key(sel)
	for _, i := range list {
		if mailaddr.Key(i.Email) == k {
			found = append(found, i)
		}
	}
	return found, true
}

// errAmbiguousSpelling: Die Adresse passt nur als andere Schreibweise, und
// das zu mehreren Identitäten.
func errAmbiguousSpelling(n int) error {
	return inputErr("the address matches %d identities in other spellings (Gmail ignores dots and +tags); choose one by ID (identity list)", n)
}

// draftIdentity ist der Absender beim Neubau eines gespeicherten Entwurfs:
// Name und Adresse aus der Kopie im Entwurf (eine spätere Änderung der
// Identität ändert keinen Entwurf still), Signatur, Reply-To und Präfixe
// aus der Identität, solange es sie gibt (sonst ohne Signatur).
func (o *draftOps) draftIdentity(ctx context.Context, d store.Draft) (compose.Identity, error) {
	ci := compose.Identity{}
	if d.IdentityID > 0 {
		ident, err := o.svc.Store.Identity(ctx, d.IdentityID)
		switch {
		case err == nil:
			ci = composeIdentity(ident)
		case !drafts.IsNotFound(err):
			return ci, err
		}
	}
	ci.Name, ci.Email = d.FromName, d.FromEmail
	return ci, nil
}

func composeIdentity(i store.Identity) compose.Identity {
	return compose.Identity{Name: i.Name, Email: i.Email, ReplyTo: i.ReplyTo, SignatureText: i.SignatureText,
		SignatureHTML: i.SignatureHTML, ReplyPrefix: i.ReplyPrefix, ForwardPrefix: i.ForwardPrefix}
}

// build ruft den Nachrichtenbau.
func (o *draftOps) build(in compose.Input) (*compose.Message, error) {
	in.QuoteLine = o.cfg.QuoteLine
	in.AttachDir = o.cfg.AttachDir
	in.AttachGuard = o.cfg.AttachGuard
	in.Limits = compose.Limits{MaxAttachmentBytes: o.cfg.maxBytes()}
	if in.Now == nil {
		in.Now = o.cfg.now // der Push setzt Date selbst (rebuildAt)
	}
	in.Rand = o.cfg.Rand
	if in.Rand == nil {
		in.Rand = rand.Reader
	}
	m, err := compose.Build(in)
	return m, draftErr(err)
}

// content bildet die gebaute Nachricht auf den gespeicherten Inhalt ab.
func content(m *compose.Message, md, html string, opts composeOptions) drafts.Content {
	c := drafts.Content{To: toStoreAddrs(m.To), Cc: toStoreAddrs(m.Cc), Bcc: toStoreAddrs(m.Bcc), Subject: m.Subject,
		BodyMarkdown: md, BodyText: m.BodyText, BodyHTML: html, HeadersJSON: headersOf(m), ComposeOptions: opts.String()}
	for _, a := range m.Attachments {
		c.Attachments = append(c.Attachments, store.DraftAttachment{SHA256: a.SHA256, Filename: a.Filename, ContentType: a.ContentType,
			Size: a.Size, Declared: a.Declared, Mismatch: a.Mismatch, Executable: a.Executable, Source: a.Source})
	}
	return c
}

func preview(d store.Draft, own string) DraftPreview {
	text, cut := truncateRunes(own, PreviewChars)
	p := DraftPreview{From: formatAddr(store.Addr{Name: d.FromName, Address: d.FromEmail}), To: formatAddrs(d.To), Cc: formatAddrs(d.Cc),
		Bcc: formatAddrs(d.Bcc), Subject: d.Subject, Text: text, TextTruncated: cut}
	var h map[string]any
	if json.Unmarshal([]byte(d.HeadersJSON), &h) == nil {
		if v, ok := h[drafts.HeaderInReplyTo].(string); ok {
			p.InReplyTo = v
		}
	}
	return p
}

// PreviewMissingNote steht in notes, wenn der Entwurf gespeichert ist, sein
// Text für die Vorschau sich aber nicht lesen ließ (A17 Teil 5 (a)).
const PreviewMissingNote = "the draft is saved, but its preview text could not be read; see drafts.get"

// readFailed schreibt einen Lesefehler nach dem Speichern ins Log: nur
// Fehlerart und Entwurfs-ID, kein Inhalt.
func (o *draftOps) readFailed(what string, draftID int64, err error) {
	if o.log != nil {
		o.log.Warn(what+" check failed", "draft_id", draftID, "error_kinds", ErrorKinds(err))
	}
}

func (o *draftOps) writeOutput(ctx context.Context, acc string, res drafts.Result, notes []string, dry bool) (DraftsWriteOutput, error) {
	// A17 Teil 5 (a), wie similar_sent seit A15 (Entschiedene Frage 105):
	// Der Entwurf ist hier schon gespeichert. Scheitert nur noch ein Lesen
	// für die Antwort, bleibt sie ein Erfolg ohne diesen Teil (sonst legte
	// eine Wiederholung den Entwurf doppelt an).
	d := res.Draft
	own, orig, err := o.textParts(ctx, d, PreviewChars)
	if err != nil {
		o.readFailed("preview text", d.ID, err)
		own, orig = "", nil
		notes = append(notes, PreviewMissingNote)
	}
	out := DraftsWriteOutput{Source: DraftSource, DraftID: d.ID, Account: acc, Kind: d.Kind, Status: string(res.To), Changed: res.Changed,
		MessageID: d.MessageIDHeader, OriginalID: d.InReplyToMsg, Preview: preview(d, own), Original: orig,
		DerivedFromEmail: derivedEnvelope(d), Notes: []string{},
		Remote: d.RemoteState, PushJobID: res.PushJobID, PreviewHash: d.PreviewHash, DryRun: dry}
	if out.RemoteNote, _, err = o.noteFor(ctx, d); err != nil {
		o.readFailed("remote_note", d.ID, err)
	}
	if drafts.Held(d, o.svc.Clock()) {
		out.Remote, out.HoldUntil, out.HoldBy = drafts.RemoteHeld, rfc3339(d.Hold.Until), d.Hold.By
	}
	if res.From != "" {
		out.PreviousStatus = string(res.From)
	}
	if res.Approval != nil && res.Approval.Decision == drafts.DecisionSuperseded {
		out.ApprovalSuperseded = res.Approval.ID
	}
	out.Attachments, out.Warnings = attachmentOutputs(d.Attachments)
	if drafts.CheckRecipients(d) != nil {
		out.Warnings = append(out.Warnings, NoRecipientsWarning)
	}
	if differs, err := o.subjectDiffers(ctx, d); err != nil {
		o.readFailed("subject", d.ID, err)
	} else if differs {
		out.Warnings = append(out.Warnings, SubjectDiffersWarning)
	}
	if tt, w, err := o.threadInTrash(ctx, d); err != nil {
		o.readFailed("thread_in_trash", d.ID, err)
	} else {
		out.ThreadInTrash = tt
		if w != "" {
			out.Warnings = append(out.Warnings, w)
		}
	}
	if res.Changed {
		// A14 Teil 1 (e): neu angelegt oder Inhalt geändert.
		// A15 Teil 0 (c): Der Entwurf ist schon gespeichert; scheitert nur
		// diese Prüfung, bleibt die Antwort ein Erfolg ohne Hinweis (sonst
		// legte eine Wiederholung den Entwurf doppelt an). Ins Log nur
		// Fehlerart und Entwurfs-ID, kein Inhalt.
		if m, ok, err := o.similarSent(ctx, d); err != nil {
			o.readFailed("similar_sent", d.ID, err)
		} else if ok {
			out.Warnings = append(out.Warnings, SimilarSentWarning(m.ID, m.Date))
		}
	}
	for _, n := range append(res.Notes, notes...) {
		out.Notes = addNote(out.Notes, n)
	}
	if dry {
		// Im Trockenlauf wird nichts gespeichert: keine ID, keine
		// Message-ID (sie entsteht beim Anlegen), kein Job.
		if res.From == "" {
			out.DraftID, out.MessageID = 0, ""
		}
		out.PushJobID = 0
		if out.Changed {
			out.RemoteNote = "dry run: nothing was saved or queued"
		}
	}
	return out, nil
}

// ThreadInTrash ist der Stand des Verlaufs eines Originals im Papierkorb
// (A13 Teil 3 (a)): Original, Zahl der anderen Nachrichten (ohne eigene
// Kopien) und der eigenen Kopien von PostKauz.
type ThreadInTrash struct {
	Original  bool `json:"original"`
	Others    int  `json:"others"`
	OwnCopies int  `json:"own_copies"`
}

const threadInTrashSchema = `{"type": "object", "description": "the original or other messages of its conversation are in the trash (Gmail accounts only); own_copies are earlier copies PostKauz put there (they alone cause no warning)",
      "properties": {"original": {"type": "boolean"}, "others": {"type": "integer"}, "own_copies": {"type": "integer"}},
      "required": ["original", "others", "own_copies"], "additionalProperties": false}`

// ThreadInTrashWarning ist der Satz in warnings (A13 Teil 3 (a)); er rät
// nicht, die ganze Konversation zurückzuholen.
func ThreadInTrashWarning(draftID int64, t ThreadInTrash) string {
	what := "the original message is in the trash"
	switch {
	case t.Original && t.Others > 0:
		what = fmt.Sprintf("the original message and %d other messages of its conversation are in the trash", t.Others)
	case t.Others > 0:
		what = fmt.Sprintf("%d other messages of the conversation of the original are in the trash", t.Others)
	}
	return what + ": Gmail may file the sent reply in the trash too; then it does not show under Sent and PostKauz does not " +
		"detect it as sent (the draft would close as copy_gone); move those messages out of the trash before sending; in Gmail " +
		"this usually brings back the whole conversation with earlier draft copies, remove those with draft cleanup " +
		strconv.FormatInt(draftID, 10)
}

// threadInTrash prüft für offene Antworten und Weiterleitungen mit
// Original im Spiegel, ob Original oder Verlauf im Papierkorb liegen (nur
// Gmail-Konten). Eigene Kopien zählen nur in own_copies und warnen allein
// nicht (Entschiedene Frage 96). nil: nichts im Papierkorb oder nicht
// zutreffend.
func (o *draftOps) threadInTrash(ctx context.Context, d store.Draft) (*ThreadInTrash, string, error) {
	switch drafts.Kind(d.Kind) {
	case drafts.KindReply, drafts.KindReplyAll, drafts.KindForward:
	default:
		return nil, "", nil
	}
	if d.InReplyToMsg <= 0 || drafts.Status(d.Status).Closed() || o.svc == nil {
		return nil, "", nil
	}
	if _, err := o.svc.Store.MessageByID(ctx, d.InReplyToMsg); errors.Is(err, store.ErrMessageNotFound) {
		return nil, "", nil
	} else if err != nil {
		return nil, "", err
	}
	tt, err := o.svc.Store.ThreadTrashOf(ctx, d.AccountID, d.InReplyToMsg)
	if err != nil || !tt.Gmail || (!tt.Original && tt.Others == 0 && tt.OwnCopies == 0) {
		return nil, "", err
	}
	out := &ThreadInTrash{Original: tt.Original, Others: tt.Others, OwnCopies: tt.OwnCopies}
	if !tt.Original && tt.Others == 0 {
		return out, "", nil
	}
	return out, ThreadInTrashWarning(d.ID, *out), nil
}

// subjectDiffers meldet, ob der Betreff einer Antwort nach
// NormalizeSubject von dem ihres Originals im Spiegel abweicht (A06 Teil 5,
// SubjectDiffersWarning). Weiterleitungen, neue Entwürfe und Antworten ohne
// Original im Spiegel: false.
func (o *draftOps) subjectDiffers(ctx context.Context, d store.Draft) (bool, error) {
	if (d.Kind != string(drafts.KindReply) && d.Kind != string(drafts.KindReplyAll)) || d.InReplyToMsg <= 0 {
		return false, nil
	}
	m, err := o.svc.Store.MessageByID(ctx, d.InReplyToMsg)
	if errors.Is(err, store.ErrMessageNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	own := drafts.NormalizeSubject(d.Subject)
	if own == drafts.NormalizeSubject(m.Subject) {
		return false, nil
	}
	// Nachbesserung 1: wie der Nachrichtenbau ableitet (Präfix der
	// Identität, auf 500 Zeichen gekürzt); ein langer Originalbetreff ist
	// sonst nie gleich dem gekürzten.
	prefix := ""
	if d.IdentityID > 0 {
		if id, err := o.svc.Store.Identity(ctx, d.IdentityID); err == nil {
			prefix = id.ReplyPrefix
		} else if !drafts.IsNotFound(err) {
			return false, err
		}
	}
	return own != drafts.NormalizeSubject(compose.DerivedReplySubject(m.Subject, prefix)), nil
}

// --- drafts.create -------------------------------------------------------------

// DraftsCreate legt einen Entwurf an (R2: lokal, dazu der Job draft_push,
// der die Kopie per IMAP APPEND in den Entwürfe-Ordner legt, E1). Mit
// Trockenlauf: nur die Vorschau (Kopf und die ersten 500 Zeichen), nichts
// gespeichert, nichts eingereiht.
func DraftsCreate(d Deps) Operation {
	o := newDraftOps(d)
	return Operation{
		Name:    "drafts.create",
		Scope:   policy.ScopeMailDraft,
		Risk:    policy.R2,
		Summary: "Create a draft (new, reply, reply to all, forward); a sync later puts it into the Drafts folder. Nothing is ever sent.",
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "account": {"type": "string", "pattern": "^[a-z0-9][a-z0-9-]{0,62}$", "description": "account name (default: the account of the original message, or the only account)"},
    "kind": {"type": "string", "enum": ["new", "reply", "reply_all", "forward"]},
    "in_reply_to": {"type": "integer", "minimum": 1, "description": "local id of the original message (reply, reply_all, forward)"},
    "in_reply_to_message_id": {"type": "string", "minLength": 1, "description": "Message-ID of the original message instead of its local id"},
    "identity": {"type": "string", "description": "address or id of an identity of the account (default: the default identity)"},
    "to": ` + addrListSchema + `,
    "cc": ` + addrListSchema + `,
    "bcc": ` + addrListSchema + `,
    "subject": {"type": "string", "description": "at most 500 characters (longer: denied too_large); default for reply/forward: the subject of the original with Re:/Fwd:"},
    "body_markdown": {"type": "string", "description": "at most 200000 characters (longer: denied too_large)"},
    "body_html": {"type": "string", "description": "at most 200000 characters (longer: denied too_large)"},
    "attachments": ` + draftAttachmentInputSchema + `,
    "quote": {"type": "boolean", "description": "quote the original (reply, reply_all; default true)"},
    "signature": {"type": "boolean", "description": "append the signature of the identity (default true)"},
    "include_attachments": {"type": "boolean", "description": "forward: include the attachments of the original (default true)"},
    "derive_recipients": {"type": "boolean", "description": "reply, reply_all: add the given to/cc/bcc to the recipients taken from the original (default true); false = only the given to/cc/bcc, none is allowed (the draft stays in the thread; a human adds the recipient later); false with kind new or forward is invalid input"},
    "hold_until": ` + holdUntilSchema + `
  },
  "required": ["kind"],
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(draftsWriteOutputSchema),
		Redact:       redactDraftInput,
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in DraftsCreateInput
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			kind := compose.Kind(in.Kind)
			if !drafts.ValidKind(drafts.Kind(kind)) {
				return nil, inputErr("unknown kind (new, reply, reply_all, forward)")
			}
			hasOrig := in.InReplyTo > 0 || in.InReplyToMessageID != ""
			switch {
			case kind == compose.KindNew && hasOrig:
				return nil, inputErr("a new draft has no original message; use kind reply or forward")
			case kind != compose.KindNew && !hasOrig:
				return nil, inputErr("%s needs the original message (in_reply_to or in_reply_to_message_id)", kind)
			case in.InReplyTo > 0 && in.InReplyToMessageID != "":
				return nil, inputErr("give either in_reply_to or in_reply_to_message_id")
			case in.BodyMarkdown != "" && in.BodyHTML != "":
				return nil, inputErr("give either body_markdown or body_html")
			case in.DeriveRecipients != nil && !*in.DeriveRecipients && kind != compose.KindReply && kind != compose.KindReplyAll:
				return nil, inputErr("derive_recipients: false is allowed only with kind reply or reply_all")
			}
			hold, err := parseHoldUntil(in.HoldUntil, time.Local, o.svc.Clock())
			if err != nil {
				return nil, err
			}

			// Konto: das der Ausgangsnachricht, sonst das genannte bzw. einzige.
			var acc store.Account
			var accp *store.Account
			if in.Account != "" || in.InReplyTo == 0 {
				a, err := ResolveAccount(ctx, o.accounts, in.Account)
				if err != nil {
					return nil, err
				}
				acc, accp = a, &a
			}
			var orig *compose.Original
			var origID int64
			var notes []string
			budget := o.newBudget() // eigene und weitergeleitete Anhänge zusammen (K2)
			if hasOrig {
				m, og, n, err := o.original(ctx, accp, in.InReplyTo, in.InReplyToMessageID, kind == compose.KindForward && boolOr(in.IncludeAttachments, true), budget)
				if err != nil {
					return nil, err
				}
				orig, origID, notes = og, m.ID, n
				if accp == nil {
					if acc, err = o.accountByID(ctx, m.AccountID); err != nil {
						return nil, err
					}
				}
			}
			ident, hasIdent, identNote, err := o.identity(ctx, acc.ID, in.Identity)
			if err != nil {
				return nil, err
			}
			notes = addNote(notes, identNote)
			atts, err := o.attachments(ctx, acc, in.Attachments, budget)
			if err != nil {
				return nil, err
			}
			own, err := o.svc.OwnAddresses(ctx, acc.ID)
			if err != nil {
				return nil, err
			}
			opts := composeOptions{Quote: boolOr(in.Quote, true), Signature: boolOr(in.Signature, true)}
			ci := compose.NewInput(kind)
			ci.AccountAddress, ci.OwnAddresses, ci.Original = acc.Email, own, orig
			if hasIdent {
				ci.Identity = composeIdentity(ident)
			}
			ci.To, ci.Cc, ci.Bcc, ci.Subject = in.To, in.Cc, in.Bcc, in.Subject
			// A04 Teil 2: derive_recipients=false wie beim Ändern eines
			// gespeicherten Entwurfs: nur die genannten Empfänger.
			ci.ExplicitRecipients = !boolOr(in.DeriveRecipients, true)
			ci.BodyMarkdown, ci.BodyHTML = in.BodyMarkdown, in.BodyHTML
			ci.Quote, ci.Signature, ci.IncludeAttachments = opts.Quote, opts.Signature, boolOr(in.IncludeAttachments, true)
			for _, a := range atts {
				ci.Attachments = append(ci.Attachments, a.att)
			}
			msg, err := o.build(ci)
			if err != nil {
				return nil, err
			}
			for _, n := range msg.Notes {
				notes = addNote(notes, composeNotes[n])
			}
			if !call.DryRun {
				if err := o.putFiles(ctx, atts); err != nil {
					return nil, err
				}
				// Ebenso die übernommenen Anhänge einer Weiterleitung.
				if orig != nil {
					for _, a := range orig.Attachments {
						if _, err := o.blobs.PutContext(ctx, bytes.NewReader(a.Data)); err != nil {
							return nil, fmt.Errorf("store attachment: %w", err)
						}
					}
				}
			}
			derived := derivedOnBuild(msg, in.Attachments)
			opts.Derived = &derived
			nd := drafts.NewDraft{AccountID: acc.ID, IdentityID: ident.ID, Kind: drafts.Kind(kind), InReplyToMsg: origID,
				Content: content(msg, in.BodyMarkdown, in.BodyHTML, opts), CreatedBy: call.Key.ID}
			if hold != nil && !hold.Lift {
				nd.HoldUntil = hold.Until
			}
			res, err := o.as(call, "drafts.create", policy.ScopeMailDraft).Create(ctx, nd)
			if err != nil {
				return nil, draftErr(err)
			}
			return o.writeOutput(ctx, acc.Name, res, notes, call.DryRun)
		},
	}
}

func boolOr(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

// --- drafts.update -------------------------------------------------------------

// DraftsUpdate ändert einen Entwurf (R2 wie create: die geänderte Kopie
// kommt wieder per Job in den Entwürfe-Ordner). Eine Änderung in
// pending_approval oder ready setzt den Entwurf auf draft und die Freigabe
// auf superseded (E7); nach sent_by_human/abandoned draft_closed, nach
// Übernahme im Mailclient draft_taken_over (E6).
func DraftsUpdate(d Deps) Operation {
	o := newDraftOps(d)
	return Operation{
		Name:    "drafts.update",
		Scope:   policy.ScopeMailDraft,
		Risk:    policy.R2,
		Summary: "Change a draft; a changed draft goes back to status draft and needs a new approval. Nothing is ever sent.",
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "draft_id": {"type": "integer", "minimum": 1},
    "to": ` + addrListSchema + `,
    "cc": ` + addrListSchema + `,
    "bcc": ` + addrListSchema + `,
    "subject": {"type": "string", "description": "at most 500 characters (longer: denied too_large); empty for reply/forward: derived from the original again"},
    "body_markdown": {"type": "string", "description": "replaces the text (and a former body_html); at most 200000 characters (longer: denied too_large)"},
    "body_html": {"type": "string", "description": "replaces the text (and a former body_markdown); at most 200000 characters (longer: denied too_large)"},
    "attachments": ` + draftAttachmentInputSchema + `,
    "quote": {"type": "boolean"},
    "signature": {"type": "boolean"},
    "hold_until": ` + holdUntilSchema + `
  },
  "required": ["draft_id"],
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(draftsWriteOutputSchema),
		Redact:       redactDraftInput,
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in DraftsUpdateInput
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			if in.BodyMarkdown != nil && in.BodyHTML != nil {
				return nil, inputErr("give either body_markdown or body_html")
			}
			if _, err := parseHoldUntil(in.HoldUntil, time.Local, o.svc.Clock()); err != nil {
				return nil, err
			}
			// Lesen, zusammenführen und bauen geschieht außerhalb der
			// Schreibtransaktion; der Dienst schreibt nur, wenn der Entwurf
			// noch der gelesene ist (Fingerprint). Sonst hat ein anderer
			// Schreiber dazwischen geändert: neu lesen und die genannten
			// Felder auf seinem Stand zusammenführen, statt seine Änderung
			// zu überschreiben (Gegenprüfung S2.3, W4).
			for attempt := 1; ; attempt++ {
				out, err := o.updateOnce(ctx, call, in)
				var de *DeniedError
				if !errors.As(err, &de) || de.Reason != drafts.ReasonDraftChanged || attempt == updateAttempts {
					return out, err
				}
			}
		},
	}
}

// updateAttempts: so oft versucht drafts.update, die genannten Felder auf
// dem aktuellen Stand zusammenzuführen, bevor es draft_changed meldet.
const updateAttempts = 3

// testHookBeforeUpdateWrite läuft in Tests zwischen Lesen/Bauen und
// Schreiben einer Änderung (zweiter Schreiber, W4); nil = nichts.
var testHookBeforeUpdateWrite func()

// updateOnce ist ein Versuch von drafts.update auf dem gerade gelesenen Stand.
func (o *draftOps) updateOnce(ctx context.Context, call Call, in DraftsUpdateInput) (any, error) {
	cur, err := o.as(call, "drafts.update", policy.ScopeMailDraft).Get(ctx, in.DraftID)
	if err != nil {
		return nil, err
	}
	if st := drafts.Status(cur.Status); st.Closed() {
		_, err := drafts.Next(st, drafts.EvUpdate)
		return nil, draftErr(err)
	}
	hold, err := parseHoldUntil(in.HoldUntil, time.Local, o.svc.Clock())
	if err != nil {
		return nil, err
	}
	// A13 Teil 1 (a): zuerst die Bedingungen des Haltens (und das Halten
	// des Menschen gegen Agenten), vor geplant und draft_taken_over.
	if err := o.svc.CheckUpdate(ctx, cur.ID, !call.Key.IsHuman(), call.Key.ID, hold); err != nil {
		return nil, draftErr(err)
	}
	// A10 Teil 2: geplant hat Vorrang vor draft_taken_over.
	if err := o.svc.CheckScheduled(ctx, cur.ID); err != nil {
		return nil, draftErr(err)
	}
	if cur.RemoteState == drafts.RemoteTakenOver || cur.RemoteState == drafts.RemoteMissing {
		// Die Prüfung gegen den Spiegel (E6) macht der Dienst in der
		// Schreibtransaktion; hier nur der schon gespeicherte Befund.
		msg := fmt.Sprintf("draft %d was taken over in the mail client; change it there", cur.ID)
		if cur.RemoteState == drafts.RemoteMissing {
			msg = fmt.Sprintf("the copy of draft %d in the Drafts folder is gone (sent or deleted in the mail client); "+
				"it is no longer changed here, close it with draft mark-sent or draft abandon", cur.ID)
		}
		return nil, &DeniedError{Reason: drafts.ReasonDraftTakenOver, Msg: msg}
	}
	acc, err := o.accountByID(ctx, cur.AccountID)
	if err != nil {
		return nil, err
	}
	kind := compose.Kind(cur.Kind)
	var orig *compose.Original
	var notes []string
	if cur.InReplyToMsg > 0 {
		_, og, _, err := o.original(ctx, &acc, cur.InReplyToMsg, "", false, nil)
		if err != nil {
			return nil, err
		}
		orig = og
	}
	// Absender: die Kopie im Entwurf; Signatur und Präfixe aus der
	// Identität, solange es sie gibt.
	ci := compose.NewInput(kind)
	ci.AccountAddress, ci.Original, ci.ExplicitRecipients = cur.FromEmail, orig, true
	if ci.Identity, err = o.draftIdentity(ctx, cur); err != nil {
		return nil, err
	}
	opts := parseOptions(cur.ComposeOptions)
	opts.Quote, opts.Signature = boolOr(in.Quote, opts.Quote), boolOr(in.Signature, opts.Signature)
	ci.Quote, ci.Signature, ci.IncludeAttachments = opts.Quote, opts.Signature, false
	ci.To, ci.Cc, ci.Bcc = formatAddrs(cur.To), formatAddrs(cur.Cc), formatAddrs(cur.Bcc)
	for _, p := range []struct {
		in  *[]string
		out *[]string
	}{{in.To, &ci.To}, {in.Cc, &ci.Cc}, {in.Bcc, &ci.Bcc}} {
		if p.in != nil {
			*p.out = *p.in
		}
	}
	ci.Subject = cur.Subject
	if in.Subject != nil {
		ci.Subject = *in.Subject
	}
	md, html := cur.BodyMarkdown, cur.BodyHTML
	switch {
	case in.BodyMarkdown != nil:
		md, html = *in.BodyMarkdown, ""
	case in.BodyHTML != nil:
		md, html = "", *in.BodyHTML
	}
	ci.BodyMarkdown, ci.BodyHTML = md, html
	var atts []loadedAttachment
	if in.Attachments != nil {
		atts, err = o.attachments(ctx, acc, *in.Attachments, o.newBudget())
	} else {
		atts, err = o.storedAttachments(cur.Attachments, o.newBudget())
	}
	if err != nil {
		return nil, err
	}
	for _, a := range atts {
		ci.Attachments = append(ci.Attachments, a.att)
	}
	ci.MessageID = cur.MessageIDHeader
	msg, err := o.build(ci)
	if err != nil {
		return nil, err
	}
	derived := derivedOnUpdate(derivedFields(cur), msg, in)
	opts.Derived = &derived
	for _, n := range msg.Notes {
		if n != compose.NoteNoIdentity {
			notes = addNote(notes, composeNotes[n])
		}
	}
	if !call.DryRun {
		if err := o.putFiles(ctx, atts); err != nil {
			return nil, err
		}
	}
	if testHookBeforeUpdateWrite != nil {
		testHookBeforeUpdateWrite()
	}
	res, err := o.as(call, "drafts.update", policy.ScopeMailDraft).UpdateHold(ctx, cur.ID, content(msg, md, html, opts),
		drafts.Fingerprint(cur), hold)
	if err != nil {
		return nil, draftErr(err)
	}
	if !res.Changed && !res.HoldChanged {
		notes = addNote(notes, "nothing changed")
	}
	return o.writeOutput(ctx, acc.Name, res, notes, call.DryRun)
}

// --- drafts.get ---------------------------------------------------------------

// DraftDetail ist die Ausgabe von drafts.get: der ganze Entwurf.
type DraftDetail struct {
	// Source: "draft" (S2.8): Kopf, body_text, body_markdown und body_html
	// sind für den Entwurf geschrieben (body_text: eigener Text und
	// Signatur); Zitat bzw. weitergeleiteter Text stehen in Original.
	Source     string   `json:"source"`
	DraftID    int64    `json:"draft_id"`
	Account    string   `json:"account"`
	Kind       string   `json:"kind"`
	Status     string   `json:"status"`
	MessageID  string   `json:"message_id"`
	OriginalID int64    `json:"original_id,omitempty"`
	InReplyTo  string   `json:"in_reply_to,omitempty"`
	References string   `json:"references,omitempty"`
	From       string   `json:"from"`
	To         []string `json:"to"`
	Cc         []string `json:"cc"`
	Bcc        []string `json:"bcc"`
	Subject    string   `json:"subject"`
	BodyText   string   `json:"body_text"`
	// BodyTextTruncated: body_text wurde auf max_chars gekürzt (W1).
	BodyTextTruncated bool              `json:"body_text_truncated,omitempty"`
	Original          *OriginalEnvelope `json:"original,omitempty"`
	// DerivedFromEmail: Kopffelder und Anhangsnamen aus der
	// Ausgangsnachricht (W3).
	DerivedFromEmail *DerivedEnvelope `json:"derived_from_email,omitempty"`
	BodyMarkdown     string           `json:"body_markdown,omitempty"`
	BodyHTML         string           `json:"body_html,omitempty"`
	// BodySourceOmitted: body_markdown bzw. body_html war länger als
	// max_chars und fehlt (W1). Gekürzt würden sie zur Falle: Ein Agent,
	// der den gekürzten Quelltext ändert und mit drafts.update
	// zurückschreibt, schnitte den Entwurf still ab.
	BodySourceOmitted bool                    `json:"body_source_omitted,omitempty"`
	Quote             bool                    `json:"quote"`
	Signature         bool                    `json:"signature"`
	Attachments       []DraftAttachmentOutput `json:"attachments"`
	Warnings          []string                `json:"warnings"`
	// ThreadInTrash: wie in DraftsWriteOutput (A13 Teil 3 (a)).
	ThreadInTrash     *ThreadInTrash `json:"thread_in_trash,omitempty"`
	HookResult        string         `json:"hook_result,omitempty"`
	ApprovalID        int64          `json:"approval_id,omitempty"`
	ApprovalStatus    string         `json:"approval_status,omitempty"`
	ApprovalExpiresAt string         `json:"approval_expires_at,omitempty"`
	Remote            string         `json:"remote"`
	RemoteNote        string         `json:"remote_note,omitempty"`
	// ScheduledFor, ScheduledMessageID: remote scheduled (A10 Teil 2): Der
	// Mensch hat den Versand im Mailprogramm geplant; Termin (RFC 3339)
	// und lokale ID der geplanten Nachricht. Nicht gesendet.
	ScheduledFor       string `json:"scheduled_for,omitempty"`
	ScheduledMessageID int64  `json:"scheduled_message_id,omitempty"`
	// HoldUntil, HoldBy: remote held (A13 Teil 1 (e)).
	HoldUntil string `json:"hold_until,omitempty"`
	HoldBy    string `json:"hold_by,omitempty"`
	// EditedMessageID: remote taken_over, weil der Mensch den Entwurf im
	// Mailprogramm als neue Nachricht weiterbearbeitet hat (A12 Teil 1
	// (c)): lokale ID dieser Fassung (Vermerk draft_edited/<id>).
	EditedMessageID int64 `json:"edited_message_id,omitempty"`
	RemoteMailboxID int64 `json:"remote_mailbox_id,omitempty"`
	RemoteUID       int64 `json:"remote_uid,omitempty"`
	// RemotePreviousUIDs: UIDs früherer Kopien, die laut Spiegel noch im
	// Entwürfe-Ordner liegen (nach einer Änderung legt der Push eine neue
	// Kopie ab; seit A11 geht die frühere eigene, unveränderte in den
	// Papierkorb).
	RemotePreviousUIDs []int64 `json:"remote_previous_uids,omitempty"`
	// CleanupActionIDs: Papierkorb-Aktionen für eigene Kopien dieses
	// Entwurfs (Herkunft draft_update, draft_supersede, draft_discard),
	// neueste zuerst (A11 Teil 1 (c)).
	CleanupActionIDs []int64 `json:"cleanup_action_ids,omitempty"`
	// PushedDate: Date-Kopfzeile der abgelegten Kopie (S2.5).
	PushedDate string `json:"pushed_date,omitempty"`
	// PushNote: Hinweis des Pushs als Code (approval_stale,
	// no_drafts_mailbox, push_failed, push_rejected, pushed_after_close)
	// und seine Erklärung.
	PushNote     string `json:"push_note,omitempty"`
	PushNoteText string `json:"push_note_text,omitempty"`
	// UpdatedBy: wer den Inhalt zuletzt geändert hat (A-F3); PushHold:
	// Grund, warum der Push den Entwurf zurückhält (Schlüssel ungültig).
	UpdatedBy string `json:"updated_by,omitempty"`
	PushHold  string `json:"push_hold,omitempty"`
	// OlderCopies: ältere Kopien desselben Entwurfs (gleiche Message-ID,
	// ältere UID) im Entwürfe-Ordner laut Spiegel (Entscheid 43, S2.7);
	// OlderCopyUIDs nennt sie. Die Warnung steht zusätzlich in warnings.
	OlderCopies   int     `json:"older_copies,omitempty"`
	OlderCopyUIDs []int64 `json:"older_copy_uids,omitempty"`
	// RestoredCopyUIDs (A13 Teil 3 (c)): die älteren Kopien, die PostKauz in
	// den Papierkorb gelegt und der Mensch zurückgeholt hat (nur der Mensch
	// entfernt sie).
	RestoredCopyUIDs []int64 `json:"restored_copy_uids,omitempty"`
	PreviewHash      string  `json:"preview_hash"`
	CreatedBy        string  `json:"created_by"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
	ClosedAt         string  `json:"closed_at,omitempty"`
	SentMessageID    int64   `json:"sent_message_id,omitempty"`
	// SentDetectedBy (A14 Teil 2 (a)): über welchen Weg der Entwurf als
	// gesendet gilt (message_id, fallback, thread, subject, scheduled;
	// mark_sent: der Mensch an der CLI); fehlt, wenn er nicht gesendet ist
	// oder das Audit den Eintrag nicht mehr hat.
	SentDetectedBy string `json:"sent_detected_by,omitempty"`
	// ClosedReason: warum das System den Entwurf geschlossen hat, soweit
	// ohne Migration bekannt; "replaced" (A06 Teil 4): eine eigene Antwort
	// im Verlauf hat ihn ersetzt (abandoned), ReplacedByMessageID ist ihre
	// lokale ID. Gelesen aus dem Audit (drafts.replaced_detected).
	ClosedReason        string `json:"closed_reason,omitempty"`
	ReplacedByMessageID int64  `json:"replaced_by_message_id,omitempty"`
	// CopyMissingSince: seit wann die Kopie fehlte (closed_reason
	// copy_gone, A07 Teil 4; bemerkt vom Sync, aus dem Audit). ClosedNote:
	// ein Satz zum Grund (bei copy_gone: der Versand wurde nicht erkannt).
	CopyMissingSince string `json:"copy_missing_since,omitempty"`
	ClosedNote       string `json:"closed_note,omitempty"`
	// SupersededByDraftID, SupersedeActionID: der Nachfolger und die
	// Aktion, die die Kopie in den Papierkorb legt (closed_reason
	// superseded_by_draft, A07 Teil 5, drafts.supersede).
	SupersededByDraftID int64 `json:"superseded_by_draft_id,omitempty"`
	SupersedeActionID   int64 `json:"supersede_action_id,omitempty"`

	// Mit eml (S2.7): die Nachricht als RFC-5322-Text, gebaut wie beim Push
	// (rebuildAt) mit dem Date der abgelegten Kopie (pushed_date; nie
	// abgelegt: Zeitpunkt des Anlegens). EMLMatchesCopy: Sie ist Byte für
	// Byte die Kopie, die PostKauz in den Entwürfe-Ordner gelegt hat
	// (Nachrichten-Hash ohne Date gleich pushed_message_hash, Date gleich).
	// EMLNote erklärt, was die Bytes sind.
	EML            string `json:"eml,omitempty"`
	EMLDate        string `json:"eml_date,omitempty"`
	EMLMatchesCopy bool   `json:"eml_matches_copy,omitempty"`
	EMLNote        string `json:"eml_note,omitempty"`
}

// DraftsGet zeigt einen Entwurf vollständig (R0). Eine abgelaufene
// Freigabe fällt vorher zurück (E7: beim Lesen).
func DraftsGet(d Deps) Operation {
	o := newDraftOps(d)
	return Operation{
		Name:       "drafts.get",
		Scope:      policy.ScopeMailDraft,
		Risk:       policy.R0,
		Idempotent: true,
		Summary:    "Show a draft: status, recipients, subject, text, attachments, approval and the state of its copy in the Drafts folder.",
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "draft_id": {"type": "integer", "minimum": 1},
    "account": {"type": "string", "pattern": "^[a-z0-9][a-z0-9-]{0,62}$", "description": "only if the draft belongs to this account (otherwise not found)"},
    "max_chars": {"type": "integer", "minimum": 1, "description": "cut body_text and original.text after this many characters each (body_text_truncated, original.truncated); body_markdown and body_html are left out when longer (body_source_omitted). Default: no limit"},
    "eml": {"type": "boolean", "description": "also return the message as RFC 5322 text, byte for byte the copy put into the Drafts folder when it is still current (eml_matches_copy)"}
  },
  "required": ["draft_id"],
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "source": {"type": "string", "enum": ["draft"]},
    "draft_id": {"type": "integer"}, "account": {"type": "string"},
    "kind": {"type": "string", "enum": ["new", "reply", "reply_all", "forward"]},
    "status": {"type": "string", "enum": ` + draftStatusEnum + `},
    "eml": {"type": "string"}, "eml_date": {"type": "string"}, "eml_matches_copy": {"type": "boolean"}, "eml_note": {"type": "string"},
    "message_id": {"type": "string"}, "original_id": {"type": "integer"},
    "in_reply_to": {"type": "string"}, "references": {"type": "string"},
    "from": {"type": "string"}, "to": {"type": "array", "items": {"type": "string"}},
    "cc": {"type": "array", "items": {"type": "string"}}, "bcc": {"type": "array", "items": {"type": "string"}},
    "subject": {"type": "string"},
    "body_text": {"type": "string", "description": "own text and signature; the quoted or forwarded original is in original"},
    "body_text_truncated": {"type": "boolean"},
    "original": ` + originalEnvelopeSchema + `,
    "derived_from_email": ` + derivedEnvelopeSchema + `,
    "body_markdown": {"type": "string"}, "body_html": {"type": "string"},
    "body_source_omitted": {"type": "boolean", "description": "body_markdown or body_html was longer than max_chars and is left out"},
    "quote": {"type": "boolean"}, "signature": {"type": "boolean"},
    "attachments": ` + draftAttachmentsSchema + `,
    "warnings": {"type": "array", "items": {"type": "string"}},
    "thread_in_trash": ` + threadInTrashSchema + `,
    "hook_result": {"type": "string", "enum": ["pass", "fail", "timeout", "error"]},
    "approval_id": {"type": "integer"},
    "approval_status": {"type": "string", "enum": ["pending", "approved", "rejected", "superseded", "expired"]},
    "approval_expires_at": {"type": "string", "format": "date-time"},
    "remote": {"type": "string", "enum": ["pending", "pushed", "taken_over", "missing", "scheduled", "held"]},
    "remote_note": {"type": "string"}, "remote_mailbox_id": {"type": "integer"}, "remote_uid": {"type": "integer"},
    "scheduled_for": {"type": "string", "format": "date-time", "description": "remote scheduled: the send time the mail client scheduled; the message is not sent yet"},
    "hold_until": {"type": "string", "format": "date-time", "description": "remote held: PostKauz puts the draft into the Drafts folder at this time (nothing is sent)"},
    "hold_by": {"type": "string", "description": "who set the hold date (cli = the human, key:<name>)"},
    "scheduled_message_id": {"type": "integer", "description": "remote scheduled: local id of the scheduled message"},
    "edited_message_id": {"type": "integer", "description": "remote taken_over: the human changed the draft in the mail client and it was saved as a new message; local id of that message"},
    "remote_previous_uids": {"type": "array", "items": {"type": "integer"}, "description": "uids of earlier copies that are still in the Drafts folder according to the mirror"},
    "cleanup_action_ids": {"type": "array", "items": {"type": "integer"}, "description": "mailbox actions that move own unchanged copies of this draft to the trash (after a change, drafts.supersede, drafts.discard), newest first; actions.get shows source and state"},
    "pushed_date": {"type": "string"},
    "push_note": {"type": "string", "enum": ["approval_stale", "no_drafts_mailbox", "push_failed", "push_rejected", "pushed_after_close"]}, "push_note_text": {"type": "string"},
    "older_copies": {"type": "integer"}, "older_copy_uids": {"type": "array", "items": {"type": "integer"}},
    "restored_copy_uids": {"type": "array", "items": {"type": "integer"}, "description": "older copies PostKauz had put in the trash and the human brought back; only the human removes them"},
    "updated_by": {"type": "string", "description": "who changed the content last"}, "push_hold": {"type": "string", "description": "why the push holds the draft back (key no longer valid)"},
    "preview_hash": {"type": "string"}, "created_by": {"type": "string"},
    "created_at": {"type": "string", "format": "date-time"}, "updated_at": {"type": "string", "format": "date-time"},
    "closed_at": {"type": "string", "format": "date-time"}, "sent_message_id": {"type": "integer"},
    "sent_detected_by": {"type": "string", "enum": ["message_id", "fallback", "thread", "subject", "scheduled", "mark_sent"], "description": "how the draft came to count as sent (way of the sync, or mark_sent by the human); missing if not sent or no longer in the audit log"},
    "closed_reason": {"type": "string", "enum": ["replaced", "copy_gone", "copy_trashed", "superseded_by_draft", "discarded"], "description": "why the draft was closed: replaced = an own reply in the thread replaced it (status abandoned, its text was not sent); copy_gone = its copy was gone from the Drafts folder for longer than [draft] copy_gone_after and no way detected a sent message (status abandoned; it may or may not have been sent); copy_trashed = the human moved its current copy from the Drafts folder to the trash in the mail client (status abandoned; no sent message was detected); superseded_by_draft = a newer draft of the same key replaced it (drafts.supersede, its unchanged copy is queued for the trash; see closed_note); discarded = the key that wrote it discarded it (drafts.discard; not sent; see closed_note)"},
    "superseded_by_draft_id": {"type": "integer", "description": "the newer draft (closed_reason superseded_by_draft)"},
    "supersede_action_id": {"type": "integer", "description": "the mailbox action that moves the unchanged copy to the trash (closed_reason superseded_by_draft; action show <id>)"},
    "replaced_by_message_id": {"type": "integer", "description": "local id of the own reply that replaced the draft (closed_reason replaced)"},
    "copy_missing_since": {"type": "string", "format": "date-time", "description": "when the sync noticed the copy was gone: for closed_reason copy_gone, and for an open draft with remote missing (the fallback rule [draft] copy_gone_after counts from here)"},
    "closed_note": {"type": "string", "description": "one sentence on closed_reason; for status sent_by_human (closed_reason empty) it names recipients added in the mail client (n) when the thread way detected the sent reply with more recipients than the draft"}
  },
  "required": ["source", "draft_id", "account", "kind", "status", "message_id", "from", "to", "cc", "bcc", "subject", "body_text",
    "quote", "signature", "attachments", "warnings", "remote", "preview_hash", "created_by", "created_at", "updated_at"]
}`),
		Redact: redactDraftInput,
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in struct {
				DraftID  int64  `json:"draft_id"`
				Account  string `json:"account,omitempty"`
				MaxChars int    `json:"max_chars,omitempty"`
				EML      bool   `json:"eml,omitempty"`
			}
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			if in.Account != "" {
				// Konto genannt (Resource mail://{account}/draft/{id}): Ein
				// Entwurf eines anderen Kontos ist „nicht gefunden", wie bei
				// messages.get. Geprüft vor dem Lesen mit Ablauf (svc.Get),
				// damit ein fremder Entwurf auch keinen Rückfall auslöst
				// (Gegenprüfung S2.8, W2).
				peek, err := o.svc.Store.Draft(ctx, in.DraftID)
				if err != nil {
					return nil, err
				}
				a, err := o.accountByID(ctx, peek.AccountID)
				if err != nil {
					return nil, err
				}
				if a.Name != in.Account {
					return nil, fmt.Errorf("%w: %d", store.ErrDraftNotFound, in.DraftID)
				}
			}
			dr, err := o.svc.Get(ctx, in.DraftID)
			if err != nil {
				return nil, err
			}
			acc, err := o.accountByID(ctx, dr.AccountID)
			if err != nil {
				return nil, err
			}
			opts := parseOptions(dr.ComposeOptions)
			// Zeichenbudget (Gegenprüfung S2.8, W1; docs/mcp.md Grundsatz 7):
			// MCP setzt immer max_chars, die CLI nur mit --max-chars.
			own, orig, err := o.textParts(ctx, dr, in.MaxChars)
			if err != nil {
				return nil, err
			}
			own, ownCut := truncateRunes(own, in.MaxChars)
			md, html, omitted := budgetSource(dr.BodyMarkdown, dr.BodyHTML, in.MaxChars)
			out := DraftDetail{Source: DraftSource, DraftID: dr.ID, Account: acc.Name, Kind: dr.Kind, Status: dr.Status, MessageID: dr.MessageIDHeader,
				OriginalID: dr.InReplyToMsg, From: formatAddr(store.Addr{Name: dr.FromName, Address: dr.FromEmail}),
				To: formatAddrs(dr.To), Cc: formatAddrs(dr.Cc), Bcc: formatAddrs(dr.Bcc), Subject: dr.Subject, BodyText: own, Original: orig,
				BodyTextTruncated: ownCut, DerivedFromEmail: derivedEnvelope(dr), BodyMarkdown: md, BodyHTML: html, BodySourceOmitted: omitted, Quote: opts.Quote, Signature: opts.Signature,
				HookResult: dr.HookResult, ApprovalID: dr.ApprovalID, Remote: dr.RemoteState,
				RemoteMailboxID: dr.RemoteMailboxID, RemoteUID: dr.RemoteUID, PreviewHash: dr.PreviewHash, CreatedBy: dr.CreatedBy,
				CreatedAt: rfc3339(dr.CreatedAt), UpdatedAt: rfc3339(dr.UpdatedAt), ClosedAt: rfc3339(dr.ClosedAt), SentMessageID: dr.SentMessageID}
			var h map[string]any
			if json.Unmarshal([]byte(dr.HeadersJSON), &h) == nil {
				out.InReplyTo, _ = h[drafts.HeaderInReplyTo].(string)
				out.References, _ = h["References"].(string)
			}
			out.Attachments, out.Warnings = attachmentOutputs(dr.Attachments)
			// A11 Teil 1 (c): frühere Kopien nur, soweit sie laut Spiegel
			// noch im Entwürfe-Ordner liegen.
			if out.RemoteNote, out.RemotePreviousUIDs, err = o.noteFor(ctx, dr); err != nil {
				return nil, err
			}
			if acts, err := o.svc.Store.DraftCleanupActions(ctx, dr); err != nil {
				return nil, err
			} else {
				for _, a := range acts {
					out.CleanupActionIDs = append(out.CleanupActionIDs, a.ID)
				}
			}
			out.PushedDate, out.PushNote, out.PushNoteText = dr.PushedDate, dr.PushNote, pushNotes[dr.PushNote]
			if dr.PushNote == drafts.PushNotePushFailed && !drafts.Status(dr.Status).Closed() {
				// A07 Teil 6 (f): push_failed nennt den Grund, ohne Migration
				// beim Lesen neu gebaut (vorher hieß es immer „original
				// message or attachment missing“, auch bei invalid_address).
				if _, err := o.rebuild(ctx, acc, dr); err != nil {
					out.PushNoteText = pushFailedText(err)
				}
			}
			out.UpdatedBy, out.PushHold = dr.UpdatedBy, dr.PushHold
			if dr.RemoteState == drafts.RemoteTakenOver && !drafts.Status(dr.Status).Closed() {
				out.EditedMessageID = dr.EditedMessageID
			}
			if dr.Status == string(drafts.StatusAbandoned) {
				if err := o.closedReason(ctx, dr, &out); err != nil {
					return nil, err
				}
			}
			if dr.Status == string(drafts.StatusSentByHuman) {
				if err := o.sentNote(ctx, dr, &out); err != nil {
					return nil, err
				}
			}
			if drafts.Status(dr.Status).Closed() && (dr.RemoteUID > 0 || len(dr.RemotePrevious) > 0) {
				// A13 Teil 3 (b): zurückgeholte Kopien geschlossener Entwürfe
				// (auch nach CleanupWindow), Einordnung wie PreviousCopyStates.
				prev, err := o.svc.PreviousCopyStates(ctx, dr)
				if err != nil {
					return nil, err
				}
				var back []int64
				for _, p := range prev {
					if p.State == drafts.PrevRestored {
						back = append(back, p.UID)
					}
				}
				if len(back) > 0 {
					note := "copy " + joinUIDs(back) + " " + RestoredNote(dr.ID)
					if out.ClosedNote != "" {
						note = out.ClosedNote + "; " + note
					}
					out.ClosedNote = note
				}
			}
			if sc, ok, err := o.svc.Store.ScheduledOf(ctx, dr.ID); err != nil {
				return nil, err
			} else if drafts.ScheduledActive(sc, ok) {
				// A10 Teil 2: geplant, nicht gesendet (abgeleitet aus dem
				// Vermerk; remote_state bleibt gespeichert, meist missing).
				out.Remote, out.RemoteNote = drafts.RemoteScheduled, ScheduledNote(sc.At)
				out.ScheduledFor, out.ScheduledMessageID = rfc3339(sc.At), sc.MessageID
			} else if drafts.Held(dr, o.svc.Clock()) {
				// A13 Teil 1 (e): gehalten (abgeleitet aus dem Vermerk).
				out.Remote, out.HoldUntil, out.HoldBy = drafts.RemoteHeld, rfc3339(dr.Hold.Until), dr.Hold.By
			} else if !drafts.Status(dr.Status).Closed() && dr.RemoteState == drafts.RemoteMissing {
				// Nachtrag 1 zu A07: seit wann die Kopie fehlt (Auffangregel
				// „Kopie weg“; Abnahme D13 prüft damit die Erwartung).
				since, ok, err := o.svc.Store.DraftMissingSince(ctx, dr.ID, drafts.LastPushAt(dr))
				if err != nil {
					return nil, err
				}
				if ok {
					out.CopyMissingSince = rfc3339(since)
				}
			}
			if dr.ApprovalID > 0 {
				if a, err := o.svc.Store.Approval(ctx, dr.ApprovalID); err == nil {
					out.ApprovalStatus, out.ApprovalExpiresAt = a.Decision, rfc3339(a.ExpiresAt)
				}
			}
			if tt, w, err := o.threadInTrash(ctx, dr); err != nil {
				return nil, err
			} else {
				out.ThreadInTrash = tt
				if w != "" {
					out.Warnings = append(out.Warnings, w)
				}
			}
			older, back, err := o.olderCopiesWith(ctx, dr)
			if err != nil {
				return nil, err
			}
			if out.OlderCopies = len(older); out.OlderCopies > 0 {
				out.OlderCopyUIDs = older
				out.RestoredCopyUIDs = back
				out.Warnings = append(out.Warnings, OlderCopiesWarningWith(dr.ID, out.OlderCopies, len(back)))
			}
			if in.EML {
				if err := o.eml(ctx, acc, dr, &out); err != nil {
					return nil, err
				}
			}
			return out, nil
		},
	}
}

// pushFailedText erklärt push_failed mit dem Grund, aus dem der Neubau
// scheitert (Code und Feld, nie Inhalt).
func pushFailedText(err error) string {
	why := "the original message or an attachment is missing locally"
	var ce *compose.Error
	var de *drafts.DeniedError
	var oe *DeniedError
	reason := ""
	switch {
	case errors.As(err, &ce):
		reason = string(ce.Reason)
		if ce.Field != "" {
			reason += " in " + ce.Field
		}
	case errors.As(err, &de):
		reason = de.Reason
	case errors.As(err, &oe):
		reason = oe.Reason // draftErr: compose.Error als Ablehnung
		if f := oe.Audit["field"]; f != "" {
			reason += " in " + f // A08: attach_denied in attachments[0]
		}
	}
	var ie *InputError
	if reason == "" && errors.As(err, &ie) {
		reason = "invalid_input"
	}
	if reason != "" {
		return "not pushed: the message could not be built (" + reason + "); correct it with draft edit, the next sync tries again"
	}
	return "not pushed: the message could not be built (" + why + "); the next sync (a running sync --watch: within the hour) tries again"
}

// Sätze zu closed_reason (draft show, drafts.get).
const (
	closedNoteReplaced = "an own reply in the thread replaced this draft; this text was not sent"
	closedNoteCopyGone = "the copy was gone from the Drafts folder for longer than [draft] copy_gone_after; " +
		"no sent message was detected, so it is not known whether it was sent"
	// A14 Teil 2 (b).
	closedNoteCopyTrashed = "the copy in the Drafts folder was moved to the trash in the mail client; " +
		"no sent message was detected"
	closedNoteSuperseded = "a newer draft replaced this draft (drafts.supersede); its unchanged copy is queued for the trash " +
		"(see supersede_action_id; a running sync --watch moves it within 10 s)"
	// A11 Teil 2: drafts.discard.
	closedNoteDiscarded = "discarded by the key that wrote it (drafts.discard; not sent); its unchanged copy is queued for the trash " +
		"(see cleanup_action_ids; a running sync --watch moves it within 10 s)"
	closedNoteDiscardedNoCopy = "discarded by the key that wrote it (drafts.discard; not sent); it had no copy in the Drafts folder"
)

// closedReason liest aus dem Audit, warum das System einen verworfenen
// Entwurf geschlossen hat (ohne Migration; A06 Teil 4 replaced, A07 Teil 4
// copy_gone, A07 Teil 5 superseded_by_draft). Nach einer Rotation des Audits bleibt das Feld leer.
func (o *draftOps) closedReason(ctx context.Context, dr store.Draft, out *DraftDetail) error {
	ev, ok, err := o.svc.Store.DraftClosedBy(ctx, dr.ID, dr.ClosedAt)
	if err != nil || !ok {
		return err
	}
	var p struct {
		Reply        int64  `json:"reply_message_id"`
		MissingSince string `json:"missing_since"`
		By           int64  `json:"by_draft_id"`
		Action       int64  `json:"action_id"`
		Copies       int    `json:"copies"`
	}
	if err := json.Unmarshal(ev.Params, &p); err != nil {
		return fmt.Errorf("ops: audit params of a closed draft: %w", err)
	}
	switch ev.Reason {
	case drafts.ReasonReplaced:
		out.ClosedReason, out.ReplacedByMessageID, out.ClosedNote = drafts.ReasonReplaced, p.Reply, closedNoteReplaced
	case drafts.ReasonCopyGone:
		out.ClosedReason, out.CopyMissingSince, out.ClosedNote = drafts.ReasonCopyGone, p.MissingSince, closedNoteCopyGone
	case drafts.ReasonCopyTrashed:
		out.ClosedReason, out.ClosedNote = drafts.ReasonCopyTrashed, closedNoteCopyTrashed
	case drafts.ReasonSupersededByDraft:
		out.ClosedReason, out.SupersededByDraftID, out.SupersedeActionID, out.ClosedNote = drafts.ReasonSupersededByDraft, p.By,
			p.Action, closedNoteSuperseded
		if note, err := o.cleanupNote(ctx, dr); err != nil {
			return err
		} else if note != "" {
			out.ClosedNote = note
		}
	case drafts.ReasonDiscarded:
		out.ClosedReason, out.ClosedNote = drafts.ReasonDiscarded, closedNoteDiscarded
		if p.Copies == 0 {
			out.ClosedNote = closedNoteDiscardedNoCopy
		}
		if note, err := o.cleanupNote(ctx, dr); err != nil {
			return err
		} else if note != "" {
			out.ClosedNote = note
		}
	}
	return nil
}

// cleanupNote nennt nach dem Ergebnis der letzten Aktion je Kopie (A11
// Teil 1 (d); vorher die erste aus dem Audit), ob eine Kopie eines
// geschlossenen Entwurfs liegengeblieben ist: Wartet für keine Kopie mehr
// eine Aktion und endete die letzte Aktion einer Kopie ohne ok, liegt sie
// noch im Entwürfe-Ordner (A09 Teil 2 (b)), außer jedes solche Ziel war
// not_found (A10 Teil 0 (b)). "" = kein Hinweis (offen oder verschoben).
func (o *draftOps) cleanupNote(ctx context.Context, dr store.Draft) (string, error) {
	acts, err := o.svc.Store.DraftCleanupActions(ctx, dr)
	if err != nil {
		return "", err
	}
	type key struct {
		mb       int64
		uid, uiv uint32
	}
	seen := map[key]bool{}
	var failedAction int64
	allNotFound, failed := true, false
	for _, a := range acts { // neueste zuerst
		finished := actionFinished(a)
		for _, t := range a.Targets {
			k := key{t.MailboxID, t.UID, t.UIDValidity}
			if seen[k] {
				continue
			}
			seen[k] = true
			switch {
			case !finished && t.Result == "":
				return "", nil // eine Aktion wartet noch
			case t.Result == store.TargetOK:
			default:
				failed = true
				if failedAction == 0 {
					failedAction = a.ID
				}
				if t.Result != store.TargetNotFound {
					allNotFound = false
				}
			}
		}
	}
	if !failed {
		return "", nil
	}
	if allNotFound {
		return SupersedeNotFoundNote(failedAction), nil
	}
	return SupersedeNotMovedNote(failedAction), nil
}

// actionFinished: Die Aktion ist abgeschlossen (done, partial, failed,
// rejected, expired).
func actionFinished(a store.Action) bool {
	switch a.State {
	case store.ActionDone, store.ActionPartial, store.ActionFailed, store.ActionRejected, store.ActionExpired:
		return true
	}
	return false
}

// actionFinishedWithoutOK: Die Aktion ist abgeschlossen (done, partial,
// failed, rejected, expired) und kein Ziel hat das Ergebnis ok.
func actionFinishedWithoutOK(a store.Action) bool {
	switch a.State {
	case store.ActionDone, store.ActionPartial, store.ActionFailed, store.ActionRejected, store.ActionExpired:
	default:
		return false
	}
	for _, t := range a.Targets {
		if t.Result == store.TargetOK {
			return false
		}
	}
	return true
}

// allTargetsNotFound: Die Aktion hat Ziele, und jedes endete not_found
// (die Kopie lag nicht mehr unter Ordner und UID; A10 Teil 0 (b)).
func allTargetsNotFound(a store.Action) bool {
	if len(a.Targets) == 0 {
		return false
	}
	for _, t := range a.Targets {
		if t.Result != store.TargetNotFound {
			return false
		}
	}
	return true
}

// SupersedeNotFoundNote ist closed_note eines ersetzten Entwurfs, dessen
// Papierkorb-Aktion abgeschlossen ist und kein Ziel mehr gefunden hat (A10
// Teil 0 (b)).
func SupersedeNotFoundNote(actionID int64) string {
	return fmt.Sprintf("copy no longer found; action %d did not move it (it was moved or deleted in the mail client)", actionID)
}

// SupersedeNotMovedNote ist closed_note eines ersetzten Entwurfs, dessen
// Papierkorb-Aktion abgeschlossen ist, ohne die Kopie zu verschieben (A09
// Teil 2 (b)).
func SupersedeNotMovedNote(actionID int64) string {
	return fmt.Sprintf("copy still in the Drafts folder; action %d did not move it (remove with drafts.cleanup_copies)", actionID)
}

// sentNote setzt closed_note bei einem als gesendet erkannten Entwurf, wenn
// der Weg über den Verlauf ergänzte Empfänger zugelassen hat (A09 Teil 1;
// Audit drafts.sent_detected, Parameter recipients_added, nur eine Zahl).
// closed_reason bleibt leer (die Liste seiner Werte ändert sich nicht).
// Nach einer Rotation des Audits bleibt das Feld leer.
func (o *draftOps) sentNote(ctx context.Context, dr store.Draft, out *DraftDetail) error {
	ev, ok, err := o.svc.Store.DraftSentBy(ctx, dr.ID, dr.ClosedAt)
	if err != nil || !ok {
		return err
	}
	// A14 Teil 2 (a): Erkennungsweg aus dem Audit.
	switch {
	case ev.Operation == "drafts.mark_sent":
		out.SentDetectedBy = SentByMarkSent
		return nil
	case slices.Contains(sentDetectedWays, ev.Reason):
		out.SentDetectedBy = ev.Reason
	}
	var p struct {
		Added int `json:"recipients_added"`
	}
	if err := json.Unmarshal(ev.Params, &p); err != nil {
		return fmt.Errorf("ops: audit params of a sent draft: %w", err)
	}
	if p.Added > 0 {
		out.ClosedNote = RecipientsAddedNote(p.Added)
	}
	return nil
}

// SentByMarkSent ist sent_detected_by eines Entwurfs, den der Mensch an der
// CLI mit draft mark-sent geschlossen hat (A14 Teil 2 (a)).
const SentByMarkSent = "mark_sent"

// sentDetectedWays sind die Gründe von drafts.sent_detected, die
// sent_detected_by nennt.
var sentDetectedWays = []string{drafts.DetectMessageID, drafts.DetectFallback, drafts.DetectThread, drafts.DetectSubject,
	drafts.DetectScheduled}

// RecipientsAddedNote ist closed_note eines Entwurfs, den der Weg über den
// Verlauf trotz im Mailprogramm ergänzter Empfänger als gesendet erkannt
// hat (A09 Teil 1).
func RecipientsAddedNote(n int) string {
	return fmt.Sprintf("recipients added in the mail client (%d)", n)
}

// budgetSource wendet das Zeichenbudget auf den Quelltext des Entwurfs an
// (body_markdown, body_html): Was länger als max ist, fehlt (omitted),
// statt gekürzt zu werden (max 0 = unbegrenzt).
func budgetSource(md, html string, max int) (string, string, bool) {
	if max <= 0 {
		return md, html, false
	}
	omitted := false
	if utf8.RuneCountInString(md) > max {
		md, omitted = "", true
	}
	if utf8.RuneCountInString(html) > max {
		html, omitted = "", true
	}
	return md, html, omitted
}

// OlderCopiesWarning ist die Warnung zu älteren Kopien im Entwürfe-Ordner
// (Entscheid 43): Der Push legt nach jeder Änderung eine neue Kopie ab, die
// alte bleibt, weil PostKauz nichts endgültig löscht (kein Expunge). Seit
// T2 nennt sie das Kommando, das sie in den Papierkorb legt
// (drafts.cleanup_copies, nur der Mensch).
func OlderCopiesWarning(draftID int64, n int) string {
	return OlderCopiesWarningWith(draftID, n, 0)
}

// OlderCopiesWarningWith ist OlderCopiesWarning mit der Zahl der
// zurückgeholten Kopien darunter (A13 Teil 3 (c)).
func OlderCopiesWarningWith(draftID int64, n, restored int) string {
	back := ""
	if restored > 0 {
		back = fmt.Sprintf("; %d of them came back from the trash in the mail client", restored)
	}
	return fmt.Sprintf("older copies in Drafts: %d%s (move them to the trash with: %s draft cleanup %d; postkauz never deletes for good)",
		n, back, brand.Name, draftID)
}

// olderCopies liefert die UIDs älterer Kopien eines Entwurfs im
// Entwürfe-Ordner laut Spiegel (Entscheid 43): alle Kopien mit seiner
// Message-ID in den Ordnern seiner Kopien (aktuelle und frühere), außer der
// neuesten im Ordner der aktuellen Kopie. Die neueste ist die zuletzt
// abgelegte (remote_uid) oder eine noch neuere, die ein Mailclient
// gespeichert hat (Übernahme); gilt die UIDVALIDITY der abgelegten Kopie
// nicht mehr, zählt nur der Spiegel. Was der Spiegel noch nicht gesehen hat
// (Sync steht aus), zählt nicht: Die Warnung meldet nur, was belegt ist.
//
// A13 Teil 3 (c): Die aktuelle Kopie (Ordner, UID, UIDVALIDITY) ist nie
// „älter“, auch wenn eine zurückgeholte Kopie eine höhere UID hat; eine
// zurückgeholte Kopie (Vermerk draft_restored/…) ist immer älter, auch
// mit höherer UID.
func (o *draftOps) olderCopies(ctx context.Context, d store.Draft) ([]int64, error) {
	older, _, err := o.olderCopiesWith(ctx, d)
	return older, err
}

// olderCopiesWith ist olderCopies mit den zurückgeholten Kopien darunter.
func (o *draftOps) olderCopiesWith(ctx context.Context, d store.Draft) ([]int64, []int64, error) {
	restored := map[[2]int64]bool{}
	for _, rc := range append([]store.RemoteCopy{{MailboxID: d.RemoteMailboxID, UID: d.RemoteUID, UIDValidity: d.RemoteUIDValidity}},
		d.RemotePrevious...) {
		r, ok, err := o.svc.Store.RestoredOf(ctx, rc)
		if err != nil {
			return nil, nil, err
		}
		if ok && r.DraftID == d.ID {
			restored[[2]int64{rc.MailboxID, r.UID}] = true
		}
	}
	older, err := o.olderCopiesRaw(ctx, d, restored)
	if err != nil {
		return nil, nil, err
	}
	var back []int64
	for _, u := range older {
		for k := range restored {
			if k[1] == u {
				back = append(back, u)
			}
		}
	}
	return older, back, nil
}

func (o *draftOps) olderCopiesRaw(ctx context.Context, d store.Draft, restored map[[2]int64]bool) ([]int64, error) {
	cur := d.RemoteMailboxID
	boxes := []int64{}
	if cur > 0 {
		boxes = append(boxes, cur)
	}
	for _, c := range d.RemotePrevious {
		if c.MailboxID > 0 && !slices.Contains(boxes, c.MailboxID) {
			boxes = append(boxes, c.MailboxID)
		}
	}
	if len(boxes) == 0 || d.MessageIDHeader == "" {
		return nil, nil
	}
	if cur == 0 {
		cur = boxes[len(boxes)-1]
	}
	copies, err := o.svc.Store.MirrorDraftCopies(ctx, boxes, d.MessageIDHeader)
	if err != nil {
		return nil, err
	}
	var newest int64
	for _, c := range copies {
		if c.MailboxID != cur {
			continue
		}
		newest = max(newest, c.UID)
		if c.MailboxID == d.RemoteMailboxID && (d.RemoteUIDValidity == 0 || c.UIDValidity == d.RemoteUIDValidity) {
			newest = max(newest, d.RemoteUID)
		}
	}
	var older []int64
	for _, c := range copies {
		current := c.MailboxID == d.RemoteMailboxID && c.UID == d.RemoteUID &&
			(d.RemoteUIDValidity == 0 || c.UIDValidity == d.RemoteUIDValidity)
		if current && !drafts.Status(d.Status).Closed() {
			continue
		}
		if c.MailboxID != cur || c.UID < newest || restored[[2]int64{c.MailboxID, c.UID}] {
			older = append(older, c.UID)
		}
	}
	return older, nil
}

// eml baut die Nachricht eines Entwurfs wie der Push (rebuildAt) mit dem
// Date der abgelegten Kopie (S2.7, A02 S2.7: draft show --eml byte-gleich
// mit der gepushten Kopie). Der Push merkt sich Date (pushed_date) und den
// Nachrichten-Hash ohne Date (pushed_message_hash); stimmt der Hash des
// Neubaus, sind die Bytes dieselben. Sonst hat sich seit der Ablage etwas
// geändert (Entwurf, Identität, Ausgangsnachricht, Anhänge), und eml ist der
// aktuelle Stand mit dem Date der alten Kopie; eml_note sagt das.
func (o *draftOps) eml(ctx context.Context, acc store.Account, dr store.Draft, out *DraftDetail) error {
	var date time.Time
	if dr.PushedDate != "" {
		if t, err := time.Parse(time.RFC1123Z, dr.PushedDate); err == nil {
			date = t
		}
	}
	pushed := !date.IsZero()
	if !pushed {
		// Nie abgelegt: E11, Date = Zeitpunkt des Anlegens (der Push setzt
		// sein eigenes).
		date = dr.CreatedAt.Truncate(time.Second)
	}
	msg, err := o.rebuildAt(ctx, acc, dr, date)
	if err != nil {
		return draftErr(err)
	}
	out.EML, out.EMLDate = string(msg.Raw), date.Format(time.RFC1123Z)
	copyName := "the copy"
	if dr.RemoteUID > 0 {
		copyName = fmt.Sprintf("the copy (uid %d)", dr.RemoteUID)
	}
	switch {
	case !pushed:
		out.EMLNote = "not in the Drafts folder yet; Date is the time the draft was created, the push sets its own"
	case dr.PushedMessageHash == "":
		out.EMLNote = copyName + " in the Drafts folder was put there before its hash was recorded; it cannot be checked whether these bytes are the same"
	case compose.MessageHash(msg.Raw) == dr.PushedMessageHash:
		out.EMLMatchesCopy = true
		out.EMLNote = "byte for byte " + copyName + " that postkauz put into the Drafts folder"
		if dr.RemoteState == drafts.RemoteTakenOver || dr.RemoteState == drafts.RemoteMissing {
			out.EMLNote += "; the mail client has changed or removed it since"
		}
	default:
		out.EMLNote = "the draft (or its identity, signature, quoted original or attachments) changed after " + copyName +
			" was put into the Drafts folder; this is the current draft with the Date of that copy"
	}
	return nil
}

// --- drafts.list --------------------------------------------------------------

// DraftSummary ist ein Entwurf in drafts.list.
type DraftSummary struct {
	DraftID     int64  `json:"draft_id"`
	Account     string `json:"account"`
	Kind        string `json:"kind"`
	Status      string `json:"status"`
	Subject     string `json:"subject"`
	Recipients  int    `json:"recipients"`
	Attachments int    `json:"attachments"`
	Remote      string `json:"remote"`
	// ScheduledFor: remote scheduled (A10 Teil 2), der Termin.
	ScheduledFor string `json:"scheduled_for,omitempty"`
	// HoldUntil: remote held (A13 Teil 1 (e)), das Vorlagedatum.
	HoldUntil  string `json:"hold_until,omitempty"`
	ApprovalID int64  `json:"approval_id,omitempty"`
	HookResult string `json:"hook_result,omitempty"`
	UpdatedAt  string `json:"updated_at"`
	// OlderCopies: ältere Kopien im Entwürfe-Ordner (Entscheid 43, S2.7).
	OlderCopies int `json:"older_copies,omitempty"`
	// DerivedFromEmail: Betreff (oder anderes) aus der Ausgangsnachricht (W3).
	DerivedFromEmail *DerivedEnvelope `json:"derived_from_email,omitempty"`
}

// DraftsListOutput ist die Ausgabe von drafts.list.
type DraftsListOutput struct {
	// Source: "draft" (S2.8), wie bei drafts.get.
	Source string         `json:"source"`
	Drafts []DraftSummary `json:"drafts"`
}

// DraftsListInput ist die Eingabe von drafts.list.
type DraftsListInput struct {
	Account string   `json:"account,omitempty"`
	Status  []string `json:"status,omitempty"`
	Limit   int      `json:"limit,omitempty"`
}

// DraftsList listet Entwürfe, zuletzt geänderte zuerst (R0); abgelaufene
// Freigaben fallen vorher zurück.
func DraftsList(d Deps) Operation {
	o := newDraftOps(d)
	return Operation{
		Name:       "drafts.list",
		Scope:      policy.ScopeMailDraft,
		Risk:       policy.R0,
		Idempotent: true,
		Summary:    "List drafts with status, subject, number of recipients and the state of their copy in the Drafts folder.",
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "account": {"type": "string", "pattern": "^[a-z0-9][a-z0-9-]{0,62}$"},
    "status": {"type": "array", "items": {"type": "string", "enum": ` + draftStatusEnum + `}},
    "limit": {"type": "integer", "minimum": 1, "maximum": 500, "description": "default 100"}
  },
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "source": {"type": "string", "enum": ["draft"]},
    "drafts": {"type": "array", "items": {"type": "object", "properties": {
      "draft_id": {"type": "integer"}, "account": {"type": "string"},
      "kind": {"type": "string", "enum": ["new", "reply", "reply_all", "forward"]},
      "status": {"type": "string", "enum": ` + draftStatusEnum + `}, "subject": {"type": "string"},
      "recipients": {"type": "integer"}, "attachments": {"type": "integer"},
      "remote": {"type": "string", "enum": ["pending", "pushed", "taken_over", "missing", "scheduled", "held"]},
      "scheduled_for": {"type": "string", "format": "date-time", "description": "remote scheduled: scheduled in the mail client for this time, not sent yet"},
      "hold_until": {"type": "string", "format": "date-time", "description": "remote held: put into the Drafts folder at this time (nothing is sent)"},
      "approval_id": {"type": "integer"}, "hook_result": {"type": "string", "enum": ["pass", "fail", "timeout", "error"]},
      "updated_at": {"type": "string", "format": "date-time"}, "older_copies": {"type": "integer"},
      "derived_from_email": ` + derivedEnvelopeSchema + `},
      "required": ["draft_id", "account", "kind", "status", "subject", "recipients", "attachments", "remote", "updated_at"]}}
  },
  "required": ["source", "drafts"]
}`),
		Redact: redactDraftInput,
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in DraftsListInput
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			f := store.DraftFilter{Status: in.Status, Limit: in.Limit}
			if f.Limit == 0 {
				f.Limit = 100
			}
			if in.Account != "" {
				a, err := ResolveAccount(ctx, o.accounts, in.Account)
				if err != nil {
					return nil, err
				}
				f.AccountID = a.ID
			}
			list, err := o.svc.List(ctx, f)
			if err != nil {
				return nil, err
			}
			accs, err := o.accounts.ListAccounts(ctx)
			if err != nil {
				return nil, err
			}
			names := map[int64]string{}
			for _, a := range accs {
				names[a.ID] = a.Name
			}
			out := DraftsListOutput{Source: DraftSource, Drafts: []DraftSummary{}}
			// A10 Teil 2: Vermerke zum geplanten Senden (offene Entwürfe).
			vm, err := o.svc.Store.ScheduledOfAccount(ctx, f.AccountID)
			if err != nil {
				return nil, err
			}
			for _, dr := range list {
				older, err := o.olderCopies(ctx, dr)
				if err != nil {
					return nil, err
				}
				sum := DraftSummary{DraftID: dr.ID, Account: names[dr.AccountID], Kind: dr.Kind, Status: dr.Status,
					Subject: dr.Subject, Recipients: len(dr.To) + len(dr.Cc) + len(dr.Bcc), Attachments: len(dr.Attachments),
					Remote: dr.RemoteState, ApprovalID: dr.ApprovalID, HookResult: dr.HookResult, UpdatedAt: rfc3339(dr.UpdatedAt),
					OlderCopies: len(older), DerivedFromEmail: derivedEnvelope(dr)}
				if sc, ok := vm[dr.ID]; drafts.ScheduledActive(sc, ok) {
					sum.Remote, sum.ScheduledFor = drafts.RemoteScheduled, rfc3339(sc.At)
				} else if drafts.Held(dr, o.svc.Clock()) {
					sum.Remote, sum.HoldUntil = drafts.RemoteHeld, rfc3339(dr.Hold.Until)
				}
				out.Drafts = append(out.Drafts, sum)
			}
			return out, nil
		},
	}
}

// --- approvals.get ------------------------------------------------------------

// ApprovalOutput ist die Ausgabe von approvals.get und ein Teil der
// Ausgaben von approve/reject. Sie enthält keinen Mailinhalt; reason ist
// die Begründung des Menschen bei einer Ablehnung.
type ApprovalOutput struct {
	ApprovalID  int64  `json:"approval_id"`
	DraftID     int64  `json:"draft_id"`
	Status      string `json:"status"`
	DraftStatus string `json:"draft_status"`
	Description string `json:"description"`
	RequestedBy string `json:"requested_by"`
	RequestedAt string `json:"requested_at"`
	ExpiresAt   string `json:"expires_at,omitempty"`
	DecidedBy   string `json:"decided_by,omitempty"`
	DecidedAt   string `json:"decided_at,omitempty"`
	Reason      string `json:"reason,omitempty"`
	PreviewHash string `json:"preview_hash"`
	// MessageHash: Hash der vorgelegten Nachricht (W1; "" vor Schema 12).
	MessageHash string `json:"message_hash,omitempty"`
}

const approvalOutputProps = `"approval_id": {"type": "integer"}, "draft_id": {"type": "integer"},
    "status": {"type": "string", "enum": ["pending", "approved", "rejected", "superseded", "expired"]},
    "draft_status": {"type": "string", "enum": ` + draftStatusEnum + `},
    "description": {"type": "string"}, "requested_by": {"type": "string"},
    "requested_at": {"type": "string", "format": "date-time"}, "expires_at": {"type": "string", "format": "date-time"},
    "decided_by": {"type": "string"}, "decided_at": {"type": "string", "format": "date-time"},
    "reason": {"type": "string"}, "preview_hash": {"type": "string"}, "message_hash": {"type": "string"}`

func approvalOutput(a store.Approval, d store.Draft) ApprovalOutput {
	return ApprovalOutput{ApprovalID: a.ID, DraftID: a.SubjectID, Status: a.Decision, DraftStatus: d.Status, Description: a.Description,
		RequestedBy: a.RequestedBy, RequestedAt: rfc3339(a.RequestedAt), ExpiresAt: rfc3339(a.ExpiresAt), DecidedBy: a.DecidedBy,
		DecidedAt: rfc3339(a.DecidedAt), Reason: a.Reason, PreviewHash: a.PreviewHash, MessageHash: a.MessageHash}
}

// ApprovalsGet zeigt den Stand einer Freigabe (R0): offen, erteilt,
// abgelehnt, ersetzt (Entwurf geändert) oder abgelaufen.
func ApprovalsGet(d Deps) Operation {
	o := newDraftOps(d)
	return Operation{
		Name:       "approvals.get",
		Scope:      policy.ScopeMailDraft,
		Risk:       policy.R0,
		Idempotent: true,
		Summary:    "Show the state of an approval request: pending, approved, rejected, superseded or expired, and who decided.",
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {"approval_id": {"type": "integer", "minimum": 1}},
  "required": ["approval_id"],
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {` + approvalOutputProps + `},
  "required": ["approval_id", "draft_id", "status", "draft_status", "description", "requested_by", "requested_at", "preview_hash"]
}`),
		Redact: redactDraftInput,
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in struct {
				ApprovalID int64 `json:"approval_id"`
			}
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			a, err := o.svc.Store.Approval(ctx, in.ApprovalID)
			if err != nil {
				return nil, err
			}
			if a.SubjectType != "draft" {
				return nil, fmt.Errorf("%w: %d", store.ErrApprovalNotFound, in.ApprovalID)
			}
			// Ablauf beim Lesen (E7), dann frisch lesen.
			dr, err := o.svc.Get(ctx, a.SubjectID)
			if err != nil {
				return nil, err
			}
			if a, err = o.svc.Store.Approval(ctx, in.ApprovalID); err != nil {
				return nil, err
			}
			return approvalOutput(a, dr), nil
		},
	}
}

// --- drafts.request_ready -----------------------------------------------------

// DraftsRequestOutput ist die Ausgabe von drafts.request_ready.
type DraftsRequestOutput struct {
	DraftID        int64  `json:"draft_id"`
	Status         string `json:"status"`
	PreviousStatus string `json:"previous_status"`
	Hook           string `json:"hook"`
	// HookOutput: die ersten 4 KB der Ausgabe des Hooks, wenn er nicht
	// bestand (nur hier, nie im Audit), seit S2.8 in der Untrusted-Hülle
	// (sie kann Mailinhalt spiegeln; Gegenprüfung S2.4/S2.5, K7).
	HookOutput  *HookOutputEnvelope `json:"hook_output,omitempty"`
	ApprovalID  int64               `json:"approval_id,omitempty"`
	ExpiresAt   string              `json:"expires_at,omitempty"`
	PreviewHash string              `json:"preview_hash"`
	// MessageHash: SHA-256 der gebauten Nachricht ohne Date
	// (compose.MessageHash); die Freigabe bindet ihn (W1).
	MessageHash string `json:"message_hash"`
	DryRun      bool   `json:"dry_run"`
	// NextStep sagt, wie der Mensch freigibt oder ablehnt (A2, T1b); nur
	// mit Freigabe (approval_id).
	NextStep string `json:"next_step,omitempty"`
	// HumanOnly: Freigeben und Ablehnen kann nur ein Mensch (immer true).
	HumanOnly bool `json:"human_only"`
}

// ApprovalNextStep ist der Satz für next_step (A2): Kommandos des Menschen
// mit der ID der Freigabe; der Server kann weder freigeben noch senden.
func ApprovalNextStep(approvalID int64) string {
	return fmt.Sprintf("A human approves with: %s approve %d — or rejects with: %s reject %d --reason '…'. "+
		"This server cannot approve or send.", brand.Name, approvalID, brand.Name, approvalID)
}

// DraftsRequestReady legt einen Entwurf zur Freigabe durch einen Menschen
// vor (R1): erst der Prüf-Hook (internal/hook), dann eine
// Freigabe (pending) mit dem preview_hash, Entwurf pending_approval.
// Scheitert der Hook, bleibt der Entwurf draft (kein Fehler; hook und
// hook_output im Ergebnis). Im Trockenlauf wird nur geprüft.
func DraftsRequestReady(d Deps) Operation {
	o := newDraftOps(d)
	return Operation{
		Name:  "drafts.request_ready",
		Scope: policy.ScopeMailDraft,
		// R2 (T1b, A03 Nachtrag 24.10.): Die Vorlage kann eine neue Kopie
		// im Entwürfe-Ordner einreihen (APPEND auf dem Server).
		Risk:    policy.R2,
		Summary: "Submit a draft for approval by a human (runs the check hook first); only a human can approve.",
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {"draft_id": {"type": "integer", "minimum": 1}},
  "required": ["draft_id"],
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "draft_id": {"type": "integer"},
    "status": {"type": "string", "enum": ` + draftStatusEnum + `},
    "previous_status": {"type": "string", "enum": ` + draftStatusEnum + `},
    "hook": {"type": "string", "enum": ["pass", "fail", "timeout", "error"]},
    "hook_output": ` + hookOutputSchema + `, "approval_id": {"type": "integer"},
    "expires_at": {"type": "string", "format": "date-time"}, "preview_hash": {"type": "string"},
    "message_hash": {"type": "string"}, "dry_run": {"type": "boolean"},
    "next_step": {"type": "string", "description": "how a human approves or rejects (only with approval_id)"},
    "human_only": {"type": "boolean", "description": "always true: only a human can approve or reject"}
  },
  "required": ["draft_id", "status", "previous_status", "hook", "preview_hash", "message_hash", "dry_run", "human_only"]
}`),
		Redact: redactDraftInput,
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in draftIDInput
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			svc := o.as(call, "drafts.request_ready", policy.ScopeMailDraft)
			dr, err := svc.Get(ctx, in.DraftID)
			if err != nil {
				return nil, err
			}
			// Erst der Übergang (kein Hook für einen abgeschlossenen oder
			// schon vorgelegten Entwurf), dann Nachrichtenbau und Hook.
			if _, err := drafts.Next(drafts.Status(dr.Status), drafts.EvRequestReady); err != nil {
				return nil, draftErr(err)
			}
			// A10 Teil 2: kein Hook für einen geplanten Entwurf.
			if err := o.svc.CheckScheduled(ctx, dr.ID); err != nil {
				return nil, draftErr(err)
			}
			// Ohne Empfänger keine Vorlage und kein Hook (B1, S2.9).
			if err := drafts.CheckRecipients(dr); err != nil {
				return nil, draftErr(err)
			}
			acc, err := o.accountByID(ctx, dr.AccountID)
			if err != nil {
				return nil, err
			}
			msg, err := o.rebuild(ctx, acc, dr)
			if err != nil {
				return nil, err
			}
			hook, err := o.runCheck(ctx, dr, acc.Name, msg)
			if err != nil {
				return nil, err
			}
			// Die Freigabe bindet genau den Stand, den Nachrichtenbau und Hook
			// gesehen haben (W1, W2).
			mh := compose.MessageHash(msg.Raw)
			res, err := svc.RequestReady(ctx, dr.ID, call.Key.ID, hook.Result, drafts.Checked{Fingerprint: drafts.Fingerprint(dr), MessageHash: mh})
			if err != nil {
				return nil, draftErr(err)
			}
			out := DraftsRequestOutput{DraftID: res.Draft.ID, Status: string(res.To), PreviousStatus: string(res.From), Hook: hook.Result,
				PreviewHash: res.Draft.PreviewHash, MessageHash: mh, DryRun: call.DryRun, HumanOnly: true}
			if hook.Result != drafts.HookPass {
				out.HookOutput = hookOutputEnvelope(hook)
			}
			if res.Approval != nil && !call.DryRun {
				out.ApprovalID, out.ExpiresAt = res.Approval.ID, rfc3339(res.Approval.ExpiresAt)
				out.NextStep = ApprovalNextStep(res.Approval.ID)
			}
			return out, nil
		},
	}
}

// runCheck führt den Prüf-Hook aus (Deps.DraftCheck, S2.4): Er bekommt den
// Entwurf und die fertige Nachricht. Ohne Hook gilt „pass" (wie ein leerer
// check_hook, A02 E4). Die Ausgabe ist höchstens 4 KB lang.
func (o *draftOps) runCheck(ctx context.Context, dr store.Draft, account string, msg *compose.Message) (DraftCheckResult, error) {
	if o.check == nil {
		return DraftCheckResult{Result: drafts.HookPass}, nil
	}
	r, err := o.check.CheckDraft(ctx, DraftCheckInput{Draft: dr, Account: account, EML: msg.Raw, Message: msg})
	if err != nil {
		return DraftCheckResult{}, err
	}
	switch r.Result {
	case drafts.HookPass, drafts.HookFail, drafts.HookTimeout, drafts.HookError:
	default:
		return DraftCheckResult{}, fmt.Errorf("check hook: unknown result %q", r.Result)
	}
	if out, cut := truncateBytes(r.Output, 4096); cut {
		r.Output, r.Truncated = out, true
	}
	return r, nil
}

// truncateBytes kürzt s auf höchstens n Bytes an einer Zeichengrenze.
func truncateBytes(s string, n int) (string, bool) {
	if len(s) <= n {
		return s, false
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n], true
}

// rebuild baut die Nachricht eines gespeicherten Entwurfs aus seinen
// Eingaben neu: für den Prüf-Hook, für den Hash, den die Freigabe bindet
// (Vorlage und Freigabe, W1) und ab S2.5 für den Push. Bis auf Date ist das
// Ergebnis bei gleichem Entwurf, gleicher Identität und gleicher
// Ausgangsnachricht byte-gleich (compose.MessageHash).
func (o *draftOps) rebuild(ctx context.Context, acc store.Account, dr store.Draft) (*compose.Message, error) {
	return o.rebuildAt(ctx, acc, dr, time.Time{})
}

// rebuildAt baut wie rebuild, mit date als Date-Kopfzeile (Nullzeit = Uhr
// der Konfiguration). Der Push (S2.5) setzt so das Date der abgelegten
// Kopie; mit dem gespeicherten pushed_date (time.Parse mit RFC1123Z)
// entsteht dieselbe Kopie byte-gleich noch einmal (S2.7). Die Zitatzeile
// hängt seit der Gegenprüfung von S2.4/S2.5 (K4) nicht mehr von der
// Zeitzone von date oder des Prozesses ab.
func (o *draftOps) rebuildAt(ctx context.Context, acc store.Account, dr store.Draft, date time.Time) (*compose.Message, error) {
	ci := compose.NewInput(compose.Kind(dr.Kind))
	if !date.IsZero() {
		ci.Now = func() time.Time { return date }
	}
	ci.AccountAddress, ci.ExplicitRecipients = dr.FromEmail, true
	if dr.InReplyToMsg > 0 {
		_, og, _, err := o.original(ctx, &acc, dr.InReplyToMsg, "", false, nil)
		if err != nil {
			return nil, err
		}
		ci.Original = og
	}
	var err error
	if ci.Identity, err = o.draftIdentity(ctx, dr); err != nil {
		return nil, err
	}
	opts := parseOptions(dr.ComposeOptions)
	ci.Quote, ci.Signature, ci.IncludeAttachments = opts.Quote, opts.Signature, false
	ci.To, ci.Cc, ci.Bcc, ci.Subject = formatAddrs(dr.To), formatAddrs(dr.Cc), formatAddrs(dr.Bcc), dr.Subject
	ci.BodyMarkdown, ci.BodyHTML, ci.MessageID = dr.BodyMarkdown, dr.BodyHTML, dr.MessageIDHeader
	atts, err := o.storedAttachments(dr.Attachments, o.newBudget())
	if err != nil {
		return nil, err
	}
	for _, a := range atts {
		ci.Attachments = append(ci.Attachments, a.att)
	}
	return o.build(ci)
}

// messageHashFor baut den Entwurf einer Freigabe neu und liefert den Hash
// der Nachricht (W1). Für eine Freigabe, die nicht mehr offen ist, oder
// einen Entwurf außerhalb von pending_approval "" (die Ablehnung kommt dann
// vom Dienst mit ihrem eigenen Grund).
func (o *draftOps) messageHashFor(ctx context.Context, approvalID int64) (string, error) {
	a, err := o.svc.Store.Approval(ctx, approvalID)
	if err != nil || a.SubjectType != "draft" || a.Decision != drafts.DecisionPending {
		return "", nil
	}
	dr, err := o.svc.Store.Draft(ctx, a.SubjectID)
	if err != nil || dr.Status != string(drafts.StatusPendingApproval) {
		return "", nil
	}
	acc, err := o.accountByID(ctx, dr.AccountID)
	if err != nil {
		return "", err
	}
	msg, err := o.rebuild(ctx, acc, dr)
	if err != nil {
		return "", err
	}
	return compose.MessageHash(msg.Raw), nil
}

// --- drafts.approve, drafts.reject ------------------------------------------------

// DraftsDecideOutput ist die Ausgabe von drafts.approve und drafts.reject.
type DraftsDecideOutput struct {
	ApprovalID     int64  `json:"approval_id"`
	DraftID        int64  `json:"draft_id"`
	Decision       string `json:"decision"`
	Status         string `json:"status"`
	PreviousStatus string `json:"previous_status"`
	DecidedBy      string `json:"decided_by,omitempty"`
	ExpiresAt      string `json:"expires_at,omitempty"`
	DryRun         bool   `json:"dry_run"`
}

const decideOutputSchema = `{
  "type": "object",
  "properties": {
    "approval_id": {"type": "integer"}, "draft_id": {"type": "integer"},
    "decision": {"type": "string", "enum": ["pending", "approved", "rejected", "superseded", "expired"]},
    "status": {"type": "string", "enum": ` + draftStatusEnum + `},
    "previous_status": {"type": "string", "enum": ` + draftStatusEnum + `},
    "decided_by": {"type": "string"}, "expires_at": {"type": "string", "format": "date-time"},
    "dry_run": {"type": "boolean"}
  },
  "required": ["approval_id", "draft_id", "decision", "status", "previous_status", "dry_run"]
}`

// DraftsApprove gibt einen vorgelegten Entwurf frei (nur Mensch, A02 E2):
// Der Entwurf wird ready, wenn er seit der Vorlage unverändert ist
// (preview_hash, sonst approval_stale) und die Freigabe nicht abgelaufen
// ist (approval_expired). ready heißt: Der Mensch sendet im Mailclient;
// PostKauz sendet nie.
func DraftsApprove(d Deps) Operation {
	return draftsDecide(d, "drafts.approve", "Approve a submitted draft (human only); it becomes ready, the human sends it in the mail client.")
}

// DraftsReject lehnt eine Vorlage ab (nur Mensch); der Entwurf wird
// wieder draft. Die Begründung steht nur in der Freigabe, nie im Audit.
func DraftsReject(d Deps) Operation {
	return draftsDecide(d, "drafts.reject", "Reject a submitted draft (human only); it goes back to status draft.")
}

// MaxRejectReasonChars begrenzt die Begründung einer Ablehnung (Zeichen).
const MaxRejectReasonChars = 2000

func draftsDecide(d Deps, name, summary string) Operation {
	o := newDraftOps(d)
	reject := name == "drafts.reject"
	props := `"approval_id": {"type": "integer", "minimum": 1}`
	if reject {
		props += `, "reason": {"type": "string", "description": "why, at most 2000 characters (longer: denied too_large); kept in the approval, not in the audit log"}`
	}
	return Operation{
		Name:      name,
		Scope:     policy.ScopeMailDraft,
		Risk:      policy.R1,
		HumanOnly: true,
		Summary:   summary,
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {` + props + `},
  "required": ["approval_id"],
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(decideOutputSchema),
		Redact:       redactDraftInput,
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in struct {
				ApprovalID int64  `json:"approval_id"`
				Reason     string `json:"reason,omitempty"`
			}
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			if n := utf8.RuneCountInString(in.Reason); n > MaxRejectReasonChars {
				return nil, &DeniedError{Reason: drafts.ReasonTooLarge, Msg: fmt.Sprintf("reason has %d characters (at most %d)", n, MaxRejectReasonChars)}
			}
			by := drafts.DecidedBy(o.cfg.Operator)
			svc := o.as(call, name, policy.ScopeMailDraft)
			var res drafts.Result
			var err error
			if reject {
				res, err = svc.Reject(ctx, in.ApprovalID, by, in.Reason)
			} else {
				// Die Freigabe gilt der fertigen Nachricht: neu bauen und mit
				// dem Hash der Vorlage vergleichen (W1).
				mh, herr := o.messageHashFor(ctx, in.ApprovalID)
				if herr != nil {
					return nil, draftErr(herr)
				}
				res, err = svc.Approve(ctx, in.ApprovalID, by, mh)
			}
			if err != nil {
				return nil, draftErr(err)
			}
			out := DraftsDecideOutput{ApprovalID: in.ApprovalID, DraftID: res.Draft.ID, Status: string(res.To),
				PreviousStatus: string(res.From), DryRun: call.DryRun}
			if res.Approval != nil {
				out.Decision, out.DecidedBy, out.ExpiresAt = res.Approval.Decision, res.Approval.DecidedBy, rfc3339(res.Approval.ExpiresAt)
			}
			return out, nil
		},
	}
}

// --- drafts.abandon, drafts.mark_sent ---------------------------------------------

// DraftsCloseOutput ist die Ausgabe von drafts.abandon und drafts.mark_sent.
type DraftsCloseOutput struct {
	DraftID            int64  `json:"draft_id"`
	Status             string `json:"status"`
	PreviousStatus     string `json:"previous_status"`
	ApprovalSuperseded int64  `json:"approval_superseded,omitempty"`
	DryRun             bool   `json:"dry_run"`
}

// DraftsAbandon verwirft einen Entwurf (nur Mensch). Die Kopie im
// Entwürfe-Ordner bleibt (kein Löschen im MVP).
func DraftsAbandon(d Deps) Operation {
	return draftsClose(d, "drafts.abandon", "Abandon a draft (human only); its copy in the Drafts folder stays, nothing is deleted.")
}

// DraftsMarkSent erklärt einen Entwurf für gesendet (nur Mensch), wenn die
// Versanderkennung ihn nicht fand (E5).
func DraftsMarkSent(d Deps) Operation {
	return draftsClose(d, "drafts.mark_sent", "Mark a draft as sent by the human (human only), when the sync did not detect it.")
}

func draftsClose(d Deps, name, summary string) Operation {
	o := newDraftOps(d)
	return Operation{
		Name:      name,
		Scope:     policy.ScopeMailDraft,
		Risk:      policy.R1,
		HumanOnly: true,
		Summary:   summary,
		InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {"draft_id": {"type": "integer", "minimum": 1}},
  "required": ["draft_id"],
  "additionalProperties": false
}`),
		OutputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "draft_id": {"type": "integer"},
    "status": {"type": "string", "enum": ` + draftStatusEnum + `},
    "previous_status": {"type": "string", "enum": ` + draftStatusEnum + `},
    "approval_superseded": {"type": "integer"}, "dry_run": {"type": "boolean"}
  },
  "required": ["draft_id", "status", "previous_status", "dry_run"]
}`),
		Redact: redactDraftInput,
		Handler: func(ctx context.Context, call Call) (any, error) {
			var in draftIDInput
			if err := decodeInput(call.Input, &in); err != nil {
				return nil, err
			}
			svc := o.as(call, name, policy.ScopeMailDraft)
			var res drafts.Result
			var err error
			if name == "drafts.abandon" {
				res, err = svc.Abandon(ctx, in.DraftID)
			} else {
				res, err = svc.MarkSent(ctx, in.DraftID)
			}
			if err != nil {
				return nil, draftErr(err)
			}
			out := DraftsCloseOutput{DraftID: res.Draft.ID, Status: string(res.To), PreviousStatus: string(res.From), DryRun: call.DryRun}
			if res.Approval != nil && res.Approval.Decision == drafts.DecisionSuperseded {
				out.ApprovalSuperseded = res.Approval.ID
			}
			return out, nil
		},
	}
}

// --- Redact -------------------------------------------------------------------

var (
	draftKinds    = []string{"new", "reply", "reply_all", "forward"}
	draftStatuses = []string{"draft", "pending_approval", "ready", "sent_by_human", "abandoned"}
)

// redactDraftInput: nur bekannte Feldnamen (redactFields), IDs (Entwurf, Freigabe, Ausgangsnachricht,
// Identität), Art, Zustände und Zähler (Empfänger, Anhänge); nie Betreff,
// Adressen, Text, Dateinamen, Pfade oder die Begründung einer Ablehnung.
func redactDraftInput(raw json.RawMessage) (json.RawMessage, []string) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return json.RawMessage(`{"invalid_input":true}`), nil
	}
	params := redactFields(m)
	var targets []string
	for _, k := range []struct{ field, target string }{{"draft_id", "draft"}, {"approval_id", "approval"}, {"in_reply_to", "message"}, {"id", "identity"}} {
		var n int64
		if v, ok := m[k.field]; ok && json.Unmarshal(v, &n) == nil && n > 0 {
			params[k.field] = n
			targets = append(targets, k.target+":"+strconv.FormatInt(n, 10))
		}
	}
	var s string
	if v, ok := m["account"]; ok && json.Unmarshal(v, &s) == nil && AccountNameRE.MatchString(s) {
		targets = append(targets, "account:"+s)
	}
	if v, ok := m["kind"]; ok && json.Unmarshal(v, &s) == nil && slices.Contains(draftKinds, s) {
		params["kind"] = s
	}
	// Nachbesserung A04, K4: ob Empfänger abgeleitet wurden, steht im Audit.
	var derive bool
	if v, ok := m["derive_recipients"]; ok && json.Unmarshal(v, &derive) == nil {
		params["derive_recipients"] = derive
	}
	var list []json.RawMessage
	for _, k := range []string{"to", "cc", "bcc", "attachments"} {
		if v, ok := m[k]; ok && json.Unmarshal(v, &list) == nil {
			params[k] = len(list)
		}
	}
	var sts []string
	if v, ok := m["status"]; ok && json.Unmarshal(v, &sts) == nil {
		var keep []string
		for _, st := range sts {
			if slices.Contains(draftStatuses, st) {
				keep = append(keep, st)
			}
		}
		params["status"] = keep
	}
	b, _ := json.Marshal(params)
	return b, targets
}
