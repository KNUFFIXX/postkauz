package cli

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/config"
	"github.com/KNUFFIXX/postkauz/internal/oauth"
	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/provider"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// Teil 1 (b): Genau diese Operationen warten als Hintergrund; alles andere,
// auch mcp, doctor und restore (ohne Operation), ist ein Werkzeug.
func TestA17Roles(t *testing.T) {
	want := []string{"audit.export", "backup.create", "import.run", "sync.run"}
	a := &app{cfg: config.Config{Database: config.Database{BusyTimeout: 3 * time.Second, BusyTimeoutBackground: 40 * time.Second}}}
	var got []string
	for _, b := range bindings {
		a.op = b.op
		o := a.storeOptions()
		if o.BusyTimeout != 3*time.Second {
			t.Errorf("%s: one piece = %s, want busy_timeout", b.op, o.BusyTimeout)
		}
		if o.Wait != 0 {
			if o.Wait != 40*time.Second {
				t.Errorf("%s: wait = %s, want busy_timeout_background", b.op, o.Wait)
			}
			got = append(got, b.op)
		}
	}
	slices.Sort(got)
	if got = slices.Compact(got); !slices.Equal(got, want) {
		t.Fatalf("background operations = %v, want %v", got, want)
	}
	a.op = ""
	if o := a.storeOptions(); o.Wait != 0 {
		t.Fatalf("a command without operation waits %s, want the tool role", o.Wait)
	}
	if config.DefaultBusyTimeout != store.DefaultBusyTimeout || config.DefaultBusyTimeoutBackground != store.DefaultBackgroundWait {
		t.Fatal("defaults of config and store differ")
	}
}

// a17Lock hält die Schreibsperre der Datenbank wie ein anderer Prozess.
func a17Lock(t *testing.T, dataDir string) (release func()) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dataDir, "postkauz.db")+"?_txlock=immediate&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	return func() { _ = tx.Rollback(); _ = db.Close() }
}

// a17Config legt eine Konfiguration mit kurzem Stück an (1 s, kleinster
// erlaubter Wert).
func a17Config(t *testing.T) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(p, []byte("[database]\nbusy_timeout = \"1s\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("POSTKAUZ_CONFIG", p)
}

// Teil 2 (c): Das Öffnen eines Kommandos mit unveränderter Policy nimmt
// keine Schreibsperre.
func TestA17OpenTakesNoLock(t *testing.T) {
	dataDir, _ := setupEnv(t)
	newKey(t, "--name", "smoke", "--role", "reader") // legt die Datenbank an
	defer a17Lock(t, dataDir)()
	_, a, err := newRoot("test", strings.NewReader(""), io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer a.close()
	start := time.Now()
	if _, err := a.open(context.Background()); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("open waited %s", d)
	}
}

// Teil 2 (b), (c): Der stdio-Server startet bei gehaltener Sperre; die
// Zeile im Log nennt den Namen des Schlüssels, nie den Schlüssel.
func TestA17MCPStartsUnderForeignLock(t *testing.T) {
	dataDir, _ := setupEnv(t)
	a17Config(t)
	key := newKey(t, "--name", "smoke", "--role", "reader")
	release := a17Lock(t, dataDir)
	defer release()
	start := time.Now()
	cs, _ := mcpSession(t, key)
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("start took %s, want at most one piece (1 s)", d)
	}
	if _, err := cs.ListTools(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dataDir, "postkauz.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`"last use of the key not recorded: the database is busy",.*"key":"smoke","error":"busy"`).Match(b) || strings.Contains(string(b), key) {
		t.Fatalf("log: %s", b)
	}
	// Teil 4 (a): pid und Kommando in jeder Zeile, ohne Argumente.
	for l := range strings.Lines(string(b)) {
		var m struct {
			PID int    `json:"pid"`
			Cmd string `json:"cmd"`
		}
		if err := json.Unmarshal([]byte(l), &m); err != nil || m.PID != os.Getpid() || (m.Cmd != "mcp" && m.Cmd != "key create") {
			t.Errorf("line without pid or cmd: %s", l)
		}
	}
}

