# Abnahme D19: Umstellung auf 0.3.0-rc11 (A13 „Vorlagedatum, Fotos, Verlauf im Papierkorb, Watchdog beim Schreiben“)

Stand: 29.11.2026 (Auftrag [A13](../auftraege/A13_vorlagedatum.md), Teil 5). Skript: [abnahme_D19.ps1](abnahme_D19.ps1) (Tausch, zwei Läufe und Rückweg nach dem Muster von [D18](abnahme_D18.md), dazu K-a bis K-f aus der Gegenprüfung des Skripts D17 und N1, N2, N4, N5, N7 aus der Nachprüfung von A12 Nachbesserung 1; Teil B neu). D18 bleibt als Protokoll unverändert. Programm: Build **0.3.0-rc11**, `postkauz-windows-amd64.exe`.

**SHA256 (postkauz-windows-amd64.exe):** steht nach dem Build im CHANGELOG (Abschnitt 0.3.0-rc11) und in `SHA256SUMS` neben dem Programm (für `-ExpectSha256`). Claude nimmt den Wert aus dem CHANGELOG, nie aus dem Gedächtnis.

> **Hinweis:** Das Skript ist auf dem Entwicklungsrechner (Container) **nicht** mit PowerShell gelaufen (kein `pwsh`). Geprüft sind dort nur: reines ASCII, UTF-8 mit BOM, CRLF, ausgeglichene Klammern und Anführungszeichen, jede aufgerufene Funktion ist definiert. Die **Parser-Probe** (Abschnitt 2, Schritt 2) und der **Lesetest** (Abschnitt 2, Schritt 6) auf dem Büro-PC sind deshalb **feste Schritte vor dem Tausch**.

**Zielumgebung:** Windows PowerShell 5.1 auf dem Büro-PC (wie D18). Claude startet die Aufrufe aus powershell-mcp: Das Werkzeug liefert Ausgaben erst am Ende eines Aufrufs, hat eine Zeitgrenze und läuft erhöht. Deshalb laufen Teil A, Teil B und der Rückweg **im Hintergrund** (Abschnitte 3, 5, 6), und Claude liest die Protokolldatei mit. Nur Parser-Probe und Lesetest laufen kurz im Vordergrund (der Lesetest endet nach Teil 0). Die Handgriffe im Webmail in Teil B macht ein Agent im Browser oder der Mensch.

**Worum es geht:** Der Dauerbetrieb läuft mit 0.3.0-rc10 (seit D18). D19 stellt ihn auf 0.3.0-rc11 um und prüft A13 am echten Postfach:

1. **Teil A:** Tausch ohne Migration (Schema bleibt 22), **keine Änderung der Konfiguration** (`[extract]` aus D18 und `[imap] command_timeout = "3m"` bleiben bis nach der Abnahme), zwei vollständige Läufe. Neu gezählt: gehaltene Entwürfe, zurückgeholte Kopien, `has:photo`/`has:attachment` je Konto, die Zeile `[imap] command_timeout`, und aus dem Audit seit `-AuditSince` die Entwürfe mit Aufräum-Aktion `draft_update` (davon später gesendet bzw. `copy_gone`).
2. **Teil B:** B.6 großer Entwurf ohne `command_timeout` (kein Handgriff), B.1 Vorlagedatum (wartet 10 Minuten bis zum Zeitpunkt), B.2 Ablehnungsprobe, B.3 Fotos (Mensch an der CLI), B.4 Verlauf im Papierkorb und zurückgeholte Kopie (zwei Handgriffe im Webmail), B.5 nur auf Wunsch. Entwürfe nur an die eigene Adresse, **PostKauz sendet nichts**.
3. **Rückweg** (nur bei Problemen): wie D18 nach [betrieb.md](betrieb.md) 1.7e.

### Ankündigung: Was der erste Lauf mit rc11 tut

- **Zurückgeholte eigene Kopien bleiben liegen.** Hat PostKauz eine frühere Kopie in den Papierkorb gelegt und der Mensch sie (etwa mit der ganzen Konversation) zurückgeholt, erkennt rc11 sie als zurückgeholt (Audit `drafts.remote_check`, Grund `restored`), legt sie nie wieder in den Papierkorb und zählt sie in `doctor` (`draft_copies_restored`). Nur der Mensch entfernt sie (`postkauz draft cleanup <id>`). rc10 hätte sie wieder aufgeräumt (Befund B6). 3.1g nennt die Zahl, **kein Fehler**.
- **Warnung bei Verlauf im Papierkorb.** `drafts.get` (`draft show`) warnt bei offenen Antworten und Weiterleitungen in Gmail-Konten, wenn das Original oder sein Verlauf im Papierkorb liegt (`thread_in_trash`, Satz „Gmail may file the sent reply in the trash too“). Nichts wird verschoben.
- **Fotos.** `has_photos` und `has:photo` kommen aus den vorhandenen Spalten der Anhänge (kein Schema-Upgrade). `has_attachments` bleibt wie bisher (nur `Content-Disposition: attachment`).
- **Vorlagedatum.** rc10 konnte keinen Entwurf halten: vor dem Tausch sind es 0 (0.13). Gehaltene Entwürfe prüft die Versanderkennung nicht.
- **Große Entwürfe.** Der Watchdog zählt geschriebene Bytes; nach dem APPEND wartet er bis zu max(`command_timeout`, 30 s + 10 s je MiB). Die Zeile `[imap] command_timeout = "3m"` bleibt bis nach D19; B.6 prüft rc11 mit einer Kopie der Konfiguration ohne sie. Danach nimmt der Betreiber sie heraus ([betrieb.md](betrieb.md) 1.7e).

**Dauer:** Teil A etwa 20 bis 40 Minuten (zwei Läufe, das Audit seit `-AuditSince`, 75 Sekunden Wartezeit in 1.1b; mit `-BackupTo` länger; eine laufende Sicherung kann bis zu 30 Minuten dazukommen). Teil B etwa 60 bis 90 Minuten, davon höchstens zweimal 20 Minuten für die Handgriffe in B.4.

## Arbeitsteilung

