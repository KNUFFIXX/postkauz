# Abnahme D21: Umstellung auf 0.3.0-rc13 (A15 „Alltag 8: Zeiten mit Ortsbezug, Doppelzeile bei eigenen gesendeten Mails, Restfunde aus A14“)

Stand: 07.12.2026 (Auftrag [A15](../auftraege/A15_alltag8.md), Teil 3). Skript: [abnahme_D21.ps1](abnahme_D21.ps1) (Tausch, zwei Läufe und Rückweg nach dem Muster von [D20](abnahme_D20.md); die Funde aus den Gegenprüfungen von A14 und der Abnahme D20 sind behoben, Abschnitt 9; Teil B neu). D20 bleibt als Protokoll unverändert. Programm: Build **0.3.0-rc13**, `postkauz-windows-amd64.exe`.

**SHA256 (postkauz-windows-amd64.exe):** `<SHA256 aus CHANGELOG, Abschnitt 0.3.0-rc13>` (Platzhalter; der Wert steht nach dem Build im CHANGELOG und in `SHA256SUMS` neben dem Programm, für `-ExpectSha256`). Claude nimmt den Wert aus dem CHANGELOG, nie aus dem Gedächtnis.

> **Hinweis:** Das Skript ist auf dem Entwicklungsrechner (Container) **nicht** mit PowerShell gelaufen (kein `pwsh`, kein Zugang zu einer Quelle dafür). Geprüft sind dort nur mit einem Prüfskript: reines ASCII, UTF-8 mit BOM, CRLF in jeder Zeile, ausgeglichene Klammern außerhalb von Zeichenketten und Kommentaren, jede aufgerufene Funktion ist definiert oder ein Cmdlet, keine Syntax nur für PowerShell 7 (`??`, `?.`, `&&`, `||`, `-Parallel`). Die **Parser-Probe** (Abschnitt 2, Schritt 2) und der **Lesetest** (Abschnitt 2, Schritt 7) auf dem Büro-PC sind deshalb **feste Schritte vor dem Tausch**.

**Zielumgebung:** Windows PowerShell 5.1 auf dem Büro-PC (wie D20). Claude startet die Aufrufe aus powershell-mcp: Das Werkzeug liefert Ausgaben erst am Ende eines Aufrufs, hat eine Zeitgrenze und läuft erhöht. Deshalb laufen Teil A, Teil B und der Rückweg **im Hintergrund** (Abschnitte 3, 5, 6), und Claude liest die Protokolldatei mit. Nur Parser-Probe und Lesetest laufen kurz im Vordergrund. Die Handgriffe in Teil B macht der Mensch oder, im Webmail, ein Agent im Browser. **In D21 wird nichts gesendet**, auch nicht vom Menschen.

**Worum es geht:** Der Dauerbetrieb läuft mit 0.3.0-rc12 (seit D20). D21 stellt ihn auf 0.3.0-rc13 um und prüft A15 am echten Postfach:

1. **Teil A:** Tausch ohne Migration (Schema bleibt 22), **keine Änderung der Konfiguration**, zwei vollständige Läufe. Neu: 0.15 `[output] time_zone` vor dem Tausch (muss fehlen), 2.9 die Zeitzone, mit der rc13 ausgibt, 0.16 `duplicate_groups` schon vor dem Tausch, 3.1i erst nach dem Wiedereinschalten der Aufgaben (W1), 3.1j prüft `sent_detected_by` (K2).
2. **Teil B:** B.1 Zeitzone der Ausgaben (temporäre Konfiguration, ohne Handgriff), B.2 Stern an einer aus einem PostKauz-Entwurf gesendeten Mail weg und wieder (keine Doppelzeile), B.3 Entwurf in Thunderbird löschen (`copy_trashed` am echten Postfach). Entwürfe nur an die eigene Adresse, **niemand sendet**.
3. **Rückweg** (nur bei Problemen): nach [betrieb.md](betrieb.md) 1.7g.
4. **Nach der Abnahme:** Zeitzone einschalten (Abschnitt 10), nur nach Freigabe des Betreibers.

### Ankündigung: Was der erste Lauf mit rc13 tut

- **Zeitzone (Teil 1).** Ohne `[output] time_zone` gibt rc13 Byte für Byte wie rc12 aus (UTC mit `Z`). Erst Abschnitt 10 schaltet die Zone ein.
- **Keine Doppelzeile bei eigenen gesendeten Mails (Teil 2).** Eine aus einem PostKauz-Entwurf gesendete Mail bekommt nach „Stern weg und neu“ keine zweite Zeile mehr. Vorhandene Doppelzeilen bleiben (`duplicate_groups` zählt sie, kein Fehler).
- **`copy_trashed` öfter gesperrt (Teil 0 (b)).** Ein abgebrochener `messages.trash` (Ziel ohne Ergebnis oder `not_found`) schließt einen Entwurf nicht mehr mittelbar.
- **Kein Fehler mehr, wenn nur `similar_sent` scheitert (Teil 0 (c)).** Dann ein Eintrag im Log `similar_sent check failed` (Entwurfs-ID, Fehlerart).

**Dauer:** Teil A etwa 25 bis 45 Minuten (zwei Läufe, das Audit seit `-AuditSince`, 75 Sekunden Wartezeit in 1.1b; 3.1i liest nach dem Wiedereinschalten je Konto bis zu 100 Entwürfe, die Aufgaben laufen dabei; mit `-BackupTo` länger; eine laufende Sicherung kann bis zu 30 Minuten dazukommen). Teil B etwa 40 bis 70 Minuten, davon drei Handgriffe mit je bis zu 20 Minuten Frist.

## Arbeitsteilung

- **[Claude]** kopiert Programm, `SHA256SUMS` und Skript auf den Büro-PC, macht Parser-Probe und Lesetest, startet das Skript im Hintergrund und liest das Protokoll mit. Bei jeder Zeile „JETZT …“ sagt Claude, was zu tun ist; in B.2 legt Claude nach dem Handgriff die Bestätigungsdatei an (Abschnitt 5).
- **[Betreiber]** gibt den Tausch frei, wählt für B.2 einen Entwurf (`-StarSentDraft`), startet nach Teil A die Claude-App neu und löscht in B.3 den Entwurf T in Thunderbird.
- **[Agent im Browser oder Mensch]** macht in B.2 die Handgriffe im Webmail (nur Stern setzen und entfernen, nichts senden).

