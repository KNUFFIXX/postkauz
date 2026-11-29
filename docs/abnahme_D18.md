# Abnahme D18: Umstellung auf 0.3.0-rc10 (A12 „Alltag 6“)

Stand: 29.11.2026 (Auftrag [A12](../auftraege/A12_alltag6.md), Teil 4, mit Nachbesserung 1). Skript: [abnahme_D18.ps1](abnahme_D18.ps1) (Tausch, zwei Läufe und Rückweg nach dem Muster von [D17](abnahme_D17.md), dazu `[extract] pdftotext`, der PATH der geplanten Aufgaben und W1 bis W3 aus der Gegenprüfung des Skripts D17; Teil B neu). D17 bleibt als Protokoll unverändert. Programm: Build **0.3.0-rc10**, `postkauz-windows-amd64.exe`.

**SHA256 (postkauz-windows-amd64.exe, Build an `86add27`, Nachbesserung 1): `b8af3f6e4c8c7c51cb53ee218381aeaabc5eb1bd201dfe52570aa3d333a4cd4d`** (auch im CHANGELOG, Abschnitt 0.3.0-rc10) (für `-ExpectSha256`; steht nach dem Build auch in `SHA256SUMS` neben dem Programm). Der Build vom 25.11.2026 (`30a27000…e063`) ist ersetzt und wird nicht mehr abgenommen.

> **Hinweis:** Das Skript ist auf dem Entwicklungsrechner (Container) **nicht** mit PowerShell gelaufen (kein `pwsh`; eine heruntergeladene PowerShell durfte dort nicht ausgeführt werden). Geprüft sind dort nur: reines ASCII, UTF-8 mit BOM, CRLF und ausgeglichene Klammern und Anführungszeichen. Die **Parser-Probe** (Abschnitt 2, Schritt 2) und der **Lesetest** (Abschnitt 2, Schritt 6) auf dem Büro-PC sind deshalb Pflicht, bevor etwas getauscht wird.

**Zielumgebung:** Windows PowerShell 5.1 auf dem Büro-PC. Claude startet die Aufrufe aus powershell-mcp: Das Werkzeug liefert Ausgaben erst am Ende eines Aufrufs, hat eine Zeitgrenze und läuft erhöht; sein PATH findet zuerst das `pdftotext` von Git (Xpdf). Deshalb laufen Teil A, Teil B und der Rückweg **im Hintergrund** (Abschnitte 3, 5, 6), und Claude liest die Protokolldatei mit. Nur der Lesetest darf synchron laufen (er endet nach Teil 0). Die Handgriffe im Webmail in Teil B macht ein Agent im Browser oder der Mensch.

**Worum es geht:** Der Dauerbetrieb läuft mit 0.3.0-rc9 (seit D17). D18 stellt ihn auf 0.3.0-rc10 um und prüft A12 am echten Postfach:

1. **Teil A:** Tausch ohne Migration (Schema bleibt 22), sofort danach `[extract] pdftotext` in der Konfiguration, zwei vollständige Läufe. Neu gezählt: Anhänge `failed` je Konto, Entwürfe mit `taken_over` und `missing` vor dem Tausch und nach dem ersten Lauf.
2. **Teil B:** B.1 Bearbeitung im Webmail (zwei Handgriffe), B.2 großer Entwurf (wartet 15 Minuten, kein Handgriff), B.4 `doctor --json`, danach B.3 `attach retry` für die vier Anhänge aus D17. Entwürfe nur an die eigene Adresse, **nichts wird gesendet**.
3. **Rückweg** (nur bei Problemen): wie D17, dazu nimmt das Skript `[extract]` vor dem ersten Start von rc9 heraus.

### Ankündigung: Was der erste Lauf mit rc10 tut

