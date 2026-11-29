package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/KNUFFIXX/postkauz/internal/store"
)

// a13Doctor liest doctor --json für die Felder aus A13.
type a13Doctor struct {
	Accounts []struct {
		Name     string  `json:"name"`
		Restored []int64 `json:"draft_copies_restored"`
		Probed   *bool   `json:"capabilities_probed"`
		Held     *int    `json:"drafts_held"`
		Overdue  *int    `json:"drafts_hold_overdue"`
	} `json:"accounts"`
	Notes []string `json:"notes"`
}

func a13DoctorRun(t *testing.T) a13Doctor {
	t.Helper()
	code, out, errs := run(t, "doctor", "--json")
	if code != ExitOK {
		t.Fatalf("doctor = %d %s", code, errs)
	}
	var rep a13Doctor
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	return rep
}

func a13Store(t *testing.T) (*store.SQLite, int64) {
	t.Helper()
	st, err := store.Open(filepath.Join(os.Getenv("POSTKAUZ_DATA_DIR"), "postkauz.db"))
	if err != nil {
		t.Fatal(err)
	}
	acc, err := st.AccountByName(context.Background(), "demo")
	if err != nil {
		t.Fatal(err)
	}
	return st, acc.ID
}

// A13 Teil 3 (a), (b): doctor zählt je Konto die Vermerke zurückgeholter
// Kopien (mit den Entwurf-IDs) und nennt Konten ohne gespeicherte Probe;
// beides sind Hinweise ohne Wirkung auf den Exit-Code.
// A13 Teil 1 (e): dazu drafts_held und drafts_hold_overdue.
func TestA13DoctorRestoredAndProbe(t *testing.T) {
	setupEnv(t)
	addTestAccount(t, "demo")
	rep := a13DoctorRun(t)
	a := rep.Accounts[0]
	if a.Restored == nil || len(a.Restored) != 0 || a.Probed == nil {
		t.Fatalf("fields: %+v", a)
	}
	st, acc := a13Store(t)
	if err := st.ExecForTest(`INSERT INTO drafts(id, account_id, kind, message_id_header, status, created_at, updated_at, closed_at,
		pushed_content_hash, remote_previous) VALUES (77, ?, 'new', 'pk.a13@example.org', 'abandoned', 1, 1, 1, 'h', '[]')`, acc); err != nil {
		t.Fatal(err)
	}
	if err := st.ExecForTest(`INSERT INTO meta(key, value) VALUES ('draft_restored/1/1/5', '{"uid": 9, "draft_id": 77}'),
		('draft_restored/1/1/0', '{"uid": 9, "draft_id": 77}')`); err != nil {
		t.Fatal(err)
	}
	if err := st.ExecForTest(`UPDATE accounts SET capabilities = '{}' WHERE id = ?`, acc); err != nil {
		t.Fatal(err)
	}
	// A13 Teil 1 (e): ein gehaltener und ein seit über einer Stunde
	// fälliger Entwurf (nie abgelegt).
	if err := st.ExecForTest(`INSERT INTO drafts(id, account_id, kind, message_id_header, status, created_at, updated_at, remote_previous)
		VALUES (78, ?, 'new', 'pk.h1@example.org', 'draft', 1, 1, '[]'), (79, ?, 'new', 'pk.h2@example.org', 'draft', 1, 1, '[]')`, acc, acc); err != nil {
		t.Fatal(err)
	}
	if err := st.ExecForTest(`INSERT INTO meta(key, value) VALUES ('draft_hold/78', '{"until":"2099-01-01T06:00:00Z","by":"cli","set_at":"2026-11-29T10:00:00Z"}'),
		('draft_hold/79', '{"until":"2020-01-01T06:00:00Z","by":"cli","set_at":"2019-11-29T10:00:00Z"}')`); err != nil {
		t.Fatal(err)
	}
	_ = st.Close()
	rep = a13DoctorRun(t)
	a = rep.Accounts[0]
	if !slices.Equal(a.Restored, []int64{77}) || *a.Probed || a.Held == nil || *a.Held != 1 || *a.Overdue != 1 {
		t.Fatalf("account = %+v", a)
	}
	notes := strings.Join(rep.Notes, "\n")
	if !strings.Contains(notes, "earlier copies of drafts 77 came back from the trash") || !strings.Contains(notes, "no stored result of the server check") {
		t.Fatalf("notes = %v", rep.Notes)
	}
}