## 1. Was das Skript tut und was nicht (Unterschiede zu D20)

- **Versionen:** `-ExpectVersion 0.3.0-rc13`, `-OldVersion 0.3.0-rc12`; das alte Programm wird `postkauz-rc12.exe`. `-AuditSince` Standard 2026-12-04 (Beginn von rc12).
- **Keine Änderung der echten Konfiguration.** Nur B.1 legt eine temporäre Kopie **neben** `config.toml` an (`config.d21-B1-<GUID>.toml`, mit `[output] time_zone = "Europe/Berlin"`), nutzt sie für zwei lesende Aufrufe und löscht sie mit Nachprüfung (`Remove-CheckedFile`/`Remove-TempConfig`, S2). B.9 räumt sie weg, falls B.1 abbrach.
- **Entfallen aus D20:** B.1 (Senden einer Probe-Mail), B.4, die Parameter `-StarMessage`. Neu: `-StarSentDraft <ID>`.
- **Teil B hält keine Aufgabe an.** BV.9 prüft trotzdem, dass `-Tasks` die Aufgabe des eigenen Kontos nennt.
- **Neu in Teil A (INFO, wenn nicht anders gesagt):**
  - **0.15** die Zeile `[output] time_zone`: „nicht gesetzt“ (INFO) oder **FAIL**, wenn gesetzt (rc12 startet damit nicht; nichts geändert).
  - **0.16** `duplicate_groups` vor dem Tausch (rc12 kennt das Feld). Zum Vergleich D20: Konto 1: 6, Konto 2: 0, Konto 3: 0.
  - **2.9** die Zeitzone, mit der rc13 ausgibt (`output_time_zone` aus `doctor --json`; ohne Schlüssel „UTC“).
  - **3.1i** nach **4.1** (Aufgaben wieder an), nicht mehr in Teil 3 (W1): Altfälle von B1 im Bestand, je Konto höchstens 100 Entwürfe `sent_by_human`; nur INFO oder WARN, nie FAIL; ohne 4.1 **SKIP** „Aufgaben nicht wieder an“. **3.1j** WARN, wenn kein gelesener Entwurf `sent_detected_by` nennt (K2).
  - **3.2b/3.4b** INFO: nach der Marke angelegte und schon geschlossene Entwürfe (eine andere Agenten-Sitzung; K7). Vorher FAIL.
- **Unverändert aus D20:** S1 bis S4, `-Exe`, `-DataDir`, `-Config` Pflicht ohne Standard, `-Tasks` Pflicht (ohne Sicherungsaufgabe), PATH der geplanten Aufgaben, laufende Sicherung abwarten (K-d), Anhalten mit 75 s Wartezeit (1.1b), Umbenennen statt Überschreiben mit `-KeepStdioMcp`, Sicherung mit `-BackupTo`, Strg+C im Abschluss aus, Zeile `AUFGABEN AUS` (W1/N5), E.0d/R.2 mit höchstens drei Durchgängen, Protokoll ohne Namen (Konten als „Konto <n>“, Aufgaben als „Aufgabe <n>“), Pfade nur als Platzhalter (neu dazu `<pdftotext>` und `<Ordner von pdftotext>`, K6).

## 2. Vorbereitung

1. **[Claude]** Ordner `C:\PostKauz\d21` anlegen, darin `postkauz-windows-amd64.exe` (Build 0.3.0-rc13, nicht umbenennen), `SHA256SUMS` und `abnahme_D21.ps1`.
2. **[Claude] Parser-Probe** (fester Schritt, Pflicht); erwartet ist eine **leere** Ausgabe:

   ```powershell
   $e = $null; [void][System.Management.Automation.Language.Parser]::ParseFile('C:\PostKauz\d21\abnahme_D21.ps1', [ref]$null, [ref]$e); $e
   ```

   Steht dort etwas, nicht weitermachen; Claude meldet Zeile und Meldung. **Wahrscheinlichster Bedienfehler:** die Datei beim Kopieren umkodiert (dann Meldungen schon in den ersten Zeilen); neu kopieren, nicht von Hand ändern.
