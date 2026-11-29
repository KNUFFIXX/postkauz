//go:build unix

package extract

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

// A12 Teil 0 (c): Nur ein Fehler aus Start ist „start“ (vorübergehend);
// mehr als 2 KB auf stderr bei Exit 0 ist endgültig (io); ein Abbruch über
// den Kontext ist kein Fehler des Anhangs.
func TestA12ClassifyAfterStart(t *testing.T) {
	ctx := context.Background()
	t.Run("stderr full, exit 0", func(t *testing.T) {
		x := New(Options{PDFToText: "/bin/sh", PDFArgs: []string{"-c", "head -c 5000 /dev/zero | tr '\\0' x >&2; exit 0"}})
		r := x.Extract(ctx, KindPDF, strings.NewReader("%PDF"), 4)
		if r.Status != StatusFailed || r.ErrKind != ErrKindIO || r.Transient {
			t.Fatalf("result = %+v", r)
		}
	})
	t.Run("start fails", func(t *testing.T) {
		x := New(Options{PDFToText: t.TempDir()}) // ein Ordner ist kein Programm
		r := x.Extract(ctx, KindPDF, strings.NewReader("%PDF"), 4)
		if r.Status != StatusFailed || r.ErrKind != ErrKindStart || !r.Transient {
			t.Fatalf("result = %+v", r)
		}
	})
	t.Run("cancelled", func(t *testing.T) {
		x := New(Options{PDFToText: "/bin/sh", PDFArgs: []string{"-c", "sleep 5"}})
		c, cancel := context.WithCancel(ctx)
		time.AfterFunc(100*time.Millisecond, cancel)
		_, err := x.run(c, "/bin/sh", []string{"-c", "sleep 5"}, nil, strings.NewReader(""))
		var re *RunError
		if !errors.Is(err, context.Canceled) || errors.As(err, &re) {
			t.Fatalf("err = %v", err)
		}
	})
}

// Nachbesserung 1 zu A12: Version liest höchstens 4 KB und wartet nicht auf
// Rohre, die ein Kindprozess offen hält.
func TestA12N1VersionBounded(t *testing.T) {
	dir := t.TempDir()
	tool := dir + "/pdftotext"
	body := "#!/bin/sh\nhead -c 100000 /dev/zero | tr '\\0' x\nsleep 30 &\nexit 0\n"
	if err := os.WriteFile(tool, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	x := New(Options{PDFToText: tool, PDFConfigured: true})
	start := time.Now()
	v := x.Version(context.Background())
	if len(v) > 200 || time.Since(start) > 8*time.Second {
		t.Fatalf("version %d bytes after %s", len(v), time.Since(start))
	}
}

// A13 Teil 0 (c), B10: Endet die Ausgabe von „-v“ auf „\r\n“ (Windows),
// steht in der Version kein „\r“ (doctor --json pdftotext.version).
func TestA13VersionWithoutCR(t *testing.T) {
	dir := t.TempDir()
	tool := dir + "/pdftotext"
	body := "#!/bin/sh\nprintf 'pdftotext version 24.02.0\\r\\nCopyright 2005-2024 The Poppler Developers\\r\\n' >&2\nexit 99\n"
	if err := os.WriteFile(tool, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	x := New(Options{PDFToText: tool, PDFConfigured: true})
	if v := x.Version(context.Background()); v != "pdftotext version 24.02.0" {
		t.Fatalf("version = %q", v)
	}
	if got := firstLine("  a b \r\n c\r\n"); got != "a b" {
		t.Fatalf("firstLine = %q", got)
	}
}
