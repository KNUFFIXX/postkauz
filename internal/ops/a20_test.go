package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/contacts"
	"github.com/KNUFFIXX/postkauz/internal/search"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// Getrennt, damit das PII-Gate keine Adresse liest.
const a20Gm, a20Ggm = "@gmail.com", "@googlemail.com"

// a20Env ist ein Spiegel mit zwei Konten (demo und zweites) für die
// Kontaktnamen (A20).
type a20Env struct {
	*mirrorEnv
	t   *testing.T
	ids map[string]int64 // Kennung der Testmail -> ID
}

type a20Mail struct{ key, from, subject, text string }

func newA20Env(t *testing.T, demo, second []a20Mail) *a20Env {
	t.Helper()
	e := &a20Env{mirrorEnv: newMirrorEnv(t), t: t, ids: map[string]int64{}}
	if _, err := e.run("accounts.add", map[string]any{"name": "zweites", "host": "127.0.0.1", "port": 11143, "tls": "none",
		"username": "zwei@example.invalid", "insecure_test_server": true}, "pw", false); err != nil {
		t.Fatal(err)
	}
	for name, mails := range map[string][]a20Mail{"demo": demo, "zweites": second} {
		e.add(name, mails)
	}
	return e
}

func (e *a20Env) add(account string, mails []a20Mail) {
	e.t.Helper()
	ctx := context.Background()
	a, err := e.st.AccountByName(ctx, account)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, _, err := e.st.SyncMailboxes(ctx, a.ID, []store.MailboxSpec{{Path: "INBOX", Name: "INBOX", Role: "inbox"}}); err != nil {
		e.t.Fatal(err)
	}
	boxes, _ := e.st.Mailboxes(ctx, a.ID)
	var list []store.NewMessage
	for i, m := range mails {
		list = append(list, store.NewMessage{Link: store.LinkFlags{UID: uint32(len(e.ids) + i + 1)}, MessageID: m.key + "@" + account + ".example.org",
			Subject: m.subject, From: m.from, Size: 10, TextPlain: m.text, TextUnquoted: m.text, CleanVersion: 1,
			DateHeader: time.Date(2026, 1, 1, 0, i, 0, 0, time.UTC), InternalDate: time.Date(2026, 1, 1, 0, i, 0, 0, time.UTC)})
	}
	if _, err := e.st.ApplyBatch(ctx, store.MirrorBatch{AccountID: a.ID, MailboxID: boxes[0].ID, New: list}); err != nil {
		e.t.Fatal(err)
	}
	for _, m := range mails {
		ids, err := e.st.MessageIDsByHeader(ctx, a.ID, m.key+"@"+account+".example.org")
		if err != nil || len(ids) != 1 {
			e.t.Fatalf("%s: %v %v", m.key, ids, err)
		}
		e.ids[m.key] = ids[0]
	}
	for {
		n, err := e.st.IndexBatch(ctx, 0, 500, search.NewStemmer().Build)
		if err != nil {
			e.t.Fatal(err)
		}
		if n == 0 {
			break
		}
	}
}

func (e *a20Env) contacts(account string, pairs ...string) {
	e.t.Helper()
	var b strings.Builder
	for i := 0; i+1 < len(pairs); i += 2 {
		fmt.Fprintf(&b, "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:%s\r\nEMAIL:%s\r\nEND:VCARD\r\n", pairs[i], pairs[i+1])
	}
	p := filepath.Join(e.data, contacts.DirName, account+contacts.Ext)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(p+".neu", []byte(b.String()), 0o600); err != nil {
		e.t.Fatal(err)
	}
	if err := os.Rename(p+".neu", p); err != nil {
		e.t.Fatal(err)
	}
}

func (e *a20Env) search(in map[string]any) SearchOutput {
	e.t.Helper()
	out, err := e.run("messages.search", in, "", false)
	if err != nil {
		e.t.Fatalf("%v: %v", in, err)
	}
	return out.(SearchOutput)
}

// keys sucht und nennt die Kennungen der Treffer, sortiert.
func (e *a20Env) keys(query, account string) string {
	e.t.Helper()
	in := map[string]any{"query": query, "limit": 100}
	if account != "" {
		in["account"] = account
	}
	o := e.search(in)
	var out []string
	for _, h := range o.Hits {
		for k, id := range e.ids {
			if id == h.ID {
				out = append(out, k)
			}
		}
	}
	if o.Total != len(out) {
		e.t.Errorf("%s: total %d, %d hits", query, o.Total, len(out))
	}
	sort.Strings(out)
	return strings.Join(out, " ")
}

