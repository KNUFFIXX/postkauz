package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/KNUFFIXX/postkauz/internal/brand"
	"github.com/KNUFFIXX/postkauz/internal/drafts"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/secrets"
)

// Entwürfe, Freigaben und Identitäten (S2.3). Grundform der Kommandos;
// S2.7 baut sie aus (A02 S2.7: draft show --eml, weitere Optionen). Die
// Bindungen sind ausdrücklich geschrieben (ADR-004); eine Operation darf
// mehrere Kommandos haben (drafts.create: draft new|reply|forward), die
// zusammen alle Felder ihres Schemas erreichen.
func init() {
	bindings = append(bindings, draftBindings...)
}

var draftBindings = []binding{
	{op: "drafts.create", path: []string{"draft", "new"}, args: cobra.NoArgs, flags: draftNewFlags, input: draftCreateInput("new"),
		human:  renderDraftWrite,
		covers: []string{"account", "kind", "identity", "to", "cc", "bcc", "subject", "body_markdown", "body_html", "attachments", "signature", "hold_until"}},
	{op: "drafts.create", path: []string{"draft", "reply"}, use: "<message-id|Message-ID>", args: cobra.ExactArgs(1), flags: draftReplyFlags,
		input: draftCreateInput("reply"), human: renderDraftWrite,
		covers: []string{"account", "kind", "in_reply_to", "in_reply_to_message_id", "identity", "to", "cc", "bcc", "subject",
			"body_markdown", "body_html", "attachments", "quote", "signature", "derive_recipients", "hold_until"}},
	{op: "drafts.create", path: []string{"draft", "forward"}, use: "<message-id|Message-ID>", args: cobra.ExactArgs(1), flags: draftForwardFlags,
		input: draftCreateInput("forward"), human: renderDraftWrite,
		covers: []string{"account", "kind", "in_reply_to", "in_reply_to_message_id", "identity", "to", "cc", "bcc", "subject",
			"body_markdown", "body_html", "attachments", "signature", "include_attachments", "hold_until"}},
	{op: "drafts.update", path: []string{"draft", "edit"}, use: "<draft-id>", args: cobra.ExactArgs(1), flags: draftEditFlags,
		input: draftEditInput, human: renderDraftWrite,
		covers: []string{"draft_id", "to", "cc", "bcc", "subject", "body_markdown", "body_html", "attachments", "quote", "signature",
			"hold_until"}},
	{op: "drafts.get", path: []string{"draft", "show"}, use: "<draft-id> [-a ACCOUNT] [--max-chars N] [--eml]", args: cobra.ExactArgs(1), flags: draftShowFlags,
		input: draftShowInput, human: renderDraftShow, notes: draftShowNotes, covers: []string{"draft_id", "account", "max_chars", "eml"}},
	{op: "drafts.list", path: []string{"draft", "list"}, args: cobra.NoArgs, flags: draftListFlags, input: draftListInput,
		human: renderDraftList, covers: []string{"account", "status", "limit"}},
	{op: "drafts.request_ready", path: []string{"draft", "request"}, use: "<draft-id>", args: cobra.ExactArgs(1), input: draftIDArg,
		human: renderDraftRequest, covers: []string{"draft_id"}},
	{op: "drafts.abandon", path: []string{"draft", "abandon"}, use: "<draft-id>", args: cobra.ExactArgs(1), input: draftIDArg,
		human: renderDraftClose, covers: []string{"draft_id"}},
	{op: "drafts.mark_sent", path: []string{"draft", "mark-sent"}, use: "<draft-id>", args: cobra.ExactArgs(1), input: draftIDArg,
		human: renderDraftClose, covers: []string{"draft_id"}},
	{op: "drafts.approve", path: []string{"approve"}, use: "<approval-id>", args: cobra.ExactArgs(1), input: approvalIDArg,
		human: renderDecide, covers: []string{"approval_id"}},
	{op: "drafts.reject", path: []string{"reject"}, use: "<approval-id> [--reason TEXT]", args: cobra.ExactArgs(1), flags: rejectFlags,
		input: rejectInput, human: renderDecide, covers: []string{"approval_id", "reason"}},
	{op: "approvals.get", path: []string{"approval", "show"}, use: "<approval-id>", args: cobra.ExactArgs(1), input: approvalIDArg,
		human: renderApproval, covers: []string{"approval_id"}},
	{op: "identities.add", path: []string{"identity", "add"}, args: cobra.NoArgs, flags: identityAddFlags, input: identityAddInput,
		human:  renderIdentityResult,
		covers: []string{"account", "name", "email", "reply_to", "signature_text", "signature_html", "style_file", "reply_prefix", "forward_prefix", "default"}},
	{op: "identities.list", path: []string{"identity", "list"}, args: cobra.NoArgs, input: accountOnlyInput, human: renderIdentities,
		covers: []string{"account"}},
	{op: "identities.set_default", path: []string{"identity", "set-default"}, use: "<identity-id>", args: cobra.ExactArgs(1),
		input: identityIDArg, human: renderIdentityResult, covers: []string{"id"}},
	{op: "identities.remove", path: []string{"identity", "remove"}, use: "<identity-id>", args: cobra.ExactArgs(1),
		input: identityIDArg, human: renderIdentityResult, covers: []string{"id"}},
}

