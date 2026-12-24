package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/secrets"
	"github.com/KNUFFIXX/postkauz/internal/timefmt"
)

// --- sync -------------------------------------------------------------------

func syncFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.Bool("full", false, "also re-check all flags and deletions and fetch anything missing")
	f.Bool("watch", false, "keep running: IDLE on INBOX plus a sync of all mailboxes every --interval (stop with Ctrl+C)")
	f.Int("window", 0, "messages per window in the first sync (default 200)")
	f.Duration("interval", 0, "with --watch: time between syncs of all mailboxes (default 5m)")
	f.Duration("idle-restart", 0, "with --watch: restart IDLE after this time (5m to 10m, default 8m)")
	f.Duration("full-check-interval", 0, "with --watch: time between full UID checks of all mailboxes, which find deletions the message counts miss (default 1h)")
	f.Duration("jobs-interval", 0, "with --watch: time between checks for queued drafts to put into the Drafts folder, also between syncs (default 10s)")
	f.StringSlice("mailbox", nil, "only these mailboxes (repeatable)")
	f.Bool("all", false, "with --watch: watch all accounts in one process (one lock per account; an account that fails does not stop the others)")
}

func accountFlag(cmd *cobra.Command) string {
	v, _ := cmd.Flags().GetString("account")
	return v
}

func syncInput(cmd *cobra.Command, _ []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	f := cmd.Flags()
	full, _ := f.GetBool("full")
	watch, _ := f.GetBool("watch")
	window, _ := f.GetInt("window")
	interval, _ := f.GetDuration("interval")
	idle, _ := f.GetDuration("idle-restart")
	fullCheck, _ := f.GetDuration("full-check-interval")
	jobsEvery, _ := f.GetDuration("jobs-interval")
	boxes, _ := f.GetStringSlice("mailbox")
	all, _ := f.GetBool("all")
	if (interval != 0 || idle != 0 || fullCheck != 0 || jobsEvery != 0) && !watch {
		return nil, "", usageError{errors.New("--interval, --idle-restart, --full-check-interval and --jobs-interval need --watch")}
	}
	switch {
	case all && !watch:
		return nil, "", usageError{errors.New("--all needs --watch (sync --watch --all); a one-time sync takes one account: sync -a <name>")}
	case all && accountFlag(cmd) != "":
		return nil, "", usageError{errors.New("--all and --account cannot be combined")}
	case all && len(boxes) > 0:
		return nil, "", usageError{errors.New("--all and --mailbox cannot be combined")}
	}
	if interval < 0 || fullCheck < 0 || jobsEvery < 0 {
		return nil, "", usageError{errors.New("--interval, --full-check-interval and --jobs-interval must be positive")}
	}
	in := ops.SyncRunInput{Account: accountFlag(cmd), Full: full, Watch: watch, Window: window, Mailboxes: boxes,
		IntervalSeconds: int(interval / time.Second), IdleRestartSeconds: int(idle / time.Second),
		FullCheckIntervalSeconds: int(fullCheck / time.Second), JobsIntervalSeconds: int(jobsEvery / time.Second), All: all}
	if jobsEvery > 0 && in.JobsIntervalSeconds == 0 {
		in.JobsIntervalSeconds = 1
	}
	if interval > 0 && in.IntervalSeconds == 0 {
		in.IntervalSeconds = 1
	}
	if fullCheck > 0 && in.FullCheckIntervalSeconds == 0 {
		in.FullCheckIntervalSeconds = 1
	}
	b, err := json.Marshal(in)
	return b, "", err
}