- **`missing` kann `taken_over` werden.** Liegt zu einem Entwurf mit fehlender Kopie im Entwürfe-Ordner eine nach der Ablage datierte Fassung (Antwort auf dasselbe Original bzw. neue Mail mit gleichem Betreff), gilt der Entwurf ab jetzt als im Mailprogramm weiterbearbeitet: Ein Agent kann ihn nicht mehr ändern oder verwerfen, „Kopie weg“ schließt ihn nicht, solange die Fassung liegt. Das Skript nennt die Zahlen (0.12 vor dem Anhalten, 3.1f nachher), **wertet sie aber nicht als Fehler**.
- **`moved`:** Hat Gmail eine große Kopie mit denselben Bytes unter eine neue UID gelegt und ist die neue Kopie geladen, führt rc10 die neue UID nach (Audit `moved`). Entwürfe, die rc8/rc9 deshalb fälschlich auf `taken_over` gesetzt hatten, werden darüber wieder `pushed`, wenn die neue Kopie geladen ist; alte Verknüpfungen ohne Abruf bleiben „nicht prüfbar“.
- **Aufräumen ab 50 Ablagen:** rc9 räumt frühere eigene Kopien schon auf (A11), ließ aber Entwürfe mit mehr als 50 Ablagen aus (`confirm_count`). rc10 zählt die tatsächlichen Ziele; der erste Lauf kann für solche Entwürfe Aktionen nachholen (3.1b), der zweite führt sie aus.
- **PDF-Programm:** Ab dem Tausch gilt `[extract] pdftotext = '<-PdfToText>'`. Vor dem ersten Auszug prüft rc10 das Programm mit einer eingebetteten Test-PDF (2.5: `probe ok`). Die vier Anhänge aus D17 stehen endgültig auf `failed`; sie holt erst B.3 nach (`attach retry`). rc9 hat vorübergehend gescheiterte Anhänge schon einmal je Konto wieder eingereiht (A11); rc10 wiederholt das nicht.

**Dauer:** Teil A etwa 20 bis 40 Minuten. Teil B etwa 60 bis 90 Minuten (B.2 wartet allein 15 Minuten und zwei Läufe), davon höchstens zweimal 20 Minuten für die Handgriffe in B.1.

## Arbeitsteilung

- **[Claude]** kopiert Programm, `SHA256SUMS` und Skript auf den Büro-PC, macht Parser-Probe und Lesetest, startet das Skript im Hintergrund und liest das Protokoll mit. Bei jeder Zeile „JETZT …“ sagt Claude, was im Webmail zu tun ist.
- **[Betreiber]** gibt den Tausch frei, nennt den Pfad zu Poppler (`-PdfToText`), Konto und Nachricht der vier Anhänge aus D17 (`-RetryAccount`, `-RetryMessage`) und startet nach Teil A die Claude-App neu.
- **[Agent im Browser oder Mensch]** macht in B.1 die zwei Handgriffe im Webmail.

## 1. Was das Skript tut und was nicht (Unterschiede zu D17)

- **Versionen:** `-ExpectVersion 0.3.0-rc10`, `-OldVersion 0.3.0-rc9`; das alte Programm wird `postkauz-rc9.exe`.
- **`-PdfToText <Pfad>` ist in Teil A Pflicht:** absolut (mit Laufwerk `C:\…` oder UNC `\\server\freigabe\…`), ohne `'`, vorhanden, und die Ausgabe von `<Pfad> -v` muss Poppler nennen (alle Zeilen werden gelesen; Poppler nennt sich erst in der Zeile „Copyright … The Poppler Developers“; jede Poppler-Version, auch 0.x, genügt; Xpdf wird abgewiesen) (0.11). Sonst Abbruch **vor** dem Tausch. 0.11b nennt, welches `pdftotext` im PATH der geplanten Aufgaben zuerst steht.
- **PATH:** Alle Aufrufe des Skripts laufen mit dem PATH der geplanten Aufgaben (Machine und User aus der Registry), nicht mit dem der aufrufenden Hülle.
- **Konfiguration:** Das Skript sichert `config.toml` als `config.toml.d18-vor-extract` und trägt **unmittelbar nach dem Tausch und vor dem ersten Aufruf von rc10** ein (nur, wenn die Sicherung gelang):

  ```toml
  [extract]
  pdftotext = '<pfad zu pdftotext.exe von Poppler>'
  ```

  (einfache Anführungszeichen: in `"…"` wäre `\P` ein Ladefehler). Steht `[extract]` schon da, ersetzt es nur den Schlüssel, nie eine zweite Tabelle. **Vor jedem Aufruf von rc9** nimmt es den Eintrag wieder heraus (Sicherung zurück): bei E.0/E.0c (Rückweg nach einem FAIL), im Pfad nach 4.1 und im Rückweg (R.2b); gelingt das nicht, legt es rc9 nicht zurück (E.0x bzw. R.2b FAIL). R.0h (`accounts list` mit rc9 vor dem Anhalten) liest eine temporäre Kopie der Konfiguration ohne `[extract]`, die **neben** `config.toml` liegt (eindeutiger Name, danach gelöscht): PostKauz liest `policy.toml` aus dem Ordner der Konfiguration und trägt sie bei jedem Start ein; aus `%TEMP%` liefe rc9 mit der Standard-Policy und schriebe sie als neue Version in die Live-Datenbank. R.0h2 prüft, dass `policy_version` gleich bleibt. 0.3.0-rc9 und älter starten mit `[extract]` nicht.
