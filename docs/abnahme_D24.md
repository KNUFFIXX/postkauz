# Abnahme D24: Umstellung auf 0.3.0-rc16 (A16 „Gmail-Vorlagen erkennen“)

Stand: 23.12.2026 (Auftrag [A16](../auftraege/A16_vorlagen.md), Teil 5). Skript: [abnahme_D24.ps1](abnahme_D24.ps1) (Tausch, zwei Läufe und Rückweg nach dem Muster von [D23](abnahme_D23.md); Unterschiede in Abschnitt 1). D23 bleibt als Protokoll unverändert. Programm: Build **0.3.0-rc16**, `postkauz-windows-amd64.exe`.

**SHA256 (postkauz-windows-amd64.exe):** `<SHA256 des Builds 0.3.0-rc16>` (Platzhalter; der Wert steht im Pull Request, im Abschlussbericht und in `SHA256SUMS` neben dem Programm, für `-ExpectSha256`). Claude nimmt den Wert von dort, nie aus dem Gedächtnis.

> **Hinweis:** Das Skript ist in der Bau-Sitzung **nicht** unter Windows PowerShell 5.1 gelaufen. Geprüft ist dort mit PowerShell 7.4 unter Linux: Parser ohne Fehler, jede aufgerufene Funktion definiert, und ein Probelauf von Teil A, Teil B und Rückweg mit nachgebauter Aufgabenplanung (Teil A und Rückweg gegen einen Testserver, Teil B mit einer Programm-Attrappe, weil es Gmail-Vorlagen nur bei Gmail gibt). **Parser-Probe** (Abschnitt 2, Schritt 2) und **Lesetest** (Schritt 6) auf dem Büro-PC bleiben deshalb **feste Schritte vor dem Tausch**.

**Zielumgebung:** Windows PowerShell 5.1 auf dem Büro-PC, **mit Administratorrechten**. Claude startet die Aufrufe aus powershell-mcp. Teil A, Teil B und Rückweg laufen **im Hintergrund** (Abschnitte 3, 5, 6), Claude liest die Protokolldatei mit.

**Worum es geht:** PostKauz fragt Gmail jetzt, welche Nachrichten im Entwürfe-Ordner Vorlagen sind, und zählt sie nicht mehr als Entwürfe. Die Abnahme zeigt, dass der neue Build im Dauerbetrieb läuft und dass die Erkennung am echten Gmail stimmt.

1. **Teil A:** Tausch ohne Migration (Schema bleibt 22), **keine Änderung der Konfiguration**, zwei vollständige Läufe, Prüfkette des Audits vor und nach dem Tausch gleich, `doctor` nennt je Gmail-Konto ein Ergebnis der Abfrage.
2. **Teil B:** **B.1 mit drei Handgriffen in Gmail** (Vorlage speichern, daraus einen Entwurf anlegen, beides löschen), danach **B.2 ohne Handgriff** (zehn Minuten Betrieb ohne neue BUSY-Zeile).
3. **Rückweg** (nur bei Problemen): nach [betrieb.md](betrieb.md) 1.7j.

Das Skript ändert die Konfiguration nicht, sperrt die Datenbank nie absichtlich, legt keinen Entwurf an und **sendet nichts**.

**Dauer:** Teil A 4 Minuten (gemessen bei D22 am 22.12.2026), mit Sicherung, wartenden Aufgaben oder einem langsamen Mailserver bis 45 Minuten. Teil B: B.1 geschätzt 10 bis 15 Minuten, wenn der Betreiber gleich dabei ist, höchstens rund 50 Minuten; B.2 11 Minuten.

## Arbeitsteilung

- **[Claude]** kopiert Programm, `SHA256SUMS` und Skript auf den Büro-PC, macht Parser-Probe und Lesetest, startet das Skript im Hintergrund und liest das Protokoll mit.
- **[Betreiber]** gibt den Tausch frei, macht in B.1 die drei Handgriffe in Gmail (Abschnitt 5) und startet nach Teil B die Claude-App neu (das betrifft alle laufenden Claude-Sitzungen auf dem PC; Zeitpunkt vorher absprechen).

## 1. Was das Skript tut (Unterschiede zu D23)