- **[Claude]** kopiert Programm, `SHA256SUMS` und Skript auf den Büro-PC, macht Parser-Probe und Lesetest, startet das Skript im Hintergrund und liest das Protokoll mit. Bei jeder Zeile „JETZT …“ sagt Claude, was im Webmail zu tun ist.
- **[Betreiber]** gibt den Tausch frei, nennt für B.3 die ID einer Mail aus der Gmail-App mit Foto (`-PhotoMessage`, optional `-LogoMessage`) und startet nach Teil A die Claude-App neu.
- **[Agent im Browser oder Mensch]** macht in B.4 (und B.5, wenn gewählt) die Handgriffe im Webmail.

## 1. Was das Skript tut und was nicht (Unterschiede zu D18)

- **Versionen:** `-ExpectVersion 0.3.0-rc11`, `-OldVersion 0.3.0-rc10`; das alte Programm wird `postkauz-rc10.exe`.
- **Keine Änderung der Konfiguration:** kein `-PdfToText`, kein Eintrag, keine Sicherung von `config.toml`. 0.11 nennt nur, was `doctor --json` zu `pdftotext` sagt; 2.5 ist OK, wenn die Probe vorher `ok` war und es bleibt.
- **Eine einzige temporäre Konfiguration, nur in B.6:** eine Kopie von `config.toml` **neben** der Datei (Name `config.d19-b6-<GUID>.toml`, in `finally` gelöscht), gleich bis auf die fehlende Zeile `[imap] command_timeout`. Neben `config.toml`, weil PostKauz `policy.toml` im Ordner der Konfiguration sucht; aus `%TEMP%` liefe der Sync still mit den Standards der Policy. Fehlt die Zeile schon in `config.toml`, nimmt B.6 die Datei selbst (keine Kopie). B.6j prüft die `policy_version` vorher und nachher (N4).
- **Zähler nur aus `doctor --json` (K-a):** 0.10 (rc10), 2.6 und 3.1e (rc11) lesen `extract_failed` je Konto aus `doctor --json`; die Felder hat schon rc10. `attach list` je Nachricht nur noch für `-ExtractMessages <IDs>` (0.10b, 3.1c). Die Schleife über bis zu 1000 Nachrichten je Konto aus D18 (0.10, 3.1d) entfällt; 3.1d gibt es nicht mehr.
- **Neu in Teil A (alles INFO, wenn nicht anders gesagt):**
  - **0.13** gehaltene Entwürfe und zurückgeholte Kopien vor dem Tausch (rc10 kennt die Felder nicht: 0 mit Hinweis), **2.7** nach dem Tausch, **3.1g** nach dem ersten Lauf (`drafts_held`, `drafts_hold_overdue`, `draft_copies_restored`, `capabilities_probed` je Konto).
  - **0.13b** die Zeile `[imap] command_timeout` (Wert oder „nicht gesetzt“).
  - **0.14** aus dem Audit seit `-AuditSince` (Standard 2026-11-24, Beginn von A11 im Dauerbetrieb): Zahl der Entwürfe mit Aufräum-Aktion `draft_update` (`drafts.cleanup_queued`, Ergebnis ok), davon später `sent_by_human` bzw. `copy_gone`. Nur Zahlen (Beleg für B5).
  - **3.1h** je Konto die Zahl der Nachrichten mit `has:photo` und mit `has:attachment` (Beleg für Teil 2; über `search … --explain`, nur die Zahl).
  - **3.1f** nennt zusätzlich `restored` aus dem Audit.
- **Laufende Sicherung (K-d):** Vor dem Anhalten (1.0, im Rückweg R.0m) sucht das Skript einen laufenden `postkauz backup` (Befehlszeile), nennt ihn und wartet bis `-WaitBackupMinutes` (Standard 30). Läuft er dann noch: FAIL und Abbruch **vor** dem Tausch (`Ergebnis: nichts geaendert …`). Blockiert in 1.1 doch ein `postkauz backup`, nennt die Zeile ihn statt „eine Aufgabe fehlt in -Tasks“.
- **Vorab-Lesen der Kontonamen (W2, N1):** erst, wenn `-Exe` eine Datei, `-DataDir` ein Ordner und `-Config` eine Datei ist (die Bedingungen von 0.0a, vorgezogen).
- **Aufgaben aus (W1, N5):** Bleiben Aufgaben aus, steht im Protokoll eine Zeile `AUFGABEN AUS: <Aufgabe n (Zustand)>, … Grund: … Default (abnahme_D19.md Abschnitt 8): …`, **jetzt in jedem Abbruch nach 4.1** (auch wenn das Wiedereinschalten mit rc10 in E.1 scheitert oder der Rückweg nach 4.1 mit einem Fehler abbricht) und im Rückweg nach R.7. Die Zeile nennt den Zustand jeder Aufgabe (`Disabled`, `Ready`, `Running`).
- **W3:** Scheitert im Rückweg das Anhalten (R.1), ist nichts getauscht; liegt rc11 noch an seinem Platz, schaltet das Skript die Aufgaben wie in Teil A 1.1 wieder ein.
- **E.0d und R.2 (K-b, K-f, N2):** Vor jedem Rücktausch prüft rc11, dass keine Aktion der Herkunft `draft_update`/`draft_discard` offen ist. Die Herkünfte kennt jedes Programm ab 0.3.0-rc9; die Prüfung aus [betrieb.md](betrieb.md) 1.7c bleibt trotzdem (1.7e). Ist eine offen, läuft je Konto ein **vollständiger `sync`** mit rc11 (mit Versanderkennung), **höchstens drei Durchgänge**.
- **N7:** Da D19 `[extract]` nicht anfasst, gibt `Restore-Program` je Fehler genau eine FAIL-Zeile.
- **Unverändert aus D18:** `-Exe`, `-DataDir`, `-Config` Pflicht ohne Standard, `-Tasks` Pflicht (ohne Sicherungsaufgabe), PATH der geplanten Aufgaben, Anhalten mit 75 s Wartezeit (1.1b), Umbenennen statt Überschreiben mit `-KeepStdioMcp`, Sicherung mit `-BackupTo` (empfohlen; 1.4a sagt, wenn dort schon eine liegt), Strg+C im Abschluss aus, Protokoll ohne Namen (Konten als „Konto <n>“, Aufgaben als „Aufgabe <n>“).

