// Package contacts liest die Kontaktdatei eines Kontos und ordnet einer
// Absenderadresse den Namen zu, unter dem der Betreiber die Person kennt
// (Auftrag A20).
//
// Je Konto gibt es höchstens eine Datei <Datenordner>/contacts/<konto>.vcf
// (vCard 3.0 oder 4.0). PostKauz liest sie nur. Die Namen bleiben im
// Speicher: Sie stehen in Ausgaben an den Betreiber und seine Agenten, nie in
// Datenbank, Suchindex, Audit, Log, Entwurf, Export oder Sicherung
// (docs/sicherheit.md). Fehler in der Datei lassen nie eine Operation
// scheitern; dann gibt es eben keinen Kontaktnamen.
package contacts

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/mailaddr"
	"github.com/KNUFFIXX/postkauz/internal/search"
)

// DirName ist der Ordner der Kontaktdateien im Datenordner, Ext die Endung.
const (
	DirName = "contacts"
	Ext     = ".vcf"
)

// Book ist ein gelesener Stand einer Kontaktdatei; unveränderlich und
// nebenläufig nutzbar. nil verhält sich wie ein leeres Buch.
type Book struct {
	names     map[string]string
	ambiguous int
	skipped   int

	foldOnce sync.Once
	folded   map[string]search.FoldedName // je Schlüssel, erst bei from:
}

// Name liefert den Kontaktnamen zu einem Absender (messages.from_addr); leer
// ohne Kontakt oder wenn die Adresse nicht eindeutig zu lesen ist
// (mailaddr.Strict).
func (b *Book) Name(from string) string {
	if b == nil {
		return ""
	}
	addr := mailaddr.Strict(from)
	if addr == "" {
		return ""
	}
	return b.names[mailaddr.Key(addr)]
}

// Matching liefert die Schlüssel der Kontakte, deren Name den Wert enthält.
func (b *Book) Matching(m *search.NameMatcher) mailaddr.Set {
	out := mailaddr.Set{}
	if b == nil || m == nil {
		return out
	}
	b.foldOnce.Do(func() {
		b.folded = make(map[string]search.FoldedName, len(b.names))
		for k, n := range b.names {
			b.folded[k] = search.FoldName(n)
		}
	})
	for k, n := range b.folded {
		if m.Match(n) {
			out[k] = true
		}
	}
	return out
}

// Source führt die Kontaktdateien eines Datenordners. Der Nullwert und nil
// kennen keine Kontakte.
type Source struct {
	dir string
	log *slog.Logger

	mu    sync.Mutex
	files map[string]*file
}

// file ist der Stand einer Datei in diesem Prozess.
type file struct {
	mu    sync.Mutex
	book  *Book // letzte gute Fassung
	state string
	// mtime und size der zuletzt fertig geprüften Fassung (gut oder kaputt).
	checked bool
	mtime   time.Time
	size    int64
}

// Zustände einer Kontaktdatei.
const (
	StateMissing    = "missing"
	StateOK         = "ok"
	stateUnreadable = "unreadable:" // danach die Fehlerart
)

// New liefert die Kontakte unter dataDir. Es wird noch nichts gelesen.
func New(dataDir string, log *slog.Logger) *Source {
	if dataDir == "" {
		return nil
	}
	return &Source{dir: filepath.Join(dataDir, DirName), log: log, files: map[string]*file{}}
}

// Dir ist der Ordner der Kontaktdateien (leer ohne Source).
func (s *Source) Dir() string {
	if s == nil {
		return ""
	}
	return s.dir
}

// load prüft Änderungszeit und Größe der Datei eines Kontos und liest sie
// neu, wenn sich etwas geändert hat. exists sagt, ob dort etwas liegt.
func (s *Source) load(account string) (b *Book, exists bool, state string, mtime time.Time) {
	s.mu.Lock()
	f := s.files[account]
	if f == nil {
		f = &file{state: StateMissing}
		s.files[account] = f
	}
	s.mu.Unlock()

	f.mu.Lock()
	defer f.mu.Unlock()
	path := filepath.Join(s.dir, account+Ext)
	fi, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		f.book, f.checked = nil, false
		s.setState(f, account, StateMissing)
		return nil, false, StateMissing, time.Time{}
	}
	if err != nil {
		s.setState(f, account, stateUnreadable+"not_accessible")
		return f.book, true, f.state, time.Time{}
	}
	if f.checked && fi.ModTime().Equal(f.mtime) && fi.Size() == f.size {
		return f.book, true, f.state, fi.ModTime()
	}
	p, err := readFile(path, fi)
	var rerr *retryError
	// Eine Sperre oder ein Schreibvorgang kann vorbeigehen, ohne dass sich
	// Zeit und Größe noch einmal ändern: beim nächsten Aufruf erneut.
	f.checked = !errors.As(err, &rerr)
	f.mtime, f.size = fi.ModTime(), fi.Size()
	if err != nil {
		s.setState(f, account, stateUnreadable+err.Error())
		return f.book, true, f.state, fi.ModTime()
	}
	f.book = &Book{names: p.names, ambiguous: p.ambiguous, skipped: p.skipped}
	s.setState(f, account, StateOK)
	return f.book, true, f.state, fi.ModTime()
}

