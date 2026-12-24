# Abnahme D26: Umstellung auf 0.3.0-rc18 (A20 „Kontaktname statt Absendername“)

Stand: 24.12.2026 (Auftrag [A20](../auftraege/A20_kontaktnamen.md), Teil 6). Skript: [abnahme_D26.ps1](abnahme_D26.ps1) (Tausch, zwei Läufe und Rückweg nach dem Muster von [D25](abnahme_D25.md); Unterschiede in Abschnitt 1). D25 bleibt als Protokoll unverändert. Programm: Build **0.3.0-rc18**, `postkauz-windows-amd64.exe`.

**SHA256 (postkauz-windows-amd64.exe):** `<SHA256 des Builds 0.3.0-rc18>` (Platzhalter; der Wert steht im Pull Request, im Abschlussbericht und in `SHA256SUMS` neben dem Programm, für `-ExpectSha256`). Claude nimmt den Wert von dort, nie aus dem Gedächtnis.

> **Hinweis:** Das Skript ist in der Bau-Sitzung **nicht** unter Windows PowerShell 5.1 gelaufen. Geprüft ist dort mit PowerShell 7.4 unter Linux: Parser ohne Fehler, jede aufgerufene Funktion definiert, und ein Probelauf von Teil A, Teil B, Teil C und Rückweg mit nachgebauter Aufgabenplanung (gegen einen Testserver mit zwei Konten). **Parser-Probe** (Abschnitt 2, Schritt 2) und **Lesetest** (Schritt 6) auf dem Büro-PC bleiben deshalb **feste Schritte vor dem Tausch**.

**Zielumgebung:** Windows PowerShell 5.1 auf dem Büro-PC, Teil A und Rückweg **mit Administratorrechten**. Claude startet die Aufrufe aus powershell-mcp. Teil A, Teil B und Rückweg laufen **im Hintergrund** (Abschnitte 3, 5, 6), Claude liest die Protokolldatei mit. Teil C dauert Sekunden.

**Worum es geht:** PostKauz zeigt bei Absendern den Namen aus den eigenen Kontakten, sobald für ein Konto eine Kontaktdatei im Datenordner liegt ([cli.md](cli.md) Abschnitt 2p). Ohne Datei bleibt alles wie vorher. Die Abnahme zeigt deshalb zweierlei, in getrennten Schritten:

1. **Teil A:** Tausch ohne Migration (Schema bleibt 22), **keine Änderung der Konfiguration**, zwei vollständige Läufe. Eine feste Suche liefert vor und nach dem Tausch dieselben Mails und keinen Kontaktnamen.
2. **Teil B:** ohne Handgriff, zehn Minuten Betrieb ohne neue BUSY-Zeile (B.2).
3. **Teil C (eigener Entscheid des Betreibers, nach Teil A):** legt die Kontaktdatei **eines** Kontos an ihren Platz und prüft Anzeige und Suche an einer Beispielmail. Tauscht nichts, hält nichts an. Bei einem Fehler kommt die Datei wieder weg.
4. **Rückweg** (nur bei Problemen): nach [betrieb.md](betrieb.md) 1.7l.

Das Skript ändert die Konfiguration nicht, sperrt die Datenbank nie absichtlich, legt keinen Entwurf an und **sendet nichts**. Nur Teil C legt eine Datei an.

**Dauer:** Teil A rund 4 Minuten wie bei D22 und D25, mit Sicherung oder einem langsamen Mailserver länger. Teil B: 11 Minuten. Teil C: unter einer Minute.

## Arbeitsteilung

- **[Claude]** kopiert Programm, `SHA256SUMS` und Skript auf den Büro-PC, macht Parser-Probe und Lesetest, startet das Skript im Hintergrund, liest das Protokoll mit und bereitet für Teil C die Kontaktdatei vor.
- **[Betreiber]** gibt den Tausch (Teil A) frei, später getrennt davon die Kontaktdatei (Teil C), und startet nach Teil A die Claude-App neu (das betrifft alle laufenden Claude-Sitzungen auf dem PC; Zeitpunkt vorher absprechen). Sonst kein Handgriff.

