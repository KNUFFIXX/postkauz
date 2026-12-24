package mailaddr

import (
	"strings"
	"unicode"
)

// Strict liest die Adresse aus einem Absender, wie ihn messages.from_addr
// führt („Name <adresse>“ oder nur die Adresse), und zwar streng (A20 Teil
// 2 (b)): Endet der Wert auf „>“, zählt der Teil nach dem letzten „<“, sonst
// der ganze Wert. Leer ist das Ergebnis, sobald etwas nicht eindeutig ist:
// ein weiteres „<“ davor, Leerraum, spitze oder runde Klammern,
// Anführungszeichen oder Komma in der Adresse, nicht genau ein „@“.
//
// Grund: Ein lokaler Teil in Anführungszeichen darf fast alles enthalten.
// `"x <anna@example.org>"@evil.invalid` steht als
// `x <anna@example.org>@evil.invalid` in der Datenbank; wer dort nur die
// erste Adresse in spitzen Klammern sucht, hält die Mail für eine von Anna.
// Die Schreibweise bleibt, wie sie im Kopf steht.
func Strict(from string) string {
	addr := from
	if strings.HasSuffix(from, ">") {
		i := strings.LastIndexByte(from, '<')
		if i < 0 || strings.IndexByte(from[:i], '<') >= 0 {
			return ""
		}
		addr = from[i+1 : len(from)-1]
	}
	if !Plain(addr) {
		return ""
	}
	return addr
}

// Plain meldet, ob s nur eine einzelne, schlichte Adresse ist: genau ein
// „@“ mit Text davor und danach, ohne Leerraum, Steuerzeichen und
// unsichtbare Zeichen, Klammern, Anführungszeichen und Komma.
func Plain(s string) bool {
	i := strings.IndexByte(s, '@')
	if i <= 0 || i == len(s)-1 || strings.IndexByte(s[i+1:], '@') >= 0 {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || strings.ContainsRune(`<>()",`, r)
	})
}
