# Abnahme D23: Umstellung auf 0.3.0-rc15 (A18 „Go 1.27.5“)

Stand: 22.12.2026 (Auftrag [A18](../auftraege/A18_go_1_27_5.md), Teil 3). Skript: [abnahme_D23.ps1](abnahme_D23.ps1) (Tausch, zwei Läufe und Rückweg nach dem Muster von [D22](abnahme_D22.md); Unterschiede in Abschnitt 1). D22 bleibt als Protokoll unverändert. Programm: Build **0.3.0-rc15**, `postkauz-windows-amd64.exe`.

**SHA256 (postkauz-windows-amd64.exe):** `<SHA256 des Builds 0.3.0-rc15>` (Platzhalter; der Wert steht im Pull Request, im Abschlussbericht und in `SHA256SUMS` neben dem Programm, für `-ExpectSha256`). Claude nimmt den Wert von dort, nie aus dem Gedächtnis.

> **Hinweis:** Das Skript ist in der Bau-Sitzung **nicht** unter Windows PowerShell 5.1 gelaufen. Geprüft ist dort mit PowerShell 7.4 unter Linux: Parser ohne Fehler, jede aufgerufene Funktion definiert, und ein Probelauf von Teil A, Teil B und Rückweg mit nachgebauter Aufgabenplanung gegen einen Testserver. **Parser-Probe** (Abschnitt 2, Schritt 2) und **Lesetest** (Schritt 6) auf dem Büro-PC bleiben deshalb **feste Schritte vor dem Tausch**.

**Zielumgebung:** Windows PowerShell 5.1 auf dem Büro-PC, **mit Administratorrechten**. Claude startet die Aufrufe aus powershell-mcp. Teil A, Teil B und Rückweg laufen **im Hintergrund** (Abschnitte 3, 5, 6), Claude liest die Protokolldatei mit.

**Worum es geht:** Das Programm ist neu gebaut, mit Go 1.27.5 statt 1.27.3 (Sicherheitsfixes in den Bausteinen von Go). An den Funktionen ändert sich nichts. Die Abnahme zeigt, dass der neue Build im Dauerbetrieb läuft wie der alte.

1. **Teil A:** Tausch ohne Migration (Schema bleibt 22), **keine Änderung der Konfiguration**, das getauschte Programm meldet `go1.27.5`, zwei vollständige Läufe, Prüfkette des Audits vor und nach dem Tausch gleich.
2. **Teil B:** eine Probe **ohne Handgriff**: zehn Minuten Betrieb ohne neue BUSY-Zeile.
3. **Rückweg** (nur bei Problemen): nach [betrieb.md](betrieb.md) 1.7i.

Das Skript ändert die Konfiguration nicht, sperrt die Datenbank nie absichtlich, legt keinen Entwurf an und **sendet nichts**.

**Dauer** (gemessen bei D22 am 22.12.2026): Teil A 4 Minuten, Teil B 11 Minuten. Mit Sicherung, wartenden Aufgaben oder einem langsamen Mailserver kann Teil A bis 45 Minuten dauern.

## Arbeitsteilung

- **[Claude]** kopiert Programm, `SHA256SUMS` und Skript auf den Büro-PC, macht Parser-Probe und Lesetest, startet das Skript im Hintergrund und liest das Protokoll mit.
- **[Betreiber]** gibt den Tausch frei und startet nach Teil A die Claude-App neu (das betrifft alle laufenden Claude-Sitzungen auf dem PC; Zeitpunkt vorher absprechen).

## 1. Was das Skript tut (Unterschiede zu D22)

