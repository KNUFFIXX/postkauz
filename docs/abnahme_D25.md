# Abnahme D25: Umstellung auf 0.3.0-rc17 (A19 „Schriftgröße 0 außen, lesbar innen“)

Stand: 23.12.2026 (Auftrag [A19](../auftraege/A19_schriftgroesse.md), Teil 5). Skript: [abnahme_D25.ps1](abnahme_D25.ps1) (Tausch, zwei Läufe und Rückweg nach dem Muster von [D24](abnahme_D24.md); Unterschiede in Abschnitt 1). D24 bleibt als Protokoll unverändert. Programm: Build **0.3.0-rc17**, `postkauz-windows-amd64.exe`.

**SHA256 (postkauz-windows-amd64.exe):** `<SHA256 des Builds 0.3.0-rc17>` (Platzhalter; der Wert steht im Pull Request, im Abschlussbericht und in `SHA256SUMS` neben dem Programm, für `-ExpectSha256`). Claude nimmt den Wert von dort, nie aus dem Gedächtnis.

> **Hinweis:** Das Skript ist in der Bau-Sitzung **nicht** unter Windows PowerShell 5.1 gelaufen. Geprüft ist dort mit PowerShell 7.4 unter Linux: Parser ohne Fehler, jede aufgerufene Funktion definiert, und ein Probelauf von Teil A, Teil B und Rückweg mit nachgebauter Aufgabenplanung (gegen einen Testserver mit zwei Konten). **Parser-Probe** (Abschnitt 2, Schritt 2) und **Lesetest** (Schritt 7) auf dem Büro-PC bleiben deshalb **feste Schritte vor dem Tausch**.

**Zielumgebung:** Windows PowerShell 5.1 auf dem Büro-PC, Teil A und Rückweg **mit Administratorrechten**. Claude startet die Aufrufe aus powershell-mcp. Teil A, Teil B und Rückweg laufen **im Hintergrund** (Abschnitte 3, 5, 6), Claude liest die Protokolldatei mit.

**Worum es geht:** PostKauz zeigt jetzt den Text von Mails, deren Tabellenzellen Schriftgröße 0 haben und deren Text darin wieder lesbar groß ist. Bisher kamen sie leer oder lückenhaft an. Die Abnahme zeigt, dass der neue Build im Dauerbetrieb läuft, dass eine bisher leere Beispielmail Text hat und dass die Neuaufbereitung des Bestands fertig wird.

1. **Teil A:** Tausch ohne Migration (Schema bleibt 22), **keine Änderung der Konfiguration**, Beispielmail vor und nach dem Tausch, zwei vollständige Läufe (der erste bereitet den Bestand neu auf), Prüfkette des Audits vor und nach dem Tausch gleich.
2. **Teil B:** ohne Handgriff, zehn Minuten Betrieb ohne neue BUSY-Zeile (B.2).
3. **Rückweg** (nur bei Problemen): nach [betrieb.md](betrieb.md) 1.7k.

Das Skript ändert die Konfiguration nicht, sperrt die Datenbank nie absichtlich, legt keinen Entwurf an und **sendet nichts**.

**Dauer:** Teil A rund 4 Minuten wie bei D22, dazu die Neuaufbereitung im ersten Lauf. Gemessen in der Bau-Sitzung an 60.000 erfundenen Mails mit drei Konten, davon je Konto 3.000 neu aufzubereiten: je Konto 24 bis 32 Sekunden einschließlich Suchindex. Am echten Bestand ist das nicht gemessen; mit 10 Minuten rechnen, mit Sicherung, wartenden Aufgaben oder einem langsamen Mailserver bis 60 Minuten. Die Zeitgrenze je Lauf ist 3.600 Sekunden, mehr als das Hundertfache der Messung. Teil B: 11 Minuten.

## Arbeitsteilung

