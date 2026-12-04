# Abnahme D20: Umstellung auf 0.3.0-rc12 (A14 „Alltag 7: gesendet nie vor dem Entwurf, Vorlagedatum dicht, Dublette nach Stern“)

Stand: 04.12.2026 (Auftrag [A14](../auftraege/A14_alltag7.md), Teil 5). Skript: [abnahme_D20.ps1](abnahme_D20.ps1) (Tausch, zwei Läufe und Rückweg nach dem Muster von [D19](abnahme_D19.md); die Funde S1 bis S4 aus der Gegenprüfung von A13 sind behoben, Abschnitt 9; Teil B neu). D19 bleibt als Protokoll unverändert. Programm: Build **0.3.0-rc12**, `postkauz-windows-amd64.exe`.

**SHA256 (postkauz-windows-amd64.exe):** `<SHA256 aus CHANGELOG, Abschnitt 0.3.0-rc12>` (Platzhalter; der Wert steht nach dem Build im CHANGELOG und in `SHA256SUMS` neben dem Programm, für `-ExpectSha256`). Claude nimmt den Wert aus dem CHANGELOG, nie aus dem Gedächtnis.

> **Hinweis:** Das Skript ist auf dem Entwicklungsrechner (Container) **nicht** mit PowerShell gelaufen (kein `pwsh`). Geprüft sind dort nur mit einem Prüfskript: reines ASCII, UTF-8 mit BOM, CRLF in jeder Zeile, ausgeglichene Klammern außerhalb von Zeichenketten und Kommentaren, jede aufgerufene Funktion ist definiert oder ein Cmdlet, keine Syntax nur für PowerShell 7 (`??`, `?.`, `&&`, `||`, Ternär, `-Parallel`). Die **Parser-Probe** (Abschnitt 2, Schritt 2) und der **Lesetest** (Abschnitt 2, Schritt 6) auf dem Büro-PC sind deshalb **feste Schritte vor dem Tausch**.

**Zielumgebung:** Windows PowerShell 5.1 auf dem Büro-PC (wie D19). Claude startet die Aufrufe aus powershell-mcp: Das Werkzeug liefert Ausgaben erst am Ende eines Aufrufs, hat eine Zeitgrenze und läuft erhöht. Deshalb laufen Teil A, Teil B und der Rückweg **im Hintergrund** (Abschnitte 3, 5, 6), und Claude liest die Protokolldatei mit. Nur Parser-Probe und Lesetest laufen kurz im Vordergrund (der Lesetest endet nach Teil 0). Die Handgriffe im Webmail in Teil B macht der Mensch (Senden **immer** der Mensch) oder, wo nichts gesendet wird, ein Agent im Browser.

**Worum es geht:** Der Dauerbetrieb läuft mit 0.3.0-rc11 (seit D19). D20 stellt ihn auf 0.3.0-rc12 um und prüft A14 am echten Postfach:

1. **Teil A:** Tausch ohne Migration (Schema bleibt 22), **keine Änderung der Konfiguration**, zwei vollständige Läufe. Neu gezählt: `duplicate_groups` je Konto nach dem Tausch und nach dem zweiten Lauf, die Zeile `[output] time_zone`, und aus dem Bestand die Entwürfe `sent_by_human`, deren zugeordnete Nachricht vor `created_at` minus 2 Minuten liegt (Befund B1 im Bestand), getrennt nach `sent_detected_by`.
2. **Teil B:** B.1 „gesendet nie vor dem Entwurf“ und „Vorlagedatum dicht“ mit **einem** Handgriff „Senden“ (der Mensch sendet eine Mail an sich selbst), B.2 Entwurf im Webmail löschen (`copy_trashed`), B.3 Stern weg und wieder (keine Doppelzeile), B.4 entfällt (SKIP, A14 Teil 4 nicht gebaut). Entwürfe nur an die eigene Adresse, **PostKauz und der Agent senden nichts**.
3. **Rückweg** (nur bei Problemen): nach [betrieb.md](betrieb.md) 1.7f.

### Ankündigung: Was der erste Lauf mit rc12 tut

- **Gesendet nie vor dem Entwurf (Teil 1 (a)).** Eine gesendete Nachricht, deren Serverzeit mehr als 2 Minuten vor `created_at` des Entwurfs liegt, schließt ihn nicht mehr. Alte Fälle (B1 im Bestand) ändert rc12 nicht; 3.1i zählt sie nur.
- **Vorlagedatum dicht (Teil 1 (b)).** Bei einem gehaltenen Entwurf zählt erst eine Nachricht nach dem Ende des Haltens; rc12 vermerkt das Ende (`draft_hold_ended/<id>`).
- **Hinweis `similar_sent` (Teil 1 (e)).** Beim Anlegen oder Ändern eines Entwurfs, wenn in den letzten 24 Stunden eine fast gleiche Mail gesendet wurde: `similar_sent: a message with the same recipients, subject and text was sent at <RFC3339 UTC> (message <id>); check before this draft is sent`. Nur ein Hinweis.
- **`sent_detected_by`** in `drafts.get` (`draft show --json`, `mail_get_draft`): `message_id`, `fallback`, `thread`, `subject`, `scheduled` oder `mark_sent`. Nicht in der Liste.
- **Kopie im Papierkorb (Teil 2 (b)).** Löscht der Mensch einen abgelegten Entwurf im Mailprogramm und liegt die Kopie im Papierkorb, schließt rc12 ihn im **zweiten** vollständigen Lauf danach als `abandoned` mit `closed_reason: copy_trashed` und `closed_note` „the copy in the Drafts folder was moved to the trash in the mail client; no sent message was detected“ (Audit `drafts.copy_gone_detected`, Grund `copy_trashed`; im JSON von `sync` `draft_check.copy_trashed`).
- **Keine Doppelzeile nach „Stern weg und neu“ (Teil 3).** `doctor --json` nennt je Konto `duplicate_groups`; vorhandene Doppelzeilen führt rc12 nicht zusammen (2.8 und 3.3c nennen die Zahl, **kein Fehler**).
- **Nicht gebaut:** A14 Teil 4 (`[output] time_zone`). rc12 kennt den Schlüssel **nicht** und startet mit ihm nicht; steht er in der Konfiguration, ist 0.15 FAIL (vor dem Tausch, nichts geändert).

