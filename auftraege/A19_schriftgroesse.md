# A19: Mails mit `font-size:0` am Rahmen nicht mehr leeren

Stand 23.12.2026, Fassung 4. Dreimal gegengeprüft (zuletzt PASS mit Auflagen); alle Auflagen sind eingearbeitet. Freigegeben zum Bau am 23.12.2026. Alle Fundstellen gelten am Stand `d0b24bb` (`main` nach dem Merge von A16). Das Ja des Betreibers zum Bau steht in Abschnitt 2. Hier stehen Befund, Auftrag und offene Unsicherheiten; der Kurzteil und Abschnitt 3 (Schritte nach dem Bau) liegen außerhalb des Repositorys.

## 1 Befund

### 1.1 Ursache

- `font-size` wird in CSS vererbt, und ein Kindelement darf die Größe neu setzen. Der verbreitete Baukasten MJML nutzt das: `font-size:0px` an der äußeren Tabellenzelle, innen `font-size:13px` und mehr. Der Mensch sieht den Text normal.
- PostKauz behandelt `font-size:0` wie `display:none`: `hiddenBy` meldet es als Grund (internal/sanitize/html.go Zeile 221), `element` setzt damit `hidden`, und `walk` verwirft den ganzen Teilbaum. Der innere Wert wird nie angesehen.
- Den Rückfall auf den HTML-Text bei leerem Klartext gibt es schon: `fillClean` (internal/mailsync/analyze.go), internal/ops/messages.go um Zeile 300, internal/ops/threads.go um 214. Er greift hier nicht, weil auch der HTML-Text leer ist.
- Folge bei multipart/alternative: `AlternativeMismatch` vergleicht den Klartext mit einem fälschlich leeren oder gekürzten HTML-Text und warnt grundlos.

### 1.2 Nachgemessen am echten Bestand (nur lesend, nur Zahlen, 23.12.2026)

Ein Wegwerf-Programm hat alle 57.719 Mails mit HTML-Teil mit der heutigen und mit einer Probelösung nach Teil 1 aufbereitet und nur Zahlen ausgegeben.

| Messwert | Zahl |
|---|---|
| Text aus dem HTML ändert sich | 2.980 |
| davon ohne Klartextteil (der Agent liest heute den falschen Text) | 968 |
| davon heute ganz leer, danach mit Text | 299 |
| Kennzeichen „versteckter Text“ heute | 8.993 |
| davon fällt weg | 485 |
| kommt neu dazu | 0 |
| `alternative_mismatch` heute, danach | 11.200, 10.659 (542 fallen weg, 1 kommt dazu) |
| Zahl der Links ändert sich (nie weniger) | 2.817 |
| Änderung, obwohl `hidden_text` heute 0 ist (keine davon heute leer) | 73 |

In keiner Mail wurde der Text kürzer. Eine gemeldete Beispielmail (kein Klartextteil, 45 KB HTML) hat heute 0 Zeichen und keinen Link, mit der Probelösung 7.067 Zeichen und 10 Links.

Zwei weiter gefasste Fassungen (Größen auch aus Stilregeln, `rem`, `font:`, `<font size>`) hätten höchstens 36 Mails ohne Klartextteil mehr verändert, aber mehrere Wege geöffnet, versteckten Text durchzubringen. Die enge Fassung in Teil 1 macht dieselben 299 leeren Mails lesbar.

Drei Mails mit entferntem Text bleiben leer, eine wegen „Farbe wie Hintergrund“, zwei wegen `display:none` über eine Stilregel. Das ist nicht Teil dieses Auftrags.

### 1.3 Zweiter Fund: Die Kurzform `font:` wird übergangen

`parseDecls` (internal/sanitize/css.go) kennt nur `font-size`. `font:0/0 a` versteckt Text im Mailprogramm und wird heute nicht erkannt. Ebenso wenig erkennt es `font-size:0 ! important` mit Leerzeichen nach dem Ausrufezeichen, was im Browser gilt.

### 1.4 Vergleich mit dem Browser und bekannte Lücken