// maxInputFile begrenzt Text aus Dateien (Markdown, HTML, Signatur); die
// Operation prüft danach ihre eigene Grenze (200.000 Zeichen).
const maxInputFile = 4 << 20

// readInputFile liest eine Textdatei des Menschen; "-" ist die
// Standardeingabe. Der Inhalt geht in die Eingabe der Operation, nie in
// Fehlermeldungen.
func readInputFile(a *app, flag, path string) (string, error) {
	var r io.Reader
	if path == "-" {
		r = a.stdin
	} else {
		f, err := os.Open(path)
		if err != nil {
			// Die Meldung des Betriebssystems nennt den Pfad; der Dateiname
			// kommt nie in Fehler oder Log (B1).
			if errors.Is(err, fs.ErrNotExist) {
				return "", usageError{fmt.Errorf("--%s: file not found", flag)}
			}
			return "", usageError{fmt.Errorf("--%s: cannot open the file", flag)}
		}
		defer func() { _ = f.Close() }()
		r = f
	}
	b, err := io.ReadAll(io.LimitReader(r, maxInputFile+1))
	if err != nil {
		return "", usageError{fmt.Errorf("--%s: cannot read the file", flag)}
	}
	if len(b) > maxInputFile {
		return "", usageError{fmt.Errorf("--%s: file larger than %d bytes", flag, maxInputFile)}
	}
	return string(b), nil
}

func marshalInput(m map[string]any) (json.RawMessage, secrets.Secret, error) {
	b, err := json.Marshal(m)
	return b, "", err
}

// --- draft new|reply|forward|edit ------------------------------------------------

// draftContentFlags sind die Optionen für Empfänger, Betreff, Text und
// Anhänge (new, reply, forward, edit).
func draftContentFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.StringArray("to", nil, "recipient, \"Name <address>\" or address; repeat for more")
	f.StringArray("cc", nil, "copy recipient; repeat for more")
	f.StringArray("bcc", nil, "blind copy recipient; repeat for more")
	f.String("subject", "", "subject (reply/forward: default is the original subject with Re:/Fwd:)")
	f.String("body-file", "", "text of the draft as Markdown from this file (- = standard input)")
	f.String("html-file", "", "text of the draft as HTML from this file (- = standard input), instead of --body-file")
	f.StringArray("attach", nil, "attachment: an attachment id (attach list) or a file below attach_dir; repeat for more")
}

func draftNewFlags(cmd *cobra.Command) {
	draftContentFlags(cmd)
	cmd.Flags().String("identity", "", "sender identity (address or id; default: the default identity of the account)")
	cmd.Flags().Bool("no-signature", false, "do not append the signature of the identity")
	holdUntilFlag(cmd)
}

// holdUntilFlag: Vorlagedatum (A13 Teil 1); "off" hebt bei draft edit auf.
func holdUntilFlag(cmd *cobra.Command) {
	cmd.Flags().String("hold-until", "", "keep the draft in PostKauz only until this time (YYYY-MM-DD = 06:00 local time, or RFC 3339) "+
		"and put it into the Drafts folder then; only for a draft never put there; nothing is sent; draft edit: off lifts the hold")
}

// holdUntilInput setzt hold_until aus --hold-until ("off" = aufheben).
func holdUntilInput(cmd *cobra.Command, m map[string]any) {
	if !cmd.Flags().Changed("hold-until") {
		return
	}
	v, _ := cmd.Flags().GetString("hold-until")
	if strings.EqualFold(strings.TrimSpace(v), "off") {
		v = ""
	}
	m["hold_until"] = v
}

func draftReplyFlags(cmd *cobra.Command) {
	draftNewFlags(cmd)
	cmd.Flags().Bool("all", false, "reply to all (others of To/Cc in Cc, without own addresses)")
	cmd.Flags().Bool("no-quote", false, "do not quote the original message")
	cmd.Flags().Bool("no-derive-recipients", false, "do not take recipients from the original message: only --to/--cc/--bcc, or none at all")
}

func draftForwardFlags(cmd *cobra.Command) {
	draftNewFlags(cmd)
	cmd.Flags().Bool("no-attachments", false, "do not include the attachments of the original message")
}