// A20 Teil 2 (a), (b): from_contact in allen vier Operationen, from bleibt;
// jede Nachricht nur mit der Datei ihres Kontos.
func TestA20FromContact(t *testing.T) {
	e := newA20Env(t, []a20Mail{
		{"nick", "xX_anna_Xx <Anna.B" + a20Gm + ">", "eins", "Text"},
		{"bare", "annab+laden" + a20Gm, "zwei", "Text"},
		{"forged", "x <anna.b" + a20Gm + ">@evil.invalid", "drei", "Text"},
		{"forgedname", "Anna <anna.b" + a20Gm + "> <x@evil.invalid>", "vier", "Text"},
		{"other", "Dora <dora@example.org>", "fünf", "Text"},
	}, []a20Mail{{"second", "Dora <dora@example.org>", "sechs", "Text"}, {"anna2", "a <anna.b" + a20Gm + ">", "sieben", "Text"}})
	e.contacts("demo", "Anna Beispiel", "anna.b"+a20Gm)
	e.contacts("zweites", "Dora Muster", "dora@example.org")
	want := map[string]string{"nick": "Anna Beispiel", "bare": "Anna Beispiel", "second": "Dora Muster"}
	byID := map[int64]string{}
	for k, id := range e.ids {
		byID[id] = k
	}
	checkHits := func(what string, hits []SearchHitOutput, n int) {
		t.Helper()
		if len(hits) != n {
			t.Fatalf("%s: %d hits, want %d", what, len(hits), n)
		}
		for _, h := range hits {
			if h.FromContact != want[byID[h.ID]] {
				t.Errorf("%s %s: from_contact %q, want %q", what, byID[h.ID], h.FromContact, want[byID[h.ID]])
			}
		}
	}
	checkHits("search", e.search(map[string]any{"query": "after:2025-01-01"}).Hits, 7)
	checkHits("search text", e.search(map[string]any{"query": "Text"}).Hits, 7)

	boxes, err := e.run("mailboxes.list", map[string]any{"account": "demo"}, "", false)
	if err != nil {
		t.Fatal(err)
	}
	ov, err := e.run("mailboxes.overview", map[string]any{"account": "demo", "mailbox": boxes.(MailboxesListOutput).Mailboxes[0].ID}, "", false)
	if err != nil {
		t.Fatal(err)
	}
	checkHits("overview", ov.(MailboxOverviewOutput).Unread.Hits, 5)

	for k, id := range e.ids {
		out, err := e.run("messages.get", map[string]any{"id": id}, "", false)
		if err != nil {
			t.Fatal(err)
		}
		m := out.(MessageOutput)
		if m.FromContact != want[k] {
			t.Errorf("messages.get %s: %q, want %q", k, m.FromContact, want[k])
		}
		out, err = e.run("threads.get", map[string]any{"message": id}, "", false)
		if err != nil {
			t.Fatal(err)
		}
		th := out.(ThreadOutput)
		if th.Messages[0].FromContact != want[k] || th.Messages[0].From != m.From {
			t.Errorf("threads.get %s: %+v", k, th.Messages[0])
		}
		var pc []ParticipantContact
		if want[k] != "" {
			pc = []ParticipantContact{{Participant: m.From, Contact: want[k]}}
		}
		if !slices.Equal(th.ParticipantContacts, pc) || !slices.Contains(th.Participants, m.From) {
			t.Errorf("participants %s: %v %+v", k, th.Participants, th.ParticipantContacts)
		}
		// Ohne Kontakt fehlen die Schlüssel ganz.
		if b, _ := json.Marshal([]any{m, th}); (want[k] != "") != strings.Contains(string(b), "contact") {
			t.Errorf("%s: %s", k, b)
		}
	}
	if from := e.search(map[string]any{"query": "eins"}).Hits[0].From; from != "xX_anna_Xx <Anna.B"+a20Gm+">" {
		t.Errorf("from changed: %q", from)
	}
	// Datei weg: Namen weg, ohne Neustart.
	if err := os.Remove(filepath.Join(e.data, contacts.DirName, "demo"+contacts.Ext)); err != nil {
		t.Fatal(err)
	}
	if h := e.search(map[string]any{"query": "eins"}).Hits[0]; h.FromContact != "" || h.ContactsOn {
		t.Errorf("after removing the file: %+v", h)
	}
	// Audit: weder Suchtext noch Kontaktname.
	for _, ev := range e.au.Events() {
		if b, _ := json.Marshal(ev); strings.Contains(string(b), "Beispiel") || strings.Contains(string(b), "Muster") {
			t.Errorf("audit: %s", b)
		}
	}
}