## 2. Vorbereitung

1. **[Claude]** Ordner `C:\PostKauz\d19` anlegen, darin `postkauz-windows-amd64.exe` (Build 0.3.0-rc11, nicht umbenennen), `SHA256SUMS` und `abnahme_D19.ps1`.
2. **[Claude] Parser-Probe** (fester Schritt, Pflicht); erwartet ist eine **leere** Ausgabe:

   ```powershell
   $e = $null; [void][System.Management.Automation.Language.Parser]::ParseFile('C:\PostKauz\d19\abnahme_D19.ps1', [ref]$null, [ref]$e); $e
   ```

   Steht dort etwas, nicht weitermachen; Claude meldet Zeile und Meldung. **Wahrscheinlichster Bedienfehler:** die Datei beim Kopieren umkodiert (dann Meldungen schon in den ersten Zeilen); neu kopieren, nicht von Hand ändern.
3. **[Claude]** Konten und Aufgaben wie in D18 nennen lassen und zeigen: die Konten aus `postkauz.exe accounts list`, die Aufgaben aus der Aufgabenplanung (je Konto `sync --watch`, `mcp --http`, `audit export`; **ohne** die Sicherungsaufgabe). Dazu die Pfade `<Ordner des Programms>`, `<Datenordner>`, `<Datenordner>\config.toml`, `<Sicherungsordner>` (Platzhalter; ein falscher Pfad fällt in 0.0a auf, dann ändert das Skript nichts).
4. **[Claude]** prüfen, ob gerade eine Sicherung läuft (`Get-CimInstance Win32_Process -Filter "Name LIKE 'postkauz%'" | Select-Object ProcessId, CommandLine`, Zeile mit `backup`). Läuft eine, Teil A erst danach starten (sonst wartet 1.0 bis zu 30 Minuten).
5. **[Claude], optional:** sind aus dem Betrieb Nachrichten mit gescheiterten Anhängen bekannt, ihre lokalen IDs als `-ExtractMessages <id>,<id>` vormerken (nur diese liest das Skript mit `attach list`, K-a).
6. **[Claude] Lesetest (fester Schritt vor dem Tausch, kurz im Vordergrund):** derselbe Aufruf wie in Abschnitt 3, aber mit `-OldVersion 0.0.0-probe` und eigener Protokolldatei:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\PostKauz\d19\abnahme_D19.ps1 -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe C:\PostKauz\d19\postkauz-windows-amd64.exe -ExpectSha256 '<SHA256 aus CHANGELOG, Abschnitt 0.3.0-rc11>' -Accounts <konto1>,<konto2>,<konto3> -Tasks "<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile C:\PostKauz\d19\D19_lesetest.txt
   ```

   Erwartet in `C:\PostKauz\d19\D19_lesetest.txt`: **genau zwei FAIL** (0.4: altes Programm meldet nicht `0.0.0-probe`; E.2: Teil 3 lief nicht), die Zeilen `Abbruch: Voraussetzungen fehlen; nichts geaendert` und `Ergebnis: nichts geaendert (…)`, `Stand: … meldet 0.3.0-rc10; postkauz-rc10.exe: fehlt`. Alle übrigen Zeilen OK, INFO oder WARN, darunter INFO 0.13 mit „Felder fehlen: das Programm kennt sie nicht“, INFO 0.13b mit dem Wert von `command_timeout` und INFO 0.14 mit den Zahlen aus dem Audit. **WARN in 0.6b, 0.8, 0.9, 0.10, 0.12 oder 0.14 sind erlaubt**; Claude nennt sie. Ein weiterer FAIL (etwa 0.0a Pfad, 0.2b Prüfsumme, 0.5 Konten, 0.6 Aufgabe fehlt, 0.6b Sicherungsaufgabe): nicht tauschen, Claude meldet ihn. Danach `postkauz.exe version` ansehen: weiter rc10, die Aufgaben laufen unverändert. **Wahrscheinlichster Bedienfehler:** `-Tasks` ohne Anführungszeichen um die Liste (Namen mit Leerzeichen); dann FAIL 0.6.
7. **[Claude]** `-BackupTo` vorschlagen (empfohlen, ein Ordner auf einem verschlüsselten Datenträger wie in [betrieb.md](betrieb.md) 2.2). Default: mit Sicherung, einverstanden?

## 3. Lauf Teil A

**Im Hintergrund starten**, danach das Protokoll mitlesen, bis die Schlusszeile `D19: …` dasteht. Derselbe Benutzer wie der Dauerbetrieb; erhöht nur, wenn die Aufgaben „Mit höchsten Privilegien ausführen“ haben (0.0 nennt es):

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','C:\PostKauz\d19\abnahme_D19.ps1','-Exe','<Ordner des Programms>\postkauz.exe','-DataDir','<Datenordner>','-Config','<Datenordner>\config.toml','-NewExe','C:\PostKauz\d19\postkauz-windows-amd64.exe','-ExpectSha256','<SHA256 aus CHANGELOG, Abschnitt 0.3.0-rc11>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp','-BackupTo','<Sicherungsordner>'
```

Ohne Sicherung `'-BackupTo','<Sicherungsordner>'` weglassen (dann INFO 1.4). Mit Schritt 5 aus Abschnitt 2 zusätzlich `'-ExtractMessages','<id>,<id>'`. Anderer Beginn der Zählung im Audit: `'-AuditSince','<JJJJ-MM-TT>'`.

```powershell
Get-Content '<Ordner des Programms>\D19_windows.txt' -Wait
```

(In powershell-mcp, das erst am Ende eines Aufrufs ausgibt: statt `-Wait` wiederholt `Get-Content '<Ordner des Programms>\D19_windows.txt' -Tail 40` aufrufen, bis die Schlusszeile dasteht.) Bestanden ist Teil A nur mit der Schlusszeile `D19: <n> OK, 0 FAIL, <w> WARN, <s> SKIP`. Jedes WARN nennt Claude im Bericht. Danach die Claude-App neu starten (Rechtsklick auf das Claude-Symbol unten rechts → „Beenden“, dann wieder öffnen; der stdio-MCP läuft sonst mit `postkauz-rc10.exe` weiter).