**Dauer:** Teil A etwa 25 bis 50 Minuten (zwei Läufe, das Audit seit `-AuditSince`, 75 Sekunden Wartezeit in 1.1b, 3.1i liest je Konto bis zu 500 Entwürfe und ihre Nachrichten einzeln: einige Minuten, während die Aufgaben aus sind; mit `-BackupTo` länger; eine laufende Sicherung kann bis zu 30 Minuten dazukommen). Teil B etwa 60 bis 100 Minuten, davon drei Handgriffe mit je bis zu 20 Minuten Frist (B.1: 8 Minuten).

## Arbeitsteilung

- **[Claude]** kopiert Programm, `SHA256SUMS` und Skript auf den Büro-PC, macht Parser-Probe und Lesetest, startet das Skript im Hintergrund und liest das Protokoll mit. Bei jeder Zeile „JETZT …“ sagt Claude, was im Webmail zu tun ist; in B.3 legt Claude nach dem Handgriff die Bestätigungsdatei an (Abschnitt 5).
- **[Betreiber]** gibt den Tausch frei, wählt für B.3 eine Mail (`-StarMessage`), startet nach Teil A die Claude-App neu und **sendet** in B.1 die Probe-Mail.
- **[Agent im Browser oder Mensch]** macht in B.2 und B.3 die Handgriffe im Webmail (nichts senden).

## 1. Was das Skript tut und was nicht (Unterschiede zu D19)

- **Versionen:** `-ExpectVersion 0.3.0-rc12`, `-OldVersion 0.3.0-rc11`; das alte Programm wird `postkauz-rc11.exe`.
- **Keine Änderung der Konfiguration und keine temporäre Konfiguration:** B.4 entfällt (A14 Teil 4 nicht gebaut), B.6 aus D19 gibt es nicht mehr. Die Hilfe für S2 (`Remove-CheckedFile`) räumt in D20 nur die Bestätigungsdatei von B.3 weg.
- **Entfallen aus D19:** B.2 (Ablehnungsprobe), B.3 (Fotos), B.4 (Verlauf im Papierkorb), B.5, B.6 und die Parameter `-PhotoMessage`, `-LogoMessage`, `-BigMB`. Neu: `-StarMessage <ID>`.
- **Teil B hält keine Aufgabe an.** BV.9 prüft trotzdem, dass `-Tasks` die Aufgabe des eigenen Kontos nennt (B.1 bis B.3 brauchen deren Läufe).
- **Neu in Teil A (INFO, wenn nicht anders gesagt):**
  - **0.6d** Aufgaben **außerhalb** von `-Tasks`, die postkauz betreiben (Aktion oder Skript nennt `postkauz` oder `run-sync-watch`, ohne Sicherungsaufgabe): Zahl und Zustand, **nie der Name** („Aufgabe ausserhalb von -Tasks Nr. <n>“). Läuft eine: **FAIL** (S3), nichts geändert.
  - **0.15** die Zeile `[output] time_zone`: „nicht gesetzt“ (INFO) oder **FAIL**, wenn gesetzt (rc12 startet damit nicht).
  - **0.16** `duplicate_groups` vor dem Tausch: „nicht verfügbar“ (rc11 kennt das Feld nicht).
  - **2.8** `duplicate_groups` je Konto nach dem Tausch, vor dem ersten Lauf (WARN, wenn rc12 das Feld nicht nennt).
  - **3.1i** aus dem Bestand (je Konto höchstens die letzten 500 Entwürfe `sent_by_human`): Zahl der Entwürfe, deren zugeordnete Nachricht (Serverzeit `internal_date`, sonst `date`) vor `created_at` minus 2 Minuten liegt, getrennt nach `sent_detected_by` (ohne Feld: „(nicht genannt)“). Nach dem ersten Lauf, weil erst rc12 `sent_detected_by` nennt. WARN, wenn ein Konto nicht lesbar ist.
  - **3.3c** `duplicate_groups` nach dem zweiten Lauf, Vergleich mit 2.8.
  - **3.4c** nennt zusätzlich `copy_trashed`.
- **S1 bis S4 behoben** (Abschnitt 9): jede Prüfung auf einem eigenen `sync` (3.1, 3.3, R.5, R.2/E.0d) verlangt Exit 0 **und** das erwartete Ereignis dieses Laufs; Löschen mit Nachprüfung; keine Prozesse fremder Aufgaben beenden; Pfade im Protokoll nur als Platzhalter.
- **Pfade im Protokoll (S4):** nur `<Programm>`, `<Ordner des Programms>`, `<Datenordner>`, `<Konfiguration>`, `<neues Programm>`, `<Ablage>`, `<Sicherungsordner>`, `<Datei mit dem Agentenschluessel>`, `<Protokoll>`, `<Ordner des Protokolls>`; jeder andere absolute Pfad als `<Pfad>`. Die Kopfzeile nennt die Platzhalter statt der Pfade.
- **Unverändert aus D19:** `-Exe`, `-DataDir`, `-Config` Pflicht ohne Standard, `-Tasks` Pflicht (ohne Sicherungsaufgabe), PATH der geplanten Aufgaben, laufende Sicherung abwarten (K-d, 1.0/R.0m), Anhalten mit 75 s Wartezeit (1.1b), Umbenennen statt Überschreiben mit `-KeepStdioMcp`, Sicherung mit `-BackupTo`, Strg+C im Abschluss aus, Zeile `AUFGABEN AUS` (W1/N5), W2, W3, E.0d/R.2 mit höchstens drei Durchgängen, Protokoll ohne Namen (Konten als „Konto <n>“, Aufgaben als „Aufgabe <n>“).