- **Zählungen:** 0.10 Anhänge `failed` je Konto (wie D17, mit rc9, nur Nachrichten der letzten `-ExtractDays` Tage, Standard 30, höchstens `-ExtractMaxMessages`), 0.12 Entwürfe mit `taken_over`/`missing` (rc9, vor dem Anhalten der Aufgaben); nach dem Tausch 2.6 `extract_failed` aus `doctor --json` (rc10, **alle** Anhänge des Kontos, ohne Zeitfenster); nach dem ersten Lauf 3.1d wie 0.10 und 3.1e wie 2.6, 3.1f `taken_over`/`missing` und die Audit-Einträge `moved` und `taken_over` mit `edited_elsewhere`. 0.10/3.1d und 2.6/3.1e sind deshalb nicht dieselbe Zahl; verglichen wird je Paar.
- **`-ExtractMessages <id>`** (wie D17): Liegt die Nachricht mit den vier Anhängen aus D17 älter als 30 Tage, ihre lokale ID angeben; dann zählt 0.10 sie mit.
- **Unverändert aus D17:** `-Exe`, `-DataDir`, `-Config` Pflicht ohne Standard, `-Tasks` Pflicht (ohne Sicherungsaufgabe), Anhalten mit 75 s Wartezeit (1.1b), Umbenennen statt Überschreiben mit `-KeepStdioMcp`, offene Aktionen `draft_update`/`draft_discard` vor jedem Rücktausch ausführen (E.0d), Strg+C im Abschluss aus, Protokoll ohne Namen (Konten als „Konto <n>“).
- **Sicherung `-BackupTo` (empfohlen):** `backup create --to <sicherungsordner>`. Liegt dort schon eine Sicherung (`manifest.json`, etwa die Wochensicherung), **ersetzt der Schnappschuss vor dem Tausch den der letzten Wochensicherung**; Blobs, die schon dort liegen, werden nicht neu kopiert. Das ist gewollt (schnell, ein Ordner). 1.4a sagt es als INFO.
- **W1:** Bleiben Aufgaben aus (rc9 bleibt im Ziel, Aktion offen, Zurücklegen gescheitert, auch nach einem Fehler in 4.1 mit E.0b/E.1, und im Rückweg nach R.3d/R.4/R.5), steht im Protokoll eine Zeile `AUFGABEN AUS: … Grund: … Default (abnahme_D18.md Abschnitt 8): …`.
- **W2:** In jedem Modus liest das Skript vor der ersten Protokollzeile `accounts list` und maskiert alle Kontonamen, auch ohne `-Accounts`.
- **W3:** Scheitert im Rückweg das Anhalten (R.1), ist nichts getauscht; liegt rc10 noch an seinem Platz, schaltet das Skript die Aufgaben wie in Teil A 1.1 wieder ein.

## 2. Vorbereitung

1. **[Claude]** Ordner `C:\PostKauz\d18` anlegen, darin `postkauz-windows-amd64.exe` (Build 0.3.0-rc10, nicht umbenennen), `SHA256SUMS` und `abnahme_D18.ps1`.
2. **[Claude] Parser-Probe** (Pflicht); erwartet ist eine **leere** Ausgabe:

   ```powershell
   $e = $null; [void][System.Management.Automation.Language.Parser]::ParseFile('C:\PostKauz\d18\abnahme_D18.ps1', [ref]$null, [ref]$e); $e
   ```

   Steht dort etwas, nicht weitermachen; Claude meldet Zeile und Meldung.