### Harter Abbruch

Fenster oder Werkzeug beendet, PC neu gestartet, Skript ohne Schlusszeile: erst `postkauz.exe version` ansehen.

- **Teil A, meldet es rc10:** nichts getauscht. D19 ändert die Konfiguration nicht, es ist nichts zurückzunehmen. Die Aufgaben von Hand einschalten (Aufgabenplanung → Aufgabe → Rechtsklick → „Aktivieren“, dann „Ausführen“; für „audit export“ nur „Aktivieren“).
- **Teil A, meldet es rc11 oder fehlt `postkauz.exe`:** den Rückweg nach Abschnitt 6 laufen lassen (er prüft offene Aktionen mit rc11 und legt `postkauz-rc10.exe` zurück). Soll rc11 bleiben (Teil 3 war schon durch), stattdessen die Aufgaben von Hand einschalten; Default: Rückweg, der Betreiber entscheidet.
- **Teil B, während B.6** (Zeile `AUFGABEN AUS: …` mit „B.6 haelt die Aufgabe an“ ohne folgende Zeile `OK B.6i`): die genannte Aufgabe des Kontos von Hand einschalten (wie oben). Neben `<Datenordner>\config.toml` eine Datei `config.d19-b6-<GUID>.toml` löschen, falls sie liegt, und im `attach_dir` (aus `postkauz.exe doctor --json`) eine Datei `D19-probe-<Zeit>.bin`. Dann Abschnitt 7.
- **Teil B, sonst:** nur aufräumen nach Abschnitt 7 (die Probe-Entwürfe nennt `postkauz.exe draft list`, Betreff „D19 Probe …“ nur am Bildschirm).
- **Rückweg:** wie Teil A: meldet es rc10, Aufgaben von Hand ein; meldet es rc11, den Rückweg erneut starten; fehlt `postkauz.exe`, `postkauz-rc10.exe` nach `postkauz.exe` kopieren, `postkauz.exe doctor --data-dir <Datenordner> --config <Datenordner>\config.toml`, dann Aufgaben ein.

## 4. Erwartet (Teil A)

| Nr | erwartet |
|---|---|
| 0.0–0.9 | wie D18 (OK, INFO oder erlaubtes WARN); 0.7b nennt den Wert von `previous_copies` |
| 0.10, 0.10b | **neu (K-a):** INFO `extract_failed` je Konto aus `doctor --json` (rc10); 0.10b nur mit `-ExtractMessages` |
| 0.11, 0.11c | INFO: `pdftotext` laut `doctor --json` (setting, version, probe), `[extract]` steht in der Konfiguration (aus D18) |
| 0.12 | INFO `taken_over`/`missing` vor dem Anhalten (wie D18) |
| 0.13, 0.13b | **neu:** INFO gehaltene Entwürfe 0 (rc10 hält nicht; „Felder fehlen“), zurückgeholte Kopien; `[imap] command_timeout` (Wert oder „nicht gesetzt“) |
| 0.14 | **neu:** INFO Entwürfe mit Aufräum-Aktion `draft_update` seit `-AuditSince`, davon später `sent_by_human`, `copy_gone` (WARN, wenn das Audit nicht lesbar ist) |
| 1.0 | **neu (K-d):** INFO keine laufende Sicherung; sonst Wartezeit und OK, wenn sie endet; FAIL nach `-WaitBackupMinutes` (Abbruch vor dem Tausch) |
| 1.1–1.5 | wie D18; ein FAIL in 1.1 nennt eine laufende Sicherung beim Namen |
| 2.1–2.3 | OK wie D18 (rc11 läuft, `postkauz-rc10.exe` daneben, Schema 22, keine neue Warnung, `attach_guard`) |
| 2.5 | OK `pdftotext.probe ok` (wenn vorher ok), sonst INFO |
| 2.6, 2.7 | INFO `extract_failed` je Konto; **neu** gehaltene, überfällige Entwürfe, zurückgeholte Kopien vor dem ersten Lauf |
| 3.1, 3.3 | `sync -a <Konto> --json` je Konto wie D18 |
| 3.1b, 3.1c | INFO wie D18 (3.1c nur für `-ExtractMessages`) |
| 3.1e | INFO `extract_failed` nach dem ersten Lauf, Vergleich mit 2.6 |
| 3.1f | INFO `taken_over`/`missing`, Audit `moved`, **`restored`**, `taken_over` mit `edited_elsewhere` (kein Fehler) |
| 3.1g | **neu:** INFO gehaltene Entwürfe, überfällige, Entwürfe mit zurückgeholter Kopie (IDs; nur der Mensch entfernt sie) |
| 3.1h | **neu:** INFO je Konto `has:photo` und `has:attachment` (WARN, wenn die Suche nicht lesbar ist) |
| 3.2–3.7 | wie D18 |
| E.2 | Teil 3 nicht vollständig: FAIL |
| E.0d, E.0, E.0c | nach FAIL: zuerst keine offene Aktion `draft_update`/`draft_discard` (sonst je Konto ein vollständiger `sync` mit rc11, höchstens drei Durchgänge), dann rc10 zurück, Datenbank in Ordnung; sonst bleiben die Aufgaben aus (Zeile `AUFGABEN AUS`) |
| 4.1 bzw. E.1 | Aufgaben wieder an (wie D18); jeder Abbruch danach mit Zeile `AUFGABEN AUS` (N5) |
| Schluss | `Stand: … meldet 0.3.0-rc11; postkauz-rc10.exe: 0.3.0-rc10` und `D19: <n> OK, 0 FAIL, …` |

## 5. Teil B (eigenes Konto)

**Voraussetzungen:** Teil A bestanden, Claude-App neu gestartet, die Aufgaben laufen mit rc11. **Nur im eigenen Gmail-Konto des Betreibers**, nie im geteilten Postfach. Entwürfe nur an die eigene Adresse; **PostKauz sendet nichts** (in B.4 und B.5 sendet der Mensch im Webmail eine Mail an sich selbst).

