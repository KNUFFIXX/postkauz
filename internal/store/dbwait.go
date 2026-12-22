package store

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"runtime"
	"strings"
	"time"

	sqlite "modernc.org/sqlite"
)

// Warten auf die Schreibsperre (A17 Teil 1; docs/architektur.md, Abschnitt 7).
//
// SQLite wartet selbst höchstens busy_timeout (ein „Stück", höchstens 5 s)
// und hört dabei nicht auf den Kontext (gemessen mit modernc.org/sqlite
// v1.60.1). Hintergrundläufe sollen einen Stau von rund einer Minute
// überstehen, Strg+C soll trotzdem schnell wirken. Deshalb wiederholt
// writeDB in Go: den Beginn einer Schreibtransaktion, einzelne
// Schreibbefehle außerhalb einer Transaktion (ExecContext) und den
// Audit-Eintrag (sqliteAudit.AppendID). Dort ist bei BUSY noch nichts
// geschrieben. Zwischen zwei Stücken entscheidet der Kontext.
//
// Nie wiederholt werden Befehle innerhalb einer Transaktion und Commit.
// Bei einem Stück bleiben außerdem:
//   - CreateAPIKey und DeleteUnreferencedBlobRows (Schreiben über eine
//     Abfrage mit RETURNING),
//   - die Wege über eine eigene Verbindung (Migration, Audit-Archiv),
//   - VACUUM INTO (SnapshotTo, Migrations-Snapshot): liest nur, und ein
//     zweiter Versuch träfe womöglich auf eine nicht mehr leere Zieldatei,
//   - der Audit-Eintrag oauth.refresh (OnePiece): Währenddessen steht eine
//     offene, nicht angemeldete Verbindung zum Mailserver still.

// DefaultSlowWrite: Ab dieser Dauer (Warten oder Halten) schreibt der Store
// eine Zeile „slow write transaction" (A17 Teil 4 (c)).
const DefaultSlowWrite = 2 * time.Second

// minBusyPause: Kommt BUSY zurück, ohne dass SQLite gewartet hat, kreist
// die Wiederholung nicht ungebremst.
const minBusyPause = 50 * time.Millisecond

// IsBusy meldet, ob err von einer fremden Schreibsperre stammt
// (SQLITE_BUSY samt erweiterter Codes), über den Typ, nicht über den Text.
func IsBusy(err error) bool {
	var e *sqlite.Error
	return errors.As(err, &e) && e.Code()&0xff == 5
}

type (
	detachedKey struct{}
	onePieceKey struct{}
)

// Detach löst Schreibzugriffe vom Abbruch des Kontexts (wie
// context.WithoutCancel), ohne das Warten auf die Schreibsperre davon zu
// lösen: Ist ctx schon beendet, wartet der Zugriff genau ein Stück; endet
// er währenddessen, ist nach dem laufenden Stück Schluss. Sonst gilt die
// Wartezeit der Rolle.
func Detach(ctx context.Context) context.Context {
	return context.WithValue(context.WithoutCancel(ctx), detachedKey{}, ctx)
}

// DetachGrace ist Detach mit einer Frist, die erst mit dem Ende von ctx zu
// laufen beginnt.
func DetachGrace(ctx context.Context, grace time.Duration) (context.Context, context.CancelFunc) {
	if ctx.Err() != nil {
		return context.WithTimeout(Detach(ctx), grace)
	}
	c, cancel := context.WithCancel(Detach(ctx))
	stop := context.AfterFunc(ctx, func() {
		t := time.NewTimer(grace)
		defer t.Stop()
		select {
		case <-t.C:
			cancel()
		case <-c.Done():
		}
	})
	return c, func() { stop(); cancel() }
}

// OnePiece begrenzt das Warten der Zugriffe mit diesem Kontext auf ein
// Stück (busy_timeout), auch in der Rolle Hintergrund.
func OnePiece(ctx context.Context) context.Context {
	return context.WithValue(ctx, onePieceKey{}, true)
}

// stopWaiting: Nach dem Ende des Kontexts (auch des ursprünglichen hinter
// Detach) beginnt kein neues Stück.
func stopWaiting(ctx context.Context) bool {
	for ctx != nil {
		if ctx.Err() != nil || ctx.Value(onePieceKey{}) != nil {
			return true
		}
		ctx, _ = ctx.Value(detachedKey{}).(context.Context)
	}
	return false
}

// writeDB ist *sql.DB mit den Wartezeiten der Rolle; alle Schreibzugriffe
// des Stores laufen darüber.
type writeDB struct {
	*sql.DB
	// wait: gesamte Wartezeit auf die Schreibsperre; nicht größer als ein
	// Stück heißt: keine Wiederholung (Rolle Werkzeug).
	wait time.Duration
	log  *slog.Logger // nil: keine Zeilen über langsame Transaktionen
	slow time.Duration
}