## 2. Vorbereitung

1. **[Claude]** Ordner `C:\PostKauz\d20` anlegen, darin `postkauz-windows-amd64.exe` (Build 0.3.0-rc12, nicht umbenennen), `SHA256SUMS` und `abnahme_D20.ps1`.
2. **[Claude] Parser-Probe** (fester Schritt, Pflicht); erwartet ist eine **leere** Ausgabe:

   ```powershell
   $e = $null; [void][System.Management.Automation.Language.Parser]::ParseFile('C:\PostKauz\d20\abnahme_D20.ps1', [ref]$null, [ref]$e); $e
   ```

   Steht dort etwas, nicht weitermachen; Claude meldet Zeile und Meldung. **Wahrscheinlichster Bedienfehler:** die Datei beim Kopieren umkodiert (dann Meldungen schon in den ersten Zeilen); neu kopieren, nicht von Hand ändern.
3. **[Claude]** Konten und Aufgaben wie in D19 nennen lassen und zeigen: die Konten aus `postkauz.exe accounts list`, die Aufgaben aus der Aufgabenplanung (je Konto `sync --watch`, `mcp --http`, `audit export`; **ohne** die Sicherungsaufgabe). Dazu die Pfade `<Ordner des Programms>`, `<Datenordner>`, `<Datenordner>\config.toml`, `<Sicherungsordner>` (Platzhalter; ein falscher Pfad fällt in 0.0a auf, dann ändert das Skript nichts).
4. **[Claude]** prüfen, ob gerade eine Sicherung läuft (`Get-CimInstance Win32_Process -Filter "Name LIKE 'postkauz%'" | Select-Object ProcessId, CommandLine`, Zeile mit `backup`). Läuft eine, Teil A erst danach starten. Ebenso nachsehen, ob in `<Datenordner>\config.toml` eine Zeile `time_zone` unter `[output]` steht (sollte nicht; sonst FAIL 0.15).
5. **[Claude], optional:** `-ExtractMessages <id>,<id>` wie in D19.
6. **[Claude] Lesetest (fester Schritt vor dem Tausch, kurz im Vordergrund):** derselbe Aufruf wie in Abschnitt 3, aber mit `-OldVersion 0.0.0-probe` und eigener Protokolldatei:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\PostKauz\d20\abnahme_D20.ps1 -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe C:\PostKauz\d20\postkauz-windows-amd64.exe -ExpectSha256 '<SHA256 aus CHANGELOG, Abschnitt 0.3.0-rc12>' -Accounts <konto1>,<konto2>,<konto3> -Tasks "<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile C:\PostKauz\d20\D20_lesetest.txt
   ```

   Erwartet in `C:\PostKauz\d20\D20_lesetest.txt`: **genau zwei FAIL** (0.4: altes Programm meldet nicht `0.0.0-probe`; E.2: Teil 3 lief nicht), die Zeilen `Abbruch: Voraussetzungen fehlen; nichts geaendert` und `Ergebnis: nichts geaendert (…)`, zuletzt `Stand: <Programm> meldet 0.3.0-rc11; postkauz-rc11.exe: fehlt`. Die Kopfzeile lautet `Programm: <Programm>; Daten: <Datenordner>; Konfiguration: <Konfiguration> (…)`; **kein** echter Pfad im Protokoll (S4; Claude sieht nach). Alle übrigen Zeilen OK, INFO oder WARN, darunter INFO 0.6d (Aufgaben außerhalb von `-Tasks`, davon laufend: 0), INFO 0.15 „nicht gesetzt“ und INFO 0.16 „nicht verfuegbar“. **WARN in 0.6b, 0.6d, 0.8, 0.9, 0.10, 0.12 oder 0.14 sind erlaubt**; Claude nennt sie. Ein weiterer FAIL (etwa 0.0a Pfad, 0.2b Prüfsumme, 0.5 Konten, 0.6 Aufgabe fehlt, 0.6b Sicherungsaufgabe, 0.6d eine Aufgabe außerhalb von `-Tasks` läuft, 0.15 `time_zone` gesetzt): nicht tauschen, Claude meldet ihn. Danach `postkauz.exe version` ansehen: weiter rc11, die Aufgaben laufen unverändert. **Wahrscheinlichster Bedienfehler:** `-Tasks` ohne Anführungszeichen um die Liste (Namen mit Leerzeichen); dann FAIL 0.6, oder eine Aufgabe fehlt in `-Tasks` und läuft gerade (FAIL 0.6d).
7. **[Claude]** `-BackupTo` vorschlagen (empfohlen, ein Ordner auf einem verschlüsselten Datenträger wie in [betrieb.md](betrieb.md) 2.2). Default: mit Sicherung, einverstanden?

## 3. Lauf Teil A

**Im Hintergrund starten**, danach das Protokoll mitlesen, bis die Schlusszeile `D20: …` dasteht. Derselbe Benutzer wie der Dauerbetrieb; erhöht nur, wenn die Aufgaben „Mit höchsten Privilegien ausführen“ haben (0.0 nennt es):

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','C:\PostKauz\d20\abnahme_D20.ps1','-Exe','<Ordner des Programms>\postkauz.exe','-DataDir','<Datenordner>','-Config','<Datenordner>\config.toml','-NewExe','C:\PostKauz\d20\postkauz-windows-amd64.exe','-ExpectSha256','<SHA256 aus CHANGELOG, Abschnitt 0.3.0-rc12>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp','-BackupTo','<Sicherungsordner>'
```

Ohne Sicherung `'-BackupTo','<Sicherungsordner>'` weglassen (dann INFO 1.4). Mit Schritt 5 aus Abschnitt 2 zusätzlich `'-ExtractMessages','<id>,<id>'`. Anderer Beginn der Zählung im Audit: `'-AuditSince','<JJJJ-MM-TT>'` (Standard 2026-12-01, Beginn von rc11).

```powershell
Get-Content '<Ordner des Programms>\D20_windows.txt' -Wait
```

