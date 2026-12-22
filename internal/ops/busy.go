package ops

import "github.com/KNUFFIXX/postkauz/internal/store"

// BusyError: Ein Aufruf scheiterte an der belegten Schreibsperre der
// Datenbank (store.IsBusy; A17 Teil 3, Code busy in CLI und MCP). Der
// Executor und das Öffnen der Datenbank umhüllen den Fehler damit, weil die
// Oberflächen die Risikostufe nicht kennen; Unwrap erhält die Kette. BUSY
// ohne diesen Typ gilt als NothingDone = false (die vorsichtige Meldung).
type BusyError struct {
	// NothingDone: Der Handler lief nicht, oder die Operation liest nur
	// (R0). Sonst kann ein Teil der Arbeit schon getan sein.
	NothingDone bool
	Err         error
}

func (e *BusyError) Error() string { return e.Err.Error() }
func (e *BusyError) Unwrap() error { return e.Err }

// AsBusy umhüllt err, wenn er von der Schreibsperre stammt; sonst bleibt
// er, wie er ist.
func AsBusy(err error, nothingDone bool) error {
	if !store.IsBusy(err) {
		return err
	}
	return &BusyError{NothingDone: nothingDone, Err: err}
}