// retry ruft fn, bis es etwas anderes als BUSY liefert, die Wartezeit
// abgelaufen ist oder der Kontext endet. begun ist der Beginn des letzten
// Versuchs.
func (d *writeDB) retry(ctx context.Context, fn func() error) error {
	start := time.Now()
	for {
		begun := time.Now()
		err := fn()
		if err == nil || !IsBusy(err) || time.Since(start) >= d.wait || stopWaiting(ctx) {
			return err
		}
		if rest := minBusyPause - time.Since(begun); rest > 0 {
			time.Sleep(rest)
		}
	}
}

// single führt einen einzelnen Schreibbefehl außerhalb einer Transaktion
// aus. Warten und Schreiben sind dort nicht zu trennen: wait_ms ist die
// ganze Dauer.
func (d *writeDB) single(ctx context.Context, fn func() error) error {
	pcs := d.callers()
	start := time.Now()
	err := d.retry(ctx, fn)
	d.logSlow(pcs, time.Since(start), 0)
	return err
}

// ExecContext führt einen einzelnen Schreibbefehl aus (siehe oben).
func (d *writeDB) ExecContext(ctx context.Context, query string, args ...any) (res sql.Result, err error) {
	err = d.single(ctx, func() (e error) {
		res, e = d.DB.ExecContext(ctx, query, args...)
		return e
	})
	return res, err
}

// BeginTx beginnt eine Schreibtransaktion (BEGIN IMMEDIATE) und wartet
// dafür nach der Rolle.
func (d *writeDB) BeginTx(ctx context.Context, opts *sql.TxOptions) (*writeTx, error) {
	return d.begin(func(fn func() error) error { return d.retry(ctx, fn) },
		func() (*sql.Tx, error) { return d.DB.BeginTx(ctx, opts) })
}

// beginConn beginnt eine Schreibtransaktion auf einer eigenen Verbindung
// (Migration, Audit-Archiv): ein Stück, aber gemessen.
func (d *writeDB) beginConn(ctx context.Context, conn *sql.Conn) (*writeTx, error) {
	return d.begin(func(fn func() error) error { return fn() },
		func() (*sql.Tx, error) { return conn.BeginTx(ctx, nil) })
}

func (d *writeDB) begin(try func(func() error) error, open func() (*sql.Tx, error)) (*writeTx, error) {
	pcs := d.callers()
	start := time.Now()
	var tx *sql.Tx
	err := try(func() (e error) {
		tx, e = open()
		return e
	})
	now := time.Now()
	if err != nil {
		d.logSlow(pcs, now.Sub(start), 0)
		return nil, err
	}
	return &writeTx{Tx: tx, db: d, pcs: pcs, waited: now.Sub(start), begun: now}, nil
}

// writeTx ist eine Schreibtransaktion, die ihre Dauer misst.
type writeTx struct {
	*sql.Tx
	db     *writeDB
	pcs    []uintptr
	waited time.Duration
	begun  time.Time
	ended  bool
	// probe: Vorprüfung in einer Lese-Transaktion (writeIfNeeded);
	// wouldWrite: Ein Befehl hätte geschrieben.
	probe      bool
	wouldWrite bool
}

// errWouldWrite: Eine Vorprüfung ist bei Schreibarbeit angekommen.
var errWouldWrite = errors.New("store: the read-only check found something to write")

// ExecContext schreibt; in der Vorprüfung meldet es nur die Arbeit.
func (t *writeTx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if t.probe {
		t.wouldWrite = true
		return nil, errWouldWrite
	}
	return t.Tx.ExecContext(ctx, query, args...)
}

// PrepareContext dient im Store nur dem Schreiben (index.go).
func (t *writeTx) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	if t.probe {
		t.wouldWrite = true
		return nil, errWouldWrite
	}
	return t.Tx.PrepareContext(ctx, query)
}

// QueryContext liest; INSERT … RETURNING u. Ä. gilt in der Vorprüfung als
// Schreiben.
func (t *writeTx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if t.probe && !isSelect(query) {
		t.wouldWrite = true
		return nil, errWouldWrite
	}
	return t.Tx.QueryContext(ctx, query, args...)
}

// QueryRowContext wie QueryContext; *sql.Row trägt keinen eigenen Fehler,
// deshalb kommt in der Vorprüfung eine leere Zeile zurück (ihr Ergebnis
// zählt nicht, writeIfNeeded sieht nur wouldWrite).
func (t *writeTx) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	if t.probe && !isSelect(query) {
		t.wouldWrite = true
		return t.Tx.QueryRowContext(ctx, `SELECT 1 WHERE 0`)
	}
	return t.Tx.QueryRowContext(ctx, query, args...)
}