(In powershell-mcp, das erst am Ende eines Aufrufs ausgibt: statt `-Wait` wiederholt `Get-Content '<Ordner des Programms>\D20_windows.txt' -Tail 40` aufrufen, bis die Schlusszeile dasteht.) Bestanden ist Teil A nur mit der Schlusszeile `D20: <n> OK, 0 FAIL, <w> WARN, <s> SKIP`. Jedes WARN nennt Claude im Bericht. Danach die Claude-App neu starten (Rechtsklick auf das Claude-Symbol unten rechts → „Beenden“, dann wieder öffnen; der stdio-MCP läuft sonst mit `postkauz-rc11.exe` weiter).

### Harter Abbruch

Fenster oder Werkzeug beendet, PC neu gestartet, Skript ohne Schlusszeile: erst `postkauz.exe version` ansehen.

- **Teil A, meldet es rc11:** nichts getauscht. D20 ändert die Konfiguration nicht, es ist nichts zurückzunehmen. Die Aufgaben von Hand einschalten (Aufgabenplanung → Aufgabe → Rechtsklick → „Aktivieren“, dann „Ausführen“; für „audit export“ nur „Aktivieren“).
- **Teil A, meldet es rc12 oder fehlt `postkauz.exe`:** den Rückweg nach Abschnitt 6 laufen lassen (er prüft offene Aktionen mit rc12 und legt `postkauz-rc11.exe` zurück). Soll rc12 bleiben (Teil 3 war schon durch), stattdessen die Aufgaben von Hand einschalten; Default: Rückweg, der Betreiber entscheidet.
- **Teil B:** Teil B hält keine Aufgabe an; es bleibt nur Aufräumen nach Abschnitt 7 (die Probe-Entwürfe nennt `postkauz.exe draft list`, Betreff „D20 Probe …“ nur am Bildschirm). Liegt im Ordner der Protokolldatei noch `D20_B3_erledigt.txt`, löschen. Hatte B.3 den Stern schon gesetzt, im Webmail an der Mail aus `-StarMessage` den Stern entfernen.
- **Rückweg:** wie Teil A: meldet es rc11, Aufgaben von Hand ein; meldet es rc12, den Rückweg erneut starten; fehlt `postkauz.exe`, `postkauz-rc11.exe` nach `postkauz.exe` kopieren, `postkauz.exe doctor --data-dir <Datenordner> --config <Datenordner>\config.toml`, dann Aufgaben ein.

## 4. Erwartet (Teil A)

| Nr | erwartet |
|---|---|
| 0.0–0.9 | wie D19 (OK, INFO oder erlaubtes WARN) |
| 0.6d | **neu (S3):** INFO Aufgaben außerhalb von `-Tasks`, die postkauz betreiben (Nummer und Zustand, nie der Name), davon laufend 0; **FAIL**, wenn eine läuft (nichts geändert) |
| 0.10–0.14 | wie D19 (0.13 mit rc11: gehaltene Entwürfe, zurückgeholte Kopien; 0.14 Audit seit `-AuditSince`) |
| 0.15 | **neu:** INFO `[output] time_zone` „nicht gesetzt“; **FAIL**, wenn gesetzt (rc12 kennt den Schlüssel nicht, A14 Teil 4 nicht gebaut) |
| 0.16 | **neu:** INFO `duplicate_groups` vor dem Tausch „nicht verfuegbar“ (rc11 kennt das Feld nicht) |
| 1.0–1.5 | wie D19; ein FAIL in 1.1 nennt auch eine laufende Aufgabe außerhalb von `-Tasks` (S3: dann beendet das Skript **nichts**) |
| 2.1–2.7 | wie D19 (rc12 läuft, `postkauz-rc11.exe` daneben, Schema 22, keine neue Warnung, `attach_guard`, pdftotext, Zähler) |
| 2.8 | **neu:** INFO `duplicate_groups` je Konto nach dem Tausch (vorhandene Doppelzeilen, kein Fehler); WARN, wenn das Feld fehlt |
| 3.1, 3.3 | `sync -a <Konto> --json` je Konto: OK nur mit **Exit 0 und dem erwarteten Ereignis dieses Laufs** (JSON nennt das Konto, mindestens einen Ordner, `errors` 0; S1); scheitert der erste Versuch und die sofortige Wiederholung gelingt: WARN |
| 3.1b–3.1h | INFO wie D19 |
| 3.1i | **neu:** INFO Altfälle B1 im Bestand je Konto (gelesen, davon vor `created_at` minus 2 min, nach `sent_detected_by`, ohne lesbare Nachricht); WARN, wenn ein Konto nicht lesbar ist |
| 3.2, 3.4 | wie D19 (Abschlüsse seit der Marke mit Grund aus dem Audit; `copy_trashed` gilt als Grund) |
| 3.3c | **neu:** INFO `duplicate_groups` nach dem zweiten Lauf, Vergleich mit 2.8 |
| 3.4c | INFO Summe, **neu** mit `copy_trashed` |
| 3.5–3.7 | wie D19 |
| E.2 | Teil 3 nicht vollständig: FAIL |
| E.0d, E.0, E.0c | nach FAIL: zuerst keine offene Aktion `draft_update`/`draft_discard` (sonst je Konto ein vollständiger `sync` mit rc12, höchstens drei Durchgänge; S1: jeder `sync` mit Exit 0 und dem Konto im JSON, im Durchgang mindestens eine ausgeführte Aktion), dann rc11 zurück, Datenbank in Ordnung; sonst bleiben die Aufgaben aus (Zeile `AUFGABEN AUS`) |
| 4.1 bzw. E.1 | Aufgaben wieder an (wie D19); jeder Abbruch danach mit Zeile `AUFGABEN AUS` |
| Schluss | `Stand: <Programm> meldet 0.3.0-rc12; postkauz-rc11.exe: 0.3.0-rc11` und `D20: <n> OK, 0 FAIL, …` |

## 5. Teil B (eigenes Konto)