## 1. Was das Skript tut (Unterschiede zu D25)

- **Versionen:** `-ExpectVersion 0.3.0-rc18`, `-OldVersion 0.3.0-rc17`; das alte Programm wird `postkauz-rc17.exe`. Beide sind mit `go1.27.5` gebaut (0.3b, 0.4b, 2.1b).
- **0.19, 1.6 und 2.12 (neu): feste Suche.** 0.19 zählt die Kontaktdateien im Datenordner, erwartet 0. In 1.6 sucht das Skript mit dem alten Programm je Konto `before:<heute minus 30 Tage>` (höchstens 200 Treffer), in 2.12 dasselbe mit dem neuen, beides bei angehaltenen Aufgaben. Erwartet: dieselben IDs in derselben Reihenfolge und kein `from_contact`, sonst FAIL. Liegt schon eine Kontaktdatei, WARN 0.19, und die Prüfung entfällt (SKIP 2.12).
- **Teil C (neu):** Schalter `-TeilC` mit `-ContactsFile`, `-ContactsAccount` und `-ProbeContactMessage`, Abschnitt 5b. Ins Protokoll kommen nur Ja oder Nein und Zahlen, nie Name, Adresse, Betreff, die ID oder ein Pfad.
- **3.3d:** nennt je Gmail-Konto weiter das Ergebnis der Vorlagen-Abfrage neben dem Ergebnis vor dem Tausch. rc17 fragt auf demselben Weg; stand der Fehler schon vorher da, kommt er nicht von rc18.
- **Entfallen:** Probemail und Neuaufbereitung (0.18, 3.1k, 3.3e, 3.3f, 3.3g) samt `-ProbeMessage`. rc18 bereitet keinen Bestand neu auf.
- **R.6, R.6b:** nennen, was unter rc17 fehlt, und wie viele Kontaktdateien da sind.
- **Unverändert:** alles andere aus D25, auch 0.0b, 1.3b, 2.10, 2.11, 4.2, die Pflichtangaben `-Exe`, `-DataDir`, `-Config`, `-Tasks` und das Protokoll ohne Namen und Pfade.

## 2. Vorbereitung

1. **[Claude]** Ordner `C:\PostKauz\d26` anlegen, darin `postkauz-windows-amd64.exe` (Build 0.3.0-rc18, nicht umbenennen), `SHA256SUMS` und `abnahme_D26.ps1`.
2. **[Claude] Parser-Probe** (Pflicht); erwartet ist eine **leere** Ausgabe:

   ```powershell
   $e = $null; [void][System.Management.Automation.Language.Parser]::ParseFile('C:\PostKauz\d26\abnahme_D26.ps1', [ref]$null, [ref]$e); $e
   ```

   Steht dort etwas, nicht weitermachen. **Wahrscheinlichster Bedienfehler:** die Datei beim Kopieren umkodiert; neu kopieren, nicht von Hand ändern.