Die Probelösung lief gegen Chromium: 24.000 zufällig erzeugte Fälle mit äußerer Größe 0 und gemischten, auch kaputten Angaben in `style`, einfachen Stilregeln und `<font>`. In keinem kam Text durch, der im Browser höchstens 2 px groß ist. Die Gegenprüfung hat das mit einem eigenen Nachbau und einem treffsichereren Generator wiederholt: 24.000 Fälle, in 12.853 wurde aufgehoben, 0 falsch durchgelassen. [^zufall]

Eine Lücke bleibt: PostKauz wertet nur einfache Stilregeln aus und rechnet relative Größen nicht mit. Verkleinert eine nicht ausgewertete Regel den Text mit `!important` oder per Animation (verschachtelte Selektoren, `@media`, `@supports`, `@layer`, `*`, Pseudoklassen, Attribut- und Mehrfachselektoren, `@keyframes`, CSS-Escapes, Regeln nach `@import` oder in `<!-- -->`), ist er im Browser unsichtbar und erscheint trotzdem. Dasselbe gilt für kleine relative Größen weiter innen (16 px, darin zweimal `font-size:13%`). Beispiel: `<style>div p{font-size:0 !important}</style>` und `<p style="font-size:16px">`. Alle diese Wege gehen heute schon ohne äußere 0; mit äußerer 0 kommen sie durch A19 dazu. Wer das ausnutzen will, braucht A19 also nicht. Alle Mails mit solchen Regeln pauschal zu sperren träfe viele echte Newsletter, denn Regeln wie `u + #body a{font-size:inherit !important}` sind verbreitet (Annahme, nicht gemessen).

[^zufall]: Nachtrag 23.12.2026: Die Zahlen in diesem Absatz sind überholt. Der Zufallsgenerator lief im Kreis (ungenaue Zahlen in JavaScript); auch von 20.000 Fällen der Bau-Sitzung waren nur wenige hundert verschieden. Es gelten die Zahlen der Gegenprüfung des Zweigs: 30.000 verschiedene Mails, in 14.643 aufgehoben, 0 falsch durchgelassen; dazu ein zweiter Generator mit 28.000 Mails und 252.129 Texten, 68.433 aufgehoben, 0 falsch.

## 2 Auftrag an die Bau-Sitzung

Vorab (Zustimmung des Betreibers): „Ja, A19 bauen“ auf die Frage „Soll PostKauz A19 gebaut werden, damit [Dienst]-Mails nicht mehr leer sind?“ (Entscheidungskarte, 23.12.2026, 12:55 Uhr). Text der Option: „Ein Cloud-Thread baut auf eigenem Zweig und öffnet einen Entwurf (Pull Request). Tausch, Merge, Tag und Release frage ich später einzeln.“ Das gilt für Bau, Zweig und Pull Request als Entwurf, nicht für Tausch, Merge, Tag oder Release. Ohne diesen Satz startet die Sitzung nicht. Der Auftrag enthält keine neue Ausnahme zu ADR-009.

Lies zuerst CLAUDE.md, docs/sicherheit.md Abschnitt 7, internal/sanitize (html.go, css.go, sanitize_test.go), `reprocess` in internal/mailsync/analyze.go, `ReprocessCandidates` und `BumpCleanVersion` in internal/store/bodies.go sowie auftraege/A16_vorlagen.md (Teil 5 als Muster für den Abschluss). Lege Abschnitt 1, 2 und 4 als auftraege/A19_schriftgroesse.md ab, ohne den Kurzteil und Abschnitt 3, mit „Betreiber“ statt des Namens; setze A19 in CLAUDE.md als aktuellen und A16 als abgeschlossenen Auftrag (erster Commit).

**Basis:** Spitze von `main` beim Start, eigener Zweig. Zeilenangaben vor jedem Einbau nachsehen. **Nummern:** die nächsten freien, voraussichtlich 0.3.0-rc17, D25, betrieb.md 1.7k, Frage 112, `CleanVersion` 5.

**Umfang:** kein Schema-Upgrade, keine neue Abhängigkeit, keine neue Operation. Das Repository ist öffentlich: Testmails sind erfunden, Adressen nur unter `example.com`, `example.org`, `example.net` oder `.invalid`. Keine echten Absender, Texte, Links oder Mail-IDs aus dem Postfach des Betreibers, auch nicht in Commit oder Pull Request.