**Voraussetzungen:** Teil A bestanden, Claude-App neu gestartet, die Aufgaben laufen mit rc12. **Nur im eigenen Gmail-Konto des Betreibers**, nie im geteilten Postfach. Entwürfe nur an die eigene Adresse; **PostKauz und der Agent senden nichts. Senden ist immer ein Handgriff des Menschen** (nur in B.1, eine Mail an sich selbst).

- **`-AgentKeyFile <Datei>`** mit dem API-Schlüssel eines Agenten (`pk_key_…`, Rolle `assistant`, etwa der der Claude-App). B.1 und B.2 laufen damit über den MCP-Server (ohne die Datei: SKIP). B.3 sucht über MCP, ohne die Datei als Mensch an der CLI. **Schlüssel und Dateiname stehen nie im Protokoll.**
- **`-Tasks`** wie in Teil A (BV.9: darin muss die Aufgabe stehen, die das eigene Konto synct; Teil B hält sie **nicht** an).
- **`-StarMessage <ID>`** (für B.3): die lokale ID einer **älteren** Mail im **Posteingang des eigenen Kontos**, **ohne Stern**, deren Betreff es an ihrem Tag nur einmal gibt (keine Rundmail mit gleichbleibendem Betreff, keine Konversation mit mehreren Mails am selben Tag). Claude findet Kandidaten mit `postkauz.exe search "in:inbox before:<JJJJ-MM-TT>" -a <eigenes Konto> --limit 20 --json --fields id,date,subject,flags` (Betreff nur am Bildschirm) und lässt den Betreiber wählen. Ohne den Parameter: SKIP B.3.

Die Voraussetzungen prüft das Skript selbst (BV.1 bis BV.10):

| Nr | erwartet |
|---|---|
| BV.1 | OK: Programm meldet 0.3.0-rc12 |
| BV.2 | OK: `-SelfAccount` konfiguriert, eigene Adresse bekannt |
| BV.3 | OK: Ordner mit Rolle `drafts`, `trash`, `inbox` und **`sent`** |
| BV.4 | OK: Agentenschlüssel da, MCP-Sitzung angemeldet (ohne `-AgentKeyFile`: INFO) |
| BV.5 | OK: `sync --watch` genau mit `-Exe` läuft für das Konto |
| BV.6 | OK: `[draft] previous_copies` nicht `keep` |
| BV.7 | INFO: Marke im Audit |
| BV.8 | INFO `[delete] agent_may` laut `mail_get_policy`; bei `none` verwirft B.9 als Mensch an der CLI |
| BV.9 | OK: in `-Tasks` steht die Aufgabe, die das Konto synct (Teil B hält keine Aufgabe an). **Wahrscheinlichster Bedienfehler:** `-Tasks` vergessen (FAIL, Teil B beginnt nicht) |
| BV.10 | WARN nur bei unbekannten Namen in `-Steps` (erlaubt: B.1, B.2, B.3, B.4) |