- **`-AgentKeyFile <Datei>`** mit dem API-Schlüssel eines Agenten (`pk_key_…`, Rolle `assistant`, etwa der der Claude-App). B.1, B.2, B.4, B.5 und B.6 laufen damit über den MCP-Server wie bei einem Agenten (ohne die Datei: SKIP). B.3 läuft als Mensch an der CLI. **Schlüssel und Dateiname stehen nie im Protokoll.**
- **`-Tasks`** wie in Teil A (für B.6: das Skript sucht darin die Aufgabe, die das eigene Konto synct).
- **`-PhotoMessage <ID>`** (für B.3): die lokale ID einer Mail, die mit der Gmail-App ein Foto geschickt hat. Claude findet Kandidaten mit `postkauz.exe search "has:photo" -a <eigenes Konto> --json --fields id,date,has_attachments` (rc11; Betreff nur am Bildschirm mit `postkauz.exe show <id>`) und lässt den Betreiber wählen. Optional `-LogoMessage <ID>`: eine Mail, die nur ein Signatur-Logo hat.

Die Voraussetzungen prüft das Skript selbst (BV.1 bis BV.10):

| Nr | erwartet |
|---|---|
| BV.1 | OK: Programm meldet 0.3.0-rc11 |
| BV.2 | OK: `-SelfAccount` konfiguriert, eigene Adresse bekannt |
| BV.3 | OK: Ordner mit Rolle `drafts`, `trash` und `inbox` |
| BV.4 | OK: Agentenschlüssel da, MCP-Sitzung angemeldet |
| BV.5 | OK: `sync --watch` genau mit `-Exe` läuft für das Konto |
| BV.6 | OK: `[draft] previous_copies` nicht `keep` |
| BV.7 | INFO: Marke im Audit |
| BV.8 | **neu:** INFO `[delete] agent_may` laut `mail_get_policy` (`limits.delete_agent_may`). Bei `none`: B.4 und B.5 SKIP mit Grund, B.2 und B.9 verwerfen als Mensch an der CLI |
| BV.9 | **neu:** OK: in `-Tasks` steht die Aufgabe, die das Konto synct (mit `--all`: die Zeile sagt, dass während B.6 alle Konten ruhen). **Wahrscheinlichster Bedienfehler:** `-Tasks` vergessen (FAIL, Teil B beginnt nicht) |
| BV.10 | WARN nur bei unbekannten Namen in `-Steps` |

