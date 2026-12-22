package ops

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/KNUFFIXX/postkauz/internal/audit"
	"github.com/KNUFFIXX/postkauz/internal/policy"
	"github.com/KNUFFIXX/postkauz/internal/timefmt"
)

// a15Zone stellt die Zone der Ausgaben für einen Test ein und setzt sie
// danach zurück (die Zone gilt im ganzen Prozess; Tests mit Zone laufen
// nicht parallel).
func a15Zone(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	timefmt.SetZone(loc)
	t.Cleanup(func() { timefmt.SetZone(nil) })
	return loc
}

// zTimestamp ist ein RFC-3339-Zeitstempel in UTC mit „Z“.
var zTimestamp = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z`)

// a15StoredKeys sind JSON-Schlüssel, deren Inhalt gespeichert ist und UTC
// bleibt (A15 Teil 1 (b) „Speicher“): die Parameter der Audit-Einträge
// (mail_audit_log gibt sie aus, Teil 1 (c)) und der gespeicherte
// Extrakt-Text (mail_get_attachment_text, samt seiner Date:-Zeile).
var a15StoredKeys = map[string]bool{"params": true, "text": true}

// a15ZFind sucht in einer JSON-Ausgabe Zeitstempel mit „Z“ außerhalb der
// gespeicherten Felder; liefert die Pfade.
func a15ZFind(v any, path string, out *[]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			if a15StoredKeys[k] {
				continue
			}
			a15ZFind(c, path+"."+k, out)
		}
	case []any:
		for i, c := range x {
			a15ZFind(c, path+"["+itoa(int64(i))+"]", out)
		}
	case string:
		if zTimestamp.MatchString(x) {
			*out = append(*out, path+" = "+x)
		}
	}
}

// A15 Teil 1 (d): Mit gesetzter Zone enthält keine Ausgabe einer Operation
// des Registers (Mensch an der CLI, wirklicher Lauf, Eingabe aus
// contractInputs) einen Zeitstempel mit „Z“; Ausnahmen sind genau die
// gespeicherten Felder (a15StoredKeys).
func TestA15NoUTCStampInAnyOutput(t *testing.T) {
	a15Zone(t, "Europe/Berlin")
	no := false
	checked := 0
	for _, op := range Catalog(Deps{}) {
		row := contractInputs[op.Name]
		t.Run(op.Name, func(t *testing.T) {
			e := newContractEnv(t)
			ran := map[string]int{}
			rules := policy.DefaultRules()
			x := &Executor{Registry: spyRegistry(t, e.deps, ran), Audit: &audit.Memory{}, Rules: &rules}
			key := policy.Key{ID: "cli", Scopes: policy.Roles["admin"], Human: true}
			if row.prep != nil {
				row.prep(t, e.st, key.ID)
			}
			res, err := x.Execute(context.Background(), Request{Key: key, Actor: audit.ActorHuman,
				Operation: op.Name, Input: json.RawMessage(row.input), DryRun: &no, Secret: row.secret})
			if err != nil || res.Output == nil {
				return // abgelehnt oder Antrag: keine Ausgabe mit Zeiten
			}
			b, err := json.Marshal(res.Output)
			if err != nil {
				t.Fatal(err)
			}
			var v any
			if err := json.Unmarshal(b, &v); err != nil {
				t.Fatal(err)
			}
			var hits []string
			a15ZFind(v, op.Name, &hits)
			if len(hits) > 0 {
				t.Fatalf("UTC stamps in output:\n%s", strings.Join(hits, "\n"))
			}
			checked++
		})
	}
	if checked < 40 {
		t.Fatalf("only %d operations produced output", checked)
	}
}

// A15 Teil 1 (d): mit "Europe/Berlin" tragen Suche, Nachricht, Verlauf,
// drafts.get, drafts.list, actions.list und audit.list (mail_audit_log)
// Zeiten mit +01:00 (Winter) bzw. +02:00 (Sommer), derselbe Zeitpunkt;
// ohne Zone unverändert mit „Z“.
func TestA15ZoneInOutputs(t *testing.T) {
	cases := []struct {
		name      string
		at        time.Time
		utc, want string
	}{
		{"winter", time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC), "2026-01-15T10:30:00", "2026-01-15T11:30:00"},
		{"summer", time.Date(2026, 7, 15, 10, 30, 0, 0, time.UTC), "2026-07-15T10:30:00", "2026-07-15T12:30:00"},
	}
	ops := []struct{ op, input string }{
		{"messages.search", `{"query":"after:2020-01-01","account":"demo","limit":5}`},
		{"messages.get", `{"message_id":"a@example.org","account":"demo"}`},
		{"threads.get", `{"message":1}`},
		{"drafts.get", `{"draft_id":1}`},
		{"drafts.list", `{"account":"demo","limit":5}`},
		{"actions.list", `{"account":"demo","limit":5}`},
		{"audit.list", `{"since":"2025-12-01","limit":50}`},
	}
	for _, c := range cases {
		for _, zone := range []string{"", "Europe/Berlin"} {
			t.Run(c.name+"/"+zone, func(t *testing.T) {
				var loc *time.Location
				if zone != "" {
					loc = a15Zone(t, zone)
				}
				e := newContractEnv(t)
				ms := c.at.UnixMilli()
				for _, q := range []string{
					`UPDATE messages SET date_header = ?, internal_date = ?`,
					`UPDATE threads SET first_date = ?, last_date = ?`,
					`UPDATE drafts SET created_at = ?, updated_at = ?`,
				} {
					if err := e.st.ExecForTest(q, ms, ms); err != nil {
						t.Fatal(err)
					}
				}
				if err := e.st.ExecForTest(`INSERT INTO actions(id, account_id, kind, params, state, target_count, ids_hash, requested_by, created_at, updated_at)
					VALUES (91, ?, 'mark', '{}', 'requested', 1, 'x', 'key:agent', ?, ?)`, e.acct, ms, ms); err != nil {
					t.Fatal(err)
				}
				if err := e.st.AuditWriter().Append(context.Background(), audit.Event{TS: c.at, ActorType: audit.ActorHuman,
					Operation: "accounts.list", Result: audit.ResultOK}); err != nil {
					t.Fatal(err)
				}
				x := &Executor{Registry: spyRegistry(t, e.deps, map[string]int{}), Audit: &audit.Memory{}}
				key := policy.Key{ID: "cli", Scopes: policy.Roles["admin"], Human: true}
				for _, o := range ops {
					res, err := x.Execute(context.Background(), Request{Key: key, Actor: audit.ActorHuman, Operation: o.op, Input: json.RawMessage(o.input)})
					if err != nil {
						t.Fatalf("%s: %v", o.op, err)
					}
					b, _ := json.Marshal(res.Output)
					s := string(b)
					if loc == nil {
						if !strings.Contains(s, c.utc) || !regexp.MustCompile(regexp.QuoteMeta(c.utc)+`(\.000)?Z`).MatchString(s) {
							t.Fatalf("%s without zone: %s", o.op, s)
						}
						continue
					}
					m := regexp.MustCompile(regexp.QuoteMeta(c.want) + `(\.000)?[+-]\d{2}:\d{2}`).FindString(s)
					if m == "" || strings.Contains(s, c.utc+"Z") || strings.Contains(s, c.utc+".000Z") {
						t.Fatalf("%s with zone: %s", o.op, s)
					}
					got, err := time.Parse(time.RFC3339, m)
					if err != nil || !got.Equal(c.at) {
						t.Fatalf("%s: %s is not %s (%v)", o.op, m, c.at, err)
					}
					wantOff := map[string]string{"winter": "+01:00", "summer": "+02:00"}[c.name]
					if !strings.HasSuffix(m, wantOff) {
						t.Fatalf("%s: %s, want offset %s", o.op, m, wantOff)
					}
				}
			})
		}
	}
}

// a15Meta liest einen Vermerk in meta (gespeichert, immer UTC).
func a15Meta(t *testing.T, e *holdEnv, key string) string {
	t.Helper()
	var v string
	if err := e.st.DBForTest().QueryRowContext(context.Background(), `SELECT value FROM meta WHERE key = ?`, key).Scan(&v); err != nil {
		t.Fatalf("meta %s: %v", key, err)
	}
	return v
}

// A15 Teil 1 (d): hold_until gesetzt und wieder gelesen bleibt derselbe
// Zeitpunkt (Ausgabe in der Zone, Eingabe mit beliebigem Abstand), die
// Vermerke in meta bleiben UTC und werden weiter richtig verglichen; die
// Texte mit Zeit (remote_note, Ablehnung) folgen der Zone.
func TestA15HoldUntilRoundTrip(t *testing.T) {
	loc := a15Zone(t, "Europe/Berlin")
	e := newHoldEnv(t)
	e.deps.Drafts.OutputZone = loc
	until := e.clock.Add(2 * time.Hour) // 2026-12-01 11:00 UTC
	out := e.create(t, humanCLI, map[string]any{"hold_until": until.In(loc).Format(time.RFC3339)})
	if out.HoldUntil != "2026-12-01T12:00:00+01:00" || !strings.Contains(out.RemoteNote, "held until 2026-12-01T12:00:00+01:00") {
		t.Fatalf("create: %q, %q", out.HoldUntil, out.RemoteNote)
	}
	g := e.must(t, assistant, "drafts.get", map[string]any{"draft_id": out.DraftID}).(DraftDetail)
	back, err := time.Parse(time.RFC3339, g.HoldUntil)
	if err != nil || !back.Equal(until) {
		t.Fatalf("drafts.get hold_until = %q (%v)", g.HoldUntil, err)
	}
	// Wieder eingegeben (mit +01:00) bleibt es derselbe Zeitpunkt.
	up := e.must(t, humanCLI, "drafts.update", map[string]any{"draft_id": out.DraftID, "hold_until": g.HoldUntil}).(DraftsWriteOutput)
	if up.HoldUntil != g.HoldUntil {
		t.Fatalf("update: %q", up.HoldUntil)
	}
	if v := a15Meta(t, e, "draft_hold/"+itoa(out.DraftID)); !strings.Contains(v, `"until":"2026-12-01T11:00:00Z"`) {
		t.Fatalf("stored hold = %s", v)
	}
	// Ablehnung eines Agenten am Halten des Menschen nennt die Zone.
	e.exec(t, `UPDATE drafts SET created_by = 'key:assistent', updated_by = 'key:assistent' WHERE id = ?`, out.DraftID)
	_, err = e.do(t, assistant, "drafts.update", map[string]any{"draft_id": out.DraftID, "subject": "anders"}, false)
	if err == nil || !strings.Contains(err.Error(), "until 2026-12-01T12:00:00+01:00") {
		t.Fatalf("denial = %v", err)
	}
	// Vor dem Datum bleibt der Entwurf gehalten, danach legt der Push ihn
	// ab; der Vermerk des Endes ist UTC (lexikalischer Vergleich in SQL).
	e.clock = until.Add(-time.Minute)
	e.now = e.clock
	e.push(t)
	if d := e.draft(t, out.DraftID); d.RemoteState == "pushed" {
		t.Fatal("pushed before the hold date")
	}
	e.clock = until.Add(time.Minute)
	e.now = e.clock
	e.push(t)
	if d := e.draft(t, out.DraftID); d.RemoteState != "pushed" {
		t.Fatalf("after the hold date: %s", d.RemoteState)
	}
	if v := a15Meta(t, e, "draft_hold_ended/"+itoa(out.DraftID)); !strings.HasSuffix(strings.Trim(v, `"`), "Z") {
		t.Fatalf("stored hold end = %s", v)
	}
}

