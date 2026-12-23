// Package gmailtest ist eine Server-Attrappe für die Abfrage der
// Gmail-Vorlagen (ADR-011): IMAP über TLS auf 127.0.0.1 mit selbst
// signiertem Zertifikat. Sie schreibt jedes Kommando mit und lässt sich je
// Kommando zu falschen Antworten bringen. Nur für Tests (make guard).
package gmailtest

import (
	"bufio"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Hang als Antwort heißt: nichts schicken, Verbindung offen lassen.
// Drop heißt: Verbindung sofort schließen.
const (
	Hang = "\x00hang"
	Drop = "\x00drop"
)

// Caps ist die CAPABILITY-Zeile, wie Gmail sie vor der Anmeldung nennt.
const Caps = "IMAP4rev1 UNSELECT IDLE NAMESPACE QUOTA ID XLIST CHILDREN X-GM-EXT-1 XYZZY SASL-IR AUTH=XOAUTH2 AUTH=PLAIN AUTH=PLAIN-CLIENTTOKEN AUTH=OAUTHBEARER"

// Server ist die Attrappe. Die Felder über mu setzt der Test nur über Set.
type Server struct {
	Host string
	Port int
	// TLS ist die Konfiguration für Tests, die Serve selbst aufrufen.
	TLS *tls.Config

	mu    sync.Mutex
	state State
	cmds  []string
	conns int
	users []string
	pws   []string
}

// State ist das Verhalten der Attrappe.
type State struct {
	Greeting    string // ohne Zeilenende
	Caps        string
	UIDValidity uint32
	UIDs        []uint32
	// Raw ersetzt die Antwort auf ein Kommando („EXAMINE", „UID SEARCH", …)
	// samt Abschluss; {tag} steht für die Marke. Auch Hang und Drop.
	Raw map[string]string
}

// New startet eine Attrappe auf 127.0.0.1; sie endet mit dem Test.
func New(t testing.TB) *Server {
	t.Helper()
	s := NewUnstarted(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s.Host, s.Port = "127.0.0.1", ln.Addr().(*net.TCPAddr).Port
	var wg sync.WaitGroup
	var mu sync.Mutex
	open := map[net.Conn]bool{}
	wg.Go(func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			open[c] = true
			mu.Unlock()
			wg.Go(func() {
				defer func() {
					_ = c.Close()
					mu.Lock()
					delete(open, c)
					mu.Unlock()
				}()
				s.Serve(tls.Server(c, s.TLS))
			})
		}
	})
	t.Cleanup(func() {
		_ = ln.Close()
		mu.Lock()
		for c := range open {
			_ = c.Close()
		}
		mu.Unlock()
		wg.Wait()
	})
	return s
}

// NewUnstarted baut die Attrappe ohne Listener (für Serve auf einem Pipe).
func NewUnstarted(t testing.TB) *Server {
	t.Helper()
	h := httptest.NewUnstartedServer(nil)
	h.StartTLS() // nur für das eingebaute Testzertifikat
	cert := h.TLS.Certificates[0]
	h.Close()
	return &Server{
		TLS:   &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12},
		state: State{Greeting: "* OK Gimap ready", Caps: Caps, UIDValidity: 1},
	}
}

// Set ändert das Verhalten.
func (s *Server) Set(f func(*State)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(&s.state)
}

// Commands liefert die Kommandos ohne Marke; Anmeldedaten sind durch
// „<credentials>" ersetzt.
func (s *Server) Commands() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.cmds)
}

// Reset vergisst Kommandos und Verbindungen.
func (s *Server) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cmds, s.conns, s.users, s.pws = nil, 0, nil, nil
}

// Connections zählt die Verbindungen.
func (s *Server) Connections() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conns
}

// Login liefert die zuletzt empfangenen Anmeldedaten.
func (s *Server) Login() (user, password string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.users) == 0 {
		return "", ""
	}
	return s.users[len(s.users)-1], s.pws[len(s.pws)-1]
}

func (s *Server) login(enc string) bool {
	raw, err := base64.StdEncoding.DecodeString(enc)
	parts := strings.Split(string(raw), "\x00")
	if err != nil || len(parts) != 3 {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users, s.pws = append(s.users, parts[1]), append(s.pws, parts[2])
	return true
}

func (s *Server) record(cmd string) State {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cmds = append(s.cmds, cmd)
	return s.state
}

// Serve bedient eine Verbindung bis zu ihrem Ende.
func (s *Server) Serve(c net.Conn) {
	defer func() { _ = c.Close() }()
	s.mu.Lock()
	s.conns++
	greeting := s.state.Greeting
	s.mu.Unlock()
	r := bufio.NewReader(c)
	// send liefert false, wenn die Verbindung enden soll.
	send := func(tag, raw string) bool {
		switch raw {
		case Hang:
			_, _ = io.Copy(io.Discard, r)
			return false
		case Drop:
			return false
		}
		_, err := io.WriteString(c, strings.ReplaceAll(raw, "{tag}", tag))
		return err == nil
	}
	if greeting == Hang || greeting == Drop {
		send("", greeting)
		return
	}
	if !send("", greeting+"\r\n") {
		return
	}
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		tag, cmd, _ := strings.Cut(strings.TrimRight(line, "\r\n"), " ")
		verb, rest, _ := strings.Cut(cmd, " ")
		if verb == "UID" {
			var sub string
			sub, rest, _ = strings.Cut(rest, " ")
			verb += " " + sub
		}
		cred := ""
		if verb == "AUTHENTICATE" {
			var mech string
			mech, cred, _ = strings.Cut(rest, " ")
			cmd = verb + " " + mech
			if cred != "" {
				cmd += " <credentials>"
			}
		}
		st := s.record(cmd)
		if raw, ok := st.Raw[verb]; ok {
			if !send(tag, raw) {
				return
			}
			continue
		}
		var ok bool
		switch verb {
		case "CAPABILITY":
			ok = send(tag, "* CAPABILITY "+st.Caps+"\r\n{tag} OK done\r\n")
		case "AUTHENTICATE":
			if cred == "" {
				if !send(tag, "+ \r\n") {
					return
				}
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				cred = strings.TrimRight(l, "\r\n")
			}
			if s.login(cred) {
				ok = send(tag, "* CAPABILITY "+st.Caps+"\r\n{tag} OK authenticated\r\n")
			} else {
				ok = send(tag, "{tag} BAD credentials\r\n")
			}
		case "EXAMINE":
			ok = send(tag, fmt.Sprintf("* FLAGS (\\Answered \\Seen)\r\n* OK [UIDVALIDITY %d] UIDs valid.\r\n* 12 EXISTS\r\n* 0 RECENT\r\n{tag} OK [READ-ONLY] selected\r\n", st.UIDValidity))
		case "UID SEARCH":
			l := "* SEARCH"
			for _, u := range st.UIDs {
				l += fmt.Sprintf(" %d", u)
			}
			ok = send(tag, l+"\r\n* 12 EXISTS\r\n{tag} OK SEARCH completed\r\n")
		case "LOGOUT":
			send(tag, "* BYE\r\n{tag} OK bye\r\n")
			return
		default:
			ok = send(tag, "{tag} BAD unknown\r\n")
		}
		if !ok {
			return
		}
	}
}