func draftEditFlags(cmd *cobra.Command) {
	draftContentFlags(cmd)
	cmd.Flags().Bool("no-attachments", false, "remove all attachments")
	cmd.Flags().Bool("quote", true, "quote the original message (--quote=false removes the quote)")
	cmd.Flags().Bool("signature", true, "append the signature (--signature=false removes it)")
	// Wie bei draft new|reply (S2.7: "Felder wie new"): --no-quote und
	// --no-signature sind dasselbe wie --quote=false bzw. --signature=false.
	cmd.Flags().Bool("no-quote", false, "remove the quote of the original message (same as --quote=false)")
	cmd.Flags().Bool("no-signature", false, "remove the signature (same as --signature=false)")
	holdUntilFlag(cmd)
}

// addrFlag liest eine wiederholbare Adressoption; leere Einträge fallen weg
// (--cc "" leert die Liste bei draft edit).
func addrFlag(cmd *cobra.Command, name string) []string {
	v, _ := cmd.Flags().GetStringArray(name)
	out := []string{}
	for _, s := range v {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// attachFlag: eine Zahl ist die ID eines Anhangs im Spiegel, sonst ein
// Dateipfad unter attach_dir.
func attachFlag(cmd *cobra.Command) []map[string]any {
	v, _ := cmd.Flags().GetStringArray("attach")
	out := []map[string]any{}
	for _, s := range v {
		if s = strings.TrimSpace(s); s == "" {
			continue
		}
		if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 0 {
			out = append(out, map[string]any{"attachment_id": n})
		} else {
			out = append(out, map[string]any{"file": s})
		}
	}
	return out
}

// draftContent setzt Empfänger, Betreff, Text und Anhänge (nur genannte
// Optionen; bei edit ersetzt jede genannte den gespeicherten Wert).
func draftContent(cmd *cobra.Command, a *app, m map[string]any) error {
	f := cmd.Flags()
	for _, n := range []string{"to", "cc", "bcc"} {
		if f.Changed(n) {
			m[n] = addrFlag(cmd, n)
		}
	}
	if f.Changed("subject") {
		m["subject"], _ = f.GetString("subject")
	}
	md, html := f.Changed("body-file"), f.Changed("html-file")
	if md && html {
		return usageError{errors.New("use either --body-file (Markdown) or --html-file (HTML)")}
	}
	for _, x := range []struct{ flag, field string }{{"body-file", "body_markdown"}, {"html-file", "body_html"}} {
		if f.Changed(x.flag) {
			p, _ := f.GetString(x.flag)
			text, err := readInputFile(a, x.flag, p)
			if err != nil {
				return err
			}
			m[x.field] = text
		}
	}
	if f.Changed("attach") {
		m["attachments"] = attachFlag(cmd)
	}
	return nil
}

// draftCreateInput baut die Eingabe von drafts.create für draft new,
// reply und forward.
func draftCreateInput(verb string) func(*cobra.Command, []string, *app) (json.RawMessage, secrets.Secret, error) {
	return func(cmd *cobra.Command, args []string, a *app) (json.RawMessage, secrets.Secret, error) {
		f := cmd.Flags()
		m := map[string]any{"kind": verb}
		if v := accountFlag(cmd); v != "" {
			m["account"] = v
		}
		if verb != "new" {
			if n, err := strconv.ParseInt(args[0], 10, 64); err == nil {
				m["in_reply_to"] = n
			} else {
				m["in_reply_to_message_id"] = args[0]
			}
		}
		if all, _ := f.GetBool("all"); verb == "reply" && all {
			m["kind"] = "reply_all"
		}
		if v, _ := f.GetString("identity"); v != "" {
			m["identity"] = v
		}
		if err := draftContent(cmd, a, m); err != nil {
			return nil, "", err
		}
		if no, _ := f.GetBool("no-signature"); no {
			m["signature"] = false
		}
		if no, _ := f.GetBool("no-quote"); no {
			m["quote"] = false
		}
		if no, _ := f.GetBool("no-attachments"); no {
			m["include_attachments"] = false
		}
		if no, _ := f.GetBool("no-derive-recipients"); no {
			m["derive_recipients"] = false
		}
		holdUntilInput(cmd, m)
		return marshalInput(m)
	}
}

func draftEditInput(cmd *cobra.Command, args []string, a *app) (json.RawMessage, secrets.Secret, error) {
	id, err := positiveID(args[0], "draft id")
	if err != nil {
		return nil, "", err
	}
	f := cmd.Flags()
	m := map[string]any{"draft_id": id}
	if err := draftContent(cmd, a, m); err != nil {
		return nil, "", err
	}
	if no, _ := f.GetBool("no-attachments"); no {
		if f.Changed("attach") {
			return nil, "", usageError{errors.New("use either --attach or --no-attachments")}
		}
		m["attachments"] = []any{}
	}
	for _, n := range []string{"quote", "signature"} {
		no, _ := f.GetBool("no-" + n)
		switch {
		case no && f.Changed(n):
			return nil, "", usageError{fmt.Errorf("use either --%s or --no-%s", n, n)}
		case no:
			m[n] = false
		case f.Changed(n):
			m[n], _ = f.GetBool(n)
		}
	}
	holdUntilInput(cmd, m)
	if len(m) == 1 {
		return nil, "", usageError{errors.New("nothing to change; see draft edit --help")}
	}
	return marshalInput(m)
}

// --- draft show --------------------------------------------------------------------

func draftShowFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("eml", false, "print the message as RFC 5322 text (.eml) instead, byte for byte the copy in the Drafts folder")
	cmd.Flags().Int("max-chars", 0, "cut the own text and the quote after this many characters each (0 = no limit)")
}

func draftShowInput(cmd *cobra.Command, args []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	id, err := positiveID(args[0], "draft id")
	if err != nil {
		return nil, "", err
	}
	m := map[string]any{"draft_id": id}
	if v := accountFlag(cmd); v != "" {
		m["account"] = v
	}
	if err := setMaxChars(cmd, m, "max_chars", "max-chars"); err != nil {
		return nil, "", err
	}
	if eml, _ := cmd.Flags().GetBool("eml"); eml {
		m["eml"] = true
	}
	return marshalInput(m)
}

// draftShowNotes: Bei --eml gehört stdout allein der Nachricht (umleitbar in
// eine .eml-Datei); was sie ist und alle Warnungen des Entwurfs (Anhangtyp,
// Entscheid 39; ältere Kopien, Entscheid 43) stehen auf stderr
// (Gegenprüfung S2.6–S2.8, K8).
func draftShowNotes(out any) []string {
	o, ok := out.(ops.DraftDetail)
	if !ok || o.EML == "" {
		return nil
	}
	var notes []string
	if o.EMLNote != "" {
		notes = append(notes, "eml: "+o.EMLNote)
	}
	for _, w := range o.Warnings {
		if w != "" && !slices.Contains(notes, w) {
			notes = append(notes, w)
		}
	}
	return notes
}

func draftIDArg(_ *cobra.Command, args []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	id, err := positiveID(args[0], "draft id")
	if err != nil {
		return nil, "", err
	}
	return marshalInput(map[string]any{"draft_id": id})
}

func approvalIDArg(_ *cobra.Command, args []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	id, err := positiveID(args[0], "approval id")
	if err != nil {
		return nil, "", err
	}
	return marshalInput(map[string]any{"approval_id": id})
}

func identityIDArg(_ *cobra.Command, args []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	id, err := positiveID(args[0], "identity id")
	if err != nil {
		return nil, "", err
	}
	return marshalInput(map[string]any{"id": id})
}

// --- draft list, reject ------------------------------------------------------------

func draftListFlags(cmd *cobra.Command) {
	cmd.Flags().StringArray("status", nil, "only drafts in this status (draft, pending_approval, ready, sent_by_human, abandoned); repeat for more")
	cmd.Flags().Int("limit", 0, "at most this many drafts (default 100, at most 500)")
}

func draftListInput(cmd *cobra.Command, _ []string, _ *app) (json.RawMessage, secrets.Secret, error) {
	m := map[string]any{}
	if v := accountFlag(cmd); v != "" {
		m["account"] = v
	}
	if cmd.Flags().Changed("status") {
		var st []string
		v, _ := cmd.Flags().GetStringArray("status")
		for _, s := range v {
			for _, p := range strings.Split(s, ",") {
				if p = strings.TrimSpace(p); p != "" {
					st = append(st, p)
				}
			}
		}
		m["status"] = st
	}
	if cmd.Flags().Changed("limit") {
		m["limit"], _ = cmd.Flags().GetInt("limit")
	}
	return marshalInput(m)
}

func rejectFlags(cmd *cobra.Command) {
	cmd.Flags().String("reason", "", "why; kept with the approval (not in the audit log)")
}

func rejectInput(cmd *cobra.Command, args []string, a *app) (json.RawMessage, secrets.Secret, error) {
	id, err := positiveID(args[0], "approval id")
	if err != nil {
		return nil, "", err
	}
	m := map[string]any{"approval_id": id}
	if cmd.Flags().Changed("reason") {
		m["reason"], _ = cmd.Flags().GetString("reason")
	}
	return marshalInput(m)
}

// --- identity add ------------------------------------------------------------------

func identityAddFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("email", "", "sender address")
	f.String("name", "", "sender name")
	f.String("reply-to", "", "reply-to address (optional)")
	f.String("signature-file", "", "signature as plain text from this file")
	f.String("signature-html-file", "", "signature as HTML from this file (cleaned like every draft)")
	f.String("style-file", "", "file with notes on tone and style for agents")
	f.String("reply-prefix", "", "subject prefix of replies (default \"Re: \")")
	f.String("forward-prefix", "", "subject prefix of forwards (default \"Fwd: \")")
	f.Bool("default", false, "make it the default identity of the account")
	_ = cmd.MarkFlagRequired("email")
}