// isSelect: Im Store beginnt jede reine Abfrage in einer Transaktion mit
// SELECT; alles andere gilt vorsichtshalber als Schreiben.
func isSelect(query string) bool {
	q := strings.TrimLeft(query, " \t\r\n")
	return len(q) >= 6 && strings.EqualFold(q[:6], "SELECT")
}

// probe führt fn in einer Lese-Transaktion aus: einheitlicher Stand ohne
// Schreibsperre (modernc beginnt mit ReadOnly trotz _txlock=immediate ohne
// sie). Geschrieben wird darin nie: Schreibbefehle erreichen SQLite nicht.
// wouldWrite: fn ist bei einem angekommen, sein Ergebnis zählt dann nicht.
func (d *writeDB) probe(ctx context.Context, fn func(*writeTx) error) (wouldWrite bool, err error) {
	tx, err := d.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	t := &writeTx{Tx: tx, db: d, probe: true, ended: true}
	err = fn(t)
	return t.wouldWrite, err
}

// writeIfNeeded nimmt die Schreibsperre nur, wenn fn etwas zu schreiben hat
// (A17 Teil 2): fn läuft zuerst lesend (probe). Kommt es dort ohne
// Schreibbefehl aus, gilt sein Ergebnis. Sonst endet die Lese-Transaktion,
// und fn läuft von vorn in einer Schreibtransaktion, prüft dort also alles
// noch einmal; dazwischen kann ein anderer Prozess geschrieben haben. So
// steht jede Bedingung nur einmal da. fn setzt seine Ergebnisse am Anfang
// zurück und hat keine Wirkung außerhalb der Transaktion.
func (d *writeDB) writeIfNeeded(ctx context.Context, fn func(*writeTx) error) error {
	if would, err := d.probe(ctx, fn); !would {
		return err
	}
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// execIf führt einen einzelnen Schreibbefehl nur aus, wenn die Bedingung
// cond (ein SQL-Ausdruck) lesend zutrifft; der Befehl enthält dieselbe
// Bedingung und prüft sie damit noch einmal. Liefert die Zahl der Zeilen.
func (d *writeDB) execIf(ctx context.Context, cond string, condArgs []any, query string, args ...any) (int64, error) {
	var needed bool
	if err := d.DB.QueryRowContext(ctx, `SELECT `+cond, condArgs...).Scan(&needed); err != nil || !needed {
		return 0, err
	}
	res, err := d.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// Commit schließt ab; ein Fehler wird nie wiederholt.
func (t *writeTx) Commit() error {
	err := t.Tx.Commit()
	t.end()
	return err
}

// Rollback nimmt zurück (nach Commit wirkungslos wie bei sql.Tx).
func (t *writeTx) Rollback() error {
	err := t.Tx.Rollback()
	t.end()
	return err
}

func (t *writeTx) end() {
	if t.ended {
		return
	}
	t.ended = true
	t.db.logSlow(t.pcs, t.waited, time.Since(t.begun))
}

// callers merkt sich den Aufrufer, solange jemand die Zeilen haben will.
func (d *writeDB) callers() []uintptr {
	if d.log == nil {
		return nil
	}
	pcs := make([]uintptr, 12)
	return pcs[:runtime.Callers(3, pcs)]
}

// logSlow schreibt eine Zeile, wenn Warten oder Halten zu lange dauerte:
// nur Funktionsname und Zeiten, nie SQL oder Werte.
func (d *writeDB) logSlow(pcs []uintptr, waited, held time.Duration) {
	if d.log == nil || (waited <= d.slow && held <= d.slow) {
		return
	}
	d.log.Warn("slow write transaction", "func", callerName(pcs), "wait_ms", waited.Milliseconds(), "hold_ms", held.Milliseconds())
}

// callerName ist die erste Funktion außerhalb der Hülle und von DraftTx.
func callerName(pcs []uintptr) string {
	if len(pcs) == 0 {
		return ""
	}
	frames := runtime.CallersFrames(pcs)
	for {
		f, more := frames.Next()
		name := f.Function[strings.LastIndexByte(f.Function, '/')+1:]
		if !strings.HasPrefix(name, "store.(*writeDB).") && !strings.HasPrefix(name, "store.(*SQLite).DraftTx") &&
			!strings.HasPrefix(name, "drafts.(*Service).tx") {
			return name
		}
		if !more {
			return name
		}
	}
}
