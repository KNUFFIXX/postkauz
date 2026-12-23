package imapx

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/gmailtest"
	"github.com/KNUFFIXX/postkauz/internal/secrets"
)

const tmplBox = "[Gmail]/Alle Nachrichten"

// tmplPassword trägt alles, was eine Zeile aufbrechen könnte.
const tmplPassword = `p"a\s w ü`

var tmplCommands = []string{"CAPABILITY", "AUTHENTICATE PLAIN <credentials>", `EXAMINE "[Gmail]/Alle Nachrichten"`,
	`UID SEARCH X-GM-RAW "label:^cr"`, "LOGOUT"}

func tmplConfig(s *gmailtest.Server) Config {
	return Config{Host: s.Host, Port: s.Port, TLS: TLSImplicit, InsecureTestServer: true}
}

func tmplReason(err error) string {
	var te *TemplateError
	if errors.As(err, &te) {
		return te.Reason
	}
	if err == nil {
		return ""
	}
	return "other: " + err.Error()
}

func TestA16QueryTemplates(t *testing.T) {
	s := gmailtest.New(t)
	s.Set(func(st *gmailtest.State) { st.UIDValidity = 7; st.UIDs = []uint32{11, 4294967295, 11, 42} })
	for _, saslIR := range []bool{true, false} {
		s.Reset()
		want := slices.Clone(tmplCommands)
		if !saslIR {
			s.Set(func(st *gmailtest.State) { st.Caps = strings.ReplaceAll(gmailtest.Caps, " SASL-IR", "") })
			want[1] = "AUTHENTICATE PLAIN"
		}
		res, err := QueryGmailTemplates(t.Context(), tmplConfig(s), "a@example.com", tmplPassword, tmplBox)
		if err != nil {
			t.Fatal(err)
		}
		if res.UIDValidity != 7 || !slices.Equal(res.UIDs, []uint32{11, 4294967295, 42}) {
			t.Fatalf("result = %+v", res)
		}
		if u, p := s.Login(); u != "a@example.com" || p != tmplPassword {
			t.Fatalf("login = %q %q", u, p)
		}
		if got := s.Commands(); !slices.Equal(got, want) {
			t.Fatalf("commands = %q, want %q", got, want)
		}
	}
}

// Ohne Treffer meldet Gmail eine leere SEARCH-Zeile; fehlt sie ganz, gilt
// das ebenfalls als leer.
func TestA16QueryTemplatesEmpty(t *testing.T) {
	s := gmailtest.New(t)
	for _, raw := range []string{"* SEARCH\r\n{tag} OK\r\n", "* SEARCH \r\n{tag} OK done\r\n", "{tag} OK done\r\n"} {
		s.Set(func(st *gmailtest.State) { st.Raw = map[string]string{"UID SEARCH": raw} })
		res, err := QueryGmailTemplates(t.Context(), tmplConfig(s), "a@example.com", "pw", tmplBox)
		if err != nil || len(res.UIDs) != 0 {
			t.Fatalf("%q: %+v, %v", raw, res, err)
		}
	}
}

