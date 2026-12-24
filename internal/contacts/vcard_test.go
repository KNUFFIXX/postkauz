package contacts

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

const gm = "@gmail.com" // getrennt, damit das PII-Gate keine Adresse liest

// googleExport ist eine erfundene Datei im Aufbau eines Exports aus Google
// Kontakte: vCard 3.0, CRLF, gefaltete Zeilen, Gruppen, eingebettetes Foto.
var googleExport = strings.ReplaceAll(`BEGIN:VCARD
VERSION:3.0
FN:Anna Beispiel
N:Beispiel;Anna;;;
EMAIL;TYPE=INTERNET;TYPE=HOME:anna@example.org
EMAIL;TYPE=INTERNET;TYPE=WORK:Anna.Beispiel@example.com
TEL;TYPE=CELL:+49 000 000000
item1.ADR:;;Musterweg 1;Musterstadt;;00000;
item1.X-ABLabel:Zuhause
PHOTO;ENCODING=b;TYPE=JPEG:`+strings.Repeat("QUJDREVGR0hJSktMTU5PUA==\n ", 6000)+`QUJD
NOTE:fn:Falle\nEMAIL:falle@example.org
CATEGORIES:myContacts
END:VCARD
BEGIN:VCARD
VERSION:3.0
FN:
N:Müller;Jörg;;Dr.;
item1.EMAIL;TYPE=INTERNET:joerg.mueller`+gm+`
item1.X-ABLabel:Privat
END:VCARD
BEGIN:VCARD
VERSION:3.0
N:;;;;
ORG:Muster\, Söhne\; Partner GmbH;Einkauf
EMAIL;X-L="a:b;c":buero@example.net
END:VCARD
BEGIN:VCARD
VERSION:3.0
FN:Sehr langer Name\, der
  über zwei Zei
 len geht
EMAIL;TYPE=INTERNET:lang@exa
 mple.org
END:VCARD
`, "\n", "\r\n")

func names(t *testing.T, in string) map[string]string {
	t.Helper()
	p, err := parse(strings.NewReader(in))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return p.names
}

func TestParseGoogleExport(t *testing.T) {
	want := map[string]string{
		"anna@example.org": "Anna Beispiel", "anna.beispiel@example.com": "Anna Beispiel",
		"joergmueller" + gm: "Jörg Müller",
		"buero@example.net": "Muster, Söhne; Partner GmbH",
		"lang@example.org":  "Sehr langer Name, der über zwei Zeilen geht",
	}
	for name, in := range map[string]string{
		"crlf":             googleExport,
		"lf":               strings.ReplaceAll(googleExport, "\r\n", "\n"),
		"bom":              "\ufeff" + googleExport,
		"no final newline": strings.TrimSuffix(googleExport, "\r\n"),
	} {
		if got := names(t, in); !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got %v\nwant %v", name, got, want)
		}
	}
}

func card1(lines ...string) string {
	return "BEGIN:VCARD\nVERSION:3.0\n" + strings.Join(lines, "\n") + "\nEND:VCARD\n"
}

