// Package timefmt formatiert Zeitpunkte für Ausgaben (A15 Teil 1,
// [output] time_zone). Gespeichert, verglichen und gehasht wird weiter UTC;
// dieses Paket betrifft nur, was CLI (Text und --json) und MCP zeigen.
//
// Ohne eingestellte Zone (Schlüssel fehlt oder "UTC") bleibt jede Stelle
// Byte für Byte, wie sie vor A15 war: JSON und MCP mit dem Zeitpunkt, wie
// ihn der Aufrufer übergibt (meist UTC, „Z“), der Text der CLI in der Zeit
// des Rechners. Mit Zone nehmen alle Ausgaben diese Zone.
//
// Die Zone gilt für den ganzen Prozess (eine Konfiguration je Prozess);
// gesetzt wird sie einmal beim Start (internal/cli) aus der Konfiguration.
// Das Paket drafts kennt die Konfiguration nicht und bekommt die Zone als
// Feld von drafts.Service; es benutzt die Funktionen mit ausdrücklicher Zone
// (In, FormatIn).
package timefmt

import (
	"sync/atomic"
	"time"
)

var zone atomic.Pointer[time.Location]

// SetZone stellt die Zone der Ausgaben ein; nil = keine (Verhalten vor A15).
func SetZone(loc *time.Location) {
	zone.Store(loc)
}

// Zone ist die eingestellte Zone der Ausgaben (nil = keine).
func Zone() *time.Location { return zone.Load() }

// In liefert t in der Zone loc; bei loc == nil unverändert.
func In(loc *time.Location, t time.Time) time.Time {
	if loc == nil {
		return t
	}
	return t.In(loc)
}

// Out liefert t in der eingestellten Zone; ohne Zone unverändert.
func Out(t time.Time) time.Time { return In(Zone(), t) }

// RFC3339 ist t als RFC 3339 für JSON und MCP in der eingestellten Zone;
// ohne Zone t.Format(time.RFC3339) wie bisher. Nullzeit = "".
func RFC3339(t time.Time) string { return RFC3339In(Zone(), t) }

// RFC3339In ist RFC3339 mit ausdrücklicher Zone (nil = unverändert).
func RFC3339In(loc *time.Location, t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return In(loc, t).Format(time.RFC3339)
}

// Format ist t.Format(layout) in der eingestellten Zone; ohne Zone wie
// übergeben (der Aufrufer behält sein bisheriges .UTC()).
func Format(t time.Time, layout string) string { return Out(t).Format(layout) }

// FormatIn ist Format mit ausdrücklicher Zone (nil = unverändert).
func FormatIn(loc *time.Location, t time.Time, layout string) string {
	return In(loc, t).Format(layout)
}

// Text liefert t für den Text der CLI: in der eingestellten Zone, ohne Zone
// in der Zeit des Rechners (t.Local(), wie bisher).
func Text(t time.Time) time.Time {
	if l := Zone(); l != nil {
		return t.In(l)
	}
	return t.Local()
}

// UTCText ist ein Zeitpunkt in Texten, die bisher „2006-01-02 15:04 UTC“
// schrieben: ohne Zone genau so (in UTC), mit Zone „2006-01-02 15:04
// +01:00“ in der eingestellten Zone.
func UTCText(t time.Time) string {
	if l := Zone(); l != nil {
		return t.In(l).Format("2006-01-02 15:04 -07:00")
	}
	return StoredText(t)
}

// StoredText ist ein Zeitpunkt in einem Text, der gespeichert wird (etwa
// accounts.last_error): immer UTC, gleich welche Zone eingestellt ist (A17
// Teil 5 (c)).
func StoredText(t time.Time) string { return t.UTC().Format("2006-01-02 15:04 UTC") }

// ReformatRFC3339 liest einen gespeicherten RFC-3339-Text (etwa
// push_attempt.failed_at) und gibt ihn in der Zone loc aus; bei loc == nil
// oder unlesbarem Text unverändert (der gespeicherte Wert bleibt UTC).
func ReformatRFC3339(loc *time.Location, s string) string {
	if loc == nil || s == "" {
		return s
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return t.In(loc).Format(time.RFC3339)
}
