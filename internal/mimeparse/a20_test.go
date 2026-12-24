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
		{"M\xfcller <x@evil.invalid> <mailto:X@EVIL.invalid>", "", ""},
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
		{"M\xfcller 24\" <Firma> <x@evil.invalid>", "Müller 24\" <Firma>", x},
		{"M\xfcller > <x <anna@example.org>@evil.invalid>", "", ""},
		{"M\xfcller :( <x@evil.invalid>", "Müller :(", x},
		{"M\xfcller <3 <x@evil.invalid>", "Müller <3", x},
		{"<Hans M\xfcller <x@evil.invalid>>", "Hans Müller", x},
		{"M\xfcller <x@evil.invalid<mailto:x@evil.invalid>>", "", ""},
		{"M\xfcller <x@evil.invalid <x@evil.invalid>", "", ""},
		{"M\xfcller <Hausverwaltung> <x@evil.invalid>", "Müller <Hausverwaltung>", x},
		{"<anna@example.org> <x@evil.invalid>", "", ""},
		{"\"anna@example.org, M\xfcller\" <x@evil.invalid>", "anna@example.org, Müller", x},
		{"M\xfcller (anna@example.org, x) <x@evil.invalid>", "Müller", x},
		{"anna@example.org <\"m x\"@evil.invalid>", "", ""},
		{"Anna <anna@example.org> <x@evil.invalid", "", ""},
		{"M\xfcller <x@evil.invalid> (<anna@example.org>)", "Müller", x},
		{"M\xfcller <\"x anna@example.org\"@evil.invalid>", "Müller", "x anna@example.org@evil.invalid"},
		{"\"x <anna@example.org> M\xfcller\"@evil.invalid", "", "x <anna@example.org> Müller@evil.invalid"},
		{"\"anna@example.org M\xfcller\"@evil.invalid", "", "anna@example.org Müller@evil.invalid"},
		{"M\xfcller (a (b), anna@example.org, c) <x@evil.invalid>", "Müller", x},
		{"M\xfcller (a \\) anna@example.org, c) <x@evil.invalid>", "Müller", x},
		{"\"M\xfcller \\\" anna@example.org, c\" <x@evil.invalid>", "Müller \" anna@example.org, c", x},
		{"\"M\xfcller, anna@example.org <x@evil.invalid>", "", ""}, // offenes "
		{"\"M\xfcller, Anna <x@evil.invalid>", "Müller, Anna", x},
		{"M\xfcller (offen, anna@example.org <x@evil.invalid>", "", ""},
		{"anna@example.org@evil.invalid", "", ""},
		{"anna@example.org[M\xfc]@evil.invalid", "", ""},
		{"M\xfcller anna@example.org x@evil.invalid", "", ""},
		{"M\xfcller x@evil.invalid X@EVIL.invalid", "", ""},
		{"M\xfcller <mailto:x@evil.invalid>", "Müller", x},
		{"M\xfcller <>", "", ""},
		{"M\xfcller <anna>", "", ""},
		// verschobene Paare: Das Komma steht in der echten Adresse
		{"M\xfcller 24\" <\"x,anna@example.org,y\"@evil.invalid>", "", ""},
		{"Meier 24\" <\"x, Anna <anna@example.org>, y\"@evil.invalid>", "", ""},
		{"M\xfcller :( <\"x),anna@example.org,y\"@evil.invalid>", "", ""},
		{"M\xfcller <x,anna@example.org,\"x@evil.invalid>", "", ""},
		{"M\xfcller 24\" <\"x,anna@example.org,y\"@evil.invalid> \"", "", ""},
		{"M\xfcller 24\" <x(\",anna@example.org,)y@evil.invalid>", "", ""},
		{"M\xfcller 24\" x(\",anna@example.org,)y@evil.invalid", "", ""},
		{"M\xfcller <@x,anna@example.org,@y:z@evil.invalid>", "", ""},
		// Domain geht hinter dem Kommentar weiter
		{"anna@example.org(M\xfc).evil.invalid", "", ""},
		{"anna@example.org (M\xfc) . evil.invalid", "", ""},
		{"m@example.org (M\xfcller GmbH).", "", "m@example.org"},
		{"anna@example.org .evil.invalid", "", ""},
		{"anna@example.org . evil.invalid (M\xfc)", "", ""},
		{"anna@example.org. evil.invalid (M\xfc)", "", ""},
		{"anna@example.org (M\xfc) . (x) evil.invalid", "", ""},
		{"anna@example.org (M\xfc).\xfc.invalid", "", ""},
		{"anna@example.org[M\xfc].evil.invalid", "", ""},
		// Paare verschoben ohne Komma
		{"M\xfcller 24\" <x@evil.invalid(\" <anna@example.org>)>", "", ""},
		{"M\xfcller 24\" <(\" <anna@example.org>)x@evil.invalid>", "", ""},
		{"M\xfcller 24\" <\"<anna@example.org>\"@evil.invalid> \"", "", ""},
		{"M\xfcller 24\" <\"x,anna@example.org,y<\"@evil.invalid>", "", ""},
		// Listen, in denen ein Teil nicht eindeutig ist
		{"M\xfcller <a@example.org>, J\xe4ger <b@example.org> <c@example.org>", "", ""},
		{"M\xfcller <a@example.org>, b@example.org c@example.org", "", ""},
		{"M\xfcller <a@example.org>, \"b@example.org c@example.org", "", ""},
		{"M\xfcller <a@example.org>, \"Eva <b@example.org>", "", ""},
		{"M\xfcller (x\\),anna@example.org,\\(y) <x@evil.invalid> (c)", "Müller", x},
		{"\":)\" M\xfcller (x,anna@example.org,y) \"(:\" <x@evil.invalid> (c)", ":) Müller (:", x},
		{"M\xfcller <(x\\),anna@example.org,\\(<)x@evil.invalid>", "", ""},
		{"\"M\xfcller\\\",anna@example.org,\\\"y\" <x@evil.invalid> (c)", "Müller\",anna@example.org,\"y", x},
		{"M\xfcller <,anna@example.org,x@evil.invalid>", "", ""},
		// lokaler Teil geht vorn weiter
		{"M\xfcller <x. anna@example.org>", "", ""},
		{"M\xfcller <x.(c)anna@example.org>", "", ""},
		{"M\xfcller <\"x\".anna@example.org>", "", ""},
		{"M\xfcller x .anna@example.org", "", ""},
		// gängige kaputte Köpfe
		{"M\xfcller <x@evil.invalid> (B\xfcro . Neuss)", "Müller", x},
		{"B\xfcro via anna@example.org < mailto:x@evil.invalid >", "Büro via anna@example.org", x},
		{"B\xfcro via anna@example.org <x@evil.invalid> (c)", "", ""},
		{"M\xfcller, Hans <x@evil.invalid>", "Müller, Hans", x},
		{"M\xfcller, Hans :) <x@evil.invalid>", "Müller, Hans :)", x},
		{"M\xfcller 24\" Monitore <x@evil.invalid>", "Müller 24\" Monitore", x},
		{"Service @ B\xfcro, Neuss <x@evil.invalid>", "", ""},
		{"B\xfcro via anna@example.org <x@evil.invalid>", "Büro via anna@example.org", x},
		{"Dr. M\xfcller x@evil.invalid", "Dr. Müller", x},
		{"x@evil.invalid <x@evil.invalid>", "x@evil.invalid", x},
		{"Service @ B\xfcro <x@evil.invalid>", "Service @ Büro", x},
		// richtig gelesen, seit rohe Umlaute vorher umgesetzt werden
		{"\"Anna M\xfcller <anna@example.org>\" <anna@example.org .evil.invalid>", "", ""},
		{"(M\xfc) x. anna@example.org", "", ""},
		{"M\xfcller <x.(>)anna@example.org>", "", ""},
		{"\"anna@example.org\" M\xfcller <x. anna@example.org>", "", ""},
		// kein zweiter Absender allein, wenn der erste nicht lesbar ist
		{"\"anna@example.org\", M\xfcller <x@evil.invalid>", "", ""},
		{"x@[192.0.2.1], M\xfcller <anna@example.org> <", "", ""},
		{"x@evil.invalid .foo.invalid, M\xfcller <anna@example.org>", "", ""},
		// die Adresse steht nur im Namen oder Kommentar
		{"\"Anna <anna@example.org>\" <>", "", ""},
		{"\"Anna <anna@example.org>\" <MAILER-DAEMON>", "", ""},
		{"\"Anna <anna@example.org>\" <x at evil.invalid>", "", ""},
		{"=?utf-8?Q?Anna_<anna@example.org>?= <>", "", ""},
		{"\"Anna M\xfcller <anna@example.org>\":(c);", "", ""},
		{"(Anna <anna@example.org>) Liste:;", "", ""},
		{"undisclosed: (Anna <anna@example.org>);", "", ""},
		{"=?utf-8?Q?x_,anna@example.org,_y?= <x@evil.invalid>", "", ""},
		{"=?utf-8?Q?Hans,Anna_<anna@example.org>,?= <x@evil.invalid>", "", ""},
		{"M\xfc =?utf-8?Q?<anna@example.org>,.?= <x@evil.invalid>", "", ""},
		{"=?utf-8?Q?M=C3=BCller,_Hans?= B\xfcro <x@evil.invalid>", "Müller, Hans Büro", x},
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

