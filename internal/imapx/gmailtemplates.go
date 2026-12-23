package imapx

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/KNUFFIXX/postkauz/internal/secrets"
)

// Diese Datei ist die einzige, die rohe IMAP-Kommandos schreibt (ADR-011,
// make guard). go-imap kann X-GM-RAW nicht senden; die Abfrage der
// Gmail-Vorlagen spricht deshalb selbst, auf einer eigenen kurzen
// Verbindung, nur lesend und nur mit den fünf Kommandos CAPABILITY,
// AUTHENTICATE PLAIN, EXAMINE, UID SEARCH X-GM-RAW "label:^cr" und LOGOUT.
//
// Vom Server ausgewertet werden nur CAPABILITY, „+", [UIDVALIDITY n],
// * SEARCH und die markierten Abschlüsse; alle Größen und Zeiten sind
// begrenzt. Fehler nennen nur einen festen Grund, nie Bytes des Servers.

// Gründe, aus denen die Abfrage ohne Anmeldung unterbleibt (Vorsilbe
// store.TemplateSkipPrefix).
const (
	TemplateSkipNoTLS       = "skipped_no_implicit_tls"
	TemplateSkipNoExtension = "skipped_no_gmail_extension"
	TemplateSkipNoAuthPlain = "skipped_no_auth_plain"
)

// Gründe, aus denen die Abfrage scheitert.
const (
	TemplateErrConnection = "connection"
	TemplateErrTimeout    = "timeout"
	TemplateErrAuth       = "auth"
	TemplateErrRejected   = "rejected"
	TemplateErrProtocol   = "protocol"
	TemplateErrLimit      = "limit"
	TemplateErrInput      = "invalid_input"
)

// TemplateError ist ein Fehler oder eine Auslassung der Vorlagen-Abfrage.
// Er trägt nur den festen Grund, keinen Text des Servers und keine Ursache.
type TemplateError struct{ Reason string }

func (e *TemplateError) Error() string { return "gmail template query: " + e.Reason }

func templateErr(reason string) error { return &TemplateError{Reason: reason} }

// GmailTemplates ist das Ergebnis der Abfrage: UIDs gelten nur zusammen mit
// UIDValidity.
type GmailTemplates struct {
	UIDValidity uint32
	UIDs        []uint32
}

// templateLimits sind die Grenzen der Abfrage; Tests setzen kleinere.
type templateLimits struct {
	line    int           // längste Zeile samt Zeilenende
	reply   int           // Summe aller Zeilen je Kommando
	uids    int           // Zahl der Treffer
	silence time.Duration // längstes Schweigen der Verbindung
	total   time.Duration // ganze Abfrage samt Verbindungsaufbau
	logout  time.Duration // Abmeldung; ihr Ausgang zählt nicht
}

var defaultTemplateLimits = templateLimits{
	line: 64 << 10, reply: 1 << 20, uids: 1000,
	silence: 30 * time.Second, total: 2 * time.Minute, logout: 5 * time.Second,
}

// QueryGmailTemplates fragt auf einer eigenen Verbindung nach den UIDs der
// Gmail-Vorlagen im Ordner mailbox („Alle Nachrichten", Name in UTF-8).
// Nur implizites TLS und AUTH=PLAIN. Fehler sind *TemplateError oder, wenn
// der Aufrufer abbricht, ctx.Err().
func QueryGmailTemplates(ctx context.Context, cfg Config, user string, pw secrets.Secret, mailbox string) (GmailTemplates, error) {
	return queryGmailTemplates(ctx, cfg, user, pw, mailbox, defaultTemplateLimits)
}

func queryGmailTemplates(ctx context.Context, cfg Config, user string, pw secrets.Secret, mailbox string, lim templateLimits) (GmailTemplates, error) {
	var none GmailTemplates
	if cfg.TLS != TLSImplicit {
		return none, templateErr(TemplateSkipNoTLS)
	}
	box, err := quotedMailbox(mailbox)
	if err != nil {
		return none, err
	}
	if user == "" || pw.IsZero() || strings.ContainsRune(user, 0) || strings.ContainsRune(pw.Reveal(), 0) {
		return none, templateErr(TemplateErrInput)
	}
	qctx, cancel := context.WithTimeout(ctx, lim.total)
	defer cancel()
	conn, _, err := openConn(qctx, cfg)
	if err != nil {
		return none, templateCause(ctx, qctx, err)
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(qctx, func() { _ = conn.Close() })
	defer stop()

	q := &templateQuery{conn: conn, lim: lim, silence: lim.silence}
	q.r = bufio.NewReaderSize(q, lim.line)
	res, err := q.run(user, pw, box)
	if err != nil {
		return none, templateCause(ctx, qctx, err)
	}
	return res, nil
}

// templateCause übersetzt einen Fehler in einen festen Grund. Bricht der
// Aufrufer ab, zählt nur das.
func templateCause(ctx, qctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var te *TemplateError
	if errors.As(err, &te) {
		return te
	}
	var ne net.Error
	if qctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
		return templateErr(TemplateErrTimeout)
	}
	return templateErr(TemplateErrConnection)
}

