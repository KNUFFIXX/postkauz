<#
.SYNOPSIS
    Abnahme D21 (PostKauz, Auftrag A15 "Alltag 8: Zeiten mit Ortsbezug,
    Doppelzeile bei eigenen gesendeten Mails, Restfunde aus A14"):
    Umstellung des Dauerbetriebs von 0.3.0-rc12 auf 0.3.0-rc13 mit zwei
    vollstaendigen Laeufen und Rueckweg (Teil A) und Proben zur Zeitzone
    der Ausgaben, zur Doppelzeile bei einer aus einem Entwurf gesendeten
    Mail und zu copy_trashed ueber ein IMAP-Mailprogramm (Teil B).

.DESCRIPTION
    Laeuft auf dem Buero-PC (Windows 11, Windows PowerShell 5.1) am
    Live-Datenverzeichnis des Dauerbetriebs, ohne Go und ohne Docker.
    Anleitung: docs/abnahme_D21.md. Claude fuehrt das Skript aus.
    Muster: abnahme_D20.ps1 (Tausch, zwei Laeufe, Rueckweg, Teil B ueber den
    MCP-Server, S1 bis S4, W1 bis W3, K-a bis K-f, N1 bis N7); D20 bleibt
    als Protokoll unveraendert. Neu: die Funde W1, K1 bis K8, K10, K11, X1
    und X2 aus den Gegenpruefungen und der Abnahme D20 sind behoben
    (abnahme_D21.md, Abschnitt 9).

    Konfiguration: D21 aendert die echte Konfiguration nicht. Nur B.1 legt
    eine temporaere Kopie neben config.toml an (mit [output] time_zone =
    "Europe/Berlin"), benutzt sie fuer zwei lesende Aufrufe und loescht sie
    mit Remove-TempConfig (S2: loeschen und mit Test-Path nachpruefen).

    PATH: Alle Aufrufe laufen mit dem PATH der geplanten Aufgaben (Machine
    und User aus der Registry), wie D20.

    Teil A "Umstellung" (Standard):
      Teil 0  Voraussetzungen (aendert nichts): wie D20; die Zeile
              [output] time_zone (FAIL, wenn gesetzt: 0.3.0-rc12 startet
              mit dem Schluessel nicht), duplicate_groups (jetzt schon vor
              dem Tausch lesbar).
      Teil 1  Mit rc12: laufende Sicherung abwarten (K-d), Aufgaben anhalten
              und abschalten, doctor vorher, offene Entwuerfe, Marke im
              Audit, Sicherung nur mit -BackupTo.
      Teil 2  Programm tauschen (altes als postkauz-rc12.exe); doctor
              nachher: Schema 22, keine neue Warnung, pdftotext.probe;
              duplicate_groups je Konto; Zeitzone der Ausgaben (2.9).
      Teil 3  ZWEI vollstaendige Laeufe mit rc13 (S1: Exit 0 und das
              erwartete Ereignis des Laufs); nach dem zweiten:
              duplicate_groups.
      Teil 4  Aufgaben wieder an, nur ohne FAIL. Sonst kommt rc12 zurueck
              (E.0); W1/N5: bleiben Aufgaben aus, sagt eine Zeile
              "AUFGABEN AUS: ..." welche und warum. Erst NACH 4.1 (Aufgaben
              wieder an) zaehlt 3.1i aus dem Bestand die Entwuerfe
              sent_by_human, deren Nachricht vor created_at minus 2 Minuten
              liegt (W1 aus D20: nicht mehr bei abgeschalteten Aufgaben;
              nur INFO/WARN, nie FAIL; je Konto hoechstens 100).

    Teil B (-TeilB -SelfAccount <konto> -AgentKeyFile <datei> -Tasks ...,
    nach Teil A; in D21 sendet NIEMAND etwas, auch nicht der Mensch).
    Reihenfolge: B.1, B.2, B.3, B.9 (finally):
      B.1  Zeitzone der Ausgaben (A15 Teil 1; ohne Handgriff): temporaere
           Konfiguration mit [output] time_zone = "Europe/Berlin" neben
           config.toml; draft show <juengster Entwurf> --json und show
           <juengste Nachricht im Posteingang> --json mit beiden
           Konfigurationen: einmal ...Z, einmal +01:00 bzw. +02:00,
           derselbe Zeitpunkt; Kopie loeschen und nachpruefen.
      B.2  -StarSentDraft <ID> (A15 Teil 2): Entwurf sent_by_human ueber
           message_id; seine gesendete Mail: Stern setzen, Lauf, Stern weg
           und sofort wieder (zwischen zwei Laeufen), Lauf: weiter genau
           ein Treffer (mit rc12 zwei). SKIP "Klicks nicht im selben Lauf"
           auch, wenn ein Ordner der Mail zwischen Ansage und Bestaetigung
           gespiegelt wurde (K1); SKIP statt FAIL, wenn die Suche den
           Betreff nicht findet (K3).
      B.3  Entwurf T; JETZT: der Mensch loescht T in einem IMAP-Mailprogramm,
           das geloeschte Nachrichten in den Papierkorb verschiebt (Default
           Thunderbird); nach zwei vollstaendigen Laeufen abandoned mit
           copy_trashed (A15 Teil 0 (b), W2 aus D20).
      B.9  in finally: T verwerfen, soweit offen; Hinweis, wenn die Mail aus
           B.2 noch einen Stern traegt.

    Start: im Hintergrund (Start-Process, Protokoll mitlesen mit
    Get-Content -Wait), nicht synchron; abnahme_D21.md Abschnitte 3, 5, 6.

    Modus "Rueckweg" (-Rueckweg): nach betrieb.md 1.7g (kein Schema-Upgrade,
      keine neue Herkunft einer Aktion; [output] MUSS vorher aus der
      Konfiguration, sonst FAIL R.0p und nichts geaendert): R.0j gehaltene
      Entwuerfe, R.0l mit copy_trashed geschlossene Entwuerfe, R.0n
      duplicate_groups, R.0k [imap] command_timeout (nur INFO), R.0o
      laufende Aufgaben ausserhalb von -Tasks (S3), R.2 keine Aktion
      draft_update/draft_discard offen; W3: FAIL in R.1 (nichts getauscht)
      -> Aufgaben wieder an, wenn rc13 noch an seinem Platz liegt.

    Jede Pruefung ist eine Zeile "OK <Nr> ...", "FAIL <Nr> ...", "WARN
    <Nr> ...", "INFO <Nr> ..." oder "SKIP <Nr> ...". Adressen, Mailtext
    und Betreff von Mails, Ordnernamen, Schluessel, Konto- und
    Aufgabennamen stehen nie im Protokoll (Konten als "Konto <n>", Aufgaben
    als "Aufgabe <n>"; W2: in jedem Modus werden alle Konten aus accounts
    list vor der ersten Protokollzeile maskiert). Ausnahme: der Betreff des
    Probe-Entwurfs T erzeugt das Skript selbst (synthetisch, "D21 Probe
    ..."); er steht zum Wiederfinden in der Zeile "JETZT". S4: Pfade stehen
    nur als Platzhalter im Protokoll (<Programm>, <Ordner des Programms>,
    <Datenordner>, <Konfiguration>, <neues Programm>, <Ablage>,
    <Sicherungsordner>, <Datei mit dem Agentenschluessel>, <Protokoll>,
    <Ordner des Protokolls>, <pdftotext>; jeder andere absolute Pfad als
    <Pfad>; K6: eine Zeile mit einem uebrigen Pfad mit Leerzeichen wird
    weggelassen). Vorletzte Zeile (Teil A): "Stand: <Programm> meldet ...;
    postkauz-rc12.exe: ..."; letzte Zeile: "D21: <n> OK, <m> FAIL, <w>
    WARN, <s> SKIP". Exit 0 nur ohne FAIL.

.PARAMETER Exe
    Pflicht: das Programm des Dauerbetriebs (postkauz.exe). Kein Standard.

.PARAMETER NewExe
    Teil A: das neue Programm (postkauz-windows-amd64.exe, Build
    0.3.0-rc13); daneben SHA256SUMS. Rueckweg, optional: rc13 fuer die
    Pruefung der Aktionen, wenn postkauz.exe fehlt.

.PARAMETER DataDir
    Pflicht: Live-Datenverzeichnis. Kein Standard.

.PARAMETER Config
    Pflicht: Live-Konfiguration (config.toml). Kein Standard.

.PARAMETER BackupTo
    Optional, empfohlen: Ordner einer Sicherung vor dem Tausch.

.PARAMETER Accounts
    Teil A und Rueckweg: alle Konten (mit Komma).

.PARAMETER Tasks
    Teil A, Rueckweg und Teil B (BV.9), Pflicht: alle geplanten Aufgaben,
    die PostKauz dauerhaft betreiben (sync --watch, mcp --http, audit
    export), mit Komma. NICHT die Sicherungsaufgabe. Teil B haelt keine
    Aufgabe an.

.PARAMETER ExpectSha256
    SHA-256 der neuen Programmdatei (CHANGELOG, Abschnitt 0.3.0-rc13).

.PARAMETER ExpectVersion
    Version des neuen Programms (Standard 0.3.0-rc13).

.PARAMETER OldVersion
    Version des alten Programms (Standard 0.3.0-rc12). Lesetest: 0.0.0-probe.

.PARAMETER Rueckweg
    Statt der Umstellung den Rueckweg auf das alte Programm.

.PARAMETER KeepStdioMcp
    Der stdio-MCP der Claude-App darf weiterlaufen (Tausch per Umbenennen).

.PARAMETER TeilB
    Teil B statt Teil A (braucht -SelfAccount, -AgentKeyFile und -Tasks).

.PARAMETER SelfAccount
    Teil B: das eigene Konto (nie das geteilte ohne Anweisung).

.PARAMETER SelfAddress
    Teil B, optional: eigene Adresse (sonst aus accounts list). Nie im
    Protokoll.

.PARAMETER AgentKeyFile
    Teil B, Pflicht fuer B.3: Datei mit dem API-Schluessel eines Agenten
    (pk_key_...). B.2 sucht damit ueber MCP, ohne als Mensch an der CLI;
    B.1 braucht ihn nicht. Nie im Protokoll.

.PARAMETER StarSentDraft
    Teil B, B.2: ID eines Entwurfs des eigenen Kontos mit sent_by_human und
    sent_detected_by message_id, dessen gesendete Mail (sent_message_id) in
    Gesendet liegt und keinen Stern traegt. Ohne: SKIP B.2.

.PARAMETER Steps
    Teil B, optional: nur diese Schritte (Standard B.1,B.2,B.3). Die
    Reihenfolge legt das Skript fest.

.PARAMETER AuditSince
    Teil A: Beginn der Zaehlung im Audit fuer 0.14 (Standard 2026-12-04,
    Beginn von rc12 im Dauerbetrieb).

.PARAMETER ExtractMessages
    Teil A, optional: lokale Nachrichten-IDs (mit Komma), deren Anhaenge
    aus dem Betrieb als gescheitert bekannt sind (attach list nur fuer
    diese, K-a).

.PARAMETER WaitBackupMinutes
    Teil A und Rueckweg: so lange auf eine laufende Sicherung warten, bevor
    Aufgaben angehalten werden (Standard 30; K-d).

.PARAMETER WaitPushMinutes
    Teil B: Frist fuer das Ablegen einer Kopie (Standard 12).

.PARAMETER WaitRunMinutes
    Teil B: Frist fuer einen weiteren vollstaendigen Lauf (Standard 10,
    hoechstens 5 Minuten bis zum Lauf ueber alle Ordner).

.PARAMETER WaitEditMinutes
    Teil B: Frist fuer einen Handgriff samt Lauf (Standard 20).

.PARAMETER LogFile
    Protokolldatei. Standard: D21_windows.txt (Teil B: D21_teilB.txt) neben
    dem Programm. Fuer den Lesetest eine eigene Datei angeben.

.EXAMPLE
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D21.ps1 -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe <Ablage>\postkauz-windows-amd64.exe -ExpectSha256 <sha256> -Accounts <konto1>,<konto2> -Tasks "<Aufgabe 1>,<Aufgabe 2>" -KeepStdioMcp -BackupTo '<Sicherungsordner>'

.EXAMPLE
    Lesetest vor dem Tausch (aendert nichts; erwartet nur 0.4 und E.2 als FAIL):
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D21.ps1 -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe <Ablage>\postkauz-windows-amd64.exe -ExpectSha256 <sha256> -Accounts <konto1>,<konto2> -Tasks "<Aufgabe 1>,<Aufgabe 2>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile <Ablage>\D21_lesetest.txt

.EXAMPLE
    Rueckweg:
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D21.ps1 -Rueckweg -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe <Ablage>\postkauz-windows-amd64.exe -Accounts <konto1>,<konto2> -Tasks "<Aufgabe 1>,<Aufgabe 2>" -KeepStdioMcp

.EXAMPLE
    Teil B:
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D21.ps1 -TeilB -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -SelfAccount <eigenes Konto> -AgentKeyFile '<Datei mit dem Agentenschluessel>' -Tasks "<Aufgabe 1>,<Aufgabe 2>" -StarSentDraft <id>
#>
param(
    [string] $Exe = '',
    [string] $NewExe = '',
    [string] $DataDir = '',
    [string] $Config = '',
    [string] $BackupTo = '',
    [string[]] $Accounts = @(),
    [string[]] $Tasks = @(),
    [string] $ExpectSha256 = '',
    [string] $ExpectVersion = '0.3.0-rc13',
    [string] $OldVersion = '0.3.0-rc12',
    [switch] $Rueckweg,
    [switch] $KeepStdioMcp,
    [switch] $TeilB,
    [string] $SelfAccount = '',
    [string] $SelfAddress = '',
    [string] $AgentKeyFile = '',
    [string] $StarSentDraft = '',
    [string[]] $Steps = @(),
    [string] $AuditSince = '2026-12-04',
    [string[]] $ExtractMessages = @(),
    [int] $WaitBackupMinutes = 30,
    [int] $WaitPushMinutes = 12,
    [int] $WaitRunMinutes = 10,
    [int] $WaitEditMinutes = 20,
    [string] $LogFile = ''
)

$ErrorActionPreference = 'Stop'
# Mit powershell.exe -File kommen Listen ("a,b") in PS 5.1 als ein Text an:
# selbst trennen.
function Split-List {
    param([string[]] $L)
    return @($L | ForEach-Object { $_ -split ',' } | ForEach-Object { $_.Trim() } | Where-Object { $_ })
}
$Accounts = Split-List $Accounts
$Tasks = Split-List $Tasks
$Steps = Split-List $Steps
$ExtractMessages = Split-List $ExtractMessages
if ($Steps.Count -eq 0) { $Steps = @('B.1', 'B.2', 'B.3') }
$SelfAccount = $SelfAccount.Trim()
$StarSentDraft = $StarSentDraft.Trim()
$script:Utf8 = New-Object System.Text.UTF8Encoding $false
$script:NOk = 0
$script:NFail = 0
$script:NWarn = 0
$script:NSkip = 0
$script:Log = $null
$script:LogBroken = $false
$script:Fails = New-Object System.Collections.Generic.List[string]
$script:WasEnabled = @{}
$script:Started = Get-Date
$script:Mcp = $null
$script:McpIn = $null
$script:McpDead = ''
$script:AuditMark = [int64] -1
$script:MarkSince = ''
$script:Complete = $false
$script:CompleteB = $false
$script:KeepTasksOff = $false
$script:Changed = $false
# Teil 3 hat mit dem neuen Programm einen sync gestartet (dann kann es
# Aktionen der Herkunft draft_update geben, E.0d).
$script:RanNew = $false
# Rueckweg vor dem Tausch abgebrochen (Aktion offen): Aufgaben mit dem
# neuen Programm wieder an (betrieb.md 1.7c).
$script:RestartNew = $false
$script:SwapAt = $null
$script:TransientList = @()
$script:ProbeDrafts = New-Object System.Collections.Generic.List[string]
$script:RemoteBefore = $null
$script:FailedSwap = $null
$script:ProbeBefore = ''
$script:DupSwap = $null
# Teil B
$script:AgentTrash = $false
$script:DeleteAgentMay = '(unbekannt)'
# B.1: temporaere Konfiguration (Pfad, bis sie geloescht ist); B.2: die
# gesendete Mail aus -StarSentDraft; B.3: Entwurf T.
$script:TempCfg = ''
$script:StarMsg = ''
$script:B3Draft = ''
$script:StepsDone = $false
# Enden der vollstaendigen Laeufe in Teil B (B.2 nennt sie).
$script:RunEnds = New-Object System.Collections.Generic.List[object]
# K5 (D20): die zweite Pruefung auf fremde Aufgaben in Stop-Tasks schlug an
# (dann laufen Prozesse der Aufgaben vielleicht noch).
$script:SecondCheckFailed = $false
$script:K5Left = $false
$script:K5Default = 'es ist nichts getauscht, das laufende Programm bleibt; Claude klaert die in der Zeile FAIL (K5) genannten Prozesse und startet dann die Aufgaben (Abschnitt 8, Ausnahme K5)'
# W1 (D20): 4.1 hat die Aufgaben wieder eingeschaltet (erst dann 3.1i).
$script:Started41 = $false
# W1 (D20): 3.1i liest je Konto hoechstens so viele Entwuerfe.
$script:StockLimit = 100
# A14 Teil 1 (a): Toleranz der Untergrenze (Uhren von Rechner und Server).
$script:ToleranceMinutes = 2
# B.2: Bestaetigung des Handgriffs (Datei neben dem Protokoll, legt Claude
# an; ihr Pfad steht nur als Platzhalter im Protokoll).
$script:ConfirmName = 'D21_B2_erledigt.txt'
# K5: Konto- und Aufgabennamen werden in JEDER Protokollzeile durch Marken
# ersetzt (Steuerzeichen ohne Buchstaben und Ziffern, damit keine Marke
# selbst wie ein Name aussieht) und erst beim Schreiben als "Konto <n>"
# bzw. "Aufgabe <n>" ausgegeben.
$script:NameLabels = @{}
$script:NamePattern = ''
$script:NameSubPattern = ''
$script:NAccLabel = 0
$script:C1 = [string] [char] 1
$script:C2 = [string] [char] 2
$script:CA = [string] [char] 3
$script:CT = [string] [char] 4
# S4: bekannte Pfade und ihre Platzhalter (laengste zuerst).
$script:PathMap = @()
# K1: Wartezeit, nach der ein Hilfsskript mit Neustart-Schleife (60 s) ein
# Programm neu gestartet haette.
$script:RestartGuardSec = 75
try { [Console]::OutputEncoding = $script:Utf8 } catch { }
# ---------------------------------------------------------------- Hilfen

function Hide-Secrets {
    param([string] $Text)
    if ($null -eq $Text) { return '' }
    $t = [regex]::Replace($Text, 'pk_key_[A-Za-z0-9_-]+', 'pk_key_********')
    $t = [regex]::Replace($t, '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}', '<adresse>')
    return $t
}

function Get-TaskLabel {
    param([string] $Name)
    $i = [array]::IndexOf([string[]] $Tasks, $Name)
    return ($script:C1 + ($script:CT * ($i + 1)) + $script:C2)
}

# K5: zwei Muster aus allen bekannten Namen, laengste zuerst: (1) als
# ganzes Wort, davor und danach kein Buchstabe und keine Ziffer (anders als
# D16 gelten "-", "_", "." und "@" als Grenze, also auch "postkauz-<konto>");
# (2) ohne Grenze, nur in Pfaden und anderen Folgen mit "\" oder "/".
function Update-NamePattern {
    $keys = @($script:NameLabels.Keys | Sort-Object { $_.Length } -Descending | ForEach-Object { [regex]::Escape([string] $_) })
    if ($keys.Count -eq 0) { $script:NamePattern = ''; $script:NameSubPattern = ''; return }
    $alt = '(?:' + ($keys -join '|') + ')'
    $script:NamePattern = '(?<![A-Za-z0-9])' + $alt + '(?![A-Za-z0-9])'
    $script:NameSubPattern = $alt
}

function Register-TaskNames {
    foreach ($tn in $Tasks) {
        if (-not $tn) { continue }
        $k = $tn.ToLowerInvariant()
        if (-not $script:NameLabels.ContainsKey($k)) { $script:NameLabels[$k] = Get-TaskLabel $tn }
    }
    Update-NamePattern
}

function Register-AccountNames {
    param([string[]] $Names)
    foreach ($n in $Names) {
        if (-not $n) { continue }
        $k = $n.Trim().ToLowerInvariant()
        if (-not $k -or $script:NameLabels.ContainsKey($k)) { continue }
        $script:NAccLabel++
        $script:NameLabels[$k] = $script:C1 + ($script:CA * $script:NAccLabel) + $script:C2
    }
    Update-NamePattern
}

# Ersetzt Namen durch Marken: zuerst in Pfad-Folgen ohne Grenze (K5),
# dann als ganzes Wort. Gelingt das nicht, kommt die Zeile nicht ins
# Protokoll (fail closed).
function Hide-Names {
    param([string] $Text)
    if ($null -eq $Text) { return '' }
    if (-not $script:NamePattern) { return $Text }
    try {
        $eval = [System.Text.RegularExpressions.MatchEvaluator] { param($m) [string] $script:NameLabels[$m.Value.ToLowerInvariant()] }
        $ic = [System.Text.RegularExpressions.RegexOptions]::IgnoreCase
        $pathEval = [System.Text.RegularExpressions.MatchEvaluator] {
            param($m)
            $e2 = [System.Text.RegularExpressions.MatchEvaluator] { param($x) [string] $script:NameLabels[$x.Value.ToLowerInvariant()] }
            [regex]::Replace($m.Value, $script:NameSubPattern, $e2, [System.Text.RegularExpressions.RegexOptions]::IgnoreCase)
        }
        $t = [regex]::Replace($Text, '[^\s"''<>|]*[\\/][^\s"''<>|]*', $pathEval)
        return [regex]::Replace($t, $script:NamePattern, $eval, $ic)
    } catch {
        return '[Zeile nicht maskierbar, weggelassen]'
    }
}

function Hide-TaskNames {
    param([string] $Text)
    return (Hide-Names $Text)
}

# Marken als "Konto <n>" bzw. "Aufgabe <n>" ausgeben.
function Format-Labels {
    param([string] $Text)
    $ea = [System.Text.RegularExpressions.MatchEvaluator] { param($m) 'Konto ' + $m.Groups[1].Value.Length }
    $et = [System.Text.RegularExpressions.MatchEvaluator] { param($m) 'Aufgabe ' + $m.Groups[1].Value.Length }
    $t = [regex]::Replace($Text, [regex]::Escape($script:C1) + '((?:' + [regex]::Escape($script:CA) + ')+)' + [regex]::Escape($script:C2), $ea)
    $t = [regex]::Replace($t, [regex]::Escape($script:C1) + '((?:' + [regex]::Escape($script:CT) + ')+)' + [regex]::Escape($script:C2), $et)
    return $t
}

# S4 (Gegenpruefung von A13): Pfade stehen im Protokoll nur als
# Platzhalter. Register-Path merkt einen bekannten Pfad mit seinem
# Platzhalter; Hide-Paths ersetzt erst die bekannten (laengste zuerst,
# ohne Gross-/Kleinschreibung), dann jeden uebrigen absoluten Pfad
# (Laufwerk oder UNC) durch <Pfad>.
function Register-Path {
    param([string] $P, [string] $Label)
    if (-not $P) { return }
    $cands = @($P)
    try { $cands += [System.IO.Path]::GetFullPath($P) } catch { }
    foreach ($c in $cands) {
        $x = ([string] $c).TrimEnd('\')
        if ($x.Length -lt 3) { continue }
        if (@($script:PathMap | Where-Object { $_.Path -ieq $x }).Count -gt 0) { continue }
        $script:PathMap += New-Object PSObject -Property @{ Path = $x; Label = $Label }
    }
    $script:PathMap = @($script:PathMap | Sort-Object { $_.Path.Length } -Descending)
}

function Hide-Paths {
    param([string] $Text)
    if ($null -eq $Text) { return '' }
    $t = $Text
    try {
        $ic = [System.Text.RegularExpressions.RegexOptions]::IgnoreCase
        foreach ($m in $script:PathMap) {
            # Ersetzungstext: ein "$" im Platzhalter wird verdoppelt.
            $t = [regex]::Replace($t, [regex]::Escape([string] $m.Path), ([string] $m.Label).Replace('$', '$$'), $ic)
        }
        $t = [regex]::Replace($t, '(?<![A-Za-z0-9])[A-Za-z]:\\[^\s"''<>|;,]*', '<Pfad>')
        $t = [regex]::Replace($t, '\\\\[^\s"''<>|;,\\]+\\[^\s"''<>|;,]*', '<Pfad>')
        # K6 (D20): ein Pfad mit Leerzeichen, den keine Regel ganz erfasst
        # (nach <Pfad> folgen Woerter und ein Backslash), laesst die Zeile
        # weg wie im catch.
        if ($t -match '<Pfad>(?: [^\s<>\\]+)+\\') { return '[Zeile mit Pfad mit Leerzeichen nicht sicher maskierbar, weggelassen]' }
        return $t
    } catch {
        return '[Zeile mit Pfad nicht maskierbar, weggelassen]'
    }
}

# K6 (D20): den Pfad von pdftotext aus doctor --json (und seinen Ordner)
# als Platzhalter merken, bevor detail oder version ins Protokoll kommen.
function Register-PdftotextPath {
    param($Pp)
    if ($null -eq $Pp) { return }
    $p = [string] $Pp.path
    if (-not $p) { return }
    Register-Path $p '<pdftotext>'
    try { Register-Path (Split-Path -Parent $p) '<Ordner von pdftotext>' } catch { }
}

# Alles, was in eine Protokollzeile kommt: Geheimnisse und Adressen, Pfade
# (S4), Konto- und Aufgabennamen (K5).
function Protect-Text {
    param([string] $Text)
    return (Hide-Names (Hide-Paths (Hide-Secrets $Text)))
}

# Das Zeichen vor dem Text ($Tag: "OK 1.2 " usw.) wird nicht maskiert, damit
# ein Konto namens "ok" oder "info" die Zeile nicht unkenntlich macht.
function Write-Log {
    param([string] $Text, [string] $Tag = '')
    $t = $Tag + (Format-Labels (Protect-Text $Text))
    if ($script:Log) {
        try { [System.IO.File]::AppendAllText($script:Log, $t + "`r`n", $script:Utf8) } catch { $script:LogBroken = $true }
    }
    try { Write-Host $t } catch { }
}
function Limit-Text {
    param([string] $Text, [int] $MaxLines = 25, [int] $MaxChars = 1800)
    if ($null -eq $Text) { return '' }
    $t = $Text.TrimEnd()
    $cut = $false
    $lines = $t -split "`r?`n"
    if ($lines.Count -gt $MaxLines) { $t = ($lines[0..($MaxLines - 1)] -join "`n"); $cut = $true }
    if ($t.Length -gt $MaxChars) { $t = $t.Substring(0, $MaxChars); $cut = $true }
    if ($cut) { $t = $t + "`n...[gekuerzt]" }
    return $t
}

function Write-Detail {
    param([string] $Detail)
    if ($Detail) {
        foreach ($l in ((Limit-Text $Detail) -split "`r?`n")) { Write-Log $l '      ' }
    }
}
function Add-Check {
    param([string] $Nr, [string] $Desc, $Ok, [string] $Detail = '')
    if ($Ok) { $script:NOk++; $tag = 'OK' } else { $script:NFail++; $tag = 'FAIL'; $script:Fails.Add($Nr + ' ' + (Protect-Text $Desc)) }
    Write-Log $Desc ($tag + ' ' + $Nr + ' ')
    Write-Detail $Detail
}
function Add-Warn {
    param([string] $Nr, [string] $Desc, [string] $Detail = '')
    $script:NWarn++
    Write-Log $Desc ('WARN ' + $Nr + ' ')
    Write-Detail $Detail
}

function Add-Info {
    param([string] $Nr, [string] $Desc, [string] $Detail = '')
    Write-Log $Desc ('INFO ' + $Nr + ' ')
    Write-Detail $Detail
}

function Add-Skip {
    param([string] $Nr, [string] $Desc)
    $script:NSkip++
    Write-Log $Desc ('SKIP ' + $Nr + ' ')
}

# Nicht-leere Elemente eines JSON-Feldes als Liste (PS 5.1 macht aus einem
# fehlenden Feld $null und aus @($null) eine Liste mit einem Element).
function Get-Arr {
    param($V)
    return @(@($V) | Where-Object { $null -ne $_ })
}

function ConvertTo-ArgString {
    param([string[]] $List)
    $parts = New-Object System.Collections.Generic.List[string]
    foreach ($a in $List) {
        if ($null -eq $a -or $a -eq '') { $parts.Add('""'); continue }
        if ($a -notmatch '[\s"]') { $parts.Add($a); continue }
        $s = '"'
        $bs = 0
        foreach ($ch in $a.ToCharArray()) {
            if ($ch -eq [char]92) { $bs++; continue }
            if ($ch -eq [char]34) { $s += ('\' * (2 * $bs + 1)) + '"'; $bs = 0; continue }
            if ($bs -gt 0) { $s += ('\' * $bs); $bs = 0 }
            $s += $ch
        }
        $s += ('\' * (2 * $bs)) + '"'
        $parts.Add($s)
    }
    return ($parts -join ' ')
}

# Programm $Prog ohne Fenster, mit --data-dir und --config, stdout und
# stderr als UTF-8, mit Zeitgrenze; ohne Umgebungsvariablen von PostKauz.
function Invoke-Pk {
    param([string] $Prog, [string[]] $A, [int] $TimeoutSec = 1800, [switch] $NoDirs, [string] $Cfg = '')
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $Prog
    $all = $A
    $cfgUse = $Config
    if ($Cfg) { $cfgUse = $Cfg }
    if (-not $NoDirs) { $all = @('--data-dir', $DataDir, '--config', $cfgUse) + $A }
    $psi.Arguments = ConvertTo-ArgString $all
    $psi.UseShellExecute = $false
    $psi.CreateNoWindow = $true
    $psi.RedirectStandardInput = $true
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.StandardOutputEncoding = $script:Utf8
    $psi.StandardErrorEncoding = $script:Utf8
    foreach ($k in @('POSTKAUZ_KEY', 'POSTKAUZ_KEY_FILE', 'POSTKAUZ_DATA_DIR', 'POSTKAUZ_CONFIG', 'POSTKAUZ_POLICY', 'POSTKAUZ_PROFILE')) {
        if ($psi.EnvironmentVariables.ContainsKey($k)) { $psi.EnvironmentVariables.Remove($k) }
    }
    $p = [System.Diagnostics.Process]::Start($psi)
    $p.StandardInput.Close()
    $to = $p.StandardOutput.ReadToEndAsync()
    $te = $p.StandardError.ReadToEndAsync()
    $timedOut = $false
    if (-not $p.WaitForExit($TimeoutSec * 1000)) { $timedOut = $true; try { $p.Kill() } catch { } }
    $p.WaitForExit()
    [void] $to.Wait(10000)
    [void] $te.Wait(10000)
    $code = -1
    if (-not $timedOut) { $code = $p.ExitCode }
    $out = [string] $to.Result
    $err = [string] $te.Result
    $text = '> postkauz ' + ($A -join ' ') + "`n" + $out
    if ($err) { $text = $text.TrimEnd() + "`n[stderr] " + $err }
    if ($timedOut) { $text = $text.TrimEnd() + "`n[Zeitgrenze erreicht, Prozess beendet]" }
    $text = $text.TrimEnd() + "`n[exit " + $code + ']'
    return New-Object PSObject -Property @{ Exit = $code; Out = $out; Err = $err; Text = $text }
}

function Get-Json {
    param([string] $Text)
    try { return ($Text.Trim() | ConvertFrom-Json) } catch { return $null }
}

function Get-Sha256 {
    param([string] $Path)
    $sha = [System.Security.Cryptography.SHA256]::Create()
    $fs = [System.IO.File]::OpenRead($Path)
    try { return (($sha.ComputeHash($fs) | ForEach-Object { $_.ToString('x2') }) -join '') } finally { $fs.Dispose() }
}

# Grund einer fachlichen Ablehnung (Exit 3); nur der Code, nie die Meldung.
function Get-DenyReason {
    param($R)
    $m = [regex]::Match(($R.Out + "`n" + $R.Err), 'denied \(([a-z_]+)\)')
    if ($m.Success) { return $m.Groups[1].Value }
    $m = [regex]::Match(($R.Out + "`n" + $R.Err), '"code"\s*:\s*"([a-z_]+)"')
    if ($m.Success) { return $m.Groups[1].Value }
    return ''
}

function Stop-D21 {
    param([string] $Why)
    throw ('D21-ABBRUCH: ' + $Why)
}

# ---- Prozesse und Aufgaben (K1)

# Alle Prozesse des Programms (auch umbenannte: postkauz-rc12.exe). Ein
# Fehler von Get-CimInstance ist ein Fehler, nicht "0 Prozesse".
function Get-PkProcesses {
    try {
        return @(Get-CimInstance Win32_Process -Filter "Name LIKE 'postkauz%'" -OperationTimeoutSec 15 -ErrorAction Stop)
    } catch {
        throw ('D21-ABBRUCH: Prozessliste nicht lesbar (Get-CimInstance): ' + $_.Exception.Message)
    }
}

function Get-PsProcesses {
    try {
        return @(Get-CimInstance Win32_Process -Filter "Name = 'powershell.exe' OR Name = 'pwsh.exe'" -OperationTimeoutSec 15 -ErrorAction Stop |
            Where-Object { $_.ProcessId -ne $PID })
    } catch {
        throw ('D21-ABBRUCH: Prozessliste nicht lesbar (Get-CimInstance): ' + $_.Exception.Message)
    }
}

function Test-StdioMcp {
    param($P)
    $c = [string] $P.CommandLine
    return ($c -match '(?i)\smcp(\s|$)' -and $c -notmatch '(?i)--http')
}

function Get-BlockingPk {
    $all = Get-PkProcesses
    if ($KeepStdioMcp) { return @($all | Where-Object { -not (Test-StdioMcp $_) }) }
    return $all
}

function Test-OwnPk {
    param($P)
    $path = [string] $P.ExecutablePath
    if (-not $path) { return $false }
    return ([string] (Split-Path -Parent $path)).TrimEnd('\') -ieq $script:ExeDir.TrimEnd('\')
}

function Test-AuditTask {
    param([string] $Name)
    return ($Name -match '(?i)audit export')
}

# Steht der Pfad $K in der Befehlszeile $C als ganzer Pfad?
function Test-PathIn {
    param([string] $C, [string] $K)
    $K = $K.TrimEnd('\')
    if (-not $K) { return $false }
    $i = $C.IndexOf($K)
    while ($i -ge 0) {
        $before = ($i -eq 0) -or (' "''='.Contains([string] $C[$i - 1]))
        $j = $i + $K.Length
        $after = ($j -ge $C.Length) -or (' "''\'.Contains([string] $C[$j]))
        if ($before -and $after) { return $true }
        $i = $C.IndexOf($K, $i + 1)
    }
    return $false
}

# Befehlszeile in Woerter zerlegen ("..." als ein Wort).
function Split-CommandLine {
    param([string] $C)
    $toks = @()
    foreach ($m in [regex]::Matches([string] $C, '"([^"]*)"|(\S+)')) {
        if ($m.Groups[1].Success) { $toks += $m.Groups[1].Value } else { $toks += $m.Groups[2].Value }
    }
    return , $toks
}

function Get-TaskActionLines {
    param([string] $Name)
    $t = Get-ScheduledTask -TaskName $Name -ErrorAction SilentlyContinue
    $lines = @()
    if ($null -eq $t) { return , $lines }
    foreach ($ac in @($t.Actions)) {
        $lines += New-Object PSObject -Property @{ Cmd = ([string] $ac.Execute + ' ' + [string] $ac.Arguments); Dir = [string] $ac.WorkingDirectory }
    }
    return , $lines
}

# K1: alle PowerShell-Skripte (.ps1), die in einer Aktion einer Aufgabe aus
# -Tasks stehen (in Anfuehrungszeichen, mit ' oder ohne), mit vollem Pfad
# (relativ zum Arbeitsordner der Aktion) und Dateiname, kleingeschrieben.
function Get-TaskScripts {
    param([string[]] $Names = $null)
    $use = $Tasks
    if ($null -ne $Names) { $use = $Names }
    $list = @()
    $seen = @{}
    foreach ($tn in $use) {
        foreach ($l in (Get-TaskActionLines $tn)) {
            foreach ($m in [regex]::Matches($l.Cmd, '(?i)"([^"]+?\.ps1)"|''([^'']+?\.ps1)''|([^\s"'']+?\.ps1)(?=$|[\s"''])')) {
                $p = ''
                foreach ($g in 1..3) { if ($m.Groups[$g].Success) { $p = $m.Groups[$g].Value } }
                $p = $p.Trim()
                if (-not $p) { continue }
                $full = $p
                if (-not [System.IO.Path]::IsPathRooted($p) -and $l.Dir) { try { $full = [System.IO.Path]::GetFullPath((Join-Path $l.Dir $p)) } catch { } }
                $key = $full.ToLowerInvariant()
                if ($seen.ContainsKey($key)) { continue }
                $seen[$key] = $true
                $leaf = ''
                try { $leaf = [System.IO.Path]::GetFileName($full).ToLowerInvariant() } catch { }
                $list += New-Object PSObject -Property @{ Full = $key; Leaf = $leaf; Rooted = [System.IO.Path]::IsPathRooted($full) }
            }
        }
    }
    return , $list
}

# K1: Fuehrt dieser PowerShell-Prozess ein Skript aus den Aufgaben aus?
# Ja, wenn seine Befehlszeile den vollen Pfad nennt oder den Dateinamen
# ohne Ordner bzw. mit .\ davor (Aufruf im Arbeitsordner der Aufgabe).
function Test-TaskScriptProcess {
    param($P, $Scripts)
    $c = ([string] $P.CommandLine).ToLowerInvariant()
    foreach ($s in $Scripts) {
        if ($s.Rooted -and (Test-PathIn $c $s.Full)) { return $true }
        if ($s.Leaf -and $c -match ('(^|[\s"''=])(\.[\\/])?' + [regex]::Escape($s.Leaf) + '($|[\s"''])')) { return $true }
    }
    return $false
}

# Wie D16 (Nachbesserung 2): run-sync-watch.ps1 dieses Dauerbetriebs (die
# Befehlszeile nennt Datenordner, Konfiguration oder Programm).
function Test-OwnHelper {
    param($P)
    $c = ([string] $P.CommandLine).ToLowerInvariant()
    if ($c -notmatch 'run-?sync-?watch\.ps1') { return $false }
    foreach ($k in @($DataDir, $Config, $script:ExeFull, $script:ExeDir)) {
        if ($k -and (Test-PathIn $c ([string] $k).ToLowerInvariant())) { return $true }
    }
    return $false
}

function Get-HelperProcesses {
    param($Scripts)
    return @(Get-PsProcesses | Where-Object { (Test-TaskScriptProcess $_ $Scripts) -or (Test-OwnHelper $_) })
}
# S3 (Gegenpruefung von A13): geplante Aufgaben AUSSERHALB von -Tasks,
# die postkauz betreiben (ihre Aktion oder eine Zeile eines Skripts der
# Aktion nennt postkauz oder run-sync-watch), ohne Sicherungsaufgaben (die
# wartet Wait-NoBackup ab). Ihre Prozesse beendet das Skript nie: laeuft
# eine solche Aufgabe, nennt es sie (nur mit Nummer und Zustand, nie mit
# Namen) und bricht ab, bevor es etwas beendet. Liefert Ok (Liste lesbar)
# und List (Label, State, Running).
function Get-OutsideTasks {
    $list = @()
    $all = @()
    try { $all = @(Get-ScheduledTask -ErrorAction Stop) } catch {
        return New-Object PSObject -Property @{ Ok = $false; List = @() }
    }
    $n = 0
    foreach ($t in $all) {
        $name = [string] $t.TaskName
        if (-not $name -or (@($Tasks) -icontains $name)) { continue }
        $texts = @()
        foreach ($ac in @($t.Actions)) {
            $cmd = [string] $ac.Execute + ' ' + [string] $ac.Arguments
            $texts += $cmd
            foreach ($tok in (Split-CommandLine $cmd)) {
                $p = ([string] $tok).Trim("'")
                if ($p -notmatch '(?i)\.(ps1|cmd|bat)$') { continue }
                if (-not [System.IO.Path]::IsPathRooted($p) -and [string] $ac.WorkingDirectory) { $p = Join-Path ([string] $ac.WorkingDirectory) $p }
                try {
                    if (Test-Path -LiteralPath $p) {
                        foreach ($line in [System.IO.File]::ReadAllLines($p)) {
                            $s = $line.Trim()
                            if ($s.StartsWith('#') -or $s.StartsWith('::') -or $s -match '^(?i)rem\s') { continue }
                            $texts += $s
                        }
                    }
                } catch { }
            }
        }
        $pk = @($texts | Where-Object { $_ -match '(?i)postkauz|run-?sync-?watch' }).Count -gt 0
        if (-not $pk) { continue }
        if (Test-BackupTask $name) { continue }
        $n++
        $st = [string] $t.State
        $list += New-Object PSObject -Property @{ Label = ('Aufgabe ausserhalb von -Tasks Nr. ' + $n); State = $st; Running = ($st -eq 'Running') }
    }
    return New-Object PSObject -Property @{ Ok = $true; List = $list }
}

function Format-OutsideTasks {
    param($L)
    if (@($L).Count -eq 0) { return '(keine)' }
    return ((@($L) | ForEach-Object { $_.Label + ' (' + $_.State + ')' }) -join "`n")
}

# S3: $true, wenn keine Aufgabe ausserhalb von -Tasks laeuft, die postkauz
# betreibt. Sonst FAIL mit der Liste (ohne Namen) und $false; der Aufrufer
# bricht ab, bevor er etwas beendet.
function Test-NoOutsideRunning {
    param([string] $Nr, [string] $When)
    $o = Get-OutsideTasks
    if (-not $o.Ok) {
        Add-Check $Nr ('Aufgaben ausserhalb von -Tasks lesbar (Get-ScheduledTask; ' + $When + ')') $false
        return $false
    }
    $run = @($o.List | Where-Object { $_.Running })
    if ($run.Count -gt 0) {
        Add-Check $Nr ('keine Aufgabe ausserhalb von -Tasks, die postkauz betreibt, laeuft (' + $When + '; S3: das Skript beendet ihre Prozesse nicht und bricht vorher ab)') $false ("laufend:`n" + (Format-OutsideTasks $run) + "`nBedienfehler wahrscheinlich: eine Aufgabe fehlt in -Tasks (dann aufnehmen) oder laeuft von Hand (dann vorher anhalten); Claude nennt die Nummer, der Betreiber sieht in der Aufgabenplanung nach")
        return $false
    }
    return $true
}

# K1: Aufgaben anhalten und abschalten; JEDES PowerShell beenden, dessen
# Skript in einer Aktion einer Aufgabe aus -Tasks steht (nicht nur
# run-sync-watch.ps1, auch die Huelle der Aufgabe fuer mcp --http);
# danach postkauz.exe (sync, --http, audit) aus dem Ordner von -Exe; dann
# pruefen, dass kein postkauz-Prozess mehr laeuft (ausser dem stdio-MCP
# mit -KeepStdioMcp) und nach 75 s keiner neu gestartet ist.
# S3: vor dem Anhalten und noch einmal vor dem ersten Beenden prueft das
# Skript, dass keine Aufgabe ausserhalb von -Tasks laeuft, die postkauz
# betreibt; sonst beendet es nichts und meldet FAIL (der Aufrufer bricht
# ab, die Aufgaben aus -Tasks schaltet der Abschluss wieder ein).
function Stop-Tasks {
    param([string] $Nr)
    if (-not (Test-NoOutsideRunning $Nr 'vor dem Anhalten')) { return }
    $scripts = Get-TaskScripts
    foreach ($tn in $Tasks) {
        $t = Get-ScheduledTask -TaskName $tn -ErrorAction SilentlyContinue
        if ($null -eq $t) { Add-Info $Nr ((Get-TaskLabel $tn) + ' (Nummer in -Tasks) nicht vorhanden'); continue }
        if (-not $script:WasEnabled.ContainsKey($tn)) { $script:WasEnabled[$tn] = ($t.State -ne 'Disabled') }
        try { Stop-ScheduledTask -TaskName $tn -ErrorAction SilentlyContinue } catch { }
        try {
            Disable-ScheduledTask -TaskName $tn -ErrorAction Stop | Out-Null
        } catch {
            Add-Check $Nr ((Get-TaskLabel $tn) + ' (Nummer in -Tasks) abschalten (wahrscheinlich fehlende Rechte: Abschnitt 3 der Anleitung)') $false (Hide-TaskNames $_.Exception.Message)
        }
    }
    if (-not (Test-NoOutsideRunning $Nr 'vor dem Beenden von Prozessen')) { $script:SecondCheckFailed = $true; return }
    $helpers = @(Get-HelperProcesses $scripts)
    $otherPs = @(Get-PsProcesses | Where-Object { ([string] $_.CommandLine) -match '(?i)run-?sync-?watch\.ps1' -and -not ((Test-TaskScriptProcess $_ $scripts) -or (Test-OwnHelper $_)) })
    foreach ($h in $helpers) { try { Stop-Process -Id $h.ProcessId -Force -ErrorAction Stop } catch { } }
    $isService = { param($Q) ([string] $Q.CommandLine) -match '(?i)\s(sync|audit)(\s|$)|--http' }
    $deadline = (Get-Date).AddSeconds(20)
    while (@(Get-PkProcesses | Where-Object { & $isService $_ }).Count -gt 0 -and (Get-Date) -lt $deadline) { Start-Sleep -Seconds 2 }
    $killed = 0
    $foreign = @()
    foreach ($p in @(Get-PkProcesses | Where-Object { & $isService $_ })) {
        if (-not (Test-OwnPk $p)) { $foreign += ('PID ' + $p.ProcessId + ': ' + [string] $p.ExecutablePath); continue }
        try { Stop-Process -Id $p.ProcessId -Force -ErrorAction Stop; $killed++ } catch { }
    }
    $detail = 'Skripte in den Aktionen der Aufgaben: ' + $scripts.Count
    if ($foreign.Count + $otherPs.Count -gt 0) {
        $detail += "`nnicht beendet (nicht dieser Dauerbetrieb):`n" + ((@($foreign) + @($otherPs | ForEach-Object { 'Hilfsskript PID ' + $_.ProcessId })) -join "`n")
    }
    Add-Info $Nr ('PowerShell mit einem Skript der Aufgaben beendet: ' + $helpers.Count + '; postkauz (sync, --http, audit) aus dem Ordner von -Exe nach 20 s beendet: ' + $killed) $detail
    $deadline = (Get-Date).AddSeconds(30)
    while ((Get-BlockingPk).Count -gt 0 -and (Get-Date) -lt $deadline) { Start-Sleep -Seconds 2 }
    $block = @(Get-BlockingPk)
    $others = @($block | ForEach-Object { 'PID ' + $_.ProcessId + ': ' + [string] $_.ExecutablePath })
    # K-d: Eine laufende Sicherung blockiert das Anhalten; dann sie nennen,
    # nicht "eine Aufgabe fehlt in -Tasks".
    $bk = @($block | Where-Object { Test-BackupProcess $_ })
    if ($bk.Count -gt 0) {
        $hint = 'Grund: eine Sicherung (postkauz backup) laeuft (PID ' + ((@($bk | ForEach-Object { [string] $_.ProcessId })) -join ', ') + '); abwarten und neu starten (K-d, -WaitBackupMinutes)'
    } else {
        $hint = 'Wahrscheinlicher Bedienfehler: eine Aufgabe fehlt in -Tasks'
        if (-not $KeepStdioMcp) { $hint += ', oder die Claude-App laeuft noch (ohne -KeepStdioMcp vorher ganz beenden)' }
    }
    if ($KeepStdioMcp) {
        $stdio = @(Get-PkProcesses | Where-Object { Test-StdioMcp $_ }).Count
        Add-Check $Nr 'Aufgaben angehalten und abgeschaltet, ausser dem stdio-MCP der Claude-App laeuft kein postkauz' ($block.Count -eq 0) ('uebrige postkauz: ' + $block.Count + ', stdio-MCP (darf laufen): ' + $stdio + "`n" + ($others -join "`n") + $(if ($block.Count -gt 0) { "`n" + $hint } else { '' }))
    } else {
        Add-Check $Nr 'Aufgaben angehalten und abgeschaltet, kein postkauz laeuft' ($block.Count -eq 0) ('laufende postkauz: ' + $block.Count + "`n" + ($others -join "`n") + $(if ($block.Count -gt 0) { "`n" + $hint } else { '' }))
    }
    if ($block.Count -gt 0) { return }
    # K1: Neustart-Schleifen (60 s) abwarten; danach darf weder ein
    # Hilfsskript noch ein postkauz (ausser stdio-MCP) laufen.
    Start-Sleep -Seconds $script:RestartGuardSec
    $h2 = @(Get-HelperProcesses $scripts)
    $b2 = @(Get-BlockingPk)
    $d2 = 'Hilfsskripte: ' + $h2.Count + ', postkauz: ' + $b2.Count + "`n" + ((@($h2 | ForEach-Object { 'Hilfsskript PID ' + $_.ProcessId }) + @($b2 | ForEach-Object { 'PID ' + $_.ProcessId + ': ' + [string] $_.ExecutablePath })) -join "`n")
    if ($h2.Count + $b2.Count -gt 0) { $d2 += "`n" + $hint + ' (ein Hilfsskript ausserhalb der Aufgaben startet das Programm neu)' }
    Add-Check ($Nr + 'b') ('nach ' + $script:RestartGuardSec + ' s: kein Hilfsskript der Aufgaben und kein postkauz neu gestartet (K1)') ($h2.Count + $b2.Count -eq 0) $d2
}

# Konten eines sync-Aufrufs aus -a/--account; "*" fuer --all.
function Get-WatchAccounts {
    param([string[]] $Toks)
    $acc = @()
    for ($i = 1; $i -lt $Toks.Count; $i++) {
        $t = $Toks[$i]
        if ($t -ieq '--all' -or $t -ieq '--all=true') { $acc += '*'; continue }
        if ($t -ieq '-a' -or $t -ieq '--account') {
            if ($i + 1 -lt $Toks.Count) { $acc += $Toks[$i + 1]; $i++ }
            continue
        }
        $m = [regex]::Match($t, '^(?i)(?:--account=|-a=)(.*)$')
        if ($m.Success) { $acc += $m.Groups[1].Value; continue }
        $m = [regex]::Match($t, '^-a([^-=].*)$')
        if ($m.Success) { $acc += $m.Groups[1].Value }
    }
    return , $acc
}

# Laufende sync --watch genau mit dem Programm -Exe.
function Get-OwnWatch {
    $list = @()
    foreach ($p in @(Get-PkProcesses)) {
        if (([string] $p.ExecutablePath) -ine $script:ExeFull) { continue }
        $toks = Split-CommandLine ([string] $p.CommandLine)
        $rest = @($toks | Select-Object -Skip 1)
        if (-not ($rest -icontains 'sync' -and ($rest -icontains '--watch' -or $rest -icontains '--watch=true'))) { continue }
        $list += New-Object PSObject -Property @{ Pid = $p.ProcessId; Accounts = (Get-WatchAccounts $toks) }
    }
    return $list
}

# K5 (D20): laeuft noch ein Prozess aus der Zeit vor dem Anhalten (ein
# postkauz sync/--http/audit aus dem Ordner von -Exe oder ein Hilfsskript
# der Aufgaben)? Im Zweifel ja. Gilt fuer alle Aufgaben zusammen; nur vor
# dem Start der ersten Aufgabe aufrufen, danach zaehlen deren Prozesse mit.
# Liefert je Prozess Art und PID (ohne Pfad und Namen); leer = keiner.
function Get-LeftoverList {
    $out = @()
    try {
        foreach ($p in @(Get-PkProcesses | Where-Object { Test-OwnPk $_ })) {
            $m = [regex]::Match([string] $p.CommandLine, '(?i)\s(sync|audit)(?=\s|$)|--http')
            if ($m.Success) { $out += ($m.Value.Trim() + ' PID ' + $p.ProcessId) }
        }
        foreach ($p in @(Get-HelperProcesses (Get-TaskScripts))) { $out += ('Hilfsskript PID ' + $p.ProcessId) }
    } catch { $out += 'Prozessliste nicht lesbar' }
    return , $out
}

# Aufgaben aus -Tasks wieder einschalten und (ausser audit export) starten
# (wie D16): nach 20 s noch Running, je Konto ein sync --watch genau mit
# -Exe, das $Version meldet.
function Start-Tasks {
    param([string] $Nr, [string] $Version)
    $hint = 'Claude-App danach wieder starten'
    if ($KeepStdioMcp) { $hint = 'Claude-App nach D21 neu starten, damit ihr MCP das aktuelle Programm nimmt' }
    $all = $true
    $todo = @()
    $busyN = 0
    # K5 (D20): schlug die zweite Pruefung auf fremde Aufgaben an, hat das
    # Skript keine Prozesse beendet. Einmal vor der Schleife bis zu 60 s auf
    # ihr Ende warten, sonst liefe eine Aufgabe doppelt.
    $busy = $false
    $left = @()
    $script:K5Left = $false
    if ($script:SecondCheckFailed) {
        $until = (Get-Date).AddSeconds(60)
        $left = Get-LeftoverList
        while ($left.Count -gt 0 -and (Get-Date) -lt $until) {
            Start-Sleep -Seconds 3
            $left = Get-LeftoverList
        }
        $busy = ($left.Count -gt 0)
    }
    foreach ($tn in $Tasks) {
        if ($null -eq (Get-ScheduledTask -TaskName $tn -ErrorAction SilentlyContinue)) { continue }
        if ($script:WasEnabled.ContainsKey($tn) -and -not $script:WasEnabled[$tn]) { continue }
        $err = ''
        try {
            Enable-ScheduledTask -TaskName $tn -ErrorAction Stop | Out-Null
            if (-not $busy -and -not (Test-AuditTask $tn)) { Start-ScheduledTask -TaskName $tn -ErrorAction Stop }
        } catch { $err = Hide-TaskNames $_.Exception.Message }
        if ($busy -and -not $err -and -not (Test-AuditTask $tn)) {
            Add-Info $Nr ((Get-TaskLabel $tn) + ' (Nummer in -Tasks) nur aktiviert, nicht gestartet: nach 60 s laeuft noch ein Prozess (K5, naechste Zeile; abnahme_D21.md Abschnitt 8)')
            $busyN++
            continue
        }
        $todo += New-Object PSObject -Property @{ Name = $tn; Err = $err }
    }
    # Nur aktiviert heisst: Der Dauerbetrieb steht. Nie still, der Aufrufer
    # schreibt dann AUFGABEN AUS mit dem Default $K5Default.
    if ($busyN -gt 0) {
        $all = $false
        $script:K5Left = $true
        Add-Check $Nr 'alle Aufgaben wieder gestartet (K5)' $false ('nur aktiviert, nicht gestartet: ' + $busyN + '; es laufen noch: ' + ($left -join ', '))
        if ($todo.Count -eq 0) { return $false }
    }
    if ($todo.Count -eq 0) {
        Add-Info $Nr 'keine Aufgabe wieder eingeschaltet; von Hand starten (betrieb.md 1.3)'
        return $true
    }
    $deadline = (Get-Date).AddSeconds(30)
    $states = @{}
    foreach ($x in $todo) {
        $state = ''
        if (-not $x.Err) {
            do {
                $state = [string] (Get-ScheduledTask -TaskName $x.Name -ErrorAction SilentlyContinue).State
                if ((Test-AuditTask $x.Name) -or $state -eq 'Running') { break }
                Start-Sleep -Seconds 2
            } while ((Get-Date) -lt $deadline)
        }
        $states[$x.Name] = $state
    }
    Start-Sleep -Seconds 20
    foreach ($x in $todo) {
        $audit = Test-AuditTask $x.Name
        $state = $states[$x.Name]
        $later = [string] (Get-ScheduledTask -TaskName $x.Name -ErrorAction SilentlyContinue).State
        $ok = (-not $x.Err) -and (($audit -and $later -and $later -ne 'Disabled') -or ($state -eq 'Running' -and $later -eq 'Running'))
        if (-not $ok) { $all = $false }
        $what = ' wieder eingeschaltet, gestartet und nach 20 s noch Running'
        if ($audit) { $what = ' wieder eingeschaltet' }
        $detail = 'Zustand ' + $state + ', nach 20 s ' + $later
        if ($x.Err) { $detail += ', Fehler: ' + $x.Err }
        Add-Check $Nr ((Get-TaskLabel $x.Name) + ' (Nummer in -Tasks)' + $what + ' (' + $hint + ')') $ok $detail
    }
    $syncTasks = @($todo | Where-Object { -not (Test-AuditTask $_.Name) }).Count
    if ($syncTasks -gt 0) {
        $watch = @(Get-OwnWatch)
        $without = 0
        foreach ($acc in $Accounts) {
            $has = @($watch | Where-Object { @($_.Accounts) -contains '*' -or @($_.Accounts) -icontains $acc }).Count
            if ($has -eq 0) { $without++ }
        }
        $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
        $ok = ($Accounts.Count -gt 0 -and $without -eq 0 -and $v.Exit -eq 0 -and $v.Out -match [regex]::Escape($Version))
        if (-not $ok) { $all = $false }
        Add-Check $Nr ('je Konto laeuft ein sync --watch genau mit ' + $script:ExeFull + ' (meldet ' + $Version + ')') $ok ('sync --watch: ' + $watch.Count + ', Konten: ' + $Accounts.Count + ', davon ohne sync --watch: ' + $without + ' (gestartete Aufgaben: ' + $syncTasks + ")`n" + $v.Out.Trim())
    }
    return $all
}

# ---- Programmdateien

function Get-FreeName {
    param([string] $Base)
    $n = Join-Path $script:ExeDir ($Base + '.exe')
    if (Test-Path $n) { $n = Join-Path $script:ExeDir ($Base + '-' + (Get-Date -Format 'yyyyMMddHHmmss') + '.exe') }
    return $n
}

function Get-NewCopyName { return (Get-FreeName 'postkauz-rc13') }

function Install-Program {
    param([string] $From, [string] $Keep)
    if (Test-Path $Keep) {
        $aside = Get-FreeName ([System.IO.Path]::GetFileNameWithoutExtension($Keep))
        Rename-Item -LiteralPath $Keep -NewName (Split-Path -Leaf $aside) -ErrorAction Stop
        Add-Info '2.0' ('vorhandene ' + (Split-Path -Leaf $Keep) + ' beiseitegelegt als ' + (Split-Path -Leaf $aside))
    }
    if ($KeepStdioMcp) {
        Rename-Item -LiteralPath $script:ExeFull -NewName (Split-Path -Leaf $Keep) -ErrorAction Stop
        $script:Swapped = $true
        Copy-Item -LiteralPath $From -Destination $script:ExeFull -Force -ErrorAction Stop
    } else {
        Copy-Item -LiteralPath $script:ExeFull -Destination $Keep -ErrorAction Stop
        $script:Swapped = $true
        Copy-Item -LiteralPath $From -Destination $script:ExeFull -Force -ErrorAction Stop
    }
}

function Get-VcsRevision {
    param([string] $Path)
    try {
        $text = [System.Text.Encoding]::ASCII.GetString([System.IO.File]::ReadAllBytes($Path))
        $m = [regex]::Match($text, 'vcs\.revision=([0-9a-f]{40})')
        if ($m.Success) { return $m.Groups[1].Value }
    } catch { }
    return ''
}

function Get-ProgramVersion {
    param([string] $Path)
    if (-not $Path -or -not (Test-Path $Path)) { return '' }
    try {
        $v = Invoke-Pk $Path @('version') -NoDirs -TimeoutSec 60
        $m = [regex]::Match($v.Out, '0\.[0-9]+\.[0-9]+(-[A-Za-z0-9.]+)?')
        if ($m.Success) { return $m.Value }
    } catch { }
    return ''
}

function Restore-Program {
    param([string] $Keep, [string] $Nr)
    # D21 fasst die Konfiguration nicht an (rc12 kennt [extract]); N7: je
    # Fehler genau eine FAIL-Zeile.
    $err = ''
    $aside = ''
    try {
        if (Test-Path $script:ExeFull) {
            $aside = Get-NewCopyName
            Rename-Item -LiteralPath $script:ExeFull -NewName (Split-Path -Leaf $aside) -ErrorAction Stop
        }
        if ($KeepStdioMcp) {
            Rename-Item -LiteralPath $Keep -NewName (Split-Path -Leaf $script:ExeFull) -ErrorAction Stop
        } else {
            Copy-Item -LiteralPath $Keep -Destination $script:ExeFull -Force -ErrorAction Stop
        }
    } catch {
        $err = $_.Exception.Message
    }
    $v = $null
    if (Test-Path $script:ExeFull) { $v = Invoke-Pk $script:ExeFull @('version') -NoDirs }
    $ok = (-not $err -and $null -ne $v -and $v.Out -match [regex]::Escape($OldVersion))
    if ($ok) { $script:Swapped = $false }
    $detail = 'neues Programm beiseite: ' + $aside
    if ($null -ne $v) { $detail += "`n" + $v.Out.Trim() }
    if ($err) { $detail += "`nFehler: " + $err }
    Add-Check $Nr ('altes Programm zurueck: ' + $script:ExeFull + ' meldet ' + $OldVersion) $ok $detail
    return $ok
}

# ---- Audit (wie D16)

function Get-AuditPaged {
    param([string] $Prog, [string] $Op, [string] $Since, [int64] $AfterId = 0, [switch] $Raw, [int] $MaxPages = 50)
    $events = New-Object System.Collections.Generic.List[object]
    $after = $AfterId
    $code = 99
    for ($page = 0; $page -lt $MaxPages; $page++) {
        $a = @('audit', '--since', $Since, '--limit', '1000', '--json')
        if ($Op) { $a += @('--operation', $Op) }
        if ($Raw) { $a += '--raw' }
        if ($after -gt 0) { $a += @('--after-id', [string] $after) }
        $r = Invoke-Pk $Prog $a
        if ($r.Exit -ne 0) { $code = $r.Exit; break }
        $n = 0
        foreach ($line in ($r.Out -split "`r?`n")) {
            $t = $line.Trim()
            if (-not $t.StartsWith('{')) { continue }
            $o = Get-Json $t
            if ($null -eq $o -or $null -eq $o.id) { continue }
            $n++
            if ([int64] $o.id -gt $after) { $after = [int64] $o.id }
            if ($null -ne $o.operation) { $events.Add($o) }
        }
        if ($n -lt 1000) { $code = 0; break }
    }
    return New-Object PSObject -Property @{ Exit = $code; Events = $events }
}

function Format-Rfc3339 {
    param([DateTimeOffset] $T)
    return $T.ToUniversalTime().ToString("yyyy-MM-dd'T'HH:mm:ss'Z'", [System.Globalization.CultureInfo]::InvariantCulture)
}

function Set-AuditMark {
    param([string] $Prog, [string] $Nr, [DateTimeOffset] $At)
    $script:AuditMark = [int64] -1
    $script:MarkSince = Format-Rfc3339 $At
    $au = Get-AuditPaged $Prog '' '15m' 0 -Raw
    if ($au.Exit -eq 0) {
        foreach ($ev in $au.Events) { if ([int64] $ev.id -gt $script:AuditMark) { $script:AuditMark = [int64] $ev.id } }
    }
    if ($script:AuditMark -gt 0) {
        Add-Info $Nr ('Marke im Audit: ID ' + $script:AuditMark + '; es zaehlt nur, was danach im Audit steht')
    } else {
        $script:AuditMark = [int64] -1
        Add-Warn $Nr ('keine Marke im Audit lesbar (exit ' + $au.Exit + '); Grenze ist der Zeitpunkt ' + $script:MarkSince + ' (UTC)')
    }
}

function Get-AuditOp {
    param([string] $Prog, [string] $Op)
    if ($script:AuditMark -gt 0) { return Get-AuditPaged $Prog $Op '36500d' $script:AuditMark }
    $since = $script:MarkSince
    if (-not $since) { $since = Format-Rfc3339 ([DateTimeOffset] $script:Started.AddMinutes(-10)) }
    return Get-AuditPaged $Prog $Op $since
}

# Grund je Entwurf aus den Systemereignissen der Versanderkennung und aus
# drafts.supersede/drafts.discard (A11: Grund discarded).
function Get-CloseReasons {
    param([string] $Prog)
    $reasons = @{}
    $added = @{}
    $ok = $true
    foreach ($op in @('drafts.sent_detected', 'drafts.replaced_detected', 'drafts.copy_gone_detected', 'drafts.supersede', 'drafts.discard')) {
        $au = Get-AuditOp $Prog $op
        if ($au.Exit -ne 0) { $ok = $false }
        foreach ($ev in $au.Events) {
            if ($op -eq 'drafts.supersede' -and [string] $ev.reason -ne 'superseded_by_draft') { continue }
            if ($op -eq 'drafts.discard' -and [string] $ev.reason -ne 'discarded') { continue }
            foreach ($tg in (Get-Arr $ev.targets)) {
                if ([string] $tg -match '^draft:([0-9]+)$') {
                    $id = [int64] $Matches[1]
                    if ($op -eq 'drafts.supersede' -and $null -ne $ev.params -and [int64] $ev.params.draft_id -ne $id) { continue }
                    $reasons[$id] = [string] $ev.reason
                    if ($op -eq 'drafts.sent_detected' -and $null -ne $ev.params -and $null -ne $ev.params.recipients_added) {
                        $added[$id] = [int] $ev.params.recipients_added
                    }
                }
            }
        }
    }
    return New-Object PSObject -Property @{ Ok = $ok; Reasons = $reasons; Added = $added }
}

function Get-LineCount {
    param([string] $Text)
    if (-not $Text -or -not $Text.Trim()) { return 0 }
    return @($Text.Trim() -split "`r?`n").Count
}

function Get-Doctor {
    param([string] $Prog)
    $r = Invoke-Pk $Prog @('doctor', '--json')
    $j = Get-Json $r.Out
    $w = @()
    $db = ''
    $schema = -1
    if ($null -ne $j) {
        if ($null -ne $j.warnings) { $w = @($j.warnings | ForEach-Object { [string] $_ }) }
        $db = [string] $j.database
        if ($null -ne $j.schema_version) { $schema = [int] $j.schema_version }
    }
    return New-Object PSObject -Property @{ Exit = $r.Exit; Warnings = $w; Database = $db; Schema = $schema; Text = $r.Text }
}

function Get-WarningKey {
    param([string] $W)
    return [regex]::Replace($W, '[0-9]+', '#')
}

function Format-Ids {
    param($L)
    if (@($L).Count -eq 0) { return '(keine)' }
    return ((@($L) | Sort-Object) -join ', ')
}
# ---- sync

# Ein sync -a <Konto> --json mit $Prog; Zeile mit Zaehlern (A11: Nachlauf
# cleanup_actions/cleanup_copies, ausgefuehrte Aktionen, Auszuege; A14:
# copy_trashed).
function Invoke-SyncOnce {
    param([string] $Prog, [string] $Acc)
    $s = Invoke-Pk $Prog @('sync', '-a', $Acc, '--json') -TimeoutSec 3600
    $j = Get-Json $s.Out
    $line = 'exit ' + $s.Exit + ', stderr ' + (Get-LineCount $s.Err) + ' Zeilen'
    $ca = 0; $cc = 0; $acts = 0
    if ($null -ne $j) {
        $line += ', Ordner ' + @(Get-Arr $j.mailboxes).Count + ', neu ' + $j.new + ', Fehler ' + $j.errors
        $dc = $j.draft_check
        if ($null -ne $dc) {
            $ca = [int] $dc.cleanup_actions
            $cc = [int] $dc.cleanup_copies
            $line += ', sent_by_message_id ' + [int] $dc.sent_by_message_id + ', sent_by_fallback ' + [int] $dc.sent_by_fallback +
                ', sent_by_thread ' + [int] $dc.sent_by_thread + ', sent_by_subject ' + [int] $dc.sent_by_subject +
                ', replaced_in_thread ' + [int] $dc.replaced_in_thread + ', copy_trashed ' + [int] $dc.copy_trashed + ', copy_gone ' + [int] $dc.copy_gone +
                ', missing ' + [int] $dc.missing + ', taken_over ' + [int] $dc.taken_over +
                ', scheduled ' + [int] $dc.scheduled + ', sent_by_scheduled ' + [int] $dc.sent_by_scheduled +
                ', cleanup_actions ' + $ca + ', cleanup_copies ' + $cc
        }
        if ($null -ne $j.actions) {
            $acts = [int] $j.actions.actions
            $line += ', Aktionen ausgefuehrt ' + $acts + ' (ok ' + [int] $j.actions.ok + ', failed ' + [int] $j.actions.failed + ', stale ' + [int] $j.actions.stale + ')'
        }
        if ($null -ne $j.attachments_extracted) { $line += ', Auszuege ' + [int] $j.attachments_extracted }
    }
    return New-Object PSObject -Property @{ Exit = $s.Exit; Json = $j; Line = $line; CleanupActions = $ca; CleanupCopies = $cc; ActionsRun = $acts }
}

# S1 (Gegenpruefung von A13): Eine Pruefung, die auf einem eigenen sync
# beruht, zaehlt nur mit Exit 0 UND dem erwarteten Ereignis genau dieses
# Laufs. $Expect bekommt das JSON des Laufs und das Konto und liefert
# $true, wenn das Ereignis da ist; $What beschreibt es fuer das Protokoll.
# Liefert Ok und Why (leer, wenn Ok).
function Test-OwnSync {
    param($S, [string] $Acc, [scriptblock] $Expect, [string] $What)
    $why = @()
    if ($S.Exit -ne 0) { $why += ('exit ' + $S.Exit) }
    $ev = $false
    if ($null -eq $S.Json) {
        $why += 'JSON des Laufs nicht lesbar'
    } else {
        try { $ev = [bool] (& $Expect $S.Json $Acc) } catch { $ev = $false }
    }
    if (-not $ev) { $why += ('erwartetes Ereignis dieses Laufs fehlt: ' + $What) }
    return New-Object PSObject -Property @{ Ok = ($S.Exit -eq 0 -and $null -ne $S.Json -and $ev); Why = ($why -join '; ') }
}

# Erwartetes Ereignis eines vollstaendigen Laufs (Teil 3, R.5): das JSON
# nennt das Konto, mindestens einen gespiegelten Ordner und keinen Fehler.
$script:FullRunEvent = { param($J, $A) ([string] $J.account -ieq $A) -and (@(Get-Arr $J.mailboxes).Count -gt 0) -and ([int] $J.errors -eq 0) }
$script:FullRunWhat = 'Lauf ueber die Ordner des Kontos (account, mailboxes) mit errors 0'

# sync je Konto (ein vollstaendiger Lauf); ein Fehler ist nur WARN, wenn
# ein sofortiger zweiter Versuch Exit 0 und das erwartete Ereignis hat
# (S1). Liefert die Summe der im Nachlauf angelegten Aktionen und Kopien.
function Invoke-SyncRun {
    param([string] $Prog, [string] $Nr, [string] $Label)
    $sumA = 0; $sumC = 0
    foreach ($acc in $Accounts) {
        $r = Invoke-SyncOnce $Prog $acc
        $t = Test-OwnSync $r $acc $script:FullRunEvent $script:FullRunWhat
        if (-not $t.Ok) {
            $again = Invoke-SyncOnce $Prog $acc
            $t2 = Test-OwnSync $again $acc $script:FullRunEvent $script:FullRunWhat
            if ($t2.Ok) {
                Add-Warn $Nr ((Get-AccLabel $acc) + ': sync (' + $Label + '): erster Versuch ohne Exit 0 oder ohne erwartetes Ereignis, sofortige Wiederholung in Ordnung (voruebergehend)') ("erster Versuch: " + $r.Line + "`n  " + $t.Why + "`nWiederholung: " + $again.Line)
            } else {
                Add-Check $Nr ((Get-AccLabel $acc) + ': sync (' + $Label + '): Exit 0 und erwartetes Ereignis dieses Laufs (auch die Wiederholung scheiterte; S1)') $false ("erster Versuch: " + $r.Line + "`n  " + $t.Why + "`nWiederholung: " + $again.Line + "`n  " + $t2.Why)
            }
            $sumA += $r.CleanupActions + $again.CleanupActions; $sumC += $r.CleanupCopies + $again.CleanupCopies
            continue
        }
        Add-Check $Nr ((Get-AccLabel $acc) + ': sync (' + $Label + '): Exit 0 und erwartetes Ereignis dieses Laufs (' + $script:FullRunWhat + '; S1)') $true $r.Line
        $sumA += $r.CleanupActions; $sumC += $r.CleanupCopies
    }
    return New-Object PSObject -Property @{ Actions = $sumA; Copies = $sumC }
}
# ---- Entwuerfe

function Get-Drafts {
    param([string] $Prog, [string[]] $Status)
    $a = @('draft', 'list', '--json', '--limit', '500')
    foreach ($st in $Status) { $a += @('--status', $st) }
    $r = Invoke-Pk $Prog $a
    $j = Get-Json $r.Out
    $list = @()
    $parsed = ($null -ne $j -and $null -ne $j.drafts)
    if ($parsed) {
        foreach ($d in (Get-Arr $j.drafts)) {
            $list += New-Object PSObject -Property @{ Id = [int64] $d.draft_id; Status = [string] $d.status; Remote = [string] $d.remote; Kind = [string] $d.kind;
                ScheduledFor = $d.scheduled_for; HoldUntil = [string] $d.hold_until; Older = [int] $d.older_copies }
        }
    }
    return New-Object PSObject -Property @{ Exit = $r.Exit; List = $list; Parsed = $parsed; Text = $r.Text }
}

function Format-Drafts {
    param($List)
    if (@($List).Count -eq 0) { return '(keine)' }
    return ((@($List) | Sort-Object Id | ForEach-Object {
        $t = 'draft ' + $_.Id + ': ' + $_.Status + ', ' + $_.Kind + ', remote ' + $_.Remote
        if ($_.Older -gt 0) { $t += ', older_copies ' + $_.Older }
        if ($_.Remote -eq 'scheduled') { $t += ' (Termin ' + (Format-At (ConvertTo-Dto $_.ScheduledFor)) + ')' }
        if ($_.Remote -eq 'held') { $t += ' (Vorlagedatum ' + (Format-At (ConvertTo-Dto $_.HoldUntil)) + ')' }
        $t
    }) -join "`n")
}

# draft show <id> --json als Objekt (oder $null); kommt nie ins Protokoll.
function Get-DraftDetail {
    param([string] $Prog, [string] $Id)
    $r = Invoke-Pk $Prog @('draft', 'show', $Id, '--json')
    if ($r.Exit -ne 0) { return $null }
    return Get-Json $r.Out
}

function Get-Closed {
    param([string] $Prog)
    $after = Get-Drafts $Prog @('draft', 'pending_approval', 'ready')
    $cr = Get-CloseReasons $Prog
    $closed = @()
    $vanished = @()
    $openAfterIds = @($after.List | ForEach-Object { $_.Id })
    foreach ($o in $script:Before.List) {
        if ($openAfterIds -contains $o.Id) { continue }
        $dd = Get-DraftDetail $Prog ([string] $o.Id)
        if ($null -ne $dd -and @('sent_by_human', 'abandoned') -contains [string] $dd.status) {
            $r = $cr.Reasons[[int64] $o.Id]
            if (-not $r) { $r = '' }
            $n = 0
            if ($cr.Added.ContainsKey([int64] $o.Id)) { $n = [int] $cr.Added[[int64] $o.Id] }
            $closed += New-Object PSObject -Property @{ Id = $o.Id; Status = [string] $dd.status; Reason = $r; Added = $n }
        } else {
            $vanished += $o.Id
        }
    }
    $beforeIds = @($script:Before.List | ForEach-Object { $_.Id })
    $foreignAll = @($cr.Reasons.Keys | Where-Object { $beforeIds -notcontains $_ } | ForEach-Object { [int64] $_ })
    # K7 (D20): nach der Marke angelegte und geschlossene Entwuerfe (eine
    # andere Sitzung) sind INFO, nicht FAIL.
    $mark = ConvertTo-Dto $script:MarkSince
    $foreign = @()
    $newAfter = @()
    foreach ($f in $foreignAll) {
        $fd = Get-DraftDetail $Prog ([string] $f)
        $fc = $null
        if ($null -ne $fd) { $fc = ConvertTo-Dto $fd.created_at }
        if ($null -ne $mark -and $null -ne $fc -and $fc -ge $mark) { $newAfter += $f } else { $foreign += $f }
    }
    $sent = @(); $withAdded = @(); $bySched = @(); $replaced = @(); $gone = @(); $superseded = @(); $discarded = @(); $trashed = @(); $odd = @(); $lines = @()
    foreach ($f in $foreign) { $lines += ('draft ' + $f + ': vorher nicht offen, Grund ' + $cr.Reasons[$f]) }
    foreach ($f in $newAfter) { $lines += ('draft ' + $f + ': nach der Marke angelegt und geschlossen (K7, nur INFO), Grund ' + $cr.Reasons[$f]) }
    foreach ($c in $closed) {
        $r = $c.Reason
        $shown = $r
        if (-not $shown) { $shown = '(kein Audit-Eintrag des Systems)' }
        $line = 'draft ' + $c.Id + ': ' + $c.Status + ', Grund ' + $shown
        if ($c.Added -gt 0) { $line += ', recipients_added ' + $c.Added }
        $lines += $line
        if ($c.Status -eq 'sent_by_human' -and @('message_id', 'fallback', 'thread', 'subject', 'scheduled', 'mark_sent') -contains $r) {
            $sent += $c.Id
            if ($c.Added -gt 0) { $withAdded += $c.Id }
            if ($r -eq 'scheduled') { $bySched += $c.Id }
        }
        elseif ($c.Status -eq 'abandoned' -and $r -eq 'replaced') { $replaced += $c.Id }
        elseif ($c.Status -eq 'abandoned' -and $r -eq 'copy_gone') { $gone += $c.Id }
        elseif ($c.Status -eq 'abandoned' -and $r -eq 'copy_trashed') { $trashed += $c.Id }
        elseif ($c.Status -eq 'abandoned' -and $r -eq 'superseded_by_draft') { $superseded += $c.Id }
        elseif ($c.Status -eq 'abandoned' -and $r -eq 'discarded') { $discarded += $c.Id }
        else { $odd += $c.Id }
    }
    return New-Object PSObject -Property @{ After = $after; AuditOk = $cr.Ok; Closed = $closed; Vanished = $vanished; Sent = $sent;
        WithAdded = $withAdded; BySched = $bySched; Replaced = $replaced; Gone = $gone; Trashed = $trashed; Superseded = $superseded; Discarded = $discarded; Odd = $odd; Foreign = $foreign; NewAfter = $newAfter; Lines = $lines }
}

function Test-Closed {
    param([string] $Nr, [string] $Label)
    $g = Get-Closed $script:ExeFull
    $ok = ($g.After.Exit -eq 0 -and $g.After.Parsed -and $g.After.List.Count -lt 500 -and $g.AuditOk -and $g.Odd.Count -eq 0 -and
        $g.Vanished.Count -eq 0 -and $g.Foreign.Count -eq 0)
    Add-Check $Nr ('nach dem ' + $Label + ': alle seit der Marke geschlossenen Entwuerfe mit Grund aus dem Audit (' + $g.Closed.Count + ')') $ok ((@($g.Lines) -join "`n") + "`nohne passenden Grund: " + (Format-Ids $g.Odd) + "`nvorher offen, jetzt weder offen noch geschlossen lesbar: " + (Format-Ids $g.Vanished) + "`nim Audit, aber vorher nicht offen: " + (Format-Ids $g.Foreign))
    if (@($g.NewAfter).Count -gt 0) {
        Add-Info ($Nr + 'b') ('nach der Marke angelegt und schon geschlossen (wohl eine andere Agenten-Sitzung, K7; kein Fehler): ' + (Format-Ids $g.NewAfter))
    }
    return $g
}

function Get-GuardLine {
    param([string] $Prog)
    $r = Invoke-Pk $Prog @('doctor')
    $m = [regex]::Match($r.Out, '(?m)^attach_guard: [0-9]+ dir rules, [0-9]+ file rules\s*$')
    if ($m.Success) { return $m.Value.Trim() }
    return ''
}

function Get-ConfigText {
    $cfgText = ''
    try { if ($Config -and (Test-Path -LiteralPath $Config)) { $cfgText = [System.IO.File]::ReadAllText($Config) } } catch { }
    return $cfgText
}

function Test-DenyKeys {
    return ((Get-ConfigText) -match '(?m)^\s*attach_deny_(dirs|files)\s*=')
}

function Set-CtrlCGuard {
    param([bool] $On)
    try { [Console]::TreatControlCAsInput = $On; return $true } catch { return $false }
}

function Get-AccLabel {
    param([string] $Name)
    $k = $Name.Trim().ToLowerInvariant()
    if ($script:NameLabels.ContainsKey($k)) { return [string] $script:NameLabels[$k] }
    return 'Konto ?'
}

function Get-MailboxList {
    param([string] $Prog, [string] $Acc)
    $r = Invoke-Pk $Prog @('mailbox', 'list', '-a', $Acc, '--json') -TimeoutSec 300
    $j = $null
    if ($r.Exit -eq 0) { $j = Get-Json $r.Out }
    $boxes = @()
    $ok = ($null -ne $j -and $null -ne $j.mailboxes)
    if ($ok) { $boxes = @(Get-Arr $j.mailboxes) }
    return New-Object PSObject -Property @{ Ok = $ok; Exit = $r.Exit; Boxes = $boxes }
}

# 0.8: Rollen je Konto. Ohne Entwuerfe-Ordner (drafts) oder Papierkorb
# (trash) kann A11 keine Kopie verschieben (no_trash_mailbox): Hinweis.
# Wie D16: Rolle all ohne Rolle sent ist ein Hinweis.
function Test-MailboxRoles {
    param([string] $Prog, [string] $Nr)
    foreach ($acc in $Accounts) {
        $label = Get-AccLabel $acc
        $m = Get-MailboxList $Prog $acc
        if (-not $m.Ok) {
            Add-Warn $Nr ($label + ': mailbox list --json nicht lesbar; Rollen nicht geprueft') ('exit ' + $m.Exit)
            continue
        }
        $roles = @($m.Boxes | ForEach-Object { [string] $_.role })
        $detail = 'Ordner: ' + $m.Boxes.Count + ', Rollen: ' + ((@($roles | Where-Object { $_ } | Sort-Object -Unique)) -join ', ')
        $hint = @()
        if ($roles -contains 'all' -and -not ($roles -contains 'sent')) { $hint += 'Rolle all ohne Rolle sent (Gesendet fuer IMAP ausgeblendet; wie D16 nur ein Hinweis)' }
        if ($roles -contains 'drafts' -and -not ($roles -contains 'trash')) { $hint += 'Rolle drafts ohne Rolle trash: fruehere Kopien bleiben liegen (no_trash_mailbox)' }
        if ($hint.Count -gt 0) {
            Add-Warn $Nr ($label + ': ' + ($hint -join '; ')) $detail
        } else {
            Add-Info $Nr ($label + ': Rollen drafts ' + $(if ($roles -contains 'drafts') { 'ja' } else { 'nein' }) + ', trash ' + $(if ($roles -contains 'trash') { 'ja' } else { 'nein' }) + ' (in Ordnung)') $detail
        }
    }
}

function Test-BackupTask {
    param([string] $Name)
    foreach ($l in (Get-TaskActionLines $Name)) {
        if ($l.Cmd -match '(?i)(^|[\s"''&;])backup($|[\s"'';])') { return 'action' }
        foreach ($tok in (Split-CommandLine $l.Cmd)) {
            $p = ([string] $tok).Trim("'")
            if ($p -notmatch '(?i)\.(ps1|cmd|bat)$') { continue }
            if (-not [System.IO.Path]::IsPathRooted($p) -and $l.Dir) { $p = Join-Path $l.Dir $p }
            try {
                if (-not (Test-Path -LiteralPath $p)) { continue }
                foreach ($line in [System.IO.File]::ReadAllLines($p)) {
                    $s = $line.Trim()
                    if ($s.StartsWith('#') -or $s.StartsWith('::') -or $s -match '^(?i)rem\s') { continue }
                    if ($s -match '(?i)postkauz' -and $s -match '(?i)(^|[\s"''&;])backup($|[\s"'';])') { return 'script' }
                }
            } catch { }
        }
    }
    return ''
}

function Test-NoBackupTasks {
    param([string] $Nr)
    $found = @()
    $named = @()
    foreach ($tn in $Tasks) {
        $kind = Test-BackupTask $tn
        if ($kind) { $found += ((Get-TaskLabel $tn) + ' (' + $(if ($kind -eq 'action') { 'Aktion' } else { 'Skript der Aktion' }) + ' ruft postkauz backup auf)') }
        elseif ($tn -match '(?i)backup|sicherung') { $named += (Get-TaskLabel $tn) }
    }
    Add-Check $Nr 'keine Sicherungsaufgabe in -Tasks (Aktion ruft postkauz backup auf; sie gehoert nicht in -Tasks)' ($found.Count -eq 0) ('Aufgaben: ' + $Tasks.Count + ', Sicherungsaufgaben: ' + $found.Count + "`n" + ($found -join "`n"))
    if ($named.Count -gt 0) {
        Add-Warn $Nr ('Name klingt nach Sicherung, Aktion ruft aber kein postkauz backup auf: ' + ($named -join ', ') + ' (Claude prueft die Aufgabe von Hand)')
    }
}

# ---- Zeiten

function ConvertTo-Dto {
    param($V)
    if ($null -eq $V) { return $null }
    if ($V -is [DateTimeOffset]) { return $V }
    if ($V -is [DateTime]) { return [DateTimeOffset] $V }
    $s = ([string] $V).Trim()
    if (-not $s) { return $null }
    $t = [DateTimeOffset]::MinValue
    if ([DateTimeOffset]::TryParse($s, [System.Globalization.CultureInfo]::InvariantCulture, [System.Globalization.DateTimeStyles]::AssumeUniversal, [ref] $t)) { return $t }
    return $null
}

function Format-At {
    param($T)
    if ($null -eq $T) { return '(keiner)' }
    return (Format-Rfc3339 $T)
}

# ---------------------------------------------------------------- aus D18

# ---- Aktionen (A11: source, draft_id)

# action show <id> --json als Objekt (oder $null). Zielordner (mailbox)
# kommen nie ins Protokoll.
function Get-ActionView {
    param([string] $Prog, [string] $Id)
    $r = Invoke-Pk $Prog @('action', 'show', $Id, '--json')
    if ($r.Exit -ne 0) { return $null }
    return Get-Json $r.Out
}

# Offene Aktionen (requested, queued, running) mit $Prog; je Aktion action
# show fuer source (Rueckweg, betrieb.md 1.7c). Draft: die mit Herkunft
# draft_update oder draft_discard (die Pruefung aus betrieb.md 1.7c
# bleibt, 1.7e; die Herkuenfte kennt jedes Programm ab 0.3.0-rc9).
function Get-OpenDraftActions {
    param([string] $Prog)
    $r = Invoke-Pk $Prog @('action', 'list', '--state', 'requested,queued,running', '--limit', '500', '--json')
    $j = Get-Json $r.Out
    $ok = ($r.Exit -eq 0 -and $null -ne $j -and $null -ne $j.actions)
    $all = @()
    $draft = @()
    if ($ok) {
        foreach ($a in (Get-Arr $j.actions)) {
            $src = [string] $a.source
            $v = Get-ActionView $Prog ([string] $a.id)
            if ($null -ne $v) { $src = [string] $v.source } else { $ok = $false }
            $o = New-Object PSObject -Property @{ Id = [int64] $a.id; State = [string] $a.state; Source = $src }
            $all += $o
            if (@('draft_update', 'draft_discard') -contains $src) { $draft += $o }
        }
    }
    return New-Object PSObject -Property @{ Ok = $ok; Exit = $r.Exit; All = $all; Draft = $draft }
}

function Format-ActionList {
    param($L)
    if (@($L).Count -eq 0) { return '(keine)' }
    return ((@($L) | Sort-Object Id | ForEach-Object { 'Aktion ' + $_.Id + ': ' + $_.State + ', source ' + $_.Source }) -join "`n")
}
# Rueckweg (R.2) und E.0d: keine offene Aktion der Herkunft draft_update
# oder draft_discard. Sonst je Konto ein vollstaendiger sync mit $Prog
# (K-b: mit Versanderkennung; fuehrt sie aus) und erneut pruefen. Legt der
# Nachlauf dieses Laufs eine NEUE Aktion an (Wiederholung einer Kopie),
# folgt der naechste Durchgang; hoechstens drei Durchgaenge (K-f; so viele
# Versuche hat eine Kopie). Bleibt dieselbe Aktion offen, ist das ein FAIL.
# S1: Ein Durchgang zaehlt nur, wenn jeder sync darin Exit 0 hat und das
# Konto nennt und im Durchgang mindestens eine Aktion ausgefuehrt wurde
# (das erwartete Ereignis dieser Laeufe). Liefert $true, wenn keine mehr
# offen ist.
function Clear-DraftActions {
    param([string] $Prog, [string] $Nr)
    $g = Get-OpenDraftActions $Prog
    if (-not $g.Ok) {
        Add-Check $Nr 'offene Aktionen mit dem neuen Programm lesbar (action list/show --json)' $false ('exit ' + $g.Exit)
        return $false
    }
    if ($g.Draft.Count -eq 0) {
        Add-Check $Nr 'keine Aktion der Herkunft draft_update oder draft_discard wartet oder laeuft (geprueft mit dem neuen Programm)' $true ('offene Aktionen insgesamt: ' + $g.All.Count)
        return $true
    }
    Add-Info $Nr ('offen mit Herkunft draft_update/draft_discard: ' + $g.Draft.Count + '; je Konto ein vollstaendiger sync mit dem neuen Programm (mit Versanderkennung) fuehrt sie aus, hoechstens drei Durchgaenge') (Format-ActionList $g.Draft)
    $seen = @($g.Draft | ForEach-Object { $_.Id })
    $accEvent = { param($J, $A) [string] $J.account -ieq $A }
    for ($round = 1; $round -le 3; $round++) {
        $bad = @()
        $ran = 0
        foreach ($acc in $Accounts) {
            $s = Invoke-SyncOnce $Prog $acc
            $t = Test-OwnSync $s $acc $accEvent 'das JSON nennt das Konto'
            if (-not $t.Ok) { $bad += ((Get-AccLabel $acc) + ': ' + $t.Why) }
            $ran += $s.ActionsRun
            Add-Info ($Nr + 'a') ((Get-AccLabel $acc) + ': vollstaendiger sync mit dem neuen Programm (Durchgang ' + $round + ' von hoechstens 3)') $s.Line
        }
        if ($bad.Count -gt 0) {
            Add-Check ($Nr + 'b') ('Durchgang ' + $round + ': jeder sync mit Exit 0 und dem erwarteten Ereignis (S1)') $false ($bad -join "`n")
            return $false
        }
        $g2 = Get-OpenDraftActions $Prog
        if (-not $g2.Ok) {
            Add-Check ($Nr + 'b') 'offene Aktionen nach dem sync lesbar' $false ('exit ' + $g2.Exit)
            return $false
        }
        if ($g2.Draft.Count -eq 0) {
            Add-Check ($Nr + 'b') ('nach dem sync: keine Aktion der Herkunft draft_update oder draft_discard mehr offen, in diesem Durchgang ausgefuehrt: ' + $ran + ' (Durchgang ' + $round + '; S1: Exit 0 und mindestens eine ausgefuehrte Aktion)') ($ran -gt 0) $(if ($ran -gt 0) { '' } else { 'keine Aktion in diesen Laeufen ausgefuehrt: die offenen Aktionen verschwanden ohne Ereignis dieser Laeufe (Claude prueft action list --json)' })
            return ($ran -gt 0)
        }
        $still = @($g2.Draft | Where-Object { $seen -contains $_.Id })
        if ($still.Count -gt 0) {
            Add-Check ($Nr + 'b') 'nach dem sync: eine Aktion der Herkunft draft_update/draft_discard bleibt offen' $false (Format-ActionList $still)
            return $false
        }
        Add-Info ($Nr + 'b') ('neue Aktion aus dem Nachlauf dieses Laufs (Wiederholung): naechster Durchgang (hoechstens drei)') (Format-ActionList $g2.Draft)
        $seen = @($g2.Draft | ForEach-Object { $_.Id })
    }
    Add-Check ($Nr + 'b') 'nach drei Durchgaengen: weiter Aktionen der Herkunft draft_update/draft_discard offen' $false
    return $false
}

# ---- fruehere Kopien offener Entwuerfe (A11 Teil 1 (d))

# Zaehlt mit $Prog: draft list --json (older_copies: Kopien mit derselben
# Message-ID, die laut Spiegel noch im Entwuerfe-Ordner liegen) und je
# offenem Entwurf draft show (remote_previous_uids: seit A11, also mit rc12
# und rc13, nur die laut Spiegel noch im Entwuerfe-Ordner).
function Get-CopyCounts {
    param([string] $Prog)
    $l = Get-Drafts $Prog @('draft', 'pending_approval', 'ready')
    $sum = 0; $cand = 0; $ready = 0; $with = 0; $prev = 0; $shown = 0
    foreach ($d in $l.List) {
        $sum += $d.Older
        if ($d.Older -gt 0) {
            $with++
            if ($d.Status -eq 'ready') { $ready += $d.Older } else { $cand += $d.Older }
        }
        if ($shown -lt 200) {
            $shown++
            $dd = Get-DraftDetail $Prog ([string] $d.Id)
            if ($null -ne $dd) { $prev += @(Get-Arr $dd.remote_previous_uids).Count }
        }
    }
    $line = 'offene Entwuerfe: ' + $l.List.Count + '; fruehere Kopien im Entwuerfe-Ordner laut Spiegel (Summe older_copies): ' + $sum +
        ', davon bei Status draft/pending_approval: ' + $cand + ', bei ready (bleiben liegen): ' + $ready + '; Entwuerfe mit frueheren Kopien: ' + $with +
        '; remote_previous_uids zusammen: ' + $prev
    if ($l.List.Count -gt $shown) { $line += ' (nur die ersten ' + $shown + ' Entwuerfe gelesen)' }
    return New-Object PSObject -Property @{ Ok = ($l.Exit -eq 0 -and $l.Parsed); Sum = $sum; Cand = $cand; Ready = $ready; With = $with; Prev = $prev; Line = $line }
}

# Aktionen mit Herkunft $Sources, angelegt seit $Since; Zustaende und
# Ergebnisse der Ziele.
function Get-DraftOriginActions {
    param([string] $Prog, [string[]] $Sources, $Since)
    $r = Invoke-Pk $Prog @('action', 'list', '--limit', '500', '--json')
    $j = Get-Json $r.Out
    $ok = ($r.Exit -eq 0 -and $null -ne $j -and $null -ne $j.actions)
    $states = @{}; $results = @{}; $n = 0; $copies = 0
    if ($ok) {
        foreach ($a in (Get-Arr $j.actions)) {
            if ($Sources -notcontains [string] $a.source) { continue }
            $at = ConvertTo-Dto $a.created_at
            if ($null -ne $Since -and ($null -eq $at -or $at -lt $Since)) { continue }
            $n++
            $st = [string] $a.state
            if ($states.ContainsKey($st)) { $states[$st]++ } else { $states[$st] = 1 }
            $v = Get-ActionView $Prog ([string] $a.id)
            foreach ($t in (Get-Arr $v.targets)) {
                $copies++
                $k = [string] $t.result
                if (-not $k) { $k = '(offen)' }
                if ($results.ContainsKey($k)) { $results[$k]++ } else { $results[$k] = 1 }
            }
        }
    }
    $fs = (@($states.Keys | Sort-Object | ForEach-Object { $_ + ' ' + $states[$_] }) -join ', ')
    $fr = (@($results.Keys | Sort-Object | ForEach-Object { $_ + ' ' + $results[$_] }) -join ', ')
    return New-Object PSObject -Property @{ Ok = $ok; N = $n; Copies = $copies; States = $states; Results = $results;
        Line = ('Aktionen: ' + $n + ' (' + $(if ($fs) { $fs } else { '-' }) + '), Kopien: ' + $copies + ' (' + $(if ($fr) { $fr } else { '-' }) + ')') }
}

# ---- Textauszug (A11 Teil 3; D19: attach list nur fuer -ExtractMessages, K-a)

# Vorruebergehender Grund wie extract.IsTransientReason: beginnt mit
# "extractor failed: exit status 0xc" oder enthaelt "fork/exec", "exec:"
# oder "signal:".
function Test-TransientReason {
    param([string] $S)
    if (-not $S) { return $false }
    if ($S.ToLowerInvariant().StartsWith('extractor failed: exit status 0xc')) { return $true }
    foreach ($c in @('fork/exec', 'exec:', 'signal:')) { if ($S.Contains($c)) { return $true } }
    return $false
}

# attach list <Nachricht> --json: Anhaenge mit Status und Grund (ohne
# Dateiname); $null = nicht lesbar.
function Get-AttachStates {
    param([string] $Prog, [string] $Mid)
    $r = Invoke-Pk $Prog @('attach', 'list', $Mid, '--json') -TimeoutSec 120
    if ($r.Exit -ne 0) { return $null }
    $j = Get-Json $r.Out
    if ($null -eq $j -or $null -eq $j.attachments) { return $null }
    $list = @()
    foreach ($a in (Get-Arr $j.attachments)) {
        $list += New-Object PSObject -Property @{ Aid = [int64] $a.id; Mid = [int64] $Mid; Status = [string] $a.extract_status; Error = [string] $a.extract_error }
    }
    return , $list
}

# Stand der vorher voruebergehend gescheiterten Anhaenge: ok, pending,
# failed mit neuem Grund (endgueltig oder nach mehreren Versuchen), failed
# mit altem voruebergehendem Grund (nicht wieder eingereiht), skipped,
# nicht lesbar.
function Get-TransientBreakdown {
    param([string] $Prog, $List)
    $byMid = @{}
    foreach ($x in @($List)) {
        $k = [string] $x.Mid
        if (-not $byMid.ContainsKey($k)) { $byMid[$k] = @() }
        $byMid[$k] += [int64] $x.Aid
    }
    $res = @{ ok = 0; pending = 0; failed_new = 0; failed_old = 0; skipped = 0; unread = 0 }
    $items = @()
    foreach ($mid in $byMid.Keys) {
        $st = Get-AttachStates $Prog $mid
        foreach ($aid in $byMid[$mid]) {
            $x = $null
            if ($null -ne $st) { $x = @($st | Where-Object { $_.Aid -eq $aid }) | Select-Object -First 1 }
            $cls = 'unread'
            if ($null -ne $x) {
                switch ($x.Status) {
                    'ok' { $cls = 'ok' }
                    'pending' { $cls = 'pending' }
                    'skipped' { $cls = 'skipped' }
                    'failed' { if ((Test-TransientReason $x.Error) -and $x.Error -notmatch '\([0-9]+ attempts\)$') { $cls = 'failed_old' } else { $cls = 'failed_new' } }
                    default { $cls = 'unread' }
                }
            }
            $res[$cls]++
            $items += New-Object PSObject -Property @{ Aid = $aid; Mid = [int64] $mid; Class = $cls }
        }
    }
    $line = 'ok ' + $res.ok + ', pending ' + $res.pending + ' (Zaehler der Versuche nur in meta, nicht in attach list), failed mit neuem Grund ' + $res.failed_new +
        ', failed mit altem voruebergehendem Grund ' + $res.failed_old + ', skipped ' + $res.skipped + ', nicht lesbar ' + $res.unread
    return New-Object PSObject -Property @{ Res = $res; Items = $items; Line = $line }
}

# K-a: Anhaenge der Nachrichten aus -ExtractMessages (attach list je
# Nachricht nur fuer diese; die Zaehler je Konto kommen aus doctor --json).
# Liefert die Liste der voruebergehend gescheiterten Anhaenge (Aid, Mid).
function Measure-ExtractMessages {
    param([string] $Prog, [string] $Nr, [string] $Label)
    $trans = @()
    if ($ExtractMessages.Count -eq 0) {
        Add-Info $Nr ('ohne -ExtractMessages: keine Zaehlung je Nachricht (' + $Label + '; K-a: Zaehler je Konto nur aus doctor --json)')
        return , $trans
    }
    $att = 0; $failed = 0; $tr = 0; $unread = 0
    foreach ($mid in $ExtractMessages) {
        $st = Get-AttachStates $Prog $mid
        if ($null -eq $st) { $unread++; continue }
        foreach ($x in $st) {
            $att++
            if ($x.Status -ne 'failed') { continue }
            $failed++
            if (Test-TransientReason $x.Error) { $tr++; $trans += $x }
        }
    }
    Add-Info $Nr ('aus -ExtractMessages (' + $Label + ', Nachrichten ' + $ExtractMessages.Count + '): Anhaenge ' + $att + ', failed ' + $failed + ', davon mit voruebergehendem Grund ' + $tr + $(if ($unread -gt 0) { ', attach list nicht lesbar: ' + $unread } else { '' }))
    return , $trans
}
# ---- vollstaendiger Lauf (K4)

# K4: Wartet bis $Minutes auf einen neueren ABGESCHLOSSENEN Lauf des ganzen
# Kontos. Ein Lauf ueber alle Ordner (sync --watch, Takt 5 min oder sync
# request ohne Ordner) spiegelt jeden Ordner (last_sync_at in mailbox list)
# und prueft danach die Entwuerfe samt Nachlauf. Die Ablage spiegelt
# nur den Entwuerfe-Ordner, IDLE nur den Posteingang; deshalb zaehlt
# erst, wenn JEDER bisher gespiegelte Ordner des Kontos nach dem Beginn
# des Wartens neu gespiegelt ist, und danach 60 s fuer die Pruefung der
# Entwuerfe nach dem letzten Ordner. sync request ohne Ordner am Anfang
# und alle 4 Minuten. Liefert Ok, Why, Start und End (Ende des Laufs:
# letzter Ordner; $null ohne Lauf); merkt End in $script:RunEnds (B.3).
function Wait-FullRun {
    param([string] $Acc, [int] $Minutes)
    $t0 = [DateTimeOffset]::Now
    $m0 = Get-MailboxList $script:ExeFull $Acc
    $ids = @()
    if ($m0.Ok) { $ids = @($m0.Boxes | Where-Object { $null -ne (ConvertTo-Dto $_.last_sync_at) } | ForEach-Object { [int64] $_.id }) }
    $deadline = (Get-Date).AddMinutes($Minutes)
    Request-Sync $Acc
    $lastRequest = Get-Date
    $missing = $ids.Count
    while ((Get-Date) -lt $deadline) {
        Start-Sleep -Seconds 15
        $m = Get-MailboxList $script:ExeFull $Acc
        if ($m.Ok -and $ids.Count -gt 0) {
            $tmax = $null
            $missing = 0
            foreach ($b in $m.Boxes) {
                if ($ids -notcontains [int64] $b.id) { continue }
                $t = ConvertTo-Dto $b.last_sync_at
                if ($null -eq $t -or $t -le $t0) { $missing++; continue }
                if ($null -eq $tmax -or $t -gt $tmax) { $tmax = $t }
            }
            if ($missing -eq 0 -and $null -ne $tmax) {
                $wait = ($tmax.AddSeconds(60) - [DateTimeOffset]::Now).TotalSeconds
                if ($wait -gt 0) { Start-Sleep -Seconds ([int] [math]::Ceiling($wait)) }
                $script:RunEnds.Add($tmax)
                return New-Object PSObject -Property @{ Ok = $true; Start = $t0; End = $tmax; Why = ('vollstaendiger Lauf: alle ' + $ids.Count + ' Ordner nach ' + (Format-At $t0) + ' gespiegelt (letzter ' + (Format-At $tmax) + '), danach 60 s fuer die Pruefung der Entwuerfe') }
            }
        }
        if (((Get-Date) - $lastRequest).TotalSeconds -ge 240) { Request-Sync $Acc; $lastRequest = Get-Date }
    }
    return New-Object PSObject -Property @{ Ok = $false; Start = $t0; End = $null; Why = ('kein vollstaendiger Lauf in ' + $Minutes + ' Minuten erkennbar: ' + $missing + ' von ' + $ids.Count + ' Ordnern seit ' + (Format-At $t0) + ' nicht neu gespiegelt') }
}

# sync request -a <Konto> (ohne Ordner: Lauf ueber alle Ordner). Fehler
# zaehlen nicht (der regulaere Lauf kommt ohnehin).
function Request-Sync {
    param([string] $Acc)
    try { [void] (Invoke-Pk $script:ExeFull @('sync', 'request', '-a', $Acc, '--json') -TimeoutSec 60) } catch { }
}

# ---------------------------------------------------------------- aus D18 (A12)

# ---- PATH der geplanten Aufgaben (A12 Teil 4)

# Alle Aufrufe laufen mit dem PATH, den die geplanten Aufgaben sehen
# (Machine und User aus der Registry), nicht mit dem der aufrufenden
# Huelle (D17: dort fand die Huelle zuerst das pdftotext von Git fuer
# Windows).
function Set-TaskPath {
    $m = [Environment]::GetEnvironmentVariable('Path', 'Machine')
    $u = [Environment]::GetEnvironmentVariable('Path', 'User')
    $parts = @()
    foreach ($x in @($m, $u)) { if ($x) { $parts += $x } }
    if ($parts.Count -gt 0) { $env:PATH = ($parts -join ';') }
}
# doctor --json (mit pdftotext und den Zaehlern aus A12).
function Get-DoctorJson {
    param([string] $Prog)
    $r = Invoke-Pk $Prog @('doctor', '--json')
    return New-Object PSObject -Property @{ Exit = $r.Exit; J = (Get-Json $r.Out); Text = $r.Text }
}

# Zahl der offenen Entwuerfe mit remote taken_over und missing.
function Get-RemoteCounts {
    param([string] $Prog)
    $d = Get-Drafts $Prog @('draft', 'pending_approval', 'ready')
    $to = @($d.List | Where-Object { $_.Remote -eq 'taken_over' })
    $mi = @($d.List | Where-Object { $_.Remote -eq 'missing' })
    return New-Object PSObject -Property @{ Ok = $d.Parsed; TakenOver = $to.Count; Missing = $mi.Count;
        Line = ('taken_over ' + $to.Count + ' (' + (Format-Ids @($to | ForEach-Object { $_.Id })) + '), missing ' + $mi.Count + ' (' + (Format-Ids @($mi | ForEach-Object { $_.Id })) + ')') }
}

# extract_failed je Konto aus doctor --json (rc12 und rc13; K-a).
function Get-FailedFromDoctor {
    param($J)
    $parts = @()
    $sum = 0
    foreach ($a in (Get-Arr $J.accounts)) {
        $n = [int] $a.extract_failed
        $sum += $n
        $parts += ([string] $a.name + ': ' + $n + ' (davon nach mehreren Versuchen ' + [int] $a.extract_failed_exhausted + ', wartend ' + [int] $a.extract_waiting + ', skipped wegen pdftotext ' + [int] $a.extract_skipped_tool + ')')
    }
    return New-Object PSObject -Property @{ Sum = $sum; Line = ($parts -join '; ') }
}

# ---------------------------------------------------------------- aus D19 (A13)

# ---- W1/N5: klare Zeile, wenn Aufgaben aus bleiben

# Schreibt "AUFGABEN AUS: <Aufgaben mit Zustand>. Grund: ... Default ...".
# $Names: nur diese Aufgaben, sonst alle aus -Tasks. N5: jeder
# Abbruch nach 4.1 schreibt diese Zeile.
function Write-TasksOff {
    param([string] $Why, [string[]] $Names = $null, [string] $Default = '')
    $use = @($Tasks)
    if ($null -ne $Names) { $use = @($Names) }
    $labels = @()
    foreach ($tn in $use) {
        $st = ''
        try { $st = [string] (Get-ScheduledTask -TaskName $tn -ErrorAction SilentlyContinue).State } catch { }
        if (-not $st) { $st = '?' }
        $labels += ((Get-TaskLabel $tn) + ' (' + $st + ')')
    }
    $cur = Get-ProgramVersion $script:ExeFull
    if (-not $cur) { $cur = 'fehlt oder meldet keine Version' }
    $def = $Default
    if (-not $def) {
        if ($Rueckweg) {
            $def = 'nicht von Hand einschalten; Claude meldet den Stand (postkauz.exe meldet ' + $cur + '), der Betreiber entscheidet: Rueckweg von Hand nach abnahme_D21.md Abschnitt 6 fertig machen (postkauz-rc12.exe an seinen Platz, doctor, Aufgaben an) oder rc13 behalten (Aufgaben mit postkauz.exe einschalten)'
        } else {
            $def = 'nicht von Hand einschalten; Claude meldet den Stand (postkauz.exe meldet ' + $cur + '), der Betreiber entscheidet, ob rc13 bleibt (Aufgaben mit postkauz.exe einschalten) oder der Rueckweg laeuft (-Rueckweg)'
        }
    }
    Write-Log ('AUFGABEN AUS: ' + ($labels -join ', ') + '. Grund: ' + $Why + '. Default (abnahme_D21.md Abschnitt 8): ' + $def + '.')
}

# ---- K-d: laufende Sicherung

function Test-BackupProcess {
    param($P)
    return (([string] $P.CommandLine) -match '(?i)(^|[\s"])backup([\s"]|$)')
}

function Get-BackupProcesses {
    return @(Get-PkProcesses | Where-Object { Test-BackupProcess $_ })
}

# K-d: Laeuft ein postkauz backup, blockiert es das Anhalten (1.1, R.1).
# Erkennen, nennen, bis -WaitBackupMinutes warten; sonst $false (Abbruch
# vor dem Tausch).
function Wait-NoBackup {
    param([string] $Nr)
    $b = @(Get-BackupProcesses)
    if ($b.Count -eq 0) {
        Add-Info $Nr 'keine laufende Sicherung (postkauz backup) erkannt'
        return $true
    }
    Add-Info $Nr ('laufende Sicherung erkannt (postkauz backup, PID ' + ((@($b | ForEach-Object { [string] $_.ProcessId })) -join ', ') + '); das Skript wartet bis zu ' + $WaitBackupMinutes + ' Minuten (-WaitBackupMinutes), bevor es Aufgaben anhaelt (K-d)')
    $deadline = (Get-Date).AddMinutes($WaitBackupMinutes)
    while ((Get-Date) -lt $deadline) {
        Start-Sleep -Seconds 30
        $b = @(Get-BackupProcesses)
        if ($b.Count -eq 0) { break }
    }
    $ok = ($b.Count -eq 0)
    Add-Check $Nr ('laufende Sicherung beendet, bevor Aufgaben angehalten werden (hoechstens ' + $WaitBackupMinutes + ' Minuten gewartet)') $ok ('noch laufend: ' + $b.Count + $(if (-not $ok) { "`nAbbruch vor dem Tausch: die Sicherung zu Ende laufen lassen und das Skript neu starten (K-d)" } else { '' }))
    return $ok
}

# ---- Zaehler aus A14 (Teil 3 (c), Teil 1 (a))

# duplicate_groups je Konto aus doctor --json (A14 Teil 3 (c)). 0.3.0-rc12
# kennt das Feld nicht: dann Missing und "nicht verfuegbar".
function Get-DupGroups {
    param($J)
    $parts = @()
    $sum = 0
    $missing = $false
    foreach ($a in (Get-Arr $J.accounts)) {
        if ($null -eq $a.PSObject.Properties['duplicate_groups']) {
            $missing = $true
            $parts += ([string] $a.name + ': nicht verfuegbar')
            continue
        }
        $n = [int] $a.duplicate_groups
        $sum += $n
        $parts += ([string] $a.name + ': ' + $n)
    }
    $line = ($parts -join '; ')
    if ($missing) { $line += ' (das Programm kennt das Feld nicht)' }
    return New-Object PSObject -Property @{ Sum = $sum; Missing = $missing; Line = $line }
}

# Serverzeit einer Nachricht (show --json bzw. mail_get_message):
# internal_date, sonst date (A14 Teil 1 (a)). $null, wenn keine lesbar.
function Get-ServerTime {
    param($M)
    if ($null -eq $M) { return $null }
    $t = ConvertTo-Dto $M.internal_date
    if ($null -eq $t) { $t = ConvertTo-Dto $M.date }
    return $t
}

# A14 Teil 5, Teil A: aus dem Bestand je Konto (hoechstens die letzten
# $script:StockLimit Entwuerfe sent_by_human, draft list ist nach updated_at
# sortiert; W1 aus D20: 100 statt 500, und erst nach 4.1) die
# Zahl der Entwuerfe, deren zugeordnete Nachricht (sent_message_id) mit
# ihrer Serverzeit vor created_at minus 2 Minuten liegt, getrennt nach
# sent_detected_by. Nur Zahlen; braucht rc13 (sent_detected_by). Das
# Programm aendert diese Altfaelle nicht. show mit --headers: nur Kopf,
# kein Text.
function Measure-B1Stock {
    param([string] $Prog)
    $parts = @()
    $unread = 0
    $sumEarly = 0
    $sumRead = 0
    $sumNamed = 0
    foreach ($acc in $Accounts) {
        $label = Get-AccLabel $acc
        $r = Invoke-Pk $Prog @('draft', 'list', '-a', $acc, '--status', 'sent_by_human', '--limit', [string] $script:StockLimit, '--json')
        $j = Get-Json $r.Out
        if ($r.Exit -ne 0 -or $null -eq $j -or $null -eq $j.drafts) {
            $unread++
            $parts += ($label + ': draft list nicht lesbar (exit ' + $r.Exit + ')')
            continue
        }
        $n = 0; $early = 0; $miss = 0
        $by = @{}
        foreach ($d in (Get-Arr $j.drafts)) {
            $n++
            $dd = Get-DraftDetail $Prog ([string] $d.draft_id)
            if ($null -eq $dd) { $miss++; continue }
            $sumRead++
            if ([string] $dd.sent_detected_by) { $sumNamed++ }
            $sid = [int64] 0
            if ($null -ne $dd.sent_message_id) { $sid = [int64] $dd.sent_message_id }
            $ca = ConvertTo-Dto $dd.created_at
            if ($sid -le 0 -or $null -eq $ca) { $miss++; continue }
            $mv = Invoke-Pk $Prog @('show', [string] $sid, '--headers', '--json') -TimeoutSec 120
            $mj = $null
            if ($mv.Exit -eq 0) { $mj = Get-Json $mv.Out }
            $ts = Get-ServerTime $mj
            if ($null -eq $ts) { $miss++; continue }
            if ($ts -lt $ca.AddMinutes(-$script:ToleranceMinutes)) {
                $early++
                $way = [string] $dd.sent_detected_by
                if (-not $way) { $way = '(nicht genannt)' }
                if ($by.ContainsKey($way)) { $by[$way]++ } else { $by[$way] = 1 }
            }
        }
        $sumEarly += $early
        $ways = (@($by.Keys | Sort-Object | ForEach-Object { $_ + ' ' + $by[$_] }) -join ', ')
        if (-not $ways) { $ways = '-' }
        $parts += ($label + ': gelesen ' + $n + ', davon Nachricht vor created_at minus ' + $script:ToleranceMinutes + ' min: ' + $early + ' (' + $ways + '), ohne lesbare Nachricht oder Zeit: ' + $miss)
    }
    return New-Object PSObject -Property @{ Ok = ($unread -eq 0); Early = $sumEarly; Read = $sumRead; Named = $sumNamed; Line = ($parts -join "`n") }
}

# W1 (D20): 3.1i nach 4.1 (Aufgaben laufen wieder), in try/catch, nur INFO
# oder WARN (nach 4.1 greift kein Rueckweg mehr). K2 (D20): 3.1j prueft,
# dass gelesene Entwuerfe sent_by_human sent_detected_by nennen.
function Invoke-B1Stock {
    try {
        $b1 = Measure-B1Stock $script:ExeFull
        $b1Text = 'aus dem Bestand nach 4.1 (Aufgaben laufen; je Konto hoechstens die letzten ' + $script:StockLimit + ' Entwuerfe sent_by_human): Entwuerfe, deren zugeordnete Nachricht (Serverzeit, sonst Datum) vor created_at minus ' + $script:ToleranceMinutes + ' Minuten liegt: ' + $b1.Early + ', getrennt nach sent_detected_by (Altfaelle von B1; das Programm aendert sie nicht)'
        if ($b1.Ok) { Add-Info '3.1i' $b1Text $b1.Line } else { Add-Warn '3.1i' ($b1Text + '; nicht fuer alle Konten lesbar') $b1.Line }
        if ($b1.Read -gt 0 -and $b1.Named -eq 0) {
            Add-Warn '3.1j' ('kein gelesener Entwurf sent_by_human nennt sent_detected_by (gelesen: ' + $b1.Read + '); erwartet ist der Weg (message_id, fallback, thread, subject, scheduled, mark_sent) bei Entwuerfen mit Eintrag im Audit')
        } else {
            Add-Info '3.1j' ('gelesene Entwuerfe sent_by_human mit sent_detected_by: ' + $b1.Named + ' von ' + $b1.Read)
        }
    } catch {
        Add-Warn '3.1i' ('Zaehlung aus dem Bestand abgebrochen: ' + $_.Exception.Message)
    }
}
# ---- Konfiguration (nur lesen; nur B.1 legt eine temporaere Kopie an)

function Test-ExtractInConfig {
    try { return ([System.IO.File]::ReadAllText($Config) -match '(?m)^\s*\[extract\]\s*(#.*)?$') } catch { return $false }
}

function Get-PreviousCopiesValue {
    $m = [regex]::Match((Get-ConfigText), '(?m)^\s*previous_copies\s*=\s*["'']?([A-Za-z_]+)')
    if ($m.Success) { return $m.Groups[1].Value.ToLowerInvariant() }
    return ''
}

# Schluessel $Key in der Tabelle [$Table] von config.toml (Present, Value,
# Index der Zeile). Der Wert kommt nur bei [imap] command_timeout und
# [output] time_zone ins Protokoll (keine Namen, keine Pfade).
function Get-ConfigKey {
    param([string] $Table, [string] $Key)
    $res = New-Object PSObject -Property @{ Present = $false; Value = ''; Index = -1 }
    $text = Get-ConfigText
    if (-not $text) { return $res }
    $ls = $text -split "`r?`n"
    # Variablen sind ohne Gross-/Kleinschreibung: $sect, nicht $table
    # (das waere der Parameter $Table).
    $want = $Table.ToLowerInvariant()
    $sect = ''
    for ($i = 0; $i -lt $ls.Count; $i++) {
        $l = $ls[$i]
        if ($l -match '^\s*\[') {
            $m = [regex]::Match($l, '^\s*\[\s*([A-Za-z0-9_.-]+)\s*\]\s*(#.*)?$')
            if ($m.Success) { $sect = $m.Groups[1].Value.ToLowerInvariant() } else { $sect = '(andere)' }
            continue
        }
        if ($sect -ne $want) { continue }
        $m = [regex]::Match($l, '^\s*' + [regex]::Escape($Key) + '\s*=\s*(.*?)\s*(#.*)?$')
        if ($m.Success) {
            $res.Present = $true
            $res.Value = $m.Groups[1].Value
            $res.Index = $i
            break
        }
    }
    return $res
}

function Get-CommandTimeout { return (Get-ConfigKey 'imap' 'command_timeout') }

# A15 Teil 1: [output] time_zone (0.3.0-rc12 kennt den Schluessel nicht,
# unbekannte Schluessel sind ein Fehler beim Start).
function Get-TimeZoneKey { return (Get-ConfigKey 'output' 'time_zone') }

# S2 (Gegenpruefung von A13): eine Datei loeschen und mit Test-Path
# nachpruefen; liegt sie noch, eine WARN-Zeile mit dem Platzhalter (nie
# dem Pfad). Liefert $true, wenn sie weg ist.
function Remove-CheckedFile {
    param([string] $Nr, [string] $Path, [string] $Placeholder)
    if (-not $Path) { return $true }
    try { Remove-Item -LiteralPath $Path -Force -ErrorAction SilentlyContinue } catch { }
    $still = $true
    try { $still = Test-Path -LiteralPath $Path } catch { $still = $true }
    if ($still) {
        Add-Warn $Nr ('Datei ' + $Placeholder + ' liess sich nicht loeschen (Test-Path nach dem Loeschen); bitte von Hand loeschen (abnahme_D21.md Abschnitt 3, Harter Abbruch)')
        return $false
    }
    return $true
}

# S2: temporaere Konfiguration neben config.toml loeschen und nachpruefen
# (B.1 und B.9).
function Remove-TempConfig {
    param([string] $Nr, [string] $Path, [string] $Step)
    return (Remove-CheckedFile $Nr $Path ('<Datenordner>\config.d21-' + $Step + '-<GUID>.toml'))
}
# ---- Zaehler aus doctor --json (K-a; A13 Teil 1 (e), Teil 3 (b))

# drafts_held, drafts_hold_overdue, draft_copies_restored und
# capabilities_probed je Konto. Ein Programm vor A13 kennt die Felder nicht: dann 0
# und Missing.
function Get-A13Counts {
    param($J)
    $parts = @()
    $held = 0; $over = 0; $rest = @(); $missing = $false
    foreach ($a in (Get-Arr $J.accounts)) {
        $p = $a.PSObject.Properties
        $h = 0; $o = 0; $r = @(); $cp = '?'
        if ($null -eq $p['drafts_held']) { $missing = $true } else { $h = [int] $a.drafts_held }
        if ($null -ne $p['drafts_hold_overdue']) { $o = [int] $a.drafts_hold_overdue }
        if ($null -ne $p['draft_copies_restored']) { $r = @(Get-Arr $a.draft_copies_restored | ForEach-Object { [int64] $_ }) }
        if ($null -ne $p['capabilities_probed']) { $cp = [string] ([bool] $a.capabilities_probed) }
        $held += $h; $over += $o; $rest += $r
        $parts += ([string] $a.name + ': gehalten ' + $h + ', ueberfaellig ' + $o + ', Entwuerfe mit zurueckgeholter Kopie ' + (Format-Ids $r) + ', capabilities_probed ' + $cp)
    }
    $line = ($parts -join '; ')
    if ($missing) { $line += ' (Felder fehlen: das Programm kennt sie nicht, gezaehlt als 0)' }
    return New-Object PSObject -Property @{ Held = $held; Overdue = $over; Restored = $rest; Missing = $missing; Line = $line }
}

# Zahl der Treffer einer Suche im Konto (search --explain: Kopfzeile mit
# total, ohne alle Treffer zu lesen). -1 = nicht lesbar.
function Get-SearchTotal {
    param([string] $Prog, [string] $Acc, [string] $Q)
    $r = Invoke-Pk $Prog @('search', $Q, '-a', $Acc, '--limit', '1', '--json', '--fields', 'id', '--explain') -TimeoutSec 600
    if ($r.Exit -ne 0) { return -1 }
    foreach ($line in ($r.Out -split "`r?`n")) {
        $t = $line.Trim()
        if (-not $t.StartsWith('{')) { continue }
        $o = Get-Json $t
        if ($null -ne $o -and $null -ne $o.PSObject.Properties['total']) { return [int] $o.total }
    }
    return -1
}

# Teil A: Audit seit -AuditSince: Entwuerfe mit Aufraeum-Aktion der
# Herkunft draft_update (drafts.cleanup_queued, Ergebnis ok), davon spaeter
# (nach der ersten Aktion) sent_by_human (drafts.sent_detected) bzw.
# copy_gone (drafts.copy_gone_detected). Nur Zahlen (Beleg fuer B5).
function Get-CleanupHistory {
    param([string] $Prog)
    $first = @{}
    $q = Get-AuditPaged $Prog 'drafts.cleanup_queued' $AuditSince
    $ok = ($q.Exit -eq 0)
    foreach ($ev in $q.Events) {
        if ([string] $ev.result -ne 'ok') { continue }
        $src = ''
        if ($null -ne $ev.params) { $src = [string] $ev.params.source }
        if ($src -ne 'draft_update') { continue }
        $id = [int64] 0
        if ($null -ne $ev.params -and $null -ne $ev.params.draft_id) { $id = [int64] $ev.params.draft_id }
        if ($id -le 0) {
            foreach ($tg in (Get-Arr $ev.targets)) { if ([string] $tg -match '^draft:([0-9]+)$') { $id = [int64] $Matches[1] } }
        }
        if ($id -le 0) { continue }
        $ts = ConvertTo-Dto $ev.ts
        if (-not $first.ContainsKey($id)) { $first[$id] = $ts }
        elseif ($null -ne $ts -and ($null -eq $first[$id] -or $ts -lt $first[$id])) { $first[$id] = $ts }
    }
    $sent = @()
    $gone = @()
    foreach ($op in @('drafts.sent_detected', 'drafts.copy_gone_detected')) {
        $au = Get-AuditPaged $Prog $op $AuditSince
        if ($au.Exit -ne 0) { $ok = $false }
        foreach ($ev in $au.Events) {
            $ts = ConvertTo-Dto $ev.ts
            foreach ($tg in (Get-Arr $ev.targets)) {
                if (-not ([string] $tg -match '^draft:([0-9]+)$')) { continue }
                $id = [int64] $Matches[1]
                if (-not $first.ContainsKey($id)) { continue }
                if ($null -ne $first[$id] -and $null -ne $ts -and $ts -lt $first[$id]) { continue }
                if ($op -eq 'drafts.sent_detected') { if ($sent -notcontains $id) { $sent += $id } }
                else { if ($gone -notcontains $id) { $gone += $id } }
            }
        }
    }
    return New-Object PSObject -Property @{ Ok = $ok; Drafts = $first.Count; Sent = $sent.Count; Gone = $gone.Count;
        Line = ('Entwuerfe mit Aufraeum-Aktion draft_update seit ' + $AuditSince + ': ' + $first.Count + ', davon spaeter sent_by_human: ' + $sent.Count + ', spaeter copy_gone: ' + $gone.Count) }
}

# ---- Aufgaben eines Kontos (BV.9)

# Ruft dieser Text (Aktion einer Aufgabe oder eine Zeile ihres Skripts)
# sync fuer das Konto $Acc auf? 'konto' (-a/--account/-Konto <Konto>),
# 'alle' (--all) oder ''.
function Get-SyncKind {
    param([string] $T, [string] $Acc)
    if ($T -notmatch '(?i)(^|[\s"''])sync($|[\s"''])' -and $T -notmatch '(?i)run-?sync-?watch') { return '' }
    $toks = Split-CommandLine $T
    $kind = ''
    for ($i = 0; $i -lt $toks.Count; $i++) {
        $tk = ([string] $toks[$i]).Trim("'")
        if ($tk -ieq '--all' -or $tk -ieq '--all=true') { if (-not $kind) { $kind = 'alle' }; continue }
        if ($tk -match '^(?i)(-a|--account|-konto|-account)$') {
            if ($i + 1 -lt $toks.Count -and (([string] $toks[$i + 1]).Trim("'") -ieq $Acc)) { return 'konto' }
            continue
        }
        $m = [regex]::Match($tk, '^(?i)(?:--account=|-a=|-konto:)(.*)$')
        if ($m.Success -and $m.Groups[1].Value.Trim("'") -ieq $Acc) { return 'konto' }
    }
    return $kind
}

# Aufgaben aus -Tasks, die das Konto $Acc syncen: Aktion oder eine Zeile
# eines Skripts der Aktion (.ps1/.cmd/.bat, Zeilen mit postkauz). Zuerst
# die mit dem Konto; nur ohne solche die mit --all (dann All).
function Get-AccountTasks {
    param([string] $Acc)
    $konto = @()
    $alle = @()
    foreach ($tn in $Tasks) {
        if (Test-AuditTask $tn) { continue }
        $kind = ''
        foreach ($l in (Get-TaskActionLines $tn)) {
            $texts = @([string] $l.Cmd)
            foreach ($tok in (Split-CommandLine $l.Cmd)) {
                $p = ([string] $tok).Trim("'")
                if ($p -notmatch '(?i)\.(ps1|cmd|bat)$') { continue }
                if (-not [System.IO.Path]::IsPathRooted($p) -and $l.Dir) { $p = Join-Path $l.Dir $p }
                try {
                    if (Test-Path -LiteralPath $p) {
                        foreach ($line in [System.IO.File]::ReadAllLines($p)) {
                            $s = $line.Trim()
                            if ($s.StartsWith('#') -or $s.StartsWith('::') -or $s -match '^(?i)rem\s') { continue }
                            if ($s -match '(?i)postkauz') { $texts += $s }
                        }
                    }
                } catch { }
            }
            foreach ($t in $texts) {
                $k = Get-SyncKind $t $Acc
                if ($k -eq 'konto') { $kind = 'konto' } elseif ($k -eq 'alle' -and -not $kind) { $kind = 'alle' }
            }
        }
        if ($kind -eq 'konto') { $konto += $tn } elseif ($kind -eq 'alle') { $alle += $tn }
    }
    if ($konto.Count -gt 0) { return New-Object PSObject -Property @{ Names = $konto; All = $false } }
    return New-Object PSObject -Property @{ Names = $alle; All = ($alle.Count -gt 0) }
}
# ---- Spiegel und Audit je Entwurf

# Alle Orte der Nachricht(en) mit der Message-ID $MsgId im Konto
# -SelfAccount (Rolle, UID, lokale ID); leer, wenn nicht im Spiegel.
function Get-MirrorLocations {
    param([string] $MsgId)
    $locs = @()
    if (-not $MsgId) { return $locs }
    $r = Invoke-Pk $script:ExeFull @('show', $MsgId, '-a', $SelfAccount, '--json')
    $objs = @()
    if ($r.Exit -eq 0) {
        $j = Get-Json $r.Out
        if ($null -ne $j) { $objs += $j }
    } else {
        $m = [regex]::Match(($r.Out + "`n" + $r.Err), 'ambiguous message_id[^(]*\(ids ([0-9, ]+)')
        if ($m.Success) {
            foreach ($n in ($m.Groups[1].Value -split ',')) {
                $n = $n.Trim()
                if (-not $n) { continue }
                $s = Invoke-Pk $script:ExeFull @('show', $n, '--json')
                if ($s.Exit -eq 0) {
                    $sj = Get-Json $s.Out
                    if ($null -ne $sj) { $objs += $sj }
                }
            }
        }
    }
    foreach ($o in $objs) {
        foreach ($l in (Get-Arr $o.mailboxes)) {
            $locs += New-Object PSObject -Property @{ Role = [string] $l.role; Uid = [int64] $l.uid; Id = [string] $o.id }
        }
    }
    return $locs
}
# ---------------------------------------------------------------- Teil A

function Invoke-Umstellung {
    Write-Log '--- Teil 0: Voraussetzungen (aendert nichts)'
    $newFull = ''
    if ($NewExe) { $newFull = [System.IO.Path]::GetFullPath($NewExe) }
    Add-Check '0.1' 'neues Programm angegeben und vorhanden' ($newFull -and (Test-Path $newFull)) $newFull
    if (-not ($newFull -and (Test-Path $newFull))) { Stop-D21 'neues Programm fehlt; nichts geaendert' }
    $sums = Join-Path (Split-Path -Parent $newFull) 'SHA256SUMS'
    $hash = Get-Sha256 $newFull
    $want = ''
    if (Test-Path $sums) {
        foreach ($l in [System.IO.File]::ReadAllLines($sums)) { if ($l -match '^([0-9a-f]{64})\s+\*?postkauz-windows-amd64\.exe$') { $want = $Matches[1] } }
    }
    Add-Check '0.2' 'Pruefsumme des neuen Programms passt zu SHA256SUMS' ($want -and $hash -eq $want) ('sha256 ' + $hash + "`nSHA256SUMS " + $want)
    $rev = Get-VcsRevision $newFull
    if ($ExpectSha256) {
        Add-Check '0.2b' 'Pruefsumme des neuen Programms gleich -ExpectSha256' ($hash -eq $ExpectSha256.Trim().ToLowerInvariant()) ('sha256 ' + $hash + "`nerwartet " + $ExpectSha256 + "`nvcs.revision " + $rev)
    } else {
        Add-Info '0.2b' ('vcs.revision des neuen Programms: ' + $rev + ' (ohne -ExpectSha256)')
    }
    $v = Invoke-Pk $newFull @('version') -NoDirs
    Add-Check '0.3' ('neues Programm meldet ' + $ExpectVersion) ($v.Exit -eq 0 -and $v.Out -match [regex]::Escape($ExpectVersion)) $v.Text
    $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
    Add-Check '0.4' ('altes Programm meldet ' + $OldVersion) ($v.Exit -eq 0 -and $v.Out -match [regex]::Escape($OldVersion)) $v.Text
    $al = Invoke-Pk $script:ExeFull @('accounts', 'list', '--json')
    $aj = Get-Json $al.Out
    $known = @()
    if ($null -ne $aj -and $null -ne $aj.accounts) { $known = @(Get-Arr $aj.accounts | ForEach-Object { [string] $_.name }) }
    Register-AccountNames $known
    $unknown = @($Accounts | Where-Object { $known -notcontains $_ })
    $notGiven = @($known | Where-Object { $Accounts -notcontains $_ })
    Add-Check '0.5' '-Accounts entspricht genau den konfigurierten Konten (accounts list mit -DataDir und -Config)' ($Accounts.Count -gt 0 -and $al.Exit -eq 0 -and $unknown.Count -eq 0 -and $notGiven.Count -eq 0) ('angegeben: ' + $Accounts.Count + ', konfiguriert: ' + $known.Count + ', nicht konfiguriert: ' + $unknown.Count + ', konfiguriert, aber nicht angegeben: ' + $notGiven.Count + ', exit ' + $al.Exit)
    $missingTasks = @($Tasks | Where-Object { $null -eq (Get-ScheduledTask -TaskName $_ -ErrorAction SilentlyContinue) })
    Add-Check '0.6' '-Tasks angegeben (Pflicht) und jede Aufgabe vorhanden' ($Tasks.Count -gt 0 -and $missingTasks.Count -eq 0) ('Aufgaben: ' + $Tasks.Count + ', nicht gefunden: ' + $missingTasks.Count)
    Test-NoBackupTasks '0.6b'
    $scripts = Get-TaskScripts
    Add-Info '0.6c' ('Skripte (.ps1) in den Aktionen der Aufgaben: ' + $scripts.Count + '; 1.1 beendet jedes PowerShell, das eines davon ausfuehrt (K1)')
    # S3: Aufgaben ausserhalb von -Tasks, die postkauz betreiben.
    $out = Get-OutsideTasks
    if (-not $out.Ok) {
        Add-Warn '0.6d' 'Aufgaben ausserhalb von -Tasks nicht lesbar (Get-ScheduledTask); 1.1 prueft vor dem Anhalten noch einmal'
    } elseif (@($out.List | Where-Object { $_.Running }).Count -gt 0) {
        [void] (Test-NoOutsideRunning '0.6d' 'Teil 0')
    } else {
        Add-Info '0.6d' ('Aufgaben ausserhalb von -Tasks, die postkauz betreiben: ' + @($out.List).Count + ', davon laufend: 0 (S3: ihre Prozesse beendet das Skript nie; laeuft eine, bricht es vor dem Beenden ab)') (Format-OutsideTasks $out.List)
    }
    Add-Info '0.7' ('[draft] attach_deny_dirs/attach_deny_files in der Konfiguration: ' + $(if (Test-DenyKeys) { 'ja' } else { 'nein' }) + ' (rc12 und rc13 kennen sie)')
    $pcv = Get-PreviousCopiesValue
    Add-Info '0.7b' ('[draft] previous_copies: ' + $(if ($pcv) { $pcv } else { 'nicht gesetzt (Standard trash)' }) + ' (rc12 und rc13 kennen ihn; fuer Teil B nicht keep)')
    Test-MailboxRoles $script:ExeFull '0.8'
    $c = Get-CopyCounts $script:ExeFull
    if ($c.Ok) { Add-Info '0.9' ('vorher (rc12): ' + $c.Line) } else { Add-Warn '0.9' 'draft list --json nicht lesbar; fruehere Kopien nicht gezaehlt' }
    # K-a: Zaehler je Konto nur aus doctor --json.
    $dj0 = Get-DoctorJson $script:ExeFull
    if ($null -ne $dj0.J) {
        Add-Info '0.10' ('Anhaenge failed je Konto vorher (doctor --json, rc12, alle Anhaenge; K-a): ' + (Get-FailedFromDoctor $dj0.J).Line)
    } else {
        Add-Warn '0.10' ('doctor --json mit dem alten Programm nicht lesbar (exit ' + $dj0.Exit + '); Zaehler vorher fehlen')
    }
    $script:TransientList = Measure-ExtractMessages $script:ExeFull '0.10b' 'vorher, rc12'
    if ($null -eq $script:TransientList) { $script:TransientList = @() }
    $pp = $null
    if ($null -ne $dj0.J) { $pp = $dj0.J.pdftotext }
    Register-PdftotextPath $pp
    $script:ProbeBefore = ''
    if ($null -ne $pp) { $script:ProbeBefore = [string] $pp.probe }
    Add-Info '0.11' ('pdftotext laut doctor --json (rc12): ' + $(if ($null -ne $pp) { 'setting ' + [string] $pp.setting + ', version ' + [string] $pp.version + ', probe ' + [string] $pp.probe } else { 'nicht lesbar' }) + '; D21 aendert die Konfiguration nicht')
    Add-Info '0.11c' ('[extract] steht in der Konfiguration: ' + (Test-ExtractInConfig) + ' (rc12 und rc13 kennen es)')
    $rc = Get-RemoteCounts $script:ExeFull
    $script:RemoteBefore = $rc
    if ($rc.Ok) { Add-Info '0.12' ('offene Entwuerfe vor dem Anhalten der Aufgaben (rc12): ' + $rc.Line) } else { Add-Warn '0.12' 'draft list --json nicht lesbar; taken_over/missing nicht gezaehlt' }
    if ($null -ne $dj0.J) {
        $a0 = Get-A13Counts $dj0.J
        Add-Info '0.13' ('vor dem Tausch (rc12): gehaltene Entwuerfe ' + $a0.Held + ', ueberfaellig ' + $a0.Overdue + ', zurueckgeholte Kopien bei ' + @($a0.Restored).Count + ' Entwuerfen') $a0.Line
    }
    $ct = Get-CommandTimeout
    Add-Info '0.13b' ('[imap] command_timeout in der Konfiguration: ' + $(if ($ct.Present) { $ct.Value } else { 'nicht gesetzt' }) + ' (seit A13 nicht mehr noetig; betrieb.md 1.7e)')
    if ($AuditSince -match '^[0-9]{4}-[0-9]{2}-[0-9]{2}([T ][0-9:.]+(Z|[+-][0-9:]+)?)?$') {
        $ch = Get-CleanupHistory $script:ExeFull
        if ($ch.Ok) { Add-Info '0.14' ('Audit (rc12): ' + $ch.Line + ' (nur Zahlen)') } else { Add-Warn '0.14' ('Audit seit ' + $AuditSince + ' nicht vollstaendig lesbar; ' + $ch.Line) }
    } else {
        Add-Warn '0.14' '-AuditSince ist kein Datum (YYYY-MM-DD oder RFC 3339); Zaehlung im Audit entfaellt'
    }
    # A15 Teil 3: Zeile [output] time_zone. 0.3.0-rc12 startet mit dem
    # Schluessel nicht; eingeschaltet wird erst nach der Abnahme.
    $tz = Get-TimeZoneKey
    if ($tz.Present) {
        Add-Check '0.15' ('[output] time_zone in der Konfiguration: ' + $tz.Value + ' -- 0.3.0-rc12 startet mit dem Schluessel nicht (unbekannte Schluessel sind ein Fehler); vor D21 aus config.toml nehmen, eingeschaltet wird nach der Abnahme (abnahme_D21.md)') $false
    } else {
        Add-Info '0.15' '[output] time_zone in der Konfiguration: nicht gesetzt (nach dem Tausch gibt rc13 wie bisher in UTC aus; 2.9 nennt es)'
    }
    if ($null -ne $dj0.J) {
        $dg0 = Get-DupGroups $dj0.J
        if ($dg0.Missing) {
            Add-Info '0.16' 'Doppelgruppen je Konto (duplicate_groups) vor dem Tausch: nicht verfuegbar (das alte Programm nennt das Feld nicht)' $dg0.Line
        } else {
            Add-Info '0.16' ('Doppelgruppen je Konto (duplicate_groups) vor dem Tausch (rc12): ' + $dg0.Sum + ' (D20: Konto 1: 6, Konto 2: 0, Konto 3: 0)') $dg0.Line
        }
    }
    if ($script:NFail -gt 0) { Stop-D21 'Voraussetzungen fehlen; nichts geaendert' }

    Write-Log '--- Teil 1: Stand vorher (altes Programm)'
    # K-d: eine laufende Sicherung blockiert das Anhalten; vor dem ersten
    # aendernden Schritt abwarten, sonst Abbruch vor dem Tausch.
    if (-not (Wait-NoBackup '1.0')) { Stop-D21 'eine Sicherung (postkauz backup) laeuft noch; nichts geaendert' }
    $script:Changed = $true
    Stop-Tasks '1.1'
    if ($script:NFail -gt 0) { Stop-D21 'es laeuft noch ein postkauz oder ein Hilfsskript, eine Aufgabe liess sich nicht abschalten oder eine Aufgabe ausserhalb von -Tasks laeuft (S3); nichts getauscht' }
    $script:DocBefore = Get-Doctor $script:ExeFull
    Add-Check '1.2' 'doctor vorher: database ok, Schema 22' ($script:DocBefore.Database -eq 'ok' -and $script:DocBefore.Schema -eq 22) ('database ' + $script:DocBefore.Database + ', schema ' + $script:DocBefore.Schema + "`n" + (($script:DocBefore.Warnings) -join "`n"))
    $script:Before = Get-Drafts $script:ExeFull @('draft', 'pending_approval', 'ready')
    $beforeAt = [DateTimeOffset]::Now
    Add-Check '1.3' ('draft list vorher: ' + $script:Before.List.Count + ' offene Entwuerfe (unter der Grenze von 500)') ($script:Before.Exit -eq 0 -and $script:Before.Parsed -and $script:Before.List.Count -lt 500) ('JSON lesbar: ' + $script:Before.Parsed + "`n" + (Format-Drafts $script:Before.List))
    Set-AuditMark $script:ExeFull '1.3a' $beforeAt
    if ($script:NFail -gt 0) { Stop-D21 'Stand vorher nicht lesbar; nichts getauscht' }
    if ($BackupTo) {
        if (Test-Path -LiteralPath (Join-Path $BackupTo 'manifest.json')) {
            Add-Info '1.4a' 'im Ziel von -BackupTo liegt schon eine Sicherung (manifest.json): der Schnappschuss vor dem Tausch ersetzt den aelteren (etwa den der letzten Wochensicherung); Blobs, die schon dort liegen, werden nicht neu kopiert'
        }
        $b = Invoke-Pk $script:ExeFull @('backup', 'create', '--to', $BackupTo) -TimeoutSec 7200
        Add-Check '1.4' 'Sicherung geschrieben (betrieb.md 2.2): Exit 0 und "backup written to"' ($b.Exit -eq 0 -and $b.Out -match 'backup written to') ('exit ' + $b.Exit)
        if ($script:NFail -gt 0) { Stop-D21 'Sicherung gescheitert; nichts getauscht' }
    } else {
        Add-Info '1.4' 'keine Sicherung (ohne -BackupTo, empfohlen): ein Abschluss oder eine Verschiebung in den Papierkorb in Teil 3 bleibt auch nach dem Rueckweg'
    }
    $c = Get-CopyCounts $script:ExeFull
    $script:CopiesBefore = $c
    if ($c.Ok) {
        Add-Info '1.5' ('vor dem Tausch (rc12, Aufgaben aus): ' + $c.Line)
    } else {
        Add-Warn '1.5' 'draft list --json nicht lesbar; fruehere Kopien nicht gezaehlt'
    }

    Write-Log '--- Teil 2: Programm tauschen'
    $why = ''
    try {
        Install-Program $newFull $OldCopy
        $script:SwapAt = [DateTimeOffset]::Now.AddSeconds(-5)
        $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
        Add-Check '2.1' ('getauscht: ' + $script:ExeFull + ' meldet ' + $ExpectVersion + ', altes Programm als postkauz-rc12.exe aufgehoben') ($v.Out -match [regex]::Escape($ExpectVersion) -and (Test-Path $OldCopy)) $v.Text
        $d = Get-Doctor $script:ExeFull
        $old = @{}
        foreach ($w in $script:DocBefore.Warnings) { $old[(Get-WarningKey $w)] = $true }
        $new = @($d.Warnings | Where-Object { -not $old.ContainsKey((Get-WarningKey $_)) })
        Add-Check '2.2' ('doctor nachher: database ok, Schema unveraendert ' + $script:DocBefore.Schema + ', keine neue Warnung') ($d.Database -eq 'ok' -and $d.Schema -eq $script:DocBefore.Schema -and $new.Count -eq 0) ('database ' + $d.Database + ', schema ' + $d.Schema + "`nneu: " + (($new) -join "`n"))
        $gl = Get-GuardLine $script:ExeFull
        Add-Check '2.3' 'doctor nachher zeigt die Zeile attach_guard' ([bool] $gl) $gl
        $dj = Get-DoctorJson $script:ExeFull
        $pp = $null
        if ($null -ne $dj.J) { $pp = $dj.J.pdftotext }
        Register-PdftotextPath $pp
        $pd = $(if ($null -ne $pp) { 'setting ' + [string] $pp.setting + ', version ' + [string] $pp.version + ', probe ' + [string] $pp.probe + ', detail ' + [string] $pp.detail } else { 'doctor --json nicht lesbar' })
        if ($script:ProbeBefore -eq 'ok') {
            Add-Check '2.5' 'doctor --json nachher: pdftotext.probe ok (wie vorher)' ($null -ne $pp -and [string] $pp.probe -eq 'ok') $pd
        } else {
            Add-Info '2.5' ('doctor --json nachher: pdftotext (vorher probe ' + $script:ProbeBefore + ')') $pd
        }
        if ($null -ne $dj.J) {
            $script:FailedSwap = Get-FailedFromDoctor $dj.J
            Add-Info '2.6' ('Anhaenge failed je Konto nach dem Tausch (vor dem ersten Lauf): ' + $script:FailedSwap.Line)
            $a2 = Get-A13Counts $dj.J
            Add-Info '2.7' ('nach dem Tausch, vor dem ersten Lauf (rc13): gehaltene Entwuerfe ' + $a2.Held + ', ueberfaellig ' + $a2.Overdue + ', zurueckgeholte Kopien bei ' + @($a2.Restored).Count + ' Entwuerfen') $a2.Line
            # A14 Teil 5: Doppelgruppen aus Teil 3 (c) nach dem Tausch.
            $script:DupSwap = Get-DupGroups $dj.J
            if ($script:DupSwap.Missing) {
                Add-Warn '2.8' 'doctor --json nach dem Tausch nennt duplicate_groups nicht (A14 Teil 3 (c) erwartet)' $script:DupSwap.Line
            } else {
                Add-Info '2.8' ('Doppelgruppen je Konto nach dem Tausch (duplicate_groups, vor dem ersten Lauf; vorhandene Doppelzeilen fuehrt A15 nicht zusammen): ' + $script:DupSwap.Sum) $script:DupSwap.Line
            }
            # A15 Teil 1: Zeitzone, mit der rc13 ausgibt (doctor
            # output_time_zone; ohne Schluessel fehlt das Feld: UTC).
            $oz = 'UTC (ohne Schluessel, wie bisher)'
            if ($null -ne $dj.J.PSObject.Properties['output_time_zone'] -and [string] $dj.J.output_time_zone) { $oz = [string] $dj.J.output_time_zone }
            Add-Info '2.9' ('Zeitzone der Ausgaben laut doctor --json (rc13, output_time_zone): ' + $oz)
        }
        if ($script:NFail -gt 0) { $why = 'Tausch nicht in Ordnung' }
    } catch {
        Add-Check '2.x' ('Fehler beim Tausch: ' + $_.Exception.Message) $false
        $why = 'Fehler beim Tausch'
    }
    if ($why) { Stop-D21 ($why + '; kein sync mit dem neuen Programm') }
    if ($KeepStdioMcp) {
        Add-Info '2.4' 'Der stdio-MCP der Claude-App laeuft bis zum naechsten Neustart der App mit dem alten Programm (postkauz-rc12.exe).'
    }

    Write-Log '--- Teil 3: zwei vollstaendige Laeufe mit dem neuen Programm'
    $failsBefore = $script:NFail
    $script:RanNew = $true
    $s1 = Invoke-SyncRun $script:ExeFull '3.1' 'erster Lauf'
    $oa = Get-DraftOriginActions $script:ExeFull @('draft_update') $script:SwapAt
    $c1 = Get-CopyCounts $script:ExeFull
    Add-Info '3.1b' ('fruehere Kopien nach dem ersten Lauf: Nachlauf hat ' + $s1.Actions + ' Papierkorb-Aktionen mit ' + $s1.Copies + ' Kopien angelegt (Herkunft draft_update). Vorher (1.5): Summe older_copies ' + $script:CopiesBefore.Sum + ', Kandidaten ' + $script:CopiesBefore.Cand) ('jetzt (rc13): ' + $c1.Line + "`nAktionen draft_update seit dem Tausch: " + $oa.Line)
    if ($script:TransientList.Count -gt 0) {
        $bd = Get-TransientBreakdown $script:ExeFull $script:TransientList
        Add-Info '3.1c' ('vorher voruebergehend gescheiterte Anhaenge aus -ExtractMessages (' + $script:TransientList.Count + ') nach dem ersten Lauf: ' + $bd.Line)
    } else {
        Add-Info '3.1c' 'keine voruebergehend gescheiterten Anhaenge aus -ExtractMessages (K-a: keine Zaehlung je Nachricht)'
    }
    $dj = Get-DoctorJson $script:ExeFull
    if ($null -ne $dj.J) {
        Add-Info '3.1e' ('extract_failed je Konto nach dem ersten Lauf (doctor --json, K-a): ' + (Get-FailedFromDoctor $dj.J).Line + '; vorher (2.6): ' + $(if ($script:FailedSwap) { $script:FailedSwap.Line } else { '?' }))
        $a3 = Get-A13Counts $dj.J
        Add-Info '3.1g' ('nach dem ersten Lauf (rc13): gehaltene Entwuerfe ' + $a3.Held + ', ueberfaellig ' + $a3.Overdue + ', zurueckgeholte Kopien bei ' + @($a3.Restored).Count + ' Entwuerfen (' + (Format-Ids $a3.Restored) + '; nur der Mensch entfernt sie: draft cleanup <id>)') $a3.Line
    } else {
        Add-Warn '3.1e' ('doctor --json nach dem ersten Lauf nicht lesbar (exit ' + $dj.Exit + ')')
    }
    $rc = Get-RemoteCounts $script:ExeFull
    $mv = Get-AuditOp $script:ExeFull 'drafts.remote_check'
    $nMoved = @($mv.Events | Where-Object { [string] $_.reason -eq 'moved' }).Count
    $nRestored = @($mv.Events | Where-Object { [string] $_.reason -eq 'restored' }).Count
    $nEdited = @($mv.Events | Where-Object { [string] $_.reason -eq 'taken_over' -and ([string] ($_ | ConvertTo-Json -Depth 6 -Compress) -match 'edited_elsewhere') }).Count
    Add-Info '3.1f' ('offene Entwuerfe nach dem ersten Lauf: ' + $rc.Line + '; vorher (0.12): ' + $(if ($script:RemoteBefore) { $script:RemoteBefore.Line } else { '?' }) + '; Audit seit der Marke: moved ' + $nMoved + ', restored ' + $nRestored + ', taken_over mit edited_elsewhere ' + $nEdited + ' (nur genannt, kein Fehler)')
    # A13 Teil 2: Beleg je Konto (Suche, nur die Zahl der Treffer).
    $parts = @()
    $unread = 0
    foreach ($acc in $Accounts) {
        $np = Get-SearchTotal $script:ExeFull $acc 'has:photo'
        $na = Get-SearchTotal $script:ExeFull $acc 'has:attachment'
        if ($np -lt 0 -or $na -lt 0) { $unread++ }
        $parts += ((Get-AccLabel $acc) + ': has:photo ' + $(if ($np -ge 0) { [string] $np } else { '?' }) + ', has:attachment ' + $(if ($na -ge 0) { [string] $na } else { '?' }))
    }
    if ($unread -gt 0) {
        Add-Warn '3.1h' ('Nachrichten mit has:photo und has:attachment je Konto: Suche bei ' + $unread + ' Konten nicht lesbar') ($parts -join "`n")
    } else {
        Add-Info '3.1h' 'Nachrichten mit has:photo und has:attachment je Konto (rc13)' ($parts -join "`n")
    }
    # W1 (D20): die Zaehlung 3.1i aus dem Bestand laeuft erst nach 4.1
    # (Aufgaben wieder an), nicht hier.
    [void] (Test-Closed '3.2' 'ersten Lauf')
    if ($script:NFail -gt $failsBefore) { Stop-D21 'FAIL nach dem ersten Lauf; kein zweiter Lauf mit dem neuen Programm' }
    $s2 = Invoke-SyncRun $script:ExeFull '3.3' 'zweiter Lauf'
    $oa = Get-DraftOriginActions $script:ExeFull @('draft_update') $script:SwapAt
    $c2 = Get-CopyCounts $script:ExeFull
    Add-Info '3.3b' ('Papierkorb-Aktionen draft_update seit dem Tausch nach dem zweiten Lauf: ' + $oa.Line + '; neu angelegt im zweiten Lauf (Wiederholungen): ' + $s2.Actions) ('jetzt (rc13): ' + $c2.Line + "`nvorher (1.5, rc12): " + $script:CopiesBefore.Line)
    $bad = 0
    foreach ($k in @('failed', 'partial')) { if ($oa.States.ContainsKey($k)) { $bad += $oa.States[$k] } }
    if ($bad -gt 0) { Add-Warn '3.3b' ('Aktionen draft_update failed oder partial: ' + $bad + ' (z. B. stale: Kopie im Mailprogramm geaendert; der Nachlauf versucht es bis zu dreimal, danach bleibt die Kopie liegen)') }
    $dj = Get-DoctorJson $script:ExeFull
    if ($null -ne $dj.J) {
        $dg = Get-DupGroups $dj.J
        Add-Info '3.3c' ('Doppelgruppen je Konto nach dem zweiten Lauf (duplicate_groups): ' + $dg.Sum + '; nach dem Tausch (2.8): ' + $(if ($null -ne $script:DupSwap) { [string] $script:DupSwap.Sum } else { '?' }) + ' (rc13 legt nach "weg und wieder da" keine neue Doppelzeile an; vorhandene bleiben)') $dg.Line
    } else {
        Add-Warn '3.3c' ('doctor --json nach dem zweiten Lauf nicht lesbar (exit ' + $dj.Exit + '); duplicate_groups nicht gezaehlt')
    }
    $g = Test-Closed '3.4' 'zweiten Lauf'
    Add-Info '3.4c' 'Summe nach zwei Laeufen' ('sent_by_human: ' + (Format-Ids $g.Sent) + "`n  davon Grund scheduled: " + (Format-Ids $g.BySched) + "`n  davon mit ergaenzten Empfaengern: " + (Format-Ids $g.WithAdded) + "`nersetzt: " + (Format-Ids $g.Replaced) + "`ncopy_trashed: " + (Format-Ids $g.Trashed) + "`ncopy_gone: " + (Format-Ids $g.Gone) + "`nsupersede: " + (Format-Ids $g.Superseded) + "`ndiscarded: " + (Format-Ids $g.Discarded))
    $sched = @($g.After.List | Where-Object { $_.Remote -eq 'scheduled' })
    Add-Info '3.4d' ('offene Entwuerfe mit remote scheduled: ' + $sched.Count) (Format-Drafts $sched)
    Add-Info '3.5' 'Betreiber: Stimmen die Abschluesse (draft show <id> zeigt Betreff und Grund nur am Bildschirm)? Noch offen:' (Format-Drafts $g.After.List)
    $docAfter = Get-Doctor $script:ExeFull
    $old = @{}
    foreach ($w in $script:DocBefore.Warnings) { $old[(Get-WarningKey $w)] = $true }
    $new = @($docAfter.Warnings | Where-Object { -not $old.ContainsKey((Get-WarningKey $_)) })
    Add-Check '3.6' 'doctor nach den Laeufen: database ok, Schema 22, keine neue Warnung' ($docAfter.Database -eq 'ok' -and $docAfter.Schema -eq 22 -and $new.Count -eq 0) ('database ' + $docAfter.Database + ', schema ' + $docAfter.Schema + "`nneu: " + (($new) -join "`n"))
    $av = Invoke-Pk $script:ExeFull @('audit', 'verify', '--json') -TimeoutSec 1800
    $avj = Get-Json $av.Out
    Add-Check '3.7' 'audit verify: ok' ($av.Exit -eq 0 -and $null -ne $avj -and $avj.status -eq 'ok') ('exit ' + $av.Exit + ', status ' + [string] $avj.status)
    if ($script:NFail -gt $failsBefore) {
        Add-Info '3.8' 'FAIL in Teil 3: Abschluesse und Verschiebungen in den Papierkorb bleiben; offene Aktionen draft_update fuehrt E.0d mit rc13 aus (je Konto ein vollstaendiger sync mit Versanderkennung, hoechstens drei Durchgaenge), dann kommt das alte Programm zurueck (E.0).'
    }
    $script:Complete = $true
}

# ---------------------------------------------------------------- Teil B

# ---- MCP (stdio) fuer -AgentKeyFile (wie D16)

function Start-Mcp {
    param([string] $KeyFile)
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $script:ExeFull
    $psi.Arguments = ConvertTo-ArgString @('--data-dir', $DataDir, '--config', $Config, 'mcp')
    $psi.UseShellExecute = $false
    $psi.CreateNoWindow = $true
    $psi.RedirectStandardInput = $true
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.StandardOutputEncoding = $script:Utf8
    $psi.StandardErrorEncoding = $script:Utf8
    foreach ($k in @('POSTKAUZ_KEY', 'POSTKAUZ_KEY_FILE', 'POSTKAUZ_DATA_DIR', 'POSTKAUZ_CONFIG', 'POSTKAUZ_POLICY', 'POSTKAUZ_PROFILE')) {
        if ($psi.EnvironmentVariables.ContainsKey($k)) { $psi.EnvironmentVariables.Remove($k) }
    }
    $psi.EnvironmentVariables['POSTKAUZ_KEY_FILE'] = [System.IO.Path]::GetFullPath($KeyFile)
    $p = [System.Diagnostics.Process]::Start($psi)
    $script:McpErr = $p.StandardError.ReadToEndAsync()
    $script:Mcp = $p
    $script:McpId = 0
    $script:McpDead = ''
    $script:McpIn = New-Object System.IO.StreamWriter($p.StandardInput.BaseStream, $script:Utf8)
    $script:McpIn.NewLine = "`n"
    $script:McpIn.AutoFlush = $true
    $init = Send-Mcp 'initialize' @{ protocolVersion = '2025-06-18'; capabilities = @{}; clientInfo = @{ name = 'abnahme-d21'; version = '1' } }
    if ($null -eq $init -or $null -ne $init.error) { return $false }
    $line = (@{ jsonrpc = '2.0'; method = 'notifications/initialized' } | ConvertTo-Json -Compress -Depth 10)
    $script:McpIn.WriteLine($line)
    return $true
}

function Send-Mcp {
    param([string] $Method, $Params)
    if ($script:McpDead) { return $null }
    $script:McpId++
    $id = $script:McpId
    $line = (@{ jsonrpc = '2.0'; id = $id; method = $Method; params = $Params } | ConvertTo-Json -Compress -Depth 10)
    try { $script:McpIn.WriteLine($line) } catch { $script:McpDead = 'MCP-Server nimmt keine Anfrage mehr an (' + $Method + ')'; return $null }
    $deadline = (Get-Date).AddSeconds(60)
    while ($true) {
        $left = [int] ($deadline - (Get-Date)).TotalMilliseconds
        if ($left -le 0) { $script:McpDead = 'keine Antwort des MCP-Servers in 60 s (' + $Method + ')'; return $null }
        $t = $script:Mcp.StandardOutput.ReadLineAsync()
        if (-not $t.Wait($left)) { $script:McpDead = 'keine Antwort des MCP-Servers in 60 s (' + $Method + ')'; return $null }
        if ($null -eq $t.Result) { $script:McpDead = 'MCP-Server hat die Verbindung beendet (' + $Method + ')'; return $null }
        $o = Get-Json ([string] $t.Result)
        if ($null -ne $o -and $null -ne $o.id -and [int] $o.id -eq $id) { return $o }
    }
}

# Tool aufrufen; Ergebnis (structuredContent) oder Fehlerobjekt mit code,
# status und reason (wie D16).
function Invoke-McpTool {
    param([string] $Tool, $Arguments)
    $r = Send-Mcp 'tools/call' @{ name = $Tool; arguments = $Arguments }
    if ($null -eq $r) { return New-Object PSObject -Property @{ code = 'no_answer'; status = 'error'; reason = $script:McpDead } }
    if ($null -ne $r.error) { return New-Object PSObject -Property @{ code = ('rpc_' + [string] $r.error.code); status = 'error'; reason = '' } }
    if (-not [bool] $r.result.isError -and $null -ne $r.result.structuredContent) { return $r.result.structuredContent }
    $txt = ''
    foreach ($c in @($r.result.content)) { if ($null -ne $c) { $txt += [string] $c.text } }
    $e = Get-Json $txt
    if (-not [bool] $r.result.isError -and $null -ne $e -and @('denied', 'needs_approval', 'error') -notcontains [string] $e.status) {
        return $e
    }
    $code = 'error'; $status = ''; $reason = ''
    if ($null -ne $e) {
        if ($e.status) { $status = [string] $e.status; $code = $status }
        if ($e.code) { $code = [string] $e.code }
        if ($e.reason) { $reason = [string] $e.reason }
    } elseif (-not [bool] $r.result.isError) {
        $code = 'no_content'
    }
    return New-Object PSObject -Property @{ code = $code; status = $status; reason = $reason }
}

function Format-McpError {
    param($R)
    if ($null -eq $R) { return 'keine Antwort' }
    if (-not $R.code) { return 'kein Fehler' }
    return ('Fehler ' + [string] $R.code + ', Status ' + [string] $R.status + ', Grund ' + [string] $R.reason)
}

# Grund einer MCP-Ablehnung (reason, sonst code).
function Get-McpReason {
    param($R)
    if ($null -eq $R) { return 'no_answer' }
    if ($R.reason) { return [string] $R.reason }
    return [string] $R.code
}

function Test-McpAlive {
    param([string] $Nr)
    if (-not $script:McpDead) { return }
    Add-Check $Nr ('MCP-Sitzung: ' + $script:McpDead) $false
    Stop-D21 ('MCP-Server antwortet nicht; Teil B beendet (' + $script:McpDead + ')')
}

function Stop-Mcp {
    if ($null -eq $script:Mcp) { return }
    try { if ($null -ne $script:McpIn) { $script:McpIn.Close() } } catch { }
    $script:McpIn = $null
    if ($script:McpDead -or -not $script:Mcp.WaitForExit(15000)) { try { $script:Mcp.Kill() } catch { } }
    $script:Mcp = $null
}

# ---- Schrittsteuerung

function Stop-Step {
    param([string] $Why)
    throw ('D21-SCHRITT: ' + $Why)
}

function Invoke-Step {
    param([string] $Nr, [scriptblock] $Body)
    if ($Steps -notcontains $Nr) { Add-Info $Nr 'nicht gewaehlt (-Steps)'; return }
    try {
        & $Body
    } catch {
        $msg = [string] $_.Exception.Message
        if ($msg.StartsWith('D21-SCHRITT: ')) {
            Write-Log ('Schritt ' + $Nr + ' abgebrochen: ' + $msg.Substring(13))
        } else {
            throw
        }
    }
}

# ---- Spiegel und Probe-Entwuerfe (wie D16)

function Test-CopyInMirror {
    param([string] $MsgId, [int64] $Uid)
    $r = Invoke-Pk $script:ExeFull @('show', $MsgId, '-a', $SelfAccount, '--json')
    $objs = @()
    if ($r.Exit -eq 0) {
        $j = Get-Json $r.Out
        if ($null -ne $j) { $objs += $j }
    } else {
        $m = [regex]::Match(($r.Out + "`n" + $r.Err), 'ambiguous message_id[^(]*\(ids ([0-9, ]+)')
        if ($m.Success) {
            foreach ($n in ($m.Groups[1].Value -split ',')) {
                $n = $n.Trim()
                if (-not $n) { continue }
                $s = Invoke-Pk $script:ExeFull @('show', $n, '--json')
                if ($s.Exit -eq 0) {
                    $sj = Get-Json $s.Out
                    if ($null -ne $sj) { $objs += $sj }
                }
            }
        }
    }
    foreach ($o in $objs) {
        foreach ($l in (Get-Arr $o.mailboxes)) {
            if ([string] $l.role -ne 'drafts') { continue }
            if ([int64] $l.uid -eq $Uid) { return $true }
        }
    }
    return $false
}

# Wartet bis $Minutes, bis die Kopie des Entwurfs $Id im Spiegel des
# Entwuerfe-Ordners liegt (remote pushed mit remote_uid und show nennt die
# UID unter Rolle drafts). $NotUid: eine andere UID als diese (neue Kopie
# nach einer Aenderung). Liefert Ok, Why, Uid, MsgId, Detail.
function Wait-MirrorCopy {
    param([string] $Id, [int] $Minutes, [int64] $NotUid = 0, [switch] $PushedOnly)
    $deadline = (Get-Date).AddMinutes($Minutes)
    $why = 'draft show liefert nichts'
    $lastRequest = Get-Date
    $d = $null
    while ($true) {
        $d = Get-DraftDetail $script:ExeFull $Id
        if ($null -ne $d) {
            $remote = [string] $d.remote
            $uid = [int64] 0
            if ($null -ne $d.remote_uid) { $uid = [int64] $d.remote_uid }
            if (@('sent_by_human', 'abandoned') -contains [string] $d.status) {
                return New-Object PSObject -Property @{ Ok = $false; Why = ('Entwurf ist ' + [string] $d.status); Uid = $uid; MsgId = [string] $d.message_id; Detail = $d }
            }
            if ($remote -eq 'pushed' -and $uid -gt 0 -and $uid -ne $NotUid -and [string] $d.message_id) {
                if ($PushedOnly -or (Test-CopyInMirror ([string] $d.message_id) $uid)) {
                    return New-Object PSObject -Property @{ Ok = $true; Why = ('remote pushed (uid ' + $uid + ')' + $(if ($PushedOnly) { '' } else { ', Kopie im Spiegel des Entwuerfe-Ordners' })); Uid = $uid; MsgId = [string] $d.message_id; Detail = $d }
                }
                $why = 'remote pushed (uid ' + $uid + '), aber die Kopie ist noch nicht im Spiegel'
                if (((Get-Date) - $lastRequest).TotalSeconds -ge 120) { Request-Sync $SelfAccount; $lastRequest = Get-Date }
            } else {
                $why = 'remote ' + $remote + ', uid ' + $uid
            }
        }
        if ((Get-Date) -ge $deadline) { break }
        Start-Sleep -Seconds 2
    }
    return New-Object PSObject -Property @{ Ok = $false; Why = ($why + ' (nach ' + $Minutes + ' Minuten, -WaitPushMinutes)'); Uid = [int64] 0; MsgId = ''; Detail = $d }
}

# D19: Probe-Entwurf ueber MCP mit dem Agentenschluessel (mail_create_draft;
# $A ohne account und dry_run, z. B. kind, to, subject, body_markdown,
# hold_until, in_reply_to, attachments). Liefert Id und das Ergebnis R
# (structuredContent oder Fehlerobjekt).
function New-AgentDraft {
    param([string] $Nr, [string] $Desc, [hashtable] $A)
    $A['account'] = $SelfAccount
    $A['dry_run'] = $false
    $r = Invoke-McpTool 'mail_create_draft' $A
    Test-McpAlive $Nr
    $id = ''
    if ($null -ne $r -and -not $r.code -and $null -ne $r.draft_id) { $id = [string] $r.draft_id }
    Add-Check $Nr $Desc ([bool] $id) $(if ($id) { 'draft ' + $id } else { Format-McpError $r })
    if ($id) { $script:ProbeDrafts.Add($id) }
    return New-Object PSObject -Property @{ Id = $id; R = $r }
}
# drafts.supersede bzw. drafts.discard einmal (MCP oder CLI). -Human: als
# Mensch an der CLI (ohne Schluessel), etwa bei totem MCP oder [delete]
# agent_may = none (K-c). Liefert Ok, Reason, ActionId, Copies, Skipped,
# Status, Via (nie trash oder next_step: sie nennen den Ordner).
function Invoke-DraftClose {
    param([string] $Op, [string] $Id, [string] $By, [string] $Nr, [switch] $Human)
    $r = $null
    if ($AgentKeyFile -and -not $Human -and $null -ne $script:Mcp -and -not $script:McpDead) {
        if ($Op -eq 'supersede') {
            $r = Invoke-McpTool 'mail_supersede_draft' @{ draft_id = [int64] $Id; by_draft_id = [int64] $By; dry_run = $false }
        } else {
            $r = Invoke-McpTool 'mail_discard_draft' @{ draft_id = [int64] $Id; dry_run = $false }
        }
        Test-McpAlive $Nr
        if ($null -ne $r -and -not $r.code) {
            return New-Object PSObject -Property @{ Ok = $true; Reason = ''; ActionId = [int64] $r.action_id; Copies = [int] $r.copies; Skipped = [int] $r.skipped; Status = [string] $r.status; Via = 'MCP' }
        }
        return New-Object PSObject -Property @{ Ok = $false; Reason = (Get-McpReason $r); ActionId = [int64] 0; Copies = 0; Skipped = 0; Status = ''; Via = 'MCP' }
    }
    if ($Op -eq 'supersede') {
        $c = Invoke-Pk $script:ExeFull @('draft', 'supersede', $Id, '--by', $By, '--json')
    } else {
        $c = Invoke-Pk $script:ExeFull @('draft', 'discard', $Id, '--json')
    }
    $j = $null
    if ($c.Exit -eq 0) { $j = Get-Json $c.Out }
    if ($null -ne $j) {
        return New-Object PSObject -Property @{ Ok = $true; Reason = ''; ActionId = [int64] $j.action_id; Copies = [int] $j.copies; Skipped = [int] $j.skipped; Status = [string] $j.status; Via = 'CLI' }
    }
    $reason = Get-DenyReason $c
    if (-not $reason) { $reason = 'exit ' + $c.Exit }
    return New-Object PSObject -Property @{ Ok = $false; Reason = $reason; ActionId = [int64] 0; Copies = 0; Skipped = 0; Status = ''; Via = 'CLI' }
}
function Get-DraftAudit {
    param([string] $Op, [string] $Id)
    $au = Get-AuditOp $script:ExeFull $Op
    $list = @()
    foreach ($ev in $au.Events) {
        foreach ($tg in (Get-Arr $ev.targets)) {
            if ([string] $tg -eq ('draft:' + $Id)) { $list += $ev; break }
        }
    }
    return New-Object PSObject -Property @{ Ok = ($au.Exit -eq 0); Events = $list }
}

function Format-DraftState {
    param($D)
    if ($null -eq $D) { return 'draft show liefert nichts' }
    $s = 'Status ' + [string] $D.status + ', remote ' + [string] $D.remote
    if ($null -ne $D.remote_uid) { $s += ', remote_uid ' + [string] $D.remote_uid }
    $prev = @(Get-Arr $D.remote_previous_uids)
    $s += ', remote_previous_uids ' + $prev.Count
    if ($null -ne $D.older_copies) { $s += ', older_copies ' + [string] $D.older_copies }
    $ca = @(Get-Arr $D.cleanup_action_ids)
    $s += ', cleanup_action_ids ' + $(if ($ca.Count -gt 0) { ($ca -join ', ') } else { '(keine)' })
    if ($D.closed_reason) { $s += ', closed_reason ' + [string] $D.closed_reason }
    if ($D.closed_note) { $s += ', closed_note vorhanden' }
    if ($D.hold_until) { $s += ', hold_until ' + [string] $D.hold_until }
    $rs = @(Get-Arr $D.restored_copy_uids)
    if ($rs.Count -gt 0) { $s += ', restored_copy_uids ' + ($rs -join ', ') }
    return $s
}

function Test-OpenStatus {
    param([string] $St)
    return (@('draft', 'pending_approval', 'ready') -contains $St)
}

# Betreff einer Probe: synthetisch, mit Zeitstempel; nie im Protokoll.
function Get-ProbeSubject {
    param([string] $Step)
    return ('D21 Probe ' + $Step + ' ' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
}

# Sucht im eigenen Konto die neueste Nachricht mit dem Betreff $Subject im
# Ordner der Rolle $Box (search subject:"..." in:<Rolle>); fordert alle 2
# Minuten einen Lauf an. Betreff und Ordner kommen nie ins Protokoll.
function Find-ProbeMail {
    param([string] $Subject, [string] $Box, [int] $Minutes)
    $q = 'subject:"' + $Subject + '" in:' + $Box
    $deadline = (Get-Date).AddMinutes($Minutes)
    $lastRequest = (Get-Date).AddMinutes(-10)
    while ($true) {
        if (((Get-Date) - $lastRequest).TotalSeconds -ge 120) { Request-Sync $SelfAccount; $lastRequest = Get-Date }
        $r = Invoke-Pk $script:ExeFull @('search', $q, '-a', $SelfAccount, '--limit', '20', '--json', '--fields', 'id,date,thread_id') -TimeoutSec 300
        $best = ''
        $bestAt = $null
        $tid = ''
        if ($r.Exit -eq 0) {
            foreach ($line in ($r.Out -split "`r?`n")) {
                $t = $line.Trim()
                if (-not $t.StartsWith('{')) { continue }
                $o = Get-Json $t
                if ($null -eq $o -or $null -eq $o.id) { continue }
                $at = ConvertTo-Dto $o.date
                if (-not $best -or ($null -ne $at -and ($null -eq $bestAt -or $at -gt $bestAt))) { $best = [string] $o.id; $bestAt = $at; $tid = [string] $o.thread_id }
            }
        }
        if ($best) { return New-Object PSObject -Property @{ Ok = $true; Id = $best; At = $bestAt; ThreadId = $tid } }
        if ((Get-Date) -ge $deadline) { break }
        Start-Sleep -Seconds 15
    }
    return New-Object PSObject -Property @{ Ok = $false; Id = ''; At = $null; ThreadId = '' }
}

# show <id> --json als Objekt (oder $null); kommt nie ins Protokoll.
function Get-MessageView {
    param([string] $Id)
    $r = Invoke-Pk $script:ExeFull @('show', $Id, '--json')
    if ($r.Exit -ne 0) { return $null }
    return Get-Json $r.Out
}

# ---- Teil B: Bausteine (neu in D21)

# Adressen eines Felds (to, cc) einer Nachricht, klein geschrieben; nie im
# Protokoll.
function Get-AddrSet {
    param($V)
    $set = @()
    if ($null -eq $V) { return , $set }
    # X1 (D20): ein leeres Feld (leeres Array) liefert bei ConvertTo-Json
    # nichts; dann eine leere Menge (nicht [string] $V: bei Objekten @{...}).
    $t = ''
    try { $t = [string] ($V | ConvertTo-Json -Compress -Depth 6) } catch { $t = '' }
    if (-not $t) { return , $set }
    foreach ($m in [regex]::Matches($t, '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}')) {
        $a = $m.Value.ToLowerInvariant()
        if ($set -notcontains $a) { $set += $a }
    }
    return , $set
}

function Get-NormSubject {
    param([string] $S)
    if (-not $S) { return '' }
    return ([regex]::Replace($S.Trim(), '\s+', ' ')).ToLowerInvariant()
}

# mail_search im eigenen Konto: ueber MCP mit dem Agentenschluessel, wenn
# die Sitzung lebt, sonst als Mensch an der CLI (search --json). $Mailbox:
# Rolle oder leer. Liefert Ok, Via und Hits (Id, Subject, Roles, Flags).
# Anfrage und Betreff kommen nie ins Protokoll.
function Search-Hits {
    param([string] $Query, [string] $Mailbox = '', [int] $Limit = 100, [string] $Nr = 'B.2')
    $hits = @()
    if ($AgentKeyFile -and $null -ne $script:Mcp -and -not $script:McpDead) {
        $a = @{ query = $Query; account = $SelfAccount; limit = $Limit }
        if ($Mailbox) { $a['mailbox'] = $Mailbox }
        $r = Invoke-McpTool 'mail_search' $a
        Test-McpAlive $Nr
        if ($null -eq $r -or $r.code) { return New-Object PSObject -Property @{ Ok = $false; Via = 'MCP'; Hits = @(); Why = (Format-McpError $r) } }
        foreach ($h in (Get-Arr $r.hits)) {
            $hits += New-Object PSObject -Property @{ Id = [string] $h.id; Subject = [string] $h.subject; Roles = @(Get-Arr $h.roles | ForEach-Object { [string] $_ }); Flags = @(Get-Arr $h.flags | ForEach-Object { [string] $_ }) }
        }
        return New-Object PSObject -Property @{ Ok = $true; Via = 'MCP'; Hits = $hits; Why = '' }
    }
    $args2 = @('search', $Query, '-a', $SelfAccount, '--limit', [string] $Limit, '--json', '--fields', 'id,subject,roles,flags')
    if ($Mailbox) { $args2 += @('--mailbox', $Mailbox) }
    $s = Invoke-Pk $script:ExeFull $args2 -TimeoutSec 600
    if ($s.Exit -ne 0) { return New-Object PSObject -Property @{ Ok = $false; Via = 'CLI'; Hits = @(); Why = ('exit ' + $s.Exit) } }
    foreach ($line in ($s.Out -split "`r?`n")) {
        $t = $line.Trim()
        if (-not $t.StartsWith('{')) { continue }
        $o = Get-Json $t
        if ($null -eq $o -or $null -eq $o.id) { continue }
        $hits += New-Object PSObject -Property @{ Id = [string] $o.id; Subject = [string] $o.subject; Roles = @(Get-Arr $o.roles | ForEach-Object { [string] $_ }); Flags = @(Get-Arr $o.flags | ForEach-Object { [string] $_ }) }
    }
    return New-Object PSObject -Property @{ Ok = $true; Via = 'CLI'; Hits = $hits; Why = '' }
}

# Text eines Betreffs fuer subject:"..." (Anfuehrungszeichen weg).
function Get-SubjectQuery {
    param([string] $S)
    return ('subject:"' + ([string] $S).Replace('"', ' ').Trim() + '"')
}

# B.2: Treffer mit genau diesem Betreff am Tag $Day (Ortszeit des
# Rechners, wie after:/before: der Suche), ohne Treffer mit der Rolle
# drafts oder trash (fruehere Kopien des Entwurfs liegen im Papierkorb).
# Liefert Ok, Via, Count, Ids.
function Get-SubjectHits {
    param([string] $Subject, [DateTime] $Day)
    $q = (Get-SubjectQuery $Subject) + ' after:' + $Day.ToString('yyyy-MM-dd', [System.Globalization.CultureInfo]::InvariantCulture) + ' before:' + $Day.AddDays(1).ToString('yyyy-MM-dd', [System.Globalization.CultureInfo]::InvariantCulture)
    $s = Search-Hits $q '' 100 'B.2'
    $want = Get-NormSubject $Subject
    $ids = @($s.Hits | Where-Object { (Get-NormSubject $_.Subject) -eq $want -and @($_.Roles) -notcontains 'drafts' -and @($_.Roles) -notcontains 'trash' } | ForEach-Object { $_.Id })
    return New-Object PSObject -Property @{ Ok = $s.Ok; Via = $s.Via; Count = $ids.Count; Ids = $ids; Why = $s.Why }
}

# Traegt die Nachricht $Id laut Spiegel den Stern (Flag flagged)? $null,
# wenn show nicht lesbar ist.
function Test-Flagged {
    param([string] $Id)
    $m = Get-MessageView $Id
    if ($null -eq $m) { return $null }
    return (@(Get-Arr $m.flags | ForEach-Object { [string] $_ }) -contains 'flagged')
}

# Wartet bis $Minutes, bis der Stern der Nachricht $Id im Spiegel $Want
# ist; fordert alle 2 Minuten einen Lauf an.
function Wait-Flag {
    param([string] $Id, [bool] $Want, [int] $Minutes)
    $deadline = (Get-Date).AddMinutes($Minutes)
    $lastRequest = (Get-Date).AddMinutes(-10)
    while ($true) {
        $f = Test-Flagged $Id
        if ($null -ne $f -and $f -eq $Want) { return $true }
        if ((Get-Date) -ge $deadline) { return $false }
        if (((Get-Date) - $lastRequest).TotalSeconds -ge 120) { Request-Sync $SelfAccount; $lastRequest = Get-Date }
        Start-Sleep -Seconds 10
    }
}

# Stand der Ordner des Kontos (IDs der gespiegelten Ordner).
function Get-SyncedBoxIds {
    param([string] $Acc)
    $m = Get-MailboxList $script:ExeFull $Acc
    if (-not $m.Ok) { return @() }
    return @($m.Boxes | Where-Object { $null -ne (ConvertTo-Dto $_.last_sync_at) } | ForEach-Object { [int64] $_.id })
}

# Endete seit $Since ein vollstaendiger Lauf (jeder der Ordner $Ids danach
# neu gespiegelt)? Liefert Done und Last (letzter Ordner) bzw. Missing.
function Test-FullRunSince {
    param([string] $Acc, $Ids, [DateTimeOffset] $Since)
    $m = Get-MailboxList $script:ExeFull $Acc
    $missing = 0
    $tmax = $null
    if ($m.Ok) {
        foreach ($b in $m.Boxes) {
            if (@($Ids) -notcontains [int64] $b.id) { continue }
            $t = ConvertTo-Dto $b.last_sync_at
            if ($null -eq $t -or $t -le $Since) { $missing++; continue }
            if ($null -eq $tmax -or $t -gt $tmax) { $tmax = $t }
        }
    }
    return New-Object PSObject -Property @{ Ok = $m.Ok; Done = ($m.Ok -and @($Ids).Count -gt 0 -and $missing -eq 0); Last = $tmax; Missing = $missing }
}

# ---- B.1 Zeitzone der Ausgaben (A15 Teil 1; ohne Handgriff)

# Wert des Feldes $Field aus der JSON-Ausgabe als Text, wie das Programm
# ihn schreibt (Regex auf den Rohtext, damit keine Umwandlung der Zeit
# dazwischenkommt). Kommt nie ins Protokoll ausser der Zeit selbst.
function Get-RawField {
    param([string] $Json, [string] $Field)
    if (-not $Json) { return '' }
    $m = [regex]::Match($Json, '"' + [regex]::Escape($Field) + '"\s*:\s*"([^"]*)"')
    if ($m.Success) { return $m.Groups[1].Value }
    return ''
}

# Temporaere Konfiguration neben config.toml: Kopie mit
# [output] time_zone = "Europe/Berlin" (vorhandener Abschnitt [output]
# bekommt die Zeile, sonst wird er angehaengt). Liefert den Pfad oder ''.
function New-TempZoneConfig {
    $text = Get-ConfigText
    if (-not $text) { return '' }
    $ls = @($text -split "`r?`n")
    $out = New-Object System.Collections.Generic.List[string]
    $done = $false
    foreach ($l in $ls) {
        $out.Add($l)
        if (-not $done -and $l -match '^\s*\[\s*output\s*\]\s*(#.*)?$') {
            $out.Add('time_zone = "Europe/Berlin"')
            $done = $true
        }
    }
    if (-not $done) {
        $out.Add('')
        $out.Add('[output]')
        $out.Add('time_zone = "Europe/Berlin"')
    }
    $p = Join-Path (Split-Path -Parent ([System.IO.Path]::GetFullPath($Config))) ('config.d21-B1-' + [guid]::NewGuid().ToString('N') + '.toml')
    [System.IO.File]::WriteAllText($p, (($out.ToArray()) -join "`r`n") + "`r`n", $script:Utf8)
    $script:TempCfg = $p
    return $p
}

# Vergleicht zwei Ausgaben desselben Zeitpunkts: $A ohne, $B mit Zeitzone.
# OK: $A endet auf Z, $B auf +01:00 oder +02:00, derselbe Zeitpunkt.
function Test-ZonePair {
    param([string] $A, [string] $B)
    $ta = ConvertTo-Dto $A
    $tb = ConvertTo-Dto $B
    $ok = ($A -match 'Z$' -and $B -match '\+0[12]:00$' -and $null -ne $ta -and $null -ne $tb -and $ta.UtcTicks -eq $tb.UtcTicks)
    return $ok
}

function Invoke-B1 {
    Write-Log '--- B.1: Zeitzone der Ausgaben (A15 Teil 1): draft show und show mit der echten Konfiguration und mit einer temporaeren Kopie mit [output] time_zone = "Europe/Berlin" (nur lesen)'
    $tz = Get-TimeZoneKey
    if ($tz.Present) {
        Add-Skip 'B.1' ('[output] time_zone steht schon in der Konfiguration (' + $tz.Value + '): die Probe braucht eine Konfiguration ohne den Schluessel; Zeitzone schon eingeschaltet (abnahme_D21.md, Nach der Abnahme)')
        return
    }
    $dl = Invoke-Pk $script:ExeFull @('draft', 'list', '-a', $SelfAccount, '--limit', '1', '--json')
    $dj = Get-Json $dl.Out
    $did = ''
    if ($dl.Exit -eq 0 -and $null -ne $dj) { foreach ($d in (Get-Arr $dj.drafts)) { if (-not $did) { $did = [string] $d.draft_id } } }
    $sr = Invoke-Pk $script:ExeFull @('search', 'in:inbox', '-a', $SelfAccount, '--limit', '1', '--json', '--fields', 'id') -TimeoutSec 300
    $mid = ''
    if ($sr.Exit -eq 0) {
        foreach ($line in ($sr.Out -split "`r?`n")) {
            $t = $line.Trim()
            if (-not $t.StartsWith('{')) { continue }
            $o = Get-Json $t
            if ($null -ne $o -and $null -ne $o.id -and -not $mid) { $mid = [string] $o.id }
        }
    }
    Add-Check 'B.1a' 'juengster Entwurf und juengste Nachricht im Posteingang des eigenen Kontos lesbar (nur lesen)' ($did -and $mid) ('Entwurf: ' + $(if ($did) { $did } else { '(keiner)' }) + ', Nachricht: ' + $(if ($mid) { $mid } else { '(keine)' }))
    if (-not ($did -and $mid)) { Stop-Step 'kein Entwurf oder keine Nachricht' }
    $cfg = ''
    try {
        $cfg = New-TempZoneConfig
        Add-Check 'B.1b' 'temporaere Konfiguration <Datenordner>\config.d21-B1-<GUID>.toml mit [output] time_zone = "Europe/Berlin" angelegt (die echte bleibt unveraendert)' ([bool] $cfg) ''
        if (-not $cfg) { Stop-Step 'temporaere Konfiguration nicht angelegt' }
        $d1 = Invoke-Pk $script:ExeFull @('draft', 'show', $did, '--json')
        $d2 = Invoke-Pk $script:ExeFull @('draft', 'show', $did, '--json') -Cfg $cfg
        $a = Get-RawField $d1.Out 'created_at'
        $b = Get-RawField $d2.Out 'created_at'
        Add-Check 'B.1c' ('draft show ' + $did + ' --json: created_at ohne Schluessel mit Z, mit "Europe/Berlin" mit +01:00 bzw. +02:00, derselbe Zeitpunkt') ($d1.Exit -eq 0 -and $d2.Exit -eq 0 -and (Test-ZonePair $a $b)) ('ohne: ' + $a + ' (exit ' + $d1.Exit + ')' + "`nmit: " + $b + ' (exit ' + $d2.Exit + ')')
        $m1 = Invoke-Pk $script:ExeFull @('show', $mid, '--json')
        $m2 = Invoke-Pk $script:ExeFull @('show', $mid, '--json') -Cfg $cfg
        $a = Get-RawField $m1.Out 'date'
        $b = Get-RawField $m2.Out 'date'
        Add-Check 'B.1d' ('show ' + $mid + ' --json: date ohne Schluessel mit Z, mit "Europe/Berlin" mit +01:00 bzw. +02:00, derselbe Zeitpunkt') ($m1.Exit -eq 0 -and $m2.Exit -eq 0 -and (Test-ZonePair $a $b)) ('ohne: ' + $a + ' (exit ' + $m1.Exit + ')' + "`nmit: " + $b + ' (exit ' + $m2.Exit + ')')
        $dc = Invoke-Pk $script:ExeFull @('doctor', '--json') -Cfg $cfg
        $oz = Get-RawField $dc.Out 'output_time_zone'
        Add-Info 'B.1e' ('doctor --json mit der temporaeren Konfiguration: output_time_zone ' + $(if ($oz) { $oz } else { '(fehlt)' }) + ' (exit ' + $dc.Exit + ')')
    } finally {
        if ($cfg) {
            $gone = Remove-TempConfig 'B.1f' $cfg 'B1'
            if ($gone) {
                $script:TempCfg = ''
                Add-Check 'B.1f' 'temporaere Konfiguration geloescht und nachgeprueft (Test-Path)' $true ''
            } else {
                Add-Check 'B.1f' 'temporaere Konfiguration geloescht und nachgeprueft (Test-Path)' $false 'liegt noch: von Hand loeschen (abnahme_D21.md Abschnitt 7)'
            }
        }
    }
}

# ---- B.2 keine zweite Zeile bei einer aus einem Entwurf gesendeten Mail (A15 Teil 2)

# Pfade der Ordner, in denen die Nachricht $Id laut Spiegel liegt.
function Get-MessageBoxPaths {
    param([string] $Id)
    $m = Get-MessageView $Id
    if ($null -eq $m) { return @() }
    return @(Get-Arr $m.mailboxes | ForEach-Object { [string] $_.mailbox } | Where-Object { $_ } | Select-Object -Unique)
}

# K1 (D20): wurde ein Ordner aus $Paths (ohne Rolle inbox: ein IDLE-Lauf
# nur fuer den Posteingang zaehlt nicht) zwischen $From und $To
# gespiegelt? Liefert Ok (Liste lesbar) und Hit.
function Test-BoxSyncedBetween {
    param([string] $Acc, $Paths, [DateTimeOffset] $From, [DateTimeOffset] $To)
    $m = Get-MailboxList $script:ExeFull $Acc
    $hit = $false
    if ($m.Ok) {
        foreach ($b in $m.Boxes) {
            if ([string] $b.role -eq 'inbox') { continue }
            if (@($Paths) -notcontains [string] $b.path) { continue }
            $t = ConvertTo-Dto $b.last_sync_at
            if ($null -ne $t -and $t -gt $From -and $t -le $To) { $hit = $true }
        }
    }
    return New-Object PSObject -Property @{ Ok = $m.Ok; Hit = $hit }
}

function Invoke-B2 {
    Write-Log '--- B.2: Stern an einer aus einem PostKauz-Entwurf gesendeten Mail weg und sofort wieder (zwischen zwei Laeufen): weiter genau ein Treffer (A15 Teil 2)'
    if (-not $StarSentDraft) { Add-Skip 'B.2' 'ohne -StarSentDraft <ID> (ein Entwurf des eigenen Kontos mit sent_by_human ueber message_id, dessen gesendete Mail in Gesendet liegt, ohne Stern; gibt es keinen, belegen die Tests aus A15 Teil 2 (b))'; return }
    $d = Get-DraftDetail $script:ExeFull $StarSentDraft
    $sid = ''
    if ($null -ne $d -and $null -ne $d.sent_message_id) { $sid = [string] $d.sent_message_id }
    $okD = ($null -ne $d -and [string] $d.status -eq 'sent_by_human' -and [string] $d.sent_detected_by -eq 'message_id' -and [bool] $sid -and $sid -ne '0')
    if (-not $okD) {
        Add-Skip 'B.2' ('-StarSentDraft ' + $StarSentDraft + ': kein Entwurf mit sent_by_human, sent_detected_by message_id und sent_message_id (' + $(if ($null -eq $d) { 'draft show nicht lesbar' } else { 'Status ' + [string] $d.status + ', sent_detected_by ' + [string] $d.sent_detected_by }) + '); einen anderen waehlen und mit -Steps B.2 wiederholen')
        return
    }
    $m = Get-MessageView $sid
    if ($null -eq $m) { Add-Skip 'B.2' ('gesendete Mail ' + $sid + ' nicht lesbar (show --json)'); return }
    $roles = @(Get-Arr $m.mailboxes | ForEach-Object { [string] $_.role })
    $flagged = (@(Get-Arr $m.flags | ForEach-Object { [string] $_ }) -contains 'flagged')
    $okA = (([string] $m.account -ieq $SelfAccount) -and $roles -contains 'sent' -and -not $flagged)
    if (-not $okA) {
        Add-Skip 'B.2' ('gesendete Mail ' + $sid + ' passt nicht: eigenes Konto ' + ([string] $m.account -ieq $SelfAccount) + ', in Gesendet ' + ($roles -contains 'sent') + ', Stern ' + $flagged + ' (verlangt: eigenes Konto, in Gesendet, ohne Stern); einen anderen Entwurf waehlen')
        return
    }
    Add-Check 'B.2a' ('Entwurf ' + $StarSentDraft + ': sent_by_human ueber message_id; gesendete Mail ' + $sid + ' im eigenen Konto in Gesendet, ohne Stern') $true ''
    $script:StarMsg = $sid
    $subject = [string] $m.subject
    $date = ConvertTo-Dto $m.date
    if (-not $subject.Trim() -or $null -eq $date) {
        Add-Skip 'B.2' 'Betreff nicht eindeutig (Mail ohne Betreff oder ohne Datum); einen anderen Entwurf waehlen und mit -Steps B.2 wiederholen'
        return
    }
    $day = $date.ToLocalTime().Date
    $h0 = Get-SubjectHits $subject $day
    if (-not $h0.Ok) {
        Add-Check 'B.2b' ('mail_search nach dem Betreff lesbar (' + $h0.Via + ')') $false $h0.Why
        Stop-Step 'Suche nicht lesbar'
    }
    if ($h0.Count -eq 0 -or @($h0.Ids) -notcontains $sid) {
        # K3 (D20): Bedienfehler, kein Programmfehler.
        Add-Skip 'B.2' ('Betreff ueber die Suche nicht auffindbar (Treffer ohne Rolle drafts und trash: ' + $h0.Count + ', ' + $h0.Via + '); Claude prueft Kandidaten vorher mit derselben Suche (abnahme_D21.md Abschnitt 5)')
        return
    }
    if ($h0.Count -ne 1) {
        Add-Skip 'B.2' ('Betreff nicht eindeutig: ' + $h0.Count + ' Treffer ohne Rolle drafts und trash am Tag der Mail (' + (Format-Ids $h0.Ids) + '; vielleicht schon eine alte Doppelzeile, siehe duplicate_groups); einen anderen Entwurf waehlen und mit -Steps B.2 wiederholen')
        return
    }
    Add-Check 'B.2b' ('mail_search (' + $h0.Via + '): genau ein Treffer fuer den Betreff am Tag der Mail (ohne Rolle drafts und trash)') $true ('Treffer: ' + (Format-Ids $h0.Ids))
    # Handgriff 1: Stern setzen.
    Add-Info 'B.2c' ('JETZT: im Webmail im Ordner "Gesendet" die Mail ' + $sid + ' (Betreff nur am Bildschirm: postkauz show ' + $sid + ') mit einem Stern markieren. Nichts senden, nichts sonst. Das Skript wartet bis zu ' + $WaitEditMinutes + ' Minuten, bis der Spiegel den Stern zeigt.')
    $okF = Wait-Flag $sid $true $WaitEditMinutes
    Add-Check 'B.2c' 'der Spiegel zeigt den Stern (flagged)' $okF $(if ($okF) { '' } else { 'kein Stern im Spiegel: Bedienfehler wahrscheinlich (andere Mail markiert) oder kein Lauf in der Frist' })
    if (-not $okF) { Stop-Step 'kein Stern' }
    $run = Wait-FullRun $SelfAccount $WaitRunMinutes
    $h1 = Get-SubjectHits $subject $day
    Add-Check 'B.2d' 'nach einem vollstaendigen Lauf mit Stern: weiter genau ein Treffer (ohne Rolle drafts und trash)' ($run.Ok -and $h1.Ok -and $h1.Count -eq 1) ('Treffer: ' + $h1.Count + ' (' + (Format-Ids $h1.Ids) + ', ' + $h1.Via + ")`n" + $run.Why)
    if (-not ($run.Ok -and $h1.Ok -and $h1.Count -eq 1)) { Stop-Step 'schon mit Stern nicht eindeutig' }
    # Handgriff 2: Stern weg und sofort wieder, direkt nach dem Ende eines
    # vollstaendigen Laufs. In diesem Fenster fordert das Skript keinen Lauf
    # an.
    $boxes = Get-SyncedBoxIds $SelfAccount
    $paths = Get-MessageBoxPaths $sid
    $confirm = Join-Path (Split-Path -Parent ([System.IO.Path]::GetFullPath($script:Log))) $script:ConfirmName
    [void] (Remove-CheckedFile 'B.2e' $confirm ('<Ordner des Protokolls>\' + $script:ConfirmName))
    $tA = [DateTimeOffset]::UtcNow
    Add-Info 'B.2e' ('JETZT (Ansage ' + (Format-At $tA) + ' UTC): an derselben Mail den Stern entfernen und SOFORT wieder setzen (zwei Klicks direkt nacheinander, innerhalb weniger Sekunden; nichts dazwischen). Danach bestaetigen: Claude legt die Datei <Ordner des Protokolls>\' + $script:ConfirmName + ' an (New-Item). Frist ' + $WaitEditMinutes + ' Minuten.')
    $sawUnflagged = $false
    $tC = $null
    $deadline = (Get-Date).AddMinutes($WaitEditMinutes)
    while ((Get-Date) -lt $deadline) {
        $fl = Test-Flagged $sid
        if ($null -ne $fl -and -not $fl) { $sawUnflagged = $true }
        if (Test-Path -LiteralPath $confirm) { $tC = [DateTimeOffset]::UtcNow; break }
        Start-Sleep -Seconds 5
    }
    if ($null -eq $tC) {
        Add-Check 'B.2e' 'Handgriff bestaetigt (Datei neben dem Protokoll)' $false ('keine Bestaetigung bis ' + (Format-At ([DateTimeOffset]::UtcNow)) + '; Bedienfehler wahrscheinlich (Datei nicht angelegt)')
        Stop-Step 'keine Bestaetigung'
    }
    [void] (Remove-CheckedFile 'B.2e' $confirm ('<Ordner des Protokolls>\' + $script:ConfirmName))
    $between = Test-FullRunSince $SelfAccount $boxes $tA
    $partial = Test-BoxSyncedBetween $SelfAccount $paths $tA $tC
    $run2 = Wait-FullRun $SelfAccount $WaitRunMinutes
    $flNow = Test-Flagged $sid
    if ($null -ne $flNow -and -not $flNow) { $sawUnflagged = $true }
    $h2 = Get-SubjectHits $subject $day
    $ends = (@($script:RunEnds | ForEach-Object { Format-At $_ }) -join ', ')
    if (-not $ends) { $ends = '(keine)' }
    Add-Info 'B.2f' ('Ansage ' + (Format-At $tA) + ', Bestaetigung ' + (Format-At $tC) + ', Enden vollstaendiger Laeufe in Teil B (letzter Ordner): ' + $ends + '; vollstaendiger Lauf zwischen Ansage und Bestaetigung: ' + $between.Done + '; ein Ordner der Mail (ausser Posteingang) dazwischen gespiegelt (K1): ' + $partial.Hit + $(if ($partial.Ok) { '' } else { ' (Ordnerliste nicht lesbar)' }) + '; Mail ohne Stern gesehen: ' + $sawUnflagged)
    if ($between.Done -or $partial.Hit -or -not $partial.Ok -or $sawUnflagged) {
        Add-Skip 'B.2g' ('Klicks nicht im selben Lauf (vollstaendiger Lauf dazwischen: ' + $between.Done + ', Ordner der Mail dazwischen gespiegelt: ' + $partial.Hit + ', Ordnerliste lesbar: ' + $partial.Ok + ', Mail ohne Stern gesehen: ' + $sawUnflagged + '); Treffer jetzt ' + $h2.Count + '. Wiederholen mit -Steps B.2 (die Klicks direkt nacheinander, gleich nach der Zeile JETZT)')
    } else {
        Add-Check 'B.2g' 'nach einem vollstaendigen Lauf: weiter genau ein Treffer (ohne Rolle drafts und trash; mit 0.3.0-rc12 waeren es zwei), Stern gesetzt' ($run2.Ok -and $h2.Ok -and $h2.Count -eq 1 -and $flNow -eq $true) ('Treffer: ' + $h2.Count + ' (' + (Format-Ids $h2.Ids) + ', ' + $h2.Via + '), Stern: ' + $flNow + "`n" + $run2.Why)
    }
    Add-Info 'B.2h' ('JETZT: an der Mail ' + $sid + ' den Stern entfernen (Aufraeumen). Das Skript wartet bis zu 5 Minuten darauf und macht dann weiter.')
    $okU = Wait-Flag $sid $false 5
    Add-Info 'B.2h' ('Stern entfernt laut Spiegel: ' + $okU + $(if ($okU) { '' } else { ' (B.9 erinnert daran)' }))
}

# ---- B.3 Kopie im Papierkorb ueber ein IMAP-Mailprogramm (A15 Teil 0 (b), W2 aus D20)

function Invoke-B3 {
    Write-Log '--- B.3: Entwurf T; der Mensch loescht ihn in einem IMAP-Mailprogramm, das geloeschte Nachrichten in den Papierkorb verschiebt (Default Thunderbird); nach zwei vollstaendigen Laeufen abandoned mit copy_trashed'
    if (-not $AgentKeyFile) { Add-Skip 'B.3' 'ohne -AgentKeyFile'; return }
    $subject = Get-ProbeSubject 'B.3'
    $c = New-AgentDraft 'B.3a' 'Entwurf T ueber MCP angelegt (kind new, an die eigene Adresse)' @{ kind = 'new'; to = @($SelfAddress); subject = $subject; body_markdown = "Hallo,`n`ndas ist Abnahme D21 Teil B.3 (Entwurf im Mailprogramm loeschen). Nicht senden.`n`nViele Gruesse" }
    $id = $c.Id
    if (-not $id) { Stop-Step 'kein Entwurf T' }
    $script:B3Draft = $id
    $w = Wait-MirrorCopy $id $WaitPushMinutes
    Add-Check 'B.3b' ('Entwurf T (' + $id + '): Kopie abgelegt und im Spiegel des Entwuerfe-Ordners') $w.Ok $w.Why
    if (-not $w.Ok) { Stop-Step 'Kopie von T nicht abgelegt' }
    $msgId = $w.MsgId
    $uid = $w.Uid
    Add-Info 'B.3c' ('JETZT: im IMAP-Mailprogramm (Default Thunderbird; es muss geloeschte Nachrichten in den Papierkorb verschieben, abnahme_D21.md Abschnitt 5) im Ordner "Entwuerfe" des eigenen Kontos den Entwurf mit dem Betreff "' + $subject + '" markieren und loeschen (Entf). Nicht oeffnen, nicht senden, nicht aendern. Nicht im Webmail von Gmail (dort wird endgueltig geloescht). Das Skript wartet bis zu ' + $WaitEditMinutes + ' Minuten, bis die Kopie im Spiegel des Entwuerfe-Ordners fehlt.')
    $deadline = (Get-Date).AddMinutes($WaitEditMinutes)
    $lastRequest = Get-Date
    $gone = $false
    $d = $null
    while ((Get-Date) -lt $deadline) {
        Start-Sleep -Seconds 15
        $d = Get-DraftDetail $script:ExeFull $id
        if ($null -ne $d -and ((-not (Test-OpenStatus ([string] $d.status))) -or [string] $d.remote -eq 'missing' -or -not (Test-CopyInMirror $msgId $uid))) { $gone = $true; break }
        if (((Get-Date) - $lastRequest).TotalSeconds -ge 120) { Request-Sync $SelfAccount; $lastRequest = Get-Date }
    }
    Add-Check 'B.3d' 'die Kopie von T fehlt im Spiegel des Entwuerfe-Ordners (Handgriff erledigt)' $gone ((Format-DraftState $d) + $(if ($gone) { '' } else { "`nKopie noch da: Bedienfehler wahrscheinlich (anderen Entwurf geloescht, nur geoeffnet) oder kein Lauf in der Frist" }))
    if (-not $gone) { Stop-Step 'Kopie von T noch im Entwuerfe-Ordner' }
    $run1 = Wait-FullRun $SelfAccount $WaitRunMinutes
    $d1 = Get-DraftDetail $script:ExeFull $id
    $run2 = Wait-FullRun $SelfAccount $WaitRunMinutes
    $d = Get-DraftDetail $script:ExeFull $id
    Add-Info 'B.3e' ('zwei vollstaendige Laeufe nach dem Loeschen; nach dem ersten: ' + (Format-DraftState $d1)) ($run1.Why + "`n" + $run2.Why)
    if (-not ($run1.Ok -and $run2.Ok)) {
        Add-Check 'B.3f' 'zwei vollstaendige Laeufe nach dem Loeschen erkennbar' $false ($run1.Why + "`n" + $run2.Why)
        Stop-Step 'keine zwei vollstaendigen Laeufe'
    }
    $st = ''
    if ($null -ne $d) { $st = [string] $d.status }
    if ($st -eq 'abandoned' -and [string] $d.closed_reason -eq 'copy_trashed') {
        $au = Get-DraftAudit 'drafts.copy_gone_detected' $id
        $nT = @($au.Events | Where-Object { [string] $_.reason -eq 'copy_trashed' }).Count
        $noteOk = ([string] $d.closed_note).StartsWith('the copy in the Drafts folder was moved to the trash in the mail client')
        Add-Check 'B.3f' 'T ist abandoned mit closed_reason copy_trashed, closed_note "the copy in the Drafts folder was moved to the trash in the mail client ...", Audit drafts.copy_gone_detected mit Grund copy_trashed' ($noteOk -and $au.Ok -and $nT -gt 0) ((Format-DraftState $d) + "`nclosed_note mit dem Satz: " + $noteOk + ', Audit copy_trashed: ' + $nT)
        return
    }
    if ((Test-OpenStatus $st) -and [string] $d.remote -eq 'missing') {
        $s = Search-Hits (Get-SubjectQuery $subject) 'trash' 20 'B.3f'
        if (-not $s.Ok) {
            Add-Check 'B.3f' ('T offen mit remote missing; mail_search im Papierkorb lesbar (' + $s.Via + ')') $false $s.Why
            return
        }
        $want = Get-NormSubject $subject
        $inTrash = @($s.Hits | Where-Object { (Get-NormSubject $_.Subject) -eq $want }).Count
        if ($inTrash -eq 0) {
            Add-Warn 'B.3f' ('die Kopie kam nicht in den Papierkorb (T offen mit remote missing, mail_search ueber ' + $s.Via + ' findet keine Kopie mit dem Betreff im Papierkorb): das Mailprogramm loescht endgueltig oder Gmail legt per IMAP geloeschte Entwuerfe nicht in den Papierkorb; T schliesst nach [draft] copy_gone_after als copy_gone, B.9 verwirft ihn') (Format-DraftState $d)
        } else {
            Add-Check 'B.3f' 'T: Kopie liegt im Papierkorb, aber T ist nach zwei vollstaendigen Laeufen nicht copy_trashed' $false ((Format-DraftState $d) + "`nTreffer im Papierkorb mit dem Betreff: " + $inTrash + ' (' + $s.Via + ')')
        }
        return
    }
    Add-Check 'B.3f' 'T nach zwei vollstaendigen Laeufen: abandoned mit copy_trashed (oder offen mit remote missing)' $false ((Format-DraftState $d) + "`nBedienfehler wahrscheinlich bei taken_over (Entwurf im Mailprogramm geoeffnet und neu gespeichert) oder sent_by_human (gesendet statt geloescht)")
}

# ---- B.9 Aufraeumen (K-c: in finally, auch bei totem MCP)

function Invoke-B9 {
    Write-Log '--- B.9: Aufraeumen: offenen Probe-Entwurf T verwerfen (auch missing); temporaere Konfiguration aus B.1'
    if ($script:TempCfg) {
        if (Remove-TempConfig 'B.9' $script:TempCfg 'B1') { $script:TempCfg = '' }
    }
    $lines = @()
    $open = @()
    $ids = @($script:ProbeDrafts | Select-Object -Unique)
    foreach ($x in $ids) {
        try {
            $dd = Get-DraftDetail $script:ExeFull $x
            if ($null -eq $dd) { $lines += ('draft ' + $x + ': draft show nicht lesbar'); $open += $x; continue }
            $st = [string] $dd.status
            $rm = [string] $dd.remote
            if (-not (Test-OpenStatus $st)) { $lines += ('draft ' + $x + ': schon ' + $st + ' (remote ' + $rm + $(if ($dd.closed_reason) { ', closed_reason ' + [string] $dd.closed_reason } else { '' }) + ')'); continue }
            $r = $null
            $viaNote = ''
            $mcpUsable = ($AgentKeyFile -and $null -ne $script:Mcp -and -not $script:McpDead -and $script:AgentTrash)
            if ($mcpUsable) {
                try { $r = Invoke-DraftClose 'discard' $x '' 'B.9' } catch { $r = $null; $viaNote = ' (MCP brach ab)' }
            }
            if ($null -eq $r -or -not $r.Ok) {
                $first = ''
                if ($null -ne $r) { $first = ' (MCP: ' + $r.Reason + ')' }
                $r = Invoke-DraftClose 'discard' $x '' 'B.9' -Human
                $viaNote += $first
            }
            $d2 = Get-DraftDetail $script:ExeFull $x
            $st2 = '?'
            if ($null -ne $d2) { $st2 = [string] $d2.status }
            $lines += ('draft ' + $x + ': vorher ' + $st + ', remote ' + $rm + ' -> drafts.discard ueber ' + $r.Via + $viaNote + ': ' + $(if ($r.Ok) { 'ok, copies ' + $r.Copies + ', action_id ' + $r.ActionId } else { 'abgelehnt (' + $r.Reason + ')' }) + ', jetzt ' + $st2)
            if (Test-OpenStatus $st2) { $open += $x }
        } catch {
            $lines += ('draft ' + $x + ': Fehler beim Aufraeumen: ' + $_.Exception.Message)
            $open += $x
        }
    }
    Add-Info 'B.9' ('Probe-Entwuerfe dieser Abnahme (T ' + $(if ($script:B3Draft) { $script:B3Draft } else { '-' }) + '): ' + $ids.Count + $(if ($script:McpDead) { ' (MCP tot: ' + $script:McpDead + '; verworfen als Mensch an der CLI)' } elseif (-not $script:AgentTrash) { ' ([delete] agent_may erlaubt dem Agenten keinen Papierkorb: verworfen als Mensch an der CLI)' } else { '' })) ($(if ($lines.Count -gt 0) { $lines -join "`n" } else { '(keine)' }))
    if ($open.Count -gt 0) {
        Add-Info 'B.9b' ('noch offene Probe-Entwuerfe: ' + (Format-Ids $open) + '. Aufraeumen nach abnahme_D21.md Abschnitt 7.')
    }
    if ($script:StarMsg) {
        $fl = $null
        try { $fl = Test-Flagged $script:StarMsg } catch { $fl = $null }
        if ($fl -eq $true) { Add-Info 'B.9d' ('die Mail aus B.2 (' + $script:StarMsg + ') traegt laut Spiegel noch einen Stern: im Webmail entfernen') }
    }
}

# K11 (D20): Startzeit des Tauschs, so gut sie sich bestimmen laesst: die
# spaeteste von Aenderungs- und Erstellungszeit der Programmdatei und dem
# Beginn des letzten Laufs von Teil A (Kopfzeile in D21_windows.txt neben
# dem Programm). Copy-Item behaelt die Aenderungszeit der Quelle, deshalb
# zaehlt der Beginn von Teil A mit.
function Get-SwapReference {
    $ref = $null
    try {
        $fi = Get-Item -LiteralPath $script:ExeFull -ErrorAction Stop
        foreach ($t in @($fi.LastWriteTime, $fi.CreationTime)) { if ($null -eq $ref -or $t -gt $ref) { $ref = $t } }
    } catch { }
    $la = Join-Path $script:ExeDir 'D21_windows.txt'
    try {
        if (Test-Path -LiteralPath $la) {
            foreach ($l in [System.IO.File]::ReadAllLines($la)) {
                $m = [regex]::Match($l, '^=== Abnahme D21 \(Teil A, Umstellung\), ([0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}) ===')
                if ($m.Success) {
                    $t = [DateTime]::ParseExact($m.Groups[1].Value, 'yyyy-MM-dd HH:mm:ss', [System.Globalization.CultureInfo]::InvariantCulture)
                    if ($null -eq $ref -or $t -gt $ref) { $ref = $t }
                }
            }
        }
    } catch { }
    return $ref
}

function Invoke-TeilB {
    Write-Log '--- Teil B: Proben im eigenen Konto (Entwuerfe nur an die eigene Adresse; in D21 sendet niemand etwas)'
    $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
    Add-Check 'BV.1' ('Programm meldet ' + $ExpectVersion) ($v.Exit -eq 0 -and $v.Out -match [regex]::Escape($ExpectVersion)) $v.Text
    $al = Invoke-Pk $script:ExeFull @('accounts', 'list', '--json')
    $aj = Get-Json $al.Out
    $known = @()
    if ($null -ne $aj -and $null -ne $aj.accounts) {
        $known = @(Get-Arr $aj.accounts | ForEach-Object { [string] $_.name })
        Register-AccountNames $known
        foreach ($a in (Get-Arr $aj.accounts)) {
            if (-not $SelfAddress -and [string] $a.name -eq $SelfAccount) { $script:SelfAddressFound = [string] $a.email }
        }
    }
    if (-not $SelfAddress -and $script:SelfAddressFound) { $script:SelfAddress = $script:SelfAddressFound }

    Add-Check 'BV.2' '-SelfAccount ist ein konfiguriertes Konto, eigene Adresse bekannt' ($SelfAccount -and ($known -contains $SelfAccount) -and [bool] $script:SelfAddress) ('Konten: ' + $known.Count + ', Konto gefunden: ' + ($known -contains $SelfAccount) + ', Adresse bekannt: ' + [bool] $script:SelfAddress)
    $mb = Get-MailboxList $script:ExeFull $SelfAccount
    $roles = @()
    if ($mb.Ok) { $roles = @($mb.Boxes | ForEach-Object { [string] $_.role }) }
    Add-Check 'BV.3' 'mailbox list -a <Konto> --json: Ordner mit Rolle drafts, trash, inbox und sent vorhanden' ($mb.Ok -and $roles -contains 'drafts' -and $roles -contains 'trash' -and $roles -contains 'inbox' -and $roles -contains 'sent') ('lesbar: ' + $mb.Ok + ', Ordner: ' + @($mb.Boxes).Count + ', sent: ' + ($roles -contains 'sent'))
    if ($AgentKeyFile) {
        $mcpOk = (Test-Path -LiteralPath $AgentKeyFile) -and (Start-Mcp $AgentKeyFile)
        Add-Check 'BV.4' 'Agentenschluessel: Datei vorhanden, MCP-Sitzung angemeldet (Schluessel nie im Protokoll)' $mcpOk ([string] $script:McpDead)
    } else {
        Add-Info 'BV.4' 'ohne -AgentKeyFile: B.3 entfaellt (SKIP); B.2 sucht als Mensch an der CLI; B.1 braucht keinen Schluessel'
    }
    $w = @(Get-OwnWatch)
    $selfWatch = @($w | Where-Object { @($_.Accounts) -contains '*' -or @($_.Accounts) -icontains $SelfAccount }).Count
    Add-Check 'BV.5' 'sync --watch genau mit -Exe laeuft fuer -SelfAccount (legt ab, prueft die Entwuerfe)' ($selfWatch -gt 0) ('sync --watch: ' + $w.Count + ', davon fuer das Konto: ' + $selfWatch)
    $pcv = Get-PreviousCopiesValue
    Add-Check 'BV.6' '[draft] previous_copies ist nicht keep (fruehere Kopien gehen in den Papierkorb)' ($pcv -ne 'keep') ('Wert: ' + $(if ($pcv) { $pcv } else { 'nicht gesetzt (Standard trash)' }))
    if ($AgentKeyFile -and $null -ne $script:Mcp -and -not $script:McpDead) {
        $p = Invoke-McpTool 'mail_get_policy' @{}
        Test-McpAlive 'BV.8'
        if ($null -ne $p -and -not $p.code -and $null -ne $p.limits) { $script:DeleteAgentMay = [string] $p.limits.delete_agent_may }
        $script:AgentTrash = ($script:DeleteAgentMay -eq 'trash_only')
        Add-Info 'BV.8' ('mail_get_policy: [delete] agent_may = ' + $script:DeleteAgentMay + $(if ($script:AgentTrash) { ' (der Agent darf Entwurfskopien in den Papierkorb legen)' } else { ' (kein Papierkorb fuer den Agenten: B.9 verwirft als Mensch an der CLI)' }))
    }
    $sel = Get-AccountTasks $SelfAccount
    $n = @($sel.Names).Count
    Add-Check 'BV.9' ('-Tasks nennt die Aufgabe, die -SelfAccount synct (' + $n + $(if ($sel.All) { ', mit sync --watch --all' } else { '' }) + '; Teil B haelt keine Aufgabe an)') ($n -gt 0) ('Aufgaben in -Tasks: ' + $Tasks.Count + $(if ($n -gt 0) { ', fuer das Konto: ' + ((@($sel.Names | ForEach-Object { Get-TaskLabel $_ })) -join ', ') } else { "`nBedienfehler wahrscheinlich: -Tasks fehlt oder nennt die Aufgabe des Kontos nicht" }))
    $unknownSteps = @($Steps | Where-Object { @('B.1', 'B.2', 'B.3') -notcontains $_ })
    if ($unknownSteps.Count -gt 0) { Add-Warn 'BV.10' ('unbekannte Schritte in -Steps (ignoriert): ' + ($unknownSteps -join ', ')) }
    # K11 (D20): laeuft ein stdio-MCP (mcp ohne --http), der vor dem Tausch
    # gestartet ist? Dann hat die Claude-App noch das alte Programm. Die
    # eigene MCP-Sitzung des Skripts (BV.4) ist juenger. sync --watch zaehlt
    # nicht (startet in Neustart-Schleifen neu).
    $ref = Get-SwapReference
    $old = @()
    $nStdio = 0
    $err = ''
    try {
        foreach ($p in @(Get-PkProcesses | Where-Object { Test-StdioMcp $_ })) {
            $nStdio++
            $ct = $p.CreationDate
            if ($null -ne $ref -and $null -ne $ct -and $ct -lt $ref) { $old += [string] $p.ProcessId }
        }
    } catch { $err = $_.Exception.Message }
    if ($err) {
        Add-Warn 'BV.11' ('Prozessliste nicht lesbar; ob die Claude-App nach dem Tausch neu gestartet wurde, ist nicht geprueft: ' + $err)
    } elseif ($null -eq $ref) {
        Add-Warn 'BV.11' 'Zeitpunkt des Tauschs nicht bestimmbar (Programmdatei und D21_windows.txt nicht lesbar); ob die Claude-App neu gestartet wurde, ist nicht geprueft'
    } elseif ($old.Count -gt 0) {
        Add-Warn 'BV.11' ('ein stdio-MCP (mcp ohne --http) laeuft seit vor dem Tausch (PID ' + ($old -join ', ') + '): die Claude-App wurde nach Teil A nicht neu gestartet und benutzt noch das alte Programm; Claude-App beenden und neu oeffnen (abnahme_D21.md Abschnitt 3)')
    } else {
        Add-Info 'BV.11' ('stdio-MCP-Prozesse: ' + $nStdio + ', davon vor dem Tausch gestartet: 0 (Vergleich mit ' + $ref.ToString('yyyy-MM-dd HH:mm:ss', [System.Globalization.CultureInfo]::InvariantCulture) + ' Ortszeit)')
    }
    if ($script:NFail -gt 0) { Stop-D21 'Voraussetzungen fehlen' }
    Set-AuditMark $script:ExeFull 'BV.7' ([DateTimeOffset]::Now)
    try {
        Invoke-Step 'B.1' { Invoke-B1 }
        Invoke-Step 'B.2' { Invoke-B2 }
        Invoke-Step 'B.3' { Invoke-B3 }
        $script:StepsDone = $true
    } finally {
        try { Invoke-B9 } catch { Add-Check 'B.9' ('Aufraeumen: ' + $_.Exception.Message) $false }
    }
    $script:CompleteB = $script:StepsDone
}

# ---------------------------------------------------------------- Rueckweg

# betrieb.md 1.7g: kein Schema-Upgrade (Schema 22), keine neue Herkunft
# einer Aktion; [output] muss vorher aus der Konfiguration (rc12 startet
# sonst nicht); die Pruefung aus 1.7c (draft_update/draft_discard) bleibt.
function Invoke-Rueckweg {
    Write-Log '--- Rueckweg: altes Programm zurueck (keine Migration in A15; [output] muss vorher aus der Konfiguration)'
    Add-Check 'R.0' 'aufgehobenes altes Programm vorhanden (postkauz-rc12.exe)' (Test-Path $OldCopy) '<Ordner des Programms>\postkauz-rc12.exe'
    if (-not (Test-Path $OldCopy)) { Stop-D21 'postkauz-rc12.exe fehlt; nichts geaendert' }
    $present = Test-Path $script:ExeFull
    $checkProg = ''
    if ($present) {
        $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
        Add-Check 'R.0b' ('laufendes Programm meldet ' + $ExpectVersion) ($v.Out -match [regex]::Escape($ExpectVersion)) $v.Text
        $checkProg = $script:ExeFull
    } else {
        Add-Info 'R.0b' '<Programm> fehlt (harter Abbruch?); das alte Programm kommt an seine Stelle'
        if ($NewExe -and (Test-Path $NewExe)) {
            $nf = [System.IO.Path]::GetFullPath($NewExe)
            if ((Get-ProgramVersion $nf) -eq $ExpectVersion) { $checkProg = $nf }
        }
    }
    $o = Invoke-Pk $OldCopy @('version') -NoDirs
    Add-Check 'R.0c' ('postkauz-rc12.exe meldet ' + $OldVersion) ($o.Out -match [regex]::Escape($OldVersion)) $o.Text
    Add-Check 'R.0d' '-Tasks und -Accounts angegeben (Pflicht)' ($Tasks.Count -gt 0 -and $Accounts.Count -gt 0) ('Aufgaben: ' + $Tasks.Count + ', Konten: ' + $Accounts.Count)
    $missingTasks = @($Tasks | Where-Object { $null -eq (Get-ScheduledTask -TaskName $_ -ErrorAction SilentlyContinue) })
    Add-Check 'R.0e' 'jede Aufgabe aus -Tasks vorhanden' ($missingTasks.Count -eq 0) ('Aufgaben: ' + $Tasks.Count + ', nicht gefunden: ' + $missingTasks.Count)
    Test-NoBackupTasks 'R.0f'
    # S3: eine Aufgabe ausserhalb von -Tasks, die postkauz startet und
    # laeuft, haelt das Skript nicht an: vorher abbrechen.
    [void] (Test-NoOutsideRunning 'R.0o' 'vor dem Rueckweg')
    Add-Info 'R.0g' ('[extract] in der Konfiguration: ' + (Test-ExtractInConfig) + ' (bleibt: 0.3.0-rc12 kennt es; D21 aendert die Konfiguration nicht)')
    $tz = Get-TimeZoneKey
    # betrieb.md 1.7g Punkt 1: rc12 startet mit [output] nicht.
    if ($tz.Present) {
        Add-Check 'R.0p' ('[output] time_zone in der Konfiguration: gesetzt (' + $tz.Value + '); 0.3.0-rc12 startet damit nicht: vorher den Abschnitt [output] aus config.toml nehmen (abnahme_D21.md, Nach der Abnahme, Rueckgaengig) und den Rueckweg neu starten') $false
    } else {
        Add-Info 'R.0p' '[output] time_zone in der Konfiguration: nicht gesetzt (nichts zu entfernen; unter rc12 stehen die Zeiten in UTC)'
    }
    # K3: vor dem ersten aendernden Schritt accounts list mit dem ALTEN
    # Programm gegen -Accounts (prueft zugleich -DataDir und -Config fuer
    # rc12).
    $al = Invoke-Pk $OldCopy @('accounts', 'list', '--json')
    $aj = Get-Json $al.Out
    $known = @()
    if ($null -ne $aj -and $null -ne $aj.accounts) { $known = @(Get-Arr $aj.accounts | ForEach-Object { [string] $_.name }) }
    Register-AccountNames $known
    $unknown = @($Accounts | Where-Object { $known -notcontains $_ })
    $notGiven = @($known | Where-Object { $Accounts -notcontains $_ })
    Add-Check 'R.0h' 'accounts list mit dem alten Programm (mit -DataDir und -Config) entspricht genau -Accounts' ($al.Exit -eq 0 -and $Accounts.Count -gt 0 -and $unknown.Count -eq 0 -and $notGiven.Count -eq 0) ('exit ' + $al.Exit + ', angegeben: ' + $Accounts.Count + ', konfiguriert: ' + $known.Count + ', nicht konfiguriert: ' + $unknown.Count + ', konfiguriert, aber nicht angegeben: ' + $notGiven.Count)
    Add-Check 'R.0i' 'neues Programm fuer die Pruefung der Aktionen da (postkauz.exe meldet rc13, sonst -NewExe)' ([bool] $checkProg) $(if ($checkProg) { 'ja' } else { 'nein' })
    # betrieb.md 1.7g: vorher nennen, was rc12 anders sieht.
    if ($checkProg) {
        $dj = Get-DoctorJson $checkProg
        if ($null -ne $dj.J) {
            $a = Get-A13Counts $dj.J
            Add-Info 'R.0j' ('gehaltene Entwuerfe: ' + $a.Held + ' (rc12 kennt das Halten und den Vermerk draft_hold_ended; nichts zu beachten)') $a.Line
            $dg = Get-DupGroups $dj.J
            Add-Info 'R.0n' ('duplicate_groups vor dem Rueckweg: ' + $dg.Sum + ' (rc12 legt bei einer aus einem PostKauz-Entwurf gesendeten Mail nach "Stern weg und neu" wieder eine zweite Zeile an, betrieb.md 1.7g Punkt 3)') $dg.Line
        } else {
            Add-Warn 'R.0j' ('doctor --json mit dem neuen Programm nicht lesbar (exit ' + $dj.Exit + '); gehaltene Entwuerfe und duplicate_groups nicht gezaehlt')
        }
        $au = Get-AuditPaged $checkProg 'drafts.copy_gone_detected' '36500d'
        if ($au.Exit -eq 0) {
            $ct = @()
            foreach ($ev in $au.Events) {
                if ([string] $ev.reason -ne 'copy_trashed') { continue }
                foreach ($tg in (Get-Arr $ev.targets)) {
                    $mm = [regex]::Match([string] $tg, '^draft:([0-9]+)$')
                    if ($mm.Success -and $ct -notcontains $mm.Groups[1].Value) { $ct += $mm.Groups[1].Value }
                }
            }
            Add-Info 'R.0l' ('mit copy_trashed geschlossene Entwuerfe laut Audit: ' + $ct.Count + ' (' + (Format-Ids $ct) + '; sie bleiben. Unter rc12 sperrt nur ein Ziel einer Aktion trash mit Ergebnis ok copy_trashed; ein abgebrochener messages.trash kann einen Entwurf wieder mittelbar schliessen, betrieb.md 1.7g Punkt 2)')
        } else {
            Add-Warn 'R.0l' ('Audit drafts.copy_gone_detected mit dem neuen Programm nicht lesbar (exit ' + $au.Exit + ')')
        }
    }
    $ct2 = Get-CommandTimeout
    Add-Info 'R.0k' ('[imap] command_timeout in der Konfiguration: ' + $(if ($ct2.Present) { $ct2.Value } else { 'nicht gesetzt' }) + ' (nur zur Information; rc12 und rc13 behandeln den Schluessel gleich)')
    if ($script:NFail -gt 0) { Stop-D21 'Rueckweg nicht moeglich; nichts geaendert' }
    # K-d: laufende Sicherung abwarten, bevor Aufgaben angehalten werden.
    if (-not (Wait-NoBackup 'R.0m')) { Stop-D21 'eine Sicherung (postkauz backup) laeuft noch; nichts geaendert' }
    foreach ($tn in $Tasks) { $script:WasEnabled[$tn] = $true }
    $script:Changed = $true
    Stop-Tasks 'R.1'
    if ($script:NFail -gt 0) {
        # W3: nichts getauscht; laeuft rc13 noch an seinem Platz, Aufgaben
        # wieder an (wie Teil A 1.1).
        if ($present) { $script:RestartNew = $true }
        Stop-D21 'es laeuft noch ein postkauz oder ein Hilfsskript (oder eine Aufgabe ausserhalb von -Tasks); nichts getauscht'
    }
    # betrieb.md 1.7c/1.7f: nach dem Anhalten und vor dem Tausch mit dem
    # NEUEN Programm (vollstaendiger sync je Konto, hoechstens drei
    # Durchgaenge).
    if (-not (Clear-DraftActions $checkProg 'R.2')) {
        if ($present) { $script:RestartNew = $true }
        else { $script:KeepTasksOff = $true }
        Stop-D21 'Aktion der Herkunft draft_update/draft_discard bleibt offen; Rueckweg abgebrochen, nichts getauscht (Aufgaben laufen mit dem neuen Programm weiter, betrieb.md 1.7c)'
    }
    $newCopy = Get-NewCopyName
    $err = ''
    $renamed = $false
    try {
        if ($present) {
            Rename-Item -LiteralPath $script:ExeFull -NewName (Split-Path -Leaf $newCopy) -ErrorAction Stop
            $renamed = $true
        }
        Copy-Item -LiteralPath $OldCopy -Destination $script:ExeFull -Force -ErrorAction Stop
    } catch {
        $err = $_.Exception.Message
    }
    Add-Check 'R.3' ('neues Programm als ' + (Split-Path -Leaf $newCopy) + ' beiseite (falls vorhanden), altes an seine Stelle kopiert') (-not $err -and (Test-Path $script:ExeFull) -and (-not $present -or (Test-Path $newCopy))) ('Fehler: ' + $err)
    if ($err) {
        $back = ''
        if ($renamed) {
            try {
                if (Test-Path $script:ExeFull) { Rename-Item -LiteralPath $script:ExeFull -NewName (Split-Path -Leaf (Get-FreeName 'postkauz-teilkopie')) -ErrorAction Stop }
                Rename-Item -LiteralPath $newCopy -NewName (Split-Path -Leaf $script:ExeFull) -ErrorAction Stop
            } catch { $back = $_.Exception.Message }
        }
        Add-Check 'R.3d' 'Zustand vor dem Tausch wiederhergestellt' (-not $back) ('Fehler: ' + $back)
        $script:KeepTasksOff = $true
        Stop-D21 'Rueckweg gescheitert; Aufgaben bleiben AUS (von Hand nach abnahme_D21.md Abschnitt 6 weiter)'
    }
    if ($KeepStdioMcp) {
        Add-Info 'R.3c' 'Der stdio-MCP der Claude-App laeuft bis zum naechsten Neustart der App mit dem bisherigen Programm.'
    }
    $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
    $d = Get-Doctor $script:ExeFull
    Add-Check 'R.4' ('altes Programm laeuft mit der Datenbank: ' + $OldVersion + ', database ok, Schema 22') ($v.Out -match [regex]::Escape($OldVersion) -and $d.Database -eq 'ok' -and $d.Schema -eq 22) ($v.Text + "`ndatabase " + $d.Database + ', schema ' + $d.Schema)
    if ($script:NFail -gt 0) {
        $script:KeepTasksOff = $true
        Stop-D21 'R.4 nicht in Ordnung; kein sync, Aufgaben bleiben AUS (von Hand nach abnahme_D21.md Abschnitt 6 weiter)'
    }
    [void] (Invoke-SyncRun $script:ExeFull 'R.5' ('Rueckweg mit ' + $OldVersion))
    if ($script:NFail -gt 0) {
        $script:KeepTasksOff = $true
        Stop-D21 'R.5 nicht in Ordnung; Aufgaben bleiben AUS (von Hand nach abnahme_D21.md Abschnitt 6 weiter)'
    }
    Add-Info 'R.6' 'Fall (betrieb.md 1.7g): ohne Migration (Schema 22), keine neue Herkunft einer Aktion; [output] war vorher aus config.toml zu nehmen (R.0p). Unter rc12 stehen die Zeiten wieder in UTC mit Z; eine aus einem PostKauz-Entwurf gesendete Mail bekommt nach "Stern weg und neu" wieder eine zweite Zeile; copy_trashed ist schwaecher gesperrt (nur Ziel einer Aktion trash mit Ergebnis ok). [imap] command_timeout nur zur Information (R.0k).'
    $okStart = Start-Tasks 'R.7' $OldVersion
    $script:Restarted = $true
    if (-not $okStart) { Write-TasksOff 'R.7: Aufgaben mit dem alten Programm nicht sauber wieder an (die Zeilen R.7 nennen, welche)' }
}

# ---------------------------------------------------------------- Start

# K3: -Exe, -DataDir und -Config haben keinen Standard; ohne sie (oder wenn
# sie fehlen) laeuft nichts.
$missing = @()
if (-not $Exe) { $missing += '-Exe' }
if (-not $DataDir) { $missing += '-DataDir' }
if (-not $Config) { $missing += '-Config' }
if ($missing.Count -gt 0) {
    Write-Host ('Abnahme D21: ' + ($missing -join ', ') + ' fehlt (Pflicht, kein Standard; Beispiele: Get-Help ' + $MyInvocation.MyCommand.Path + ' -Examples). Nichts geaendert.')
    exit 2
}
$script:ExeFull = [System.IO.Path]::GetFullPath($Exe)
$dir = Split-Path -Parent $script:ExeFull
$script:ExeDir = $dir
$script:SelfAddressFound = ''
if (-not $LogFile) {
    if ($TeilB) { $LogFile = Join-Path $dir 'D21_teilB.txt' } else { $LogFile = Join-Path $dir 'D21_windows.txt' }
}
if (Test-Path -LiteralPath $LogFile) {
    $aside = [System.IO.Path]::Combine((Split-Path -Parent $LogFile), [System.IO.Path]::GetFileNameWithoutExtension($LogFile) + '-' +
        (Get-Date -Format 'yyyyMMddHHmmss') + [System.IO.Path]::GetExtension($LogFile))
    try { Rename-Item -LiteralPath $LogFile -NewName (Split-Path -Leaf $aside) -ErrorAction Stop } catch {
        Write-Host ('Protokoll laesst sich nicht beiseitelegen: ' + $_.Exception.Message)
        exit 1
    }
}
# A12: PATH der geplanten Aufgaben fuer alle Aufrufe.
Set-TaskPath
# S4: bekannte Pfade mit ihren Platzhaltern, bevor die erste Zeile im
# Protokoll steht (die Ordner nach den Dateien darin; gleiche Pfade
# behalten den ersten Platzhalter).
Register-Path $script:ExeFull '<Programm>'
Register-Path $dir '<Ordner des Programms>'
Register-Path $DataDir '<Datenordner>'
Register-Path $Config '<Konfiguration>'
if ($NewExe) {
    Register-Path $NewExe '<neues Programm>'
    try { Register-Path (Split-Path -Parent ([System.IO.Path]::GetFullPath($NewExe))) '<Ablage>' } catch { }
}
Register-Path $BackupTo '<Sicherungsordner>'
Register-Path $AgentKeyFile '<Datei mit dem Agentenschluessel>'
Register-Path $LogFile '<Protokoll>'
try { Register-Path (Split-Path -Parent ([System.IO.Path]::GetFullPath($LogFile))) '<Ordner des Protokolls>' } catch { }
# K5: Namen vor der ersten Protokollzeile bekannt machen.
Register-TaskNames
Register-AccountNames (@($Accounts) + @($SelfAccount))
# W2: alle Konten aus accounts list maskieren, bevor die erste Zeile im
# Protokoll steht (in jedem Modus). N1: nur, wenn -Exe eine Datei, -DataDir
# ein Ordner und -Config eine Datei ist (Bedingungen von 0.0a vorgezogen);
# sonst gelten die angegebenen Namen.
$okDirs = ((Test-Path -LiteralPath $script:ExeFull -PathType Leaf) -or $Rueckweg) -and (Test-Path -LiteralPath $DataDir -PathType Container) -and (Test-Path -LiteralPath $Config -PathType Leaf)
if ((Test-Path -LiteralPath $script:ExeFull -PathType Leaf) -and (Test-Path -LiteralPath $DataDir -PathType Container) -and (Test-Path -LiteralPath $Config -PathType Leaf)) {
    try {
        $pre = Get-Json (Invoke-Pk $script:ExeFull @('accounts', 'list', '--json')).Out
        if ($null -ne $pre -and $null -ne $pre.accounts) { Register-AccountNames @(Get-Arr $pre.accounts | ForEach-Object { [string] $_.name }) }
    } catch { }
}
$script:Log = $LogFile
$OldCopy = Join-Path $dir 'postkauz-rc12.exe'
$script:Swapped = $false
$script:Restarted = $false
$mode = 'Teil A, Umstellung'
if ($Rueckweg) { $mode = 'Rueckweg' }
if ($TeilB) { $mode = 'Teil B' }
Write-Log ('=== Abnahme D21 (' + $mode + '), ' + (Get-Date -Format 'yyyy-MM-dd HH:mm:ss') + ' ===')
Write-Log 'Programm: <Programm>; Daten: <Datenordner>; Konfiguration: <Konfiguration> (S4: Pfade stehen im Protokoll nur als Platzhalter, abnahme_D21.md Abschnitt 1)'
$elevated = $false
try { $elevated = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator) } catch { }
Add-Info '0.0' ('PowerShell mit Administratorrechten: ' + $elevated + ' (Anleitung Abschnitt 3: so wie die Aufgaben angelegt sind)')
Add-Check '0.0a' '-Exe, -DataDir und -Config angegeben und vorhanden (K3: kein Standardwert)' $okDirs ('-Exe vorhanden: ' + (Test-Path -LiteralPath $script:ExeFull -PathType Leaf) + ', -DataDir ist ein Ordner: ' + (Test-Path -LiteralPath $DataDir -PathType Container) + ', -Config ist eine Datei: ' + (Test-Path -LiteralPath $Config -PathType Leaf))

$guard = $false
try {
    if (-not $okDirs) { Stop-D21 'Pfade fehlen; nichts geaendert' }
    if ($TeilB) { Invoke-TeilB } elseif ($Rueckweg) { Invoke-Rueckweg } else { Invoke-Umstellung }
} catch {
    $msg = [string] $_.Exception.Message
    if ($msg.StartsWith('D21-ABBRUCH: ')) {
        Write-Log ('Abbruch: ' + $msg.Substring(13))
    } else {
        Add-Check 'X' ('unerwarteter Fehler im Skript: ' + $msg) $false
    }
} finally {
    $guard = Set-CtrlCGuard $true
    if ($guard -and -not $TeilB) { Add-Info 'E.4' 'Strg+C bis zum Ende des Abschlusses abgeschaltet' }
    try { Stop-Mcp } catch { }
    $umst = (-not $Rueckweg -and -not $TeilB)
    if ($umst -and -not $script:Complete) {
        Add-Check 'E.2' 'Teil 3 lief nicht vollstaendig: Abnahme nicht bestanden' $false
    }
    if ($TeilB -and -not $script:CompleteB) {
        Add-Check 'E.2' 'Teil B lief nicht vollstaendig: Teil B nicht bestanden' $false
    }
    $restoreFailed = $false
    if ($umst -and $script:Swapped -and $script:NFail -gt 0) {
        try {
            # E.0d (K-b): offene Aktionen draft_update/draft_discard mit rc13
            # ausfuehren (je Konto ein vollstaendiger sync mit
            # Versanderkennung, hoechstens drei Durchgaenge), bevor rc12
            # zurueckkommt (Pruefung aus betrieb.md 1.7c, 1.7e).
            $clear = $true
            if ($script:RanNew -and (Test-Path $script:ExeFull)) { $clear = Clear-DraftActions $script:ExeFull 'E.0d' }
            if (-not $clear) {
                Add-Check 'E.0' 'altes Programm NICHT zurueckgelegt: eine Aktion der Herkunft draft_update/draft_discard bleibt offen; Aufgaben bleiben aus (abnahme_D21.md Abschnitt 8)' $false
                $restoreFailed = $true
            } elseif (-not (Restore-Program $OldCopy 'E.0')) {
                $restoreFailed = $true
            } else {
                $d = Get-Doctor $script:ExeFull
                $okDb = ($d.Database -eq 'ok' -and $d.Schema -eq 22)
                Add-Check 'E.0c' ('altes Programm laeuft mit der Datenbank: database ok, Schema 22') $okDb ('database ' + $d.Database + ', schema ' + $d.Schema)
                if (-not $okDb) { $restoreFailed = $true }
            }
        } catch {
            Add-Check 'E.0' ('altes Programm zurueck: ' + $_.Exception.Message) $false
            $restoreFailed = $true
        }
    }
    if ($Rueckweg -and $script:RestartNew -and $script:WasEnabled.Count -gt 0) {
        # betrieb.md 1.7c: Rueckweg vor dem Tausch abgebrochen; das neue
        # Programm liegt unveraendert an seinem Platz und laeuft weiter.
        $okNew = $false
        try { $okNew = Start-Tasks 'E.1' $ExpectVersion } catch { Add-Check 'E.1' ('Aufgaben wieder einschalten: ' + $_.Exception.Message) $false }
        $script:Restarted = $true
        if (-not $okNew) { Write-TasksOff 'Rueckweg vor dem Tausch abgebrochen, und die Aufgaben liessen sich mit dem neuen Programm nicht sauber wieder einschalten (E.1)' -Default $(if ($script:K5Left) { $script:K5Default } else { '' }) }
    }
    if ($Rueckweg -and ($script:NFail -gt 0 -or -not $script:Restarted)) { $script:KeepTasksOff = $true }
    if ($script:WasEnabled.Count -gt 0 -and -not $script:Restarted) {
        if ($restoreFailed -or $script:KeepTasksOff) {
            Add-Check 'E.1' 'Aufgaben NICHT wieder eingeschaltet: FAIL vor dem Wiedereinschalten oder das richtige Programm liegt nicht sicher an seinem Platz (von Hand nach abnahme_D21.md Abschnitt 6)' $false
            Write-TasksOff $(if ($restoreFailed) { 'das alte Programm liess sich nicht zuruecklegen oder eine Aktion draft_update/draft_discard bleibt offen' } else { 'FAIL vor dem Wiedereinschalten (rc12 bleibt im Ziel oder der Rueckweg scheiterte)' })
        } elseif ($umst -and $script:Complete -and $script:NFail -eq 0) {
            Write-Log '--- Teil 4: Dauerbetrieb wieder an'
            $started = $false
            try {
                $started = Start-Tasks '4.1' $ExpectVersion
                $script:Started41 = $started
            } catch {
                Add-Check '4.1' ('Aufgaben wieder einschalten: ' + $_.Exception.Message) $false
            }
            if (-not $started) {
                # N5: jeder Abbruch nach 4.1 schreibt die Zeile AUFGABEN AUS.
                $why41 = ''
                try {
                    $before = $script:NFail
                    Stop-Tasks 'E.0a'
                    if ($script:NFail -gt $before) {
                        Add-Check 'E.0b' 'Aufgaben nach 4.1 nicht sauber angehalten: altes Programm NICHT zurueckgelegt, Aufgaben bleiben aus (von Hand nach abnahme_D21.md Abschnitt 6)' $false
                        $why41 = '4.1 scheiterte und die Aufgaben liessen sich danach nicht sauber anhalten (E.0b)'
                    } elseif (-not (Clear-DraftActions $script:ExeFull 'E.0d')) {
                        Add-Check 'E.1' 'Aktion der Herkunft draft_update/draft_discard bleibt offen: altes Programm NICHT zurueckgelegt, Aufgaben bleiben aus' $false
                        $why41 = '4.1 scheiterte und eine Aktion draft_update/draft_discard bleibt offen (Pruefung aus betrieb.md 1.7c)'
                    } elseif (Restore-Program $OldCopy 'E.0') {
                        if (-not (Start-Tasks 'E.1' $OldVersion)) { $why41 = '4.1 scheiterte; das alte Programm liegt wieder an seinem Platz, aber das Einschalten der Aufgaben damit (E.1) scheiterte' }
                    } else {
                        Add-Check 'E.1' 'Aufgaben angehalten, altes Programm liess sich nicht zuruecklegen (von Hand nach abnahme_D21.md Abschnitt 6)' $false
                        $why41 = '4.1 scheiterte und das alte Programm liess sich nicht zuruecklegen'
                    }
                } catch {
                    Add-Check 'E.1' ('Rueckweg nach 4.1: ' + $_.Exception.Message) $false
                    $why41 = '4.1 scheiterte und der Rueckweg danach brach mit einem Fehler ab'
                }
                if ($why41) { Write-TasksOff $why41 }
            }
        } else {
            $okOld = $false
            try { $okOld = Start-Tasks 'E.1' $OldVersion } catch { Add-Check 'E.1' ('Aufgaben wieder einschalten: ' + $_.Exception.Message) $false }
            if (-not $okOld) { Write-TasksOff 'nach einem FAIL liessen sich die Aufgaben nicht sauber wieder einschalten (E.1)' -Default $(if ($script:K5Left) { $script:K5Default } else { '' }) }
        }
    }
    if ($umst -and $script:Complete) {
        # W1 (D20): erst nach 4.1, vor der Schlusszeile.
        if ($script:Started41) { Invoke-B1Stock } else { Add-Skip '3.1i' 'Aufgaben nicht wieder an (4.1 lief nicht oder scheiterte): Zaehlung aus dem Bestand entfaellt' }
    }
    if ($umst) {
        if (-not $script:Changed) { Write-Log 'Ergebnis: nichts geaendert (Teil 1 nicht begonnen: keine Aufgabe angehalten, kein Programm getauscht, keine Sicherung)' }
        $cur = Get-ProgramVersion $script:ExeFull
        if (-not $cur) { $cur = '(fehlt oder meldet keine Version)' }
        $keep = 'fehlt'
        if (Test-Path $OldCopy) { $keep = (Get-ProgramVersion $OldCopy) }
        Write-Log ('Stand: <Programm> meldet ' + $cur + '; postkauz-rc12.exe: ' + $keep)
    }
    Write-Log ''
    if ($script:Fails.Count -gt 0) { Write-Log ('Fehlgeschlagen: ' + ($script:Fails -join '; ')) }
    if ($script:LogBroken) { try { Write-Host 'ACHTUNG: Das Protokoll liess sich nicht vollstaendig schreiben (Datentraeger voll oder gesperrt).' } catch { } }
    Write-Log ('D21: ' + $script:NOk + ' OK, ' + $script:NFail + ' FAIL, ' + $script:NWarn + ' WARN, ' + $script:NSkip + ' SKIP')
    if ($guard) { [void] (Set-CtrlCGuard $false) }
}
if ($script:NFail -gt 0) { exit 1 }
exit 0
