package fspath

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWithin(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "Daten", "contacts")
	link := filepath.Join(base, "zeiger")
	if err := os.MkdirAll(filepath.Join(base, "Daten"), 0o700); err != nil {
		t.Fatal(err)
	}
	links := os.Symlink(filepath.Join(base, "Daten"), link) == nil
	for _, exists := range []bool{false, true} { // dir fehlt noch, dir ist da
		if exists {
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		for p, want := range map[string]bool{
			dir: true, filepath.Join(dir, "a.vcf"): true, filepath.Join(dir, "neu", "a.vcf"): true,
			filepath.Join(base, "Daten", "CONTACTS", "a.vcf"): true, filepath.Join(base, "daten", "contacts"): true,
			filepath.Join(base, "Daten"): false, dir + "-alt": false, filepath.Join(dir, "..", "a.vcf"): false,
			filepath.Join(base, "Daten", "x", "..", "contacts", "a"): true,
		} {
			if got := Within(dir, p); got != want {
				t.Errorf("exists %v: Within(%s) = %v, want %v", exists, p, got, want)
			}
		}
		if links {
			if !Within(dir, filepath.Join(link, "contacts", "a.vcf")) || !Within(filepath.Join(link, "contacts"), filepath.Join(dir, "a.vcf")) {
				t.Errorf("exists %v: symlink above the folder", exists)
			}
		}
	}
}