3. **[Betreiber/Claude] Poppler finden:** den Ordner mit `pdftotext.exe` von Poppler (nicht `…\Git\…`). Probe:

   ```powershell
   & '<pfad zu pdftotext.exe von Poppler>' -v
   ```

   Erwartet: eine Zeile `pdftotext version …` und eine mit `Poppler`. **Wahrscheinlichster Bedienfehler:** der Pfad zeigt auf das `pdftotext.exe` von Git (`xpdfreader`); dann FAIL 0.11 und Abbruch vor dem Tausch.
4. **[Claude]** Konten und Aufgaben wie in D17 (Abschnitt 1 dort) nennen lassen und zeigen; dazu die Pfade `<ordner des programms>`, `<datenordner>`, `<config.toml>`, `<sicherungsordner>` (Platzhalter; ein falscher Pfad fällt in 0.0a auf, dann ändert das Skript nichts).
5. **[Betreiber]** für B.3: Konto und lokale ID der Nachricht mit den vier PDF-Anhängen aus D17 (Claude findet sie mit `postkauz attach list <id> --json`: vier Anhänge mit `extract_status: failed` und `extract_error` „pdftotext version 4.06 …“).
6. **[Claude] Lesetest (fester Schritt vor dem Tausch, synchron erlaubt):** derselbe Aufruf wie in Abschnitt 3, aber mit `-OldVersion 0.0.0-probe` und eigener Protokolldatei:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\PostKauz\d18\abnahme_D18.ps1 -Exe '<ordner des programms>\postkauz.exe' -DataDir '<datenordner>' -Config '<config.toml>' -NewExe C:\PostKauz\d18\postkauz-windows-amd64.exe -ExpectSha256 <sha256> -PdfToText '<pfad zu pdftotext.exe von Poppler>' -Accounts <konten> -Tasks "<aufgaben>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile C:\PostKauz\d18\D18_lesetest.txt
   ```

   Erwartet: genau zwei FAIL (0.4: altes Programm meldet nicht `0.0.0-probe`; E.2: Teil 3 lief nicht), die Zeilen `Abbruch: Voraussetzungen fehlen; nichts geaendert` und `Ergebnis: nichts geaendert (…)`, alle übrigen Zeilen OK, INFO oder WARN, darunter 0.11 OK mit einer Poppler-Zeile. **WARN in 0.6b, 0.8 (bei Gmail: `all` ohne `sent` oder ähnlich, wie in D17), 0.9, 0.10 oder 0.12 sind erlaubt**; Claude nennt sie. Ein weiterer FAIL: nicht tauschen, Claude meldet ihn.

## 3. Lauf Teil A

**Im Hintergrund starten** (wie D17), danach das Protokoll mitlesen, bis die Schlusszeile `D18: …` dasteht. Derselbe Benutzer wie der Dauerbetrieb; erhöht nur, wenn die Aufgaben „Mit höchsten Privilegien ausführen“ haben (0.0 nennt es):

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','C:\PostKauz\d18\abnahme_D18.ps1','-Exe','<ordner des programms>\postkauz.exe','-DataDir','<datenordner>','-Config','<config.toml>','-NewExe','C:\PostKauz\d18\postkauz-windows-amd64.exe','-ExpectSha256','<SHA256 aus CHANGELOG, Abschnitt 0.3.0-rc10>','-PdfToText','<pfad zu pdftotext.exe von Poppler>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp','-BackupTo','<sicherungsordner>'
```

Ohne Sicherung `'-BackupTo','<sicherungsordner>'` weglassen (dann INFO 1.4). Liegt die Nachricht der vier Anhänge älter als 30 Tage, zusätzlich `'-ExtractMessages','<id>'`.

```powershell
Get-Content '<ordner des programms>\D18_windows.txt' -Wait
```

(In powershell-mcp, das erst am Ende eines Aufrufs ausgibt: statt `-Wait` wiederholt `Get-Content '<ordner des programms>\D18_windows.txt' -Tail 40` aufrufen, bis die Schlusszeile dasteht.) Bestanden ist Teil A nur mit der Schlusszeile `D18: <n> OK, 0 FAIL, <w> WARN, <s> SKIP`. Danach die Claude-App neu starten (der stdio-MCP läuft sonst mit `postkauz-rc9.exe` weiter).

