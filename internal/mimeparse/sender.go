package mimeparse

import (
	"regexp"
	"strings"

	"github.com/KNUFFIXX/postkauz/internal/mailaddr"
)

// senderFields sind die Köpfe, deren Rückfall streng liest (brokenSenders).
// To und Cc bleiben beim alten Muster: Dort ginge sonst bei
// „a@example.org; b@example.org“ auch die erste Adresse verloren.
var senderFields = map[string]bool{"from": true, "sender": true, "reply-to": true}

var wholeAddrRe = regexp.MustCompile(`^` + addrRe.String() + `$`)

// brokenSenders liest Absender aus einem Kopf, den net/mail nicht versteht
// (A20 Teil 2 (b2)). Der alte Rückfall nahm je Teil die erste Adresse und
// machte aus `anna@example.org <x@evil.invalid>` eine Mail von Anna. Hier
// zählt nur, was als Adresse gemeint sein kann:
//
//   - Kommas in "…" und (…) trennen nicht; ein nicht geschlossenes Zeichen
//     gilt bis zum Ende. Klammern zählen verschachtelt.
//   - Steht in einem Teil ein „<“ außerhalb von geschlossenem "…" oder (…),
//     gilt der Inhalt nach dem letzten davon, und er muss ganz eine Adresse
//     sein.
//   - Ohne „<“ muss es genau eine Adresse sein, ohne Anführungszeichen und
//     ohne ein weiteres „@“.
//
// Was das nicht erfüllt, entfällt: lieber kein Absender als ein falscher.
func (m *Message) brokenSenders(field, v string) []Address {
	var out []Address
	commas, angles := scanSenders(v)
	start := 0
	for _, end := range append(commas, len(v)) {
		part, first := v[start:end], start
		start = end + 1
		last := -1
		for _, a := range angles {
			if a >= first && a < end {
				last = a - first
			}
		}
		addr := ""
		if last >= 0 {
			addr = part[last+1:]
			if i := strings.IndexByte(addr, '>'); i >= 0 {
				addr = addr[:i]
			}
			addr = strings.TrimSpace(addr)
			if len(addr) > 7 && strings.EqualFold(addr[:7], "mailto:") {
				addr = addr[7:]
			}
			if !wholeAddrRe.MatchString(addr) {
				continue
			}
		} else if addr = onlyAddr(part); addr == "" {
			continue
		}
		name := ""
		if i := strings.Index(part, "<"); i > 0 {
			name = strings.Trim(strings.TrimSpace(part[:i]), `"`)
		}
		out = append(out, Address{Name: m.decodeText(field, name), Address: addr})
	}
	return out
}

// onlyAddr ist die einzige Adresse eines Teils ohne „<“, sonst "".
func onlyAddr(part string) string {
	if strings.Contains(part, `"`) {
		return ""
	}
	all := addrRe.FindAllString(part, -1)
	if len(all) == 0 || strings.Count(part, "@") != len(all) {
		return ""
	}
	for _, a := range all[1:] {
		if mailaddr.Lower(a) != mailaddr.Lower(all[0]) {
			return ""
		}
	}
	return all[0]
}

// scanSenders findet in einem Absenderkopf die trennenden Kommas und die
// zählenden „<“ (beide aufsteigend).
func scanSenders(v string) (commas, angles []int) {
	for i := 0; i < len(v); i++ {
		switch v[i] {
		case ',':
			commas = append(commas, i)
		case '<':
			angles = append(angles, i)
		case '"', '(':
			end := closing(v, i)
			if end < 0 {
				// Offen bis zum Ende: Kommas trennen nicht mehr, ein „<“
				// zählt weiter.
				for k := i + 1; k < len(v); k++ {
					if v[k] == '<' {
						angles = append(angles, k)
					}
				}
				return commas, angles
			}
			i = end
		}
	}
	return commas, angles
}

// closing ist die Stelle des schließenden Zeichens zu v[i] ('"' oder '(',
// verschachtelt; „\“ maskiert das nächste Zeichen) oder -1.
func closing(v string, i int) int {
	quote, depth := v[i] == '"', 1
	for k := i + 1; k < len(v); k++ {
		switch c := v[k]; {
		case c == '\\':
			k++
		case quote && c == '"':
			return k
		case quote:
		case c == '(':
			depth++
		case c == ')':
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return -1
}