func TestA16QueryTemplatesFailures(t *testing.T) {
	const secretText = "SERVERTEXT-7731"
	many := "* SEARCH"
	for i := range 21 {
		many += " " + strings.Repeat("1", i%9+1) + "0"
	}
	lim := defaultTemplateLimits
	lim.line, lim.reply, lim.uids, lim.silence, lim.logout = 256, 1024, 8, 300*time.Millisecond, 300*time.Millisecond
	raw := func(verb, r string) func(*gmailtest.State) {
		return func(st *gmailtest.State) { st.Raw = map[string]string{verb: r} }
	}
	cases := []struct {
		name    string
		set     func(*gmailtest.State)
		reason  string
		noLogin bool
	}{
		{"no extension", func(st *gmailtest.State) { st.Caps = "IMAP4rev1 AUTH=PLAIN SASL-IR" }, TemplateSkipNoExtension, true},
		{"no plain", func(st *gmailtest.State) { st.Caps = "IMAP4rev1 X-GM-EXT-1 AUTH=XOAUTH2 AUTH=PLAIN-CLIENTTOKEN" }, TemplateSkipNoAuthPlain, true},
		{"preauth", func(st *gmailtest.State) { st.Greeting = "* PREAUTH " + secretText }, TemplateErrProtocol, true},
		{"bye", func(st *gmailtest.State) { st.Greeting = "* BYE " + secretText }, TemplateErrProtocol, true},
		{"garbage greeting", func(st *gmailtest.State) { st.Greeting = "SSH-2.0-" + secretText }, TemplateErrProtocol, true},
		{"greeting hangs", func(st *gmailtest.State) { st.Greeting = gmailtest.Hang }, TemplateErrTimeout, true},
		{"capability NO", raw("CAPABILITY", "{tag} NO "+secretText+"\r\n"), TemplateErrRejected, true},
		{"auth NO", raw("AUTHENTICATE", "{tag} NO [AUTHENTICATIONFAILED] "+secretText+"\r\n"), TemplateErrAuth, false},
		{"unexpected plus", raw("AUTHENTICATE", "+ "+secretText+"\r\n"), TemplateErrProtocol, false},
		{"examine NO", raw("EXAMINE", "{tag} NO "+secretText+"\r\n"), TemplateErrRejected, false},
		{"no uidvalidity", raw("EXAMINE", "* 3 EXISTS\r\n{tag} OK\r\n"), TemplateErrProtocol, false},
		{"uidvalidity 0", raw("EXAMINE", "* OK [UIDVALIDITY 0]\r\n{tag} OK\r\n"), TemplateErrProtocol, false},
		{"uidvalidity too big", raw("EXAMINE", "* OK [UIDVALIDITY 4294967296]\r\n{tag} OK\r\n"), TemplateErrProtocol, false},
		{"search BAD", raw("UID SEARCH", "{tag} BAD "+secretText+"\r\n"), TemplateErrRejected, false},
		{"uid 0", raw("UID SEARCH", "* SEARCH 0\r\n{tag} OK\r\n"), TemplateErrProtocol, false},
		{"uid text", raw("UID SEARCH", "* SEARCH 1 "+secretText+"\r\n{tag} OK\r\n"), TemplateErrProtocol, false},
		{"uid too big", raw("UID SEARCH", "* SEARCH 4294967296\r\n{tag} OK\r\n"), TemplateErrProtocol, false},
		{"literal", raw("UID SEARCH", "* SEARCH {15}\r\n"+secretText+"\r\n{tag} OK\r\n"), TemplateErrProtocol, false},
		{"literal elsewhere", raw("UID SEARCH", "* 1 FETCH (BODY[] {15}\r\n"+secretText+")\r\n{tag} OK\r\n"), TemplateErrProtocol, false},
		{"wrong tag", raw("UID SEARCH", "X99 OK "+secretText+"\r\n"), TemplateErrProtocol, false},
		{"odd status", raw("UID SEARCH", "{tag} MAYBE "+secretText+"\r\n"), TemplateErrProtocol, false},
		{"long line", raw("UID SEARCH", "* SEARCH "+strings.Repeat("1 ", 200)+"\r\n{tag} OK\r\n"), TemplateErrLimit, false},
		{"long reply", raw("UID SEARCH", strings.Repeat("* 1 EXISTS\r\n", 200)+"{tag} OK\r\n"), TemplateErrLimit, false},
		{"many uids", raw("UID SEARCH", many+"\r\n{tag} OK\r\n"), TemplateErrLimit, false},
		{"silence", raw("UID SEARCH", gmailtest.Hang), TemplateErrTimeout, false},
		{"drop", raw("UID SEARCH", gmailtest.Drop), TemplateErrConnection, false},
		{"no completion", raw("UID SEARCH", "* SEARCH 1 2\r\n"), TemplateErrTimeout, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := gmailtest.New(t)
			s.Set(c.set)
			res, err := queryGmailTemplates(t.Context(), tmplConfig(s), "a@example.com", tmplPassword, tmplBox, lim)
			if tmplReason(err) != c.reason {
				t.Fatalf("err = %v, want %s", err, c.reason)
			}
			if len(res.UIDs) != 0 || res.UIDValidity != 0 {
				t.Fatalf("result with error: %+v", res)
			}
			for _, bad := range []string{secretText, tmplPassword, base64.StdEncoding.EncodeToString([]byte("\x00a@example.com\x00" + tmplPassword))} {
				if strings.Contains(err.Error(), bad) || errors.Unwrap(err) != nil {
					t.Fatalf("error leaks: %v", err)
				}
			}
			tried := slices.ContainsFunc(s.Commands(), func(c string) bool { return strings.HasPrefix(c, "AUTHENTICATE") })
			if tried == c.noLogin {
				t.Fatalf("commands = %q, login expected: %v", s.Commands(), !c.noLogin)
			}
		})
	}
}

// Ein hängendes oder falsches LOGOUT ändert das Ergebnis nicht.
func TestA16QueryTemplatesLogoutIgnored(t *testing.T) {
	lim := defaultTemplateLimits
	lim.logout = 200 * time.Millisecond
	for _, raw := range []string{gmailtest.Hang, gmailtest.Drop, "{tag} NO\r\n"} {
		s := gmailtest.New(t)
		s.Set(func(st *gmailtest.State) { st.UIDs = []uint32{5}; st.Raw = map[string]string{"LOGOUT": raw} })
		res, err := queryGmailTemplates(t.Context(), tmplConfig(s), "a@example.com", "pw", tmplBox, lim)
		if err != nil || !slices.Equal(res.UIDs, []uint32{5}) {
			t.Fatalf("%q: %+v, %v", raw, res, err)
		}
	}
}