3. **[Claude]** Konten und Aufgaben wie in D20 nennen lassen und zeigen: die Konten aus `postkauz.exe accounts list`, die Aufgaben aus der Aufgabenplanung (je Konto `sync --watch`, `mcp --http`, `audit export`; **ohne** die Sicherungsaufgabe). Dazu die Pfade `<Ordner des Programms>`, `<Datenordner>`, `<Datenordner>\config.toml`, `<Sicherungsordner>` (Platzhalter; ein falscher Pfad fällt in 0.0a auf, dann ändert das Skript nichts).
4. **[Claude]** prüfen, ob gerade eine Sicherung läuft (`Get-CimInstance Win32_Process -Filter "Name LIKE 'postkauz%'" | Select-Object ProcessId, CommandLine`, Zeile mit `backup`). Läuft eine, Teil A erst danach starten. In `<Datenordner>\config.toml` darf **kein** Abschnitt `[output]` stehen (sonst FAIL 0.15).
5. **[Claude] K7:** Während Teil A legt **keine andere Agenten-Sitzung** Entwürfe an oder schließt welche (andere Claude-Fenster mit PostKauz ruhen lassen). Passiert es doch, nennt 3.2b/3.4b die Entwürfe als INFO.
6. **[Claude], optional:** `-ExtractMessages <id>,<id>` wie in D20.
7. **[Claude] Lesetest (fester Schritt vor dem Tausch, kurz im Vordergrund):** derselbe Aufruf wie in Abschnitt 3, aber mit `-OldVersion 0.0.0-probe` und eigener Protokolldatei:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File 'C:\PostKauz\d21\abnahme_D21.ps1' -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe 'C:\PostKauz\d21\postkauz-windows-amd64.exe' -ExpectSha256 '<SHA256 aus CHANGELOG, Abschnitt 0.3.0-rc13>' -Accounts <konto1>,<konto2>,<konto3> -Tasks "<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile 'C:\PostKauz\d21\D21_lesetest.txt'
   ```

   Erwartet in `C:\PostKauz\d21\D21_lesetest.txt`: **genau zwei FAIL** (0.4: altes Programm meldet nicht `0.0.0-probe`; E.2: Teil 3 lief nicht), die Zeilen `Abbruch: Voraussetzungen fehlen; nichts geaendert` und `Ergebnis: nichts geaendert (…)`, danach als **vorletzte** Zeile `Stand: <Programm> meldet 0.3.0-rc12; postkauz-rc12.exe: fehlt` und als **letzte** `D21: <n> OK, 2 FAIL, <w> WARN, <s> SKIP` (K10). Die Kopfzeile lautet `Programm: <Programm>; Daten: <Datenordner>; Konfiguration: <Konfiguration> (…)`; **kein** echter Pfad im Protokoll (S4, K6; Claude sieht nach). Alle übrigen Zeilen OK, INFO oder WARN, darunter INFO 0.6d (davon laufend: 0), INFO 0.15 „nicht gesetzt“ und INFO 0.16 mit der Zahl der Doppelgruppen. **WARN in 0.6b, 0.6d, 0.8, 0.9, 0.10, 0.12 oder 0.14 sind erlaubt**; Claude nennt sie. Ein weiterer FAIL (etwa 0.0a Pfad, 0.2b Prüfsumme, 0.5 Konten, 0.6 Aufgabe fehlt, 0.6b Sicherungsaufgabe, 0.6d eine Aufgabe außerhalb von `-Tasks` läuft, 0.15 `time_zone` gesetzt): nicht tauschen, Claude meldet ihn. Danach `postkauz.exe version` ansehen: weiter rc12, die Aufgaben laufen unverändert. **Wahrscheinlichster Bedienfehler:** `-Tasks` ohne Anführungszeichen um die Liste (Namen mit Leerzeichen); dann FAIL 0.6, oder eine Aufgabe fehlt in `-Tasks` und läuft gerade (FAIL 0.6d).
8. **[Claude]** `-BackupTo` vorschlagen (empfohlen, ein Ordner auf einem verschlüsselten Datenträger wie in [betrieb.md](betrieb.md) 2.2). Default: mit Sicherung, einverstanden?

## 3. Lauf Teil A

**Im Hintergrund starten**, danach das Protokoll mitlesen, bis die Schlusszeile `D21: …` dasteht. Derselbe Benutzer wie der Dauerbetrieb; erhöht nur, wenn die Aufgaben „Mit höchsten Privilegien ausführen“ haben (0.0 nennt es). **K4:** In `Start-Process` setzt PowerShell 5.1 keine Anführungszeichen; deshalb steht **jeder Pfadwert** als `'"…"'` da (ein Pfad mit Leerzeichen zerfiele sonst):

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d21\abnahme_D21.ps1"','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d21\postkauz-windows-amd64.exe"','-ExpectSha256','<SHA256 aus CHANGELOG, Abschnitt 0.3.0-rc13>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp','-BackupTo','"<Sicherungsordner>"'
```

Ohne Sicherung `'-BackupTo','"<Sicherungsordner>"'` weglassen (dann INFO 1.4). Mit Schritt 6 aus Abschnitt 2 zusätzlich `'-ExtractMessages','<id>,<id>'`. Anderer Beginn der Zählung im Audit: `'-AuditSince','<JJJJ-MM-TT>'` (Standard 2026-12-04, Beginn von rc12).

```powershell
Get-Content '<Ordner des Programms>\D21_windows.txt' -Wait
```

(In powershell-mcp, das erst am Ende eines Aufrufs ausgibt: statt `-Wait` wiederholt `Get-Content '<Ordner des Programms>\D21_windows.txt' -Tail 40` aufrufen, bis die Schlusszeile dasteht.) Bestanden ist Teil A nur mit den beiden letzten Zeilen `Stand: <Programm> meldet 0.3.0-rc13; postkauz-rc12.exe: 0.3.0-rc12` und `D21: <n> OK, 0 FAIL, <w> WARN, <s> SKIP` (K10). Jedes WARN nennt Claude im Bericht. Danach die **Claude-App neu starten** (Rechtsklick auf das Claude-Symbol unten rechts → „Beenden“, dann wieder öffnen; der stdio-MCP läuft sonst mit `postkauz-rc12.exe` weiter; BV.11 prüft es, K11).

### Harter Abbruch

Fenster oder Werkzeug beendet, PC neu gestartet, Skript ohne Schlusszeile: erst `postkauz.exe version` ansehen.

- **Teil A, meldet es rc12:** nichts getauscht. D21 ändert die Konfiguration nicht, es ist nichts zurückzunehmen. Die Aufgaben von Hand einschalten (Aufgabenplanung → Aufgabe → Rechtsklick → „Aktivieren“, dann „Ausführen“; für „audit export“ nur „Aktivieren“). **Vor „Ausführen“** die Prozessliste ansehen (betrieb.md 1.4; auch `powershell.exe` mit einem Hilfsskript der Aufgaben), nicht die Spalte „Status“: Ein `sync --watch` ohne Elternprozess läuft auch bei „Deaktiviert“ weiter. Läuft noch einer, nur „Aktivieren“ und weiter nach Abschnitt 8, Ausnahme K5; eine nur aktivierte Aufgabe läuft noch nicht.
- **Teil A, steht im Protokoll die Schlusszeile von 4.1 „je Konto laeuft ein sync --watch …“ auf OK und keine Zeile 4.1 auf FAIL:** kein Rückweg; der Dauerbetrieb läuft mit rc13, es fehlt nur 3.1i.
- **Teil A, meldet es rc13 (ohne diese Schlusszeile) oder fehlt `postkauz.exe`:** den Rückweg nach Abschnitt 6 laufen lassen (er prüft offene Aktionen mit rc13 und legt `postkauz-rc12.exe` zurück). Soll rc13 bleiben (Teil 3 war schon durch), stattdessen die Aufgaben von Hand einschalten; Default: Rückweg, der Betreiber entscheidet.
- **Teil B:** Teil B hält keine Aufgabe an. Liegt neben `config.toml` noch eine Datei `config.d21-B1-….toml`, löschen (die echte `config.toml` bleibt). Liegt im Ordner der Protokolldatei noch `D21_B2_erledigt.txt`, löschen. Hatte B.2 den Stern schon gesetzt, im Webmail an der Mail den Stern entfernen. Den Probe-Entwurf T nennt `postkauz.exe draft list` (Betreff „D21 Probe B.3 …“ nur am Bildschirm); aufräumen nach Abschnitt 7.
- **Rückweg:** wie Teil A: meldet es rc12, Aufgaben von Hand ein; meldet es rc13, den Rückweg erneut starten; fehlt `postkauz.exe`, `postkauz-rc12.exe` nach `postkauz.exe` kopieren, `postkauz.exe doctor --data-dir <Datenordner> --config <Datenordner>\config.toml`, dann Aufgaben ein.

