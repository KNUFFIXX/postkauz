package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/config"
	"github.com/KNUFFIXX/postkauz/internal/timefmt"
)

// DoctorBusy zeigt, wie oft in den letzten 7 Tagen die Schreibsperre der
// Datenbank belegt war (A17 Teil 4 (b)). Quelle ist das Log, weil die
// Datenbank in dieser Lage nicht schreibbar ist.
type DoctorBusy struct {
	Lines int `json:"lines"`
	// Clusters: Häufungen; eine Lücke über busyGap beginnt eine neue.
	Clusters int `json:"clusters"`
	// LastStart, LastEnd: die letzte Häufung (RFC 3339, Zone der Ausgaben).
	LastStart string `json:"last_start,omitempty"`
	LastEnd   string `json:"last_end,omitempty"`
	// Truncated: Das gelesene Ende des Logs (busyLogMax) reicht nicht 7
	// Tage zurück; davor kann es weitere Zeilen geben.
	Truncated bool `json:"truncated"`
	// Error: Das Log ließ sich nicht lesen (nur die Art).
	Error string `json:"error,omitempty"`
	// Geltende Wartezeiten beider Rollen ([database]).
	BusyTimeout           string `json:"busy_timeout"`
	BusyTimeoutBackground string `json:"busy_timeout_background"`
}

const (
	busyWindow = 7 * 24 * time.Hour
	busyGap    = 10 * time.Minute
)

// busyLogMax: So viel liest doctor höchstens vom Ende des Logs (Tests
// setzen weniger).
var busyLogMax int64 = 16 << 20

func doctorBusy(path string, d config.Database, now time.Time) *DoctorBusy {
	r := &DoctorBusy{BusyTimeout: seconds(d.BusyTimeout), BusyTimeoutBackground: seconds(d.BusyTimeoutBackground)}
	b, cut, err := readTail(path, busyLogMax)
	if errors.Is(err, os.ErrNotExist) {
		return r // noch kein Log: nichts gezählt
	}
	if err != nil {
		r.Error = "log not readable"
		return r
	}
	since := now.Add(-busyWindow)
	var at []time.Time
	first := true
	for line := range bytes.Lines(b) {
		// Nur wo es nötig ist, das JSON lesen: für die erste lesbare Zeile
		// (reicht das Log weit genug zurück?) und für Verdächtige.
		if !first && !maybeBusy(line) {
			continue
		}
		var m map[string]any
		if json.Unmarshal(line, &m) != nil {
			continue
		}
		ts, _ := m["time"].(string)
		t, err := time.Parse(time.RFC3339Nano, ts)
		if err != nil {
			continue
		}
		if first {
			first = false
			r.Truncated = cut && t.After(since)
		}
		if t.Before(since) || !busyLine(line, m) {
			continue
		}
		at = append(at, t)
	}
	if first && cut {
		r.Truncated = true // keine einzige lesbare Zeile im gelesenen Stück
	}
	if len(at) == 0 {
		return r
	}
	slices.SortFunc(at, time.Time.Compare) // mehrere Prozesse schreiben ins selbe Log
	r.Lines, r.Clusters = len(at), 1
	start := at[0]
	for i := 1; i < len(at); i++ {
		if at[i].Sub(at[i-1]) > busyGap {
			r.Clusters++
			start = at[i]
		}
	}
	r.LastStart = timefmt.Format(start.UTC(), time.RFC3339)
	r.LastEnd = timefmt.Format(at[len(at)-1].UTC(), time.RFC3339)
	return r
}

// readTail liest höchstens limit Bytes vom Ende; cut: Es gibt davor mehr
// (die angeschnittene erste Zeile fällt weg).
func readTail(path string, limit int64) (b []byte, cut bool, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, false, err
	}
	off := max(fi.Size()-limit, 0)
	b, err = io.ReadAll(io.NewSectionReader(f, off, fi.Size()-off))
	if err != nil || off == 0 {
		return b, false, err
	}
	_, b, _ = bytes.Cut(b, []byte("\n"))
	return b, true, nil
}

// maybeBusy ist der schnelle Vorfilter von busyLine.
func maybeBusy(line []byte) bool {
	return bytes.Contains(line, []byte("busy")) || rawBusy(line)
}

// rawBusy: der Text von SQLite selbst.
func rawBusy(line []byte) bool {
	return bytes.Contains(line, []byte("SQLITE_BUSY")) || bytes.Contains(line, []byte("database is locked"))
}

// busyLine: Text von SQLite, Code busy oder busy als eigenes Glied der
// Fehlerkette (ops.ErrorKinds). blob_busy, database_busy und busy_timeout
// zählen nicht.
func busyLine(line []byte, m map[string]any) bool {
	if rawBusy(line) || m["code"] == "busy" {
		return true
	}
	for _, k := range []string{"error", "error_type", "error_kinds"} {
		if s, ok := m[k].(string); ok && slices.Contains(strings.Split(s, " > "), "busy") {
			return true
		}
	}
	return false
}

func seconds(d time.Duration) string { return fmt.Sprintf("%gs", d.Seconds()) }

func printDoctorBusy(w io.Writer, b *DoctorBusy) {
	if b == nil {
		return
	}
	switch {
	case b.Error != "":
		fmt.Fprintf(w, "db busy:   unknown (%s)", b.Error)
	case b.Lines == 0:
		fmt.Fprint(w, "db busy:   never in the last 7 days")
	default:
		fmt.Fprintf(w, "db busy:   %s in %s in the last 7 days, last %s to %s", plural(b.Lines, "log line", "log lines"),
			plural(b.Clusters, "cluster", "clusters"), b.LastStart, b.LastEnd)
	}
	if b.Truncated {
		fmt.Fprint(w, " (only the end of the log was read)")
	}
	fmt.Fprintf(w, "; waits: tools %s, background %s [database]\n", b.BusyTimeout, b.BusyTimeoutBackground)
}