// templateQuery ist eine laufende Abfrage.
type templateQuery struct {
	conn    net.Conn
	r       *bufio.Reader
	lim     templateLimits
	silence time.Duration
	tag     int
	replied int // gelesene Bytes seit dem letzten Kommando
}

// Read stellt vor jedem Lesen die Schweigefrist neu.
func (q *templateQuery) Read(p []byte) (int, error) {
	if err := q.conn.SetDeadline(time.Now().Add(q.silence)); err != nil {
		return 0, err
	}
	return q.conn.Read(p)
}

// send schreibt eine Zeile und ist die einzige Stelle, die schreibt.
func (q *templateQuery) send(line []byte) error {
	if err := q.conn.SetDeadline(time.Now().Add(q.silence)); err != nil {
		return err
	}
	_, err := q.conn.Write(append(line, '\r', '\n'))
	return err
}

func (q *templateQuery) run(user string, pw secrets.Secret, box []byte) (GmailTemplates, error) {
	var res GmailTemplates
	greeting, err := q.line()
	if err != nil {
		return res, err
	}
	if kind, _ := untagged(greeting); kind != "OK" {
		return res, templateErr(TemplateErrProtocol)
	}

	caps := map[string]bool{}
	if err := q.command("CAPABILITY", nil, nil, func(kind, rest string) error {
		if kind == "CAPABILITY" {
			for f := range strings.FieldsSeq(rest) {
				caps[strings.ToUpper(f)] = true
			}
		}
		return nil
	}); err != nil {
		return res, err
	}
	reason := ""
	switch {
	case !caps["X-GM-EXT-1"]:
		reason = TemplateSkipNoExtension
	case !caps["AUTH=PLAIN"]:
		reason = TemplateSkipNoAuthPlain
	}
	if reason != "" {
		q.logout()
		return res, templateErr(reason)
	}

	if err := q.authenticate(user, pw, caps["SASL-IR"]); err != nil {
		return res, err
	}

	if err := q.command("EXAMINE", box, nil, func(kind, rest string) error {
		if kind != "OK" {
			return nil
		}
		v, ok, err := uidValidityCode(rest)
		if ok {
			res.UIDValidity = v
		}
		return err
	}); err != nil {
		return res, err
	}
	if res.UIDValidity == 0 {
		return res, templateErr(TemplateErrProtocol)
	}

	seen := map[uint32]bool{}
	if err := q.command(`UID SEARCH X-GM-RAW "label:^cr"`, nil, nil, func(kind, rest string) error {
		if kind != "SEARCH" {
			return nil
		}
		for f := range strings.FieldsSeq(rest) {
			n, err := strconv.ParseUint(f, 10, 32)
			if err != nil || n == 0 {
				return templateErr(TemplateErrProtocol)
			}
			if seen[uint32(n)] {
				continue
			}
			if len(res.UIDs) >= q.lim.uids {
				return templateErr(TemplateErrLimit)
			}
			seen[uint32(n)] = true
			res.UIDs = append(res.UIDs, uint32(n))
		}
		return nil
	}); err != nil {
		return res, err
	}
	q.logout()
	return res, nil
}

// authenticate meldet mit AUTHENTICATE PLAIN an. Das Passwort verlässt
// secrets.Secret erst hier; die Puffer werden danach überschrieben.
func (q *templateQuery) authenticate(user string, pw secrets.Secret, initial bool) error {
	plain := []byte("\x00" + user + "\x00" + pw.Reveal())
	n := base64.StdEncoding.EncodedLen(len(plain))
	enc := make([]byte, n, n+2) // Platz für das Zeilenende, sonst kopiert send
	base64.StdEncoding.Encode(enc, plain)
	clear(plain)
	defer clear(enc)
	var arg, cont []byte
	if initial {
		arg = enc
	} else {
		cont = enc
	}
	err := q.command("AUTHENTICATE PLAIN", arg, cont, nil)
	var te *TemplateError
	if errors.As(err, &te) && te.Reason == TemplateErrRejected {
		return templateErr(TemplateErrAuth)
	}
	return err
}

// logout meldet ab; der Ausgang zählt nicht.
func (q *templateQuery) logout() {
	t := time.AfterFunc(q.lim.logout, func() { _ = q.conn.Close() })
	defer t.Stop()
	_ = q.command("LOGOUT", nil, nil, nil)
}

