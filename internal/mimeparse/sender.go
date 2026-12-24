package mimeparse

import (
	"net/mail"
	"regexp"
	"strings"
)

// senderFields sind die Köpfe, deren Rückfall streng liest (brokenSenders).
// To und Cc bleiben beim alten Muster: Dort ginge sonst bei
// „a@example.org; b@example.org“ auch die erste Adresse verloren.
var senderFields = map[string]bool{"from": true, "sender": true, "reply-to": true}

// Formen des Rückfalls. Jede beschreibt den ganzen Kopf (oder den ganzen
// Teil einer Liste); Gruppe 1 ist der Name, Gruppe 2 die Adresse.
var (
	senderAddr = `(` + addrRe.String() + `)`
	// Das einzige „@“ gehört zur Adresse direkt hinter einem „<“. Dahinter
	// darf weder eine zweite spitze Klammer noch das Ende von "…", (…) oder
	// einer Gruppe folgen: Dann stand die Adresse nur im Namen
	// (`"Anna <anna@example.org>" <MAILER-DAEMON>`).
	angleRe = regexp.MustCompile(`(?s)^([^@]*)<\s*(?i:mailto:)?` + senderAddr + `\s*(?:>(?:[^@<:)"\\]|\([^()@\\]*\))*)?$`)
	// Das einzige „@“ gehört zu einer Adresse ohne „<“; dahinter steht
	// höchstens ein Kommentar. Davor kein „.“, „)“ oder „"“: Dort ginge der
	// lokale Teil weiter (`x.(c)anna@example.org`).
	bareRe = regexp.MustCompile(`(?s)^((?:[^@]*[^@.)"\s]\s)?\s*)` + senderAddr + `\s*(?:\([^()@]*\)?)?[\s;,.]*$`)
	// „@“ auch im Namen, aber nichts darin, was trennt oder schützt.
	atNameRe = regexp.MustCompile(`(?s)^([^"(),;:<>\\]*)<\s*(?i:mailto:)?` + senderAddr + `\s*>\s*$`)
	// Ein Teil einer Liste.
	partRe = regexp.MustCompile(`(?s)^\s*("[^"@<>()\\]*"|[^"@<>()\\]*)\s*<+\s*` + senderAddr + `\s*>+\s*$`)
	textRe = regexp.MustCompile(`^[^"@<>()\\]*$`)
	// Ein kodiertes Wort mit „@“ und Trennzeichen: Es ist ein Name, die
	// Listenform und net/mail läsen eine Adresse heraus
	// (`=?utf-8?Q?x_,anna@example.org,_y?= <x@evil.invalid>`).
	encodedRe = regexp.MustCompile(`=\?[^?\s]+\?[bBqQ]\?[^?]*(?:@[^?]*[,;:<>]|[,;:<>][^?]*@)`)
	soloRe    = regexp.MustCompile(`^()\s*` + senderAddr + `\s*$`)
)

// brokenSenders liest Absender aus einem Kopf, den net/mail nicht versteht
// (A20 Teil 2 (b2)). Der alte Rückfall nahm je Teil die erste Adresse und
// machte aus `anna@example.org <x@evil.invalid>` eine Mail von Anna.
//
// Meist stören nur rohe Umlaute (Latin-1). Deshalb liest zuerst net/mail den
// Kopf noch einmal, nachdem sie in UTF-8 umgesetzt sind; "…", (…) und
// Kommas deutet damit ein Leser, der die Vorschrift kennt. Lehnt er wieder
// ab, ist nicht sicher, was zu "…", (…) und <…> gehört: ein einzelnes „"“ im
// Namen verschiebt alle Paare. Dann gelten nur noch die Formen oben, jede für
// den ganzen Kopf:
//
//  1. Der Kopf enthält ein einziges „@“ (angleRe, bareRe).
//  2. Ein „@“ steht auch im Namen, der aber weder „"“, Klammern, Komma,
//     Semikolon noch „\“ enthält, und der Kopf endet mit <Adresse>.
//  3. Mehrere Absender, jeder Teil in der Form `Name <Adresse>`,
//     `"Name" <Adresse>` oder nur die Adresse; „"“ und Klammern sonst nirgends.
//     Teile ohne „@“ zählen nicht.
//
// Alles andere ergibt keinen Absender: lieber keiner als ein falscher. Der
// Aufwand muss linear bleiben, der Kopf kommt von Fremden und darf bis
// 1 MiB lang sein.
func (m *Message) brokenSenders(field, v string) []Address {
	if encodedRe.MatchString(v) {
		return nil
	}
	v, _ = fixUTF8(v)
	p := mail.AddressParser{WordDecoder: wordDecoder}
	if list, err := p.ParseList(v); err == nil {
		out := make([]Address, 0, len(list))
		for _, a := range list {
			out = append(out, Address{Name: a.Name, Address: a.Address})
		}
		return out
	}
	for _, re := range []*regexp.Regexp{angleRe, bareRe, atNameRe} {
		if a := m.sender(field, re.FindStringSubmatch(v)); a != nil {
			return []Address{*a}
		}
	}
	var out []Address
	for _, part := range strings.Split(v, ",") {
		if textRe.MatchString(part) {
			continue
		}
		g := partRe.FindStringSubmatch(part)
		if g == nil {
			g = soloRe.FindStringSubmatch(part)
		}
		a := m.sender(field, g)
		if a == nil {
			return nil
		}
		out = append(out, *a)
	}
	return out
}

// sender macht aus den Gruppen einer Form einen Absender, sonst nil. Eine
// Adresse, die mit einem Punkt beginnt oder endet, geht dort wohl weiter
// (`x .anna@example.org`).
func (m *Message) sender(field string, g []string) *Address {
	if g == nil || strings.HasPrefix(g[2], ".") || strings.HasSuffix(g[2], ".") {
		return nil
	}
	name := strings.Trim(strings.TrimSpace(g[1]), `"<`)
	return &Address{Name: m.decodeText(field, strings.TrimSpace(name)), Address: g[2]}
}
