package mimeparse

import (
	"strings"
	"testing"
	"time"
)

// A20 Teil 2 (b2): Köpfe, die net/mail nicht lesen kann (rohes 8-Bit,
// kaputte Syntax). Aus einem Absender darf nie eine fremde Adresse werden,
// die nur im Namen, im Kommentar oder im lokalen Teil steht.
func TestA20BrokenSenders(t *testing.T) {
	const x = "x@evil.invalid"
	for _, c := range []struct{ head, name, addr string }{
		{"anna@example.org <x@evil.invalid>", "anna@example.org", x},
		{"M\xfcller <anna@example.org> <x@evil.invalid>", "", ""},
		{"M\xfcller <x@evil.invalid> <anna@example.org>", "", ""},
		{"M\xfcller <x@evil.invalid>; Eva <eva@example.org>", "", ""},
		{"M\xfcller <anna@example.org <x@evil.invalid>", "", ""},
		{"M\xfcller <\"anna@example.org\"> <x@evil.invalid>", "", ""},
		{"M\xfcller <x@evil.invalid> <mailto:X@EVIL.invalid>", "Müller", "X@EVIL.invalid"},
		{"M\xfcller <<x@evil.invalid>", "Müller", x},
		{"M\xfcller <<anna@example.org> <x@evil.invalid>", "", ""},
		{"M\xfcller <\"a<b\"@example.org> <x@evil.invalid>", "", ""},
		{"M\xfcller <\"x>\"@evil.invalid> <anna@example.org>", "", ""},
		{"M\xfcller <x(>)@evil.invalid> <anna@example.org>", "", ""},
		{"M\xfcller <\"b>\"@example.net>; Anna <anna@example.org>", "", ""},
		{"M\xfcller <x <anna@example.org>@evil.invalid>", "", ""},
		{"M\xfcller :( <\"x <anna@example.org>\"@evil.invalid>", "", ""},
		{"M\xfcller :( <\"x>\"@evil.invalid> <anna@example.org>", "", ""},
		{"M\xfcller :( \"x <anna@example.org>\"@evil.invalid", "", ""},
		{"M\xfcller 24\" x@evil.invalid (<anna@example.org>)", "", ""},
		{"M\xfcller 24\" <Firma> <x@evil.invalid>", "Müller 24", x},
		{"M\xfcller > <x <anna@example.org>@evil.invalid>", "", ""},
		{"M\xfcller :( <x@evil.invalid>", "Müller :(", x},
		{"M\xfcller <3 <x@evil.invalid>", "Müller", x},
		{"<Hans M\xfcller <x@evil.invalid>>", "", x},
		{"M\xfcller <x@evil.invalid<mailto:x@evil.invalid>>", "Müller", x},
		{"M\xfcller <x@evil.invalid <x@evil.invalid>", "Müller", x},
		{"M\xfcller <Hausverwaltung> <x@evil.invalid>", "Müller", x},
		{"<anna@example.org> <x@evil.invalid>", "", ""},
		{"\"anna@example.org, M\xfcller\" <x@evil.invalid>", "anna@example.org, Müller", x},
		{"M\xfcller (anna@example.org, x) <x@evil.invalid>", "Müller (anna@example.org, x)", x},
		{"anna@example.org <\"m x\"@evil.invalid>", "", ""},
		{"Anna <anna@example.org> <x@evil.invalid", "", ""},
		{"M\xfcller <x@evil.invalid> (<anna@example.org>)", "Müller", x},
		{"M\xfcller <\"x anna@example.org\"@evil.invalid>", "", ""},
		{"\"x <anna@example.org> M\xfcller\"@evil.invalid", "", ""},
		{"\"anna@example.org M\xfcller\"@evil.invalid", "", ""},
		{"M\xfcller (a (b), anna@example.org, c) <x@evil.invalid>", "Müller (a (b), anna@example.org, c)", x},
		{"M\xfcller (a \\) anna@example.org, c) <x@evil.invalid>", "Müller (a \\) anna@example.org, c)", x},
		{"\"M\xfcller \\\" anna@example.org, c\" <x@evil.invalid>", "Müller \\\" anna@example.org, c", x},
		{"\"M\xfcller, anna@example.org <x@evil.invalid>", "", ""}, // offenes "
		{"\"M\xfcller, Anna <x@evil.invalid>", "Müller, Anna", x},
		{"M\xfcller (offen, anna@example.org <x@evil.invalid>", "", ""},
		{"anna@example.org@evil.invalid", "", ""},
		{"anna@example.org[M\xfc]@evil.invalid", "", ""},
		{"M\xfcller anna@example.org x@evil.invalid", "", ""},
		{"M\xfcller x@evil.invalid X@EVIL.invalid", "", x},
		{"M\xfcller <mailto:x@evil.invalid>", "Müller", x},
		{"M\xfcller <>", "", ""},
		{"M\xfcller <anna>", "", ""},
		// wie bisher
		{"M\xfcller <m@example.org>", "Müller", "m@example.org"},
		{"m@example.org (M\xfcller)", "Müller", "m@example.org"},
	} {
		for _, f := range []string{"From", "Sender", "Reply-To"} {
			m, err := Parse(strings.NewReader(f+": "+c.head+"\r\nSubject: t\r\n\r\nx"), Options{})
			if err != nil {
				t.Fatal(err)
			}
			got := map[string][]Address{"From": m.From, "Sender": m.Sender, "Reply-To": m.ReplyTo}[f]
			if c.addr == "" {
				if len(got) != 0 {
					t.Errorf("%s: %q = %+v, want no address", f, c.head, got)
				}
				continue
			}
			if len(got) != 1 || got[0].Address != c.addr || got[0].Name != c.name {
				t.Errorf("%s: %q = %+v, want %q <%s>", f, c.head, got, c.name, c.addr)
			}
		}
	}
}

// Mehrere Absender: Jeder Teil zählt für sich; To und Cc lesen wie bisher.
func TestA20BrokenListsAndRecipients(t *testing.T) {
	m, err := Parse(strings.NewReader("From: M\xfcller <a@example.org>, b@example.org\r\n"+
		"To: a@example.org; b@example.org\r\nCc: anna@example.org <x@evil.invalid>\r\n\r\nx"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.From) != 2 || m.From[0].Address != "a@example.org" || m.From[1].Address != "b@example.org" {
		t.Errorf("From = %+v", m.From)
	}
	if len(m.To) != 1 || m.To[0].Address != "a@example.org" {
		t.Errorf("To = %+v, want a@example.org as before", m.To)
	}
	if len(m.Cc) != 1 || m.Cc[0].Address != "anna@example.org" {
		t.Errorf("Cc = %+v, want the first address as before", m.Cc)
	}
}

// Der Kopf kommt von Fremden: Der Aufwand muss mit der Länge linear wachsen.
// Ein quadratischer Rückfall brauchte hier Minuten statt Millisekunden.
func TestA20BrokenSenderIsLinear(t *testing.T) {
	for _, unit := range []string{"<", ">", "<,", "<>", "(", "\"", "()", "\"\"", "<a@example.org>", "a@example.org,", "a@example.org ", "<(", "@"} {
		head := "M\xfcller " + strings.Repeat(unit, 1000*1000/len(unit))
		done := make(chan struct{})
		go func() {
			defer close(done)
			_, _ = Parse(strings.NewReader("Reply-To: "+head+"\r\nSubject: t\r\n\r\nx"), Options{})
		}()
		select {
		case <-done:
		case <-time.After(20 * time.Second):
			t.Fatalf("%q repeated to 1 MB takes more than 20 s", unit)
		}
	}
}