### Teil 1 Schriftgröße vererben statt Teilbaum verwerfen (internal/sanitize)

- (a) `font-size` kommt aus `hiddenBy` heraus. Der geerbte Zustand (`ctx`) bekommt ein eigenes Merkmal „zu klein“ mit Grund. Gesetzt wird es wie heute: Die am Element geltende `font-size` (Stilregeln, dann `style`, die letzte Angabe zählt) erfüllt `tinyLength(v, 2, 0.125, 12.5)`. Neu: Die Zahl 0 gilt mit jeder Einheit (nur Buchstaben oder `%`) als zu klein, auch bei `mm`, `cm`, `in`, `pc` und anderen; `0\9` und `0 !ie` zählen nicht. Der Grund bleibt `font-size:0`, bei einer Stilregel mit Selektor. Text in diesem Zustand gilt als versteckt (`textHidden`), der Teilbaum wird aber weiter durchlaufen.
- (b) **Aufheben ist die enge Ausnahme.** Ein Element hebt ein geerbtes „zu klein“ nur auf, wenn alle Bedingungen zutreffen:
  1. Sein eigenes `style`-Attribut enthält `font-size`. Größen aus `<style>`, das Attribut `<font size>` und die Kurzform `font:` heben nie auf.
  2. **Jede** `font-size` am Element, im `style` und in jeder passenden Stilregel, auch eine später überschriebene, ist streng lesbar: Ziffern, wahlweise mit Punkt und Nachkommastellen, direkt gefolgt von `px`, `pt`, `pc`, `mm`, `cm` oder `in`, umgerechnet mehr als 2 px und nach `tinyLength` nicht zu klein; oder eines der Wörter `xx-small` bis `xxx-large`. Nicht lesbar in diesem Sinn sind also auch `em`, `rem`, `%`, `inherit`, `initial`, `calc()`, `var()`, Zahlen ohne Einheit und jedes Unbekannte. Geprüft wird der Wert nach dem Abtrennen von `!important`, ohne Unterschied zwischen Groß und Klein; `font-size:16px !important` hebt also auf.
  3. Weder im `style` noch in einer passenden Stilregel steht `font` oder `all`, gleich mit welchem Wert. Dieser Vermerk und der aus 2 dürfen beim Zusammenführen der Regeln nicht verloren gehen.
  4. Das ganze `style`-Attribut ist einfach gebaut (Positivliste, nicht Sperrliste): kein `/*`, und jedes Stück zwischen zwei `;` ist leer oder hat die Form `name:wert`. Der Name besteht aus `a-z`, `A-Z` und `-`. Leerraum ist nur Leerzeichen, Tab und Zeilenumbruch. Der Wert besteht aus Ziffern, ASCII-Buchstaben, Leerraum und `. , # % / + _ : ! -`, dazu Text in paarigen Anführungszeichen (nur Buchstaben, Ziffern, Leerzeichen und `. , _ -`) und nicht verschachtelte runde Klammern (dieselben Zeichen wie der Wert ohne `!`, dazu `? & = ~ @`; der Inhalt darf ganz in Anführungszeichen stehen). Alles andere, etwa Rückstrich, `{}`, `[]`, Umlaute oder geschützte Leerzeichen, heißt: hebt nicht auf.

  Im Zweifel bleibt der Text versteckt; das ist Absicht und gehört in die Doku.
