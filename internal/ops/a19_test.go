package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/provider"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// cleanRunner: alpha endet mit einer vorzeitig beendeten Neuaufbereitung,
// beta scheitert erst an der Sperre (mit Teilergebnis) und wird dann fertig.
type cleanRunner struct {
	beta int // nur in der Goroutine von beta
}

func (r *cleanRunner) Sync(_ context.Context, a store.Account, _ provider.Credential, _ SyncOptions, _ func(Progress)) (SyncOutput, error) {
	if a.Name == "alpha" {
		return SyncOutput{Account: a.Name, Cleaned: 4, CleanupDeferred: true}, nil
	}
	r.beta++
	if r.beta == 1 {
		return SyncOutput{Account: a.Name, Cleaned: 2, CleanupDeferred: true}, fmt.Errorf("%w: account %s", ErrSyncRunning, a.Name)
	}
	return SyncOutput{Account: a.Name, Cleaned: 1}, nil
}

// sync --watch --all: cleaned summiert sich über Versuche und Konten,
// cleanup_deferred gilt je Konto nach dem letzten Versuch und insgesamt,
// sobald ein Konto es meldet.
func TestA19CleanedOverAccounts(t *testing.T) {
	e := newAccountsEnv(t)
	if err := e.x.Registry.Register(SyncRun(e.st, Credentials{Secrets: e.sec}, &cleanRunner{})); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"alpha", "beta"} {
		in := demoInput()
		in["name"] = n
		if _, err := e.run("accounts.add", in, canary, false); err != nil {
			t.Fatal(err)
		}
	}
	defer func(f time.Duration) { allRetryFirst = f }(allRetryFirst)
	allRetryFirst = time.Millisecond
	res, err := e.x.Execute(context.Background(), Request{Key: adminKey, Actor: audit.ActorHuman, Operation: "sync.run",
		Input: json.RawMessage(`{"watch":true,"all":true}`)})
	if err != nil {
		t.Fatal(err)
	}
	out := res.Output.(SyncOutput)
	if out.Cleaned != 7 || !out.CleanupDeferred || len(out.Accounts) != 2 {
		t.Fatalf("total: %+v", out)
	}
	if a, b := out.Accounts[0], out.Accounts[1]; a.Cleaned != 4 || !a.CleanupDeferred || b.Cleaned != 3 || b.CleanupDeferred {
		t.Fatalf("accounts: %+v", out.Accounts)
	}
}