// Mehrere Absender: Jeder Teil zählt für sich, solange jeder eindeutig ist.
func TestA20BrokenLists(t *testing.T) {
	m, err := Parse(strings.NewReader("From: M\xfcller <a@example.org>, b@example.org\r\n\r\nx"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.From) != 2 || m.From[0].Address != "a@example.org" || m.From[1].Address != "b@example.org" {
		t.Errorf("From = %+v", m.From)
	}
}

// Der erste von zwei Absendern geht nicht im Namen des zweiten auf; Teile
// ohne „@“ stören nicht.
func TestA20BrokenListOrder(t *testing.T) {
	for _, head := range []string{
		"b@example.net, M\xfcller <a@example.org>",
		"Eva, b@example.net, M\xfcller <<a@example.org>",
	} {
		m, err := Parse(strings.NewReader("Reply-To: "+head+"\r\n\r\nx"), Options{})
		if err != nil {
			t.Fatal(err)
		}
		if len(m.ReplyTo) != 2 || m.ReplyTo[0].Address != "b@example.net" || m.ReplyTo[1].Address != "a@example.org" {
			t.Errorf("%q = %+v", head, m.ReplyTo)
		}
	}
}

// To und Cc lesen wie bisher.
func TestA20BrokenRecipients(t *testing.T) {
	m, err := Parse(strings.NewReader("From: x@example.org\r\n"+
		"To: a@example.org; b@example.org\r\nCc: anna@example.org <x@evil.invalid>\r\n\r\nx"), Options{})
	if err != nil {
		t.Fatal(err)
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
	for _, unit := range []string{"<", ">", "<,", "<>", "(", "\"", "()", "\"\"", "<a@example.org>", "a@example.org,", "a@example.org ", "<(", "@", ") ", "a@example.org(),", " .", "@a.", "@["} {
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