// setState merkt den Zustand und schreibt je Wechsel eine Zeile ins Log: nur
// Konto und Zustand, nie Pfad oder Inhalt.
func (s *Source) setState(f *file, account, state string) {
	if f.state == state {
		return
	}
	f.state = state
	if s.log == nil {
		return
	}
	if reason, bad := strings.CutPrefix(state, stateUnreadable); bad {
		s.log.Warn("contacts file not readable", "account", account, "error_type", reason, "last_good", f.book != nil)
		return
	}
	s.log.Info("contacts file", "account", account, "state", state)
}

// retryError ist ein Fehler, der ohne Änderung an der Datei vorbeigehen kann.
type retryError struct{ kind string }

func (e *retryError) Error() string { return e.kind }

var errNotRegular = errors.New("not_a_regular_file")

// readFile liest die Datei, wie sie Lstat eben gezeigt hat. Nur eine normale
// Datei zählt: kein Symlink, kein Ordner, kein Gerät.
func readFile(path string, fi fs.FileInfo) (parsed, error) {
	if !fi.Mode().IsRegular() {
		return parsed{}, errNotRegular
	}
	if fi.Size() > MaxFileBytes {
		return parsed{}, errTooLarge
	}
	f, err := os.Open(path) //nolint:gosec // Datenordner und Kontoname, kein Wert aus einer Mail
	if err != nil {
		return parsed{}, &retryError{"not_accessible"}
	}
	defer f.Close()
	// Zwischen Lstat und Open ausgetauscht (auch gegen einen Symlink)?
	if o, err := f.Stat(); err != nil || !os.SameFile(fi, o) {
		return parsed{}, &retryError{"changed_while_reading"}
	}
	p, perr := parse(f)
	after, err := f.Stat()
	if err != nil || !after.ModTime().Equal(fi.ModTime()) || after.Size() != fi.Size() {
		return parsed{}, &retryError{"changed_while_reading"}
	}
	if perr != nil && !isParseError(perr) {
		return parsed{}, &retryError{"read_error"} // Text des Systems nennt den Pfad
	}
	return p, perr
}

func isParseError(err error) bool {
	for _, e := range []error{errTooLarge, errTooMany, errLongLine, errIncomplete, errNoCards} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

// View ist die Sicht eines Aufrufs einer Operation: Jede Datei wird höchstens
// einmal geprüft und ändert sich währenddessen nicht. Nicht nebenläufig
// nutzbar; nil kennt keine Kontakte.
type View struct {
	src   *Source
	books map[string]viewBook
}

type viewBook struct {
	book *Book
	on   bool
}

// View beginnt eine Sicht für einen Aufruf.
func (s *Source) View() *View {
	if s == nil || s.dir == "" {
		return nil
	}
	return &View{src: s, books: map[string]viewBook{}}
}

func (v *View) get(account string) viewBook {
	if v == nil {
		return viewBook{}
	}
	b, ok := v.books[account]
	if !ok {
		b.book, b.on, _, _ = v.src.load(account)
		v.books[account] = b
	}
	return b
}

// On meldet, ob das Konto eine Kontaktdatei hat (auch eine nicht lesbare).
func (v *View) On(account string) bool { return v.get(account).on }

// Name liefert den Kontaktnamen eines Absenders im Konto (leer: keiner).
func (v *View) Name(account, from string) string { return v.get(account).book.Name(from) }

// Matching liefert die Adressschlüssel der Kontakte des Kontos, deren Name
// zum Wert passt.
func (v *View) Matching(account string, m *search.NameMatcher) mailaddr.Set {
	return v.get(account).book.Matching(m)
}

// Status ist der Zustand einer Kontaktdatei für doctor: nur Zahlen und Zeit.
type Status struct {
	Account   string
	OK        bool
	Reason    string // Fehlerart, wenn nicht lesbar
	Addresses int    // Adressen mit Namen
	Ambiguous int    // Adressen mit verschiedenen Namen: ohne Kontaktnamen
	Skipped   int    // Karten in einer nicht gelesenen Kodierung
	ModTime   time.Time
}

// Status liest die Dateien der genannten Konten und zählt die .vcf-Dateien
// im Ordner, die zu keinem Konto gehören.
func (s *Source) Status(accounts []string) (list []Status, orphans int) {
	if s == nil || s.dir == "" {
		return nil, 0
	}
	var own []fs.FileInfo
	for _, a := range accounts {
		b, exists, state, mtime := s.load(a)
		if !exists {
			continue
		}
		st := Status{Account: a, OK: state == StateOK, ModTime: mtime}
		if !st.OK {
			st.Reason = strings.TrimPrefix(state, stateUnreadable)
		} else {
			st.Addresses, st.Ambiguous, st.Skipped = len(b.names), b.ambiguous, b.skipped
		}
		list = append(list, st)
		if fi, err := os.Lstat(filepath.Join(s.dir, a+Ext)); err == nil {
			own = append(own, fi)
		}
	}
	sort.Slice(list, func(i, k int) bool { return list[i].Account < list[k].Account })
	entries, _ := os.ReadDir(s.dir)
	for _, e := range entries {
		if !strings.EqualFold(filepath.Ext(e.Name()), Ext) {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		known := false
		for _, o := range own {
			known = known || os.SameFile(o, fi)
		}
		if !known {
			orphans++
		}
	}
	return list, orphans
}