## 4. Erwartet (Teil A)

| Nr | erwartet |
|---|---|
| 0.0–0.14 | wie D20 (OK, INFO oder erlaubtes WARN; 0.6d FAIL, wenn eine Aufgabe außerhalb von `-Tasks` läuft) |
| 0.11, 2.5 | wie D20; der Pfad von `pdftotext` steht nur als `<pdftotext>` bzw. `<Ordner von pdftotext>` im Protokoll (K6) |
| 0.15 | INFO `[output] time_zone` „nicht gesetzt“; **FAIL**, wenn gesetzt (rc12 startet damit nicht; nichts geändert) |
| 0.16 | INFO `duplicate_groups` vor dem Tausch (rc12); D20 zum Vergleich: Konto 1: 6, Konto 2: 0, Konto 3: 0 |
| 1.0–1.5 | wie D20 |
| 2.1–2.8 | wie D20 (rc13 läuft, `postkauz-rc12.exe` daneben, Schema 22, keine neue Warnung, `attach_guard`, pdftotext, Zähler, `duplicate_groups`) |
| 2.9 | **neu:** INFO Zeitzone der Ausgaben laut `doctor --json` (ohne Schlüssel „UTC (ohne Schluessel, wie bisher)“) |
| 3.1, 3.3 | wie D20 (S1: Exit 0 und das erwartete Ereignis dieses Laufs) |
| 3.1b–3.1h | INFO wie D20 |
| 3.2, 3.4 | wie D20; **3.2b/3.4b** neu INFO für nach der Marke angelegte und geschlossene Entwürfe (K7), vorher FAIL |
| 3.3c, 3.4c, 3.5–3.7 | wie D20 |
| E.2 | Teil 3 nicht vollständig: FAIL |
| E.0d, E.0, E.0c | wie D20 (rc12 zurück nach einem FAIL) |
| 4.1 bzw. E.1 | Aufgaben wieder an; **K5:** schlug in 1.1 die zweite Prüfung auf fremde Aufgaben an, wartet E.1 einmal bis zu 60 s auf das Ende der alten Prozesse und startet dann alle Aufgaben; läuft danach noch einer, INFO „nur aktiviert, nicht gestartet“, FAIL (nennt Art und PID der Prozesse) und `AUFGABEN AUS`; weiter nach Abschnitt 8, Ausnahme K5 |
| 3.1i | **nach 4.1** (W1): INFO Altfälle B1 im Bestand je Konto (höchstens 100 Entwürfe `sent_by_human`); WARN, wenn ein Konto nicht lesbar ist oder die Zählung abbricht; **nie FAIL**. Ohne erfolgreiches 4.1: SKIP „Aufgaben nicht wieder an“ |
| 3.1j | **neu (K2):** INFO „mit `sent_detected_by`: <n> von <m>“; WARN, wenn kein gelesener Entwurf es nennt |
| Schluss | vorletzte Zeile `Stand: <Programm> meldet 0.3.0-rc13; postkauz-rc12.exe: 0.3.0-rc12`, letzte Zeile `D21: <n> OK, 0 FAIL, …` |

## 5. Teil B (eigenes Konto)

**Voraussetzungen:** Teil A bestanden, Claude-App neu gestartet, die Aufgaben laufen mit rc13. **Nur im eigenen Gmail-Konto des Betreibers**, nie im geteilten Postfach. Entwürfe nur an die eigene Adresse; **in D21 sendet niemand etwas** (PostKauz nicht, der Agent nicht, der Mensch nicht). **K8:** Die Probe-Entwürfe und ihre Unterhaltungen bis zum Ende von B.9 **nicht öffnen** (weder im Webmail noch in Thunderbird); Öffnen kann einen Entwurf neu speichern (`taken_over`). **X2 (allgemein):** Ob eine Mail gesendet ist, zeigt der Ordner „Gesendet“ bzw. das Protokoll, nie das Schreibfenster (es bleibt nach dem Senden mit gesperrtem Knopf stehen).

- **`-AgentKeyFile <Datei>`** mit dem API-Schlüssel eines Agenten (`pk_key_…`, Rolle `assistant`, etwa der der Claude-App). B.3 legt T darüber an (ohne die Datei: SKIP B.3); B.2 sucht damit über MCP, ohne die Datei als Mensch an der CLI; B.1 braucht ihn nicht. **Schlüssel und Dateiname stehen nie im Protokoll.**
- **`-Tasks`** wie in Teil A (BV.9).
- **`-StarSentDraft <ID>`** (für B.2): die ID eines Entwurfs **des eigenen Kontos** mit `status: sent_by_human` und `sent_detected_by: message_id`, dessen gesendete Mail (`sent_message_id`) in „Gesendet“ liegt und **keinen Stern** trägt. Claude findet Kandidaten mit `postkauz.exe draft list -a <eigenes Konto> --status sent_by_human --limit 20 --json`, prüft je Kandidat `postkauz.exe draft show <ID> --json` (`sent_detected_by`, `sent_message_id`) und `postkauz.exe show <sent_message_id> --json` (`mailboxes` mit Rolle `sent`, `flags` ohne `flagged`) und prüft vorher mit derselben Suche wie das Skript, dass der Betreff am Tag der Mail **genau einen** Treffer ohne Rolle `drafts` und `trash` hat (`postkauz.exe search 'subject:"<Betreff>" after:<Tag> before:<Tag+1>' -a <eigenes Konto> --json --fields id,subject,roles`; K3). Der Betreiber wählt. Ohne Parameter oder ohne passenden Entwurf: **SKIP B.2** (dann belegen die Tests aus A15 Teil 2 (b)).
- **Thunderbird für B.3** (W2): Das eigene Gmail-Konto ist in Thunderbird per **IMAP** eingerichtet, und Thunderbird verschiebt gelöschte Nachrichten in den Papierkorb. Vorher nachsehen: Thunderbird → Kontoeinstellungen (Rechtsklick auf das Konto → „Einstellungen“) → „Server-Einstellungen“ → „Beim Löschen einer Nachricht“: **„In diesen Ordner verschieben: Papierkorb“** (bei Gmail `[Gmail]/Papierkorb`). Steht dort etwas anderes, B.3 auslassen (`-Steps B.1,B.2`) und dem Betreiber melden. Ob Gmail per IMAP gelöschte Entwürfe wirklich in den Papierkorb legt, ist eine Vermutung; B.3 zeigt es.