- (c) Alle anderen Gründe (`display:none`, `visibility`, `opacity`, `max-height:0`, `transform`, `clip`, `mso-hide` und so weiter) wirken wie bisher auf den ganzen Teilbaum. Eine innere Schriftgröße hebt sie nie auf. Die Farbprüfung gilt auch für Text, dessen Größe wieder lesbar ist.
- (d) `parseDecls`: Die Kurzform `font:` wirkt nur versteckend. Die Größe ist das erste Wort, das mit einer Zahl beginnt und eine Einheit hat oder 0 ist (vor einem `/`); Wörter, reine Gewichte und Winkel (`10deg`) davor werden übergangen. Die Kurzform zählt nur, wenn nach der Größe noch eine Schriftfamilie steht. Ist die Größe zu klein, gilt `font-size:0` für diese Stelle der Reihenfolge; eine spätere `font-size` überschreibt sie wie im Browser. Eine lesbare Kurzform ändert nichts: `font-size:0;font:16px Arial` bleibt versteckt wie heute, und `font:0/0 a;font:16px Arial` ebenfalls; das ist Absicht und gehört in die Doku. `!important` wird auch mit Leerraum nach dem `!` abgetrennt.
- (e) Umgebung im zu kleinen Bereich: Leerraum trennt weiter Wörter, wird aber nicht als versteckter Text gemeldet. Auch geschützte Leerzeichen und der Leerraum am Rand eines versteckten Textstücks trennen Wörter. Das Zeichen eines `<li>` erscheint, wenn das `<li>` selbst nicht zu klein ist; der Zustand seiner Kinder zählt nicht. **Links:** Ist das `<a>` selbst zu klein (nach (a) und (b)) und hat der Link weder lesbaren Text noch ein Bild größer als ein Zählpixel, erscheint er weder im Text noch in `links`; ein Bild in einem anders versteckten Bereich zählt nicht. Alle anderen Links bleiben unverändert. **Alternativtexte** im zu kleinen Bereich erscheinen nur, wenn das Bild selbst nach (b) aufhebt (MJML setzt am Bild `font-size:13px`); sonst gelten sie als versteckter Text.
- (f) Dieselbe Funktion prüft ausgehende Entwürfe (`hidden_text_in_draft`, internal/compose/body.go) sowie HTML-Anhänge und angehängte Mails (internal/extract). Beides ändert sich mit: Ein Entwurf mit Größe 0 außen und nach (b) lesbarer Größe innen wird nicht mehr abgelehnt; einer mit `font:0/0 a` um Text wird neu abgelehnt (`<font size>` in einem Bereich mit Größe 0 wird wie heute abgelehnt). `CleanHTML` bleibt unverändert; prüfe und belege mit einem Test, dass ein so angenommener Entwurf nach `CleanHTML` nicht doch versteckten Text enthält (etwa wenn nur die innere Größe entfernt würde).

### Teil 2 Bestand neu aufbereiten

- (a) `CleanVersion` 5. Neu aufbereitet werden Nachrichten mit Stand 3 oder 4, bei denen `hidden_text = 1` ist oder `plainHTMLCond` zutrifft; alle übrigen ab Stand 3 hebt `BumpCleanVersion` wie bisher ohne Neuaufbereitung, jetzt aber in Paketen von höchstens 5.000 Zeilen je Transaktion. Ältere (unter `fullCleanBelow`) wie bisher ganz. Vorauswahl und UPDATE müssen dieselbe Bedingung benutzen; Namen und Kommentare (`ReprocessItem.PlainHTML`, Meldung „no HTML in the plain part“) anpassen.
- (b) Grenzen, in CHANGELOG und docs/betrieb.md nennen: 73 Mails im Bestand haben kein Kennzeichen und bleiben, wie sie sind (dort ändern sich nur Text oder Links, kein Text war entfernt worden). Schon ausgezogene HTML-Anhänge bleiben auf altem Stand. Nachrichten mit `font:0/0 a` ohne Kennzeichen behalten ihren alten Text (im Bestand des Betreibers kein Fall). Das alles nachzuziehen bräuchte eine Neuaufbereitung des ganzen Bestands. Bei einer Antwort auf eine neu aufbereitete Mail kann sich das Zitat ändern; eine offene Freigabe kann dann `approval_stale` werden. Das im Bau prüfen und in docs/betrieb.md nennen.
- (c) Dauer messen: ein erfundener Bestand mit rund 60.000 Nachrichten, davon 9.000 mit Kennzeichen, einige mit Anhängen, mit drei Konten. Der Abschlussbericht nennt die Gesamtdauer je Konto und die längste einzelne Schreibtransaktion. Im Betrieb laufen drei Sync-Prozesse auf derselben Datenbank; dauert eine Transaktion länger als 2 Sekunden, die Pakete verkleinern. (A05: 61.370 Zeilen in einem UPDATE 1,6 s in der Cloud, docs/protokolle/A05_stand.md.)
- (d) Rückweg: rc16 lässt Stand 5 stehen und zeigt die besseren Texte weiter. Nachrichten, die rc16 danach mit Stand 4 spiegelt, holt rc17 beim nächsten Tausch nach. Test nach dem Muster von `TestA05ReprocessOnlyPlainHTML` (internal/mailsync/a05_plainhtml_test.go): Stand 4 mit Kennzeichen → neu aufbereitet, Stand 4 ohne → nur gehoben, Stand 3 mit HTML im Klartext → neu aufbereitet, zweiter Lauf → nichts.
- (e) `sync --json` nennt neu `cleaned` (Zahl der neu aufbereiteten Nachrichten dieses Laufs, immer, auch 0) und, nur wenn wahr, `cleanup_deferred` (vorzeitig beendet, Rest im nächsten Lauf). Beide Werte gibt es intern schon (`reprocess`, `cleanupDeferred`). JSON-Schema und docs/cli.md mitziehen. Das Log nennt zusätzlich die Dauer.

