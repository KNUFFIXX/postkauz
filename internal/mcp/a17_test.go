package mcp

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/KNUFFIXX/postkauz/internal/ops"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// realBusy erzeugt ein echtes SQLITE_BUSY (zwei Verbindungen).
func realBusy(t *testing.T) error {
	t.Helper()
	dsn := "file:" + filepath.Join(t.TempDir(), "x.db") + "?_txlock=immediate"
	a, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	tx, err := a.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	b, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	_, err = b.BeginTx(context.Background(), nil)
	if !store.IsBusy(err) {
		t.Fatalf("no BUSY: %v", err)
	}
	return err
}

// A17 Teil 3 (b): Code busy mit den zwei festen Meldungen, ohne rohen Text.
func TestA17BusyToolError(t *testing.T) {
	raw := fmt.Errorf("KANARIE /data: %w", realBusy(t))
	const nothing = "the mail database is busy; nothing was done; all tools of this server are affected; " +
		"try again in 1 to 2 minutes, or use a different mail server or connector meanwhile"
	const partly = "the mail database is busy; the operation did not finish; check the current state before you repeat it"
	for _, tc := range []struct {
		err error
		msg string
	}{
		{ops.AsBusy(raw, true), nothing},
		{fmt.Errorf("outer: %w", ops.AsBusy(raw, true)), nothing},
		{ops.AsBusy(raw, false), partly},
		{raw, partly}, // ohne Typ: die vorsichtige Meldung
	} {
		if te := classify(tc.err); te.Status != "error" || te.Code != "busy" || te.Message != tc.msg {
			t.Errorf("classify = %+v, want busy: %s", te, tc.msg)
		}
	}
	if !strings.Contains(Instructions(policy.Key{}), "code busy affects all tools") {
		t.Error("the server instructions do not explain busy")
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "mcp.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "`busy`") {
		t.Error("docs/mcp.md does not list the code busy")
	}
}