// syncProgress: ohne --json Fortschritt auf stderr (höchstens eine Zeile je
// Sekunde und Ordner), im Dauerbetrieb je Lauf eine Zeile auf stdout; mit
// --json nur die Läufe des Dauerbetriebs als NDJSON auf stdout.
func syncProgress(cmd *cobra.Command, a *app) func(ops.Progress) {
	asJSON, _ := cmd.Flags().GetBool("json")
	var mu sync.Mutex
	last := map[string]time.Time{}
	enc := json.NewEncoder(a.stdout)
	return func(p ops.Progress) {
		mu.Lock()
		defer mu.Unlock()
		// sync --watch --all (T2): jede Zeile nennt das Konto.
		who := ""
		if p.Account != "" {
			who = "[" + termLine(p.Account) + "] "
		}
		if p.Event == "account" {
			// Zustand eines Kontos unter --all (wartet, endet); auch ins Log.
			a.log.Warn("sync --watch --all: account", "account", p.Account, "message", p.Message)
			if !asJSON {
				fmt.Fprintf(a.stdout, "%s  %s%s\n", timefmt.Format(time.Now().UTC(), time.RFC3339), who, termLine(p.Message))
			}
			return
		}
		if asJSON {
			if p.Event == "round" && p.Round != nil {
				_ = enc.Encode(p.Round)
			}
			return
		}
		switch p.Event {
		case "window":
			key := p.Account + "\x00" + p.Mailbox
			if p.Done >= p.Total || time.Since(last[key]) < time.Second {
				return // nur laufende Erstsyncs melden, höchstens einmal je Sekunde
			}
			last[key] = time.Now()
			fmt.Fprintf(a.stderr, "  %s%s: %d/%d\n", who, termLine(p.Mailbox), p.Done, p.Total)
		case "index":
			key := p.Account + "\x00index"
			if p.Done >= p.Total || time.Since(last[key]) < time.Second {
				return
			}
			last[key] = time.Now()
			fmt.Fprintf(a.stderr, "  %ssearch index: %d/%d\n", who, p.Done, p.Total)
		case "error":
			fmt.Fprintf(a.stderr, "  %s%s: error: %s\n", who, termLine(p.Mailbox), termLine(p.Message))
		case "drafts":
			// Ablage im Entwürfe-Ordner (S2.5); im Dauerbetrieb auch zwischen
			// zwei Läufen, deshalb mit Zeit auf stdout.
			if watching, _ := cmd.Flags().GetBool("watch"); watching {
				fmt.Fprintf(a.stdout, "%s  %s%d drafts put into %s\n", timefmt.Format(time.Now().UTC(), time.RFC3339), who, p.Done, termLine(p.Mailbox))
			}
		case "actions":
			// Postfach-Aktionen (V6 der Nachbesserung T2): im Dauerbetrieb
			// je Takt mit Ergebnis eine Zeile; der einmalige Lauf nennt sie
			// in der Zusammenfassung.
			if watching, _ := cmd.Flags().GetBool("watch"); watching {
				fmt.Fprintf(a.stdout, "%s  %sactions: %s\n", timefmt.Format(time.Now().UTC(), time.RFC3339), who, termLine(p.Message))
			}
		case "sync_request":
			// Angeforderter Sync (Job sync, T2): nur im Dauerbetrieb.
			fmt.Fprintf(a.stdout, "%s  %srequested sync (job %d): %s\n", timefmt.Format(time.Now().UTC(), time.RFC3339), who, p.Done, termLine(p.Message))
		case "round":
			if r := p.Round; r != nil {
				line := fmt.Sprintf("%s  %s%d new, %d updated, %d removed, %d errors; %d messages mirrored",
					timefmt.Format(time.Now().UTC(), time.RFC3339), who, r.New, r.Updated, r.Removed, r.Errors, r.MessagesMirrored)
				if p.Message != "" {
					line += "; " + termLine(p.Message)
				}
				fmt.Fprintln(a.stdout, line)
			}
		}
	}
}

func renderSync(w io.Writer, out any) error {
	o, ok := out.(ops.SyncOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	if o.DryRun && len(o.Accounts) > 0 {
		// sync --watch --all --dry-run: je Konto wie ein einzelnes.
		for _, x := range o.Accounts {
			x.DryRun = true
			if x.Error != "" {
				fmt.Fprintf(w, "account %s: %s\n", termLine(x.Account), termLine(x.Error))
				continue
			}
			if err := renderSync(w, x); err != nil {
				return err
			}
		}
		return nil
	}
	if o.DryRun {
		fmt.Fprintf(w, "dry run: would sync %d mailboxes of account %s (strategy %s); nothing was written\n", len(o.Mailboxes), o.Account, o.Strategy)
		tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "MAILBOX\tROLE\tMIRRORED")
		for _, m := range o.Mailboxes {
			fmt.Fprintf(tw, "%s\t%s\t%d\n", termLine(m.Path), m.Role, m.Mirrored)
		}
		_ = tw.Flush()
		_, err := fmt.Fprintf(w, "%d messages mirrored so far\n", o.MessagesMirrored)
		return err
	}
	if len(o.Accounts) > 0 {
		// sync --watch --all (T2): je Konto eine Zeile, dann die Summen.
		for _, x := range o.Accounts {
			line := fmt.Sprintf("account %s: %d rounds: %d new, %d updated, %d removed, %d errors", termLine(x.Account), x.Rounds,
				x.New, x.Updated, x.Removed, x.Errors)
			if x.Error != "" {
				line += "; stopped: " + termLine(x.Error)
			}
			fmt.Fprintln(w, line)
		}
		fmt.Fprintf(w, "watch of %d accounts stopped after %d rounds: %d new, %d updated, %d removed\n", len(o.Accounts), o.Rounds,
			o.New, o.Updated, o.Removed)
	} else if o.Mode == "watch" {
		fmt.Fprintf(w, "watch stopped after %d rounds: %d new, %d updated, %d removed\n", o.Rounds, o.New, o.Updated, o.Removed)
	} else {
		fmt.Fprintf(w, "account %s (strategy %s, %s sync, %.1fs)\n", o.Account, o.Strategy, o.Mode, float64(o.DurationMS)/1000)
		tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "MAILBOX\tROLE\tNEW\tUPDATED\tREMOVED\tERRORS\tMIRRORED\tTOTAL")
		for _, m := range o.Mailboxes {
			note := ""
			if m.Reset {
				note = "\t(UIDVALIDITY changed, re-matched by Message-ID)"
			}
			fmt.Fprintf(tw, "%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d%s\n", termLine(m.Path), m.Role, m.New, m.Updated, m.Removed, m.Errors, m.Mirrored, m.Total, note)
		}
		_ = tw.Flush()
		for _, m := range o.Mailboxes {
			for _, p := range m.Problems {
				fmt.Fprintf(w, "  %s: %s\n", termLine(m.Path), termLine(p))
			}
		}
	}
	// Entwürfe (S2.5) und Suchindex (S1.7) vor den beiden Schlusszeilen,
	// die Skripte auswerten.
	renderSyncDrafts(w, o.Drafts)
	renderDraftCheck(w, o.DraftCheck)
	if x := o.Actions; x != nil {
		line := fmt.Sprintf("actions: %d done, %d failed, %d stale (%d actions; see action list)", x.OK, x.Failed, x.Stale, x.Actions)
		if x.Error != "" {
			line += "; stopped: " + termLine(x.Error) + " (the next sync goes on)"
		}
		fmt.Fprintln(w, line)
	}
	if o.AlreadyKnownDownloaded > 0 {
		// Messbarkeit (C2): Inhalt geladen, obwohl lokal schon vorhanden.
		fmt.Fprintf(w, "already known, downloaded anyway: %d messages (%s)\n", o.AlreadyKnownDownloaded, humanBytes(o.AlreadyKnownDownloadedBytes))
	}
	if o.LinkedDespiteSizeDifference > 0 {
		// Per Message-ID verknüpft, lokale Kopie bis ops.MaxLinkSizeExtra
		// Bytes größer (Restfall C2); gezählt werden Nachrichten.
		fmt.Fprintf(w, "linked despite size difference: %d messages\n", o.LinkedDespiteSizeDifference)
	}
	if o.IncompleteAnswers > 0 {
		// T1a Punkt 3: leere oder unvollständige Antwort, nichts entfernt.
		fmt.Fprintf(w, "incomplete server answers: %d (nothing removed; the next sync retries)\n", o.IncompleteAnswers)
	}
	if o.SkippedTooLarge > 0 {
		// A5.3 (D5): eigene Zeile statt nur Fehler je Ordner; die Grenze
		// steht in der Konfiguration ([imap] max_message_bytes).
		fmt.Fprintf(w, "%d skipped (larger than %d bytes, [imap] max_message_bytes); not fetched, counted as errors; raise the limit and run sync --full to fetch them\n",
			o.SkippedTooLarge, o.MaxMessageBytes)
	}
	if o.MessagesIndexed > 0 || o.IndexPending > 0 {
		line := fmt.Sprintf("search index: %d messages indexed", o.MessagesIndexed)
		if o.IndexPending > 0 {
			line += fmt.Sprintf(", %d still pending (the next sync continues)", o.IndexPending)
		}
		fmt.Fprintln(w, line)
	}
	fmt.Fprintf(w, "%d messages mirrored\n", o.MessagesMirrored)
	_, err := fmt.Fprintf(w, "%d errors\n", o.Errors)
	return err
}