### Teil 3 Tests

- Erfundene MJML-Mail (Tabellen, `font-size:0px` an der Zelle, Text in `div` mit `font-size:16px`, Schaltfläche mit Link, Bild mit `font-size:13px`), einmal ohne Klartextteil und einmal als multipart/alternative mit gleichem Inhalt: Text und Link da, `hidden_text` falsch, `text_source` `html` beziehungsweise `plain`, keine Warnung `alternative_mismatch`. Die Fassung ohne Klartextteil geht durch den ganzen Weg (Sync, `messages.get`, `threads.get`, Suche findet ein Wort daraus).
- Dieselbe Mail mit einem zusätzlichen Satz an der äußeren Zelle ohne eigene Größe: Der Satz fehlt, `hidden_text` ist wahr, der übrige Text ist da.
- Tabelle über Teil 1 (a) bis (e), je Zeile ein Fall, versteckend und aufhebend; dazu Größe 0 innen in lesbarem Text, `display:none` und `opacity:0` außen mit lesbarer Größe innen (bleibt versteckt), weiß auf weiß nach dem Aufheben (bleibt versteckt), Schriftfamilie in Anführungszeichen neben `font-size:16px` (hebt auf).
- **Pflichtfälle, die versteckt bleiben müssen** („außen 0“ heißt Elternelement mit `font-size:0`; der Text darf nicht erscheinen, `hidden_text` ist wahr):
  1. `<html style="font-size:0">` und `<p style="font-size:1rem">`; ebenso `<style>html{font-size:1px}</style>`, außen 0, innen `1.5rem`
  2. `<p style="font-size:0;font:16px">` und `<p style="font-size:0 !important;font:16px Arial">`
  3. `<style>.x{font-size:0 !important}</style><p class="x" style="font:16px Arial">`
  4. außen 0, innen je einmal `font:bold 14px/20px Arial`, `font-size:16 px`, `font-size:2pt`, `font-size:14`, `font-size:1.5em`, `font-size:200%`
  5. außen 0, innen `style="/*;font-size:16px;*/"`, `style="font-family:'a;font-size:16px;b'"`, `style="background:url(a;font-size:16px;b)"`, `style="x:(];font-size:16px;)"`, `style="{;font-size:16px;}"`, `style='background:url(a"b) ")c;font-size:16px;d(" url(a"b)'`, ein Zeilenumbruch in Anführungszeichen
  6. außen 0, innen `font-size:16px` mit geschütztem Leerzeichen (U+00A0) vor dem Namen, vor und nach dem Wert, mit U+000B vor dem Wert, mit `font-sİze` (U+0130)
  7. außen 0, innen `<font size="3">` und `<font size="x">`
  8. außen 0, innen Klasse aus `<style media="print">` mit `font-size:16px`, ebenso ohne `media`
  9. `<style>.b{font-size:16px}.a{font-size:0}</style>`, außen 0, innen `class="a b"`
  10. außen 0, innen `class="a" style="font-size:16px"` mit je einer Regel: `.a{font-size:0 !important}`, `.a{font-size:0 !important;font-size:16px}`, `.a{font-size:0 ! important}`, `.a{font-size:inherit !important}`, `.a{font-size:100% !important}`, `.a{font-size:0.001in !important}`, `.a{font:inherit !important}`, `.a{all:inherit !important}`
  11. außen 0, innen im `style` `font-size:inherit !important;font-size:16px`, `font:inherit !important;font-size:16px`, `font-size:calc(0px) !important;font-size:16px`, `font-size:16px;all:inherit`
  12. außen 0, darin 16 px, darin `font-size:0mm`
  13. außen 0, darin `<img alt="…">` ohne eigene Größe; ein Link mit `style="font-size:0"` am `<a>` erscheint weder im Text noch in `links`
  14. ohne äußere 0: `font:0/0 a`, `font:350 0/0 a`, `font:oblique 10deg 0/0 a`, `font-size:0 ! important`