func identityAddInput(cmd *cobra.Command, _ []string, a *app) (json.RawMessage, secrets.Secret, error) {
	f := cmd.Flags()
	m := map[string]any{}
	if v := accountFlag(cmd); v != "" {
		m["account"] = v
	}
	for _, x := range []struct{ flag, field string }{{"email", "email"}, {"name", "name"}, {"reply-to", "reply_to"},
		{"style-file", "style_file"}, {"reply-prefix", "reply_prefix"}, {"forward-prefix", "forward_prefix"}} {
		if f.Changed(x.flag) {
			m[x.field], _ = f.GetString(x.flag)
		}
	}
	for _, x := range []struct{ flag, field string }{{"signature-file", "signature_text"}, {"signature-html-file", "signature_html"}} {
		if f.Changed(x.flag) {
			p, _ := f.GetString(x.flag)
			text, err := readInputFile(a, x.flag, p)
			if err != nil {
				return nil, "", err
			}
			m[x.field] = strings.TrimRight(text, "\r\n")
		}
	}
	if def, _ := f.GetBool("default"); def {
		m["default"] = true
	}
	return marshalInput(m)
}

// --- Ausgaben ohne --json ------------------------------------------------------------

func addrLine(l []string) string {
	if len(l) == 0 {
		return "-"
	}
	return termLine(strings.Join(l, ", "))
}