// renderSyncDrafts nennt das Ergebnis des Jobs draft_push (Zähler, Ordner,
// Grund), keine Inhalte.
func renderSyncDrafts(w io.Writer, d *ops.SyncDrafts) {
	if d == nil {
		return
	}
	var parts []string
	if d.Pushed > 0 || (d.Error == "" && d.Waiting == 0) {
		where := ""
		if d.Mailbox != "" {
			where = " into " + termLine(d.Mailbox)
		}
		parts = append(parts, fmt.Sprintf("%d put%s (flags \\Draft \\Seen; nothing is sent)", d.Pushed, where))
	}
	if d.Waiting > 0 {
		parts = append(parts, fmt.Sprintf("%d changed less than 30 s ago, not put yet (a running sync --watch puts it once it has "+
			"been unchanged for 30 s; otherwise the next sync)", d.Waiting))
	}
	if d.TakenOver > 0 {
		parts = append(parts, fmt.Sprintf("%d taken over in the mail client (not pushed)", d.TakenOver))
	}
	if d.Missing > 0 {
		parts = append(parts, fmt.Sprintf("%d with their copy gone (not pushed)", d.Missing))
	}
	if d.Stale > 0 {
		parts = append(parts, fmt.Sprintf("%d ready but no longer the approved message: back to draft, not pushed (see draft show)", d.Stale))
	}
	if d.Failed > 0 {
		parts = append(parts, fmt.Sprintf("%d could not be built (see draft show)", d.Failed))
	}
	if d.AttachDenied > 0 {
		parts = append(parts, fmt.Sprintf("%d not stored: an attachment is blocked by the attachment guard (attach_denied); remove it with draft edit (see draft show)", d.AttachDenied))
	}
	if d.KeyRevoked > 0 {
		parts = append(parts, fmt.Sprintf("%d not stored because their API key was revoked or expired; agent drafts abandoned, your drafts held until you check them (see draft show)", d.KeyRevoked))
	}
	if d.Rejected > 0 {
		parts = append(parts, fmt.Sprintf("%d refused by the server (see draft show)", d.Rejected))
	}
	if d.Adopted > 0 {
		parts = append(parts, fmt.Sprintf("%d found in the Drafts folder from an interrupted push (recorded, not put twice)", d.Adopted))
	}
	if d.Error != "" {
		parts = append(parts, "error: "+termLine(d.Error))
	}
	fmt.Fprintf(w, "drafts: %s\n", strings.Join(parts, "; "))
}

