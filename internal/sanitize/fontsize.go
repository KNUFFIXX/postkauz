package sanitize

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// Schriftgröße (A19): font-size wird in CSS vererbt, und ein Kindelement
// darf sie neu setzen. Der verbreitete Baukasten MJML nutzt das:
// font-size:0px an der Tabellenzelle, darin Text mit 13 px und mehr. Eine zu
// kleine Größe versteckt deshalb nur den Text, der sie erbt (ctx.tiny), nicht
// den ganzen Teilbaum wie display:none.
//
// Aufheben ist die enge Ausnahme (raisesSize): nur eine eindeutig lesbare
// Größe im style-Attribut des Elements selbst, und nur, wenn keine andere
// Angabe am Element und keine passende Stilregel dagegenspricht. Im Zweifel
// bleibt der Text versteckt; das ist Absicht (docs/sicherheit.md
// Abschnitt 7).

// Grenzen für „zu klein": höchstens 2 Pixel (bzw. 0,125 em, 12,5 %).
const (
	tinyPx  = 2
	tinyEm  = 0.125
	tinyPct = 12.5
)

var (
	// zeroSizeRE: die Zahl 0 mit beliebiger Einheit (nur Buchstaben oder %).
	// „0\9" und „0 !ie" gehören nicht dazu (im Browser ungültig).
	zeroSizeRE = regexp.MustCompile(`^[+-]?(?:0+(?:\.0*)?|\.0+)(?:[a-z]+|%)$`)
	// legibleSizeRE: die streng lesbare Form einer Größe.
	legibleSizeRE = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?)(px|pt|pc|mm|cm|in)$`)
	// plainDeclRE: ein Stück zwischen zwei „;" eines einfach gebauten
	// style-Attributs (leer oder name:wert, Positivliste; A19 Teil 1 (b) 4).
	// Leerraum in Anführungszeichen ist nur das Leerzeichen: Ein
	// Zeilenumbruch dort beendet die Zeichenkette im Browser.
	plainDeclRE = regexp.MustCompile(`^[ \t\r\n]*(?:[a-zA-Z-]+[ \t\r\n]*:(?:[a-zA-Z0-9 \t\r\n.,#%/+_:!-]` +
		`|"[a-zA-Z0-9 .,_-]*"|'[a-zA-Z0-9 .,_-]*'` +
		`|\([a-zA-Z0-9 \t\r\n.,#%/+_:?&=~@-]*\)` +
		`|\("[a-zA-Z0-9 .,#%/+_:?&=~@-]*"\)|\('[a-zA-Z0-9 .,#%/+_:?&=~@-]*'\))*)?$`)
)

var legibleSizeWords = set("xx-small", "x-small", "small", "medium", "large", "x-large", "xx-large", "xxx-large")

// pxPer rechnet absolute Einheiten in Pixel um.
var pxPer = map[string]float64{"px": 1, "pt": 96.0 / 72, "pc": 16, "mm": 96 / 25.4, "cm": 96 / 2.54, "in": 96}

// tinySize: Schriftgröße, bei der niemand den Text liest.
func tinySize(v string) bool {
	return tinyLength(v, tinyPx, tinyEm, tinyPct) || zeroSizeRE.MatchString(v)
}

// legibleSize: eindeutig lesbare Schriftgröße (absolute Einheit, mehr als
// 2 px, oder ein Größenwort). Relative Größen, calc(), var(), Zahlen ohne
// Einheit und alles Unbekannte sind es nicht.
func legibleSize(v string) bool {
	if legibleSizeWords[v] {
		return true
	}
	m := legibleSizeRE.FindStringSubmatch(v)
	if m == nil || tinySize(v) {
		return false
	}
	f, err := strconv.ParseFloat(m[1], 64)
	return err == nil && f*pxPer[m[2]] > tinyPx
}

// fontShorthandTiny: Die Kurzform font: setzt eine zu kleine Größe
// (font:0/0 a). Die Größe ist das erste Wort, das mit einer Zahl beginnt und
// eine Einheit hat oder 0 ist; Wörter, Gewichte (350) und Winkel (10deg)
// davor werden übergangen. Ohne Schriftfamilie dahinter ist die Angabe im
// Browser ungültig und zählt nicht.
func fontShorthandTiny(v string) bool {
	words := fontWords(v)
	for i, w := range words {
		size, _, _ := strings.Cut(w, "/")
		num, unit := splitLength(size)
		switch {
		case math.IsNaN(num), unit == "" && num != 0, angleUnits[unit]:
			continue
		}
		return tinySize(size) && i+1 < len(words) && startsFamily(words[i+1])
	}
	return false
}

var angleUnits = set("deg", "grad", "rad", "turn")

// startsFamily: Das Wort kann eine Schriftfamilie beginnen (Name,
// Zeichenkette oder var(…)).
func startsFamily(w string) bool {
	c := w[0]
	return c >= 'a' && c <= 'z' || c >= utf8.RuneSelf || strings.IndexByte(`"'-_\`, c) >= 0
}

// fontWords zerlegt den Wert von font: an Leerraum. Klammern und
// Zeichenketten bleiben ganz, eine Zeichenkette beginnt ein neues Wort
// (font:0/0"a"), und Größe und Zeilenhöhe bilden auch mit Leerraum um das
// „/" ein Wort.
func fontWords(v string) []string {
	var words []string
	var cur strings.Builder
	depth := 0
	var quote byte
	flush := func() {
		if cur.Len() > 0 {
			words = append(words, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(v); i++ {
		ch := v[i]
		switch {
		case quote != 0:
			if ch == quote {
				quote = 0
			}
		case ch == '"' || ch == '\'':
			if depth == 0 {
				flush()
			}
			quote = ch
		case ch == '(':
			depth++
		case ch == ')':
			depth = max(depth-1, 0)
		case depth == 0 && isSpaceByte(ch):
			flush()
			continue
		}
		cur.WriteByte(ch)
	}
	flush()
	joined := words[:0]
	for _, w := range words {
		if n := len(joined); n > 0 && (w[0] == '/' || strings.HasSuffix(joined[n-1], "/")) {
			joined[n-1] += w
			continue
		}
		joined = append(joined, w)
	}
	return joined
}

// raisesSize: n setzt in seinem style-Attribut eine eindeutig lesbare
// Schriftgröße und hebt damit eine geerbte zu kleine auf. d sind alle
// Angaben am Element (Stilregeln und style).
func raisesSize(n *html.Node, d decls) bool {
	st, ok := attr(n, "style")
	if !ok || d.noLift || strings.Contains(st, "/*") {
		return false
	}
	if _, own := parseDecls(st).m["font-size"]; !own {
		return false
	}
	for piece := range strings.SplitSeq(st, ";") {
		if !plainDeclRE.MatchString(piece) {
			return false
		}
	}
	return true
}
