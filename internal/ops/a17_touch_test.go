package ops

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/store"
)

// touchRepo zählt die Schreibversuche für last_used_at.
type touchRepo struct {
	KeyRepo
	touched int
	err     error
}

func (r *touchRepo) TouchAPIKey(ctx context.Context, id int64, at time.Time) error {
	r.touched++
	if r.err != nil {
		return r.err
	}
	return r.KeyRepo.TouchAPIKey(ctx, id, at)
}

// Teil 2 (b): Scheitert nur last_used_at an der Schreibsperre, gilt die
// Anmeldung; geschrieben wird höchstens einmal je Minute, nach BUSY erst
// nach einer Minute wieder. Widerruf, Ablauf und andere Fehler bleiben.
func TestA17TouchToleratesBusy(t *testing.T) {
	st := a17Store(t, store.Options{BusyTimeout: 50 * time.Millisecond})
	ctx, now := context.Background(), time.Now()
	const secret = "pk_key_a17-test"
	id, err := st.CreateAPIKey(ctx, store.APIKey{Name: "agent", KeyHash: HashKey(secret), Role: "reader",
		Scopes: []string{"mail:read"}, ExpiresAt: now.Add(time.Hour), CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	repo := &touchRepo{KeyRepo: st}
	var notes []string
	auth := func(at time.Time) error {
		_, err := AuthenticateKey(ctx, repo, secret, at, func(name string) { notes = append(notes, name) })
		return err
	}
	release := a17Lock(t, st.Path())
	if err := auth(now); err != nil {
		t.Fatalf("busy must not refuse the key: %v", err)
	}
	if err := auth(now.Add(30 * time.Second)); err != nil || repo.touched != 1 {
		t.Fatalf("second try within a minute: %d writes, %v", repo.touched, err)
	}
	if len(notes) != 1 || notes[0] != "agent" {
		t.Fatalf("notes = %v, want the key name once", notes)
	}
	release()
	if err := auth(now.Add(61 * time.Second)); err != nil || repo.touched != 2 {
		t.Fatalf("after a minute: %d writes, %v", repo.touched, err)
	}
	if err := auth(now.Add(90 * time.Second)); err != nil || repo.touched != 2 {
		t.Fatalf("stored value younger than a minute: %d writes, %v", repo.touched, err)
	}
	repo.err = errors.New("disk I/O error")
	if err := auth(now.Add(5 * time.Minute)); !errors.Is(err, repo.err) {
		t.Fatalf("other errors stay errors, got %v", err)
	}
	if err := auth(now.Add(2 * time.Hour)); !errors.Is(err, ErrKeyExpired) {
		t.Fatalf("expiry: %v", err)
	}
	if _, err := st.RevokeAPIKey(ctx, id, now); err != nil {
		t.Fatal(err)
	}
	if err := auth(now); !errors.Is(err, ErrKeyRevoked) {
		t.Fatalf("revocation: %v", err)
	}
}