- **Versionen:** `-ExpectVersion 0.3.0-rc15`, `-OldVersion 0.3.0-rc14`; das alte Programm wird `postkauz-rc14.exe`. `-AuditSince` Standard `2026-12-22T13:22:00+01:00` (Beginn von rc14 im Dauerbetrieb).
- **Go-Version (neu):** 0.3b prüft vor dem Tausch und 2.1b nach dem Tausch, dass das neue Programm `go1.27.5` meldet; sonst FAIL. `-ExpectGo` ändert den erwarteten Wert. 0.4b nennt die Go-Version des alten Programms.
- **Entfallen:** 0.15 und R.0q (`[database]` in der Konfiguration): Beide Programme kennen den Abschnitt, er darf stehen. B.2 samt temporärer Konfiguration und `-Steps`.
- **4.2:** Scheitert die Abfrage der Prozessliste, wiederholt das Skript sie alle 15 Sekunden; FAIL nur, wenn sie in der ganzen Wartezeit nie gelang.
- **R.6:** rc14 verhält sich wie rc15 (`busy`, Wartezeiten, Log-Felder); der Text nennt nur noch die Go-Version als Unterschied.
- **Unverändert:** 0.0b Administratorrechte vor dem ersten ändernden Schritt, 1.3b und 2.11 `audit verify`, 2.10 Wartezeiten und `database_busy`, 4.2 Log-Felder; `-Exe`, `-DataDir`, `-Config` Pflicht ohne Standard, `-Tasks` Pflicht (ohne Sicherungsaufgabe), laufende Sicherung abwarten, Anhalten mit 75 s Wartezeit, Umbenennen statt Überschreiben mit `-KeepStdioMcp`, Sicherung mit `-BackupTo`, Zeile `AUFGABEN AUS`, Protokoll ohne Namen und Pfade.

## 2. Vorbereitung

1. **[Claude]** Ordner `C:\PostKauz\d23` anlegen, darin `postkauz-windows-amd64.exe` (Build 0.3.0-rc15, nicht umbenennen), `SHA256SUMS` und `abnahme_D23.ps1`.
2. **[Claude] Parser-Probe** (Pflicht); erwartet ist eine **leere** Ausgabe:

   ```powershell
   $e = $null; [void][System.Management.Automation.Language.Parser]::ParseFile('C:\PostKauz\d23\abnahme_D23.ps1', [ref]$null, [ref]$e); $e
   ```

   Steht dort etwas, nicht weitermachen. **Wahrscheinlichster Bedienfehler:** die Datei beim Kopieren umkodiert; neu kopieren, nicht von Hand ändern.