**Im Hintergrund starten** und mitlesen; die Zeilen „JETZT …“ kommen sonst erst nach Ablauf der Fristen an:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','C:\PostKauz\d19\abnahme_D19.ps1','-TeilB','-Exe','<Ordner des Programms>\postkauz.exe','-DataDir','<Datenordner>','-Config','<Datenordner>\config.toml','-SelfAccount','<eigenes Konto>','-AgentKeyFile','<Datei mit dem Agentenschlüssel>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-PhotoMessage','<ID>'
```

```powershell
Get-Content '<Ordner des Programms>\D19_teilB.txt' -Wait
```

(In powershell-mcp wiederholt `-Tail 40`, **mindestens alle 30 Sekunden**, solange ein Schritt auf einen Handgriff wartet.) Optional `'-LogoMessage','<ID>'`; B.5 nur mit `'-Steps','B.6,B.1,B.2,B.3,B.4,B.5'`. Einzelne Schritte wiederholen: `'-Steps','B.4'` (B.1 braucht dann die ganze Wartezeit selbst).

**Reihenfolge (fest im Skript):** **B.6** zuerst (hält die Aufgabe des Kontos kurz an; B.1 braucht sie danach für die Ablage am Zeitpunkt), dann **B.1** anstoßen (wartet 10 Minuten bis zum Zeitpunkt), **B.2 bis B.4** in dieser Wartezeit, danach der **Abschluss von B.1**, zuletzt B.5 (nur auf Wunsch) und **B.9** (Aufräumen, immer, auch nach einem Abbruch). Fristen wie D18: Ablage 12 min (`-WaitPushMinutes`), Handgriff samt Lauf 20 min (`-WaitEditMinutes`), Lauf über alle Ordner höchstens 5 min (`-WaitRunMinutes` 10 als Puffer), Papierkorb-Aktion 2 min (`-WaitCleanupMinutes`).

### B.6 Großer Entwurf mit der Standard-Schweigefrist (kein Handgriff)

Nur wenn `[imap] max_message_bytes` größer als die Nachricht und `[draft] max_attachment_bytes` groß genug ist (sonst SKIP mit Grund, wie D18 B.2).

1. B.6a (nur bei Fehler) `attach_dir`; **B.6b** INFO: Kopie der Konfiguration neben `config.toml` ohne `[imap] command_timeout` (oder: die Zeile fehlt schon, dann `config.toml` selbst).
2. Zeile `AUFGABEN AUS: Aufgabe <n> (Disabled). Grund: B.6 haelt die Aufgabe an, die das Konto synct …` (mit `sync --watch --all`: „waehrend B.6 ruht der Dauerbetrieb ALLER Konten“). **B.6c** OK: kein `sync` für das Konto läuft mehr.
3. **B.6d** OK: Entwurf mit einem Anhang von `-BigMB` (11) MB Zufallsdaten über MCP angelegt (Datei im `attach_dir`, danach gelöscht; Nachricht über 13 MB).
4. Das Skript ruft einmal `postkauz sync --account <Konto> --data-dir <Datenordner> --config <Kopie>` auf. **B.6e** OK: in diesem einen Lauf abgelegt (`remote pushed`, Audit `drafts.push` mit `appended`, kein `connection_failed`). **B.6f** OK: keine Meldung „watchdog closed the connection“. **B.6g** INFO: Dauer der Ablage laut Audit und des ganzen Laufs. **B.6h** OK: nie `taken_over`.
5. **B.6i** OK: die Aufgabe ist wieder an und ihr `sync --watch` läuft (vor B.1). **B.6j** OK: `policy_version` unverändert (N4: ist sie vorher nicht lesbar, nur WARN).

Frist: der Lauf dauert meist 1 bis 3 Minuten (Zeitgrenze 60 Minuten). Der Entwurf wird in B.9 verworfen. **Wahrscheinlichster Bedienfehler:** die angehaltene Aufgabe während B.6 von Hand wieder einschalten (dann scheitert der einmalige Lauf, weil schon ein `sync` läuft: B.6e FAIL); oder den Entwurf im Webmail öffnen (Gmail kann ihn neu speichern: B.6h FAIL).

### B.1 Vorlagedatum (kein Handgriff)

1. **B.1a/B.1b** OK: Entwurf mit `hold_until` = jetzt + 10 min über MCP; Ausgabe `remote: held`, `hold_until` (RFC 3339, UTC), `hold_by: key:<name>`, `remote_note` beginnt mit „held until “. **B.1c** OK: `draft list --json` und `draft show --json` zeigen `remote: held` mit `hold_until`.
2. **B.1d** OK: nach einem vollständigen Lauf (vor dem Zeitpunkt) weiter `held`, keine Kopie im Entwürfe-Ordner. Endet der Lauf erst nach dem Zeitpunkt, INFO „nicht prüfbar“ (der Abschluss zählt).
3. **Abschluss nach B.4:** **B.1e** OK: im Audit `drafts.hold_released` mit Ausgang `pushed` höchstens 12 Minuten nach `hold_until` (Zeitstempel aus dem Audit; OK auch, wenn die Prüfung später läuft). **B.1f** OK: `remote pushed`, Kopie im Spiegel des Entwürfe-Ordners, kein `hold_until` mehr.

Frist: 10 + 12 Minuten. **Wahrscheinlichster Bedienfehler:** den Entwurf vor dem Zeitpunkt im Webmail suchen und für fehlend halten (er liegt bis dahin nur in PostKauz; nichts tun), oder ihn nach dem Zeitpunkt im Webmail öffnen und ändern, bevor B.1f geprüft ist.

### B.2 Ablehnungsprobe (kein Handgriff)

**B.2a/B.2b** OK: Entwurf angelegt und abgelegt. **B.2c** OK: `mail_update_draft` mit `hold_until` in der Vergangenheit → Eingabefehler (`invalid_input`). **B.2d** OK: mit jetzt + 10 min → abgelehnt mit `copy_in_drafts`. **B.2e** OK: nichts geändert (gleiche UID, kein `hold_until`, Kopie weiter im Entwürfe-Ordner, keine Aktion). **B.2f** OK: `drafts.discard` (bei `[delete] agent_may = none` als Mensch: `draft discard <id>`), **B.2g** OK: Kopie im Papierkorb. **Wahrscheinlichster Bedienfehler:** den Entwurf zwischen B.2b und B.2e im Webmail öffnen (Gmail speichert ihn neu, neue UID: B.2e FAIL).

### B.3 Fotos (Mensch an der CLI, kein Handgriff)

**B.3a** OK: `show <ID> --json` → `has_photos: true`, mindestens ein Anhang mit `image: photo`. **B.3b** OK: `search "has:photo"` (im Verlauf der Nachricht) findet sie. **B.3c** OK: `has_attachments` wie vorher (show, Treffer und `has:attachment` stimmen überein). **B.3d** OK: `attach list --json` nennt je Anhang dasselbe `image`. **B.3e** mit `-LogoMessage`: OK `has_photos: false`, sonst **WARN** (Beleg für die Abgrenzung Foto/Logo); ohne den Parameter INFO. Ohne `-PhotoMessage`: SKIP. **Wahrscheinlichster Bedienfehler:** eine ID einer Mail, in der das Foto nur verlinkt ist oder die aus dem Webmail statt aus der Gmail-App kam (B.3a FAIL).

### B.4 Verlauf im Papierkorb und zurückgeholte Kopie (zwei Handgriffe, [Agent im Browser oder Mensch])

1. **JETZT (B.4a):** im Webmail eine kurze Mail mit dem Betreff **„D19 Probe B.4“** an die eigene Adresse senden (der Mensch sendet, nicht PostKauz) und diese Konversation **in den Papierkorb legen**. Frist 20 Minuten. Erwartet: **B.4b** OK (Betreff, Rolle `trash`). **Wahrscheinlichster Bedienfehler:** anderer Betreff (etwa „D19 Probe B4“) oder nur archiviert statt in den Papierkorb gelegt (B.4b FAIL).
2. **B.4c/B.4d** OK: Antwort-Entwurf über MCP; Warnung „Gmail may file the sent reply in the trash too“ und `thread_in_trash.original: true`. **B.4e** OK: Kopie der Antwort im Entwürfe-Ordner. Landet die Ablage gleich im Papierkorb (Gmail mit einer Konversation im Papierkorb; Vermutung aus A13), ist das ein **benannter WARN B.4e**, kein FAIL; B.4f bis B.4m entfallen dann.
3. **B.4f/B.4g** OK: `mail_update_draft` (ein Satz), neue Kopie. **B.4h/B.4hb** OK: Papierkorb-Aktion `draft_update` für die frühere Kopie, Kopie im Papierkorb (Frist 2 Minuten).
4. **JETZT (B.4i):** im Webmail den Papierkorb öffnen und die Konversation „D19 Probe B.4“ **in den Posteingang verschieben** (Gmail: Konversation markieren, „In Posteingang verschieben“). Nicht senden, nichts löschen. Frist 20 Minuten. Erwartet nach einem vollständigen Lauf: **B.4j** OK Warnung weg (kein `thread_in_trash`), **B.4l** OK `older_copy_uids` ohne die aktuelle `remote_uid`, **B.4k** OK: die frühere Kopie liegt wieder im Entwürfe-Ordner und steht als zurückgeholt in `drafts.get` (`restored_copy_uids`, `remote_note` „… came back from the trash in the mail client …“, Audit `drafts.remote_check` mit `restored`); kehrt sie nicht zurück, **INFO B.4k** (Beleg für B6) und B.4m entfällt. **B.4m** OK: nach einem weiteren Lauf liegt sie **noch** da, keine neue Papierkorb-Aktion für sie. **Wahrscheinlichster Bedienfehler:** die Konversation im Papierkorb **endgültig gelöscht** statt verschoben (dann INFO B.4k, nicht wiederholbar ohne neue Mail), oder nur geöffnet und nicht verschoben (B.4j FAIL „Warnung noch da“).

### B.5 Antwort im Webmail senden (optional, nur mit `-Steps … B.5`)

**JETZT (B.5a):** Mail „D19 Probe B.5“ an die eigene Adresse senden (bleibt im Posteingang). Das Skript legt einen Antwort-Entwurf an und ändert ihn (frühere Kopie → Papierkorb). **JETZT (B.5d):** im Webmail den Entwurf „Re: D19 Probe B.5“ öffnen und **senden** (der Mensch sendet). **B.5e** INFO nach einem vollständigen Lauf: Stand des Entwurfs (`sent_by_human`?), Rollen der gesendeten Antwort (Gesendet?), Rollen des Originals (noch Posteingang?). Nur Messung für B5, nie ein FAIL. **Wahrscheinlichster Bedienfehler:** eine neue Mail statt der Antwort gesendet (dann bleibt der Entwurf offen; B.9 verwirft ihn).

### B.9 Aufräumen (immer, in `finally`)

Das Skript verwirft jeden noch offenen Probe-Entwurf, auch gehaltene und solche mit `missing`: über MCP, wenn der Agent den Papierkorb darf und die MCP-Sitzung lebt, sonst **als Mensch an der CLI** (`draft discard <id>`). Die Liste aller Probe-Entwürfe mit Stand vorher und nachher steht **immer** im Protokoll (INFO B.9), auch nach einem Abbruch. B.9b nennt, was offen bleibt; B.9c nennt den Entwurf aus B.4, dessen zurückgeholte Kopie nur der Mensch entfernt.

## 6. Rückweg (nur bei Problemen)

**Im Hintergrund starten** und `D19_windows.txt` mitlesen (wie Abschnitt 3):

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','C:\PostKauz\d19\abnahme_D19.ps1','-Rueckweg','-Exe','<Ordner des Programms>\postkauz.exe','-DataDir','<Datenordner>','-Config','<Datenordner>\config.toml','-NewExe','C:\PostKauz\d19\postkauz-windows-amd64.exe','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp'
```

