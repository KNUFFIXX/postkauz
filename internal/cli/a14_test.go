package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// A14 Teil 3 (c): doctor --json zählt je Konto die Gruppen doppelter Zeilen
// (gleiche Message-ID, Größe und gleicher Inhalts-Hash); Fassungen mit
// anderem Inhalt, Zeilen ohne Message-ID und andere Konten zählen nicht.
func TestA14DoctorDuplicateGroups(t *testing.T) {
	setupEnv(t)
	addTestAccount(t, "demo")
	type doc struct {
		Accounts []struct {
			Dup *int `json:"duplicate_groups"`
		} `json:"accounts"`
		Notes []string `json:"notes"`
	}
	read := func() doc {
		t.Helper()
		code, out, errs := run(t, "doctor", "--json")
		if code != ExitOK {
			t.Fatalf("doctor = %d %s", code, errs)
		}
		var d doc
		if err := json.Unmarshal([]byte(out), &d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	if d := read(); d.Accounts[0].Dup == nil || *d.Accounts[0].Dup != 0 {
		t.Fatalf("empty: %+v", d.Accounts)
	}
	st, acc := a13Store(t)
	if err := st.ExecForTest(`INSERT INTO messages(account_id, message_id_header, size, content_hash, subject, created_at) VALUES
		(?1, 'a@example.org', 100, 'h1', 'x', 1), (?1, 'a@example.org', 100, 'h1', 'x', 1), (?1, 'a@example.org', 100, 'h1', 'x', 1),
		(?1, 'b@example.org', 100, 'h2', 'x', 1), (?1, 'b@example.org', 100, 'h2', 'x', 1),
		(?1, 'c@example.org', 100, 'h3', 'x', 1), (?1, 'c@example.org', 100, 'h4', 'x', 1),
		(?1, 'd@example.org', 100, 'h5', 'x', 1), (?1, 'd@example.org', 101, 'h5', 'x', 1),
		(?1, '', 100, 'h6', 'x', 1), (?1, '', 100, 'h6', 'x', 1),
		(?1, NULL, 100, 'h7', 'x', 1), (?1, NULL, 100, 'h7', 'x', 1)`, acc); err != nil {
		t.Fatal(err)
	}
	_ = st.Close()
	d := read()
	if d.Accounts[0].Dup == nil || *d.Accounts[0].Dup != 2 {
		t.Fatalf("duplicate_groups = %v", d.Accounts[0].Dup)
	}
	if !strings.Contains(strings.Join(d.Notes, "\n"), "account demo: 2 messages are stored twice or more") {
		t.Fatalf("notes = %v", d.Notes)
	}
}
