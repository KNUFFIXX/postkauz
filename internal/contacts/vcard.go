package contacts

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/KNUFFIXX/postkauz/internal/mailaddr"
	"github.com/KNUFFIXX/postkauz/internal/sanitize"
)

// Grenzen der Kontaktdatei (A20 Teil 1 (e)). Darüber gilt sie als nicht
// lesbar.
const (
	MaxFileBytes = 50 << 20
	MaxAddresses = 50000
	MaxLineBytes = 64 << 10
	MaxNameRunes = 80
)

// Fehlerarten einer Datei, die sich nicht lesen lässt. Sie stehen in Log und
// doctor und enthalten nie Inhalt oder Pfad.
var (
	errTooLarge   = errors.New("too_large")
	errTooMany    = errors.New("too_many_addresses")
	errLongLine   = errors.New("line_too_long")
	errIncomplete = errors.New("incomplete_card")
	errNoCards    = errors.New("no_cards")
)

// parsed ist der Inhalt einer Kontaktdatei: nur Namen je Adressschlüssel und
// Zahlen.
type parsed struct {
	names     map[string]string // mailaddr.Key -> Anzeigename
	ambiguous int
	skipped   int
}

// parse liest vCard 3.0 und 4.0 zeilenweise. Gehalten werden nur FN, N, ORG
// und EMAIL der gerade offenen Karte; Fotos, Notizen, Telefonnummern und
// Anschriften laufen durch, ohne im Speicher zu bleiben.
func parse(r io.Reader) (parsed, error) {
	p := parsed{names: map[string]string{}}
	ambiguous := map[string]bool{}
	var (
		c     card
		open  bool
		cards int
		addrs int
	)
	lr := newLineReader(io.LimitReader(r, MaxFileBytes+1))
	for {
		line, ok, err := lr.next()
		if err != nil {
			return parsed{}, err
		}
		if !ok {
			break
		}
		name, params, value, ok := splitLine(line)
		if !ok {
			continue
		}
		switch name {
		case "BEGIN":
			if !strings.EqualFold(strings.TrimSpace(value), "VCARD") {
				continue
			}
			if open {
				return parsed{}, errIncomplete // die vorige Karte endet nicht
			}
			open, c = true, card{}
			cards++
			continue
		case "END":
			if !open || !strings.EqualFold(strings.TrimSpace(value), "VCARD") {
				continue
			}
			open = false
			if c.unreadable() {
				p.skipped++
				continue
			}
			display := c.display()
			for _, a := range c.emails {
				if display == "" {
					break
				}
				k := mailaddr.Key(a)
				if prev, dup := p.names[k]; !dup {
					if !ambiguous[k] {
						p.names[k] = display
					}
				} else if !strings.EqualFold(prev, display) {
					// Dieselbe Adresse unter zwei Namen: Welcher stimmt, weiß
					// hier niemand, also keiner.
					delete(p.names, k)
					ambiguous[k] = true
				}
			}
			continue
		}
		if open && c.add(name, params, value) {
			if addrs++; addrs > MaxAddresses {
				return parsed{}, errTooMany
			}
		}
	}
	switch {
	case lr.n > MaxFileBytes:
		return parsed{}, errTooLarge
	case open:
		return parsed{}, errIncomplete
	case cards == 0:
		return parsed{}, errNoCards
	}
	p.ambiguous = len(ambiguous)
	return p, nil
}

// card sammelt die gelesenen Felder einer Karte.
type card struct {
	fn, n, org  string
	bad, badOrg bool // Name in einer Kodierung, die hier nicht gelesen wird
	emails      []string
}

// add übernimmt ein Feld; true, wenn es eine Adresse war.
func (c *card) add(name string, params []string, value string) bool {
	coded := quotedPrintable(params) || !utf8.ValidString(value)
	switch name {
	case "FN":
		c.bad = c.bad || coded
		if c.fn == "" && !coded {
			c.fn = cleanName(unescape(value))
		}
	case "N":
		c.bad = c.bad || coded
		if c.n == "" && !coded {
			f := splitUnescaped(value, ';') // Nachname;Vorname;…
			for len(f) < 2 {
				f = append(f, "")
			}
			c.n = cleanName(unescape(f[1]) + " " + unescape(f[0]))
		}
	case "ORG":
		c.badOrg = c.badOrg || coded
		if c.org == "" && !coded {
			c.org = cleanName(unescape(splitUnescaped(value, ';')[0]))
		}
	case "EMAIL":
		if a := strings.TrimSpace(unescape(value)); !coded && mailaddr.Plain(a) {
			c.emails = append(c.emails, a)
			return true
		}
	}
	return false
}

// unreadable: Der Name steht in einer Kodierung von vCard 2.1
// (quoted-printable) oder ist kein UTF-8. Die Karte wird übersprungen und
// gezählt, statt einen verstümmelten Namen zu zeigen.
func (c *card) unreadable() bool {
	return c.bad || (c.badOrg && c.fn == "" && c.n == "")
}

// display ist der Name der Karte: FN, sonst Vorname Nachname, sonst die
// Firma. Ein „@“ im Namen macht die Karte namenlos: Ein Name in Form einer
// Adresse könnte eine andere Adresse vortäuschen.
func (c *card) display() string {
	name := c.fn
	if name == "" {
		name = c.n
	}
	if name == "" {
		name = c.org
	}
	if strings.ContainsRune(name, '@') {
		return ""
	}
	return name
}