- **Versionen:** `-ExpectVersion 0.3.0-rc16`, `-OldVersion 0.3.0-rc15`; das alte Programm wird `postkauz-rc15.exe`. Beide sind mit `go1.27.5` gebaut (0.3b, 0.4b, 2.1b).
- **3.3d (neu, Teil A):** `doctor --json` nennt nach dem zweiten Lauf je Gmail-Konto das Ergebnis der Vorlagen-Abfrage. `ok` ist OK, alles andere WARN. Kein Rückweg deswegen: Der Sync läuft weiter, Vorlagen zählen dann wie bisher als Entwürfe.
- **B.1 (neu, mit Handgriff):** Abschnitt 5. Das Skript hält nur die Aufgabe des Kontos aus `-SelfAccount` an (Weg aus D19) und schaltet sie am Ende immer wieder ein (B.1z). Deshalb braucht jetzt auch Teil B Administratorrechte.
- **B.2:** die Probe B.1 aus D23 (zehn Minuten Betrieb ohne BUSY), nur umbenannt. `-Steps B.1` oder `-Steps B.2` wiederholt einen Teil.
- **R.6:** nennt, was unter rc15 anders ist (Vorlagen zählen als Entwürfe, `is:template` ist ein Eingabefehler).
- **Unverändert:** alles andere aus D23, auch 0.0b, 1.3b, 2.10, 2.11, 4.2, die Pflichtangaben `-Exe`, `-DataDir`, `-Config`, `-Tasks` und das Protokoll ohne Namen und Pfade. Das Kennwort der Probe (`Vorlagenprobe` und vier Ziffern) steht im Protokoll; Betreffe anderer Mails nie.

## 2. Vorbereitung

1. **[Claude]** Ordner `C:\PostKauz\d24` anlegen, darin `postkauz-windows-amd64.exe` (Build 0.3.0-rc16, nicht umbenennen), `SHA256SUMS` und `abnahme_D24.ps1`.
2. **[Claude] Parser-Probe** (Pflicht); erwartet ist eine **leere** Ausgabe:

   ```powershell
   $e = $null; [void][System.Management.Automation.Language.Parser]::ParseFile('C:\PostKauz\d24\abnahme_D24.ps1', [ref]$null, [ref]$e); $e
   ```

   Steht dort etwas, nicht weitermachen. **Wahrscheinlichster Bedienfehler:** die Datei beim Kopieren umkodiert; neu kopieren, nicht von Hand ändern.