**Harter Abbruch** (Fenster oder Werkzeug beendet, PC neu gestartet): erst `postkauz.exe version` ansehen.

- Meldet es **rc9**: In `config.toml` darf kein Abschnitt `[extract]` stehen (sonst startet rc9 nicht): steht er da, `config.toml.d18-vor-extract` zurück nach `config.toml` kopieren oder den Abschnitt `[extract]` mit seiner Zeile `pdftotext = …` löschen. Dann die Aufgaben von Hand einschalten (Aufgabenplanung → Aufgabe → Rechtsklick → „Aktivieren“, dann „Ausführen“; für „audit export“ nur „Aktivieren“).
- Meldet es **rc10** oder fehlt `postkauz.exe`: den Rückweg nach Abschnitt 6 laufen lassen (er nimmt `[extract]` vor dem Start von rc9 selbst heraus).

## 4. Erwartet (Teil A)

| Nr | erwartet |
|---|---|
| 0.0–0.10 | wie D17 (OK, INFO oder erlaubtes WARN); 0.7b ist jetzt INFO |
| 0.11 | OK: `-PdfToText` absolut, vorhanden, `-v` nennt Poppler |
| 0.11b, 0.11c, 0.12 | INFO: erstes `pdftotext` im PATH der Aufgaben, `[extract]` (vorher `False`), `taken_over`/`missing` vor dem Anhalten |
| 1.1–1.5 | wie D17; 1.4a INFO, wenn im Ziel von `-BackupTo` schon eine Sicherung liegt |
| 2.0b | OK: `[extract] pdftotext` eingetragen, Sicherung `config.toml.d18-vor-extract` |
| 2.1–2.3 | OK wie D17 (Schema 22, keine neue Warnung) |
| 2.5 | OK: `doctor --json` `pdftotext.path` = `-PdfToText`, `setting path`, `probe ok` |
| 2.6 | INFO: Anhänge `failed` je Konto (alle, die vier aus D17 darunter) |
| 3.1–3.7 | wie D17; 3.1e INFO `extract_failed`, 3.1f INFO `taken_over`/`missing`/`moved` (kein Fehler, auch wenn Zahlen sich ändern) |
| 4.1 | OK: Aufgaben wieder an |
| Schluss | `D18: <n> OK, 0 FAIL, …` |

## 5. Teil B (eigenes Konto)