Die Voraussetzungen prüft das Skript selbst (BV.1 bis BV.11):

| Nr | erwartet |
|---|---|
| BV.1 | OK: Programm meldet 0.3.0-rc13 |
| BV.2 | OK: `-SelfAccount` konfiguriert, eigene Adresse bekannt |
| BV.3 | OK: Ordner mit Rolle `drafts`, `trash`, `inbox` und `sent` |
| BV.4 | OK: Agentenschlüssel da, MCP-Sitzung angemeldet (ohne `-AgentKeyFile`: INFO) |
| BV.5 | OK: `sync --watch` genau mit `-Exe` läuft für das Konto |
| BV.6 | OK: `[draft] previous_copies` nicht `keep` |
| BV.7 | INFO: Marke im Audit |
| BV.8 | INFO `[delete] agent_may` laut `mail_get_policy`; bei `none` verwirft B.9 als Mensch an der CLI |
| BV.9 | OK: in `-Tasks` steht die Aufgabe, die das Konto synct. **Wahrscheinlichster Bedienfehler:** `-Tasks` vergessen (FAIL, Teil B beginnt nicht) |
| BV.10 | WARN nur bei unbekannten Namen in `-Steps` (erlaubt: B.1, B.2, B.3) |
| BV.11 | **neu (K11):** WARN, wenn ein `mcp`-Prozess ohne `--http` (der stdio-MCP der Claude-App) vor dem Tausch gestartet ist (Vergleich mit der Änderungs- und Erstellungszeit der Programmdatei und dem Beginn von Teil A aus `D21_windows.txt`, die späteste zählt; `sync --watch` zählt nicht). Dann die Claude-App neu starten und Teil B wiederholen; sonst INFO |

