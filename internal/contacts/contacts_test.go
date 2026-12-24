package contacts

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/search"
)

func put(t *testing.T, dir, account, content string) string {
	t.Helper()
	p := filepath.Join(dir, DirName, account+Ext)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	// wie empfohlen: Zwischenname, dann umbenennen
	if err := os.WriteFile(p+".tmp", []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(p+".tmp", p); err != nil {
		t.Fatal(err)
	}
	return p
}

// Zuordnung über mailaddr.Key: Gmail ohne Punkte und +, sonst genau. Zeichen,
// die nur ähnlich aussehen oder erst nach Unicode-Regeln gleich werden, treffen
// nicht.
func TestBookName(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "demo", card1("FN:Anna", "EMAIL:anna.b"+gm, "EMAIL:kim@example.org", "EMAIL:ina@example.org"))
	v := New(dir, nil).View()
	for from, want := range map[string]string{
		"Spitzname <anna.b" + gm + ">": "Anna", "ANNAB+laden@Gmail" + ".com": "Anna", "<a.n.n.a.b@google" + "mail.com>": "Anna",
		"kim@example.org": "Anna", "KIM@EXAMPLE.ORG": "Anna",
		"\u212aim@example.org": "", "\u0130na@example.org": "", // KELVIN SIGN, I mit Punkt
		"k.im@example.org": "", "kim+x@example.org": "",
		"kim@example.org <x@evil.invalid>": "", "x <kim@example.org>@evil.invalid": "",
		`"x <kim@example.org>" <y@evil.invalid>`: "", "": "", "Kim": "",
		"kim@example.org.evil.invalid": "", "b-kim@example.org": "",
	} {
		if got := v.Name("demo", from); got != want {
			t.Errorf("%q = %q, want %q", from, got, want)
		}
	}
	if v.Name("other", "kim@example.org") != "" || v.On("other") || !v.On("demo") {
		t.Error("contacts leak into another account")
	}
	var none *Source
	if nv := none.View(); nv.Name("demo", "kim@example.org") != "" || nv.On("demo") || none.Dir() != "" {
		t.Error("nil source")
	}
}

func TestReload(t *testing.T) {
	dir := t.TempDir()
	var log bytes.Buffer
	s := New(dir, slog.New(slog.NewTextHandler(&log, nil)))
	name := func() string { return s.View().Name("demo", "a@example.org") }
	expect := func(step, want string) {
		t.Helper()
		if got := name(); got != want {
			t.Errorf("%s: %q, want %q", step, got, want)
		}
	}
	expect("no file", "")
	p := put(t, dir, "demo", card1("FN:Anna Geheimname", "EMAIL:a@example.org"))
	expect("first", "Anna Geheimname")
	put(t, dir, "demo", card1("FN:Berta Geheimname", "EMAIL:a@example.org"))
	expect("replaced", "Berta Geheimname")
	put(t, dir, "demo", "BEGIN:VCARD\nFN:Carl Geheimname\nEMAIL:a@example.org\n")
	expect("broken keeps the last good", "Berta Geheimname")
	expect("broken, again", "Berta Geheimname")
	if got := New(dir, nil).View().Name("demo", "a@example.org"); got != "" {
		t.Errorf("new process with a broken file = %q", got)
	}
	if !s.View().On("demo") {
		t.Error("a broken file counts as present")
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	expect("deleted", "")
	put(t, dir, "demo", card1("FN:Dora", "EMAIL:a@example.org"))
	expect("back", "Dora")
	// gleiche Größe, andere Änderungszeit
	put(t, dir, "demo", card1("FN:Doro", "EMAIL:a@example.org"))
	_ = os.Chtimes(p, time.Now(), time.Now().Add(time.Hour))
	expect("same size", "Doro")

	if n := strings.Count(log.String(), "\n"); n != 4 { // ok, kaputt, weg, ok
		t.Errorf("%d log lines, want one per change of state:\n%s", n, log.String())
	}
	if s := log.String(); strings.Contains(s, "Geheimname") || strings.Contains(s, "example.org") || strings.Contains(s, dir) {
		t.Errorf("log leaks: %s", s)
	}
	if strings.Count(log.String(), "incomplete_card") != 1 {
		t.Errorf("reason missing: %s", log.String())
	}
}

// Ein Aufruf sieht nur einen Stand, auch wenn die Datei zwischendrin wechselt.
func TestViewIsStable(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "demo", card1("FN:Anna", "EMAIL:a@example.org"))
	s := New(dir, nil)
	v := s.View()
	_ = v.On("demo")
	put(t, dir, "demo", card1("FN:Berta B", "EMAIL:a@example.org"))
	if v.Name("demo", "a@example.org") != "Anna" || s.View().Name("demo", "a@example.org") != "Berta B" {
		t.Error("view changed or next call kept the old file")
	}
}

func TestOnlyRegularFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, DirName, "folder"+Ext), 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "real.vcf")
	if err := os.WriteFile(target, []byte(card1("FN:Anna", "EMAIL:a@example.org")), 0o600); err != nil {
		t.Fatal(err)
	}
	s := New(dir, nil)
	if s.View().Name("folder", "a@example.org") != "" {
		t.Error("folder")
	}
	if runtime.GOOS == "windows" {
		return
	}
	if err := os.Symlink(target, filepath.Join(dir, DirName, "demo"+Ext)); err != nil {
		t.Fatal(err)
	}
	if s.View().Name("demo", "a@example.org") != "" {
		t.Error("symlink was read")
	}
	list, _ := s.Status([]string{"demo"})
	if len(list) != 1 || list[0].OK || list[0].Reason != "not_a_regular_file" {
		t.Errorf("status = %+v", list)
	}
}

func TestTooLargeFileIsNotRead(t *testing.T) {
	dir := t.TempDir()
	p := put(t, dir, "demo", card1("FN:Anna", "EMAIL:a@example.org"))
	if err := os.Truncate(p, MaxFileBytes+1); err != nil {
		t.Fatal(err)
	}
	list, _ := New(dir, nil).Status([]string{"demo"})
	if len(list) != 1 || list[0].OK || list[0].Reason != "too_large" {
		t.Errorf("status = %+v", list)
	}
}

func TestStatus(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "demo", card1("FN:Anna", "EMAIL:a@example.org", "EMAIL:b@example.org")+card1("FN:Berta", "EMAIL:b@example.org")+
		card1("FN;ENCODING=QUOTED-PRINTABLE:=41", "EMAIL:c@example.org"))
	put(t, dir, "tippfehler", card1("FN:Anna"))
	if err := os.WriteFile(filepath.Join(dir, DirName, "notes.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	list, orphans := New(dir, nil).Status([]string{"zweites", "demo"})
	if len(list) != 1 || !list[0].OK || list[0].Addresses != 1 || list[0].Ambiguous != 1 || list[0].Skipped != 1 || list[0].ModTime.IsZero() || orphans != 1 {
		t.Errorf("status = %+v, %d orphans", list, orphans)
	}
	if list, orphans := New(t.TempDir(), nil).Status([]string{"demo"}); len(list) != 0 || orphans != 0 {
		t.Error("no folder")
	}
}

func TestMatching(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "demo", card1("FN:Jörg Müller", "EMAIL:j@example.org")+card1("FN:Anna Beispiel", "EMAIL:a@example.org"))
	v := New(dir, nil).View()
	for q, want := range map[string]string{"müller": "j@example.org", "Mueller": "j@example.org", "muller": "j@example.org",
		"jörg müll": "j@example.org", "nna bei": "a@example.org", "xyz": "", "example": ""} {
		got := v.Matching("demo", search.NewNameMatcher(q))
		if (want == "" && len(got) != 0) || (want != "" && (len(got) != 1 || !got[want])) {
			t.Errorf("%q = %v, want %q", q, got, want)
		}
	}
	if m := search.NewNameMatcher("ül"); m != nil {
		t.Error("two characters must not match contacts")
	}
}

// Gleichzeitige Aufrufe (HTTP-MCP), während die Datei wechselt; aussagekräftig
// mit make race.
func TestConcurrentCalls(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "demo", card1("FN:Anna", "EMAIL:a@example.org"))
	s := New(dir, nil)
	// Eine gute Fassung vorab: Ohne sie zeigt der erste Aufruf keinen Namen,
	// wenn die Datei genau zwischen Lstat und Open wechselt (gewollt).
	if n := s.View().Name("demo", "a@example.org"); n != "Anna" {
		t.Fatalf("name = %q", n)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := 0; k < 100; k++ {
				v := s.View()
				if n := v.Name("demo", "a@example.org"); n != "Anna" && n != "Berta B" {
					t.Errorf("name = %q", n)
				}
				_ = v.Matching("demo", search.NewNameMatcher("ann"))
				_, _ = s.Status([]string{"demo"})
			}
		}()
	}
	if runtime.GOOS != "windows" { // dort scheitert das Umbenennen auf eine offene Datei
		for k := 0; k < 50; k++ {
			put(t, dir, "demo", card1("FN:"+[]string{"Anna", "Berta B"}[k%2], "EMAIL:a@example.org"))
		}
	}
	wg.Wait()
}
