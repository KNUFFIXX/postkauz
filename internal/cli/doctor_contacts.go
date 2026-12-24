package cli

import (
	"fmt"
	"io"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/contacts"
	"github.com/KNUFFIXX/postkauz/internal/timefmt"
)

// contactsMaxAge: Älter gilt eine Kontaktdatei als vergessen (Warnung).
const contactsMaxAge = 30 * 24 * time.Hour

// DoctorContacts ist die Kontaktdatei eines Kontos (A20): nur Zahlen, nie
// Namen, Adressen oder Pfad.
type DoctorContacts struct {
	Readable bool `json:"readable"`
	// Error: Fehlerart, wenn die Datei nicht lesbar ist.
	Error string `json:"error,omitempty"`
	// Addresses: Adressen mit Namen; Ambiguous: Adressen, die unter
	// verschiedenen Namen stehen und deshalb keinen bekommen; SkippedCards:
	// Karten, deren Name in einer nicht gelesenen Kodierung steht.
	Addresses    int    `json:"addresses"`
	Ambiguous    int    `json:"ambiguous"`
	SkippedCards int    `json:"skipped_cards"`
	ModifiedAt   string `json:"modified_at,omitempty"`
}

// doctorContacts ergänzt die Konten um ihre Kontaktdatei.
func doctorContacts(dataDir string, rep *DoctorReport, now time.Time) {
	names := make([]string, len(rep.Accounts))
	for i, a := range rep.Accounts {
		names[i] = a.Name
	}
	list, orphans := contacts.New(dataDir, nil).Status(names)
	for _, st := range list {
		d := &DoctorContacts{Readable: st.OK, Error: st.Reason, Addresses: st.Addresses, Ambiguous: st.Ambiguous, SkippedCards: st.Skipped}
		if !st.ModTime.IsZero() {
			d.ModifiedAt = timefmt.RFC3339(st.ModTime.UTC())
		}
		for i := range rep.Accounts {
			if rep.Accounts[i].Name == st.Account {
				rep.Accounts[i].Contacts = d
			}
		}
		switch {
		case !st.OK:
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s: the contacts file cannot be read (%s); senders appear without contact names", st.Account, st.Reason))
		case now.Sub(st.ModTime) > contactsMaxAge:
			rep.Warnings = append(rep.Warnings, fmt.Sprintf("account %s: the contacts file is older than 30 days; replace it with a new export", st.Account))
		}
	}
	if orphans > 0 {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("%s in the contacts folder %s to no account (the name must be <account>%s)",
			plural(orphans, "file", "files"), map[bool]string{true: "belongs", false: "belong"}[orphans == 1], contacts.Ext))
	}
}

func printDoctorContacts(w io.Writer, d *DoctorContacts) {
	if d == nil {
		return
	}
	if !d.Readable {
		fmt.Fprintf(w, "    contacts: not readable (%s)\n", d.Error)
		return
	}
	fmt.Fprintf(w, "    contacts: %s with a name, %d ambiguous, %s skipped, file of %s\n", plural(d.Addresses, "address", "addresses"),
		d.Ambiguous, plural(d.SkippedCards, "card", "cards"), orDash(d.ModifiedAt))
}