// renderDraftCheck nennt, was die Prüfung nach dem Spiegeln an Entwürfen
// geändert hat (S2.6): Zähler und Draft-IDs, keine Inhalte.
func renderDraftCheck(w io.Writer, c *drafts.CheckReport) {
	if c == nil || c.Empty() {
		return
	}
	var parts []string
	if n := c.SentByMessageID + c.SentByFallback + c.SentByThread + c.SentBySubject + c.SentByScheduled; n > 0 {
		how := []string{}
		if c.SentByMessageID > 0 {
			how = append(how, fmt.Sprintf("%d by Message-ID", c.SentByMessageID))
		}
		if c.SentByFallback > 0 {
			how = append(how, fmt.Sprintf("%d by recipients, subject and text", c.SentByFallback))
		}
		if c.SentByThread > 0 {
			how = append(how, fmt.Sprintf("%d by thread (reply to the same message, same recipients, similar text)", c.SentByThread))
		}
		if c.SentBySubject > 0 {
			how = append(how, fmt.Sprintf("%d by subject (new email, same recipients and subject, similar text)", c.SentBySubject))
		}
		if c.SentByScheduled > 0 {
			how = append(how, fmt.Sprintf("%d by the scheduled message (scheduled in the mail client, now sent)", c.SentByScheduled))
		}
		ids := make([]string, 0, len(c.SentDraftIDs))
		for _, id := range c.SentDraftIDs {
			ids = append(ids, strconv.FormatInt(id, 10))
		}
		parts = append(parts, fmt.Sprintf("%d sent in the mail client, now sent_by_human (%s; draft %s)", n, strings.Join(how, ", "),
			strings.Join(ids, ", ")))
	}
	if c.Scheduled > 0 {
		ids := make([]string, 0, len(c.ScheduledDraftIDs))
		for _, id := range c.ScheduledDraftIDs {
			ids = append(ids, strconv.FormatInt(id, 10))
		}
		parts = append(parts, fmt.Sprintf("%d scheduled in the mail client, not sent yet (draft %s)", c.Scheduled, strings.Join(ids, ", ")))
	}
	if c.ScheduleCancelled > 0 {
		parts = append(parts, fmt.Sprintf("%d schedule(s) cancelled in the mail client (back in the Drafts folder, taken over)", c.ScheduleCancelled))
	}
	if c.ScheduledGone > 0 {
		parts = append(parts, fmt.Sprintf("%d scheduled message(s) gone without a copy in Sent (closed as copy_gone after "+
			"[draft] copy_gone_after unless a sent message is detected)", c.ScheduledGone))
	}
	if c.ReplacedInThread > 0 {
		ids := make([]string, 0, len(c.ReplacedDraftIDs))
		for _, id := range c.ReplacedDraftIDs {
			ids = append(ids, strconv.FormatInt(id, 10))
		}
		parts = append(parts, fmt.Sprintf("%d replaced by an own reply in the thread (copy gone from the Drafts folder, "+
			"same recipients, other text), now abandoned (draft %s)", c.ReplacedInThread, strings.Join(ids, ", ")))
	}
	if c.CopyTrashed > 0 {
		ids := make([]string, 0, len(c.CopyTrashedDraftIDs))
		for _, id := range c.CopyTrashedDraftIDs {
			ids = append(ids, strconv.FormatInt(id, 10))
		}
		parts = append(parts, fmt.Sprintf("%d with the copy moved to the trash in the mail client, now abandoned (copy_trashed; draft %s)",
			c.CopyTrashed, strings.Join(ids, ", ")))
	}
	if c.CopyGone > 0 {
		ids := make([]string, 0, len(c.CopyGoneDraftIDs))
		for _, id := range c.CopyGoneDraftIDs {
			ids = append(ids, strconv.FormatInt(id, 10))
		}
		parts = append(parts, fmt.Sprintf("%d with the copy gone from the Drafts folder for longer than [draft] copy_gone_after "+
			"and no sent message detected, now abandoned (copy_gone; draft %s)", c.CopyGone, strings.Join(ids, ", ")))
	}
	if c.Expired > 0 {
		parts = append(parts, fmt.Sprintf("%d approval(s) ran out, back to status draft", c.Expired))
	}
	if c.Missing > 0 {
		parts = append(parts, fmt.Sprintf("%d copy/copies gone from the Drafts folder without a matching sent message "+
			"(closed as copy_gone after [draft] copy_gone_after unless detected; or close with draft mark-sent or draft abandon)", c.Missing))
	}
	if c.AdoptedClosed > 0 {
		parts = append(parts, fmt.Sprintf("%d copy/copies of an interrupted upload found for closed drafts; they stay in the Drafts folder "+
			"(draft show <id>)", c.AdoptedClosed))
	}
	if c.LostAttempts > 0 {
		parts = append(parts, fmt.Sprintf("%d interrupted upload(s) of closed drafts never reached the Drafts folder", c.LostAttempts))
	}
	if c.TakenOver > 0 {
		parts = append(parts, fmt.Sprintf("%d edited in the mail client (taken over)", c.TakenOver))
	}
	fmt.Fprintf(w, "drafts: %s\n", strings.Join(parts, "; "))
}

// --- sync request (T2) --------------------------------------------------------

func syncRequestFlags(cmd *cobra.Command) {
	cmd.Flags().String("mailbox", "", "only this mailbox (default: all mailboxes)")
}

func syncRequestInput(cmd *cobra.Command, _ []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	in := ops.SyncRequestInput{Account: accountFlag(cmd)}
	if cmd.Flags().Changed("mailbox") {
		v, _ := cmd.Flags().GetString("mailbox")
		if strings.TrimSpace(v) == "" {
			return nil, "", usageError{errors.New("--mailbox must not be empty")}
		}
		in.Mailbox = v
	}
	b, err := json.Marshal(in)
	return b, "", err
}