Nach [betrieb.md](betrieb.md) 1.7e (kein Schema-Upgrade, keine neue Herkunft einer Aktion):

- **R.0j** INFO: Zahl der gehaltenen Entwürfe („das alte Programm legt sie beim ersten Lauf ab“: es kennt `draft_hold/…` nicht; nicht gefährlich, nur zu früh). **R.0l** INFO: Entwürfe mit zurückgeholter Kopie (rc10 kennt `draft_restored/…` nicht und legt sie wieder in den Papierkorb, B6; beide Vermerke lässt es liegen). **R.0k** INFO: ob `[imap] command_timeout` gesetzt ist („0.3.0-rc10 braucht für große Entwürfe etwa 3 min“).
- **R.0h** `accounts list` mit rc10 direkt mit `<Datenordner>\config.toml` (rc10 kennt `[extract]`; keine temporäre Konfiguration, R.0h2 aus D18 entfällt).
- **R.0m** laufende Sicherung abwarten (K-d). **R.1** Aufgaben anhalten (W3 bei FAIL). **R.2** wie D18: keine Aktion `draft_update`/`draft_discard` offen (sonst je Konto ein vollständiger `sync` mit rc11, höchstens drei Durchgänge). Dann rc10 an seinen Platz (R.3), `doctor` (R.4), ein Lauf (R.5), R.6 INFO, Aufgaben an (R.7; scheitert das, Zeile `AUFGABEN AUS`).

Ein veralteter `draft_hold/…` an einem inzwischen abgelegten Entwurf gilt nach dem nächsten Tausch vorwärts nicht.

**Von Hand (ohne Skript):** Aufgaben anhalten, mit rc11 offene Aktionen prüfen ([betrieb.md](betrieb.md) 1.7c), `postkauz-rc10.exe` an die Stelle von `postkauz.exe`, `postkauz.exe doctor --data-dir <Datenordner> --config <Datenordner>\config.toml`, Aufgaben starten. `[imap] command_timeout = "3m"` stehen lassen (rc10 braucht es für große Entwürfe).

## 7. Aufräumen nach Teil B (Mensch)

1. **Probe-Mails im Webmail löschen:** die Konversationen „D19 Probe B.4“ und (wenn B.5 lief) „D19 Probe B.5“ im Webmail in den Papierkorb legen. PostKauz löscht keine Mails.
2. **Zurückgeholte frühere Kopie aus B.4** (Zeile B.9c nennt den Entwurf `<id>`): zuerst ansehen, dann entfernen (übt A13 Teil 3 (b)):

   ```powershell
   postkauz.exe draft cleanup <id> --dry-run --data-dir <Datenordner> --config <Datenordner>\config.toml
   postkauz.exe draft cleanup <id> --data-dir <Datenordner> --config <Datenordner>\config.toml
   ```

   Erwartet: der Trockenlauf nennt eine Kopie, der zweite Aufruf legt eine Papierkorb-Aktion an; nach dem nächsten Lauf ist die Kopie im Papierkorb und `doctor --json` nennt den Entwurf nicht mehr unter `draft_copies_restored`.
3. **Bleibt ein Probe-Entwurf offen** (Zeile B.9b): im Webmail die Fassung „D19 Probe …“ löschen und `postkauz.exe draft discard <id>` (oder `draft abandon <id>`, wenn `discard` mit `copy_changed` ablehnt).
4. **Nach der Abnahme D19** (Entscheid des Betreibers): die Zeile `command_timeout = "3m"` in `<Datenordner>\config.toml` herausnehmen ([betrieb.md](betrieb.md) 1.7e). Default: herausnehmen, einverstanden?

## 8. Wenn etwas FAIL ist

