package store

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Teil 2 (a), (c): Ohne Arbeit nimmt keine dieser Funktionen die
// Schreibsperre; eine fremde Sperre hält sie nicht auf.
func TestA17NothingToDoTakesNoLock(t *testing.T) {
	st := openA17(t, Options{})
	ctx, now := context.Background(), time.Now()
	acct, err := st.CreateAccount(ctx, Account{Name: "demo", Email: "demo@example.org", Host: "mail.example.org", Port: 993, TLS: "tls",
		Username: "demo", AuthType: "password", CredentialRef: "account/demo"})
	if err != nil {
		t.Fatal(err)
	}
	boxes := []MailboxSpec{{Path: "INBOX", Name: "INBOX", Role: "inbox"}, {Path: "Archiv", Name: "Archiv"}}
	if _, _, err := st.SyncMailboxes(ctx, acct, boxes); err != nil {
		t.Fatal(err)
	}
	mbs, err := st.Mailboxes(ctx, acct)
	if err != nil {
		t.Fatal(err)
	}
	mb := mbs[0].ID
	if err := st.SetSentBoxMark(ctx, mb, 7, 42); err != nil {
		t.Fatal(err)
	}
	if _, ran, err := st.RequeueTransientFailed(ctx, acct); err != nil || !ran {
		t.Fatalf("first requeue: ran %v, %v", ran, err)
	}
	v1, err := st.RecordPolicy(ctx, strings.Repeat("a", 64), "{}", now)
	if err != nil {
		t.Fatal(err)
	}
	defer foreignLock(t, st.Path())()
	for name, f := range map[string]func() error{
		"ClaimJob": func() error {
			_, ok, err := st.ClaimJob(ctx, JobExtract, acct, "w", time.Minute, false)
			return wantIdle(ok, err)
		},
		"ClaimSyncJob": func() error {
			_, ok, err := st.ClaimSyncJob(ctx, acct, "w", time.Minute, true)
			return wantIdle(ok, err)
		},
		"PruneJobs": func() error { return st.PruneJobs(ctx, now) },
		"RequeueSkipped": func() error {
			n, err := st.RequeueSkipped(ctx, acct, "pdftotext is not installed")
			return wantIdle(n != 0, err)
		},
		"ClearAccountError": func() error {
			changed, err := st.ClearAccountError(ctx, acct)
			return wantIdle(changed, err)
		},
		"ThreadUnassigned": func() error {
			n, err := st.ThreadUnassigned(ctx, acct, 100)
			return wantIdle(n != 0, err)
		},
		"RecordPolicy": func() error {
			v, err := st.RecordPolicy(ctx, strings.Repeat("a", 64), "{}", now)
			return wantIdle(v != v1, err)
		},
		"EnsureDraftPushJob": func() error {
			made, err := st.EnsureDraftPushJob(ctx, acct, now)
			return wantIdle(made, err)
		},
		"EnsureActionJob": func() error {
			made, err := st.EnsureActionJob(ctx, acct, now)
			return wantIdle(made, err)
		},
		"ExpireActions": func() error {
			n, err := st.ExpireActions(ctx, now)
			return wantIdle(n != 0, err)
		},
		"RequeueTransientFailed": func() error {
			_, ran, err := st.RequeueTransientFailed(ctx, acct)
			return wantIdle(ran, err)
		},
		"SyncMailboxes": func() error {
			added, removed, err := st.SyncMailboxes(ctx, acct, boxes)
			return wantIdle(len(added)+len(removed) > 0, err)
		},
		"SetSentBoxMark": func() error { return st.SetSentBoxMark(ctx, mb, 7, 42) },
		"ClearSkipped":   func() error { return st.ClearSkipped(ctx, mb) },
	} {
		start := time.Now()
		if err := f(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if d := time.Since(start); d > time.Second {
			t.Errorf("%s waited %s", name, d)
		}
	}
}

func wantIdle(did bool, err error) error {
	if err == nil && did {
		return errors.New("reports work although there was none")
	}
	return err
}

// Offene Arbeit mit schon eingereihtem Job ist für die Ensure-Funktionen
// keine Arbeit; ein geänderter Ordnername, eine neue Marke schon.
func TestA17PreCheckSeesOpenJobAndChanges(t *testing.T) {
	st := openA17(t, Options{BusyTimeout: piece})
	ctx, now := context.Background(), time.Now()
	acct, err := st.CreateAccount(ctx, Account{Name: "demo", Email: "demo@example.org", Host: "mail.example.org", Port: 993, TLS: "tls",
		Username: "demo", AuthType: "password", CredentialRef: "account/demo"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ExecForTest(`INSERT INTO drafts(account_id, kind, message_id_header, created_by, status, remote_state, created_at, updated_at) VALUES (1, 'new', 'a17@example.org', 'cli', 'draft', 'pending', 1, 1)`); err != nil {
		t.Fatal(err)
	}
	if err := st.ExecForTest(`DELETE FROM jobs`); err != nil {
		t.Fatal(err)
	}
	if made, err := st.EnsureDraftPushJob(ctx, acct, now); err != nil || !made {
		t.Fatalf("no job for a waiting draft: %v %v", made, err)
	}
	if _, _, err := st.SyncMailboxes(ctx, acct, []MailboxSpec{{Path: "INBOX", Name: "INBOX", Role: "inbox"}}); err != nil {
		t.Fatal(err)
	}
	release := foreignLock(t, st.Path())
	if made, err := st.EnsureDraftPushJob(ctx, acct, now); err != nil || made {
		t.Fatalf("open job: %v %v, want nothing to do", made, err)
	}
	if _, _, err := st.SyncMailboxes(ctx, acct, []MailboxSpec{{Path: "INBOX", Name: "Eingang", Role: "inbox"}}); !IsBusy(err) {
		t.Fatalf("a new mailbox name needs the lock, got %v", err)
	}
	release()
	if _, _, err := st.SyncMailboxes(ctx, acct, []MailboxSpec{{Path: "INBOX", Name: "Eingang", Role: "inbox"}}); err != nil {
		t.Fatal(err)
	}
	if m, err := st.Mailboxes(ctx, acct); err != nil || m[0].Name != "Eingang" {
		t.Fatalf("mailbox %+v, %v", m, err)
	}
}

// Die Vorprüfung schreibt nie, auch nicht über eine Abfrage mit RETURNING.
func TestA17ProbeNeverWrites(t *testing.T) {
	st := openA17(t, Options{})
	ctx := context.Background()
	for _, f := range []func(*writeTx) error{
		func(tx *writeTx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO meta(key, value) VALUES ('a17/p1', '1')`)
			return err
		},
		func(tx *writeTx) error {
			var k string
			return tx.QueryRowContext(ctx, `INSERT INTO meta(key, value) VALUES ('a17/p2', '1') RETURNING key`).Scan(&k)
		},
		func(tx *writeTx) error {
			_, err := tx.QueryContext(ctx, `INSERT INTO meta(key, value) VALUES ('a17/p3', '1') RETURNING key`) //nolint:sqlclosecheck // Fehler erwartet
			return err
		},
	} {
		if would, err := st.db.probe(ctx, f); !would || err == nil {
			t.Fatalf("probe = %v, %v; want the write to be reported", would, err)
		}
	}
	if n, err := st.QueryIntForTest(`SELECT count(*) FROM meta WHERE key LIKE 'a17/%'`); err != nil || n != 0 {
		t.Fatalf("rows written by the pre-check: %d (%v)", n, err)
	}
}

// Wettlauf: Mehrere Arbeiter sehen denselben Job in der Vorprüfung; genau
// einer bekommt ihn.
func TestA17ClaimJobRace(t *testing.T) {
	st := openA17(t, Options{})
	other, err := OpenWith(st.Path(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	ctx := context.Background()
	for i := range 20 {
		if err := st.ExecForTest(`DELETE FROM jobs`); err != nil {
			t.Fatal(err)
		}
		if err := st.ExecForTest(`INSERT INTO jobs(type, payload, run_at, key_id) VALUES ('sync', '{"account_id":1}', 0, 'system')`); err != nil {
			t.Fatal(err)
		}
		var got atomic.Int32
		var wg sync.WaitGroup
		start := make(chan struct{})
		for _, s := range []*SQLite{st, other, st, other} {
			wg.Go(func() {
				<-start
				_, ok, err := s.ClaimJob(ctx, JobSync, 1, "w", time.Minute, false)
				if err != nil {
					t.Error(err)
				}
				if ok {
					got.Add(1)
				}
			})
		}
		close(start)
		wg.Wait()
		if got.Load() != 1 {
			t.Fatalf("round %d: %d workers got the job, want 1", i, got.Load())
		}
	}
}