// Was schon vor der Verbindung feststeht, erreicht den Server nicht.
func TestA16QueryTemplatesNoConnection(t *testing.T) {
	s := gmailtest.New(t)
	cfg := tmplConfig(s)
	for _, c := range []struct {
		tls                   TLSMode
		user, pw, box, reason string
	}{
		{TLSStartTLS, "a@example.com", "pw", tmplBox, TemplateSkipNoTLS},
		{TLSNone, "a@example.com", "pw", tmplBox, TemplateSkipNoTLS},
		{TLSImplicit, "a@example.com", "pw", "a\r\nX LOGOUT", TemplateErrInput},
		{TLSImplicit, "a@example.com", "pw", "a\x00", TemplateErrInput},
		{TLSImplicit, "a@example.com", "pw", "a\xff", TemplateErrInput},
		{TLSImplicit, "a@example.com", "pw", "", TemplateErrInput},
		{TLSImplicit, "a@example.com", "p\x00w", tmplBox, TemplateErrInput},
		{TLSImplicit, "a\x00b", "pw", tmplBox, TemplateErrInput},
		{TLSImplicit, "a@example.com", "", tmplBox, TemplateErrInput},
	} {
		cfg.TLS = c.tls
		_, err := QueryGmailTemplates(t.Context(), cfg, c.user, secrets.Secret(c.pw), c.box)
		if tmplReason(err) != c.reason {
			t.Errorf("%+q: err = %v", c, err)
		}
	}
	if n := s.Connections(); n != 0 {
		t.Fatalf("%d connections", n)
	}
	// Ein unbestätigtes Zertifikat ohne Testschalter bricht vor der Anmeldung ab.
	cfg = tmplConfig(s)
	cfg.InsecureTestServer = false
	if _, err := QueryGmailTemplates(t.Context(), cfg, "a@example.com", "pw", tmplBox); tmplReason(err) != TemplateErrConnection {
		t.Fatalf("untrusted certificate: %v", err)
	}
	if got := s.Commands(); len(got) != 0 {
		t.Fatalf("commands = %q", got)
	}
}

func TestA16QueryTemplatesCanceled(t *testing.T) {
	s := gmailtest.New(t)
	s.Set(func(st *gmailtest.State) { st.Raw = map[string]string{"UID SEARCH": gmailtest.Hang} })
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(200*time.Millisecond, cancel)
	start := time.Now()
	if _, err := QueryGmailTemplates(ctx, tmplConfig(s), "a@example.com", "pw", tmplBox); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("took %s", d)
	}
}

// Die Standardgrenzen, mit künstlicher Uhr: 30 s Schweigen, 2 min insgesamt.
func TestA16QueryTemplatesTimeoutsSynctest(t *testing.T) {
	srv := gmailtest.NewUnstarted(t)
	run := func(t *testing.T, serve func(net.Conn), want time.Duration) {
		synctest.Test(t, func(t *testing.T) {
			done := make(chan struct{})
			cfg := Config{Host: "127.0.0.1", Port: 993, TLS: TLSImplicit, InsecureTestServer: true,
				dialContext: func(context.Context, string, string) (net.Conn, error) {
					cli, sc := net.Pipe()
					go func() { defer close(done); serve(tls.Server(sc, srv.TLS)) }()
					return cli, nil
				}}
			start := time.Now()
			_, err := QueryGmailTemplates(t.Context(), cfg, "a@example.com", "pw", tmplBox)
			if tmplReason(err) != TemplateErrTimeout {
				t.Fatalf("err = %v", err)
			}
			if d := time.Since(start); d != want {
				t.Fatalf("ended after %s, want %s", d, want)
			}
			<-done
		})
	}
	t.Run("silence", func(t *testing.T) {
		srv.Set(func(st *gmailtest.State) { st.Greeting = gmailtest.Hang })
		run(t, srv.Serve, 30*time.Second)
	})
	t.Run("trickle", func(t *testing.T) {
		run(t, func(c net.Conn) {
			// Mitlesen: Ohne Leser wartete Close am Pipe 5 s auf close_notify.
			drained := make(chan struct{})
			go func() { defer close(drained); _, _ = io.Copy(io.Discard, c) }()
			defer func() { _ = c.Close(); <-drained }()
			for {
				if _, err := c.Write([]byte("*")); err != nil {
					return
				}
				time.Sleep(20 * time.Second)
			}
		}, 2*time.Minute)
	})
}

func TestA16DefaultLimits(t *testing.T) {
	if defaultTemplateLimits.line != 64<<10 || defaultTemplateLimits.reply != 1<<20 || defaultTemplateLimits.uids != 1000 {
		t.Fatalf("%+v", defaultTemplateLimits)
	}
}

func TestA16EncodeMUTF7(t *testing.T) {
	for in, want := range map[string]string{
		"[Gmail]/Alle Nachrichten": "[Gmail]/Alle Nachrichten",
		"[Gmail]/Entwürfe":         "[Gmail]/Entw&APw-rfe",
		"~peter/mail/台北/日本語":       "~peter/mail/&U,BTFw-/&ZeVnLIqe-", // RFC 3501, 5.1.3
		"Hi Mom -☺-!":              "Hi Mom -&Jjo--!",
		"A&B":                      "A&-B",
		"ü&ü":                      "&APw-&-&APw-",
		"😀":                        "&2D3eAA-",
		"a\tb":                     "a&AAk-b",
	} {
		if got := encodeMUTF7(in); got != want {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
	if q, err := quotedMailbox(`a"b\c`); err != nil || string(q) != `"a\"b\\c"` {
		t.Fatalf("%s, %v", q, err)
	}
}
