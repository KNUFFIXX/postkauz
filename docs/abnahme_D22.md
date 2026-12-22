# Abnahme D22: Umstellung auf 0.3.0-rc14 (A17 „Schreibsperre: Datenbank beschäftigt, ohne dass der Alltag steht“)

Stand: 22.12.2026 (Auftrag [A17](../auftraege/A17_schreibsperre.md), Teil 6). Skript: [abnahme_D22.ps1](abnahme_D22.ps1) (Tausch, zwei Läufe und Rückweg nach dem Muster von [D21](abnahme_D21.md); die Funde aus D21 sind behoben, Abschnitt 9; Teil B neu). D21 bleibt als Protokoll unverändert. Programm: Build **0.3.0-rc14**, `postkauz-windows-amd64.exe`.

**SHA256 (postkauz-windows-amd64.exe):** `<SHA256 des Builds 0.3.0-rc14>` (Platzhalter; der Wert steht im Pull Request, im Abschlussbericht und in `SHA256SUMS` neben dem Programm, für `-ExpectSha256`). Claude nimmt den Wert von dort, nie aus dem Gedächtnis.

> **Hinweis:** Das Skript ist in der Bau-Sitzung **nicht** unter Windows PowerShell 5.1 gelaufen. Geprüft ist dort mit PowerShell 7.4 unter Linux: Parser ohne Fehler, jede aufgerufene Funktion definiert, und ein Probelauf von Teil A, Teil B und Rückweg mit nachgebauter Aufgabenplanung gegen einen Testserver. **Parser-Probe** (Abschnitt 2, Schritt 2) und **Lesetest** (Schritt 6) auf dem Büro-PC bleiben deshalb **feste Schritte vor dem Tausch**.

**Zielumgebung:** Windows PowerShell 5.1 auf dem Büro-PC, **mit Administratorrechten**. Claude startet die Aufrufe aus powershell-mcp. Teil A, Teil B und Rückweg laufen **im Hintergrund** (Abschnitte 3, 5, 6), Claude liest die Protokolldatei mit.

**Worum es geht:** Am 18.12.2026 stand der Alltag, weil ein Prozess die Datenbank lange belegte und die anderen nach 5 Sekunden aufgaben. Mit 0.3.0-rc14 warten Hintergrundläufe länger, Läufe ohne Arbeit belegen die Datenbank nicht mehr, und Log und `doctor` sagen, wer sie belegt.

1. **Teil A:** Tausch ohne Migration (Schema bleibt 22), **keine Änderung der Konfiguration**, zwei vollständige Läufe, Prüfkette des Audits vor und nach dem Tausch gleich, neue Log-Felder.
2. **Teil B:** zwei Proben **ohne Handgriff**: zehn Minuten Betrieb ohne neue BUSY-Zeile, Prüfung der beiden neuen Werte.
3. **Rückweg** (nur bei Problemen): nach [betrieb.md](betrieb.md) 1.7h.

Das Skript ändert die echte Konfiguration nicht, sperrt die echte Datenbank nie absichtlich, legt keinen Entwurf an und **sendet nichts**.

**Dauer:** Teil A etwa 25 bis 45 Minuten, davon ist der Dauerbetrieb nur zwischen Tausch und Schritt 4.1 aus (bei D21 wenige Minuten; `audit verify` läuft zweimal zusätzlich). Teil B etwa 12 Minuten.

## Arbeitsteilung

- **[Claude]** kopiert Programm, `SHA256SUMS` und Skript auf den Büro-PC, macht Parser-Probe und Lesetest, startet das Skript im Hintergrund und liest das Protokoll mit.
- **[Betreiber]** gibt den Tausch frei und startet nach Teil A die Claude-App neu (das betrifft alle laufenden Claude-Sitzungen auf dem PC; Zeitpunkt vorher absprechen).

## 1. Was das Skript tut (Unterschiede zu D21)

