package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A15 Teil 1 (a): [output] time_zone. Fehlt der Schlüssel oder ist er
// "UTC": keine Zone (wie bisher); "Local" ist die Zone des Rechners; sonst
// ein IANA-Name; ein unbekannter Name, eine Zahl oder "" halten den Start
// auf.
func TestA15OutputTimeZone(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvDataDir, dir)
	t.Setenv(EnvSecretsBackend, "")
	f := filepath.Join(dir, "config.toml")
	t.Setenv(EnvConfig, f)
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, body string
		loc        *time.Location
		str, err   string
	}{
		{"key missing", "", nil, "UTC", ""},
		{"section only", "[output]\n", nil, "UTC", ""},
		{"UTC", "[output]\ntime_zone = \"UTC\"\n", nil, "UTC", ""},
		{"utc lower", "[output]\ntime_zone = \" utc \"\n", nil, "UTC", ""},
		{"Local", "[output]\ntime_zone = \"Local\"\n", time.Local, "Local", ""},
		{"Berlin", "[output]\ntime_zone = \"Europe/Berlin\"\n", berlin, "Europe/Berlin", ""},
		{"unknown", "[output]\ntime_zone = \"Europe/Atlantis\"\n", nil, "", `output.time_zone "Europe/Atlantis" is not a known time zone`},
		{"empty", "[output]\ntime_zone = \"\"\n", nil, "", "output.time_zone is empty"},
		{"number", "[output]\ntime_zone = 1\n", nil, "", "output.time_zone must be a string"},
		{"unknown key", "[output]\nzone = \"UTC\"\n", nil, "", "unknown keys: output.zone"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if err := os.WriteFile(f, []byte(c.body), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, _, err := Load()
			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Fatalf("err = %v, want %q", err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			z := cfg.Output.TimeZone
			if z.String() != c.str || (z.Loc == nil) != (c.loc == nil) || (z.Loc != nil && z.Loc.String() != c.loc.String()) {
				t.Fatalf("zone = %q, %v", z.String(), z.Loc)
			}
		})
	}
}