3. **[Claude]** Konten (`postkauz.exe accounts list`) und Aufgaben (je Konto `sync --watch`, dazu `mcp --http`, `audit export`; **ohne** die Sicherungsaufgabe) nennen und zeigen, dazu die Pfade `<Ordner des Programms>`, `<Datenordner>`, `<Datenordner>\config.toml`, `<Sicherungsordner>`.
4. **[Claude]** prüfen, ob gerade eine Sicherung läuft (Teil A erst danach). Dazu den Beginn von rc14 nachsehen (Zeile `Tausch des Programms: …` im Protokoll von D22, Ortszeit); weicht er von 13:22 Uhr ab, Teil A und Lesetest mit `-AuditSince '<JJJJ-MM-TT>T<hh:mm:ss>+01:00'` starten. Der Wert ist nur für die Zählung in 0.14.
5. **[Claude]** Während Teil A legt keine andere Agenten-Sitzung Entwürfe an oder schließt welche. Passiert es doch, steht es als INFO 3.2b/3.4b da.
6. **[Claude] Lesetest (Pflicht, kurz im Vordergrund, mit Administratorrechten):** derselbe Aufruf wie in Abschnitt 3, aber mit `-OldVersion 0.0.0-probe` und eigener Protokolldatei:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File 'C:\PostKauz\d23\abnahme_D23.ps1' -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe 'C:\PostKauz\d23\postkauz-windows-amd64.exe' -ExpectSha256 '<SHA256 des Builds 0.3.0-rc15>' -Accounts <konto1>,<konto2>,<konto3> -Tasks "<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile 'C:\PostKauz\d23\D23_lesetest.txt'
   ```

   Erwartet: **genau zwei FAIL** (0.4: altes Programm meldet nicht `0.0.0-probe`; E.2: Teil 3 lief nicht), die Zeilen `Abbruch: Voraussetzungen fehlen; nichts geaendert` und `Ergebnis: nichts geaendert (…)`, als vorletzte Zeile `Stand: <Programm> meldet 0.3.0-rc14; postkauz-rc14.exe: fehlt`, als letzte `D23: <n> OK, 2 FAIL, <w> WARN, <s> SKIP`. Darunter **OK 0.0b** (Administratorrechte) und OK 0.3b (`go1.27.5`). Der Lesetest ändert nichts außer den üblichen Einträgen in Audit und Log. WARN in 0.6b, 0.6d, 0.8, 0.9, 0.10, 0.12 oder 0.14 sind erlaubt; Claude nennt sie. Kein echter Pfad und kein Kontoname im Protokoll. Jeder weitere FAIL: nicht tauschen, melden.
   **Wahrscheinlichste Bedienfehler:** ohne Administratorrechte gestartet (FAIL 0.0b), oder `-Tasks` ohne Anführungszeichen um die Liste (FAIL 0.6).
7. **[Claude]** `-BackupTo` vorschlagen (Ordner auf einem verschlüsselten Datenträger, [betrieb.md](betrieb.md) 2.2). Default: mit Sicherung, einverstanden?

## 3. Lauf Teil A

**Mit Administratorrechten.** Ohne sie lassen sich die Aufgaben nicht abschalten; das Skript bricht dann mit FAIL 0.0b ab, **bevor** es etwas anhält, und es ist nichts verändert. Prüfen, ob die aufrufende PowerShell erhöht ist:

```powershell
([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
```

`True`: der Aufruf unten erbt die Rechte. `False`: in powershell-mcp erhöht starten oder an `Start-Process` noch `-Verb RunAs` anhängen (Windows fragt dann nach, je nach Einstellung).

**Im Hintergrund starten** und das Protokoll mitlesen, bis die Schlusszeile `D23: …` dasteht. Derselbe Benutzer wie der Dauerbetrieb. Jeder Pfadwert steht als `'"…"'` da, weil `Start-Process` in PowerShell 5.1 keine Anführungszeichen setzt:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d23\abnahme_D23.ps1"','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d23\postkauz-windows-amd64.exe"','-ExpectSha256','<SHA256 des Builds 0.3.0-rc15>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp','-BackupTo','"<Sicherungsordner>"'
```

```powershell
Get-Content '<Ordner des Programms>\D23_windows.txt' -Tail 40
```

(wiederholt aufrufen). Bestanden ist Teil A nur mit den letzten Zeilen `Stand: <Programm> meldet 0.3.0-rc15; postkauz-rc14.exe: 0.3.0-rc14` und `D23: <n> OK, 0 FAIL, <w> WARN, <s> SKIP`. Jedes WARN nennt Claude im Bericht.

Danach **zuerst Teil B starten** (B.1 beobachtet den gemeinsamen Start der Sync-Aufgaben), dann die **Claude-App neu starten** (Rechtsklick auf das Claude-Symbol unten rechts → „Beenden“, dann wieder öffnen). Teil B läuft als eigener Prozess weiter.

### Harter Abbruch

Fenster oder Werkzeug beendet, PC neu gestartet, Skript ohne Schlusszeile: erst `postkauz.exe version` ansehen.

- **Teil A, meldet es rc14:** nichts getauscht. Die Aufgaben von Hand einschalten (Aufgabenplanung → Aufgabe → Rechtsklick → „Aktivieren“, dann „Ausführen“; für „audit export“ nur „Aktivieren“). **Vor „Ausführen“** die Prozessliste ansehen (betrieb.md 1.4), nicht die Spalte „Status“: Läuft noch ein alter `sync --watch`, nur „Aktivieren“ und weiter nach Abschnitt 8.
- **Teil A, steht im Protokoll die Zeile von 4.1 „je Konto laeuft ein sync --watch …“ auf OK und keine Zeile 4.1 auf FAIL:** kein Rückweg; der Dauerbetrieb läuft mit rc15, es fehlen nur 4.2 und 3.1i.
- **Teil A, meldet es rc15 (ohne diese Zeile) oder fehlt `postkauz.exe`:** den Rückweg nach Abschnitt 6 laufen lassen. Soll rc15 bleiben (Teil 3 war schon durch), stattdessen die Aufgaben von Hand einschalten; Default: Rückweg, der Betreiber entscheidet.
- **Teil B:** hält nichts an und legt nichts an.
- **Rückweg:** meldet es rc14, Aufgaben von Hand ein; meldet es rc15, den Rückweg erneut starten; fehlt `postkauz.exe`, `postkauz-rc14.exe` nach `postkauz.exe` kopieren, `doctor` ansehen, dann Aufgaben ein.

## 4. Erwartet (Teil A)

| Nr | erwartet |
|---|---|
| 0.0b | Pflicht: OK Administratorrechte; sonst FAIL und nichts geändert |
| 0.1–0.14 | wie D22 (OK, INFO oder erlaubtes WARN) |
| 0.3b | **neu:** OK neues Programm mit `go1.27.5` gebaut |
| 0.4b | **neu:** INFO Go-Version des alten Programms (`go1.27.3`) |
| 0.16, 0.17 | INFO `duplicate_groups` vor dem Tausch; INFO Zeitzone der Ausgaben |
| 1.0–1.5 | wie D22; 1.3b OK `audit verify` vor dem Tausch |
| 2.1–2.9 | wie D22 (rc15 läuft, `postkauz-rc14.exe` daneben, Schema 22, keine neue Warnung); dazu die Zeile `Tausch des Programms: …` |
| 2.1b | **neu:** OK das getauschte Programm meldet `go1.27.5` |
| 2.10, 2.10b | OK beide Wartezeiten (ohne `[database]` in der Konfiguration `5s` und `60s`); INFO Zahl der BUSY-Zeilen der letzten 7 Tage (auch von rc14, kein Fehler) |
| 2.11 | OK `audit verify` wie in 1.3b |
| 3.1–3.8 | wie D22 (zwei Läufe je Konto, Exit 0, Entwürfe mit Grund aus dem Audit) |
| 4.1 bzw. E.1 | Aufgaben wieder an |
| 4.2 | OK Log-Zeilen mit `cmd`, bekannte Zeilen mit `account`. Ein FAIL hier tauscht **nicht** zurück; der Dauerbetrieb läuft, der Betreiber entscheidet |
| 4.2a | INFO nur, wenn die Prozessliste zwischendurch nicht lesbar war und die Wiederholung half |
| 4.2b | INFO; WARN mit Zahl, wenn ein Konto in 10 Minuten keine Zeile `full UID check of all mailboxes` schrieb |
| 4.2c | INFO Zeilen ohne `pid` (erwartet 0) und Zeilen anderer Prozesse (der stdio-MCP der Claude-App läuft bis zum Neustart mit rc14 weiter) |
| 3.1i, 3.1j | wie D22 (nur INFO oder WARN) |
| E.0–E.2 | nur nach einem FAIL: rc14 kommt zurück, wie D22 |

## 5. Teil B (ohne Handgriff, gleich nach Teil A)

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d23\abnahme_D23.ps1"','-TeilB','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-Accounts','<konto1>,<konto2>,<konto3>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"'
```

Mitlesen: `Get-Content '<Ordner des Programms>\D23_teilB.txt' -Tail 40`. Administratorrechte braucht Teil B nur, wenn die Aufgaben selbst erhöht laufen (sonst sieht es deren Befehlszeilen nicht, FAIL BV.3).

| Nr | erwartet |
|---|---|
| BV.1–BV.3 | OK: Programm meldet rc15 und `go1.27.5`, `-Accounts` vollständig, je Konto läuft ein `sync --watch` |
| BV.5 | INFO, oder WARN, solange die Claude-App nicht neu gestartet ist (verglichen wird mit dem Zeitpunkt des Tauschs) |
| B.1 | OK „keine neue BUSY-Zeile“; sonst WARN mit Zahl, `pid` und Konto. **Kein FAIL:** ein Stau des Datenträgers kann von außen kommen. Claude sucht dann im Log nach `slow write transaction` im selben Zeitraum und nennt Funktion und Dauer |

B.1 fordert am Anfang für alle Konten zugleich einen vollständigen Lauf an (`sync request`), damit auch bei einem späteren Start Betrieb herrscht. Teil B lässt sich jederzeit wiederholen.

## 6. Rückweg (nur bei Problemen)

Die Konfiguration bleibt, wie sie ist, auch `[database]` und `[output]`. Mit Administratorrechten im Hintergrund:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d23\abnahme_D23.ps1"','-Rueckweg','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d23\postkauz-windows-amd64.exe"','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp'
```

Nach [betrieb.md](betrieb.md) 1.7i: 0.0b Administratorrechte, R.0 bis R.0p Voraussetzungen, R.1 Aufgaben anhalten, R.2 keine Aktion `draft_update`/`draft_discard` offen (sonst bis zu drei Läufe mit rc15), R.3 rc14 an seinen Platz, R.4 `doctor`, R.5 ein Lauf, R.7 Aufgaben an. An der Datenbank ist nichts zurückzubauen. Zeiten stehen auch unter rc14 in der eingestellten Zone.

**Von Hand (ohne Skript):** Aufgaben anhalten, mit rc15 offene Aktionen prüfen ([betrieb.md](betrieb.md) 1.7c), `postkauz-rc14.exe` an die Stelle von `postkauz.exe`, `postkauz.exe doctor`, Aufgaben starten, Claude-App neu starten.

## 7. Aufräumen

Nichts. Das Skript legt außer dem Protokoll keine Dateien an; `postkauz-rc14.exe` bleibt als Rückweg liegen.

## 8. Wenn etwas FAIL ist

- **Vor dem Tausch** (Teil 0, Teil 1): nichts getauscht; Claude meldet die Zeile. Bei 0.3b (falsche Go-Version): der Build ist falsch, neu bauen. Bei 0.6d/1.1 (Aufgabe außerhalb von `-Tasks` läuft): Default: die Aufgabe in `-Tasks` aufnehmen, einverstanden? Bei 1.3b (`audit verify` nicht `ok`): nicht tauschen, die Ursache zuerst klären.
- **Nach dem Tausch bis 4.1:** das Skript legt rc14 selbst zurück (E.0d, E.0, E.0c).
- **4.2:** kein Rückweg von selbst; der Dauerbetrieb läuft mit rc15. Default: rc15 behalten und den Fund melden, einverstanden?
- **Aufgaben bleiben aus** (Zeile `AUFGABEN AUS: …`): nicht von Hand einschalten; Claude meldet den Stand, der Betreiber entscheidet zwischen rc15 behalten und Rückweg. **Ausnahme K5** (FAIL „alle Aufgaben wieder gestartet (K5)“): Es ist nichts getauscht. Claude sieht die genannten PIDs an (`Get-CimInstance Win32_Process`, `ParentProcessId` und Befehlszeile). Gehört der Prozess zu einer Aufgabe aus `-Tasks`, beendet Claude ihn mit `Stop-Process -Id <PID>` (Hilfsskript zuerst, dann `postkauz`) und startet die Aufgaben; gehört er zu einer anderen Aufgabe oder ist er nicht zuzuordnen, nicht beenden, melden. War es ein Rückweg, hat er nicht stattgefunden.

## 9. Was aus der Gegenprüfung von A17 umgesetzt ist

- **R.6** nannte für das alte Programm einen falschen Fehlercode; der Text ist neu gefasst (Abschnitt 1).
- **Prozessliste in 4.2:** eine einzelne gescheiterte Abfrage gab FAIL; jetzt wiederholt das Skript sie.
- **Lesetest:** „ändert nichts“ heißt „nichts außer Audit und Log“; so steht es jetzt da.
- **Nur auf dem Büro-PC prüfbar:** Parser-Probe unter 5.1, Aufgabenplanung, Prozessliste, Rechteprüfung, `Start-Process`.