**Im Hintergrund starten** und mitlesen; die Zeilen „JETZT …“ kommen sonst erst nach Ablauf der Fristen an:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','C:\PostKauz\d20\abnahme_D20.ps1','-TeilB','-Exe','<Ordner des Programms>\postkauz.exe','-DataDir','<Datenordner>','-Config','<Datenordner>\config.toml','-SelfAccount','<eigenes Konto>','-AgentKeyFile','<Datei mit dem Agentenschlüssel>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-StarMessage','<ID>'
```

```powershell
Get-Content '<Ordner des Programms>\D20_teilB.txt' -Wait
```

(In powershell-mcp wiederholt `-Tail 40`, **mindestens alle 30 Sekunden**, solange ein Schritt auf einen Handgriff wartet; in B.1 und B.3 zählt jede Minute.) Einzelne Schritte wiederholen: `'-Steps','B.3'` bzw. `'-Steps','B.2'`; B.1 braucht immer beide Hälften und läuft deshalb nur ganz (`'-Steps','B.1'`).

**Reihenfolge (fest im Skript, A14 Teil 5):** **B.1 Schritt 1 und 2** zuerst (danach läuft die Wartezeit bis zum Ende des Haltens von H), **B.2, B.3, B.4** in dieser Wartezeit, dann **B.1 Schritt 3 und 4**, zuletzt **B.9** (Aufräumen, immer, auch nach einem Abbruch). Fristen wie D19: Ablage 12 min (`-WaitPushMinutes`), Handgriff samt Lauf 20 min (`-WaitEditMinutes`), Lauf über alle Ordner höchstens 5 min (`-WaitRunMinutes` 10 als Puffer); neu: Senden in B.1 8 min.

Zeiten im Protokoll sind UTC (`…Z`); in Deutschland eine Stunde später (Winterzeit).

### B.1 Gesendet nie vor dem Entwurf, Vorlagedatum dicht (ein Handgriff „Senden“, [Mensch])

1. **B.1a/B.1b** OK: Entwurf H über MCP (`kind: new`, an die eigene Adresse, Betreff „D20 Probe B.1 <JJJJMMTT-hhmmss>“, fester Text mit über 12 Wörtern) mit `hold_until` = jetzt + 12 min; Ausgabe `remote: held` und genau dieses `hold_until`.
2. **JETZT (B.1c):** Die Zeile nennt Betreff und Text (synthetisch, zum Kopieren) und die Frist (8 Minuten nach dem Anlegen von H). Der **Mensch** öffnet im Webmail eine **neue** Mail (nicht antworten, nicht den Entwurf öffnen), An: die eigene Adresse, **kein Cc**, Betreff und Text **genau** aus der Zeile kopiert (eine Zeile, ohne Anrede, **ohne Signatur**), und sendet sie. Das Skript wartet, bis sie im Gesendet-Ordner gespiegelt ist (bis zu 18 Minuten).
   - **B.1d** OK: Probe-Mail gefunden (Rolle `sent`), Serverzeit lesbar. **B.1e** INFO „in der Frist gesendet“; WARN, wenn nach 8 Minuten.
   - **B.1f** OK: Ähnlichkeit zu H mindestens 0,90 (Wortmengen wie das Programm, nachgerechnet; das Skript zählt den ganzen Text, das Programm nur den eigenen Text, deshalb eine Näherung), Betreff gleich, Empfänger nur die eigene Adresse. Sonst **WARN** und die folgenden OK-Prüfungen von B.1 werden WARN („der Schritt prüft wenig“), B.1h SKIP.
   - **Wahrscheinlichster Bedienfehler:** Gmail hängt eine Signatur an oder der Text wird beim Kopieren umbrochen (B.1f WARN); aus einem anderen Konto gesendet oder Betreff geändert (B.1d FAIL, B.1 endet; H verwirft B.9).
3. **Nach B.2 bis B.4 (Schritt 3):** frühestens 3 Minuten nach der Serverzeit der Probe-Mail legt das Skript Entwurf N an (gleiche Empfänger, gleicher Betreff, gleicher Text, ohne Vorlagedatum). **B.1g** OK (Abstand in Minuten im Protokoll). **B.1h** OK: `warnings` von `mail_create_draft` enthält `similar_sent: … (message <id>) …` mit der ID der Probe-Mail (Gesendet- oder Posteingangskopie derselben Message-ID). **B.1i** OK: N abgelegt, Kopie im Entwürfe-Ordner. **B.1j** OK nach einem vollständigen Lauf: N ist `draft`, `remote: pushed`, kein `drafts.sent_detected` für N (die Probe-Mail liegt vor `created_at` minus 2 Minuten).
4. **Schritt 4:** **B.1k** OK: Audit `drafts.hold_released` für H mit Ausgang `pushed` höchstens 12 Minuten nach `hold_until` (Zeitstempel aus dem Audit; OK auch, wenn die Prüfung später läuft). Dann prüft das Skript, ob die Serverzeit der Probe-Mail mindestens 2 Minuten vor diesem Zeitstempel liegt; **sonst SKIP B.1l „zu spaet gesendet“** (dann darf rc12 H zu Recht als gesendet schließen; Bedienfehler, kein Programmfehler). Sonst **B.1l** OK: H ist `draft`, `remote: pushed`, Ausgang `pushed`, kein `drafts.sent_detected` für H; **B.1m** OK: auch nach einem weiteren vollständigen Lauf.

Frist: Senden 8 Minuten; der ganze B.1 läuft über B.2 bis B.4 hinweg (etwa 40 bis 70 Minuten). **Wahrscheinlichster Bedienfehler:** zu spät gesendet (nach dem Ende des Haltens; SKIP B.1l), oder den Entwurf H oder N im Webmail öffnen und senden (dann ist er zu Recht `sent_by_human`: FAIL B.1j/B.1l mit Hinweis im Zustand).

### B.2 Entwurf im Webmail löschen (ein Handgriff, [Agent im Browser oder Mensch])

1. **B.2a/B.2b** OK: Entwurf T über MCP („D20 Probe B.2 <Zeitstempel>“), abgelegt, Kopie im Spiegel des Entwürfe-Ordners.
2. **JETZT (B.2c):** im Webmail den Ordner „Entwürfe“ öffnen und den Entwurf mit dem Betreff aus der Zeile **löschen** (Gmail: Haken setzen, „Entwürfe verwerfen“). Nicht öffnen, nicht senden, nicht ändern. Frist 20 Minuten. **B.2d** OK: die Kopie fehlt im Spiegel.
3. **B.2e** INFO: zwei vollständige Läufe (Stand nach dem ersten im Protokoll).
4. **B.2f**, eines von drei Ergebnissen:
   - **OK:** T ist `abandoned` mit `closed_reason: copy_trashed`, `closed_note` „the copy in the Drafts folder was moved to the trash in the mail client …“, Audit `drafts.copy_gone_detected` mit Grund `copy_trashed`.
   - **WARN „verworfene Entwuerfe kommen bei diesem Anbieter nicht in den Papierkorb“:** T ist noch offen mit `remote: missing`, und `mail_search` im Papierkorb findet keine Kopie mit dem Betreff (Gmail löscht verworfene Entwürfe wahrscheinlich endgültig; dann schließt T erst nach `[draft] copy_gone_after` als `copy_gone`, B.9 verwirft ihn vorher). Kein FAIL.
   - **FAIL:** die Kopie liegt im Papierkorb, aber T ist nicht `copy_trashed`; oder T ist in einem anderen Zustand.

**Wahrscheinlichster Bedienfehler:** den Entwurf geöffnet und neu gespeichert (`taken_over`) oder gesendet statt gelöscht (`sent_by_human`): FAIL B.2f mit Hinweis im Detail.

### B.3 Stern weg und wieder (drei Handgriffe, [Agent im Browser oder Mensch])

1. **B.3a** OK: die Mail aus `-StarMessage` liegt im Posteingang des eigenen Kontos, ohne Stern (sonst FAIL, Bedienfehler: andere Mail wählen). **B.3b** OK: `mail_search` (über MCP, sonst CLI) findet für genau diesen Betreff am Tag der Mail **genau einen** Treffer ohne Rolle `drafts`. Sind es mehr: **SKIP „Betreff nicht eindeutig“** (vielleicht schon eine alte Doppelzeile; andere Mail wählen und `-Steps B.3` wiederholen).
2. **JETZT (B.3c):** im Webmail die Mail (Betreff am Bildschirm: `postkauz.exe show <ID>`) mit einem **Stern** markieren. Frist 20 Minuten; das Skript wartet, bis der Spiegel `flagged` zeigt. **B.3d** OK: nach einem vollständigen Lauf weiter genau ein Treffer.
3. **JETZT (B.3e)** kommt **direkt nach dem Ende eines vollständigen Laufs** (der nächste folgt nach etwa 5 Minuten): an derselben Mail den Stern **entfernen und sofort wieder setzen** (zwei Klicks direkt nacheinander, wenige Sekunden). Sofort danach meldet der Mensch „erledigt“, und **Claude legt die Bestätigungsdatei an**, im Ordner der Protokolldatei (Standard: `<Ordner des Programms>`):

   ```powershell
   New-Item -ItemType File '<Ordner des Programms>\D20_B3_erledigt.txt'
   ```

   Das Skript prüft alle 5 Sekunden, löscht die Datei danach selbst (mit Nachprüfung, S2) und vermerkt Ansage, Bestätigung und die Enden der vollständigen Läufe (**B.3f** INFO). **B.3g** OK nach einem weiteren vollständigen Lauf: weiter **genau ein** Treffer, Stern gesetzt (mit rc11 wären es zwei). Endete zwischen Ansage und Bestätigung ein vollständiger Lauf, oder sah das Skript die Mail ohne Stern: **SKIP B.3g „Klicks nicht im selben Lauf“** (wiederholen mit `-Steps B.3`).
4. **JETZT (B.3h):** den Stern entfernen (Aufräumen). Das Skript wartet bis zu 5 Minuten darauf (INFO).

**Wahrscheinlichster Bedienfehler:** zwischen den beiden Klicks gewartet oder die Datei erst Minuten später angelegt (SKIP B.3g), oder eine andere Mail markiert (B.3c FAIL).

### B.4 Zeiten mit Ortsbezug

**SKIP B.4** „Teil 4 nicht gebaut (A14)“: rc12 kennt `[output] time_zone` nicht. Keine temporäre Konfiguration, kein Handgriff.

### B.9 Aufräumen (immer, in `finally`)

Das Skript verwirft H, N und T, soweit offen (auch gehaltene und solche mit `missing`): über MCP, wenn der Agent den Papierkorb darf und die MCP-Sitzung lebt, sonst **als Mensch an der CLI** (`draft discard <id>`). Die Liste der Probe-Entwürfe mit Stand vorher und nachher steht **immer** im Protokoll (INFO B.9). B.9b nennt, was offen bleibt. **B.9c** INFO: die Probe-Mail aus B.1 liegt im Posteingang und in Gesendet; der Mensch kann sie im Webmail löschen. **B.9d** INFO nur, wenn die Mail aus `-StarMessage` noch einen Stern trägt.

## 6. Rückweg (nur bei Problemen)

**Im Hintergrund starten** und `D20_windows.txt` mitlesen (wie Abschnitt 3):

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','C:\PostKauz\d20\abnahme_D20.ps1','-Rueckweg','-Exe','<Ordner des Programms>\postkauz.exe','-DataDir','<Datenordner>','-Config','<Datenordner>\config.toml','-NewExe','C:\PostKauz\d20\postkauz-windows-amd64.exe','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp'
```