3. **[Claude]** Konten (`postkauz.exe accounts list`) und Aufgaben (je Konto `sync --watch`, dazu `mcp --http`, `audit export`; **ohne** die Sicherungsaufgabe) nennen und zeigen, dazu die Pfade `<Ordner des Programms>`, `<Datenordner>`, `<Datenordner>\config.toml`, `<Sicherungsordner>`.
4. **[Claude]** prüfen, ob gerade eine Sicherung läuft (Teil A erst danach). `-AuditSince` braucht es nicht: Standard ist der Beginn von rc17 im Dauerbetrieb (23.12.2026, 15:31 Uhr), der Wert ist nur für die Zählung in 0.14.
5. **[Claude]** Während Teil A legt keine andere Agenten-Sitzung Entwürfe an oder schließt welche. Passiert es doch, steht es als INFO 3.2b/3.4b da.
6. **[Claude] Lesetest (Pflicht, kurz im Vordergrund, mit Administratorrechten):** derselbe Aufruf wie in Abschnitt 3, aber mit `-OldVersion 0.0.0-probe` und eigener Protokolldatei:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File 'C:\PostKauz\d26\abnahme_D26.ps1' -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe 'C:\PostKauz\d26\postkauz-windows-amd64.exe' -ExpectSha256 '<SHA256 des Builds 0.3.0-rc18>' -Accounts <konto1>,<konto2>,<konto3> -Tasks "<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile 'C:\PostKauz\d26\D26_lesetest.txt'
   ```

   Erwartet: **genau zwei FAIL** (0.4: altes Programm meldet nicht `0.0.0-probe`; E.2: Teil 3 lief nicht), die Zeilen `Abbruch: Voraussetzungen fehlen; nichts geaendert` und `Ergebnis: nichts geaendert (…)`, gegen Ende die Zeile `Stand: <Programm> meldet 0.3.0-rc17; postkauz-rc17.exe: fehlt`, als letzte `D26: <n> OK, 2 FAIL, <w> WARN, <s> SKIP`. Darunter **OK 0.0b** (Administratorrechte), OK 0.3b (`go1.27.5`) und INFO 0.19 (0 Kontaktdateien). Der Lesetest ändert nichts außer den üblichen Einträgen in Audit und Log. WARN in 0.6b, 0.6d, 0.8, 0.9, 0.10, 0.12 oder 0.14 sind erlaubt; WARN 0.19 heißt, dass schon eine Kontaktdatei da ist; Claude nennt es. Kein echter Pfad und kein Kontoname im Protokoll. Jeder weitere FAIL: nicht tauschen, melden.
   **Wahrscheinlichste Bedienfehler:** ohne Administratorrechte gestartet (FAIL 0.0b) oder `-Tasks` ohne Anführungszeichen um die Liste (FAIL 0.6).
7. **[Claude]** `-BackupTo` vorschlagen (Ordner auf einem verschlüsselten Datenträger, [betrieb.md](betrieb.md) 2.2). Default: mit Sicherung, einverstanden?

## 3. Lauf Teil A

**Mit Administratorrechten.** Ohne sie lassen sich die Aufgaben nicht abschalten; das Skript bricht dann mit FAIL 0.0b ab, **bevor** es etwas anhält, und es ist nichts verändert. Prüfen, ob die aufrufende PowerShell erhöht ist:

```powershell
([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
```

`True`: der Aufruf unten erbt die Rechte. `False`: in powershell-mcp erhöht starten oder an `Start-Process` noch `-Verb RunAs` anhängen (Windows fragt dann nach, je nach Einstellung).

**Im Hintergrund starten** und das Protokoll mitlesen, bis die Schlusszeile `D26: …` dasteht. Derselbe Benutzer wie der Dauerbetrieb. Jeder Pfadwert steht als `'"…"'` da, weil `Start-Process` in PowerShell 5.1 keine Anführungszeichen setzt:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d26\abnahme_D26.ps1"','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d26\postkauz-windows-amd64.exe"','-ExpectSha256','<SHA256 des Builds 0.3.0-rc18>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp','-BackupTo','"<Sicherungsordner>"'
```

```powershell
Get-Content '<Ordner des Programms>\D26_windows.txt' -Tail 40
```

(wiederholt aufrufen). Bestanden ist Teil A nur mit den letzten Zeilen `Stand: <Programm> meldet 0.3.0-rc18; postkauz-rc17.exe: 0.3.0-rc17` und `D26: <n> OK, 0 FAIL, <w> WARN, <s> SKIP`. Jedes WARN nennt Claude im Bericht.

Danach gleich **Teil B** (Abschnitt 5), dann die **Claude-App neu starten** (Rechtsklick auf das Claude-Symbol unten rechts → „Beenden“, dann wieder öffnen). Bis dahin nutzt ihr MCP noch rc17; es liest dieselbe Datenbank, zeigt aber auch nach Teil C keine Kontaktnamen.

### Harter Abbruch

Fenster oder Werkzeug beendet, PC neu gestartet, Skript ohne Schlusszeile: erst `postkauz.exe version` ansehen.

- **Teil A, meldet es rc17:** nichts getauscht. Die Aufgaben von Hand einschalten (Aufgabenplanung → Aufgabe → Rechtsklick → „Aktivieren“, dann „Ausführen“; für „audit export“ nur „Aktivieren“). **Vor „Ausführen“** die Prozessliste ansehen (betrieb.md 1.4), nicht die Spalte „Status“: Läuft noch ein alter `sync --watch`, nur „Aktivieren“ und weiter nach Abschnitt 8.
- **Teil A, steht im Protokoll die Zeile von 4.1 „je Konto laeuft ein sync --watch …“ auf OK und keine Zeile 4.1 auf FAIL:** kein Rückweg; der Dauerbetrieb läuft mit rc18, es fehlen nur 4.2 und 3.1i.
- **Teil A, meldet es rc18 (ohne diese Zeile) oder fehlt `postkauz.exe`:** den Rückweg nach Abschnitt 6 laufen lassen. Soll rc18 bleiben (Teil 3 war schon durch), stattdessen die Aufgaben von Hand einschalten; Default: Rückweg, der Betreiber entscheidet.
- **Teil B:** nichts zu tun, es ändert nichts; einfach wiederholen.
- **Teil C:** im Datenordner unter `contacts` nachsehen. Liegt dort `<konto>.vcf` oder `<konto>.vcf.neu`, diese Datei löschen und Teil C wiederholen.
- **Rückweg:** meldet es rc17, Aufgaben von Hand ein; meldet es rc18, den Rückweg erneut starten; fehlt `postkauz.exe`, `postkauz-rc17.exe` nach `postkauz.exe` kopieren, `doctor` ansehen, dann Aufgaben ein.

## 4. Erwartet (Teil A)

| Nr | erwartet |
|---|---|
| 0.0b | Pflicht: OK Administratorrechte; sonst FAIL und nichts geändert |
| 0.1–0.14 | wie D25 (OK, INFO oder erlaubtes WARN) |
| 0.3b | OK neues Programm mit `go1.27.5` gebaut |
| 0.4b | INFO Go-Version des alten Programms (`go1.27.5`) |
| 0.19 | **neu:** INFO 0 Kontaktdateien; WARN, wenn schon eine da ist |
| 0.16, 0.17 | INFO `duplicate_groups` vor dem Tausch; INFO Zeitzone der Ausgaben |
| 1.0–1.5 | wie D25; 1.3b OK `audit verify` vor dem Tausch |
| 1.6 | **neu:** OK feste Suche je Konto mit rc17 gelesen |
| 2.1–2.9 | wie D25 (rc18 läuft, `postkauz-rc17.exe` daneben, Schema 22, keine neue Warnung); dazu die Zeile `Tausch des Programms: …` |
| 2.1b | OK das getauschte Programm meldet `go1.27.5` |
| 2.10, 2.10b | OK beide Wartezeiten (ohne `[database]` in der Konfiguration `5s` und `60s`); INFO Zahl der BUSY-Zeilen der letzten 7 Tage (auch von rc17, kein Fehler) |
| 2.11 | OK `audit verify` wie in 1.3b |
| 2.12 | **neu:** OK feste Suche: je Konto dieselben IDs in gleicher Folge, 0 mit `from_contact`. FAIL: rc17 kommt zurück. SKIP nach WARN 0.19 |
| 3.1–3.8 | wie D25 (zwei Läufe je Konto, Exit 0, Entwürfe mit Grund aus dem Audit) |
| 3.3d | je Gmail-Konto OK „Vorlagen am Server abgefragt“, daneben das Ergebnis vor dem Tausch. WARN mit Grund, wenn die Abfrage scheiterte |
| 4.1 bzw. E.1 | Aufgaben wieder an |
| 4.2 | OK Log-Zeilen mit `cmd`, bekannte Zeilen mit `account`. Ein FAIL hier tauscht **nicht** zurück; der Dauerbetrieb läuft, der Betreiber entscheidet |
| 4.2a | INFO nur, wenn die Prozessliste zwischendurch nicht lesbar war und die Wiederholung half |
| 4.2b | INFO; WARN mit Zahl, wenn ein Konto in 10 Minuten keine Zeile `full UID check of all mailboxes` schrieb |
| 4.2c | INFO Zeilen ohne `pid` (erwartet 0) und Zeilen anderer Prozesse (der stdio-MCP der Claude-App läuft bis zum Neustart mit rc17 weiter) |
| 3.1i, 3.1j | wie D25 (nur INFO oder WARN) |
| E.0–E.2 | nur nach einem FAIL: rc17 kommt zurück, wie D25 |

## 5. Teil B (ohne Handgriff, gleich nach Teil A)

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d26\abnahme_D26.ps1"','-TeilB','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-Accounts','<konto1>,<konto2>,<konto3>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"'
```

Mitlesen: `Get-Content '<Ordner des Programms>\D26_teilB.txt' -Tail 40`. Administratorrechte braucht Teil B nur, wenn die Aufgaben selbst erhöht laufen (sonst sieht es deren Befehlszeilen nicht, FAIL BV.3).

| Nr | erwartet |
|---|---|
| BV.1–BV.3 | OK: Programm meldet rc18 und `go1.27.5`, `-Accounts` vollständig, je Konto läuft ein `sync --watch` |
| BV.5 | INFO, oder WARN, solange die Claude-App nicht neu gestartet ist (verglichen wird mit dem Zeitpunkt des Tauschs) |
| B.2 | OK „keine neue BUSY-Zeile“; sonst WARN mit Zahl, `pid` und Konto. **Kein FAIL:** ein Stau des Datenträgers kann von außen kommen. Claude sucht dann im Log nach `slow write transaction` im selben Zeitraum und nennt Funktion und Dauer |

B.2 fordert am Anfang für alle Konten zugleich einen vollständigen Lauf an (`sync request`), damit auch bei einem späteren Start Betrieb herrscht. Teil B lässt sich jederzeit wiederholen.

## 5b. Teil C: Kontaktdatei eines Kontos (nur nach eigenem Entscheid des Betreibers)

Vorher:

1. **[Claude]** die Kontaktdatei vorbereiten: vCard in UTF-8 mit den Kontakten **des Google-Kontos, das zu diesem PostKauz-Konto gehört** ([betrieb.md](betrieb.md) 1.7l). Private Kontakte kommen nicht in ein Konto, das andere mitlesen. Die Datei liegt außerhalb dieses Repositorys und kommt weder in den Pull Request noch in einen Bericht.
2. **[Claude]** eine Nachricht dieses Kontos für `-ProbeContactMessage` festlegen, deren Absender in der Datei steht, am besten mit einem Namen, den die Mail selbst nicht nennt. Die ID gehört nur in den Aufruf.

Aufruf, ohne Administratorrechte, im Vordergrund:

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File 'C:\PostKauz\d26\abnahme_D26.ps1' -TeilC -ContactsFile '<Kontaktdatei>' -ContactsAccount <konto1> -ProbeContactMessage <ID> -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -Accounts <konto1>,<konto2>,<konto3> -Tasks "<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"
```

Protokoll: `<Ordner des Programms>\D26_teilC.txt`.

| Nr | erwartet |
|---|---|
| CV.1–CV.4 | OK: Programm meldet rc18, Konto bekannt, Datei und ID angegeben |
| CV.5 | OK noch keine Kontaktdatei für dieses Konto. FAIL: Abbruch vor jeder Änderung; das Skript ersetzt nie eine vorhandene Datei |
| CV.6 | OK Nachricht gehört zu diesem Konto und steht in `show`, `thread` und `search`. FAIL bei sehr langen Threads, deren Ausgabe Nachrichten auslässt: andere Nachricht nehmen |
| CV.7 | OK vorher kein `from_contact` |
| C.1 | OK Datei liegt an ihrem Platz (kopiert unter einem Zwischennamen, dann umbenannt; die Vorlage bleibt liegen) |
| C.2 | OK `doctor` nennt mehr als 0 Adressen mit Namen, dazu die Zahl der mehrdeutigen Adressen und übersprungenen Karten |
| C.3, C.4 | OK `from_contact` steht in allen drei Ausgaben, überall derselbe Name |
| C.5 | OK `from` ist unverändert |
| C.6 | OK die Suche nach dem Kontaktnamen findet die Nachricht. WARN, wenn der Name unter 3 Zeichen hat (`ae` und `oe` zählen als eines) oder ein Anführungszeichen enthält |
| C.6b | nur als WARN: Die Mail nennt den Namen schon selbst, C.6 beweist dann nichts |
| C.9 | nur nach einem FAIL: OK die Datei ist wieder weg |

Bestanden mit der Zeile `Ergebnis: Kontaktnamen sind fuer dieses Konto an; …` und `D26: <n> OK, 0 FAIL, …`. **Danach** löscht Claude die Vorlage, wenn sie nicht mehr gebraucht wird: Sie enthält Namen und Adressen im Klartext. Abschalten: die Datei in `contacts` löschen, kein Neustart nötig.

## 6. Rückweg (nur bei Problemen)

Die Konfiguration bleibt, wie sie ist, auch `[database]` und `[output]`. Mit Administratorrechten im Hintergrund:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d26\abnahme_D26.ps1"','-Rueckweg','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d26\postkauz-windows-amd64.exe"','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp'
```

Nach [betrieb.md](betrieb.md) 1.7l: 0.0b Administratorrechte, R.0 bis R.0p Voraussetzungen, R.1 Aufgaben anhalten, R.2 keine Aktion `draft_update`/`draft_discard` offen (sonst bis zu drei Läufe mit rc18), R.3 rc17 an seinen Platz, R.4 `doctor`, R.5 ein Lauf, R.7 Aufgaben an. An der Datenbank ist nichts zurückzubauen. Eine Kontaktdatei aus Teil C übergeht rc17; sie kann liegen bleiben, außer `attach_dir` ist der Datenordner selbst (WARN R.6b, [betrieb.md](betrieb.md) 1.7l).

**Von Hand (ohne Skript):** Aufgaben anhalten, mit rc18 offene Aktionen prüfen ([betrieb.md](betrieb.md) 1.7c), `postkauz-rc17.exe` an die Stelle von `postkauz.exe`, `postkauz.exe doctor`, Aufgaben starten, Claude-App neu starten.

**Von Hand, wenn rc18 selbst defekt ist** (`sync` oder `action list` scheitert mit rc18): Dann bleiben der Selbstrückweg an E.0d und `-Rueckweg` an R.2 stehen, weil beide offene Aktionen mit rc18 prüfen und ausführen. In dieser Reihenfolge, mit Administratorrechten:

1. Alle Aufgaben aus `-Tasks` beenden und deaktivieren (Aufgabenplanung → Aufgabe → Rechtsklick → „Beenden“, dann „Deaktivieren“), auch wenn das Skript sie schon ausgeschaltet hat. In der Prozessliste ([betrieb.md](betrieb.md) 1.4) darf danach kein `postkauz` mit `sync`, `--http` oder `audit` mehr laufen.
2. Programme tauschen; das defekte bleibt für die Fehlersuche liegen:

   ```powershell
   Rename-Item '<Ordner des Programms>\postkauz.exe' 'postkauz-rc18-defekt.exe'
   Copy-Item '<Ordner des Programms>\postkauz-rc17.exe' '<Ordner des Programms>\postkauz.exe'
   & '<Ordner des Programms>\postkauz.exe' version
   ```

   Erwartet: `postkauz 0.3.0-rc17 (go1.27.5 windows/amd64)`.
3. Offene Aktionen mit rc17 ansehen:

   ```powershell
   & '<Ordner des Programms>\postkauz.exe' action list --state queued,running,requested --json --data-dir '<Datenordner>' --config '<Datenordner>\config.toml'
   ```

   rc17 kennt die Herkünfte `draft_update` und `draft_discard` (seit rc9) und führt solche Aktionen beim nächsten Lauf mit denselben Grenzen aus. Claude nennt die Zahl im Bericht; sie hält den Rückweg nicht auf.
4. `& '<Ordner des Programms>\postkauz.exe' doctor --data-dir '<Datenordner>' --config '<Datenordner>\config.toml'`: Datenbank `ok`, Schema 22. Sonst hier anhalten und melden.
5. Aufgaben „Aktivieren“, dann „Ausführen“ (für „audit export“ nur „Aktivieren“), danach die Claude-App neu starten.

## 7. Aufräumen

Teil A und B legen außer dem Protokoll keine Dateien an. Nach Teil C die Vorlage der Kontaktdatei löschen (Abschnitt 5b); `postkauz-rc17.exe` bleibt als Rückweg liegen.

## 8. Wenn etwas FAIL ist

- **Vor dem Tausch** (Teil 0, Teil 1): nichts getauscht; Claude meldet die Zeile. Bei 0.3b (falsche Go-Version): der Build ist falsch, neu bauen. Bei 0.6d/1.1 (Aufgabe außerhalb von `-Tasks` läuft): Default: die Aufgabe in `-Tasks` aufnehmen, einverstanden? Bei 1.3b (`audit verify` nicht `ok`): nicht tauschen, die Ursache zuerst klären.
- **Nach dem Tausch bis 4.1:** das Skript legt rc17 selbst zurück (E.0d, E.0, E.0c).
- **4.2:** kein Rückweg von selbst; der Dauerbetrieb läuft mit rc18. Default: rc18 behalten und den Fund melden, einverstanden?
- **2.12 FAIL** (feste Suche weicht ab): rc17 kommt zurück. Es liegt keine Kontaktdatei da und die Aufgaben sind aus, also darf sich nichts ändern. Claude vergleicht die Suche mit beiden Programmen von Hand und meldet den Unterschied.
- **Teil C, C.2 FAIL:** Die Datei ist nicht lesbar oder enthält keine Adresse mit Namen. Meist ist sie keine vCard in UTF-8. Default: Datei neu holen, Teil C wiederholen, einverstanden?
- **Teil C, C.3 FAIL:** Der Absender steht nicht oder unter verschiedenen Namen in der Datei. Default: mit einer anderen Nachricht wiederholen, einverstanden?
- **Aufgaben bleiben aus** (Zeile `AUFGABEN AUS: …`): nicht von Hand einschalten; Claude meldet den Stand, der Betreiber entscheidet zwischen rc18 behalten und Rückweg. **Ausnahme K5** (FAIL „alle Aufgaben wieder gestartet (K5)“): Es ist nichts getauscht. Claude sieht die genannten PIDs an (`Get-CimInstance Win32_Process`, `ParentProcessId` und Befehlszeile). Gehört der Prozess zu einer Aufgabe aus `-Tasks`, beendet Claude ihn mit `Stop-Process -Id <PID>` (Hilfsskript zuerst, dann `postkauz`) und startet die Aufgaben; gehört er zu einer anderen Aufgabe oder ist er nicht zuzuordnen, nicht beenden, melden. War es ein Rückweg, hat er nicht stattgefunden.

## 9. Was nur auf dem Büro-PC prüfbar ist

- Parser-Probe unter 5.1, Aufgabenplanung, Prozessliste, Rechteprüfung, `Start-Process`.
- Ob ein echter Export aus Google Kontakte so aufgebaut ist wie angenommen (Teil C, C.2: Zahl der Adressen, der mehrdeutigen Adressen und der übersprungenen Karten).
- Ob eine Kontaktdatei mit Umlauten im Pfad unter Windows gefunden wird (Teil C).