// Nachbesserung 1 zu A15: Die Zone der Ausgaben ändert weder Audit-Export
// noch Hash-Kette. Export ohne Zone, dann mit Zone: verify bleibt ok, ein
// neuer Export und einer an einen anderen Ort gelingen und sind bytegleich;
// nach dem Ausschalten der Zone bleibt verify ok.
func TestA15AuditExportIgnoresZone(t *testing.T) {
	e := newAdminEnv(t)
	yesterday := time.Now().UTC().Add(-24 * time.Hour)
	for i := 0; i < 3; i++ {
		if err := e.st.ExecForTest(`INSERT INTO audit_events(ts, actor_type, operation, result) VALUES (?, 'system', 'sync.run', 'ok')`,
			yesterday.Add(time.Duration(i)*time.Second).UnixMilli()); err != nil {
			t.Fatal(err)
		}
	}
	export := func(in map[string]any) AuditExportOutput {
		t.Helper()
		res, err := e.run(t, adminKey, "audit.export", in)
		if err != nil {
			t.Fatal(err)
		}
		return res.Output.(AuditExportOutput)
	}
	verifyOK := func(when string) {
		t.Helper()
		res, err := e.run(t, adminKey, "audit.verify", map[string]any{})
		if err != nil {
			t.Fatal(err)
		}
		if v := res.Output.(AuditVerifyOutput); v.Status != "ok" {
			t.Fatalf("verify %s = %+v", when, v)
		}
	}
	day1File := export(map[string]any{}).Files[0].File
	before, err := os.ReadFile(day1File)
	if err != nil {
		t.Fatal(err)
	}
	verifyOK("without zone")

	a15Zone(t, "Europe/Berlin")
	verifyOK("after switching the zone on")
	ex := export(map[string]any{})
	for _, f := range ex.Files {
		b, err := os.ReadFile(f.File)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), `+01:00"`) || strings.Contains(string(b), `+02:00"`) {
			t.Fatalf("export carries the output zone: %s", b)
		}
	}
	other := export(map[string]any{"to": t.TempDir()})
	after, err := os.ReadFile(other.Files[0].File)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("export differs with a zone:\n%s\n%s", before, after)
	}

	timefmt.SetZone(nil)
	verifyOK("after switching the zone off")
}
