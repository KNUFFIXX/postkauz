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
//     sein. Steht nach einem früheren „<“ etwas anderes mit „@“, ist offen,
//     welche Adresse gemeint ist. Der Inhalt endet am nächsten zählenden
//     „<“ oder „>“ oder mit dem Teil; Text hinter einer inneren Klammer
//     zählt mit (`<x <anna@example.org>@evil.invalid>`).
//   - Ist ein "…" oder (…) nie geschlossen, darf im ganzen Teil nur eine
//     Adresse stehen.
//   - Ohne „<“ muss es genau eine Adresse sein, ohne Anführungszeichen und
//     ohne ein weiteres „@“.
//
// Was das nicht erfüllt, entfällt: lieber kein Absender als ein falscher.
func (m *Message) brokenSenders(field, v string) []Address {
	var out []Address
	commas, marks, open := scanSenders(v)
	start := 0
	for _, end := range append(commas, len(v)) {
		part := v[start:end]
		start = end + 1
		if open < end && onlyAddr(strings.ReplaceAll(part, `"`, " ")) == "" {
			continue // offen, was noch zum Text gehört
		}
		var inner []string
		addr, depth := "", 0
		for len(marks) > 0 && marks[0] < end {
			a, stop := marks[0], end
			if marks = marks[1:]; len(marks) > 0 {
				stop = min(stop, marks[0])
			}
			s := inAngle(v[a+1 : stop])
			if v[a] == '<' {
				addr, depth = s, depth+1
			} else {
				depth = max(depth-1, 0)
			}
			if depth > 0 {
				inner = append(inner, s) // auch Text hinter einer inneren Klammer
			}
		}
		if len(inner) > 0 {
			if !wholeAddrRe.MatchString(addr) || !sameAddr(inner, addr) {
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

// inAngle ist der Inhalt einer spitzen Klammer ohne Leerraum am Rand und
// ohne „mailto:“.
func inAngle(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 7 && strings.EqualFold(s[:7], "mailto:") {
		s = s[7:]
	}
	return s
}

// sameAddr meldet, ob jeder Eintrag mit „@“ dieselbe Adresse ist wie addr.
func sameAddr(inner []string, addr string) bool {
	for _, s := range inner {
		if strings.Contains(s, "@") && mailaddr.Lower(s) != mailaddr.Lower(addr) {
			return false
		}
	}
	return true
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
// zählenden „<“ und „>“ (beide aufsteigend); open ist die Stelle des nie
// geschlossenen Zeichens, sonst len(v). Der Aufwand muss linear
// bleiben, auch in brokenSenders: Der Kopf kommt von Fremden und darf bis
// 1 MiB lang sein.
func scanSenders(v string) (commas, marks []int, open int) {
	for i := 0; i < len(v); i++ {
		switch v[i] {
		case ',':
			commas = append(commas, i)
		case '<', '>':
			marks = append(marks, i)
		case '"', '(':
			end := closing(v, i)
			if end < 0 {
				// Offen bis zum Ende: Kommas trennen nicht mehr, „<“ und
				// „>“ zählen weiter.
				for k := i + 1; k < len(v); k++ {
					if v[k] == '<' || v[k] == '>' {
						marks = append(marks, k)
					}
				}
				return commas, marks, i
			}
			i = end
		}
	}
	return commas, marks, len(v)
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