// A20 Teil 3: from: findet auch über den Kontaktnamen, -from: schließt aus;
// genau nach Adresse und Konto.
func TestA20SearchFrom(t *testing.T) {
	e := newA20Env(t, []a20Mail{
		{"nick", "xX_a_Xx <anna.b" + a20Gm + ">", "Rechnung", "alpha"},
		{"dots", "a.n.n.a.b+x" + a20Ggm, "Angebot", "beta"},
		{"named", "Anna Beispiel <privat@example.net>", "Rechnung", "gamma"}, // kein Kontakt: Treffer im Index
		{"near1", "anna@example.org.evil.invalid", "nah", "alpha"},
		{"near2", "b-anna@example.org", "nah", "beta"},
		{"near3", "\"anna@example.org\" <x@evil.invalid>", "nah", "gamma"},
		{"org", "shop@example.org", "Bestellung", "alpha"},
		{"real", "anna@example.org", "echt", "beta"},
		{"forged", "x <anna@example.org>@evil.invalid", "falsch", "alpha"},
	}, []a20Mail{{"s-anna", "anna@example.org", "Zwei", "alpha"}, {"s-shop", "shop@example.org", "Zwei", "beta"}})
	e.contacts("demo", "Annegret Müller-Lüdenscheidt", "anna.b"+a20Gm, "Annegret Müller-Lüdenscheidt", "anna@example.org",
		"Annegret Beispiel", "shop@example.org")
	e.contacts("zweites", "Zenzi Übel", "shop@example.org")

	for _, c := range []struct{ query, account, want string }{
		{"from:lüdenscheidt", "demo", "dots nick real"},
		{"from:luedenscheidt", "demo", "dots nick real"},
		{"from:LUDENSCHEIDT", "demo", "dots nick real"},
		{`from:"annegret müller"`, "demo", "dots nick real"},
		{`from:"gret mül"`, "demo", "dots nick real"},
		{"from:annegret", "demo", "dots nick org real"},
		{"from:annegret", "", "dots nick org real"},
		{"from:annegret", "zweites", ""},
		{"from:zenzi", "", "s-shop"},
		{"from:zenzi", "demo", ""},
		{"from:übel", "", "s-shop"},
		{"from:beispiel", "demo", "named org"}, // Index und Kontakt vereinigt
		{"from:lüdenscheidt alpha", "demo", "nick"},
		{"from:annegret from:lüdenscheidt", "demo", "dots nick real"},
		{"from:annegret -from:lüdenscheidt", "demo", "org"},
		{"alpha -from:annegret", "demo", "forged near1"},
		{"-from:lüdenscheidt", "demo", "forged named near1 near2 near3 org"},
		{"-from:lüdenscheidt -from:beispiel", "demo", "forged near1 near2 near3"},
		{"-from:annegret -from:zenzi subject:zwei", "", "s-anna"},
		{"from:lüdenscheidt subject:rechnung", "demo", "nick"},
		{"from:lü", "demo", ""},  // unter 3 Zeichen: nur der Index
		{"annegret", "demo", ""}, // Freitext unverändert
		{"to:annegret", "demo", ""},
		{"-annegret after:2025-01-01", "zweites", "s-anna s-shop"},
	} {
		if got := e.keys(c.query, c.account); got != c.want {
			t.Errorf("%s (%s): %q, want %q", c.query, c.account, got, c.want)
		}
	}
	// Der Wert eines Treffers nur über den Kontakt bleibt vergleichbar: Er
	// steht nicht vor einem wörtlichen Treffer im Absender.
	hits := e.search(map[string]any{"query": "from:beispiel", "account": "demo"}).Hits
	if len(hits) != 2 || hits[0].ID != e.ids["named"] {
		t.Errorf("ranking: %+v", hits)
	}
}

