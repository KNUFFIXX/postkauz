package cli

import (
	"strings"

	"github.com/KNUFFIXX/postkauz/internal/mailaddr"
)

// contactMark steht in der Textausgabe hinter der Adresse eines Absenders,
// der unter dem Namen aus den Kontakten des Betreibers erscheint (A20).
const contactMark = " [contact]"

// noMark macht aus eckigen Klammern runde, damit ein Absender die Marke nicht
// nachahmen kann; auch die breiten Formen, die sich im Terminal kaum
// unterscheiden.
var noMark = strings.NewReplacer("[", "(", "]", ")", "［", "(", "］", ")")

// senderText ist ein Absender in search, mailbox overview und thread. Mit
// Kontakt: „Kontaktname <adresse> [contact]“; die Adresse steht immer ganz
// da, max (0 = keine Grenze) kürzt nur den Namen. Ohne Kontakt der Absender
// selbst; marks sagt, ob die Marke in dieser Ausgabe vorkommen kann, dann
// ohne eckige Klammern. Ohne Kontaktdatei bleibt die Ausgabe wie vor A20.
func senderText(from, contact string, marks bool, max int) string {
	if addr := mailaddr.Strict(from); contact != "" && addr != "" {
		return limit(contact, max) + " <" + termLine(addr) + ">" + contactMark
	}
	if marks {
		from = noMark.Replace(from)
	}
	return limit(from, max)
}

func limit(s string, max int) string {
	if max <= 0 {
		return termLine(s)
	}
	return cut(s, max)
}