func renderDraftWrite(w io.Writer, out any) error {
	o, ok := out.(ops.DraftsWriteOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	kind := strings.ReplaceAll(o.Kind, "_", " ")
	switch {
	case o.DryRun && o.PreviousStatus == "":
		fmt.Fprintf(w, "dry run: would create a draft (%s) in account %s, status draft; nothing saved\n", kind, o.Account)
	case o.DryRun && o.Changed:
		fmt.Fprintf(w, "dry run: would change draft %d (status %s -> %s); nothing saved\n", o.DraftID, o.PreviousStatus, o.Status)
	case o.DryRun:
		fmt.Fprintf(w, "dry run: draft %d would not change (status %s)\n", o.DraftID, o.Status)
	case o.PreviousStatus == "":
		fmt.Fprintf(w, "draft %d created (status %s, remote %s)\n", o.DraftID, o.Status, o.Remote)
	case o.Changed:
		fmt.Fprintf(w, "draft %d changed (status %s -> %s, remote %s)\n", o.DraftID, o.PreviousStatus, o.Status, o.Remote)
	default:
		fmt.Fprintf(w, "draft %d unchanged (status %s)\n", o.DraftID, o.Status)
	}
	if o.ApprovalSuperseded > 0 {
		fmt.Fprintf(w, "approval %d superseded: the draft changed, submit it again with: draft request %d\n", o.ApprovalSuperseded, o.DraftID)
	}
	if o.MessageID != "" {
		fmt.Fprintf(w, "message-id:  <%s>\n", termLine(o.MessageID))
	}
	p := o.Preview
	fmt.Fprintf(w, "from:        %s\nto:          %s\n", termLine(p.From), addrLine(p.To))
	if len(p.Cc) > 0 {
		fmt.Fprintf(w, "cc:          %s\n", addrLine(p.Cc))
	}
	if len(p.Bcc) > 0 {
		fmt.Fprintf(w, "bcc:         %s\n", addrLine(p.Bcc))
	}
	fmt.Fprintf(w, "subject:     %s\n", termLine(p.Subject))
	if p.InReplyTo != "" {
		fmt.Fprintf(w, "in-reply-to: %s\n", termLine(p.InReplyTo))
	}
	text := termText(p.Text)
	if p.TextTruncated {
		text += " […]"
	}
	// Zitat bzw. Weiterleitung (S2.8: in der Untrusted-Hülle original)
	// stehen wie in der Nachricht hinter dem eigenen Text.
	if q := o.Original; q != nil && q.Text != "" {
		qt := termText(q.Text)
		if q.Truncated {
			qt += " […]"
		}
		text = strings.TrimRight(text, "\r\n") + "\n\n" + qt
	}
	fmt.Fprintf(w, "\n%s\n\n", strings.Trim(text, "\r\n"))
	renderDraftAttachments(w, o.Attachments)
	for _, s := range o.Warnings {
		fmt.Fprintf(w, "warning: %s\n", termLine(s))
	}
	for _, s := range o.Notes {
		fmt.Fprintf(w, "note: %s\n", termLine(s))
	}
	if o.RemoteNote != "" {
		fmt.Fprintf(w, "remote: %s\n", o.RemoteNote)
	}
	_, err := fmt.Fprintf(w, "nothing is sent: a human sends the draft in the mail client\n")
	return err
}

func renderDraftAttachments(w io.Writer, atts []ops.DraftAttachmentOutput) {
	if len(atts) == 0 {
		return
	}
	fmt.Fprintln(w, "attachments:")
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	for _, a := range atts {
		fmt.Fprintf(tw, "  %s\t%s\t%d bytes\n", termLine(a.Filename), a.ContentType, a.Size)
	}
	_ = tw.Flush()
}

func renderDraftShow(w io.Writer, out any) error {
	o, ok := out.(ops.DraftDetail)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	if o.EML != "" {
		// --eml: genau die Bytes der Nachricht (CRLF), nichts davor oder danach.
		_, err := io.WriteString(w, o.EML)
		return err
	}
	fmt.Fprintf(w, "draft %d (%s) in account %s, status %s\n", o.DraftID, strings.ReplaceAll(o.Kind, "_", " "), o.Account, o.Status)
	if o.ApprovalID > 0 {
		fmt.Fprintf(w, "approval:    %d (%s", o.ApprovalID, orDash(o.ApprovalStatus))
		if o.ApprovalExpiresAt != "" {
			fmt.Fprintf(w, ", until %s", o.ApprovalExpiresAt)
		}
		fmt.Fprintln(w, ")")
	}
	if o.HookResult != "" {
		fmt.Fprintf(w, "hook:        %s\n", o.HookResult)
	}
	fmt.Fprintf(w, "remote:      %s", o.Remote)
	if o.RemoteNote != "" {
		fmt.Fprintf(w, " (%s)", o.RemoteNote)
	}
	if o.ScheduledMessageID > 0 {
		// A10 Teil 2: geplant, nicht gesendet.
		fmt.Fprintf(w, "\nscheduled:   %s (message %d; not sent yet)", o.ScheduledFor, o.ScheduledMessageID)
	}
	if o.HoldUntil != "" {
		// A13 Teil 1 (e): gehalten, noch nicht im Entwürfe-Ordner.
		fmt.Fprintf(w, "\nheld until:  %s (set by %s; put into the Drafts folder then, nothing is sent)", o.HoldUntil, o.HoldBy)
	}
	if o.EditedMessageID > 0 {
		// A12 Teil 1 (c): im Mailprogramm als neue Nachricht weiterbearbeitet.
		fmt.Fprintf(w, "\nedited:      message %d (changed in the mail client; %s show %d)", o.EditedMessageID, brand.Name, o.EditedMessageID)
	}
	// Kopien im Entwürfe-Ordner (S2.5): die aktuelle und frühere (die
	// bleiben, kein Löschen im MVP).
	if o.RemoteUID > 0 || len(o.RemotePreviousUIDs) > 0 {
		fmt.Fprintf(w, "\ncopies:      uid %d", o.RemoteUID)
		for _, u := range o.RemotePreviousUIDs {
			fmt.Fprintf(w, ", earlier uid %d", u)
		}
		if o.PushedDate != "" {
			fmt.Fprintf(w, " (date of the copy: %s)", termLine(o.PushedDate))
		}
	}
	if o.PushNoteText != "" {
		fmt.Fprintf(w, "\npush:        %s", o.PushNoteText)
	}
	fmt.Fprintf(w, "\nmessage-id:  <%s>\nfrom:        %s\nto:          %s\n", termLine(o.MessageID), termLine(o.From), addrLine(o.To))
	if len(o.Cc) > 0 {
		fmt.Fprintf(w, "cc:          %s\n", addrLine(o.Cc))
	}
	if len(o.Bcc) > 0 {
		fmt.Fprintf(w, "bcc:         %s\n", addrLine(o.Bcc))
	}
	fmt.Fprintf(w, "subject:     %s\n", termLine(o.Subject))
	if o.InReplyTo != "" {
		fmt.Fprintf(w, "in-reply-to: %s\nreferences:  %s\n", termLine(o.InReplyTo), termLine(o.References))
	}
	fmt.Fprintf(w, "created:     %s by %s, changed %s\n", o.CreatedAt, termLine(o.CreatedBy), o.UpdatedAt)
	switch o.ClosedReason {
	case drafts.ReasonReplaced:
		// A06 Teil 4: vom System geschlossen, der Text ging nicht hinaus.
		fmt.Fprintf(w, "closed:      %s, abandoned: replaced by an own reply in the thread (message %d); this text was not sent\n",
			o.ClosedAt, o.ReplacedByMessageID)
	case drafts.ReasonCopyGone:
		// A07 Teil 4: Auffangregel; der Versand wurde nicht erkannt.
		fmt.Fprintf(w, "closed:      %s, abandoned: copy gone from the Drafts folder since %s (copy_gone); "+
			"no sent message was detected, it may or may not have been sent\n", o.ClosedAt, o.CopyMissingSince)
	case drafts.ReasonCopyTrashed:
		// A14 Teil 2 (b): der Mensch hat die Kopie in den Papierkorb gelegt.
		fmt.Fprintf(w, "closed:      %s, abandoned: the copy in the Drafts folder was moved to the trash in the mail client "+
			"(copy_trashed); no sent message was detected\n", o.ClosedAt)
	case "":
		if o.Status != string(drafts.StatusSentByHuman) {
			break
		}
		// A14 Teil 2 (a): Erkennungsweg, soweit das Audit ihn kennt.
		how := ""
		switch o.SentDetectedBy {
		case "":
		case ops.SentByMarkSent:
			how = " (marked by the human)"
		default:
			how = " (detected by " + o.SentDetectedBy + ")"
		}
		switch {
		case o.ClosedNote != "":
			// A09 Teil 1: Weg über den Verlauf mit ergänzten Empfängern.
			fmt.Fprintf(w, "closed:      %s, sent%s: %s\n", o.ClosedAt, how, termLine(o.ClosedNote))
		case how != "":
			fmt.Fprintf(w, "closed:      %s, sent%s\n", o.ClosedAt, how)
		}
	case drafts.ReasonDiscarded:
		// A11 Teil 2: vom Schlüssel verworfen, der ihn geschrieben hat.
		fmt.Fprintf(w, "closed:      %s, abandoned: %s\n", o.ClosedAt, termLine(o.ClosedNote))
	case drafts.ReasonSupersededByDraft:
		// A07 Teil 5: durch einen eigenen, neueren Entwurf ersetzt.
		if strings.HasPrefix(o.ClosedNote, "copy ") {
			// A09 Teil 2 (b), seit A11 nach der letzten Aktion je Kopie:
			// Die Kopie ist nicht verschoben (oder nicht mehr gefunden).
			fmt.Fprintf(w, "closed:      %s, abandoned: superseded by draft %d; %s\n", o.ClosedAt, o.SupersededByDraftID, termLine(o.ClosedNote))
			break
		}
		fmt.Fprintf(w, "closed:      %s, abandoned: superseded by draft %d; its unchanged copy is queued for the trash "+
			"(check with: %s action show %d)\n", o.ClosedAt, o.SupersededByDraftID, brand.Name, o.SupersedeActionID)
	}
	body := strings.TrimRight(termText(o.BodyText), "\r\n")
	if q := o.Original; q != nil && q.Text != "" {
		body = strings.TrimLeft(body+"\n\n"+strings.TrimRight(termText(q.Text), "\r\n"), "\r\n")
	}
	fmt.Fprintf(w, "\n%s\n\n", body)
	if o.BodyTextTruncated || (o.Original != nil && o.Original.Truncated) {
		fmt.Fprintln(w, "[cut after --max-chars]")
	}
	renderDraftAttachments(w, o.Attachments)
	for _, s := range o.Warnings {
		fmt.Fprintf(w, "warning: %s\n", termLine(s))
	}
	_, err := fmt.Fprintf(w, "preview hash: %s\n", o.PreviewHash)
	return err
}

func renderDraftList(w io.Writer, out any) error {
	o, ok := out.(ops.DraftsListOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	if len(o.Drafts) == 0 {
		_, err := fmt.Fprintln(w, "No drafts.")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tACCOUNT\tKIND\tSTATUS\tAPPROVAL\tREMOTE\tTO\tATT\tCHANGED\tSUBJECT")
	for _, d := range o.Drafts {
		ap := "-"
		if d.ApprovalID > 0 {
			ap = strconv.FormatInt(d.ApprovalID, 10)
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t%s\t%s\n", d.DraftID, d.Account, d.Kind, d.Status, ap, d.Remote, d.Recipients,
			d.Attachments, d.UpdatedAt, termLine(d.Subject))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	// A10 Teil 2: geplante Entwürfe, je Entwurf eine Zeile.
	for _, d := range o.Drafts {
		if d.ScheduledFor != "" {
			fmt.Fprintf(w, "draft %d: scheduled in the mail client for %s; not sent yet\n", d.DraftID, d.ScheduledFor)
		}
		if d.HoldUntil != "" {
			fmt.Fprintf(w, "draft %d: held until %s; not in the Drafts folder yet (nothing is sent)\n", d.DraftID, d.HoldUntil)
		}
	}
	// Entscheid 43: ältere Kopien im Entwürfe-Ordner, je Entwurf eine Zeile.
	for _, d := range o.Drafts {
		if d.OlderCopies > 0 {
			if _, err := fmt.Fprintf(w, "warning: draft %d: %s\n", d.DraftID, ops.OlderCopiesWarning(d.DraftID, d.OlderCopies)); err != nil {
				return err
			}
		}
	}
	return nil
}

func renderDraftRequest(w io.Writer, out any) error {
	o, ok := out.(ops.DraftsRequestOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	prefix := ""
	if o.DryRun {
		prefix = "dry run: "
	}
	fmt.Fprintf(w, "%shook: %s\n", prefix, o.Hook)
	if o.HookOutput != nil && o.HookOutput.Text != "" {
		fmt.Fprintf(w, "%s\n", strings.TrimRight(termText(o.HookOutput.Text), "\r\n"))
		if o.HookOutput.Truncated {
			fmt.Fprintln(w, "(hook output cut after the first 4 KB)")
		}
	}
	switch {
	case o.Status == "pending_approval" && o.DryRun:
		_, err := fmt.Fprintf(w, "dry run: draft %d could be submitted (status %s -> pending_approval); nothing saved\n", o.DraftID, o.PreviousStatus)
		return err
	case o.Status == "pending_approval":
		_, err := fmt.Fprintf(w, "draft %d: status pending_approval, approval %d (until %s); a human approves with: approve %d\n",
			o.DraftID, o.ApprovalID, o.ExpiresAt, o.ApprovalID)
		return err
	}
	_, err := fmt.Fprintf(w, "%sdraft %d: status stays %s; fix the draft and request again\n", prefix, o.DraftID, o.Status)
	return err
}

func renderDraftClose(w io.Writer, out any) error {
	o, ok := out.(ops.DraftsCloseOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	msg := fmt.Sprintf("draft %d: %s (was %s)", o.DraftID, o.Status, o.PreviousStatus)
	if o.DryRun {
		msg = fmt.Sprintf("dry run: draft %d would be %s (now %s)", o.DraftID, o.Status, o.PreviousStatus)
	}
	if o.ApprovalSuperseded > 0 {
		msg += fmt.Sprintf("; approval %d superseded", o.ApprovalSuperseded)
	}
	_, err := fmt.Fprintln(w, msg)
	return err
}

func renderDecide(w io.Writer, out any) error {
	o, ok := out.(ops.DraftsDecideOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	if o.DryRun {
		_, err := fmt.Fprintf(w, "dry run: approval %d could be decided; draft %d would be %s (now %s)\n", o.ApprovalID, o.DraftID, o.Status, o.PreviousStatus)
		return err
	}
	msg := fmt.Sprintf("approval %d %s by %s: draft %d is %s", o.ApprovalID, o.Decision, termLine(o.DecidedBy), o.DraftID, o.Status)
	if o.Status == "ready" {
		msg += fmt.Sprintf(" (valid until %s); send it in your mail client, postkauz never sends", o.ExpiresAt)
	}
	_, err := fmt.Fprintln(w, msg)
	return err
}

func renderApproval(w io.Writer, out any) error {
	o, ok := out.(ops.ApprovalOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	fmt.Fprintf(w, "approval %d: %s (draft %d, status %s)\n%s\nrequested by %s at %s", o.ApprovalID, o.Status, o.DraftID, o.DraftStatus,
		termLine(o.Description), termLine(o.RequestedBy), o.RequestedAt)
	if o.ExpiresAt != "" {
		fmt.Fprintf(w, ", valid until %s", o.ExpiresAt)
	}
	fmt.Fprintln(w)
	if o.DecidedBy != "" {
		fmt.Fprintf(w, "decided by %s at %s\n", termLine(o.DecidedBy), o.DecidedAt)
	}
	if o.Reason != "" {
		fmt.Fprintf(w, "reason: %s\n", termLine(o.Reason))
	}
	return nil
}

func renderIdentityResult(w io.Writer, out any) error {
	o, ok := out.(ops.IdentityResultOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	i := o.Identity
	who := termLine(i.Email)
	if i.Name != "" {
		who = termLine(i.Name) + " <" + who + ">"
	}
	def := ""
	if i.Default {
		def = ", default"
	}
	prefix := "identity"
	if o.DryRun {
		prefix = "dry run: identity"
	}
	_, err := fmt.Fprintf(w, "%s %d of account %s: %s (signature %s%s)\n", prefix, i.ID, i.Account, who, i.Signature, def)
	return err
}

func renderIdentities(w io.Writer, out any) error {
	o, ok := out.(ops.IdentitiesListOutput)
	if !ok {
		return fmt.Errorf("cli: unexpected output type %T", out)
	}
	if len(o.Identities) == 0 {
		_, err := fmt.Fprintln(w, "No identities; drafts use the account address. Add one with: identity add --email <address> --name <name>")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tACCOUNT\tDEFAULT\tNAME\tEMAIL\tREPLY-TO\tSIGNATURE\tPREFIXES")
	for _, i := range o.Identities {
		def := "-"
		if i.Default {
			def = "yes"
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\t%s\t%q %q\n", i.ID, i.Account, def, orDash(termLine(i.Name)), termLine(i.Email),
			orDash(termLine(i.ReplyTo)), i.Signature, i.ReplyPrefix, i.ForwardPrefix)
	}
	return tw.Flush()
}
