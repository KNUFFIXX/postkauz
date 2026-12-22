package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A17 Teil 1 (a): [database] busy_timeout und busy_timeout_background.
func TestA17DatabaseTimeouts(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvDataDir, dir)
	t.Setenv(EnvSecretsBackend, "")
	f := filepath.Join(dir, "config.toml")
	t.Setenv(EnvConfig, f)
	const sec = "[database]\n"
	for _, c := range []struct {
		name, body string
		tool, back time.Duration
		err        []string
	}{
		{"missing", "", 5 * time.Second, 60 * time.Second, nil},
		{"section only", sec, 5 * time.Second, 60 * time.Second, nil},
		{"smallest", sec + "busy_timeout = \"1s\"\nbusy_timeout_background = \"1s\"\n", time.Second, time.Second, nil},
		{"largest", sec + "busy_timeout = \"5s\"\nbusy_timeout_background = \"90s\"\n", 5 * time.Second, 90 * time.Second, nil},
		{"tool too short", sec + "busy_timeout = \"999ms\"\n", 0, 0, []string{"database.busy_timeout 999ms is out of range"}},
		{"tool too long", sec + "busy_timeout = \"6s\"\n", 0, 0, []string{"database.busy_timeout 6s is out of range"}},
		{"tool zero", sec + "busy_timeout = \"0s\"\n", 0, 0, []string{"database.busy_timeout 0s is out of range"}},
		{"tool negative", sec + "busy_timeout = \"-1s\"\n", 0, 0, []string{"out of range"}},
		{"background too long", sec + "busy_timeout_background = \"91s\"\n", 0, 0, []string{"database.busy_timeout_background 1m31s is out of range"}},
		{"background too short", sec + "busy_timeout = \"1s\"\nbusy_timeout_background = \"0s\"\n", 0, 0, []string{"out of range"}},
		{"background shorter than tool", sec + "busy_timeout = \"5s\"\nbusy_timeout_background = \"2s\"\n", 0, 0,
			[]string{"database.busy_timeout_background 2s is shorter than database.busy_timeout 5s"}},
		{"background shorter than the default of tool", sec + "busy_timeout_background = \"2s\"\n", 0, 0,
			[]string{"database.busy_timeout_background 2s is shorter than database.busy_timeout 5s"}},
		{"unknown key", sec + "busy = \"2s\"\n", 0, 0, []string{"unknown keys: database.busy"}},
		{"number without unit", sec + "busy_timeout = \"5\"\n", 0, 0, []string{"config:"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if err := os.WriteFile(f, []byte(c.body), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, _, err := Load()
			if c.err != nil {
				for _, want := range c.err {
					if err == nil || !strings.Contains(err.Error(), want) {
						t.Fatalf("err = %v, want %q", err, want)
					}
				}
				return
			}
			if err != nil || cfg.Database.BusyTimeout != c.tool || cfg.Database.BusyTimeoutBackground != c.back {
				t.Fatalf("got %+v, %v; want %s and %s", cfg.Database, err, c.tool, c.back)
			}
		})
	}
}