**Im Hintergrund starten** und mitlesen; die Zeilen „JETZT …“ kommen sonst erst nach Ablauf der Fristen an, und B.1 scheitert sicher:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','C:\PostKauz\d18\abnahme_D18.ps1','-TeilB','-Exe','<ordner des programms>\postkauz.exe','-DataDir','<datenordner>','-Config','<config.toml>','-SelfAccount','<eigenes Konto>','-AgentKeyFile','<Datei mit dem Agentenschlüssel>','-RetryAccount','<Konto der Anhänge>','-RetryMessage','<Nachricht-ID>'
```

```powershell
Get-Content '<ordner des programms>\D18_teilB.txt' -Wait
```

(In powershell-mcp wiederholt `-Tail 40`, mindestens alle 30 Sekunden, solange ein Schritt auf einen Handgriff wartet.) B.1 und B.2 laufen mit dem Agentenschlüssel über MCP (ohne `-AgentKeyFile`: SKIP), B.4 und B.3 als Mensch an der CLI; Reihenfolge B.1, B.2, **B.4, B.3** (B.3 setzt die gescheiterten Anhänge zurück, die einzige bekannte Quelle von `notes`). Fristen wie D17: Ablage 12 min (`-WaitPushMinutes`), Handgriff samt Lauf 20 min (`-WaitEditMinutes`), Lauf über alle Ordner höchstens 5 min (`-WaitRunMinutes` 10 als Puffer). Einzelne Schritte wiederholen: zusätzlich `'-Steps','B.1'`.

**B.1 Bearbeitung im Webmail (zwei Handgriffe, [Agent im Browser oder Mensch]):**

1. Das Skript legt „D18 Probe B.1 …“ an und wartet auf die Kopie (B.1a, B.1b).
2. **JETZT (B.1c):** im Webmail den Entwurf öffnen, **einen Satz** ergänzen, schließen (Gmail speichert ihn). Nicht senden, nicht planen, nicht löschen. Erwartet nach einem vollständigen Lauf: B.1d OK `remote taken_over`, `edited_message_id` gesetzt. **Wahrscheinlichster Bedienfehler:** gesendet statt geändert (B.1d FAIL mit „Bedienfehler … gesendet“; harmlos, eine Mail an die eigene Adresse) oder einen anderen Entwurf geändert (FAIL „keine Aenderung erkannt“).
3. B.1e OK `drafts.update` → `draft_taken_over`; B.1e2 OK `drafts.discard` → `copy_changed`; B.1e3 OK nichts verschoben.
4. **JETZT (B.1e4):** im Webmail die geänderte Fassung **verwerfen** (Entwurf öffnen, Papierkorb-Symbol „Entwurf verwerfen“). Erwartet nach einem weiteren Lauf: B.1e5 OK `remote missing`, `edited_message_id` leer. **Wahrscheinlichster Bedienfehler:** die Fassung nur geschlossen statt verworfen (B.1e5 FAIL „noch taken_over“).
5. B.1f OK: `drafts.discard` schließt ohne Aktion (`copies 0`).

**B.2 Großer Entwurf (kein Handgriff):** Nur wenn `[imap] max_message_bytes` größer als die Nachricht ist (fehlt der Schlüssel oder steht er auf 0, gilt der Standard 256 MiB; sonst SKIP mit Grund). Das Skript erzeugt im `attach_dir` eine Datei mit `-BigMB` (11) MB Zufallsdaten (ohne personenbezogene Daten; danach gelöscht), legt damit einen Entwurf an (Nachricht über 13 MB, geschätzt mit base64 und Zeilenumbrüchen) und wartet auf die Ablage (B.2b; der APPEND dauert 60–100 s). Dann **15 Minuten nichts tun** (`-QuietMinutes`; den Entwurf im Webmail nicht öffnen) und zwei vollständige Läufe. B.2c OK nur, wenn beide Läufe vollständig waren, das Audit des Entwurfs **kein** `taken_over` nennt und die Stichproben nie `taken_over` zeigten, und `remote pushed`; das Detail nennt, ob unverändert `pushed` oder `moved` im Audit (beides OK). B.2d OK: `drafts.update` (ein Satz); B.2e neue Kopie; B.2f OK: danach nur die neue Kopie im Entwürfe-Ordner, keine wartende Aktion (zog eine Kopie um, erst nach dem nächsten Lauf); B.2g/B.2h OK: `drafts.discard`, Kopie im Papierkorb. **Wahrscheinlichster Bedienfehler:** den Entwurf im Webmail geöffnet (dann kann Gmail ihn neu speichern: B.2c FAIL mit `taken_over`).

**B.4 `doctor --json` (vor B.3):** B.4a OK `pdftotext.probe ok`, B.4b OK Felder je Konto und `notes`, B.4c INFO Zähler, B.4d OK Exit-Code 0 trotz `notes` (gibt es keine `notes`, nur INFO mit Grund).

**B.3 `attach retry` (kein Handgriff):** B.3a nennt die Zahl der Anhänge `failed` der Nachricht (erwartet 4), B.3b OK Trockenlauf nennt dieselbe Zahl, B.3c OK zurückgesetzt, B.3d OK nach dem nächsten Lauf alle `ok`, B.3e OK `attach text` liefert Text. **Wahrscheinlichster Bedienfehler:** falsches Konto oder falsche Nachricht (B.3a nennt 0, B.3d FAIL).

## 6. Rückweg (nur bei Problemen)

**Im Hintergrund starten** und `D18_windows.txt` mitlesen (wie Abschnitt 3):

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','C:\PostKauz\d18\abnahme_D18.ps1','-Rueckweg','-Exe','<ordner des programms>\postkauz.exe','-DataDir','<datenordner>','-Config','<config.toml>','-NewExe','C:\PostKauz\d18\postkauz-windows-amd64.exe','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp'
```