- Die Lücke aus 1.4 bekommt je einen Fall für verschachtelten Selektor, `@media` und zweimal `13%`, mit Kommentar, dass er eine Grenze beschreibt und kein Ziel.
- Sichtbar bleiben müssen: `font-size:0\9`, `font-size:0 !ie` und `font:0` ohne Schriftfamilie (ohne äußere 0); außen 0 mit innen `font-size:16px !important`; zwei lesbare `<span>` mit `&nbsp;` dazwischen ergeben zwei Wörter.
- Die 33 Verstecktechniken, die Fehlalarm-Tests und der Fuzz-Test laufen unverändert weiter; `font:0/0 a` kommt als weitere Technik dazu. Muss ein bestehender Test geändert werden, steht der Grund im Abschlussbericht.
- Korpus: die MJML-Mail als weiterer Sonderfall in internal/corpus/s16.go, sofern alle übrigen Nachrichten ihre Bytes behalten (sie ersetzt dann eine weitere Einzelnachricht); sonst nur als Testdatei in internal/sanitize, mit Begründung.

### Teil 4 Dependabot (kleiner Zusatz, eigener Commit)

`.github/dependabot.yml`: für `gomod` und `github-actions` je `cooldown: default-days: 7`. Laut GitHub-Doku wartet Dependabot bei Versions-Updates ohne Angabe 3 Tage; Sicherheits-Updates sind von der Wartezeit ausgenommen ([Dependabot options reference](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference), Fassung vom 09.12.2026). Sieben Tage geben mehr Abstand zu frisch gekaperten Paketen. `default-days` gilt dort für alle aufgeführten Paketverwaltungen, auch diese beiden.

### Teil 5 Abschluss