**Im Hintergrund starten** und mitlesen (Pfadwerte als `'"…"'`, K4):

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d21\abnahme_D21.ps1"','-TeilB','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-SelfAccount','<eigenes Konto>','-AgentKeyFile','"<Datei mit dem Agentenschlüssel>"','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-StarSentDraft','<ID>'
```

```powershell
Get-Content '<Ordner des Programms>\D21_teilB.txt' -Wait
```

(In powershell-mcp wiederholt `-Tail 40`, **mindestens alle 30 Sekunden**, solange ein Schritt auf einen Handgriff wartet.) Einzelne Schritte wiederholen: `'-Steps','B.2'` usw.

**Reihenfolge (fest im Skript):** B.1, B.2, B.3, zuletzt **B.9** (Aufräumen, immer, auch nach einem Abbruch). Fristen wie D20: Ablage 12 min (`-WaitPushMinutes`), Handgriff samt Lauf 20 min (`-WaitEditMinutes`), Lauf über alle Ordner höchstens 5 min (`-WaitRunMinutes` 10 als Puffer).

Zeiten im Protokoll sind UTC (`…Z`); in Deutschland eine Stunde später (Winterzeit).

### B.1 Zeitzone der Ausgaben (ohne Handgriff)

1. **B.1a** OK: der jüngste Entwurf des eigenen Kontos (`draft list --limit 1`) und die jüngste Nachricht im Posteingang (`search in:inbox --limit 1`) sind lesbar. Nur lesen.
2. **B.1b** OK: temporäre Konfiguration `config.d21-B1-<GUID>.toml` neben `config.toml`, eine Kopie mit `[output] time_zone = "Europe/Berlin"`. Steht `[output] time_zone` schon in `config.toml` (Zeitzone schon eingeschaltet): **SKIP B.1**.
3. **B.1c** OK: `draft show <ID> --json` mit der echten Konfiguration → `created_at` endet auf `Z`; mit der temporären → `+01:00` (Winter) bzw. `+02:00` (Sommer); **derselbe Zeitpunkt**. **B.1d** OK: ebenso `date` aus `show <ID> --json` der Nachricht. **B.1e** INFO: `doctor --json` mit der temporären Konfiguration nennt `output_time_zone: Europe/Berlin`.
4. **B.1f** OK: temporäre Konfiguration gelöscht und mit `Test-Path` nachgeprüft (sonst FAIL mit dem Platzhalter; von Hand löschen, Abschnitt 7).

**Wahrscheinlichster Fehler:** keiner bedienbar; ein FAIL in B.1c/B.1d ist ein Programmfehler an A15 Teil 1 (Claude meldet beide Zeiten aus dem Protokoll).

### B.2 Stern an einer aus einem Entwurf gesendeten Mail weg und wieder (drei Handgriffe, [Agent im Browser oder Mensch])

1. **B.2a** OK: `-StarSentDraft` ist `sent_by_human` über `message_id`; seine gesendete Mail liegt im eigenen Konto in „Gesendet“, ohne Stern. Sonst **SKIP B.2** mit Grund (anderen Entwurf wählen). **B.2b** OK: `mail_search` (über MCP, sonst CLI) findet für genau diesen Betreff am Tag der Mail **genau einen** Treffer ohne Rolle `drafts` und `trash`. Mehr Treffer: **SKIP „Betreff nicht eindeutig“**. Kein Treffer: **SKIP „Betreff über die Suche nicht auffindbar“** (K3; vorher nicht FAIL).
2. **JETZT (B.2c):** im Webmail im Ordner „Gesendet“ die Mail (Betreff am Bildschirm: `postkauz.exe show <ID>`) mit einem **Stern** markieren. Nichts senden. Frist 20 Minuten; das Skript wartet, bis der Spiegel `flagged` zeigt. **B.2d** OK: nach einem vollständigen Lauf weiter genau ein Treffer.
3. **JETZT (B.2e)** kommt **direkt nach dem Ende eines vollständigen Laufs** (der nächste folgt nach etwa 5 Minuten): an derselben Mail den Stern **entfernen und sofort wieder setzen** (zwei Klicks direkt nacheinander, wenige Sekunden). Sofort danach meldet der Mensch „erledigt“, und **Claude legt die Bestätigungsdatei an**, im Ordner der Protokolldatei (Standard: `<Ordner des Programms>`):

   ```powershell
   New-Item -ItemType File '<Ordner des Programms>\D21_B2_erledigt.txt'
   ```

   Das Skript prüft alle 5 Sekunden, löscht die Datei danach selbst (mit Nachprüfung) und vermerkt Ansage, Bestätigung und die Enden der vollständigen Läufe (**B.2f** INFO). **B.2g** OK nach einem weiteren vollständigen Lauf: weiter **genau ein** Treffer, Stern gesetzt (mit rc12 wären es zwei). **SKIP B.2g „Klicks nicht im selben Lauf“**, wenn zwischen Ansage und Bestätigung ein vollständiger Lauf endete, **oder (K1) ein Ordner, in dem die Mail liegt (außer dem Posteingang: ein IDLE-Lauf nur für INBOX zählt nicht), dazwischen gespiegelt wurde**, oder das Skript die Mail ohne Stern sah (wiederholen mit `-Steps B.2`).
4. **JETZT (B.2h):** den Stern entfernen (Aufräumen). Das Skript wartet bis zu 5 Minuten darauf (INFO).

**Wahrscheinlichster Bedienfehler:** zwischen den beiden Klicks gewartet oder die Datei erst Minuten später angelegt (SKIP B.2g), oder eine andere Mail markiert (B.2c FAIL).

### B.3 Entwurf in Thunderbird löschen (ein Handgriff, [Mensch])

1. **B.3a/B.3b** OK: Entwurf T über MCP („D21 Probe B.3 <Zeitstempel>“), abgelegt, Kopie im Spiegel des Entwürfe-Ordners.
2. **JETZT (B.3c):** in **Thunderbird** (nicht im Webmail von Gmail: dort wird ein verworfener Entwurf endgültig gelöscht, D20 B.2) im Ordner „Entwürfe“ des eigenen Kontos den Entwurf mit dem Betreff aus der Zeile **markieren und löschen** (Entf-Taste). Nicht öffnen (K8), nicht senden, nicht ändern. Frist 20 Minuten. **B.3d** OK: die Kopie fehlt im Spiegel.
3. **B.3e** INFO: zwei vollständige Läufe (Stand nach dem ersten im Protokoll).
4. **B.3f**, eines von drei Ergebnissen:
   - **OK:** T ist `abandoned` mit `closed_reason: copy_trashed`, `closed_note` „the copy in the Drafts folder was moved to the trash in the mail client …“, Audit `drafts.copy_gone_detected` mit Grund `copy_trashed`.
   - **WARN „die Kopie kam nicht in den Papierkorb“:** T ist noch offen mit `remote: missing`, und `mail_search` im Papierkorb findet keine Kopie mit dem Betreff (Thunderbird löscht doch endgültig, oder Gmail legt per IMAP gelöschte Entwürfe nicht in den Papierkorb). Kein FAIL; B.9 verwirft T.
   - **FAIL:** die Kopie liegt im Papierkorb, aber T ist nicht `copy_trashed`; oder T ist in einem anderen Zustand.

**Wahrscheinlichster Bedienfehler:** den Entwurf geöffnet und neu gespeichert (`taken_over`) oder in Thunderbird „Senden“ gedrückt (`sent_by_human`): FAIL B.3f mit Hinweis im Detail. Thunderbird mit „Sofort löschen“ eingestellt: WARN B.3f.

### B.9 Aufräumen (immer, in `finally`)

Das Skript löscht eine übrig gebliebene temporäre Konfiguration aus B.1 (mit Nachprüfung) und verwirft T, soweit offen: über MCP, wenn der Agent den Papierkorb darf und die MCP-Sitzung lebt, sonst **als Mensch an der CLI** (`draft discard <id>`). Die Liste der Probe-Entwürfe mit Stand vorher und nachher steht **immer** im Protokoll (INFO B.9). B.9b nennt, was offen bleibt. **B.9d** INFO nur, wenn die Mail aus B.2 noch einen Stern trägt.

## 6. Rückweg (nur bei Problemen)

**Zuerst `[output]` aus `config.toml` nehmen**, falls Abschnitt 10 schon lief (rc12 startet mit dem Schlüssel nicht; sonst FAIL R.0p, nichts geändert). Dann **im Hintergrund starten** und `D21_windows.txt` mitlesen (wie Abschnitt 3):

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d21\abnahme_D21.ps1"','-Rueckweg','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d21\postkauz-windows-amd64.exe"','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp'
```

Nach [betrieb.md](betrieb.md) 1.7g (kein Schema-Upgrade, keine neue Herkunft einer Aktion):

- **R.0p** **FAIL**, wenn `[output] time_zone` gesetzt ist (nichts geändert; erst herausnehmen, Abschnitt 10 „Rückgängig“), sonst INFO.
- **R.0o** (S3): läuft eine Aufgabe außerhalb von `-Tasks`, die postkauz betreibt: FAIL, nichts geändert.
- **R.0j** INFO gehaltene Entwürfe (rc12 kennt das Halten, nichts zu beachten).
- **R.0l** INFO mit `copy_trashed` geschlossene Entwürfe; unter rc12 ist `copy_trashed` schwächer gesperrt (betrieb.md 1.7g Punkt 2).
- **R.0n** INFO `duplicate_groups`; unter rc12 bekommt eine aus einem PostKauz-Entwurf gesendete Mail nach „Stern weg und neu“ wieder eine zweite Zeile (Punkt 3).
- **R.0k** INFO `[imap] command_timeout`. **R.0m** laufende Sicherung abwarten. **R.1** Aufgaben anhalten. **R.2** keine Aktion `draft_update`/`draft_discard` offen (sonst je Konto ein vollständiger `sync` mit rc13, höchstens drei Durchgänge). Dann rc12 an seinen Platz (R.3), `doctor` (R.4), ein Lauf (R.5), R.6 INFO, Aufgaben an (R.7; scheitert das, Zeile `AUFGABEN AUS`).