// command schickt ein Kommando und liest bis zu seinem Abschluss. verb steht
// an jeder Aufrufstelle als feste Zeichenkette (make guard); arg folgt nach
// einem Leerzeichen. cont ist die Antwort auf genau ein „+"; ohne cont ist
// ein „+" ein Fehler. on bekommt jede unmarkierte Antwort.
func (q *templateQuery) command(verb string, arg, cont []byte, on func(kind, rest string) error) error {
	q.tag++
	q.replied = 0
	tag := "T" + strconv.Itoa(q.tag)
	line := make([]byte, 0, len(tag)+len(verb)+len(arg)+4)
	line = append(line, tag+" "+verb...)
	if len(arg) > 0 {
		line = append(append(line, ' '), arg...)
	}
	err := q.send(line)
	clear(line)
	if err != nil {
		return err
	}
	for {
		l, err := q.line()
		if err != nil {
			return err
		}
		if kind, rest := untagged(l); kind != "" {
			if on != nil {
				if err := on(kind, rest); err != nil {
					return err
				}
			}
			continue
		}
		if l == "+" || strings.HasPrefix(l, "+ ") {
			if cont == nil {
				return templateErr(TemplateErrProtocol)
			}
			if err := q.send(cont); err != nil {
				return err
			}
			cont = nil
			continue
		}
		rest, ok := strings.CutPrefix(l, tag+" ")
		if !ok {
			return templateErr(TemplateErrProtocol)
		}
		status, _, _ := strings.Cut(rest, " ")
		switch strings.ToUpper(status) {
		case "OK":
			return nil
		case "NO", "BAD":
			return templateErr(TemplateErrRejected)
		}
		return templateErr(TemplateErrProtocol)
	}
}

// literalRe trifft die Ankündigung eines Literals am Zeilenende.
var literalRe = regexp.MustCompile(`\{[0-9]+\+?\}$`)

// line liest eine Zeile ohne Zeilenende. Zu lange Zeilen, zu lange Antworten
// und Literale sind Fehler.
func (q *templateQuery) line() (string, error) {
	b, err := q.r.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		return "", templateErr(TemplateErrLimit)
	}
	if err != nil {
		return "", err
	}
	q.replied += len(b)
	if q.replied > q.lim.reply {
		return "", templateErr(TemplateErrLimit)
	}
	b = bytes.TrimSuffix(bytes.TrimSuffix(b, []byte("\n")), []byte("\r"))
	if literalRe.Match(b) {
		return "", templateErr(TemplateErrProtocol)
	}
	return string(b), nil
}

// untagged zerlegt eine unmarkierte Antwort („* SEARCH 1 2") in Art (groß)
// und Rest; kind ist leer, wenn es keine ist.
func untagged(l string) (kind, rest string) {
	l, ok := strings.CutPrefix(l, "* ")
	if !ok {
		return "", ""
	}
	kind, rest, _ = strings.Cut(l, " ")
	return strings.ToUpper(kind), rest
}

var uidValidityRe = regexp.MustCompile(`^\[(?i:UIDVALIDITY) ([0-9]+)\]`)

func uidValidityCode(rest string) (v uint32, ok bool, err error) {
	m := uidValidityRe.FindStringSubmatch(rest)
	if m == nil {
		return 0, false, nil
	}
	n, err := strconv.ParseUint(m[1], 10, 32)
	if err != nil {
		return 0, false, templateErr(TemplateErrProtocol)
	}
	return uint32(n), true, nil
}

// quotedMailbox kodiert einen Ordnernamen als quoted string in modified
// UTF-7 (RFC 3501, 5.1.3). Namen mit CR, LF, NUL oder ungültigem UTF-8 sind
// ein Fehler, weil sie das Kommando aufbrechen könnten.
func quotedMailbox(name string) ([]byte, error) {
	if name == "" || !utf8.ValidString(name) || strings.ContainsAny(name, "\r\n\x00") {
		return nil, templateErr(TemplateErrInput)
	}
	out := []byte{'"'}
	for _, c := range []byte(encodeMUTF7(name)) {
		if c == '"' || c == '\\' {
			out = append(out, '\\')
		}
		out = append(out, c)
	}
	return append(out, '"'), nil
}

var mutf7 = base64.NewEncoding("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+,").WithPadding(base64.NoPadding)

func encodeMUTF7(s string) string {
	var out strings.Builder
	var run []rune
	flush := func() {
		if len(run) == 0 {
			return
		}
		var raw []byte
		for _, u := range utf16.Encode(run) {
			raw = binary.BigEndian.AppendUint16(raw, u)
		}
		out.WriteString("&" + mutf7.EncodeToString(raw) + "-")
		run = run[:0]
	}
	for _, r := range s {
		if r < 0x20 || r > 0x7e {
			run = append(run, r)
			continue
		}
		flush()
		if r == '&' {
			out.WriteString("&-")
		} else {
			out.WriteRune(r)
		}
	}
	flush()
	return out.String()
}
