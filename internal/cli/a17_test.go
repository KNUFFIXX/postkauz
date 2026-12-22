package cli

import (
	"context"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/config"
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
	if !strings.Contains(string(b), `"last use of the key not recorded: the database is busy","key":"smoke","error":"busy"`) || strings.Contains(string(b), key) {
		t.Fatalf("log: %s", b)
	}
}
