// Package fspath vergleicht Pfade für Sperren: aufgelöst und ohne
// Groß-/Kleinschreibung (Anhang-Sperre in internal/compose, geschützter
// Ordner in internal/export).
package fspath

import (
	"path/filepath"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// foldCaser faltet nach Unicode (zustandslos, nebenläufig nutzbar).
var foldCaser = cases.Fold()

// Fold vergleicht ohne Groß-/Kleinschreibung in Unicode-NFC
// („Passwörter“ in NFD ist derselbe Name). Unicode-Faltung statt
// strings.ToLower (Nachbesserung A08, Punkt 6): auch Sonderfälle wie
// „ẞ“/„ß“ → „ss“ oder das Kelvin-Zeichen gelten als gleich; das sperrt
// höchstens mehr. Die Faltung erhält keine Normalform, daher danach erneut
// NFC.
func Fold(s string) string {
	return norm.NFC.String(foldCaser.String(norm.NFC.String(s)))
}

// Resolve löst Symlinks in einem absoluten Pfad auf, auch wenn er (noch)
// nicht existiert: dann im nächsten vorhandenen Ordner darüber (A20 Teil 4).
// Sonst griffe eine Regel nicht für einen Ordner, der erst nach dem Start
// entsteht, wenn der Datenordner hinter einem Symlink liegt.
func Resolve(p string) string {
	p = filepath.Clean(p)
	rest := ""
	for dir := p; ; {
		if r, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(r, rest)
		}
		up := filepath.Dir(dir)
		if up == dir {
			return p
		}
		rest, dir = filepath.Join(filepath.Base(dir), rest), up
	}
}

// Within meldet, ob p in dir liegt oder dir ist; beide Pfade absolut, sie
// werden vorher aufgelöst.
func Within(dir, p string) bool { return WithinClean(Resolve(dir), Resolve(p)) }

// WithinClean ist Within für schon aufgelöste Pfade, ohne
// Groß-/Kleinschreibung (Windows und macOS unterscheiden sie nicht; auf
// Linux sperrt das höchstens mehr).
func WithinClean(dir, p string) bool {
	d, q := Fold(filepath.Clean(dir)), Fold(filepath.Clean(p))
	if d == q {
		return true
	}
	sep := string(filepath.Separator)
	if !strings.HasSuffix(d, sep) {
		d += sep
	}
	return strings.HasPrefix(q, d)
}