- **[Claude]** kopiert Programm, `SHA256SUMS` und Skript auf den Büro-PC, macht Parser-Probe und Lesetest, startet das Skript im Hintergrund und liest das Protokoll mit.
- **[Betreiber]** gibt den Tausch frei und startet danach die Claude-App neu (das betrifft alle laufenden Claude-Sitzungen auf dem PC; Zeitpunkt vorher absprechen). Sonst kein Handgriff.

## 1. Was das Skript tut (Unterschiede zu D24)

- **Versionen:** `-ExpectVersion 0.3.0-rc17`, `-OldVersion 0.3.0-rc16`; das alte Programm wird `postkauz-rc16.exe`. Beide sind mit `go1.27.5` gebaut (0.3b, 0.4b, 2.1b).
- **0.18 und 3.3e (neu): Probemail.** `-ProbeMessage <ID>` ist Pflicht in Teil A und im Lesetest: die lokale ID einer Nachricht, die heute leer ist. Das Skript liest sie vor dem Tausch und nach den zwei Läufen und schreibt nur Textlänge, Zahl der Links und `hidden_text_removed` ins Protokoll, nie Text, Betreff, Absender oder die ID. Erwartet: vorher Länge 0, nachher größer als 0, sonst FAIL. War die Länge schon vorher größer als 0, WARN 0.18. **Ein FAIL in 3.3e löst den Rückweg aus**, wie jeder FAIL in Teil A bis 4.1.
- **3.1k (neu):** je Konto `cleaned` (Zahl der neu aufbereiteten Nachrichten) und die Dauer des ersten Laufs. Musste ein Lauf wiederholt werden, zählen beide Versuche zusammen; fehlt die Ausgabe des ersten, steht dort „cleaned: mindestens <Zahl>“.
- **3.3f (neu):** Der zweite Lauf muss `cleaned` 0 melden. Endete die Neuaufbereitung im ersten Lauf vorzeitig (`cleanup_deferred`), WARN; im zweiten oder in beiden Läufen, FAIL. Im zweiten Lauf gilt der letzte Versuch; scheiterte dort ein erster Versuch ohne Ausgabe, WARN.
- **3.3g (neu):** Zahl der Nachrichten, deren Rohmail nicht lesbar war und die deshalb ihren alten Text behalten. Mehr als 0 ist WARN.
- **3.3d:** nennt je Gmail-Konto weiter das Ergebnis der Vorlagen-Abfrage, jetzt neben dem Ergebnis vor dem Tausch. rc16 fragt auf demselben Weg; stand der Fehler schon vorher da, kommt er nicht von rc17.
- **Entfallen:** B.1 (Handgriffe in Gmail) samt `-SelfAccount`, `-Steps` und `-HandMinutes`. **B.2 bleibt** und behält seine Nummer. Teil B hält keine Aufgabe an und braucht keine eigenen Administratorrechte.
- **R.6:** nennt, was unter rc16 bleibt (der bessere Text) und was fehlt (`cleaned` in `sync --json`).
- **Unverändert:** alles andere aus D24, auch 0.0b, 1.3b, 2.10, 2.11, 4.2, die Pflichtangaben `-Exe`, `-DataDir`, `-Config`, `-Tasks` und das Protokoll ohne Namen und Pfade.

## 2. Vorbereitung

1. **[Claude]** Ordner `C:\PostKauz\d25` anlegen, darin `postkauz-windows-amd64.exe` (Build 0.3.0-rc17, nicht umbenennen), `SHA256SUMS` und `abnahme_D25.ps1`.
2. **[Claude] Parser-Probe** (Pflicht); erwartet ist eine **leere** Ausgabe:

   ```powershell
   $e = $null; [void][System.Management.Automation.Language.Parser]::ParseFile('C:\PostKauz\d25\abnahme_D25.ps1', [ref]$null, [ref]$e); $e
   ```

   Steht dort etwas, nicht weitermachen. **Wahrscheinlichster Bedienfehler:** die Datei beim Kopieren umkodiert; neu kopieren, nicht von Hand ändern.