- **Versionen:** `-ExpectVersion 0.3.0-rc14`, `-OldVersion 0.3.0-rc13`; das alte Programm wird `postkauz-rc13.exe`. `-AuditSince` Standard 2026-12-22 (Beginn von rc13).
- **0.0b (Pflicht):** Teil A und Rückweg prüfen auf Administratorrechte, **bevor** sie Aufgaben oder Prozesse anhalten. Fehlen sie: FAIL, nichts geändert.
- **0.15:** steht `[database]` in der Konfiguration, FAIL (rc13 startet damit nicht). **0.17:** `[output] time_zone` nur als INFO; beide Programme kennen den Schlüssel, er bleibt gesetzt.
- **1.3b und 2.11:** `audit verify` bei angehaltenen Aufgaben vor und nach dem Tausch: beide Male `ok`, `days_checked`, `chain_head` und `problems` gleich; `not_exported` darf abweichen. Schon vorher nicht `ok`: FAIL, kein Tausch.
- **2.10:** `doctor --json` nennt beide Wartezeiten und `database_busy`.
- **4.2** (nach dem Wiedereinschalten): Log-Zeilen von Prozessen des neuen Programms tragen `cmd`, bekannte Zeilen aus Lauf und Takt auch `account`.
- **Entfallen:** B.1 bis B.3 und B.9 aus D21 samt `-SelfAccount`, `-AgentKeyFile`, `-StarSentDraft`. Die in D21 nicht gelaufenen Proben (Stern, `copy_trashed` über Thunderbird) bleiben offen ([roadmap.md](roadmap.md) Punkt 0x).
- **Unverändert:** `-Exe`, `-DataDir`, `-Config` Pflicht ohne Standard, `-Tasks` Pflicht (ohne Sicherungsaufgabe), laufende Sicherung abwarten, Anhalten mit 75 s Wartezeit, Umbenennen statt Überschreiben mit `-KeepStdioMcp`, Sicherung mit `-BackupTo`, Zeile `AUFGABEN AUS`, Protokoll ohne Namen und Pfade.

## 2. Vorbereitung

1. **[Claude]** Ordner `C:\PostKauz\d22` anlegen, darin `postkauz-windows-amd64.exe` (Build 0.3.0-rc14, nicht umbenennen), `SHA256SUMS` und `abnahme_D22.ps1`.
2. **[Claude] Parser-Probe** (Pflicht); erwartet ist eine **leere** Ausgabe:

   ```powershell
   $e = $null; [void][System.Management.Automation.Language.Parser]::ParseFile('C:\PostKauz\d22\abnahme_D22.ps1', [ref]$null, [ref]$e); $e
   ```

   Steht dort etwas, nicht weitermachen. **Wahrscheinlichster Bedienfehler:** die Datei beim Kopieren umkodiert; neu kopieren, nicht von Hand ändern.
