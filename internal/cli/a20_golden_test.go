package cli

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/search"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

var a20Update = flag.Bool("update-a20", false, "rewrite internal/cli/testdata/a20_ohne_kontakte.golden")

// a20Senders sind Absender, an denen Kontaktnamen und Marke hängen könnten.
var a20Senders = []string{
	"xX_anna_Xx <anna@example.org>",
	"Anna [contact] <x@evil.invalid>",
	"Anna <anna@example.org> [contact] <x@evil.invalid>",
	"Ein sehr langer Anzeigename, der über die Spalte hinausgeht <lang@example.org>",
	"ohne-namen@example.org",
}

// seedA20 legt Nachrichten mit festen Zeiten an, alle in einem Thread.
func seedA20(t *testing.T, account string, senders []string) {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(filepath.Join(os.Getenv("POSTKAUZ_DATA_DIR"), "postkauz.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a, err := st.AccountByName(ctx, account)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.SyncMailboxes(ctx, a.ID, []store.MailboxSpec{{Path: "INBOX", Name: "INBOX", Role: "inbox"}}); err != nil {
		t.Fatal(err)
	}
	boxes, _ := st.Mailboxes(ctx, a.ID)
	var list []store.NewMessage
	for i, from := range senders {
		at := time.Date(2026, 1, 5, 9, i, 0, 0, time.UTC)
		m := store.NewMessage{Link: store.LinkFlags{UID: uint32(i + 1), Seen: i%2 == 1}, MessageID: "a20-" + itoa(i) + "@" + account + ".example.org",
			Subject: "Treffen " + itoa(i), From: from, Size: 10, TextPlain: "Hallo Nummer " + itoa(i), TextUnquoted: "Hallo Nummer " + itoa(i),
			CleanVersion: 1, DateHeader: at, InternalDate: at}
		if i > 0 {
			m.InReplyTo = "a20-0@" + account + ".example.org"
			m.References = []string{m.InReplyTo}
		}
		list = append(list, m)
	}
	if _, err := st.ApplyBatch(ctx, store.MirrorBatch{AccountID: a.ID, MailboxID: boxes[0].ID, New: list}); err != nil {
		t.Fatal(err)
	}
	for {
		n, err := st.IndexBatch(ctx, 0, 100, search.NewStemmer().Build)
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			return
		}
	}
}

var a20Volatile = regexp.MustCompile(`"(cursor|next_cursor)":\s*"[^"]*"|"score":\s*[-0-9.e+]+`)

// a20Outputs sind Text und JSON der vier lesenden Kommandos mit Absendern.
func a20Outputs(t *testing.T) string {
	t.Helper()
	out := ""
	for _, args := range [][]string{
		{"search", "Hallo after:2025-01-01"}, {"search", "from:anna after:2025-01-01"}, {"search", "after:2025-01-01 -from:anna", "--explain"},
		{"search", "from:anna", "--explain", "--json"}, {"search", "after:2025-01-01", "--json"},
		{"mailbox", "overview", "1"}, {"mailbox", "overview", "1", "--json"},
		{"thread", "--message", "1", "--strip-quotes"}, {"thread", "--message", "1", "--json"},
		{"show", "1"}, {"show", "2", "--json"},
	} {
		code, stdout, stderr := run(t, args...)
		if code != ExitOK {
			t.Fatalf("%v: %d %s", args, code, stderr)
		}
		out += "### " + args[0] + " " + args[1] + " " + args[len(args)-1] + "\n" + a20Volatile.ReplaceAllString(stdout, `"volatile"`) + "\n"
	}
	return out
}

// Ohne Kontaktdatei ist jede Ausgabe Byte für Byte wie vor A20. Die
// Erwartung stammt aus dem Stand davor (main fcc8996), nicht aus diesem Code.
func TestA20WithoutContactsUnchanged(t *testing.T) {
	zone := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = zone })
	setupEnv(t)
	addTestAccount(t, "demo")
	seedA20(t, "demo", a20Senders)
	got := a20Outputs(t)
	golden := filepath.Join("testdata", "a20_ohne_kontakte.golden")
	if *a20Update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("output without contacts changed:\n%s\n--- want\n%s", got, want)
	}
}