3. **[Claude]** Konten (`postkauz.exe accounts list`) und Aufgaben (je Konto `sync --watch`, dazu `mcp --http`, `audit export`; **ohne** die Sicherungsaufgabe) nennen und zeigen, dazu die Pfade `<Ordner des Programms>`, `<Datenordner>`, `<Datenordner>\config.toml`, `<Sicherungsordner>`.
4. **[Claude]** prüfen, ob gerade eine Sicherung läuft (Teil A erst danach). `-AuditSince` braucht es nicht: Standard ist der Beginn von rc16 im Dauerbetrieb (23.12.2026, 08:31 Uhr), der Wert ist nur für die Zählung in 0.14.
5. **[Claude]** Während Teil A legt keine andere Agenten-Sitzung Entwürfe an oder schließt welche. Passiert es doch, steht es als INFO 3.2b/3.4b da.
6. **[Claude]** eine Nachricht für `-ProbeMessage` festlegen: eine Mail ohne Klartextteil, die `postkauz.exe show <ID>` heute ohne Text zeigt. Die ID gehört nur in den Aufruf, nicht in dieses Repository. Lief rc17 auf diesem Bestand schon einmal (Wiederholung nach einem Rückweg), dieselbe Nachricht wieder nehmen, auch wenn sie jetzt Text zeigt: rc16 lässt die neu aufbereiteten Texte stehen.
7. **[Claude] Lesetest (Pflicht, kurz im Vordergrund, mit Administratorrechten):** derselbe Aufruf wie in Abschnitt 3, aber mit `-OldVersion 0.0.0-probe` und eigener Protokolldatei:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File 'C:\PostKauz\d25\abnahme_D25.ps1' -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe 'C:\PostKauz\d25\postkauz-windows-amd64.exe' -ExpectSha256 '<SHA256 des Builds 0.3.0-rc17>' -ProbeMessage <ID> -Accounts <konto1>,<konto2>,<konto3> -Tasks "<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile 'C:\PostKauz\d25\D25_lesetest.txt'
   ```

   Erwartet: **genau zwei FAIL** (0.4: altes Programm meldet nicht `0.0.0-probe`; E.2: Teil 3 lief nicht), die Zeilen `Abbruch: Voraussetzungen fehlen; nichts geaendert` und `Ergebnis: nichts geaendert (…)`, als vorletzte Zeile `Stand: <Programm> meldet 0.3.0-rc16; postkauz-rc16.exe: fehlt`, als letzte `D25: <n> OK, 2 FAIL, <w> WARN, <s> SKIP`. Darunter **OK 0.0b** (Administratorrechte), OK 0.3b (`go1.27.5`) und OK 0.18 (Probemail ist leer; nach einem Rückweg WARN). Der Lesetest ändert nichts außer den üblichen Einträgen in Audit und Log. WARN in 0.6b, 0.6d, 0.8, 0.9, 0.10, 0.12 oder 0.14 sind erlaubt; bei WARN 0.18 eine andere Nachricht wählen, Claude nennt sie; nach einem Rückweg von rc17 ist WARN 0.18 dagegen erwartet, dann bleibt es bei derselben Nachricht. Kein echter Pfad und kein Kontoname im Protokoll. Jeder weitere FAIL: nicht tauschen, melden.
   **Wahrscheinlichste Bedienfehler:** ohne Administratorrechte gestartet (FAIL 0.0b), `-Tasks` ohne Anführungszeichen um die Liste (FAIL 0.6) oder `-ProbeMessage` vergessen (FAIL 0.18).
8. **[Claude]** `-BackupTo` vorschlagen (Ordner auf einem verschlüsselten Datenträger, [betrieb.md](betrieb.md) 2.2). Default: mit Sicherung, einverstanden?

## 3. Lauf Teil A

**Mit Administratorrechten.** Ohne sie lassen sich die Aufgaben nicht abschalten; das Skript bricht dann mit FAIL 0.0b ab, **bevor** es etwas anhält, und es ist nichts verändert. Prüfen, ob die aufrufende PowerShell erhöht ist:

```powershell
([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
```

`True`: der Aufruf unten erbt die Rechte. `False`: in powershell-mcp erhöht starten oder an `Start-Process` noch `-Verb RunAs` anhängen (Windows fragt dann nach, je nach Einstellung).

**Im Hintergrund starten** und das Protokoll mitlesen, bis die Schlusszeile `D25: …` dasteht. Derselbe Benutzer wie der Dauerbetrieb. Jeder Pfadwert steht als `'"…"'` da, weil `Start-Process` in PowerShell 5.1 keine Anführungszeichen setzt:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d25\abnahme_D25.ps1"','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d25\postkauz-windows-amd64.exe"','-ExpectSha256','<SHA256 des Builds 0.3.0-rc17>','-ProbeMessage','<ID>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp','-BackupTo','"<Sicherungsordner>"'
```

```powershell
Get-Content '<Ordner des Programms>\D25_windows.txt' -Tail 40
```

(wiederholt aufrufen). Bestanden ist Teil A nur mit den letzten Zeilen `Stand: <Programm> meldet 0.3.0-rc17; postkauz-rc16.exe: 0.3.0-rc16` und `D25: <n> OK, 0 FAIL, <w> WARN, <s> SKIP`. Jedes WARN nennt Claude im Bericht.

Danach gleich **Teil B** (Abschnitt 5), dann die **Claude-App neu starten** (Rechtsklick auf das Claude-Symbol unten rechts → „Beenden“, dann wieder öffnen). Bis dahin nutzt ihr MCP noch rc16; es liest dieselbe Datenbank und zeigt den neuen Text schon.

### Harter Abbruch

Fenster oder Werkzeug beendet, PC neu gestartet, Skript ohne Schlusszeile: erst `postkauz.exe version` ansehen.

- **Teil A, meldet es rc16:** nichts getauscht. Die Aufgaben von Hand einschalten (Aufgabenplanung → Aufgabe → Rechtsklick → „Aktivieren“, dann „Ausführen“; für „audit export“ nur „Aktivieren“). **Vor „Ausführen“** die Prozessliste ansehen (betrieb.md 1.4), nicht die Spalte „Status“: Läuft noch ein alter `sync --watch`, nur „Aktivieren“ und weiter nach Abschnitt 8.
- **Teil A, steht im Protokoll die Zeile von 4.1 „je Konto laeuft ein sync --watch …“ auf OK und keine Zeile 4.1 auf FAIL:** kein Rückweg; der Dauerbetrieb läuft mit rc17, es fehlen nur 4.2 und 3.1i.
- **Teil A, meldet es rc17 (ohne diese Zeile) oder fehlt `postkauz.exe`:** den Rückweg nach Abschnitt 6 laufen lassen. Soll rc17 bleiben (Teil 3 war schon durch), stattdessen die Aufgaben von Hand einschalten; Default: Rückweg, der Betreiber entscheidet.
- **Teil B:** nichts zu tun, es ändert nichts; einfach wiederholen.
- **Rückweg:** meldet es rc16, Aufgaben von Hand ein; meldet es rc17, den Rückweg erneut starten; fehlt `postkauz.exe`, `postkauz-rc16.exe` nach `postkauz.exe` kopieren, `doctor` ansehen, dann Aufgaben ein.

## 4. Erwartet (Teil A)

| Nr | erwartet |
|---|---|
| 0.0b | Pflicht: OK Administratorrechte; sonst FAIL und nichts geändert |
| 0.1–0.14 | wie D24 (OK, INFO oder erlaubtes WARN) |
| 0.3b | OK neues Programm mit `go1.27.5` gebaut |
| 0.4b | INFO Go-Version des alten Programms (`go1.27.5`) |
| 0.18 | **neu:** OK die Probemail ist mit rc16 leer; WARN, wenn sie schon Text hat (nach einem Rückweg von rc17 erwartet, Abschnitt 8) |
| 0.16, 0.17 | INFO `duplicate_groups` vor dem Tausch; INFO Zeitzone der Ausgaben |
| 1.0–1.5 | wie D24; 1.3b OK `audit verify` vor dem Tausch |
| 2.1–2.9 | wie D24 (rc17 läuft, `postkauz-rc16.exe` daneben, Schema 22, keine neue Warnung); dazu die Zeile `Tausch des Programms: …` |
| 2.1b | OK das getauschte Programm meldet `go1.27.5` |
| 2.10, 2.10b | OK beide Wartezeiten (ohne `[database]` in der Konfiguration `5s` und `60s`); INFO Zahl der BUSY-Zeilen der letzten 7 Tage (auch von rc16, kein Fehler) |
| 2.11 | OK `audit verify` wie in 1.3b |
| 3.1–3.8 | wie D24 (zwei Läufe je Konto, Exit 0, Entwürfe mit Grund aus dem Audit) |
| 3.1k | **neu:** INFO je Konto `cleaned` und Dauer. Größenordnung im vermessenen Bestand: zusammen rund 9.000 Nachrichten |
| 3.3d | je Gmail-Konto OK „Vorlagen am Server abgefragt“, daneben das Ergebnis vor dem Tausch. WARN mit Grund, wenn die Abfrage scheiterte |
| 3.3e | **neu:** OK die Probemail zeigt Text (Länge größer als 0). FAIL: rc16 kommt zurück |
| 3.3f | **neu:** je Konto OK „der zweite Lauf meldet cleaned 0“. WARN: im ersten Lauf vorzeitig beendet; oder im zweiten Lauf scheiterte der erste Versuch ohne Ausgabe (kurzer Verbindungsabbruch) und die Wiederholung meldet 0. FAIL: im zweiten Lauf vorzeitig beendet, ein Versuch bereitete dort noch etwas auf, obwohl der erste Lauf fertig war, oder auch der letzte Versuch nennt `cleaned` nicht |
| 3.3g | **neu:** INFO 0 übersprungene Nachrichten; WARN mit Zahl, wenn Rohmails nicht lesbar waren |
| 4.1 bzw. E.1 | Aufgaben wieder an |
| 4.2 | OK Log-Zeilen mit `cmd`, bekannte Zeilen mit `account`. Ein FAIL hier tauscht **nicht** zurück; der Dauerbetrieb läuft, der Betreiber entscheidet |
| 4.2a | INFO nur, wenn die Prozessliste zwischendurch nicht lesbar war und die Wiederholung half |
| 4.2b | INFO; WARN mit Zahl, wenn ein Konto in 10 Minuten keine Zeile `full UID check of all mailboxes` schrieb |
| 4.2c | INFO Zeilen ohne `pid` (erwartet 0) und Zeilen anderer Prozesse (der stdio-MCP der Claude-App läuft bis zum Neustart mit rc16 weiter) |
| 3.1i, 3.1j | wie D24 (nur INFO oder WARN) |
| E.0–E.2 | nur nach einem FAIL: rc16 kommt zurück, wie D24 |

## 5. Teil B (ohne Handgriff, gleich nach Teil A)

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d25\abnahme_D25.ps1"','-TeilB','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-Accounts','<konto1>,<konto2>,<konto3>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"'
```

Mitlesen: `Get-Content '<Ordner des Programms>\D25_teilB.txt' -Tail 40`. Administratorrechte braucht Teil B nur, wenn die Aufgaben selbst erhöht laufen (sonst sieht es deren Befehlszeilen nicht, FAIL BV.3).

| Nr | erwartet |
|---|---|
| BV.1–BV.3 | OK: Programm meldet rc17 und `go1.27.5`, `-Accounts` vollständig, je Konto läuft ein `sync --watch` |
| BV.5 | INFO, oder WARN, solange die Claude-App nicht neu gestartet ist (verglichen wird mit dem Zeitpunkt des Tauschs) |
| B.2 | OK „keine neue BUSY-Zeile“; sonst WARN mit Zahl, `pid` und Konto. **Kein FAIL:** ein Stau des Datenträgers kann von außen kommen. Claude sucht dann im Log nach `slow write transaction` im selben Zeitraum und nennt Funktion und Dauer |

B.2 fordert am Anfang für alle Konten zugleich einen vollständigen Lauf an (`sync request`), damit auch bei einem späteren Start Betrieb herrscht. Teil B lässt sich jederzeit wiederholen.

## 6. Rückweg (nur bei Problemen)

Die Konfiguration bleibt, wie sie ist, auch `[database]` und `[output]`. Mit Administratorrechten im Hintergrund:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d25\abnahme_D25.ps1"','-Rueckweg','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d25\postkauz-windows-amd64.exe"','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp'
```

Nach [betrieb.md](betrieb.md) 1.7k: 0.0b Administratorrechte, R.0 bis R.0p Voraussetzungen, R.1 Aufgaben anhalten, R.2 keine Aktion `draft_update`/`draft_discard` offen (sonst bis zu drei Läufe mit rc17), R.3 rc16 an seinen Platz, R.4 `doctor`, R.5 ein Lauf, R.7 Aufgaben an. An der Datenbank ist nichts zurückzubauen. Neu aufbereitete Mails behalten unter rc16 ihren besseren Text. Mails, die rc16 danach spiegelt, können wieder leer ankommen; rc17 bereitet sie beim nächsten Tausch nach.

**Von Hand (ohne Skript):** Aufgaben anhalten, mit rc17 offene Aktionen prüfen ([betrieb.md](betrieb.md) 1.7c), `postkauz-rc16.exe` an die Stelle von `postkauz.exe`, `postkauz.exe doctor`, Aufgaben starten, Claude-App neu starten.

**Von Hand, wenn rc17 selbst defekt ist** (`sync` oder `action list` scheitert mit rc17): Dann bleiben der Selbstrückweg an E.0d und `-Rueckweg` an R.2 stehen, weil beide offene Aktionen mit rc17 prüfen und ausführen. In dieser Reihenfolge, mit Administratorrechten:

1. Alle Aufgaben aus `-Tasks` beenden und deaktivieren (Aufgabenplanung → Aufgabe → Rechtsklick → „Beenden“, dann „Deaktivieren“), auch wenn das Skript sie schon ausgeschaltet hat. In der Prozessliste ([betrieb.md](betrieb.md) 1.4) darf danach kein `postkauz` mit `sync`, `--http` oder `audit` mehr laufen.
2. Programme tauschen; das defekte bleibt für die Fehlersuche liegen:

   ```powershell
   Rename-Item '<Ordner des Programms>\postkauz.exe' 'postkauz-rc17-defekt.exe'
   Copy-Item '<Ordner des Programms>\postkauz-rc16.exe' '<Ordner des Programms>\postkauz.exe'
   & '<Ordner des Programms>\postkauz.exe' version
   ```

   Erwartet: `postkauz 0.3.0-rc16 (go1.27.5 windows/amd64)`.
3. Offene Aktionen mit rc16 ansehen:

   ```powershell
   & '<Ordner des Programms>\postkauz.exe' action list --state queued,running,requested --json --data-dir '<Datenordner>' --config '<Datenordner>\config.toml'
   ```

   rc16 kennt die Herkünfte `draft_update` und `draft_discard` (seit rc9) und führt solche Aktionen beim nächsten Lauf mit denselben Grenzen aus. Claude nennt die Zahl im Bericht; sie hält den Rückweg nicht auf.
4. `& '<Ordner des Programms>\postkauz.exe' doctor --data-dir '<Datenordner>' --config '<Datenordner>\config.toml'`: Datenbank `ok`, Schema 22. Sonst hier anhalten und melden.
5. Aufgaben „Aktivieren“, dann „Ausführen“ (für „audit export“ nur „Aktivieren“), danach die Claude-App neu starten.

## 7. Aufräumen

Nichts: Das Skript legt außer dem Protokoll keine Dateien an; `postkauz-rc16.exe` bleibt als Rückweg liegen.

## 8. Wenn etwas FAIL ist

- **Vor dem Tausch** (Teil 0, Teil 1): nichts getauscht; Claude meldet die Zeile. Bei 0.3b (falsche Go-Version): der Build ist falsch, neu bauen. Bei 0.6d/1.1 (Aufgabe außerhalb von `-Tasks` läuft): Default: die Aufgabe in `-Tasks` aufnehmen, einverstanden? Bei 1.3b (`audit verify` nicht `ok`): nicht tauschen, die Ursache zuerst klären.
- **Nach dem Tausch bis 4.1:** das Skript legt rc16 selbst zurück (E.0d, E.0, E.0c).
- **4.2:** kein Rückweg von selbst; der Dauerbetrieb läuft mit rc17. Default: rc17 behalten und den Fund melden, einverstanden?
- **3.3e FAIL** (Probemail bleibt leer): rc16 kommt zurück. Claude prüft, ob die Mail aus einem anderen Grund leer ist (`display:none` in einer Stilregel, Farbe wie Hintergrund, nur Bilder); dann war die Probe falsch gewählt und nicht das Programm falsch. Default: mit einer anderen Nachricht wiederholen, einverstanden?
- **3.3f WARN** nach einem gescheiterten ersten Versuch: kein Rückweg; die Verbindung war kurz weg, die Wiederholung war in Ordnung.
- **Wiederholung nach einem Rückweg:** WARN 0.18 ist dann erwartet, weil rc16 die neu aufbereiteten Texte stehen lässt. Dieselbe Nachricht nehmen, nicht eine andere. 3.3e zeigt in diesem Lauf nur noch, dass Text da ist, nicht mehr den Unterschied zwischen rc16 und rc17; `cleaned` in 3.1k ist kleiner oder 0.
- **3.3f FAIL:** rc16 kommt zurück. Claude liest im Log die Zeilen `attachment not stored; cleanup of this message repeated in the next run`: Meist hält ein anderer Prozess die Sperre der Anhänge oder der Datenträger ist voll. Default: Ursache beheben, dann wiederholen, einverstanden?
- **Aufgaben bleiben aus** (Zeile `AUFGABEN AUS: …`): nicht von Hand einschalten; Claude meldet den Stand, der Betreiber entscheidet zwischen rc17 behalten und Rückweg. **Ausnahme K5** (FAIL „alle Aufgaben wieder gestartet (K5)“): Es ist nichts getauscht. Claude sieht die genannten PIDs an (`Get-CimInstance Win32_Process`, `ParentProcessId` und Befehlszeile). Gehört der Prozess zu einer Aufgabe aus `-Tasks`, beendet Claude ihn mit `Stop-Process -Id <PID>` (Hilfsskript zuerst, dann `postkauz`) und startet die Aufgaben; gehört er zu einer anderen Aufgabe oder ist er nicht zuzuordnen, nicht beenden, melden. War es ein Rückweg, hat er nicht stattgefunden.

## 9. Was nur auf dem Büro-PC prüfbar ist

- Parser-Probe unter 5.1, Aufgabenplanung, Prozessliste, Rechteprüfung, `Start-Process`.
- Wie lange die Neuaufbereitung am echten Bestand dauert (3.1k) und ob dort jede Rohmail lesbar ist (3.3g).
- Ob die gewählte Probemail wirklich an der Schriftgröße 0 scheiterte (0.18, 3.3e).