Nach [betrieb.md](betrieb.md) 1.7f (kein Schema-Upgrade, keine neue Herkunft einer Aktion, **kein Schlüssel aus der Konfiguration zu entfernen**):

- **R.0o** (S3): läuft eine Aufgabe außerhalb von `-Tasks`, die postkauz betreibt: FAIL, nichts geändert.
- **R.0p** INFO `[output] time_zone` (sollte „nicht gesetzt“ sein; sonst vor dem nächsten Start herausnehmen).
- **R.0j** INFO gehaltene Entwürfe: rc11 kennt das Halten, lässt den Vermerk `draft_hold_ended/<id>` liegen (harmlos); unter rc11 gelten wieder B1 und W1.
- **R.0l** INFO mit `copy_trashed` geschlossene Entwürfe (laut Audit): sie bleiben `abandoned`, rc11 zeigt für sie kein `closed_reason` und keinen `closed_note`. Unter rc11 schließt ein im Mailprogramm gelöschter Entwurf wieder erst nach `[draft] copy_gone_after` als `copy_gone`.
- **R.0n** INFO `duplicate_groups` vor dem Rückweg: rc11 kennt das Feld nicht und legt nach „Stern weg und neu“ wieder eine zweite Zeile an; `sent_detected_by` gibt es unter rc11 nicht.
- **R.0k** INFO `[imap] command_timeout` (nur zur Information).
- **R.0m** laufende Sicherung abwarten (K-d). **R.1** Aufgaben anhalten (W3 bei FAIL; S3: vor dem Beenden noch einmal geprüft). **R.2** keine Aktion `draft_update`/`draft_discard` offen (sonst je Konto ein vollständiger `sync` mit rc12, höchstens drei Durchgänge; S1). Dann rc11 an seinen Platz (R.3), `doctor` (R.4), ein Lauf (R.5, S1: Exit 0 und das erwartete Ereignis), R.6 INFO, Aufgaben an (R.7; scheitert das, Zeile `AUFGABEN AUS`).

**Von Hand (ohne Skript):** Aufgaben anhalten, mit rc12 offene Aktionen prüfen ([betrieb.md](betrieb.md) 1.7c), `postkauz-rc11.exe` an die Stelle von `postkauz.exe`, `postkauz.exe doctor --data-dir <Datenordner> --config <Datenordner>\config.toml`, Aufgaben starten.

## 7. Aufräumen nach Teil B (Mensch)

1. **Probe-Mail aus B.1 im Webmail löschen:** die Konversation „D20 Probe B.1 …“ (Posteingang und Gesendet) in den Papierkorb legen. PostKauz löscht keine Mails.
2. **Stern aus B.3:** nennt B.9d die Mail, den Stern im Webmail entfernen.
3. **Bleibt ein Probe-Entwurf offen** (Zeile B.9b): im Webmail die Fassung „D20 Probe …“ löschen (falls noch da) und

   ```powershell
   postkauz.exe draft discard <id> --data-dir <Datenordner> --config <Datenordner>\config.toml
   ```

   (oder `draft abandon <id>`, wenn `discard` mit `copy_changed` ablehnt). Erwartet: `status: abandoned`.
4. **Bestätigungsdatei:** liegt noch `D20_B3_erledigt.txt` im Ordner der Protokolldatei (WARN B.3e „liess sich nicht loeschen“), von Hand löschen.