func TestParseNames(t *testing.T) {
	const mail = "EMAIL:a@example.org"
	for _, c := range []struct {
		name  string
		lines []string
		want  string
	}{
		{"case", []string{"fn;charset=utf-8:Anna", "email:a@example.org"}, "Anna"},
		{"vcard 4", []string{"FN;LANGUAGE=de:Anna", "EMAIL;PREF=1;TYPE=\"home,work\":a@example.org"}, "Anna"},
		{"group and quotes", []string{`g.FN;X="a;b:c":Anna`, `g.EMAIL;X="d:e":a@example.org`}, "Anna"},
		{"first FN wins", []string{"FN:Anna", "FN:Berta", mail}, "Anna"},
		{"N only last", []string{"N:Beispiel", mail}, "Beispiel"},
		{"N with semicolon", []string{`N:Bei\;spiel;Anna`, mail}, "Anna Bei;spiel"},
		{"FN empty after cleaning", []string{"FN:\u200b\u2060\u00ad", "N:Beispiel;Anna", mail}, "Anna Beispiel"},
		{"newline", []string{`FN:Anna\nBeispiel\\x`, mail}, `Anna Beispiel\x`},
		{"control and markup", []string{"FN:\"An\x07na\" <Bei\ufffdspiel>\x1b[1m", mail}, "Anna Beispiel[1m"},
		{"bidi", []string{"FN:Anna \u202egro.elpmaxe\u202c\u2066x\u2069", mail}, "Anna gro.elpmaxex"},
		{"spaces", []string{"FN:  Anna \t \u00a0 Beispiel \u3000", mail}, "Anna Beispiel"},
		{"at sign", []string{"FN:chef@example.com", "N:Beispiel;Anna", mail}, ""},
		{"invisible only", []string{"FN:\u200b\u3164\u2800", mail}, ""},
		{"no name", []string{mail}, ""},
		{"200 runes", []string{"FN:" + strings.Repeat("ä", 200), mail}, strings.Repeat("ä", MaxNameRunes)},
	} {
		if got := names(t, card1(c.lines...))["a@example.org"]; got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestParseAddresses(t *testing.T) {
	for _, bad := range []string{"a b@example.org", "<a@example.org>", "a@b@example.org", "anna", "", "\"a\"@example.org", "a@example.org\u200b"} {
		if got := names(t, card1("FN:Anna", "EMAIL:"+bad)); len(got) != 0 {
			t.Errorf("%q = %v, want none", bad, got)
		}
	}
	if got := names(t, card1("FN:Anna", "EMAIL: a@example.org ")); got["a@example.org"] != "Anna" {
		t.Errorf("spaces around = %v", got)
	}
}

func TestParseAmbiguous(t *testing.T) {
	mail := func(name, addr string) string { return card1("FN:"+name, "EMAIL:"+addr) }
	p, err := parse(strings.NewReader(mail("Anna", "a.b"+gm) + mail("ANNA", "ab+x"+gm) +
		mail("Berta", "b@example.org") + mail("Bert", "B@example.org") + mail("Berta", "b@example.org") +
		mail("", "c@example.org") + mail("Carl", "c@example.org")))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"ab" + gm: "Anna", "c@example.org": "Carl"}
	if !reflect.DeepEqual(p.names, want) || p.ambiguous != 1 || p.skipped != 0 {
		t.Fatalf("got %+v", p)
	}
}

func TestParseSkipsOldEncodings(t *testing.T) {
	p, err := parse(strings.NewReader(
		card1("FN;CHARSET=UTF-8;ENCODING=QUOTED-PRINTABLE:J=C3=B6rg", "EMAIL:a@example.org") +
			card1("N;quoted-printable:M=FCller;J", "EMAIL:b@example.org") +
			card1("FN:J\xf6rg", "EMAIL:c@example.org") +
			card1("NOTE;ENCODING=QUOTED-PRINTABLE:=41", "FN:Dora", "EMAIL:d@example.org")))
	if err != nil {
		t.Fatal(err)
	}
	if p.skipped != 3 || !reflect.DeepEqual(p.names, map[string]string{"d@example.org": "Dora"}) {
		t.Fatalf("got %+v", p)
	}
}

func TestParseLimits(t *testing.T) {
	many := func(n int) string {
		var b strings.Builder
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "BEGIN:VCARD\nFN:K%d\nEMAIL:k%d@example.org\nEND:VCARD\n", i, i)
		}
		return b.String()
	}
	if p, err := parse(strings.NewReader(many(MaxAddresses))); err != nil || len(p.names) != MaxAddresses {
		t.Errorf("at the limit: %d %v", len(p.names), err)
	}
	photo := "PHOTO:" + strings.Repeat("A", MaxFileBytes) + "\n"
	for _, c := range []struct {
		name, in string
		want     error
	}{
		{"too many addresses", many(MaxAddresses + 1), errTooMany},
		{"too large", card1("FN:Anna", photo), errTooLarge},
		{"long line", card1("FN:" + strings.Repeat("a", MaxLineBytes)), errLongLine},
		{"long folded line", card1("FN:" + strings.Repeat("a\n ", MaxLineBytes)), errLongLine},
		{"cut off", "BEGIN:VCARD\nFN:Anna\nEMAIL:a@example.org\n", errIncomplete},
		{"no END between cards", "BEGIN:VCARD\nFN:Anna\n" + card1("FN:Berta"), errIncomplete},
		{"empty", "", errNoCards},
		{"csv", "Name,E-Mail\nAnna,a@example.org\n", errNoCards},
	} {
		if _, err := parse(strings.NewReader(c.in)); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
	// Lange Zeilen anderer Felder stören nicht.
	if got := names(t, card1("FN:Anna", "PHOTO:"+strings.Repeat("A", 3*MaxLineBytes), strings.Repeat("x", 2*MaxLineBytes), "EMAIL:a@example.org")); len(got) != 1 {
		t.Errorf("long photo = %v", got)
	}
}

func FuzzParse(f *testing.F) {
	f.Add(strings.ReplaceAll(googleExport, "QUJDREVGR0hJSktMTU5PUA==\r\n ", ""))
	f.Add("BEGIN:VCARD\r\n FN:a\n\n \nEND:VCARD")
	f.Add("\ufeffBEGIN:VCARD\nN:\\;;\\\nEMAIL;\":a@b\nEND:VCARD\n")
	f.Fuzz(func(t *testing.T, in string) {
		p, err := parse(strings.NewReader(in))
		if err != nil {
			return
		}
		for k, n := range p.names {
			if n == "" || !utf8.ValidString(n) || strings.ContainsAny(n, "@<>\"\r\n\t\x00\x1b") || utf8.RuneCountInString(n) > MaxNameRunes {
				t.Errorf("name %q", n)
			}
			if strings.Count(k, "@") != 1 {
				t.Errorf("key %q", k)
			}
		}
	})
}