**Von Hand (ohne Skript):** `[output]` aus `config.toml` nehmen, Aufgaben anhalten, mit rc13 offene Aktionen prüfen ([betrieb.md](betrieb.md) 1.7c), `postkauz-rc12.exe` an die Stelle von `postkauz.exe`, `postkauz.exe doctor --data-dir <Datenordner> --config <Datenordner>\config.toml`, Aufgaben starten, Claude-App neu starten.

## 7. Aufräumen nach Teil B (Mensch)

1. **Stern aus B.2:** nennt B.9d die Mail, den Stern im Webmail entfernen.
2. **Bleibt T offen** (Zeile B.9b): in Thunderbird bzw. im Webmail die Fassung „D21 Probe B.3 …“ löschen (falls noch da) und

   ```powershell
   postkauz.exe draft discard <id> --data-dir <Datenordner> --config <Datenordner>\config.toml
   ```

   (oder `draft abandon <id>`, wenn `discard` mit `copy_changed` ablehnt). Erwartet: `status: abandoned`.
3. **Temporäre Konfiguration:** liegt neben `config.toml` noch `config.d21-B1-….toml` (FAIL B.1f oder WARN B.9), von Hand löschen. Die echte `config.toml` nicht anfassen.
4. **Bestätigungsdatei:** liegt noch `D21_B2_erledigt.txt` im Ordner der Protokolldatei (WARN B.2e), von Hand löschen.
5. **Papierkorb:** die Kopie von T aus B.3 liegt im Papierkorb von Gmail; sie verschwindet dort nach 30 Tagen von selbst (PostKauz löscht nie endgültig).

## 8. Wenn etwas FAIL ist

- **Vor dem Tausch** (Teil 0, Teil 1, auch 1.0 wegen einer laufenden Sicherung, 0.6d/1.1 wegen einer laufenden Aufgabe außerhalb von `-Tasks`, 0.15 wegen `time_zone`): nichts geändert; Claude meldet die Zeile. Bei 0.6d/1.1: Default: die Aufgabe in `-Tasks` aufnehmen (wenn sie zum Dauerbetrieb gehört), einverstanden?
- **Nach dem Tausch:** wie D20 (E.0d, E.0, E.0c; rc12 zurück).
- **Aufgaben bleiben aus** (Zeile `AUFGABEN AUS: …`): **Default:** nicht von Hand einschalten. Claude meldet den Stand; der Betreiber entscheidet, ob rc13 bleibt (dann die Aufgaben einschalten) oder der Rückweg nach Abschnitt 6 läuft. **Ausnahme K5** (FAIL „alle Aufgaben wieder gestartet (K5)“): Es ist nichts getauscht, das laufende Programm bleibt. Claude sieht die genannten PIDs an (`Get-CimInstance Win32_Process`, `ParentProcessId` und Befehlszeile). Gehört der Prozess zu einer Aufgabe aus `-Tasks` (oft ein `sync --watch` ohne Elternprozess, betrieb.md 1.6), beendet Claude ihn mit `Stop-Process -Id <PID>` und startet die Aufgaben („Ausführen“; „audit export“ bleibt nur aktiviert). Gehört er zu einer Aufgabe außerhalb von `-Tasks`, beendet Claude ihn nicht: erst diese Aufgabe klären (S3), dann die eigenen Aufgaben starten. Reihenfolge: das Hilfsskript zuerst, dann `postkauz` (sonst startet das Hilfsskript ihn neu), danach die Prozessliste noch einmal ansehen. Nicht zuzuordnen: nicht beenden, melden. Zuletzt je Konto ein laufendes `sync --watch` nachsehen. War es ein Rückweg, hat er nicht stattgefunden: danach neu starten.
- **3.1i/3.1j** sind nie FAIL (W1): nach 4.1 greift kein Rückweg mehr; Claude nennt WARN im Bericht.
- **Teil B:** FAIL in B.1c/B.1d ohne Bedienfehler: Programmfehler an A15 Teil 1. FAIL B.2g (zwei Treffer): A15 Teil 2 greift nicht; Claude prüft `doctor --json` (`duplicate_groups`) und `draft show <StarSentDraft> --json`. FAIL B.3f mit Kopie im Papierkorb: `copy_trashed` greift nicht; Claude prüft `draft show <T> --json` und das Audit `drafts.copy_gone_detected`. Ein FAIL in B.2c oder B.3d ist meist ein Bedienfehler (die Zeile sagt es); wiederholen mit `-Steps B.x`.

## 9. Was aus den Gegenprüfungen und der Abnahme D20 umgesetzt ist