- Doku: docs/sicherheit.md Abschnitt 7 (Vererbung, was aufhebt und was nicht, Kurzform `font:`; Grenzen ergänzen: `!important` hat keinen Vorrang; Größen aus Stilregeln, `font:` und `<font size>` heben nie auf; die Lücke aus 1.4 mit Beispiel; `visibility:visible` innerhalb eines versteckten Bereichs bleibt versteckt, Quirks-Mode), docs/mcp.md Abschnitt 5, docs/datenmodell.md (`clean_version` 5), docs/testkorpus.md, docs/cli.md falls betroffen, CHANGELOG „Unreleased“, docs/roadmap.md (Stand, neuer Punkt mit Haltepunkt Gegenprüfung → D25; Entschiedene Frage zu Teil 1 (b) und Teil 2 (b) mit „Default des Auftrags, Einspruch bis zum Merge“; Punkt 0z als erledigt vermerken: D24 bestanden, Merge `d0b24bb`).
- docs/betrieb.md: Rückweg von rc17 auf rc16, kein Rückbau an Datenbank oder Konfiguration.
- `make check`, `make cross`, `make pii-check` grün; `make integration` mit Docker, sonst sagen, dass es fehlt. `make race` läuft am Pull Request in der CI. Dort müssen `test`, `race`, `vuln`, `cross` und CodeQL grün sein. `lint` ist im Berichtsmodus und schon auf `main` rot (197 Befunde bei A16): vor dem Release-Build mit dem Lauf auf `main` vergleichen und eigene neue Befunde beheben.
- Abnahmeskript docs/abnahme_D25.ps1 und .md nach D24: `-ExpectVersion 0.3.0-rc17`, `-OldVersion 0.3.0-rc16`, altes Programm `postkauz-rc16.exe`, `-AuditSince` auf den Beginn von rc16 (`2026-12-23T08:31:00+01:00`). B.1 aus D24 (Handgriffe in Gmail) entfällt, B.2 (zehn Minuten Betrieb ohne neue BUSY-Zeile) bleibt; 3.3d und die Angaben zu Vorlagen in R.6 neu fassen, weil rc16 sie schon kennt.
  - Neu in Teil A: Pflichtangabe `-ProbeMessage <ID>`. Das Skript liest diese Nachricht vor dem Tausch und nach den zwei Läufen als JSON und schreibt nur Textlänge, Zahl der Links und `hidden_text_removed` ins Protokoll, nie Text, Betreff oder Absender. Erwartet: vorher Länge 0, nachher größer als 0; sonst FAIL. War die Länge schon vorher größer als 0, WARN. Die .md nennt, ob ein FAIL hier den Rückweg auslöst: ja, wie bei jedem FAIL in Teil A.
  - Neu in Teil A: Die Neuaufbereitung läuft im ersten `sync` je Konto mit, vor dessen Ende. Das Skript schreibt `cleaned` und die Dauer des Laufs je Konto ins Protokoll; wiederholt es einen gescheiterten Lauf, zählen beide Versuche zusammen. Fehlt das JSON des ersten Versuchs, schreibt das Skript „cleaned: mindestens <Zahl der Wiederholung>“; zusammengezählt wird dann nur die Dauer. `cleanup_deferred` in beiden Läufen → FAIL, nur im ersten → WARN. Der zweite Lauf muss `cleaned` 0 melden, wenn der erste nicht vorzeitig endete. Zeilen `raw message unreadable; cleanup skipped` dieser Läufe zählen; mehr als 0 → WARN. Die Zeitgrenze in `Invoke-SyncOnce` (heute 3.600 s) an der Messung aus Teil 2 (c) prüfen und mindestens das Fünffache lassen.
- Probelauf des Skripts mit PowerShell 7 unter Linux und Attrappen wie bei D24. Unter PowerShell 5.1 prüft es die Sitzung am Büro-PC.
- Build **0.3.0-rc17** nach docs/betrieb.md Abschnitt 7 aus dem letzten Commit, Nachbau in einem zweiten Klon ohne Tags bytegleich. SHA256 in Pull Request und Abschlussbericht, nicht in die Doku desselben Commits.
- Nur den Zweig pushen und einen Pull Request als Entwurf öffnen. Kein Tausch, kein Merge, kein Tag, kein Release; jeder dieser Schritte braucht danach einen eigenen Satz des Betreibers, der Merge erst nach bestandener Abnahme.

**Nicht enthalten:** Vorrang von `!important`, verschachtelte Selektoren, `@media`; die drei Mails, die aus anderem Grund leer bleiben; Mails, die nur aus Bildern bestehen; Texterkennung in Bildern.

## 4 Unsicher

- Die Dauer der ersten Neuaufbereitung am echten Bestand ist nicht gemessen. Das reine Lesen und doppelte Aufbereiten von 57.719 Mails dauerte 1 bis 3 Minuten; Schreiben und Suchindex kommen dazu.
- Von den 73 Mails ohne Kennzeichen ist nur die Zahl bekannt, nicht der genaue Unterschied. Vermutlich sind es Links um Bilder.
- Mails, deren lesbare Größe nur in einer Stilregel oder in `<font size>` steht, zeigt PostKauz weiter unvollständig; gemessen betrifft das höchstens 36 Mails ohne Klartextteil.
- Geprüft ist gegen Chromium. Gmail und Outlook filtern CSS anders.
- Rund 1.000 Mails im Bestand bleiben aus anderen Gründen ohne Text: 700 mit HTML ohne jeden Text (vermutlich nur Bilder) und 326 ohne Text und HTML (vermutlich nur Anhang). Nicht einzeln angesehen.
- Die Probelösung lief mit den Tests von sanitize, compose und extract, eine frühere Fassung auch mit mimeparse, mailsync und drafts. `make check` im Ganzen, Integration und Windows liefen damit nicht.