Wie D17 ([betrieb.md](betrieb.md) 1.7c und 1.7d): R.0h liest eine temporäre Konfiguration ohne `[extract]` neben `config.toml` (R.0h2: `policy_version` unverändert); nach dem Anhalten prüft rc10, dass keine Aktion `draft_update`/`draft_discard` offen ist (R.2); R.2b nimmt `[extract]` heraus; dann rc9 an seinen Platz, `doctor`, ein Lauf, Aufgaben an. rc9 lässt die Vermerke `draft_edited/<id>` liegen und führt die nach `moved` nachgeführte UID wie jede abgelegte Kopie (es prüft neuere Kopien aber wieder ohne Inhaltsvergleich: ein von Gmail umgelegter großer Entwurf kann unter rc9 wieder `taken_over` werden), und es fragt die Policy beim Aufräumen wieder mit `len(remote_previous)+1`.

**Von Hand (ohne Skript):** Aufgaben anhalten, `config.toml.d18-vor-extract` zurück nach `config.toml` kopieren (oder den Abschnitt `[extract]` löschen), `postkauz-rc9.exe` an die Stelle von `postkauz.exe`, `postkauz doctor`, Aufgaben starten.

## 7. Aufräumen nach Teil B

Offene Probe-Entwürfe mit `remote pushed` verwirft das Skript selbst (B.9). Bleibt ein Probe-Entwurf offen (etwa B.1 nach einem FAIL), im Webmail die Fassung „D18 Probe …“ löschen und `postkauz draft abandon <id>`.

## 8. Wenn etwas FAIL ist

- **Vor dem Tausch** (Teil 0, Teil 1): nichts geändert; Claude meldet die Zeile.
- **Nach dem Tausch:** E.0d führt offene Aktionen `draft_update`/`draft_discard` mit rc10 aus, E.0x nimmt `[extract]` heraus (scheitert das, bleibt rc10 liegen), E.0 legt rc9 zurück, E.0c prüft die Datenbank, die Aufgaben laufen mit rc9.
- **Aufgaben bleiben aus** (Zeile `AUFGABEN AUS: …`, W1): **Default:** nicht von Hand einschalten. Claude meldet den Stand (die Zeile nennt, was `postkauz.exe` meldet); der Betreiber entscheidet, ob rc10 bleibt (dann `[extract]` prüfen und die Aufgaben einschalten) oder der Rückweg nach Abschnitt 6 läuft bzw. von Hand fertig gemacht wird.
- **Teil B:** ein FAIL in B.1 oder B.2 ist meist ein Bedienfehler (die Zeile sagt es); wiederholen mit `-Steps B.1` bzw. `-Steps B.2`. Ein FAIL in B.2c mit `taken_over` ohne Bedienfehler ist ein Programmfehler (Claude prüft das Audit `drafts.remote_check` des Entwurfs: `via`, `copy_uid`, `loaded`, `changed`).

## 9. Was aus den Gegenprüfungen umgesetzt ist

- **Skript D17:** W1 (klare Zeile, wenn Aufgaben ausbleiben), W2 (alle Kontonamen vor der ersten Protokollzeile, jetzt in jedem Modus), W3 (Aufgaben wieder an nach einem FAIL in R.1); K-e (Platzhalter statt Beispielpfade). **Offen:** K-a bis K-d und K-f (Prüfbericht beim Betreiber), Sammelpunkt 0o in [roadmap.md](roadmap.md).
- **Skript D18 (Nachbesserung 1):** Start im Hintergrund und Abschnitt „Harter Abbruch“ (BLOCKER), B.2c streng über Läufe und Audit, W1 in allen Zweigen, R.0h neben `-Config` mit Prüfung der `policy_version`, B.4 vor B.3, Sicherung beschrieben, Texte richtiggestellt (rc9 enthält A11), `D18_anhaenge.txt` und `-ExtractAttachments` entfernt, 0.11 liest alle Zeilen von `-v`, Pfadprüfung mit Laufwerk oder UNC, Ergebnis von `Clear-ExtractConfig` ausgewertet, Konfiguration nur nach gelungener Sicherung geschrieben, `max_message_bytes = 0` als Standard, 0.12 gekennzeichnet.
- **Nur auf dem Büro-PC prüfbar:** Parser-Probe, Lesetest, alle Aufrufe von PowerShell 5.1 (Aufgabenplanung, Prozessliste, Registry-PATH, `Start-Process`), die Ausgabe von Poppler `-v`, der Hintergrundstart aus powershell-mcp und die Handgriffe im Webmail.