func renderSyncRequest(w io.Writer, out any) error {
	o, ok := out.(ops.SyncRequestOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	what := "all mailboxes"
	if o.Mailbox != "" {
		what = "mailbox " + termLine(o.Mailbox)
	}
	switch {
	case o.DryRun:
		fmt.Fprintf(w, "dry run: would queue a sync of account %s (%s); nothing was queued\n", o.Account, what)
	case o.Status == "too_soon":
		fmt.Fprintf(w, "sync of account %s (%s) not queued: the last request (job %d) is less than 60 s old; ask again after %s\n",
			o.Account, what, o.JobID, o.RetryAfter)
	case o.Merged:
		fmt.Fprintf(w, "sync of account %s (%s) added to queued job %d\n", o.Account, what, o.JobID)
	default:
		fmt.Fprintf(w, "sync of account %s (%s) queued as job %d\n", o.Account, what, o.JobID)
	}
	_, err := fmt.Fprintf(w, "note: %s\n", o.Note)
	return err
}

// --- mailbox list -------------------------------------------------------------

func accountOnlyInput(cmd *cobra.Command, _ []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	m := map[string]string{}
	if v := accountFlag(cmd); v != "" {
		m["account"] = v
	}
	b, err := json.Marshal(m)
	return b, "", err
}

func renderMailboxes(w io.Writer, out any) error {
	o, ok := out.(ops.MailboxesListOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	if len(o.Mailboxes) == 0 {
		_, err := fmt.Fprintf(w, "No mailboxes for account %s yet; run: sync -a %s\n", o.Account, o.Account)
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "MAILBOX\tROLE\tTOTAL\tMIRRORED\tUNREAD\tSYNC\tLAST SYNC")
	for _, m := range o.Mailboxes {
		last := m.LastSyncAt
		if last == "" {
			last = "never"
		}
		fmt.Fprintf(tw, "%s\t%s\t%d\t%d\t%d\t%s\t%s\n", termLine(m.Path), m.Role, m.Total, m.Mirrored, m.Unread, m.SyncPhase, last)
	}
	return tw.Flush()
}

// --- show ---------------------------------------------------------------------

func showFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("headers", false, "show the raw header lines instead of the text")
	cmd.Flags().Bool("strip-quotes", false, "show only the new text of a reply (quoted parts removed)")
	maxCharsFlag(cmd)
}

// maxCharsFlag: --max-chars kürzt den Text (0 = ganz).
func maxCharsFlag(cmd *cobra.Command) {
	cmd.Flags().Int("max-chars", 0, "cut the text after this many characters (0 = no limit)")
}

// setMaxChars übernimmt --max-chars in die Eingabe (Feld name).
func setMaxChars(cmd *cobra.Command, m map[string]any, name, flag string) error {
	n, _ := cmd.Flags().GetInt(flag)
	switch {
	case n < 0:
		return usageError{fmt.Errorf("--%s must not be negative", flag)}
	case n > 0:
		m[name] = n
	}
	return nil
}

// showInput: Eine Zahl ist die lokale ID, alles andere eine Message-ID.
func showInput(cmd *cobra.Command, args []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	headers, _ := cmd.Flags().GetBool("headers")
	m := map[string]any{}
	if id, err := strconv.ParseInt(args[0], 10, 64); err == nil {
		m["id"] = id
	} else {
		m["message_id"] = args[0]
	}
	if v := accountFlag(cmd); v != "" {
		m["account"] = v
	}
	if headers {
		m["headers"] = true
	}
	if strip, _ := cmd.Flags().GetBool("strip-quotes"); strip {
		m["strip_quotes"] = true
	}
	if err := setMaxChars(cmd, m, "max_chars", "max-chars"); err != nil {
		return nil, "", err
	}
	b, err := json.Marshal(m)
	return b, "", err
}

func addrList(raw json.RawMessage) string {
	var as []struct {
		Name    string `json:"name"`
		Address string `json:"address"`
	}
	_ = json.Unmarshal(raw, &as)
	parts := make([]string, 0, len(as))
	for _, a := range as {
		if a.Name != "" {
			parts = append(parts, a.Name+" <"+a.Address+">")
		} else {
			parts = append(parts, a.Address)
		}
	}
	return strings.Join(parts, ", ")
}

func renderShow(w io.Writer, out any) error {
	o, ok := out.(ops.MessageOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	var where []string
	imported, onServer := false, false
	for _, l := range o.Mailboxes {
		if l.Role == "import" {
			where = append(where, fmt.Sprintf("%s (imported)", termLine(l.Mailbox)))
			imported = true
			continue
		}
		onServer = true
		where = append(where, fmt.Sprintf("%s (uid %d)", termLine(l.Mailbox), l.UID))
	}
	yn := map[bool]string{true: "yes", false: "no"}
	tw := tabwriter.NewWriter(w, 0, 4, 1, ' ', 0)
	fmt.Fprintf(tw, "id:\t%d\n", o.ID)
	fmt.Fprintf(tw, "account:\t%s\n", termLine(o.Account))
	fmt.Fprintf(tw, "mailboxes:\t%s\n", strings.Join(where, ", "))
	fmt.Fprintf(tw, "message-id:\t%s\n", termLine(o.MessageID))
	fmt.Fprintf(tw, "date:\t%s\n", termLine(o.Date))
	if o.ScheduledFor != "" {
		// A10 Teil 3: geplant, nicht gesendet.
		fmt.Fprintf(tw, "scheduled:\t%s (scheduled in the mail client; not sent yet)\n", o.ScheduledFor)
	}
	if o.Template {
		fmt.Fprintf(tw, "template:\tyes (Gmail template, not a draft)\n") // A16
	}
	fmt.Fprintf(tw, "from:\t%s\n", termLine(o.From))
	if o.FromContact != "" {
		fmt.Fprintf(tw, "contact:\t%s\n", termLine(o.FromContact)) // A20: Name aus den eigenen Kontakten
	}
	fmt.Fprintf(tw, "to:\t%s\n", termLine(addrList(o.To)))
	if cc := addrList(o.Cc); cc != "" {
		fmt.Fprintf(tw, "cc:\t%s\n", termLine(cc))
	}
	fmt.Fprintf(tw, "subject:\t%s\n", termLine(o.Subject))
	fmt.Fprintf(tw, "size:\t%d\n", o.Size)
	flags := strings.Join(termLines(o.Flags), ", ")
	if o.PendingFlags {
		// E1: lokal schon geändert (mark), der Server folgt mit dem Job.
		flags += " (pending: not yet on the server)"
	}
	fmt.Fprintf(tw, "flags:\t%s\n", flags)
	if len(o.Tags) > 0 {
		fmt.Fprintf(tw, "tags:\t%s\n", strings.Join(o.Tags, ", "))
	}
	if len(o.Keywords) > 0 {
		fmt.Fprintf(tw, "keywords:\t%s\n", strings.Join(termLines(o.Keywords), ", "))
	}
	fmt.Fprintf(tw, "attachments:\t%s\n", yn[o.HasAttachments])
	fmt.Fprintf(tw, "photos:\t%s\n", yn[o.HasPhotos]) // A13 Teil 2: inline oder als Anhang
	deleted := yn[o.DeletedRemote]
	if o.DeletedRemote && imported && !onServer {
		deleted = "not on the server (imported only)"
	}
	fmt.Fprintf(tw, "deleted on server:\t%s\n", deleted)
	if o.ThreadID != 0 {
		fmt.Fprintf(tw, "thread:\t%d\n", o.ThreadID)
	}
	if a := o.Auth; a.SPF != "" {
		fmt.Fprintf(tw, "sender checks:\tspf %s, dkim %s, dmarc %s\n", termLine(a.SPF), termLine(a.DKIM), termLine(a.DMARC))
	}
	if o.HiddenTextRemoved {
		fmt.Fprintf(tw, "warning:\thidden text removed (the HTML contained text a reader would not see; possible prompt injection)\n")
	}
	if o.AlternativeMismatch {
		fmt.Fprintf(tw, "warning:\tplain text differs from the HTML part (a mail client shows the HTML; possible prompt injection)\n")
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if o.Headers != "" {
		fmt.Fprintln(w, "--- headers ---")
		if _, err := fmt.Fprint(w, termText(o.Headers)); err != nil {
			return err
		}
		if o.Truncated {
			fmt.Fprintln(w, "[cut after --max-chars]")
		}
		return renderShowAttachments(w, o.Attachments)
	}
	if o.Text != nil {
		label := "--- text ---"
		switch o.TextSource {
		case "html":
			label = "--- text (from HTML) ---"
		case "plain_unquoted", "html_unquoted":
			label = "--- text (quotes removed) ---"
		}
		fmt.Fprintln(w, label)
		if _, err := fmt.Fprintln(w, termText(strings.TrimRight(*o.Text, "\r\n"))); err != nil {
			return err
		}
		if o.Truncated {
			fmt.Fprintln(w, "[cut after --max-chars]")
		}
	}
	if len(o.Links) > 0 {
		fmt.Fprintln(w, "--- links ---")
		for _, raw := range o.Links {
			var l struct {
				Text     string   `json:"text"`
				URL      string   `json:"url"`
				Host     string   `json:"host"`
				Warnings []string `json:"warnings"`
			}
			_ = json.Unmarshal(raw, &l)
			line := termLine(l.Host) + "  " + termLine(l.URL)
			if l.Text != "" && l.Text != l.URL {
				line += "  (" + termLine(l.Text) + ")"
			}
			if len(l.Warnings) > 0 {
				line += "  WARNING: " + strings.Join(termLines(l.Warnings), ", ")
			}
			fmt.Fprintln(w, line)
		}
	}
	return renderShowAttachments(w, o.Attachments)
}

// renderShowAttachments hängt die Anhangsliste an show an (wie attach list).
func renderShowAttachments(w io.Writer, list []ops.AttachmentOutput) error {
	if len(list) == 0 {
		return nil
	}
	fmt.Fprintln(w, "--- attachments ---")
	return attachTable(w, list)
}

// --- thread ---------------------------------------------------------------------

func threadFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("strip-quotes", false, "show the new text of each message (quoted parts removed)")
	cmd.Flags().Bool("message", false, "the argument is a message id; show the thread of that message")
	cmd.Flags().Int("max-messages", 0, "only the newest messages (0 = all)")
	cmd.Flags().Int("max-chars", 0, "with --strip-quotes: cut each text after this many characters (0 = no limit)")
}

func threadInput(cmd *cobra.Command, args []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil || id <= 0 {
		return nil, "", usageError{errors.New("thread id must be a positive number")}
	}
	m := map[string]any{"id": id}
	if byMsg, _ := cmd.Flags().GetBool("message"); byMsg {
		m = map[string]any{"message": id}
	}
	if acct := accountFlag(cmd); acct != "" {
		m["account"] = acct // nur, wenn der Thread zu diesem Konto gehört
	}
	if strip, _ := cmd.Flags().GetBool("strip-quotes"); strip {
		m["text"] = true
	}
	if err := setMaxChars(cmd, m, "max_messages", "max-messages"); err != nil {
		return nil, "", err
	}
	if err := setMaxChars(cmd, m, "max_chars_per_message", "max-chars"); err != nil {
		return nil, "", err
	}
	b, err := json.Marshal(m)
	return b, "", err
}

func renderThread(w io.Writer, out any) error {
	o, ok := out.(ops.ThreadOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	fmt.Fprintf(w, "thread %d (account %s): %s\n", o.ID, termLine(o.Account), termLine(o.Subject))
	fmt.Fprintf(w, "%d messages, %s to %s\n", o.MessageCount, o.FirstDate, o.LastDate)
	if len(o.Participants) > 0 {
		names := make(map[string]string, len(o.ParticipantContacts))
		for _, p := range o.ParticipantContacts {
			names[p.Participant] = p.Contact
		}
		list := make([]string, len(o.Participants))
		for i, p := range o.Participants {
			list[i] = senderText(p, names[p], o.ContactsOn, 0)
		}
		fmt.Fprintf(w, "participants: %s\n", strings.Join(list, ", "))
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tDATE\tFROM\tSUBJECT\tFLAGS")
	for _, m := range o.Messages {
		flags := strings.Join(m.Flags, ",")
		if m.HasAttachments {
			flags = strings.Trim(flags+",attachment", ",")
		}
		if m.HasPhotos {
			flags = strings.Trim(flags+",photo", ",")
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", m.ID, m.Date, senderText(m.From, m.FromContact, o.ContactsOn, 0), termLine(m.Subject)+stateMarks(m.Roles, m.ScheduledFor, m.Template), flags)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if o.MessagesOmitted > 0 {
		fmt.Fprintf(w, "(%d older messages not shown)\n", o.MessagesOmitted)
	}
	for _, m := range o.Messages {
		if m.Text == nil {
			continue
		}
		fmt.Fprintf(w, "--- %d: %s ---\n", m.ID, senderText(m.From, m.FromContact, o.ContactsOn, 0))
		if m.HiddenTextRemoved {
			fmt.Fprintln(w, "(hidden text removed)")
		}
		if m.AlternativeMismatch {
			fmt.Fprintln(w, "(plain text differs from the HTML part)")
		}
		fmt.Fprintln(w, termText(strings.TrimRight(*m.Text, "\r\n")))
		if m.Truncated {
			fmt.Fprintln(w, "[cut after --max-chars]")
		}
	}
	return nil
}

// --- attach list / text ---------------------------------------------------------

func positiveID(arg, what string) (int64, error) {
	id, err := strconv.ParseInt(arg, 10, 64)
	if err != nil || id <= 0 {
		return 0, usageError{fmt.Errorf("%s must be a positive number", what)}
	}
	return id, nil
}

func attachListInput(_ *cobra.Command, args []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	id, err := positiveID(args[0], "message id")
	if err != nil {
		return nil, "", err
	}
	b, err := json.Marshal(map[string]any{"message": id})
	return b, "", err
}

func attachTextFlags(cmd *cobra.Command) {
	maxCharsFlag(cmd)
	cmd.Flags().Int64("message", 0, "only if the attachment belongs to this message id")
}

func attachTextInput(cmd *cobra.Command, args []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	id, err := positiveID(args[0], "attachment id")
	if err != nil {
		return nil, "", err
	}
	m := map[string]any{"id": id}
	if msg, _ := cmd.Flags().GetInt64("message"); msg != 0 {
		if msg < 0 {
			return nil, "", usageError{fmt.Errorf("--message must be a positive number")}
		}
		m["message"] = msg
	}
	if acct := accountFlag(cmd); acct != "" {
		m["account"] = acct
	}
	if err := setMaxChars(cmd, m, "max_chars", "max-chars"); err != nil {
		return nil, "", err
	}
	b, err := json.Marshal(m)
	return b, "", err
}

func renderAttachList(w io.Writer, out any) error {
	o, ok := out.(ops.AttachmentsListOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	if len(o.Attachments) == 0 {
		_, err := fmt.Fprintf(w, "message %d has no attachments\n", o.MessageID)
		return err
	}
	return attachTable(w, o.Attachments)
}

// attachTable: ID, Teil, Dateiname, erkannter Typ, Größe, Extraktion, Hinweise.
func attachTable(w io.Writer, list []ops.AttachmentOutput) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tPART\tFILENAME\tTYPE\tSIZE\tTEXT\tNOTES")
	for _, a := range list {
		var notes []string
		if a.TypeMismatch {
			notes = append(notes, "TYPE MISMATCH: "+a.MismatchReason)
		}
		if a.Executable {
			notes = append(notes, "EXECUTABLE")
		}
		if a.Inline {
			notes = append(notes, "inline")
		}
		if a.Image != "" {
			notes = append(notes, "image: "+a.Image) // A13 Teil 2: photo | other
		}
		if a.Truncated {
			notes = append(notes, "truncated")
		}
		if a.HiddenText {
			notes = append(notes, "hidden text removed")
		}
		if a.ExtractError != "" {
			notes = append(notes, a.ExtractError)
		}
		name := a.Filename
		if name == "" {
			name = "(no name)"
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%d\t%s\t%s\n", a.ID, a.PartID, termLine(name), a.ContentType, a.Size, a.ExtractStatus,
			termLine(strings.Join(notes, "; ")))
	}
	return tw.Flush()
}

func renderAttachText(w io.Writer, out any) error {
	o, ok := out.(ops.AttachmentTextOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	fmt.Fprintf(w, "attachment %d of message %d: %s (%s), text: %s\n", o.ID, o.MessageID, termLine(o.Filename), o.ContentType, o.ExtractStatus)
	if o.TypeMismatch {
		fmt.Fprintf(w, "warning: type mismatch: %s\n", termLine(o.MismatchReason))
	}
	if o.HiddenText {
		fmt.Fprintln(w, "warning: hidden text removed")
	}
	if o.ExtractError != "" {
		fmt.Fprintf(w, "note: %s\n", termLine(o.ExtractError))
	}
	if o.ExtractedNow {
		fmt.Fprintln(w, "note: extracted now; the next sync stores it")
	}
	if o.Text == "" {
		return nil
	}
	fmt.Fprintln(w, "--- text ---")
	_, err := fmt.Fprintln(w, termText(strings.TrimRight(o.Text, "\r\n")))
	if err == nil && o.Truncated {
		fmt.Fprintln(w, "[text cut]")
	}
	return err
}

// --- mailbox overview -----------------------------------------------------------

func overviewFlags(cmd *cobra.Command) {
	cmd.Flags().String("since", "", "only messages since: duration (24h, 7d), date (2026-10-01) or RFC 3339")
	cmd.Flags().Int("limit", 0, fmt.Sprintf("headers per part, unread and read (default %d, at most %d)", ops.DefaultOverviewLimit, ops.MaxOverviewLimit))
}

func overviewInput(cmd *cobra.Command, args []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	id, err := positiveID(args[0], "mailbox id")
	if err != nil {
		return nil, "", err
	}
	m := map[string]any{"mailbox": id}
	if acct := accountFlag(cmd); acct != "" {
		m["account"] = acct
	}
	if v, _ := cmd.Flags().GetString("since"); v != "" {
		m["since"] = v
	}
	if err := setMaxChars(cmd, m, "limit", "limit"); err != nil {
		return nil, "", err
	}
	b, err := json.Marshal(m)
	return b, "", err
}

func renderOverview(w io.Writer, out any) error {
	o, ok := out.(ops.MailboxOverviewOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	fmt.Fprintf(w, "mailbox %s (account %s)\n\n--- unread ---\n", termLine(o.Mailbox), termLine(o.Account))
	if err := renderSearch(w, o.Unread); err != nil {
		return err
	}
	fmt.Fprintln(w, "\n--- read ---")
	return renderSearch(w, o.Read)
}

// attach retry (A12 Teil 3 (c)): fehlgeschlagene Textauszüge wiederholen.
func attachRetryFlags(cmd *cobra.Command) {
	cmd.Flags().Int64("message", 0, "only failed attachments of this message id")
	cmd.Flags().Int64Slice("attachment", nil, "only this attachment id (repeatable)")
	cmd.Flags().Bool("all-failed", false, "all failed attachments of the account")
}

func attachRetryInput(cmd *cobra.Command, _ []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	m := map[string]any{}
	if acct := accountFlag(cmd); acct != "" {
		m["account"] = acct
	}
	if msg, _ := cmd.Flags().GetInt64("message"); msg != 0 {
		if msg < 0 {
			return nil, "", usageError{fmt.Errorf("--message must be a positive number")}
		}
		m["message"] = msg
	}
	if ids, _ := cmd.Flags().GetInt64Slice("attachment"); len(ids) > 0 {
		for _, id := range ids {
			if id <= 0 {
				return nil, "", usageError{fmt.Errorf("--attachment must be a positive number")}
			}
		}
		m["attachments"] = ids
	}
	if all, _ := cmd.Flags().GetBool("all-failed"); all {
		m["all_failed"] = true
	}
	if len(m) == 0 || (len(m) == 1 && m["account"] != nil) {
		return nil, "", usageError{fmt.Errorf("choose what to retry: --message <id>, --attachment <id> or --all-failed")}
	}
	b, err := json.Marshal(m)
	return b, "", err
}

func renderAttachRetry(w io.Writer, out any) error {
	o, ok := out.(ops.AttachRetryOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	prefix := ""
	if o.DryRun {
		prefix = "dry run: "
	}
	fmt.Fprintf(w, "%saccount %s: %d failed attachments back to pending\n", prefix, o.Account, o.Count)
	fmt.Fprintln(w, termLine(o.NextStep))
	return nil
}