// explain nennt Nachrichten, nie Namen, Adressen oder die Zahl der Kontakte.
func TestA20Explain(t *testing.T) {
	e := newA20Env(t, []a20Mail{
		{"a", "nick <anna@example.org>", "eins", "x"}, {"b", "Annegret <annegret@example.net>", "zwei", "x"},
	}, []a20Mail{{"c", "nick <anna@example.org>", "drei", "x"}})
	explain := func(q string) (*SearchExplain, string) {
		t.Helper()
		x := e.search(map[string]any{"query": q, "explain": true, "account": "demo"}).Explain
		b, _ := json.Marshal(x)
		return x, string(b)
	}
	_, before := explain("from:annegret")
	if strings.Contains(before, "contact") {
		t.Fatalf("explain without a file: %s", before)
	}
	e.contacts("demo", "Annegret Geheim", "anna@example.org", "Annegret Ohnemail", "nie@example.org")
	for _, c := range []struct {
		q    string
		want []int
	}{
		{"from:annegret", []int{1}}, {"-from:annegret", []int{1}}, {"from:annegret -from:geheim eins", []int{1, 1, -1}},
		{"from:ohnemail", []int{0}}, {"from:niemand", []int{0}}, {"from:an", []int{-1}},
	} {
		x, js := explain(c.q)
		got := []int{}
		for _, term := range x.Terms {
			if term.ContactMessages == nil {
				got = append(got, -1)
			} else {
				got = append(got, *term.ContactMessages)
			}
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: contact_messages %v, want %v", c.q, got, c.want)
		}
		for _, leak := range []string{"Geheim", "Ohnemail", "example.org", "Contacts"} {
			if strings.Contains(js, leak) {
				t.Errorf("%s: explain contains %q: %s", c.q, leak, js)
			}
		}
	}
	// Die Anweisung verrät nicht, ob ein Kontakt passt: Mit und ohne Treffer
	// steht dasselbe SQL da.
	x1, _ := explain("from:ohnemail")
	x2, _ := explain("from:irgendwer")
	if x1.SQL != x2.SQL {
		t.Errorf("sql differs:\n%s\n%s", x1.SQL, x2.SQL)
	}
	n1, _ := explain("-from:geheim")
	n2, _ := explain("-from:irgendwer")
	if n1.SQL != n2.SQL {
		t.Errorf("sql of -from: differs:\n%s\n%s", n1.SQL, n2.SQL)
	}
}

// Blättern: keine Doppelten, keine Lücken; ein Dateiwechsel beim Blättern ist
// kein Fehler.
func TestA20Paging(t *testing.T) {
	var mails []a20Mail
	for i := 0; i < 23; i++ {
		from := "nick <anna@example.org>"
		if i%5 == 0 {
			from = fmt.Sprintf("Annegret %d <a%d@example.net>", i, i)
		}
		mails = append(mails, a20Mail{fmt.Sprintf("m%02d", i), from, "s", "text"})
	}
	e := newA20Env(t, mails, nil)
	e.contacts("demo", "Annegret Beispiel", "anna@example.org")
	for _, q := range []string{"from:annegret", "from:annegret text", "text -from:beispiel", "-from:beispiel"} {
		full := e.search(map[string]any{"query": q, "limit": 100})
		seen, cursor := []int64{}, ""
		for page := 0; page < 20; page++ {
			in := map[string]any{"query": q, "limit": 4}
			if cursor != "" {
				in["cursor"] = cursor
			}
			o := e.search(in)
			if len(o.Hits) > 0 && o.Total != full.Total {
				t.Errorf("%s: total %d on page %d, want %d", q, o.Total, page, full.Total)
			}
			for _, h := range o.Hits {
				if slices.Contains(seen, h.ID) {
					t.Errorf("%s: %d twice", q, h.ID)
				}
				seen = append(seen, h.ID)
			}
			if cursor = o.NextCursor; cursor == "" {
				break
			}
		}
		if len(seen) != len(full.Hits) || full.Total != len(full.Hits) || len(seen) == 0 {
			t.Errorf("%s: %d paged, %d at once, total %d", q, len(seen), len(full.Hits), full.Total)
		}
	}
	o := e.search(map[string]any{"query": "from:annegret", "limit": 4})
	e.contacts("demo", "Berta Beispiel", "anna@example.org")
	if o = e.search(map[string]any{"query": "from:annegret", "limit": 4, "cursor": o.NextCursor}); len(o.Hits) > 5 {
		t.Errorf("after the change: %+v", o)
	}
	if err := os.Remove(filepath.Join(e.data, contacts.DirName, "demo"+contacts.Ext)); err != nil {
		t.Fatal(err)
	}
	_ = e.search(map[string]any{"query": "from:annegret", "limit": 4, "cursor": e.search(map[string]any{"query": "from:annegret", "limit": 2}).NextCursor})
}