// Teil 3 (b): Ein Lese-Kommando bei gehaltener Sperre endet mit busy und
// Exit 1; Verbindungs- und Anmeldefehler behalten Exit 5 und 6, auch wenn
// BUSY in derselben Kette steht. docs/cli.md nennt den Code.
func TestA17BusyErrorCode(t *testing.T) {
	dataDir, _ := setupEnv(t)
	a17Config(t)
	newKey(t, "--name", "smoke", "--role", "reader")
	release := a17Lock(t, dataDir)
	code, _, errs := run(t, "key", "list", "--json")
	st, err := store.OpenWith(filepath.Join(dataDir, "postkauz.db"), store.Options{BusyTimeout: 20 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	busy := st.TouchAPIKey(context.Background(), 1, time.Now())
	release()
	var out struct{ Error ErrorInfo }
	if err := json.Unmarshal([]byte(errs), &out); err != nil || code != ExitError || out.Error.Code != "busy" ||
		out.Error.Message != "the mail database is busy; nothing was done; try again in 1 to 2 minutes" {
		t.Fatalf("key list = %d %s", code, errs)
	}
	if !store.IsBusy(busy) {
		t.Fatalf("no BUSY: %v", busy)
	}
	for _, tc := range []struct {
		err  error
		exit int
		code string
	}{
		{fmt.Errorf("x: %w", busy), ExitError, "busy"},
		{errors.Join(provider.ErrConnection, busy), ExitConnection, "connection"},
		{ops.AsBusy(errors.Join(provider.ErrConnection, busy), false), ExitConnection, "connection"},
		{ops.AsBusy(errors.Join(provider.ErrAuth, busy), false), ExitAuth, "auth"},
		{ops.AsBusy(errors.Join(oauth.ErrRefresh, busy), false), ExitAuth, "oauth_refresh"},
	} {
		exit, info := classify(tc.err)
		if exit != tc.exit || info.Code != tc.code {
			t.Errorf("classify(%v) = %d %s, want %d %s", tc.err, exit, info.Code, tc.exit, tc.code)
		}
		if tc.code == "busy" && !strings.Contains(info.Message, "check the current state") {
			t.Errorf("message = %q, want the careful one", info.Message)
		}
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "cli.md"))
	if err != nil {
		t.Fatal(err)
	}
	if line := regexp.MustCompile("Codes: (`[a-z_]+`(?:, `[a-z_]+`)*)\\.").FindString(string(b)); !strings.Contains(line, "`busy`") {
		t.Fatal("error code busy is not listed in docs/cli.md")
	}
}

// Teil 4 (b), (d): Zähler aus einem erfundenen Log.
func TestA17DoctorCountsBusyLines(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	line := func(ago time.Duration, rest string) string {
		return fmt.Sprintf(`{"time":%q,"level":"WARN","msg":"x",%s}`+"\n", now.Add(-ago).Format(time.RFC3339Nano), rest)
	}
	day := 24 * time.Hour
	log := line(8*day, `"error":"database is locked (5) (SQLITE_BUSY)"`) + // zu alt
		line(3*day, `"error":"store: database is locked (5) (SQLITE_BUSY)"`) + // alte Form, 1. Häufung
		line(3*day-9*time.Minute, `"error_type":"*fmt.wrapError > *sqlite.Error > busy","pid":7,"cmd":"sync"`) + // gleiche Häufung
		"kaputt SQLITE_BUSY\n" +
		line(2*day, `"code":"blob_busy"`) + line(2*day, `"code":"database_busy"`) +
		line(2*day, `"error":"config: busy_timeout"`) + line(2*day, `"message":"busy"`) +
		line(2*day, `"msg2":"slow write transaction","func":"store.(*SQLite).ApplyBatch","wait_ms":9000,"hold_ms":1`) +
		line(time.Hour, `"op":"messages.search","code":"busy"`) + // 2. Häufung
		line(time.Hour-time.Minute, `"error":"busy","key":"smoke"`)
	p := filepath.Join(t.TempDir(), "postkauz.log")
	if err := os.WriteFile(p, []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	d := config.Database{BusyTimeout: 5 * time.Second, BusyTimeoutBackground: 60 * time.Second}
	want := DoctorBusy{Lines: 4, Clusters: 2, LastStart: "2026-12-20T11:00:00Z", LastEnd: "2026-12-20T11:01:00Z",
		BusyTimeout: "5s", BusyTimeoutBackground: "60s"}
	if got := *doctorBusy(p, d, now); got != want {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	var out strings.Builder
	printDoctorBusy(&out, &want)
	if out.String() != "db busy:   4 log lines in 2 clusters in the last 7 days, last 2026-12-20T11:00:00Z to 2026-12-20T11:01:00Z; "+
		"waits: tools 5s, background 60s [database]\n" {
		t.Errorf("text: %s", out.String())
	}
	// Größengrenze: Nur das Ende, das keine 7 Tage zurückreicht.
	old := busyLogMax
	t.Cleanup(func() { busyLogMax = old })
	busyLogMax = 260
	if got := doctorBusy(p, d, now); !got.Truncated || got.Lines != 2 || got.Clusters != 1 {
		t.Errorf("cut log: %+v", got)
	}
	busyLogMax = int64(len(log)) - 5 // nur die zu alte erste Zeile fehlt
	if got := doctorBusy(p, d, now); !got.Truncated || got.Lines != 4 {
		t.Errorf("cut inside the 7 days: %+v", got)
	}
	if got := *doctorBusy(p+".missing", d, now); got != (DoctorBusy{BusyTimeout: "5s", BusyTimeoutBackground: "60s"}) {
		t.Errorf("no log: %+v", got)
	}
}