3. **[Claude]** Konten (`postkauz.exe accounts list`) und Aufgaben (je Konto `sync --watch`, dazu `mcp --http`, `audit export`; **ohne** die Sicherungsaufgabe) nennen und zeigen, dazu die Pfade `<Ordner des Programms>`, `<Datenordner>`, `<Datenordner>\config.toml`, `<Sicherungsordner>`.
4. **[Claude]** prüfen, ob gerade eine Sicherung läuft (Teil A erst danach). Dazu den Beginn von rc15 nachsehen (Zeile `Tausch des Programms: …` im Protokoll von D23, Ortszeit) und Teil A und Lesetest mit `-AuditSince '<JJJJ-MM-TT>T<hh:mm:ss>+01:00'` starten. Der Wert ist nur für die Zählung in 0.14; ohne ihn zählt das Skript ab dem 22.12.2026, 13:22 Uhr (auch rc14).
5. **[Claude]** Während Teil A legt keine andere Agenten-Sitzung Entwürfe an oder schließt welche. Passiert es doch, steht es als INFO 3.2b/3.4b da.
6. **[Claude] Lesetest (Pflicht, kurz im Vordergrund, mit Administratorrechten):** derselbe Aufruf wie in Abschnitt 3, aber mit `-OldVersion 0.0.0-probe` und eigener Protokolldatei:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File 'C:\PostKauz\d24\abnahme_D24.ps1' -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe 'C:\PostKauz\d24\postkauz-windows-amd64.exe' -ExpectSha256 '<SHA256 des Builds 0.3.0-rc16>' -Accounts <konto1>,<konto2>,<konto3> -Tasks "<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile 'C:\PostKauz\d24\D24_lesetest.txt'
   ```

   Erwartet: **genau zwei FAIL** (0.4: altes Programm meldet nicht `0.0.0-probe`; E.2: Teil 3 lief nicht), die Zeilen `Abbruch: Voraussetzungen fehlen; nichts geaendert` und `Ergebnis: nichts geaendert (…)`, als vorletzte Zeile `Stand: <Programm> meldet 0.3.0-rc15; postkauz-rc15.exe: fehlt`, als letzte `D24: <n> OK, 2 FAIL, <w> WARN, <s> SKIP`. Darunter **OK 0.0b** (Administratorrechte) und OK 0.3b (`go1.27.5`). Der Lesetest ändert nichts außer den üblichen Einträgen in Audit und Log. WARN in 0.6b, 0.6d, 0.8, 0.9, 0.10, 0.12 oder 0.14 sind erlaubt; Claude nennt sie. Kein echter Pfad und kein Kontoname im Protokoll. Jeder weitere FAIL: nicht tauschen, melden.
   **Wahrscheinlichste Bedienfehler:** ohne Administratorrechte gestartet (FAIL 0.0b), oder `-Tasks` ohne Anführungszeichen um die Liste (FAIL 0.6).
7. **[Claude]** den Namen des Gmail-Kontos für B.1 festlegen (`-SelfAccount`): das THV-Konto, dort liegen keine eigenen Vorlagen. Mit dem Betreiber einen Zeitpunkt für die drei Handgriffe absprechen, bevor Teil B startet.
8. **[Claude]** `-BackupTo` vorschlagen (Ordner auf einem verschlüsselten Datenträger, [betrieb.md](betrieb.md) 2.2). Default: mit Sicherung, einverstanden?

## 3. Lauf Teil A

**Mit Administratorrechten.** Ohne sie lassen sich die Aufgaben nicht abschalten; das Skript bricht dann mit FAIL 0.0b ab, **bevor** es etwas anhält, und es ist nichts verändert. Prüfen, ob die aufrufende PowerShell erhöht ist:

```powershell
([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
```

`True`: der Aufruf unten erbt die Rechte. `False`: in powershell-mcp erhöht starten oder an `Start-Process` noch `-Verb RunAs` anhängen (Windows fragt dann nach, je nach Einstellung).

**Im Hintergrund starten** und das Protokoll mitlesen, bis die Schlusszeile `D24: …` dasteht. Derselbe Benutzer wie der Dauerbetrieb. Jeder Pfadwert steht als `'"…"'` da, weil `Start-Process` in PowerShell 5.1 keine Anführungszeichen setzt:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d24\abnahme_D24.ps1"','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d24\postkauz-windows-amd64.exe"','-ExpectSha256','<SHA256 des Builds 0.3.0-rc16>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp','-BackupTo','"<Sicherungsordner>"'
```

```powershell
Get-Content '<Ordner des Programms>\D24_windows.txt' -Tail 40
```

(wiederholt aufrufen). Bestanden ist Teil A nur mit den letzten Zeilen `Stand: <Programm> meldet 0.3.0-rc16; postkauz-rc15.exe: 0.3.0-rc15` und `D24: <n> OK, 0 FAIL, <w> WARN, <s> SKIP`. Jedes WARN nennt Claude im Bericht.

Danach **Teil B** (Abschnitt 5), sobald der Betreiber an Gmail sitzt. Die **Claude-App erst nach Teil B neu starten** (Rechtsklick auf das Claude-Symbol unten rechts → „Beenden“, dann wieder öffnen), sonst liest beim Handgriff niemand das Protokoll mit. Bis dahin nutzt ihr MCP noch rc15; `is:template` kennt es erst nach dem Neustart.

### Harter Abbruch

Fenster oder Werkzeug beendet, PC neu gestartet, Skript ohne Schlusszeile: erst `postkauz.exe version` ansehen.

- **Teil A, meldet es rc15:** nichts getauscht. Die Aufgaben von Hand einschalten (Aufgabenplanung → Aufgabe → Rechtsklick → „Aktivieren“, dann „Ausführen“; für „audit export“ nur „Aktivieren“). **Vor „Ausführen“** die Prozessliste ansehen (betrieb.md 1.4), nicht die Spalte „Status“: Läuft noch ein alter `sync --watch`, nur „Aktivieren“ und weiter nach Abschnitt 8.
- **Teil A, steht im Protokoll die Zeile von 4.1 „je Konto laeuft ein sync --watch …“ auf OK und keine Zeile 4.1 auf FAIL:** kein Rückweg; der Dauerbetrieb läuft mit rc16, es fehlen nur 4.2 und 3.1i.
- **Teil A, meldet es rc16 (ohne diese Zeile) oder fehlt `postkauz.exe`:** den Rückweg nach Abschnitt 6 laufen lassen. Soll rc16 bleiben (Teil 3 war schon durch), stattdessen die Aufgaben von Hand einschalten; Default: Rückweg, der Betreiber entscheidet.
- **Teil B:** Bricht das Skript in B.1 hart ab, ist die Aufgabe des Kontos aus (Zeile `AUFGABEN AUS`): von Hand einschalten (Aufgabenplanung → Aufgabe → Rechtsklick → „Aktivieren“, dann „Ausführen“). Danach in Gmail aufräumen (Abschnitt 5, Handgriff 3).
- **Rückweg:** meldet es rc15, Aufgaben von Hand ein; meldet es rc16, den Rückweg erneut starten; fehlt `postkauz.exe`, `postkauz-rc15.exe` nach `postkauz.exe` kopieren, `doctor` ansehen, dann Aufgaben ein.

## 4. Erwartet (Teil A)

| Nr | erwartet |
|---|---|
| 0.0b | Pflicht: OK Administratorrechte; sonst FAIL und nichts geändert |
| 0.1–0.14 | wie D23 (OK, INFO oder erlaubtes WARN) |
| 0.3b | OK neues Programm mit `go1.27.5` gebaut |
| 0.4b | INFO Go-Version des alten Programms (`go1.27.5`) |
| 0.16, 0.17 | INFO `duplicate_groups` vor dem Tausch; INFO Zeitzone der Ausgaben |
| 1.0–1.5 | wie D23; 1.3b OK `audit verify` vor dem Tausch |
| 2.1–2.9 | wie D23 (rc16 läuft, `postkauz-rc15.exe` daneben, Schema 22, keine neue Warnung); dazu die Zeile `Tausch des Programms: …` |
| 2.1b | OK das getauschte Programm meldet `go1.27.5` |
| 2.10, 2.10b | OK beide Wartezeiten (ohne `[database]` in der Konfiguration `5s` und `60s`); INFO Zahl der BUSY-Zeilen der letzten 7 Tage (auch von rc15, kein Fehler) |
| 2.11 | OK `audit verify` wie in 1.3b |
| 3.1–3.8 | wie D23 (zwei Läufe je Konto, Exit 0, Entwürfe mit Grund aus dem Audit) |
| 3.3d | **neu:** je Gmail-Konto OK „Vorlagen am Server abgefragt“ mit Treffern und geltenden Vorlagen. WARN mit Grund, wenn die Abfrage scheiterte oder kein Konto das Feld nennt; Claude nennt den Grund im Bericht |
| 4.1 bzw. E.1 | Aufgaben wieder an |
| 4.2 | OK Log-Zeilen mit `cmd`, bekannte Zeilen mit `account`. Ein FAIL hier tauscht **nicht** zurück; der Dauerbetrieb läuft, der Betreiber entscheidet |
| 4.2a | INFO nur, wenn die Prozessliste zwischendurch nicht lesbar war und die Wiederholung half |
| 4.2b | INFO; WARN mit Zahl, wenn ein Konto in 10 Minuten keine Zeile `full UID check of all mailboxes` schrieb |
| 4.2c | INFO Zeilen ohne `pid` (erwartet 0) und Zeilen anderer Prozesse (der stdio-MCP der Claude-App läuft bis zum Neustart mit rc15 weiter) |
| 3.1i, 3.1j | wie D23 (nur INFO oder WARN) |
| E.0–E.2 | nur nach einem FAIL: rc15 kommt zurück, wie D23 |

## 5. Teil B (mit drei Handgriffen in Gmail)

**[Claude]** startet, wenn der Betreiber bereit ist, mit Administratorrechten im Hintergrund:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d24\abnahme_D24.ps1"','-TeilB','-SelfAccount','<Gmail-Konto>','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-Accounts','<konto1>,<konto2>,<konto3>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"'
```

Mitlesen: `Get-Content '<Ordner des Programms>\D24_teilB.txt' -Tail 40`. Bei jeder Zeile `JETZT 1`, `JETZT 2`, `JETZT 3` gibt Claude dem Betreiber den passenden Handgriff samt **Kennwort** (`Vorlagenprobe` und vier Ziffern, zum Kopieren) in den Chat. Frist je Handgriff 15 Minuten (`-HandMinutes`), danach SKIP. Während B.1 ruht der Dauerbetrieb dieses einen Kontos; das Skript lässt stattdessen jede Minute einen `sync` laufen.

> **Zur Klickfolge:** Die Bau-Sitzung konnte Gmail nicht selbst ansehen. Die Menünamen stammen aus der [Gmail-Hilfe „Vorlagen in Gmail erstellen“](https://support.google.com/mail/answer/14864208?hl=de) (gelesen am 23.12.2026, gespeicherter Stand vom 24.11.2026). Schritte zum Verwerfen und Schließen des Fensters stehen dort nicht; sie beschreiben das übliche Verhalten. Heißt ein Punkt anders, den sinngemäßen nehmen und Claude Bescheid geben.

### Einmal vorab: Vorlagen einschalten (vor dem Start von Teil B)

Vorlagen gibt es nur in Gmail im Browser am Computer, nicht in der Handy-App.

1. Im Browser `mail.google.com` öffnen und **oben rechts am Profilbild** prüfen, dass das THV-Konto aktiv ist.
2. Oben rechts auf das **Zahnrad** („Einstellungen“) klicken.
3. Auf **„Alle Einstellungen aufrufen“** klicken.
4. Oben den Reiter **„Erweitert“** wählen.
5. In der Zeile **„Vorlagen“** den Punkt **„Aktivieren“** wählen.
6. Ganz unten auf **„Änderungen speichern“** klicken. Gmail lädt neu.

Steht dort schon „Aktivieren“ als gewählt, ist nichts zu tun.

### Handgriff 1 (JETZT 1): Vorlage speichern

1. Links oben auf **„Schreiben“** klicken.
2. **„An“ leer lassen.** Als **Betreff** das Kennwort einfügen, als Text `Probe, bitte ignorieren`.
3. Unten rechts im Fenster auf die **drei Punkte** („Weitere Optionen“) klicken.
4. **„Vorlagen“** → **„Entwurf als Vorlage speichern“** → **„Als neue Vorlage speichern“**.
5. Als Namen das Kennwort stehen lassen oder eintragen, auf **„Speichern“** klicken.
6. Unten rechts im Fenster auf den **Papierkorb** („Entwurf verwerfen“) klicken. Die Vorlage bleibt gespeichert.

**Wahrscheinlichster Bedienfehler:** Schritt 4 ausgelassen (dann liegt nur ein Entwurf da, FAIL B.1c), oder in „An“ steht jemand.

### Handgriff 2 (JETZT 2): Entwurf aus der Vorlage

1. **„Schreiben“** klicken.
2. In **„An“** die **eigene** Adresse des THV-Kontos eintragen und mit Enter bestätigen.
3. **Drei Punkte** → **„Vorlagen“** → unter „Vorlage einfügen“ das Kennwort anklicken.
4. Prüfen, dass im **Betreff** das Kennwort steht; sonst einfügen.
5. Das Fenster oben rechts mit dem **X** schließen. **Nicht senden.** Gmail speichert den Entwurf.

### Handgriff 3 (JETZT 3): beides löschen

1. Links **„Entwürfe“** öffnen, den Entwurf mit dem Kennwort **anhaken** und oben auf **„Entwürfe verwerfen“** klicken.
2. **„Schreiben“** klicken, dann **drei Punkte** → **„Vorlagen“** → **„Vorlage löschen“** → das Kennwort anklicken → **„Löschen“**.
3. Das leere Fenster mit dem **Papierkorb** unten rechts verwerfen.

**Nur das Kennwort löschen.** Eine gelöschte Vorlage lässt sich nicht wiederherstellen.

### Erwartet (Teil B)

| Nr | erwartet |
|---|---|
| 0.0b | OK Administratorrechte; sonst FAIL und nichts geändert |
| BV.1–BV.6 | OK: Programm meldet rc16 und `go1.27.5`, `-Accounts` vollständig, je Konto läuft ein `sync --watch`, `-SelfAccount` ist konfiguriert, `-Tasks` nennt seine Aufgabe. BV.5 ist INFO oder WARN (stdio-MCP der Claude-App läuft bis zum Neustart mit rc15) |
| B.1a | OK Aufgabe des Kontos angehalten; davor die Zeile `AUFGABEN AUS` |
| B.1b | OK `result ok`. FAIL: Die Abfrage geht an diesem Konto nicht; dann kommt kein Handgriff |
| B.1c | OK `is:template` findet die Probe-Vorlage. SKIP: Handgriff nicht gesehen. FAIL: Es liegt etwas mit dem Kennwort da, das nicht als Vorlage gilt |
| B.1d, B.1e | OK `is:draft` nennt sie nicht, `show --json` nennt `template: true`. INFO B.1d, wenn das Fenster nicht verworfen wurde |
| B.1f, B.1g | OK: Der Entwurf mit Empfänger ist **nicht** `is:template` und steht unter `is:draft` |
| B.1h | INFO Treffer am Server vor der Probe, mit Vorlage, mit Vorlage und Entwurf. Steigt die Zahl beim Entwurf, trifft Gmails Label auch ihn; das ist kein Fehler, wird aber im Bericht genannt |
| B.1i | OK nach dem Löschen findet `is:template` nichts mehr. SKIP: Es liegt noch etwas da (Zeile `AUFRAEUMEN`) |
| B.1z | OK Aufgabe des Kontos läuft wieder. FAIL: Zeile `AUFGABEN AUS`, sofort von Hand einschalten |
| B.2 | OK „keine neue BUSY-Zeile“; sonst WARN mit Zahl, `pid` und Konto. **Kein FAIL:** ein Stau des Datenträgers kann von außen kommen. Claude sucht dann im Log nach `slow write transaction` im selben Zeitraum und nennt Funktion und Dauer |

Bestanden ist Teil B mit 0 FAIL und **ohne SKIP in B.1c, B.1f und B.1i**. Bei einem SKIP mit `-Steps B.1` wiederholen; das Skript nimmt dann ein neues Kennwort.

## 6. Rückweg (nur bei Problemen)

Die Konfiguration bleibt, wie sie ist, auch `[database]` und `[output]`. Mit Administratorrechten im Hintergrund:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d24\abnahme_D24.ps1"','-Rueckweg','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d24\postkauz-windows-amd64.exe"','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp'
```

Nach [betrieb.md](betrieb.md) 1.7j: 0.0b Administratorrechte, R.0 bis R.0p Voraussetzungen, R.1 Aufgaben anhalten, R.2 keine Aktion `draft_update`/`draft_discard` offen (sonst bis zu drei Läufe mit rc16), R.3 rc15 an seinen Platz, R.4 `doctor`, R.5 ein Lauf, R.7 Aufgaben an. An der Datenbank ist nichts zurückzubauen. Unter rc15 zählen Gmail-Vorlagen wieder als Entwürfe, und `is:template` ist ein Eingabefehler.

**Von Hand (ohne Skript):** Aufgaben anhalten, mit rc16 offene Aktionen prüfen ([betrieb.md](betrieb.md) 1.7c), `postkauz-rc15.exe` an die Stelle von `postkauz.exe`, `postkauz.exe doctor`, Aufgaben starten, Claude-App neu starten.

**Von Hand, wenn rc16 selbst defekt ist** (`sync` oder `action list` scheitert mit rc16): Dann bleiben der Selbstrückweg an E.0d und `-Rueckweg` an R.2 stehen, weil beide offene Aktionen mit rc16 prüfen und ausführen. In dieser Reihenfolge, mit Administratorrechten:

1. Alle Aufgaben aus `-Tasks` beenden und deaktivieren (Aufgabenplanung → Aufgabe → Rechtsklick → „Beenden“, dann „Deaktivieren“), auch wenn das Skript sie schon ausgeschaltet hat. In der Prozessliste ([betrieb.md](betrieb.md) 1.4) darf danach kein `postkauz` mit `sync`, `--http` oder `audit` mehr laufen.
2. Programme tauschen; das defekte bleibt für die Fehlersuche liegen:

   ```powershell
   Rename-Item '<Ordner des Programms>\postkauz.exe' 'postkauz-rc16-defekt.exe'
   Copy-Item '<Ordner des Programms>\postkauz-rc15.exe' '<Ordner des Programms>\postkauz.exe'
   & '<Ordner des Programms>\postkauz.exe' version
   ```

   Erwartet: `postkauz 0.3.0-rc15 (go1.27.5 windows/amd64)`.
3. Offene Aktionen mit rc15 ansehen:

   ```powershell
   & '<Ordner des Programms>\postkauz.exe' action list --state queued,running,requested --json --data-dir '<Datenordner>' --config '<Datenordner>\config.toml'
   ```

   rc15 kennt die Herkünfte `draft_update` und `draft_discard` (seit rc9) und führt solche Aktionen beim nächsten Lauf mit denselben Grenzen aus. Claude nennt die Zahl im Bericht; sie hält den Rückweg nicht auf.
4. `& '<Ordner des Programms>\postkauz.exe' doctor --data-dir '<Datenordner>' --config '<Datenordner>\config.toml'`: Datenbank `ok`, Schema 22. Sonst hier anhalten und melden.
5. Aufgaben „Aktivieren“, dann „Ausführen“ (für „audit export“ nur „Aktivieren“), danach die Claude-App neu starten.

## 7. Aufräumen

Auf dem PC nichts: Das Skript legt außer dem Protokoll keine Dateien an; `postkauz-rc15.exe` bleibt als Rückweg liegen. In Gmail: Nennt das Protokoll eine Zeile `AUFRAEUMEN`, Entwurf und Vorlage mit dem Kennwort löschen (Abschnitt 5, Handgriff 3). Die Einstellung „Vorlagen: Aktivieren“ kann an bleiben.

## 8. Wenn etwas FAIL ist

- **Vor dem Tausch** (Teil 0, Teil 1): nichts getauscht; Claude meldet die Zeile. Bei 0.3b (falsche Go-Version): der Build ist falsch, neu bauen. Bei 0.6d/1.1 (Aufgabe außerhalb von `-Tasks` läuft): Default: die Aufgabe in `-Tasks` aufnehmen, einverstanden? Bei 1.3b (`audit verify` nicht `ok`): nicht tauschen, die Ursache zuerst klären.
- **Nach dem Tausch bis 4.1:** das Skript legt rc15 selbst zurück (E.0d, E.0, E.0c).
- **4.2:** kein Rückweg von selbst; der Dauerbetrieb läuft mit rc16. Default: rc16 behalten und den Fund melden, einverstanden?
- **B.1b oder B.1c FAIL:** kein Rückweg nötig, der Dauerbetrieb läuft mit rc16 wie vorher. Claude nennt `gmail_templates` aus `doctor --json`. Default: rc16 behalten und den Fund melden, einverstanden?
- **B.1f FAIL** (ein Entwurf mit Empfänger gilt als Vorlage): Programmfehler, der einen weiterbearbeiteten Entwurf übersehen könnte. Default: Rückweg, einverstanden?
- **Aufgaben bleiben aus** (Zeile `AUFGABEN AUS: …`): nicht von Hand einschalten; Claude meldet den Stand, der Betreiber entscheidet zwischen rc16 behalten und Rückweg. **Ausnahme Teil B (B.1a, B.1z):** Die Zeile in B.1a ist normal, das Skript schaltet die Aufgabe am Ende selbst wieder ein (B.1z OK). Ist B.1z FAIL oder bricht das Skript vorher hart ab, die eine Aufgabe sofort von Hand einschalten (Abschnitt 3, „Harter Abbruch“). **Ausnahme K5** (FAIL „alle Aufgaben wieder gestartet (K5)“): Es ist nichts getauscht. Claude sieht die genannten PIDs an (`Get-CimInstance Win32_Process`, `ParentProcessId` und Befehlszeile). Gehört der Prozess zu einer Aufgabe aus `-Tasks`, beendet Claude ihn mit `Stop-Process -Id <PID>` (Hilfsskript zuerst, dann `postkauz`) und startet die Aufgaben; gehört er zu einer anderen Aufgabe oder ist er nicht zuzuordnen, nicht beenden, melden. War es ein Rückweg, hat er nicht stattgefunden.

## 9. Was nur auf dem Büro-PC prüfbar ist

- Parser-Probe unter 5.1, Aufgabenplanung, Prozessliste, Rechteprüfung, `Start-Process`.
- Ob Gmails Label `^cr` die Probe-Vorlage nennt und ob es auch einen aus ihr entstandenen Entwurf trifft (B.1h). Belegt ist bisher eine einzige Probe mit zwei Vorlagen vom 07.12.2026.

**Berichtigt gegenüber D19 (Anhalten einer einzelnen Aufgabe):** In D19 zählte die Suche nach dem Sync des Kontos jeden `sync`-Prozess mit, weil `$acc` und `$Acc` in PowerShell dieselbe Variable sind; bei mehreren Konten träfe das Beenden auch die anderen. Die erste Fassung von D24 behob das, fand danach aber gar keinen Prozess mehr (die Liste lag verschachtelt): B.1a meldete OK, auch wenn der Sync weiterlief. Gefunden in der Gegenprüfung am 23.12.2026. Diese Fassung findet genau die Prozesse des gewählten Kontos, geprobt mit zwei Konten und einem Sync, der das Anhalten der Aufgabe überlebt.