## 8. Wenn etwas FAIL ist

- **Vor dem Tausch** (Teil 0, Teil 1, auch 1.0 wegen einer laufenden Sicherung, 0.6d/1.1 wegen einer laufenden Aufgabe außerhalb von `-Tasks`, 0.15 wegen `time_zone`): nichts geändert; Claude meldet die Zeile. Bei 0.6d/1.1: Default: die Aufgabe in `-Tasks` aufnehmen (wenn sie zum Dauerbetrieb gehört), einverstanden?
- **Nach dem Tausch:** E.0d führt nach einem FAIL je Konto einen **vollständigen `sync` mit dem neuen Programm** aus (mit Versanderkennung), solange eine Aktion der Herkunft `draft_update`/`draft_discard` offen ist, höchstens drei Durchgänge. Danach legt E.0 rc11 zurück, E.0c prüft die Datenbank, die Aufgaben laufen mit rc11.
- **Aufgaben bleiben aus** (Zeile `AUFGABEN AUS: …`, W1/N5): **Default:** nicht von Hand einschalten. Claude meldet den Stand (die Zeile nennt den Zustand jeder Aufgabe und was `postkauz.exe` meldet); der Betreiber entscheidet, ob rc12 bleibt (dann die Aufgaben einschalten) oder der Rückweg nach Abschnitt 6 läuft bzw. von Hand fertig gemacht wird.
- **Teil B:** Ein FAIL in B.1d, B.2d oder B.3a/B.3c ist meist ein Bedienfehler (die Zeile sagt es); wiederholen mit `-Steps B.x`. Ein FAIL in B.1j oder B.1l ohne Bedienfehler (Probe-Mail in der Frist, Ähnlichkeit OK) ist ein Programmfehler an Teil 1 (a)/(b): Claude prüft `draft show <id> --json` (`status`, `sent_detected_by`, `sent_message_id`, `created_at`) und das Audit `drafts.sent_detected`. FAIL B.1h: Teil 1 (e) fehlt oder greift nicht. FAIL B.2f mit Kopie im Papierkorb: Teil 2 (b) greift nicht. FAIL B.3g (zwei Treffer): Teil 3 greift nicht; Claude prüft `doctor --json` (`duplicate_groups`).

## 9. Was aus den Gegenprüfungen umgesetzt ist

- **S1 bis S4 aus der Gegenprüfung von A13 (A14, B9), behoben:**
  - **S1** (eigener `sync` ohne Prüfung von Exit-Code und Ereignis): `Test-OwnSync` verlangt Exit 0, ein lesbares JSON **und** das erwartete Ereignis genau dieses Laufs. `Invoke-SyncRun` (3.1, 3.3, R.5) erwartet `$script:FullRunEvent` (JSON nennt das Konto, mindestens einen Ordner, `errors` 0); `Clear-DraftActions` (R.2, E.0d) verlangt je `sync` Exit 0 und das Konto im JSON, und ein Durchgang zählt nur, wenn darin mindestens eine Aktion ausgeführt wurde (`actions.actions`). Teil B startet keinen eigenen `sync` (nur `sync request` und das Abwarten vollständiger Läufe des Dauerbetriebs).
  - **S2** (temporäre Konfiguration ohne Nachprüfung gelöscht): `Remove-CheckedFile` löscht und prüft mit `Test-Path` nach, sonst WARN mit dem Platzhalter (nie dem Pfad). `Remove-TempConfig` nutzt sie für eine temporäre Konfiguration; in D20 gibt es keine (B.4 entfällt), angewandt wird die Hilfe auf die Bestätigungsdatei von B.3.
  - **S3** (Prozesse fremder Aufgaben beendet): `Get-OutsideTasks` sucht Aufgaben außerhalb von `-Tasks`, die postkauz betreiben (Aktion oder Skriptzeilen ohne Kommentare; ohne Sicherungsaufgabe), und nennt sie nur mit Nummer und Zustand. `Test-NoOutsideRunning` gibt FAIL, wenn eine läuft; `Stop-Tasks` prüft das vor dem Anhalten **und** noch einmal vor dem ersten Beenden und beendet dann nichts. Dazu 0.6d (Teil 0) und R.0o (Rückweg). `Get-OwnSync`/`Suspend-AccountTasks` aus D19 (B.6) gibt es nicht mehr.
  - **S4** (volle Pfade im Protokoll): `Register-Path` merkt die bekannten Pfade mit Platzhalter (vor der ersten Protokollzeile), `Hide-Paths` ersetzt sie (längste zuerst, ohne Groß-/Kleinschreibung) und jeden übrigen absoluten Pfad durch `<Pfad>`; `Protect-Text` (Geheimnisse und Adressen, Pfade, Namen) läuft in `Write-Log` und in der Liste der FAIL-Zeilen. Die Kopfzeile nennt nur Platzhalter; der Kopf des Skripts sagt, was im Protokoll steht (darunter Betreff und Text der synthetischen Probe aus B.1 in der Zeile JETZT).
- **Aus D19 übernommen:** W1 bis W3, K-a bis K-f, N1, N2, N5, N7 (wie in [abnahme_D19.md](abnahme_D19.md) Abschnitt 9); Start im Hintergrund, Abschnitt „Harter Abbruch“, Parser-Probe und Lesetest als feste Schritte.
- **Nicht umgesetzt:** A14 Teil 4 ist nicht gebaut; B.4 ist deshalb SKIP, und es gibt keine temporäre Konfiguration.
- **Nur auf dem Büro-PC prüfbar:** Parser-Probe, Lesetest, alle Aufrufe von PowerShell 5.1 (Aufgabenplanung, Prozessliste, `Start-Process`), das Erkennen der Aufgaben außerhalb von `-Tasks`, das Verhalten von Gmail in B.2 (verworfene Entwürfe im Papierkorb oder endgültig gelöscht) und in B.3 (Stern weg und wieder zwischen zwei Läufen) und die Handgriffe im Webmail.
