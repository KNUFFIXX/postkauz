package cli

import (
	"slices"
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