- **Vor dem Tausch** (Teil 0, Teil 1, auch 1.0 wegen einer laufenden Sicherung): nichts geändert; Claude meldet die Zeile.
- **Nach dem Tausch:** E.0d führt nach einem FAIL je Konto einen **vollständigen `sync` mit dem neuen Programm** aus (mit Versanderkennung; er kann also auch Entwürfe als gesendet schließen), solange eine Aktion der Herkunft `draft_update`/`draft_discard` offen ist, höchstens drei Durchgänge. Danach legt E.0 rc10 zurück, E.0c prüft die Datenbank, die Aufgaben laufen mit rc10.
- **Aufgaben bleiben aus** (Zeile `AUFGABEN AUS: …`, W1/N5): **Default:** nicht von Hand einschalten. Claude meldet den Stand (die Zeile nennt den Zustand jeder Aufgabe und was `postkauz.exe` meldet); der Betreiber entscheidet, ob rc11 bleibt (dann die Aufgaben einschalten) oder der Rückweg nach Abschnitt 6 läuft bzw. von Hand fertig gemacht wird. **Ausnahme B.6:** Steht in der Zeile „B.6 haelt die Aufgabe an“ und folgt FAIL B.6i/B.6z, die genannte Aufgabe von Hand einschalten (rc11 bleibt, nichts getauscht).
- **Teil B:** Ein FAIL in B.4 ist meist ein Bedienfehler (die Zeile sagt es); wiederholen mit `-Steps B.4` (mit einer neuen Probe-Mail). Ein FAIL in B.1e ohne Bedienfehler ist ein Programmfehler (Claude prüft `draft show <id> --json`: `remote`, `push_hold`, und das Audit `drafts.hold_released`). Ein FAIL in B.6e/B.6f ohne Bedienfehler ist ein Programmfehler am Watchdog (Claude prüft `remote_note` auf „the last attempt to store it in the Drafts folder failed at …“ und das Audit `drafts.push` mit `connection_failed`); die Zeile `command_timeout` bleibt dann stehen.

## 9. Was aus den Gegenprüfungen umgesetzt ist

- **Aus D18 übernommen:** **W1** (Zeile `AUFGABEN AUS: …` mit Aufgaben, Grund und Default; jetzt mit dem Zustand jeder Aufgabe), **W2** (alle Kontonamen aus `accounts list` vor der ersten Protokollzeile, in jedem Modus), **W3** (FAIL in R.1 ohne Tausch → Aufgaben wie in 1.1 wieder an); Start im Hintergrund, Abschnitt „Harter Abbruch“ (Abschnitt 3), Parser-Probe und Lesetest als feste Schritte.
- **Muster „B.4 vor B.3“** (Gegenprüfung des Skripts D18: eine Beobachtung vor dem Schritt, der ihre Grundlage ändert): Teil A liest die Zählungen (0.13, 2.7) vor dem ersten Lauf; B.4m prüft „noch da“ vor dem Aufräumen in B.9; B.1d prüft „keine Kopie“ vor B.2, der Abschluss von B.1 liest die Zeit aus dem Audit.
- **K-a bis K-f** (Gegenprüfung des Skripts D17, an D18 nachgesehen):
  - **K-a** Zähler vor und nach dem Tausch nur aus `doctor --json` (0.10, 2.6, 3.1e; Funktion `Get-FailedFromDoctor`); `attach list` nur für `-ExtractMessages` (`Measure-ExtractMessages`, 0.10b/3.1c).
  - **K-b** E.0d: vollständiger `sync` je Konto mit dem neuen Programm, mit Versanderkennung (Abschnitt 8; `Clear-DraftActions`).
  - **K-c** B.9 in `finally`, bei totem MCP oder `[delete] agent_may = none` als Mensch (`draft discard <id>`), Liste der Probe-Entwürfe immer im Protokoll (`Invoke-B9`, `Invoke-DraftClose -Human`).
  - **K-d** laufender `postkauz backup` erkannt, benannt, bis `-WaitBackupMinutes` abgewartet, sonst Abbruch vor dem Tausch (1.0, R.0m; `Wait-NoBackup`; Hinweis in 1.1).
  - **K-e** nur Platzhalter (`<Datenordner>`, `<Datenordner>\config.toml`) in dieser Anleitung und in den Beispielen des Skripts.
  - **K-f** „höchstens drei Durchgänge“ wie der Code (R.2, E.0d).
- **Restfunde der Nachprüfung von A12 (B9):**
  - **N1** Vorab-Lesen der Kontonamen erst, wenn `-DataDir` ein Ordner und `-Config` eine Datei ist (Start des Skripts).
  - **N2** keine Texte „rc9 kennt sie nicht“; die Herkünfte `draft_update`/`draft_discard` kennt jedes Programm ab 0.3.0-rc9, die Prüfung bleibt nach 1.7c/1.7e.
  - **N3** betrifft die Doku (Entschiedene Frage 92), nicht dieses Skript.
  - **N4** `policy_version` vor und nach B.6 (der einzigen temporären Konfiguration; R.0h2 entfällt, weil rc10 `[extract]` kennt): vorher ≤ 0 nur WARN, FAIL nur bei einem Wert > 0, der sich ändert (B.6j).
  - **N5** jeder Abbruch nach 4.1 schreibt die Zeile `AUFGABEN AUS` (auch E.1 mit rc10 gescheitert, Fehler im Rückweg nach 4.1; ebenso R.7 und E.1 im Rückweg).
  - **N6, N8** betreffen den Code (A13 Teil 0 (c)).
  - **N7** je Fehler eine FAIL-Zeile: D19 fasst `[extract]` nicht an, der Fall aus D18 (`Clear-ExtractConfig` und „altes Programm NICHT zurückgelegt“) entfällt.
- **Nur auf dem Büro-PC prüfbar:** Parser-Probe, Lesetest, alle Aufrufe von PowerShell 5.1 (Aufgabenplanung, Prozessliste, `Start-Process`), das Erkennen der Aufgabe des Kontos in B.6 (Aktion oder Skript mit `-a`/`--account`/`-Konto` bzw. `--all`), das Verhalten von Gmail in B.4 (Ablage bei einer Konversation im Papierkorb, Zurückholen der früheren Kopie) und die Handgriffe im Webmail.