3. **[Claude]** Konten (`postkauz.exe accounts list`) und Aufgaben (je Konto `sync --watch`, dazu `mcp --http`, `audit export`; **ohne** die Sicherungsaufgabe) nennen und zeigen, dazu die Pfade `<Ordner des Programms>`, `<Datenordner>`, `<Datenordner>\config.toml`, `<Sicherungsordner>`.
4. **[Claude]** prüfen, ob gerade eine Sicherung läuft (Teil A erst danach). In `config.toml` darf **kein** Abschnitt `[database]` stehen.
5. **[Claude]** Während Teil A legt keine andere Agenten-Sitzung Entwürfe an oder schließt welche. Passiert es doch, steht es als INFO 3.2b/3.4b da.
6. **[Claude] Lesetest (Pflicht, kurz im Vordergrund, mit Administratorrechten):** derselbe Aufruf wie in Abschnitt 3, aber mit `-OldVersion 0.0.0-probe` und eigener Protokolldatei:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File 'C:\PostKauz\d22\abnahme_D22.ps1' -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe 'C:\PostKauz\d22\postkauz-windows-amd64.exe' -ExpectSha256 '<SHA256 des Builds 0.3.0-rc14>' -Accounts <konto1>,<konto2>,<konto3> -Tasks "<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile 'C:\PostKauz\d22\D22_lesetest.txt'
   ```

   Erwartet: **genau zwei FAIL** (0.4: altes Programm meldet nicht `0.0.0-probe`; E.2: Teil 3 lief nicht), die Zeilen `Abbruch: Voraussetzungen fehlen; nichts geaendert` und `Ergebnis: nichts geaendert (…)`, als vorletzte Zeile `Stand: <Programm> meldet 0.3.0-rc13; postkauz-rc13.exe: fehlt`, als letzte `D22: <n> OK, 2 FAIL, <w> WARN, <s> SKIP`. Darunter **OK 0.0b** (Administratorrechte) und OK 0.15. WARN in 0.6b, 0.6d, 0.8, 0.9, 0.10, 0.12 oder 0.14 sind erlaubt; Claude nennt sie. Kein echter Pfad und kein Kontoname im Protokoll. Jeder weitere FAIL: nicht tauschen, melden.
   **Wahrscheinlichste Bedienfehler:** ohne Administratorrechte gestartet (FAIL 0.0b), oder `-Tasks` ohne Anführungszeichen um die Liste (FAIL 0.6).
7. **[Claude]** `-BackupTo` vorschlagen (Ordner auf einem verschlüsselten Datenträger, [betrieb.md](betrieb.md) 2.2). Default: mit Sicherung, einverstanden?

## 3. Lauf Teil A

**Mit Administratorrechten.** Ohne sie lassen sich die Aufgaben nicht abschalten; das Skript bricht dann mit FAIL 0.0b ab, **bevor** es etwas anhält, und es ist nichts verändert. Prüfen, ob die aufrufende PowerShell erhöht ist:

```powershell
([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
```

`True`: der Aufruf unten erbt die Rechte. `False`: in powershell-mcp erhöht starten oder an `Start-Process` noch `-Verb RunAs` anhängen (Windows fragt dann nach, je nach Einstellung).

**Im Hintergrund starten** und das Protokoll mitlesen, bis die Schlusszeile `D22: …` dasteht. Derselbe Benutzer wie der Dauerbetrieb. Jeder Pfadwert steht als `'"…"'` da, weil `Start-Process` in PowerShell 5.1 keine Anführungszeichen setzt:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d22\abnahme_D22.ps1"','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d22\postkauz-windows-amd64.exe"','-ExpectSha256','<SHA256 des Builds 0.3.0-rc14>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp','-BackupTo','"<Sicherungsordner>"'
```

```powershell
Get-Content '<Ordner des Programms>\D22_windows.txt' -Tail 40
```

(wiederholt aufrufen). Bestanden ist Teil A nur mit den letzten Zeilen `Stand: <Programm> meldet 0.3.0-rc14; postkauz-rc13.exe: 0.3.0-rc13` und `D22: <n> OK, 0 FAIL, <w> WARN, <s> SKIP`. Jedes WARN nennt Claude im Bericht.

Danach **zuerst Teil B starten** (B.1 beobachtet den gemeinsamen Start der Sync-Aufgaben), dann die **Claude-App neu starten** (Rechtsklick auf das Claude-Symbol unten rechts → „Beenden“, dann wieder öffnen). Teil B läuft als eigener Prozess weiter.

### Harter Abbruch

Fenster oder Werkzeug beendet, PC neu gestartet, Skript ohne Schlusszeile: erst `postkauz.exe version` ansehen.

- **Teil A, meldet es rc13:** nichts getauscht. Die Aufgaben von Hand einschalten (Aufgabenplanung → Aufgabe → Rechtsklick → „Aktivieren“, dann „Ausführen“; für „audit export“ nur „Aktivieren“). **Vor „Ausführen“** die Prozessliste ansehen (betrieb.md 1.4), nicht die Spalte „Status“: Läuft noch ein alter `sync --watch`, nur „Aktivieren“ und weiter nach Abschnitt 8.
- **Teil A, steht im Protokoll die Zeile von 4.1 „je Konto laeuft ein sync --watch …“ auf OK und keine Zeile 4.1 auf FAIL:** kein Rückweg; der Dauerbetrieb läuft mit rc14, es fehlen nur 4.2 und 3.1i.
- **Teil A, meldet es rc14 (ohne diese Zeile) oder fehlt `postkauz.exe`:** den Rückweg nach Abschnitt 6 laufen lassen. Soll rc14 bleiben (Teil 3 war schon durch), stattdessen die Aufgaben von Hand einschalten; Default: Rückweg, der Betreiber entscheidet.
- **Teil B:** hält nichts an. Liegt neben `config.toml` noch `config.d22-B2-….toml`, löschen.
- **Rückweg:** meldet es rc13, Aufgaben von Hand ein; meldet es rc14, den Rückweg erneut starten; fehlt `postkauz.exe`, `postkauz-rc13.exe` nach `postkauz.exe` kopieren, `doctor` ansehen, dann Aufgaben ein.

## 4. Erwartet (Teil A)

| Nr | erwartet |
|---|---|
| 0.0b | **neu, Pflicht:** OK Administratorrechte; sonst FAIL und nichts geändert |
| 0.1–0.14 | wie D21 (OK, INFO oder erlaubtes WARN) |
| 0.15 | **neu:** OK `[database]` steht nicht in der Konfiguration |
| 0.16, 0.17 | INFO `duplicate_groups` vor dem Tausch; INFO Zeitzone der Ausgaben |
| 1.0–1.5 | wie D21; **1.3b neu:** OK `audit verify` vor dem Tausch |
| 2.1–2.9 | wie D21 (rc14 läuft, `postkauz-rc13.exe` daneben, Schema 22, keine neue Warnung); dazu die Zeile `Tausch des Programms: …` |
| 2.10, 2.10b | **neu:** OK beide Wartezeiten (`5s`, `60s`); INFO Zahl der BUSY-Zeilen der letzten 7 Tage (auch von rc13, kein Fehler) |
| 2.11 | **neu:** OK `audit verify` wie in 1.3b |
| 3.1–3.8 | wie D21 (zwei Läufe je Konto, Exit 0, Entwürfe mit Grund aus dem Audit) |
| 4.1 bzw. E.1 | Aufgaben wieder an; eine nicht lesbare Aufgabe ist jetzt FAIL statt still übergangen |
| 4.2 | **neu:** OK Log-Zeilen mit `cmd`, bekannte Zeilen mit `account`. Ein FAIL hier tauscht **nicht** zurück; der Dauerbetrieb läuft, der Betreiber entscheidet |
| 4.2b | INFO; WARN mit Zahl, wenn ein Konto in 10 Minuten keine Zeile `full UID check of all mailboxes` schrieb |
| 4.2c | INFO Zeilen ohne `pid` (der stdio-MCP der Claude-App läuft bis zum Neustart mit rc13 weiter) |
| 3.1i, 3.1j | wie D21 (nur INFO oder WARN) |
| E.0–E.2 | nur nach einem FAIL: rc13 kommt zurück, wie D21 |

## 5. Teil B (ohne Handgriff, gleich nach Teil A)

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d22\abnahme_D22.ps1"','-TeilB','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-Accounts','<konto1>,<konto2>,<konto3>','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"'
```

Mitlesen: `Get-Content '<Ordner des Programms>\D22_teilB.txt' -Tail 40`. Administratorrechte braucht Teil B nur, wenn die Aufgaben selbst erhöht laufen (sonst sieht es deren Befehlszeilen nicht, FAIL BV.3).

| Nr | erwartet |
|---|---|
| BV.1–BV.3 | OK: Programm meldet rc14, `-Accounts` vollständig, je Konto läuft ein `sync --watch` |
| BV.5 | INFO, oder WARN, solange die Claude-App nicht neu gestartet ist (verglichen wird mit dem Zeitpunkt des Tauschs) |
| B.1 | OK „keine neue BUSY-Zeile“; sonst WARN mit Zahl, `pid` und Konto. **Kein FAIL:** ein Stau des Datenträgers kann von außen kommen. Claude sucht dann im Log nach `slow write transaction` im selben Zeitraum und nennt Funktion und Dauer |
| B.2 | OK: `config_error` nennt beide Schlüssel |
| B.2b | OK: temporäre Konfiguration gelöscht |

B.1 fordert am Anfang für alle Konten zugleich einen vollständigen Lauf an (`sync request`), damit auch bei einem späteren Start Betrieb herrscht. Einzelne Schritte wiederholen: `'-Steps','B.1'`.

## 6. Rückweg (nur bei Problemen)

**Zuerst `[database]` aus `config.toml` nehmen**, falls jemand es nach D22 gesetzt hat (sonst FAIL R.0q, nichts geändert). `[output]` bleibt stehen. Dann mit Administratorrechten im Hintergrund:

```powershell
Start-Process powershell.exe -WindowStyle Hidden -ArgumentList '-NoProfile','-ExecutionPolicy','Bypass','-File','"C:\PostKauz\d22\abnahme_D22.ps1"','-Rueckweg','-Exe','"<Ordner des Programms>\postkauz.exe"','-DataDir','"<Datenordner>"','-Config','"<Datenordner>\config.toml"','-NewExe','"C:\PostKauz\d22\postkauz-windows-amd64.exe"','-Tasks','"<Aufgabe 1>,<Aufgabe 2>,<Aufgabe 3>,<Aufgabe 4>,<Aufgabe 5>"','-Accounts','<konto1>,<konto2>,<konto3>','-KeepStdioMcp'
```

Nach [betrieb.md](betrieb.md) 1.7h: 0.0b Administratorrechte, R.0 bis R.0q Voraussetzungen, R.1 Aufgaben anhalten, R.2 keine Aktion `draft_update`/`draft_discard` offen (sonst bis zu drei Läufe mit rc14), R.3 rc13 an seinen Platz, R.4 `doctor`, R.5 ein Lauf, R.7 Aufgaben an. An der Datenbank ist nichts zurückzubauen. Zeiten stehen auch unter rc13 in der eingestellten Zone.

**Von Hand (ohne Skript):** `[database]` aus `config.toml` nehmen, Aufgaben anhalten, mit rc14 offene Aktionen prüfen ([betrieb.md](betrieb.md) 1.7c), `postkauz-rc13.exe` an die Stelle von `postkauz.exe`, `postkauz.exe doctor`, Aufgaben starten, Claude-App neu starten.

## 7. Aufräumen

Nur wenn B.2b FAIL ist: `config.d22-B2-….toml` neben `config.toml` von Hand löschen. Die echte `config.toml` nicht anfassen.

## 8. Wenn etwas FAIL ist

- **Vor dem Tausch** (Teil 0, Teil 1): nichts getauscht; Claude meldet die Zeile. Bei 0.6d/1.1 (Aufgabe außerhalb von `-Tasks` läuft): Default: die Aufgabe in `-Tasks` aufnehmen, einverstanden? Bei 1.3b (`audit verify` nicht `ok`): nicht tauschen, die Ursache zuerst klären.
- **Nach dem Tausch bis 4.1:** das Skript legt rc13 selbst zurück (E.0d, E.0, E.0c).
- **4.2:** kein Rückweg von selbst; der Dauerbetrieb läuft mit rc14. Default: rc14 behalten und den Fund melden, einverstanden?
- **Aufgaben bleiben aus** (Zeile `AUFGABEN AUS: …`): nicht von Hand einschalten; Claude meldet den Stand, der Betreiber entscheidet zwischen rc14 behalten und Rückweg. **Ausnahme K5** (FAIL „alle Aufgaben wieder gestartet (K5)“): Es ist nichts getauscht. Claude sieht die genannten PIDs an (`Get-CimInstance Win32_Process`, `ParentProcessId` und Befehlszeile). Gehört der Prozess zu einer Aufgabe aus `-Tasks`, beendet Claude ihn mit `Stop-Process -Id <PID>` (Hilfsskript zuerst, dann `postkauz`) und startet die Aufgaben; gehört er zu einer anderen Aufgabe oder ist er nicht zuzuordnen, nicht beenden, melden. War es ein Rückweg, hat er nicht stattgefunden.

## 9. Was aus der Abnahme D21 umgesetzt ist

- **Administratorrechte:** D21 beendete ohne sie zuerst die Prozesse und brach dann ab (Dauerbetrieb 2 bis 3 Minuten aus). Jetzt 0.0b vor dem ersten ändernden Schritt.
- **Pfade mit Leerzeichen:** ein unbekannter Pfad wird bis zum nächsten Zeichen maskiert, das in keinem Pfad steht; ein bekannter Pfad als Anfang eines anderen Ordnernamens zählt nicht mehr als Treffer. Im Zweifel fällt die Zeile weg.
- **Neustart der Claude-App** (BV.11 in D21, jetzt BV.5): verglichen wird mit der Zeile `Tausch des Programms: …`, nicht mit dem Beginn von Teil A.
- **Suchbefehl mit `"` unter PowerShell 5.1:** gehörte zu B.2 aus D21 und ist mit ihm entfallen; kein Aufruf dieser Anleitung übergibt `"` an das Programm.
- **Fehler der Prozessliste (`Get-CimInstance`):** Das Skript merkt sich ab dem ersten Anhalten, dass alte Prozesse übrig sein können, bis es das Gegenteil geprüft hat; bricht es dazwischen ab, wartet der Wiederanlauf bis zu 60 s auf deren Ende und startet nichts doppelt.
- **Nicht lesbare Aufgabe beim Wiedereinschalten:** drei Versuche, dann FAIL statt still übergangen.
- **Nur auf dem Büro-PC prüfbar:** Parser-Probe unter 5.1, Aufgabenplanung, Prozessliste, Rechteprüfung, `Start-Process`.
