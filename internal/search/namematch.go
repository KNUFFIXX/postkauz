package search

import "strings"

// NameMatcher prüft, ob ein Kontaktname den Wert von from: enthält (A20
// Teil 3 (a)): der ganze Wert als Teilstück des Namens, gefaltet wie im
// Wortindex oder wie im Trigram-Index („Müller“, „mueller“ und „muller“
// treffen damit wie bei den Mails selbst).
type NameMatcher struct{ text, tri string }

// FoldedName ist ein Name in beiden Faltungen; einmal gebildet, lässt er
// sich gegen viele Werte prüfen.
type FoldedName struct{ text, tri string }

// FoldName faltet einen Namen für NameMatcher.Match.
func FoldName(name string) FoldedName {
	return FoldedName{text: FoldText(name), tri: FoldTrigramText(name)}
}

// NewNameMatcher liefert nil für Werte unter 3 Zeichen (dieselbe Grenze wie
// bei der Teilwortsuche, trigramLen).
func NewNameMatcher(value string) *NameMatcher {
	if trigramLen(value) < 3 {
		return nil
	}
	return &NameMatcher{text: FoldText(value), tri: FoldTrigramText(value)}
}

// Match meldet, ob der Name den Wert enthält.
func (m *NameMatcher) Match(n FoldedName) bool {
	return (m.text != "" && strings.Contains(n.text, m.text)) || (m.tri != "" && strings.Contains(n.tri, m.tri))
}