// cleanName macht aus einem Feld einen einzeiligen Namen: ohne unsichtbare
// Zeichen und Steuerzeichen, ohne U+FFFD und ohne < > ", Leerraum
// zusammengefasst, höchstens MaxNameRunes Zeichen. Die Unicode-Form wird
// vereinheitlicht (NFC), damit „ü“ in zwei Karten derselbe Name ist.
func cleanName(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), r == utf8.RuneError, r == '<', r == '>', r == '"':
			return -1
		case r == '\u2800', r == '\u115f', r == '\u1160', r == '\u3164', r == '\uffa0':
			return ' ' // Leerzeichen, die Unicode als Zeichen führt
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(norm.NFC.String(sanitize.Text(s))), " ")
	if r := []rune(s); len(r) > MaxNameRunes {
		s = strings.TrimSpace(string(r[:MaxNameRunes]))
	}
	return s
}

// quotedPrintable erkennt ENCODING=QUOTED-PRINTABLE und die Kurzform aus
// vCard 2.1.
func quotedPrintable(params []string) bool {
	for _, p := range params {
		if i := strings.IndexByte(p, '='); i >= 0 {
			if !strings.EqualFold(strings.TrimSpace(p[:i]), "ENCODING") {
				continue
			}
			p = p[i+1:]
		}
		if strings.EqualFold(strings.Trim(strings.TrimSpace(p), `"`), "QUOTED-PRINTABLE") {
			return true
		}
	}
	return false
}

// splitLine zerlegt eine entfaltete Zeile in Feldnamen (groß, ohne
// Gruppenvorsatz), Parameter und Wert. In Anführungszeichen trennen „:“ und
// „;“ nicht.
func splitLine(line []byte) (name string, params []string, value string, ok bool) {
	quoted, start := false, 0
	var head []string
	for i := 0; i < len(line); i++ {
		switch b := line[i]; {
		case b == '"':
			quoted = !quoted
		case quoted:
		case b == ';':
			head = append(head, string(line[start:i]))
			start = i + 1
		case b == ':':
			head = append(head, string(line[start:i]))
			name = fieldName(head[0])
			return name, head[1:], string(line[i+1:]), name != ""
		}
	}
	return "", nil, "", false
}

// fieldName ist der Feldname in Großbuchstaben ohne Gruppe („item1.EMAIL“).
func fieldName(s string) string {
	if i := strings.LastIndexByte(s, '.'); i >= 0 {
		s = s[i+1:]
	}
	return strings.ToUpper(strings.TrimSpace(s))
}

// unescape löst die Maskierungen von vCard auf (\n, \, \; \: \\).
func unescape(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n', 'N':
				b.WriteByte('\n')
				i++
				continue
			case ',', ';', ':', '\\':
				b.WriteByte(s[i+1])
				i++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// splitUnescaped trennt an sep, außer hinter einem „\“; die Maskierung bleibt
// stehen (unescape).
func splitUnescaped(s string, sep byte) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case sep:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// wanted sind die Felder, deren Zeilen gehalten werden.
var wanted = map[string]bool{"BEGIN": true, "END": true, "FN": true, "N": true, "ORG": true, "EMAIL": true}

// lineReader liefert entfaltete Zeilen der gelesenen Felder. Zeilen anderer
// Felder verwirft er schon beim Lesen, auch wenn sie Megabytes lang sind.
type lineReader struct {
	r     *bufio.Reader
	n     int64 // gelesene Bytes
	first bool
}

func newLineReader(r io.Reader) *lineReader {
	return &lineReader{r: bufio.NewReaderSize(r, 16<<10), first: true}
}

// next liefert die nächste gewünschte Zeile; ok=false am Dateiende.
func (l *lineReader) next() (line []byte, ok bool, err error) {
	if l.first {
		l.first = false
		if b, _ := l.r.Peek(3); bytes.Equal(b, []byte("\xef\xbb\xbf")) {
			_, _ = l.r.Discard(3)
			l.n += 3
		}
	}
	for {
		var buf []byte
		state := undecided
		any := false
		for {
			more, err := l.physical(&buf, &state, &any)
			if err != nil {
				return nil, false, err
			}
			if !more {
				break
			}
			// Fortsetzung: Die nächste Zeile beginnt mit Leerzeichen oder Tab.
			b, _ := l.r.Peek(1)
			if len(b) == 0 || (b[0] != ' ' && b[0] != '\t') {
				break
			}
			_, _ = l.r.Discard(1)
			l.n++
		}
		if !any {
			return nil, false, nil
		}
		if state != drop && len(buf) > 0 {
			return buf, true, nil
		}
	}
}

type lineState int

const (
	undecided lineState = iota // Feldname noch nicht zu Ende gelesen
	keep
	drop
)

// physical hängt eine Zeile der Datei (ohne Zeilenende) an buf an, solange
// das Feld gebraucht wird. more=false am Dateiende.
func (l *lineReader) physical(buf *[]byte, state *lineState, any *bool) (more bool, err error) {
	for {
		b, err := l.r.ReadSlice('\n')
		l.n += int64(len(b))
		if len(b) > 0 {
			*any = true
		}
		done := err == nil
		if done {
			b = b[:len(b)-1]
		}
		if *state != drop {
			*buf = append(*buf, b...)
			if done || errors.Is(err, io.EOF) {
				*buf = bytes.TrimSuffix(*buf, []byte("\r"))
			}
			if *state == undecided {
				if i := bytes.IndexAny(*buf, ":;"); i >= 0 {
					*state = drop
					if wanted[fieldName(string((*buf)[:i]))] {
						*state = keep
					}
				}
			}
			switch {
			case *state == drop:
				*buf = nil
			case len(*buf) > MaxLineBytes && *state == keep:
				return false, errLongLine
			case len(*buf) > MaxLineBytes:
				*state, *buf = drop, nil // kein Feldname in 64 KB
			}
		}
		switch {
		case done:
			return true, nil
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case errors.Is(err, io.EOF):
			return false, nil
		}
		return false, err
	}
}