- **W1** (3.1i las bei abgeschalteten Aufgaben bis zu 500 Entwürfe je Konto einzeln): 3.1i läuft nach erfolgreichem 4.1 (Aufgaben wieder an), in try/catch, nur INFO/WARN, vor der Schlusszeile; ohne 4.1 SKIP; je Konto höchstens 100 Entwürfe (`$script:StockLimit`).
- **K1** (B.3 aus D20 erkannte nur einen vollständigen Lauf zwischen den Klicks): B.2g ist auch SKIP, wenn ein Ordner der Mail (außer dem Posteingang) zwischen Ansage und Bestätigung gespiegelt wurde (`Test-BoxSyncedBetween`, `last_sync_at` aus `mailbox list`).
- **K2** (`sent_detected_by` nur gezählt): 3.1j WARN, wenn kein gelesener Entwurf `sent_by_human` es nennt.
- **K3** (FAIL, wenn die Suche den Betreff nicht findet): SKIP „Betreff über die Suche nicht auffindbar“; Claude prüft Kandidaten vorher mit derselben Suche (Abschnitt 5).
- **K4** (`Start-Process` ohne Anführungszeichen): in jedem `Start-Process` dieser Anleitung stehen Pfadwerte als `'"…"'`.
- **K5** (E.1 startete Aufgaben, während ein `sync` noch laufen konnte): schlug in `Stop-Tasks` die zweite Prüfung auf fremde Aufgaben an, wartet `Start-Tasks` einmal vor dem ersten Start bis zu 60 s auf das Ende der alten Prozesse (`Get-LeftoverList`: ein `postkauz` sync/`--http`/audit aus dem Ordner von `-Exe` oder ein Hilfsskript) und startet dann alle Aufgaben; läuft danach noch einer, nur „Aktivieren“ mit FAIL und `AUFGABEN AUS`, nie still.
- **K6** (Pfade mit Leerzeichen nur teilweise maskiert): der Pfad von `pdftotext` aus `doctor --json` und sein Ordner werden mit `Register-Path` zu `<pdftotext>`/`<Ordner von pdftotext>`; bleibt nach dem Maskieren ein Rest eines Pfads mit Leerzeichen (`<Pfad>` gefolgt von Wörtern und einem Backslash), wird die Zeile weggelassen wie im `catch`.
- **K7** (andere Sitzungen machten 3.2/3.4 FAIL): Vorbereitung Abschnitt 2 Schritt 5; nach der Marke angelegte und geschlossene Entwürfe sind INFO (3.2b/3.4b).
- **K8** (Öffnen einer Probe kann einen Entwurf neu speichern): Abschnitt 5, nicht öffnen bis B.9.
- **K9** betraf nur D20 B.1 und entfällt.
- **K10** (letzte Zeile falsch genannt): Abschnitte 2 und 3 nennen beide letzten Zeilen (`Stand: …`, dann `D21: …`).
- **K11** (kein Prüfen des Neustarts der Claude-App): BV.11.
- **W2** (Gmail-Webmail belegt `copy_trashed` nicht): B.3 löscht in Thunderbird über IMAP.
- **X1** (`Get-AddrSet` brach bei einem leeren Feld ab): `$t = [string] ($V | ConvertTo-Json -Compress -Depth 6)`; ist `$t` leer, eine leere Menge. Nachgesehen: die übrigen Stellen mit `ConvertTo-Json` (3.1f, Zählung `edited_elsewhere`, jetzt mit `[string]`) und `[regex]` bekommen nie ein leeres Array (Texte aus `Invoke-Pk`, `Get-ConfigText` liefert `''`).
- **X2** (Senden am Schreibfenster nicht erkennbar): in D21 wird nichts gesendet; Abschnitt 5 nennt allgemein, woran ein Versand zu erkennen ist (Ordner „Gesendet“ bzw. Protokoll).
- **Aus D20 übernommen:** S1 bis S4, W1 bis W3 (D19), K-a bis K-f, N1, N2, N5, N7; Start im Hintergrund, Abschnitt „Harter Abbruch“, Parser-Probe und Lesetest als feste Schritte.
- **Nur auf dem Büro-PC prüfbar:** Parser-Probe, Lesetest, alle Aufrufe von PowerShell 5.1 (Aufgabenplanung, Prozessliste, `Start-Process`, Startzeit der Prozesse für BV.11), das Verhalten von Thunderbird und Gmail in B.3, die Handgriffe im Webmail in B.2.

## 10. Nach der Abnahme: Zeitzone einschalten

**Wann:** nach bestandenem Teil A und B.1 und **nur nach Freigabe des Betreibers**. Claude führt die Schritte aus (`<Datenordner>`, `<Ordner des Programms>` wie oben).

1. **Aufgaben anhalten** ([betrieb.md](betrieb.md) 1.6): jede Aufgabe aus `-Tasks` in der Aufgabenplanung beenden und deaktivieren (oder `Stop-ScheduledTask` und `Disable-ScheduledTask` je Aufgabe). Danach **Vergleichswert:** `postkauz.exe audit verify --data-dir <Datenordner> --config <Datenordner>\config.toml`, Zeile `ok:` und `chain head` notieren. Steht dort schon jetzt `mismatch:`, die Zeitzone nicht einschalten, Aufgaben wieder starten und melden.
2. **Konfiguration sichern:**

   ```powershell
   Copy-Item '<Datenordner>\config.toml' '<Datenordner>\config.vor-zeitzone.toml'
   ```

3. **In `config.toml` am Ende ergänzen** (mit dem Editor; nichts sonst ändern):

   ```toml
   [output]
   time_zone = "Europe/Berlin"
   ```

4. **Prüfen:** `postkauz.exe doctor --data-dir <Datenordner> --config <Datenordner>\config.toml` startet, zeigt die Zeile `output time zone: Europe/Berlin` und **keine neue Warnung**. Startet es nicht (`config: … output.time_zone …`), die Sicherung aus Schritt 2 zurückkopieren und Claude meldet die Meldung.
   Danach noch einmal `postkauz.exe audit verify --data-dir <Datenordner> --config <Datenordner>\config.toml`: Zeile `ok:` und `chain head` wie in Schritt 1 (die Zone darf den Audit-Export nicht ändern; `not exported yet` darf abweichen). Sonst zurück wie unter „Rückgängig“.
5. **Alle Aufgaben aus `-Tasks` wieder starten** (aktivieren und ausführen, auch `mcp --http`; für „audit export“ nur aktivieren).
6. **Claude-App neu starten** (sie startet den stdio-MCP-Server; ohne Neustart läuft er mit der alten Einstellung).
7. **Probe:** `postkauz.exe draft show <ID> --json --data-dir <Datenordner> --config <Datenordner>\config.toml` → `created_at` mit `+01:00` (Winter) bzw. `+02:00` (Sommer).

**Rückgängig:** den Abschnitt `[output]` aus `config.toml` entfernen (oder `config.vor-zeitzone.toml` zurückkopieren), dieselben Neustarts (Schritte 1, 4 bis 6; Schritt 4 ohne die Zeile zur Zeitzone). **Vor einem Rückweg nach [betrieb.md](betrieb.md) 1.7g Pflicht** (rc12 startet mit dem Schlüssel nicht).
