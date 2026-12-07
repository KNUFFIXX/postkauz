package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/store"
	"github.com/KNUFFIXX/postkauz/internal/timefmt"
	"github.com/spf13/cobra"
)

// a15Local stellt die Zone des Rechners für einen Test ein (time.Local)
// und setzt danach sie und die Zone der Ausgaben zurück.
func a15Local(t *testing.T, name string) {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	old := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = old; timefmt.SetZone(nil) })
}

// A15 Teil 1 (d): CLI-Ausgaben außerhalb des Registers. Ohne Schlüssel und
// mit "UTC" unverändert (JSON in UTC, Text in der Zeit des Rechners), mit
// "Europe/Berlin" in dieser Zone: Text der Suche, show als Text und
// --json, doctor als Text und --json.
func TestA15CLIZone(t *testing.T) {
	dataDir, _ := setupEnv(t)
	a15Local(t, "America/New_York")
	t.Setenv("POSTKAUZ_PASSWORD_DEMO", "x")
	if code, _, errs := run(t, "account", "add", "demo", "--imap", "127.0.0.1:1", "--user", "u", "--tls", "none",
		"--insecure-test-server", "--password-from-env"); code != ExitOK {
		t.Fatalf("account add: %s", errs)
	}
	md := filepath.Join(t.TempDir(), "Mail")
	for _, sub := range []string{"cur", "new", "tmp"} {
		if err := os.MkdirAll(filepath.Join(md, sub), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	msg := "Subject: Zeitprobe\r\nMessage-ID: <zeit@example.org>\r\nDate: Thu, 15 Jan 2026 10:30:00 +0000\r\n\r\nWartungsvertrag Heizung\r\n"
	if err := os.WriteFile(filepath.Join(md, mdName("cur/1.M1P1.x:2,S")), []byte(msg), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := run(t, "import", "maildir", md, "--account", "demo", "--mailbox", "Archive"); code != ExitOK {
		t.Fatalf("import: %s %s", out, errs)
	}
	st, err := store.Open(filepath.Join(dataDir, "postkauz.db"))
	if err != nil {
		t.Fatal(err)
	}
	acc, err := st.AccountByName(t.Context(), "demo")
	if err != nil {
		t.Fatal(err)
	}
	inc := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	if err := st.RecordIncompleteAnswers(t.Context(), acc.ID, 2, inc); err != nil {
		t.Fatal(err)
	}
	_ = st.Close()

	cfg := filepath.Join(t.TempDir(), "config.toml")
	type outs struct{ search, show, showJSON, doctor, doctorJSON string }
	collect := func(body string) outs {
		t.Helper()
		if body == "-" {
			t.Setenv("POSTKAUZ_CONFIG", filepath.Join(t.TempDir(), "missing.toml"))
		} else {
			if err := os.WriteFile(cfg, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("POSTKAUZ_CONFIG", cfg)
		}
		var o outs
		var code int
		var errs string
		for _, c := range []struct {
			dst  *string
			args []string
		}{
			{&o.search, []string{"search", "Wartungsvertrag"}},
			{&o.show, []string{"show", "zeit@example.org"}},
			{&o.showJSON, []string{"show", "zeit@example.org", "--json"}},
			{&o.doctor, []string{"doctor"}},
			{&o.doctorJSON, []string{"doctor", "--json"}},
		} {
			code, *c.dst, errs = run(t, c.args...)
			if code != ExitOK && c.args[0] != "doctor" {
				t.Fatalf("%v: %d %s", c.args, code, errs)
			}
		}
		return o
	}
	none := collect("-")
	utc := collect("[output]\ntime_zone = \"UTC\"\n")
	berlin := collect("[output]\ntime_zone = \"Europe/Berlin\"\n")

	// Ohne Schlüssel: wie bisher.
	if !strings.Contains(none.search, "2026-01-15 05:30") || !strings.Contains(none.show, "2026-01-15T10:30:00Z") ||
		!strings.Contains(none.showJSON, `"date":"2026-01-15T10:30:00Z"`) {
		t.Fatalf("without key:\n%s\n%s\n%s", none.search, none.show, none.showJSON)
	}
	var rep DoctorReport
	if err := json.Unmarshal([]byte(none.doctorJSON), &rep); err != nil || rep.OutputTimeZone != "" ||
		!strings.Contains(none.doctorJSON, `"incomplete_answers_at":"`+inc.Format(time.RFC3339)+`"`) ||
		!strings.Contains(none.doctor, inc.Format("2006-01-02 15:04 UTC")) || strings.Contains(none.doctor, "output time zone") {
		t.Fatalf("doctor without key: %v\n%s\n%s", err, none.doctorJSON, none.doctor)
	}
	// "UTC" ist Byte für Byte wie ohne Schlüssel (bis auf die Nennung in
	// doctor).
	if utc.search != none.search || utc.show != none.show || utc.showJSON != none.showJSON {
		t.Fatalf("UTC differs:\n%s\n%s", utc.show, none.show)
	}
	if err := json.Unmarshal([]byte(utc.doctorJSON), &rep); err != nil || rep.OutputTimeZone != "UTC" {
		t.Fatalf("doctor UTC: %s", utc.doctorJSON)
	}
	// Europe/Berlin: alle in dieser Zone, derselbe Zeitpunkt.
	bInc := inc.In(mustLoc(t, "Europe/Berlin"))
	if !strings.Contains(berlin.search, "2026-01-15 11:30") || !strings.Contains(berlin.show, "2026-01-15T11:30:00+01:00") ||
		!strings.Contains(berlin.showJSON, `"date":"2026-01-15T11:30:00+01:00"`) || strings.Contains(berlin.showJSON, `10:30:00Z`) {
		t.Fatalf("Europe/Berlin:\n%s\n%s\n%s", berlin.search, berlin.show, berlin.showJSON)
	}
	if err := json.Unmarshal([]byte(berlin.doctorJSON), &rep); err != nil || rep.OutputTimeZone != "Europe/Berlin" ||
		!strings.Contains(berlin.doctorJSON, `"incomplete_answers_at":"`+bInc.Format(time.RFC3339)+`"`) ||
		!strings.Contains(berlin.doctor, bInc.Format("2006-01-02 15:04 -07:00")) || !strings.Contains(berlin.doctor, "output time zone: Europe/Berlin") {
		t.Fatalf("doctor Europe/Berlin: %v\n%s\n%s", err, berlin.doctorJSON, berlin.doctor)
	}
	// Unbekannte Zone: Start mit klarer Meldung abgelehnt.
	if err := os.WriteFile(cfg, []byte("[output]\ntime_zone = \"Europe/Atlantis\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(t, "search", "Wartungsvertrag"); code == ExitOK || !strings.Contains(errs, `output.time_zone "Europe/Atlantis" is not a known time zone`) {
		t.Fatalf("unknown zone: %d %s", code, errs)
	}
}

func mustLoc(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// A15 Teil 1 (d): Zeilen von sync --watch: ohne Zone UTC mit „Z“, mit Zone
// mit deren Abstand.
func TestA15WatchLinesZone(t *testing.T) {
	a15Local(t, "America/New_York")
	line := func() string {
		var out bytes.Buffer
		cmd := &cobra.Command{}
		cmd.Flags().Bool("watch", true, "")
		cmd.Flags().Bool("json", false, "")
		p := syncProgress(cmd, &app{stdout: &out, stderr: io.Discard, log: slog.New(slog.NewTextHandler(io.Discard, nil))})
		p(ops.Progress{Event: "actions", Account: "privat", Message: "1 done"})
		p(ops.Progress{Event: "round", Account: "privat", Round: &ops.SyncOutput{}})
		return out.String()
	}
	stamp := `\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}`
	if s := line(); len(regexp.MustCompile(`(?m)^`+stamp+`Z  \[privat\] `).FindAllString(s, -1)) != 2 {
		t.Fatalf("without zone: %q", s)
	}
	berlin := mustLoc(t, "Europe/Berlin")
	timefmt.SetZone(berlin)
	s := line()
	ms := regexp.MustCompile(`(?m)^(`+stamp+`[+-]\d{2}:\d{2})  \[privat\] `).FindAllStringSubmatch(s, -1)
	if len(ms) != 2 {
		t.Fatalf("with zone: %q", s)
	}
	at, err := time.Parse(time.RFC3339, ms[0][1])
	if err != nil || time.Since(at) > time.Minute {
		t.Fatalf("stamp %q: %v", ms[0][1], err)
	}
	_, got := at.Zone()
	_, want := time.Now().In(berlin).Zone()
	if got != want {
		t.Fatalf("offset of %q, want %d s", ms[0][1], want)
	}
}
