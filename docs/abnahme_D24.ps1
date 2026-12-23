<#
.SYNOPSIS
    Abnahme D24 (PostKauz, Auftrag A16 "Gmail-Vorlagen"): Umstellung des
    Dauerbetriebs von 0.3.0-rc15 auf 0.3.0-rc16 mit zwei vollstaendigen
    Laeufen und Rueckweg (Teil A) und zwei Proben (Teil B): Gmail-Vorlagen
    mit Handgriff (B.1), zehn Minuten Betrieb ohne BUSY (B.2).

.DESCRIPTION
    Laeuft auf dem Buero-PC (Windows 11, Windows PowerShell 5.1) am
    Live-Datenverzeichnis des Dauerbetriebs, ohne Go und ohne Docker.
    Anleitung: docs/abnahme_D24.md. Claude fuehrt das Skript aus.
    Muster: abnahme_D23.ps1 (Tausch, zwei Laeufe, Rueckweg); D23 bleibt als
    Protokoll unveraendert. Anhalten einer einzelnen Aufgabe in B.1 wie
    abnahme_D19.ps1 (dort B.6).

    Das Skript aendert die Konfiguration nicht, sperrt die Datenbank nie
    absichtlich, legt keinen Entwurf an und sendet nichts. Vorlage und
    Entwurf in B.1 legt der Mensch im Webmail an und loescht sie wieder.

    Administratorrechte: Teil A, Teil B und Rueckweg pruefen sie (0.0b), bevor sie
    Aufgaben oder Prozesse anhalten. Fehlen sie: FAIL, nichts geaendert.

    Teil A "Umstellung" (Standard):
      Teil 0  Voraussetzungen (aendert nichts); 0.3b FAIL, wenn das neue
              Programm nicht mit der erwarteten Go-Version gebaut ist;
              0.17 nennt die Zeitzone (nur INFO).
      Teil 1  Mit rc15: laufende Sicherung abwarten, Aufgaben anhalten und
              abschalten, doctor, offene Entwuerfe, Marke im Audit, audit
              verify (1.3b), Sicherung nur mit -BackupTo.
      Teil 2  Programm tauschen (altes als postkauz-rc15.exe); Go-Version
              des getauschten Programms (2.1b); doctor: Schema 22, keine
              neue Warnung, beide Wartezeiten und database_busy (2.10);
              audit verify wie vorher (2.11).
      Teil 3  ZWEI vollstaendige Laeufe mit rc16; danach nennt doctor je
              Gmail-Konto das Ergebnis der Vorlagen-Abfrage (3.3d; Fehler
              nur WARN).
      Teil 4  Aufgaben wieder an, nur ohne FAIL. Sonst kommt rc15 zurueck
              (E.0). Danach 4.2: Log-Zeilen des neuen Programms tragen cmd
              und account; 3.1i Zaehlung aus dem Bestand (nur INFO/WARN).

    Teil B (-TeilB -Accounts ... -Tasks ..., am besten gleich nach Teil A):
      B.1  (mit Handgriff, -SelfAccount) haelt nur die Aufgabe dieses
           Kontos an. JETZT 1: Vorlage in Gmail speichern; JETZT 2: daraus
           einen Entwurf mit Empfaenger anlegen; JETZT 3: beides loeschen.
           Das Skript laesst sync ohne --watch laufen und prueft
           is:template und is:draft. Je Handgriff 15 Minuten, dann SKIP.
           Danach laeuft die Aufgabe wieder (immer, auch nach Abbruch).
      B.2  10 Minuten lang jede Minute eine lesende Operation, waehrend die
           Sync-Aufgaben laufen; danach neue BUSY-Zeilen im Log: 0 = OK,
           sonst WARN mit Zahl, pid und Konto.

    Modus "Rueckweg" (-Rueckweg): nach betrieb.md 1.7j (kein Rueckbau an der
      Datenbank oder der Konfiguration).

    Start: im Hintergrund (Start-Process, Protokoll mitlesen), nicht
    synchron; abnahme_D24.md Abschnitte 3, 5, 6.

    Jede Pruefung ist eine Zeile "OK <Nr> ...", "FAIL <Nr> ...", "WARN
    <Nr> ...", "INFO <Nr> ..." oder "SKIP <Nr> ...". Adressen, Mailtext und
    Betreff von Mails, Ordnernamen, Schluessel, Konto- und Aufgabennamen
    stehen nie im Protokoll (Konten als "Konto <n>", Aufgaben als "Aufgabe
    <n>"), Pfade nur als Platzhalter. Vorletzte Zeile (Teil A): "Stand:
    <Programm> meldet ...; postkauz-rc15.exe: ..."; letzte Zeile: "D24: <n>
    OK, <m> FAIL, <w> WARN, <s> SKIP". Exit 0 nur ohne FAIL.

.PARAMETER Exe
    Pflicht: das Programm des Dauerbetriebs (postkauz.exe). Kein Standard.

.PARAMETER NewExe
    Teil A: das neue Programm (postkauz-windows-amd64.exe, Build
    0.3.0-rc16); daneben SHA256SUMS. Rueckweg, optional: rc16 fuer die
    Pruefung der Aktionen, wenn postkauz.exe fehlt.

.PARAMETER DataDir
    Pflicht: Live-Datenverzeichnis. Kein Standard.

.PARAMETER Config
    Pflicht: Live-Konfiguration (config.toml). Kein Standard.

.PARAMETER BackupTo
    Optional, empfohlen: Ordner einer Sicherung vor dem Tausch.

.PARAMETER Accounts
    Pflicht: alle Konten (mit Komma).

.PARAMETER Tasks
    Teil A und Rueckweg, Pflicht: alle geplanten Aufgaben, die PostKauz
    dauerhaft betreiben (sync --watch, mcp --http, audit export), mit Komma.
    NICHT die Sicherungsaufgabe. Teil B, Pflicht: dieselbe Liste; B.1 haelt
    daraus nur die Aufgabe an, die -SelfAccount synct.

.PARAMETER SelfAccount
    Teil B, B.1, Pflicht: das Gmail-Konto fuer die Probe-Vorlage.

.PARAMETER Steps
    Teil B: Schritte mit Komma (Standard B.1,B.2). Wiederholen z. B. mit
    -Steps B.1.

.PARAMETER HandMinutes
    Teil B, B.1: Frist je Handgriff in Minuten (Standard 15).

.PARAMETER ExpectSha256
    SHA-256 der neuen Programmdatei (Pull Request, Abschlussbericht,
    SHA256SUMS).

.PARAMETER ExpectVersion
    Version des neuen Programms (Standard 0.3.0-rc16).

.PARAMETER ExpectGo
    Go-Version, mit der das neue Programm gebaut ist (Standard go1.27.5).

.PARAMETER OldVersion
    Version des alten Programms (Standard 0.3.0-rc15). Lesetest: 0.0.0-probe.

.PARAMETER Rueckweg
    Statt der Umstellung den Rueckweg auf das alte Programm.

.PARAMETER KeepStdioMcp
    Der stdio-MCP der Claude-App darf weiterlaufen (Tausch per Umbenennen).

.PARAMETER TeilB
    Teil B statt Teil A.

.PARAMETER AuditSince
    Teil A: Beginn der Zaehlung im Audit fuer 0.14 (Standard
    2026-12-22T13:22:00+01:00; besser der Beginn von rc15 im Dauerbetrieb,
    abnahme_D24.md Abschnitt 2).

.PARAMETER ExtractMessages
    Teil A, optional: lokale Nachrichten-IDs (mit Komma), deren Anhaenge
    aus dem Betrieb als gescheitert bekannt sind.

.PARAMETER WaitBackupMinutes
    Teil A und Rueckweg: so lange auf eine laufende Sicherung warten, bevor
    Aufgaben angehalten werden (Standard 30).

.PARAMETER WaitLogMinutes
    Teil A, 4.2: so lange je Konto auf die Zeile "full UID check of all
    mailboxes" im Log warten (Standard 10).

.PARAMETER LogFile
    Protokolldatei. Standard: D24_windows.txt (Teil B: D24_teilB.txt) neben
    dem Programm. Fuer den Lesetest eine eigene Datei angeben.

.EXAMPLE
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D24.ps1 -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe <Ablage>\postkauz-windows-amd64.exe -ExpectSha256 <sha256> -Accounts <konto1>,<konto2> -Tasks "<Aufgabe 1>,<Aufgabe 2>" -KeepStdioMcp -BackupTo '<Sicherungsordner>'

.EXAMPLE
    Lesetest vor dem Tausch (aendert nichts ausser Audit und Log; erwartet nur 0.4 und E.2 als FAIL):
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D24.ps1 -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe <Ablage>\postkauz-windows-amd64.exe -ExpectSha256 <sha256> -Accounts <konto1>,<konto2> -Tasks "<Aufgabe 1>,<Aufgabe 2>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile <Ablage>\D24_lesetest.txt

.EXAMPLE
    Rueckweg:
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D24.ps1 -Rueckweg -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe <Ablage>\postkauz-windows-amd64.exe -Accounts <konto1>,<konto2> -Tasks "<Aufgabe 1>,<Aufgabe 2>" -KeepStdioMcp

.EXAMPLE
    Teil B:
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D24.ps1 -TeilB -SelfAccount <Gmail-Konto> -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -Accounts <konto1>,<konto2> -Tasks "<Aufgabe 1>,<Aufgabe 2>"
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
    [string] $ExpectVersion = '0.3.0-rc16',
    [string] $ExpectGo = 'go1.27.5',
    [string] $OldVersion = '0.3.0-rc15',
    [switch] $Rueckweg,
    [switch] $KeepStdioMcp,
    [switch] $TeilB,
    [string] $SelfAccount = '',
    [string[]] $Steps = @('B.1', 'B.2'),
    [int] $HandMinutes = 15,
    [string] $AuditSince = '2026-12-22T13:22:00+01:00',
    [string[]] $ExtractMessages = @(),
    [int] $WaitBackupMinutes = 30,
    [int] $WaitLogMinutes = 10,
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
$ExtractMessages = Split-List $ExtractMessages
$Steps = Split-List $Steps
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
$script:RemoteBefore = $null
$script:FailedSwap = $null
$script:ProbeBefore = ''
$script:DupSwap = $null
$script:BusyMinutes = 10
# B.1: Aufgaben, die das Skript fuer das Konto angehalten hat (leer, sobald
# das Wiedereinschalten versucht wurde), und ihr Zustand davor.
$script:HeldSel = $null
$script:HeldTasks = @()
$script:HeldWas = @{}
# A17: Protokoll des Programms (postkauz.log im Datenordner); Laenge direkt
# nach dem Tausch und die Prozesse, die das Skript danach mit dem neuen
# Programm gestartet hat.
$script:PkLog = ''
$script:LogFrom = [int64] 0
$script:RunPids = @{}
$script:VerifyBefore = $null
# K5 (D20) und Fund aus D21: $true, solange Prozesse aus der Zeit vor dem
# Anhalten uebrig sein koennen (ab dem ersten Anhalten einer Aufgabe, bis
# Stop-Tasks geprueft hat, dass keiner mehr laeuft). So wartet Start-Tasks
# auch dann, wenn die Prozessliste (Get-CimInstance) nicht lesbar war.
$script:LeftoverRisk = $false
$script:K5Left = $false
$script:K5Default = 'es ist nichts getauscht, das laufende Programm bleibt; Claude klaert die in der Zeile FAIL (K5) genannten Prozesse und startet dann die Aufgaben (Abschnitt 8, Ausnahme K5)'
# W1 (D20): 4.1 hat die Aufgaben wieder eingeschaltet (erst dann 3.1i).
$script:Started41 = $false
# W1 (D20): 3.1i liest je Konto hoechstens so viele Entwuerfe.
$script:StockLimit = 100
# A14 Teil 1 (a): Toleranz der Untergrenze (Uhren von Rechner und Server).
$script:ToleranceMinutes = 2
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
            # Ersetzungstext: ein "$" im Platzhalter wird verdoppelt. Danach
            # muss der Name enden (sonst ist es ein anderer Ordner).
            $t = [regex]::Replace($t, [regex]::Escape([string] $m.Path) + '(?![A-Za-z0-9_.-])', ([string] $m.Label).Replace('$', '$$'), $ic)
        }
        # Fund aus D21: Pfade mit Leerzeichen. Ein unbekannter Pfad reicht bis
        # zum naechsten Zeichen, das in keinem Pfad steht (Anfuehrungszeichen,
        # <>|;,: oder Zeilenende); lieber zu viel maskiert als zu wenig.
        $t = [regex]::Replace($t, '(?<![A-Za-z0-9])[A-Za-z]:\\[^"''<>|;,:\r\n]*', '<Pfad>')
        $t = [regex]::Replace($t, '\\\\[^\s"''<>|;,:\\]+\\[^"''<>|;,:\r\n]*', '<Pfad>')
        # Bleibt nach einem Platzhalter ein Rest mit Leerzeichen und einem
        # Backslash (bekannter Pfad als Anfang eines anderen), faellt die
        # Zeile weg wie im catch.
        if ($t -match '<[^<>]+>(?: [^\s<>\\]+)+\\') { return '[Zeile mit Pfad mit Leerzeichen nicht sicher maskierbar, weggelassen]' }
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
    param([string] $Prog, [string[]] $A, [int] $TimeoutSec = 1800, [switch] $NoDirs)
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $Prog
    $all = $A
    if (-not $NoDirs) { $all = @('--data-dir', $DataDir, '--config', $Config) + $A }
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
    # A17: Prozesse des neuen Programms nach dem Tausch (4.2).
    if ($null -ne $script:SwapAt -and $Prog -ieq $script:ExeFull) { $script:RunPids[[string] $p.Id] = $true }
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

function Stop-D24 {
    param([string] $Why)
    throw ('D24-ABBRUCH: ' + $Why)
}

# ---- Prozesse und Aufgaben (K1)

# Alle Prozesse des Programms (auch umbenannte: postkauz-rc15.exe). Ein
# Fehler von Get-CimInstance ist ein Fehler, nicht "0 Prozesse".
function Get-PkProcesses {
    try {
        return @(Get-CimInstance Win32_Process -Filter "Name LIKE 'postkauz%'" -OperationTimeoutSec 15 -ErrorAction Stop)
    } catch {
        throw ('D24-ABBRUCH: Prozessliste nicht lesbar (Get-CimInstance): ' + $_.Exception.Message)
    }
}

function Get-PsProcesses {
    try {
        return @(Get-CimInstance Win32_Process -Filter "Name = 'powershell.exe' OR Name = 'pwsh.exe'" -OperationTimeoutSec 15 -ErrorAction Stop |
            Where-Object { $_.ProcessId -ne $PID })
    } catch {
        throw ('D24-ABBRUCH: Prozessliste nicht lesbar (Get-CimInstance): ' + $_.Exception.Message)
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
    $script:LeftoverRisk = $true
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
    if (-not (Test-NoOutsideRunning $Nr 'vor dem Beenden von Prozessen')) { return }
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
    if ($h2.Count + $b2.Count -eq 0) { $script:LeftoverRisk = $false }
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
    if ($KeepStdioMcp) { $hint = 'Claude-App nach D24 neu starten, damit ihr MCP das aktuelle Programm nimmt' }
    $all = $true
    $todo = @()
    $busyN = 0
    # K5 (D20): brach Stop-Tasks ab, laufen Prozesse der Aufgaben vielleicht
    # noch. Einmal vor der Schleife bis zu 60 s auf ihr Ende warten, sonst
    # liefe eine Aufgabe doppelt.
    $busy = $false
    $left = @()
    $script:K5Left = $false
    if ($script:LeftoverRisk) {
        $until = (Get-Date).AddSeconds(60)
        $left = Get-LeftoverList
        while ($left.Count -gt 0 -and (Get-Date) -lt $until) {
            Start-Sleep -Seconds 3
            $left = Get-LeftoverList
        }
        $busy = ($left.Count -gt 0)
    }
    foreach ($tn in $Tasks) {
        if ($script:WasEnabled.ContainsKey($tn) -and -not $script:WasEnabled[$tn]) {
            Add-Info $Nr ((Get-TaskLabel $tn) + ' (Nummer in -Tasks) war vorher schon abgeschaltet und bleibt es')
            continue
        }
        # Fund aus D21: eine nicht lesbare Aufgabe nicht still uebergehen;
        # drei Versuche, dann FAIL.
        $task = $null
        foreach ($try in 1..3) {
            $task = Get-ScheduledTask -TaskName $tn -ErrorAction SilentlyContinue
            if ($null -ne $task) { break }
            Start-Sleep -Seconds 3
        }
        if ($null -eq $task) {
            $all = $false
            Add-Check $Nr ((Get-TaskLabel $tn) + ' (Nummer in -Tasks) wieder eingeschaltet') $false 'Aufgabe nicht lesbar oder nicht vorhanden (Get-ScheduledTask, drei Versuche): von Hand in der Aufgabenplanung nachsehen und einschalten'
            continue
        }
        $err = ''
        try {
            Enable-ScheduledTask -TaskName $tn -ErrorAction Stop | Out-Null
            if (-not $busy -and -not (Test-AuditTask $tn)) { Start-ScheduledTask -TaskName $tn -ErrorAction Stop }
        } catch { $err = Hide-TaskNames $_.Exception.Message }
        if ($busy -and -not $err -and -not (Test-AuditTask $tn)) {
            Add-Info $Nr ((Get-TaskLabel $tn) + ' (Nummer in -Tasks) nur aktiviert, nicht gestartet: nach 60 s laeuft noch ein Prozess (K5, naechste Zeile; abnahme_D24.md Abschnitt 8)')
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
        if (-not $all) { return $false }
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

function Get-NewCopyName { return (Get-FreeName 'postkauz-rc16') }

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

# Go-Version aus der Ausgabe von "postkauz version", etwa
# "postkauz 0.3.0-rc16 (go1.27.5 windows/amd64)"; leer, wenn keine da steht.
function Get-GoVersion {
    param([string] $Text)
    $m = [regex]::Match($Text, '\((go[0-9][^\s()]*)\s')
    if ($m.Success) { return $m.Groups[1].Value }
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
    # D24 fasst die Konfiguration nicht an; N7: je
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
# offenem Entwurf draft show (remote_previous_uids: seit A11, also mit rc15
# und rc16, nur die laut Spiegel noch im Entwuerfe-Ordner).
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

# extract_failed je Konto aus doctor --json (rc15 und rc16; K-a).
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
            $def = 'nicht von Hand einschalten; Claude meldet den Stand (postkauz.exe meldet ' + $cur + '), der Betreiber entscheidet: Rueckweg von Hand nach abnahme_D24.md Abschnitt 6 fertig machen (postkauz-rc15.exe an seinen Platz, doctor, Aufgaben an) oder rc16 behalten (Aufgaben mit postkauz.exe einschalten)'
        } else {
            $def = 'nicht von Hand einschalten; Claude meldet den Stand (postkauz.exe meldet ' + $cur + '), der Betreiber entscheidet, ob rc16 bleibt (Aufgaben mit postkauz.exe einschalten) oder der Rueckweg laeuft (-Rueckweg)'
        }
    }
    Write-Log ('AUFGABEN AUS: ' + ($labels -join ', ') + '. Grund: ' + $Why + '. Default (abnahme_D24.md Abschnitt 8): ' + $def + '.')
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

# duplicate_groups je Konto aus doctor --json (A14 Teil 3 (c)). Ein
# Programm vor A14 kennt das Feld nicht: dann Missing und "nicht verfuegbar".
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
# sent_detected_by. Nur Zahlen; braucht sent_detected_by (seit rc12). Das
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
# ---- Konfiguration (nur lesen)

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

# [output] time_zone: beide Programme kennen den Schluessel (seit rc13).
function Get-TimeZoneKey { return (Get-ConfigKey 'output' 'time_zone') }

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

# ---- Log des Programms (A17)

function Get-PkLogLength {
    try { return [int64] (Get-Item -LiteralPath $script:PkLog -ErrorAction Stop).Length } catch { return [int64] 0 }
}

# Eigenes Glied "busy" in der Fehlerkette (error, error_type, error_kinds),
# code busy oder der Text von SQLite; wie doctor (database_busy). blob_busy,
# database_busy und busy_timeout zaehlen nicht.
function Test-BusyLine {
    param([string] $Text, $O)
    if ($Text.Contains('SQLITE_BUSY') -or $Text.Contains('database is locked')) { return $true }
    if ([string] $O.code -ceq 'busy') { return $true }
    foreach ($k in @('error', 'error_type', 'error_kinds')) {
        $p = $O.PSObject.Properties[$k]
        if ($null -ne $p -and $p.Value -is [string] -and (@($p.Value -split ' > ') -ccontains 'busy')) { return $true }
    }
    return $false
}

# Zeilen von postkauz.log ab Byte $From (die Programme schreiben weiter,
# deshalb ReadWrite). Eine unlesbare oder angefangene Zeile faellt weg.
# Liefert Ok und Lines (Pid, Cmd, Account, Msg, Busy).
function Read-PkLog {
    param([int64] $From)
    $list = New-Object System.Collections.Generic.List[object]
    try {
        $fs = New-Object System.IO.FileStream($script:PkLog, [System.IO.FileMode]::Open, [System.IO.FileAccess]::Read, ([System.IO.FileShare]::ReadWrite -bor [System.IO.FileShare]::Delete))
        try {
            [void] $fs.Seek($From, [System.IO.SeekOrigin]::Begin)
            $sr = New-Object System.IO.StreamReader($fs, $script:Utf8)
            while ($null -ne ($line = $sr.ReadLine())) {
                if (-not $line.StartsWith('{')) { continue }
                $o = Get-Json $line
                if ($null -eq $o) { continue }
                $list.Add((New-Object PSObject -Property @{ Pid = [string] $o.pid; Cmd = [string] $o.cmd; Account = [string] $o.account; Msg = [string] $o.msg; Busy = (Test-BusyLine $line $o) }))
            }
        } finally { $fs.Dispose() }
    } catch {
        return New-Object PSObject -Property @{ Ok = $false; Lines = $list }
    }
    return New-Object PSObject -Property @{ Ok = $true; Lines = $list }
}

function Format-DbBusy {
    param($B)
    $t = 'Zeilen ' + [string] $B.lines + ', Haeufungen ' + [string] $B.clusters
    if ([string] $B.last_start) { $t += ', letzte ' + [string] $B.last_start + ' bis ' + [string] $B.last_end }
    if ($B.truncated) { $t += ' (nur das Ende des Logs gelesen)' }
    if ([string] $B.error) { $t += ', ' + [string] $B.error }
    return $t
}

# audit verify --json: Ok (Exit 0 und status ok), Key (was vor und nach dem
# Tausch gleich sein muss; not_exported darf abweichen) und Line.
function Get-AuditVerify {
    param([string] $Prog)
    $r = Invoke-Pk $Prog @('audit', 'verify', '--json') -TimeoutSec 1800
    $j = Get-Json $r.Out
    if ($null -eq $j) { return New-Object PSObject -Property @{ Ok = $false; Key = ''; Line = ('exit ' + $r.Exit + ', JSON nicht lesbar') } }
    $pr = @(Get-Arr $j.problems)
    $pt = ''
    if ($pr.Count -gt 0) { $pt = [string] (ConvertTo-Json -InputObject $pr -Compress -Depth 6) }
    return New-Object PSObject -Property @{ Ok = ($r.Exit -eq 0 -and [string] $j.status -eq 'ok');
        Key = ([string] $j.status + '|' + [string] $j.days_checked + '|' + [string] $j.chain_head + '|' + $pt);
        Line = ('exit ' + $r.Exit + ', status ' + [string] $j.status + ', days_checked ' + [string] $j.days_checked + ', chain_head ' + [string] $j.chain_head + ', problems ' + $pr.Count + ', not_exported ' + @(Get-Arr $j.not_exported).Count) }
}

# 4.2 (A17 Teil 4): Log-Zeilen des neuen Programms seit dem Tausch. Es
# zaehlen nur Zeilen mit der pid eines Prozesses des neuen Programms: FAIL,
# wenn cmd fehlt oder eine bekannte Zeile aus Lauf oder Takt kein account
# traegt. "full UID check of all mailboxes" kommt bei Stufe info nach jedem
# Start von sync --watch; darauf wartet die Pruefung je Konto hoechstens
# -WaitLogMinutes, sonst WARN. Scheitert die Prozessabfrage, kommt sie in
# der naechsten Runde (15 s) wieder dran; FAIL nur, wenn sie bis zum Ende
# der Wartezeit kein einziges Mal gelang (Gegenpruefung A17, Roadmap 0x).
$script:RunMessages = @('full UID check of all mailboxes', 'full UID check incomplete; repeating it in the next round', 'sync round failed; retrying at the next interval', 'drafts pushed to the Drafts folder')
function Invoke-LogCheck {
    try {
        $until = (Get-Date).AddMinutes($WaitLogMinutes)
        $queried = $false
        $nMiss = 0
        while ($true) {
            try {
                foreach ($p in @(Get-PkProcesses)) { if (([string] $p.ExecutablePath) -ieq $script:ExeFull) { $script:RunPids[[string] $p.ProcessId] = $true } }
                $queried = $true
            } catch { $nMiss++ }
            $log = Read-PkLog $script:LogFrom
            $own = @($log.Lines | Where-Object { $_.Pid -and $script:RunPids.ContainsKey($_.Pid) })
            $seen = @($own | Where-Object { $_.Msg -ceq $script:RunMessages[0] -and $_.Account } | ForEach-Object { $_.Account })
            $without = @($Accounts | Where-Object { $seen -inotcontains $_ })
            if (($queried -and $without.Count -eq 0) -or (Get-Date) -ge $until) { break }
            Start-Sleep -Seconds 15
        }
        if (-not $log.Ok) { Add-Check '4.2' 'Log des Programms (postkauz.log im Datenordner) lesbar' $false; return }
        if (-not $queried) { Add-Check '4.2' ('Prozessliste lesbar (Get-CimInstance): ' + $nMiss + ' Versuche in ' + $WaitLogMinutes + ' Minuten gescheitert; Log-Zeilen nicht geprueft (der Dauerbetrieb laeuft, kein Ruecktausch)') $false; return }
        if ($nMiss -gt 0) { Add-Info '4.2a' ('Prozessliste zwischendurch nicht lesbar, wiederholt: ' + $nMiss + ' Mal') }
        $noCmd = @($own | Where-Object { -not $_.Cmd })
        $noAcc = @($own | Where-Object { $script:RunMessages -ccontains $_.Msg -and -not $_.Account })
        Add-Check '4.2' 'Log-Zeilen des neuen Programms seit dem Tausch tragen cmd, bekannte Zeilen aus Lauf und Takt auch account (A17; ein FAIL hier tauscht nicht zurueck, der Dauerbetrieb laeuft)' ($own.Count -gt 0 -and $noCmd.Count -eq 0 -and $noAcc.Count -eq 0) ('Zeilen mit pid des neuen Programms: ' + $own.Count + ', ohne cmd: ' + $noCmd.Count + ', bekannte Zeilen ohne account: ' + $noAcc.Count)
        if ($without.Count -gt 0) {
            Add-Warn '4.2b' ('Konten ohne Zeile "' + $script:RunMessages[0] + '" mit account in ' + $WaitLogMinutes + ' Minuten nach 4.1: ' + $without.Count + ' (log_level nicht info, oder der Lauf hat noch nicht begonnen)') ((@($without | ForEach-Object { Get-AccLabel $_ })) -join ', ')
        } else {
            Add-Info '4.2b' ('je Konto eine Zeile "' + $script:RunMessages[0] + '" mit account: ' + $Accounts.Count)
        }
        $noPid = @($log.Lines | Where-Object { -not $_.Pid }).Count
        $other = @($log.Lines | Where-Object { $_.Pid -and -not $script:RunPids.ContainsKey($_.Pid) }).Count
        Add-Info '4.2c' ('Zeilen ohne pid seit dem Tausch (rc13 oder aelter; erwartet 0): ' + $noPid + '; mit pid eines anderen Prozesses (etwa der noch laufende stdio-MCP mit rc15 oder ein schon beendeter): ' + $other)
    } catch {
        Add-Check '4.2' ('Pruefung der Log-Zeilen abgebrochen: ' + $_.Exception.Message) $false
    }
}

# ---------------------------------------------------------------- Teil A

function Invoke-Umstellung {
    Write-Log '--- Teil 0: Voraussetzungen (aendert nichts)'
    $newFull = ''
    if ($NewExe) { $newFull = [System.IO.Path]::GetFullPath($NewExe) }
    Add-Check '0.1' 'neues Programm angegeben und vorhanden' ($newFull -and (Test-Path $newFull)) $newFull
    if (-not ($newFull -and (Test-Path $newFull))) { Stop-D24 'neues Programm fehlt; nichts geaendert' }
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
    # Seit A18: mit GOTOOLCHAIN=local faellt eine zu alte Toolchain beim Bau nicht
    # auf; das Programm selbst nennt seine Go-Version.
    $goNew = Get-GoVersion $v.Out
    Add-Check '0.3b' ('neues Programm ist mit ' + $ExpectGo + ' gebaut (betrieb.md Abschnitt 7)') ($goNew -ceq $ExpectGo) ('gemeldet: ' + $(if ($goNew) { $goNew } else { '(keine Go-Version)' }))
    $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
    Add-Check '0.4' ('altes Programm meldet ' + $OldVersion) ($v.Exit -eq 0 -and $v.Out -match [regex]::Escape($OldVersion)) $v.Text
    Add-Info '0.4b' ('altes Programm ist gebaut mit ' + (Get-GoVersion $v.Out))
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
    Add-Info '0.7' ('[draft] attach_deny_dirs/attach_deny_files in der Konfiguration: ' + $(if (Test-DenyKeys) { 'ja' } else { 'nein' }) + ' (rc15 und rc16 kennen sie)')
    $pcv = Get-PreviousCopiesValue
    Add-Info '0.7b' ('[draft] previous_copies: ' + $(if ($pcv) { $pcv } else { 'nicht gesetzt (Standard trash)' }) + ' (rc15 und rc16 kennen ihn)')
    Test-MailboxRoles $script:ExeFull '0.8'
    $c = Get-CopyCounts $script:ExeFull
    if ($c.Ok) { Add-Info '0.9' ('vorher (rc15): ' + $c.Line) } else { Add-Warn '0.9' 'draft list --json nicht lesbar; fruehere Kopien nicht gezaehlt' }
    # K-a: Zaehler je Konto nur aus doctor --json.
    $dj0 = Get-DoctorJson $script:ExeFull
    if ($null -ne $dj0.J) {
        Add-Info '0.10' ('Anhaenge failed je Konto vorher (doctor --json, rc15, alle Anhaenge; K-a): ' + (Get-FailedFromDoctor $dj0.J).Line)
    } else {
        Add-Warn '0.10' ('doctor --json mit dem alten Programm nicht lesbar (exit ' + $dj0.Exit + '); Zaehler vorher fehlen')
    }
    $script:TransientList = Measure-ExtractMessages $script:ExeFull '0.10b' 'vorher, rc15'
    if ($null -eq $script:TransientList) { $script:TransientList = @() }
    $pp = $null
    if ($null -ne $dj0.J) { $pp = $dj0.J.pdftotext }
    Register-PdftotextPath $pp
    $script:ProbeBefore = ''
    if ($null -ne $pp) { $script:ProbeBefore = [string] $pp.probe }
    Add-Info '0.11' ('pdftotext laut doctor --json (rc15): ' + $(if ($null -ne $pp) { 'setting ' + [string] $pp.setting + ', version ' + [string] $pp.version + ', probe ' + [string] $pp.probe } else { 'nicht lesbar' }) + '; D24 aendert die Konfiguration nicht')
    Add-Info '0.11c' ('[extract] steht in der Konfiguration: ' + (Test-ExtractInConfig) + ' (rc15 und rc16 kennen es)')
    $rc = Get-RemoteCounts $script:ExeFull
    $script:RemoteBefore = $rc
    if ($rc.Ok) { Add-Info '0.12' ('offene Entwuerfe vor dem Anhalten der Aufgaben (rc15): ' + $rc.Line) } else { Add-Warn '0.12' 'draft list --json nicht lesbar; taken_over/missing nicht gezaehlt' }
    if ($null -ne $dj0.J) {
        $a0 = Get-A13Counts $dj0.J
        Add-Info '0.13' ('vor dem Tausch (rc15): gehaltene Entwuerfe ' + $a0.Held + ', ueberfaellig ' + $a0.Overdue + ', zurueckgeholte Kopien bei ' + @($a0.Restored).Count + ' Entwuerfen') $a0.Line
    }
    $ct = Get-CommandTimeout
    Add-Info '0.13b' ('[imap] command_timeout in der Konfiguration: ' + $(if ($ct.Present) { $ct.Value } else { 'nicht gesetzt' }) + ' (seit A13 nicht mehr noetig; betrieb.md 1.7e)')
    if ($AuditSince -match '^[0-9]{4}-[0-9]{2}-[0-9]{2}([T ][0-9:.]+(Z|[+-][0-9:]+)?)?$') {
        $ch = Get-CleanupHistory $script:ExeFull
        if ($ch.Ok) { Add-Info '0.14' ('Audit (rc15): ' + $ch.Line + ' (nur Zahlen)') } else { Add-Warn '0.14' ('Audit seit ' + $AuditSince + ' nicht vollstaendig lesbar; ' + $ch.Line) }
    } else {
        Add-Warn '0.14' '-AuditSince ist kein Datum (YYYY-MM-DD oder RFC 3339); Zaehlung im Audit entfaellt'
    }
    $tz = Get-TimeZoneKey
    Add-Info '0.17' ('[output] time_zone in der Konfiguration: ' + $(if ($tz.Present) { $tz.Value } else { 'nicht gesetzt' }) + ' (rc15 und rc16 kennen den Schluessel; er bleibt, wie er ist)')
    if ($null -ne $dj0.J) {
        $dg0 = Get-DupGroups $dj0.J
        if ($dg0.Missing) {
            Add-Info '0.16' 'Doppelgruppen je Konto (duplicate_groups) vor dem Tausch: nicht verfuegbar (das alte Programm nennt das Feld nicht)' $dg0.Line
        } else {
            Add-Info '0.16' ('Doppelgruppen je Konto (duplicate_groups) vor dem Tausch (rc15): ' + $dg0.Sum + ' (D20: Konto 1: 6, Konto 2: 0, Konto 3: 0)') $dg0.Line
        }
    }
    if ($script:NFail -gt 0) { Stop-D24 'Voraussetzungen fehlen; nichts geaendert' }

    Write-Log '--- Teil 1: Stand vorher (altes Programm)'
    # K-d: eine laufende Sicherung blockiert das Anhalten; vor dem ersten
    # aendernden Schritt abwarten, sonst Abbruch vor dem Tausch.
    if (-not (Wait-NoBackup '1.0')) { Stop-D24 'eine Sicherung (postkauz backup) laeuft noch; nichts geaendert' }
    $script:Changed = $true
    Stop-Tasks '1.1'
    if ($script:NFail -gt 0) { Stop-D24 'es laeuft noch ein postkauz oder ein Hilfsskript, eine Aufgabe liess sich nicht abschalten oder eine Aufgabe ausserhalb von -Tasks laeuft (S3); nichts getauscht' }
    $script:DocBefore = Get-Doctor $script:ExeFull
    Add-Check '1.2' 'doctor vorher: database ok, Schema 22' ($script:DocBefore.Database -eq 'ok' -and $script:DocBefore.Schema -eq 22) ('database ' + $script:DocBefore.Database + ', schema ' + $script:DocBefore.Schema + "`n" + (($script:DocBefore.Warnings) -join "`n"))
    $script:Before = Get-Drafts $script:ExeFull @('draft', 'pending_approval', 'ready')
    $beforeAt = [DateTimeOffset]::Now
    Add-Check '1.3' ('draft list vorher: ' + $script:Before.List.Count + ' offene Entwuerfe (unter der Grenze von 500)') ($script:Before.Exit -eq 0 -and $script:Before.Parsed -and $script:Before.List.Count -lt 500) ('JSON lesbar: ' + $script:Before.Parsed + "`n" + (Format-Drafts $script:Before.List))
    Set-AuditMark $script:ExeFull '1.3a' $beforeAt
    if ($script:NFail -gt 0) { Stop-D24 'Stand vorher nicht lesbar; nichts getauscht' }
    # A17 Teil 6: Hash-Kette vor dem Tausch (Aufgaben sind angehalten).
    $script:VerifyBefore = Get-AuditVerify $script:ExeFull
    Add-Check '1.3b' 'audit verify vor dem Tausch (rc15): status ok (sonst nicht tauschen)' $script:VerifyBefore.Ok $script:VerifyBefore.Line
    if ($script:NFail -gt 0) { Stop-D24 'audit verify vor dem Tausch nicht ok; nichts getauscht' }
    if ($BackupTo) {
        if (Test-Path -LiteralPath (Join-Path $BackupTo 'manifest.json')) {
            Add-Info '1.4a' 'im Ziel von -BackupTo liegt schon eine Sicherung (manifest.json): der Schnappschuss vor dem Tausch ersetzt den aelteren (etwa den der letzten Wochensicherung); Blobs, die schon dort liegen, werden nicht neu kopiert'
        }
        $b = Invoke-Pk $script:ExeFull @('backup', 'create', '--to', $BackupTo) -TimeoutSec 7200
        Add-Check '1.4' 'Sicherung geschrieben (betrieb.md 2.2): Exit 0 und "backup written to"' ($b.Exit -eq 0 -and $b.Out -match 'backup written to') ('exit ' + $b.Exit)
        if ($script:NFail -gt 0) { Stop-D24 'Sicherung gescheitert; nichts getauscht' }
    } else {
        Add-Info '1.4' 'keine Sicherung (ohne -BackupTo, empfohlen): ein Abschluss oder eine Verschiebung in den Papierkorb in Teil 3 bleibt auch nach dem Rueckweg'
    }
    $c = Get-CopyCounts $script:ExeFull
    $script:CopiesBefore = $c
    if ($c.Ok) {
        Add-Info '1.5' ('vor dem Tausch (rc15, Aufgaben aus): ' + $c.Line)
    } else {
        Add-Warn '1.5' 'draft list --json nicht lesbar; fruehere Kopien nicht gezaehlt'
    }

    Write-Log '--- Teil 2: Programm tauschen'
    $why = ''
    try {
        Install-Program $newFull $OldCopy
        $script:SwapAt = [DateTimeOffset]::Now.AddSeconds(-5)
        $script:LogFrom = Get-PkLogLength
        Write-Log ('Tausch des Programms: ' + (Get-Date -Format 'yyyy-MM-dd HH:mm:ss') + ' Ortszeit')
        $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
        Add-Check '2.1' ('getauscht: ' + $script:ExeFull + ' meldet ' + $ExpectVersion + ', altes Programm als postkauz-rc15.exe aufgehoben') ($v.Out -match [regex]::Escape($ExpectVersion) -and (Test-Path $OldCopy)) $v.Text
        $goNow = Get-GoVersion $v.Out
        Add-Check '2.1b' ('das getauschte Programm meldet ' + $ExpectGo + ' (betrieb.md Abschnitt 7)') ($goNow -ceq $ExpectGo) ('gemeldet: ' + $(if ($goNow) { $goNow } else { '(keine Go-Version)' }))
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
            Add-Info '2.7' ('nach dem Tausch, vor dem ersten Lauf (rc16): gehaltene Entwuerfe ' + $a2.Held + ', ueberfaellig ' + $a2.Overdue + ', zurueckgeholte Kopien bei ' + @($a2.Restored).Count + ' Entwuerfen') $a2.Line
            # A14 Teil 5: Doppelgruppen aus Teil 3 (c) nach dem Tausch.
            $script:DupSwap = Get-DupGroups $dj.J
            if ($script:DupSwap.Missing) {
                Add-Warn '2.8' 'doctor --json nach dem Tausch nennt duplicate_groups nicht (A14 Teil 3 (c) erwartet)' $script:DupSwap.Line
            } else {
                Add-Info '2.8' ('Doppelgruppen je Konto nach dem Tausch (duplicate_groups, vor dem ersten Lauf; vorhandene Doppelzeilen fuehrt das Programm nicht zusammen): ' + $script:DupSwap.Sum) $script:DupSwap.Line
            }
            $oz = 'UTC (ohne Schluessel)'
            if ($null -ne $dj.J.PSObject.Properties['output_time_zone'] -and [string] $dj.J.output_time_zone) { $oz = [string] $dj.J.output_time_zone }
            Add-Info '2.9' ('Zeitzone der Ausgaben laut doctor --json (rc16, output_time_zone): ' + $oz)
            # A17 Teil 1 und 4: Wartezeiten beider Rollen, Haeufungen im Log.
            $db = $dj.J.database_busy
            $dbOk = ($null -ne $db -and [string] $db.busy_timeout -and [string] $db.busy_timeout_background)
            Add-Check '2.10' 'doctor --json nennt database_busy und beide Wartezeiten (A17)' $dbOk $(if ($dbOk) { 'busy_timeout ' + [string] $db.busy_timeout + ', busy_timeout_background ' + [string] $db.busy_timeout_background } else { 'Feld fehlt oder doctor --json nicht lesbar' })
            if ($null -ne $db) { Add-Info '2.10b' ('BUSY im Log, letzte 7 Tage (database_busy, auch von rc15): ' + (Format-DbBusy $db)) }
        }
        $va = Get-AuditVerify $script:ExeFull
        Add-Check '2.11' 'audit verify nach dem Tausch (rc16): status ok, days_checked, chain_head und problems wie vor dem Tausch (1.3b)' ($va.Ok -and $va.Key -eq $script:VerifyBefore.Key) ('vorher:  ' + $script:VerifyBefore.Line + "`nnachher: " + $va.Line)
        if ($script:NFail -gt 0) { $why = 'Tausch nicht in Ordnung' }
    } catch {
        Add-Check '2.x' ('Fehler beim Tausch: ' + $_.Exception.Message) $false
        $why = 'Fehler beim Tausch'
    }
    if ($why) { Stop-D24 ($why + '; kein sync mit dem neuen Programm') }
    if ($KeepStdioMcp) {
        Add-Info '2.4' 'Der stdio-MCP der Claude-App laeuft bis zum naechsten Neustart der App mit dem alten Programm (postkauz-rc15.exe).'
    }

    Write-Log '--- Teil 3: zwei vollstaendige Laeufe mit dem neuen Programm'
    $failsBefore = $script:NFail
    $script:RanNew = $true
    $s1 = Invoke-SyncRun $script:ExeFull '3.1' 'erster Lauf'
    $oa = Get-DraftOriginActions $script:ExeFull @('draft_update') $script:SwapAt
    $c1 = Get-CopyCounts $script:ExeFull
    Add-Info '3.1b' ('fruehere Kopien nach dem ersten Lauf: Nachlauf hat ' + $s1.Actions + ' Papierkorb-Aktionen mit ' + $s1.Copies + ' Kopien angelegt (Herkunft draft_update). Vorher (1.5): Summe older_copies ' + $script:CopiesBefore.Sum + ', Kandidaten ' + $script:CopiesBefore.Cand) ('jetzt (rc16): ' + $c1.Line + "`nAktionen draft_update seit dem Tausch: " + $oa.Line)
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
        Add-Info '3.1g' ('nach dem ersten Lauf (rc16): gehaltene Entwuerfe ' + $a3.Held + ', ueberfaellig ' + $a3.Overdue + ', zurueckgeholte Kopien bei ' + @($a3.Restored).Count + ' Entwuerfen (' + (Format-Ids $a3.Restored) + '; nur der Mensch entfernt sie: draft cleanup <id>)') $a3.Line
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
        Add-Info '3.1h' 'Nachrichten mit has:photo und has:attachment je Konto (rc16)' ($parts -join "`n")
    }
    # W1 (D20): die Zaehlung 3.1i aus dem Bestand und die Pruefung der
    # Log-Zeilen (4.2) laufen erst nach 4.1 (Aufgaben wieder an).
    [void] (Test-Closed '3.2' 'ersten Lauf')
    if ($script:NFail -gt $failsBefore) { Stop-D24 'FAIL nach dem ersten Lauf; kein zweiter Lauf mit dem neuen Programm' }
    $s2 = Invoke-SyncRun $script:ExeFull '3.3' 'zweiter Lauf'
    $oa = Get-DraftOriginActions $script:ExeFull @('draft_update') $script:SwapAt
    $c2 = Get-CopyCounts $script:ExeFull
    Add-Info '3.3b' ('Papierkorb-Aktionen draft_update seit dem Tausch nach dem zweiten Lauf: ' + $oa.Line + '; neu angelegt im zweiten Lauf (Wiederholungen): ' + $s2.Actions) ('jetzt (rc16): ' + $c2.Line + "`nvorher (1.5, rc15): " + $script:CopiesBefore.Line)
    $bad = 0
    foreach ($k in @('failed', 'partial')) { if ($oa.States.ContainsKey($k)) { $bad += $oa.States[$k] } }
    if ($bad -gt 0) { Add-Warn '3.3b' ('Aktionen draft_update failed oder partial: ' + $bad + ' (z. B. stale: Kopie im Mailprogramm geaendert; der Nachlauf versucht es bis zu dreimal, danach bleibt die Kopie liegen)') }
    $dj = Get-DoctorJson $script:ExeFull
    if ($null -ne $dj.J) {
        $dg = Get-DupGroups $dj.J
        Add-Info '3.3c' ('Doppelgruppen je Konto nach dem zweiten Lauf (duplicate_groups): ' + $dg.Sum + '; nach dem Tausch (2.8): ' + $(if ($null -ne $script:DupSwap) { [string] $script:DupSwap.Sum } else { '?' }) + ' (vorhandene bleiben)') $dg.Line
    } else {
        Add-Warn '3.3c' ('doctor --json nach dem zweiten Lauf nicht lesbar (exit ' + $dj.Exit + '); duplicate_groups nicht gezaehlt')
    }
    Test-TemplateResults $dj.J '3.3d'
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
        Add-Info '3.8' 'FAIL in Teil 3: Abschluesse und Verschiebungen in den Papierkorb bleiben; offene Aktionen draft_update fuehrt E.0d mit rc16 aus (je Konto ein vollstaendiger sync mit Versanderkennung, hoechstens drei Durchgaenge), dann kommt das alte Programm zurueck (E.0).'
    }
    $script:Complete = $true
}

# ---------------------------------------------------------------- Teil B

# K11 (D20): Zeitpunkt des Tauschs aus dem Protokoll von Teil A (Zeile
# "Tausch des Programms: ..."; Fund aus D21: nicht der Beginn von Teil A).
# Ohne die Zeile die spaetere von Aenderungs- und Erstellungszeit der
# Programmdatei (Copy-Item behaelt die Aenderungszeit der Quelle).
function Get-SwapReference {
    $ref = $null
    try {
        foreach ($l in [System.IO.File]::ReadAllLines((Join-Path $script:ExeDir 'D24_windows.txt'))) {
            $m = [regex]::Match($l, '^Tausch des Programms: ([0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}) ')
            if ($m.Success) { $ref = [DateTime]::ParseExact($m.Groups[1].Value, 'yyyy-MM-dd HH:mm:ss', [System.Globalization.CultureInfo]::InvariantCulture) }
        }
    } catch { }
    if ($null -ne $ref) { return $ref }
    try {
        $fi = Get-Item -LiteralPath $script:ExeFull -ErrorAction Stop
        foreach ($t in @($fi.LastWriteTime, $fi.CreationTime)) { if ($null -eq $ref -or $t -gt $ref) { $ref = $t } }
    } catch { }
    return $ref
}

# ---- Gmail-Vorlagen (A16)

# Teil A: je Gmail-Konto das Ergebnis der Vorlagen-Abfrage aus doctor
# --json (Feld gmail_templates; andere Konten haben es nicht). Ein Fehler
# oder eine Auslassung ist WARN: Der Sync laeuft trotzdem, Vorlagen zaehlen
# dann wie bisher als Entwuerfe.
function Test-TemplateResults {
    param($J, [string] $Nr)
    if ($null -eq $J) { Add-Warn $Nr 'doctor --json nicht lesbar; Ergebnis der Vorlagen-Abfrage unbekannt'; return }
    $n = 0
    foreach ($a in (Get-Arr $J.accounts)) {
        $t = $a.gmail_templates
        if ($null -eq $t) { continue }
        $n++
        $line = 'Ergebnis ' + [string] $t.result + ', Treffer am Server ' + [int] $t.server_hits + ', geltende Vorlagen ' + [int] $t.templates
        $lab = Get-AccLabel ([string] $a.name)
        if ([string] $t.result -eq 'ok') {
            Add-Check $Nr ($lab + ' (Gmail): Vorlagen am Server abgefragt') $true $line
        } else {
            Add-Warn $Nr ($lab + ' (Gmail): Vorlagen-Abfrage ohne Erfolg (kein FAIL: der Sync laeuft weiter, Vorlagen zaehlen wie bisher als Entwuerfe)') $line
        }
    }
    if ($n -eq 0) { Add-Warn $Nr 'doctor --json nennt bei keinem Konto gmail_templates (erwartet bei jedem Gmail-Konto)' }
}

# Stand der Vorlagen-Abfrage fuer -SelfAccount ($null, wenn es fehlt).
function Get-SelfTemplates {
    $dj = Get-DoctorJson $script:ExeFull
    if ($null -eq $dj.J) { return $null }
    foreach ($a in (Get-Arr $dj.J.accounts)) { if ([string] $a.name -ieq $SelfAccount) { return $a.gmail_templates } }
    return $null
}

# Lokale IDs der Treffer einer Suche im Konto -SelfAccount. Ok nur bei Exit
# 0. Betreffe kommen nie ins Protokoll (nur das Feld id wird gelesen).
function Get-HitIds {
    param([string] $Q)
    $r = Invoke-Pk $script:ExeFull @('search', $Q, '-a', $SelfAccount, '--limit', '50', '--json', '--fields', 'id') -TimeoutSec 600
    $ids = @()
    if ($r.Exit -eq 0) {
        foreach ($line in ($r.Out -split "`r?`n")) {
            $t = $line.Trim()
            if (-not $t.StartsWith('{')) { continue }
            $o = Get-Json $t
            if ($null -ne $o -and $null -ne $o.PSObject.Properties['id']) { $ids += [string] $o.id }
        }
    }
    return New-Object PSObject -Property @{ Ok = ($r.Exit -eq 0); Ids = $ids; Text = ('exit ' + $r.Exit + ', Treffer ' + $ids.Count) }
}

# Hat die Nachricht mindestens einen Empfaenger (To oder Cc)? $null, wenn
# nicht lesbar. Adressen kommen nie ins Protokoll.
function Test-HasRecipient {
    param([string] $Id)
    $r = Invoke-Pk $script:ExeFull @('show', $Id, '--json')
    $j = $null
    if ($r.Exit -eq 0) { $j = Get-Json $r.Out }
    if ($null -eq $j) { return $null }
    $m = $j
    if ($null -ne $j.PSObject.Properties['message']) { $m = $j.message }
    return ((@(Get-Arr $m.to | Where-Object { $_ }).Count + @(Get-Arr $m.cc | Where-Object { $_ }).Count) -gt 0)
}

# Stand der Probe nach einem eigenen sync: alle Nachrichten mit dem
# Kennwort im Entwuerfe-Ordner, davon is:template, davon is:draft, und die
# mit Empfaenger.
function Get-ProbeState {
    param([string] $Word)
    $all = Get-HitIds ('subject:' + $Word + ' in:drafts')
    $tpl = Get-HitIds ('subject:' + $Word + ' is:template')
    $dra = Get-HitIds ('subject:' + $Word + ' is:draft')
    $rec = @()
    foreach ($id in $all.Ids) { if ((Test-HasRecipient $id) -eq $true) { $rec += $id } }
    $t = Get-SelfTemplates
    $res = 'fehlt'
    $hits = -1
    if ($null -ne $t) { $res = [string] $t.result; $hits = [int] $t.server_hits }
    return New-Object PSObject -Property @{ Ok = ($all.Ok -and $tpl.Ok -and $dra.Ok); All = $all.Ids; Template = $tpl.Ids; Draft = $dra.Ids; Recipient = $rec; Result = $res; Hits = $hits;
        Line = ('im Entwuerfe-Ordner ' + $all.Ids.Count + ', is:template ' + $tpl.Ids.Count + ', is:draft ' + $dra.Ids.Count + ', mit Empfaenger ' + $rec.Count + '; Abfrage ' + $res + ', Treffer am Server ' + $hits) }
}

# Laesst jede Minute sync ohne --watch laufen, bis $Done (bekommt den Stand)
# $true liefert oder die Frist endet. Der letzte Stand steht in State.
function Wait-Probe {
    param([string] $Word, [scriptblock] $Done)
    $deadline = (Get-Date).AddMinutes($HandMinutes)
    $runs = 0
    $failed = 0
    $st = $null
    while ($true) {
        $t0 = Get-Date
        $s = Invoke-SyncOnce $script:ExeFull $SelfAccount
        $runs++
        if ($s.Exit -ne 0) { $failed++ }
        $st = Get-ProbeState $Word
        if ($s.Exit -eq 0 -and $st.Ok -and (& $Done $st)) {
            return New-Object PSObject -Property @{ Done = $true; State = $st; Runs = $runs; Failed = $failed }
        }
        if ((Get-Date) -ge $deadline) {
            return New-Object PSObject -Property @{ Done = $false; State = $st; Runs = $runs; Failed = $failed }
        }
        $rest = 60 - ((Get-Date) - $t0).TotalSeconds
        if ($rest -gt 0) { Start-Sleep -Seconds ([int] $rest) }
    }
}

# ---- eine Aufgabe anhalten (wie D19, dort B.6)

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

function Test-AccountToken {
    param([string] $C, [string] $Acc)
    foreach ($t in (Split-CommandLine $C)) { if (([string] $t).Trim("'") -ieq $Acc) { return $true } }
    return $false
}

# Laufende sync-Prozesse (auch --watch, ohne sync request) aus dem Ordner
# von -Exe, die das Konto $Acc syncen (-a <Konto> oder --all).
# $have, nicht $acc: PowerShell unterscheidet Gross und Klein nicht, $acc
# waere der Parameter $Acc (Fehler aus D19: dann zaehlte jeder sync).
# Doppelte Klammern: Get-WatchAccounts liefert die Liste als ein Objekt
# (return , $acc); mit einfachen laege sie verschachtelt in $have.
function Get-OwnSync {
    param([string] $Acc)
    $list = @()
    foreach ($p in @(Get-PkProcesses)) {
        if (-not (Test-OwnPk $p)) { continue }
        $toks = Split-CommandLine ([string] $p.CommandLine)
        $rest = @($toks | Select-Object -Skip 1)
        if (-not ($rest -icontains 'sync') -or ($rest -icontains 'request')) { continue }
        $have = @((Get-WatchAccounts $toks))
        if ($have -contains '*' -or $have -icontains $Acc) { $list += $p }
    }
    return $list
}

# B.1: Aufgaben aus $script:HeldSel anhalten und abschalten (Zeile AUFGABEN
# AUS wie W1), ihre Hilfsskripte fuer das Konto und die sync-Prozesse des
# Kontos beenden; danach darf kein sync fuer das Konto laufen.
function Suspend-AccountTasks {
    param([string] $Nr)
    $names = @($script:HeldSel.Names)
    $script:HeldTasks = $names
    foreach ($tn in $names) {
        $t = Get-ScheduledTask -TaskName $tn -ErrorAction SilentlyContinue
        $script:HeldWas[$tn] = ($null -ne $t -and [string] $t.State -ne 'Disabled')
    }
    $why = 'B.1 haelt die Aufgabe an, die das Konto synct (die Kontosperre gilt je Konto; der einmalige sync scheiterte sonst, weil schon ein sync laeuft)'
    if ($script:HeldSel.All) { $why += '; die Aufgabe synct alle Konten (sync --watch --all): waehrend B.1 ruht der Dauerbetrieb ALLER Konten' }
    foreach ($tn in $names) {
        try { Stop-ScheduledTask -TaskName $tn -ErrorAction SilentlyContinue } catch { }
        try {
            Disable-ScheduledTask -TaskName $tn -ErrorAction Stop | Out-Null
        } catch {
            Add-Check $Nr ((Get-TaskLabel $tn) + ' (Nummer in -Tasks) abschalten') $false (Hide-TaskNames $_.Exception.Message)
        }
    }
    Write-TasksOff $why $names 'das Skript schaltet sie nach B.1 selbst wieder ein (finally; Zeile OK B.1z); steht dort FAIL oder bricht das Skript hart ab, von Hand einschalten: Aufgabenplanung, Aufgabe, Rechtsklick, Aktivieren, dann Ausfuehren'
    $scripts = Get-TaskScripts $names
    $helpers = @(Get-PsProcesses | Where-Object { (Test-TaskScriptProcess $_ $scripts) -and ($script:HeldSel.All -or (Test-AccountToken ([string] $_.CommandLine) $SelfAccount)) })
    foreach ($h in $helpers) { try { Stop-Process -Id $h.ProcessId -Force -ErrorAction Stop } catch { } }
    $deadline = (Get-Date).AddSeconds(20)
    while (@(Get-OwnSync $SelfAccount).Count -gt 0 -and (Get-Date) -lt $deadline) { Start-Sleep -Seconds 2 }
    $killed = 0
    foreach ($p in @(Get-OwnSync $SelfAccount)) { try { Stop-Process -Id $p.ProcessId -Force -ErrorAction Stop; $killed++ } catch { } }
    $deadline = (Get-Date).AddSeconds(30)
    while (@(Get-OwnSync $SelfAccount).Count -gt 0 -and (Get-Date) -lt $deadline) { Start-Sleep -Seconds 2 }
    # Neustart eines Hilfsskripts ausserhalb der Aufgaben abwarten.
    Start-Sleep -Seconds 20
    $left = @(Get-OwnSync $SelfAccount)
    Add-Check $Nr ('Aufgabe des Kontos angehalten (' + $names.Count + ' Aufgabe(n)' + $(if ($script:HeldSel.All) { ', sync --watch --all: alle Konten ruhen' } else { '' }) + '): kein sync fuer -SelfAccount laeuft mehr') ($left.Count -eq 0) ('Hilfsskripte beendet: ' + $helpers.Count + ', sync beendet: ' + $killed + ', noch laufend: ' + $left.Count)
    if ($left.Count -gt 0) { Stop-D24 'das Konto wird noch gesynct (eine weitere Aufgabe oder ein Hilfsskript ausserhalb von -Tasks?)' }
}

# B.1 (finally): Aufgaben aus B.1
# wieder ein und starten; ok, wenn danach ein sync --watch genau mit -Exe
# fuer das Konto laeuft. Sonst Zeile AUFGABEN AUS.
function Resume-AccountTasks {
    param([string] $Nr)
    $names = @($script:HeldTasks)
    if ($names.Count -eq 0) { return $true }
    $err = @()
    foreach ($tn in $names) {
        if ($script:HeldWas.ContainsKey($tn) -and -not $script:HeldWas[$tn]) { continue }
        try {
            Enable-ScheduledTask -TaskName $tn -ErrorAction Stop | Out-Null
            Start-ScheduledTask -TaskName $tn -ErrorAction Stop
        } catch {
            $err += ((Get-TaskLabel $tn) + ': ' + (Hide-TaskNames $_.Exception.Message))
        }
    }
    $deadline = (Get-Date).AddSeconds(90)
    $w = 0
    while ((Get-Date) -lt $deadline) {
        $w = @(Get-OwnWatch | Where-Object { @($_.Accounts) -contains '*' -or @($_.Accounts) -icontains $SelfAccount }).Count
        if ($w -gt 0) { break }
        Start-Sleep -Seconds 3
    }
    $states = @($names | ForEach-Object { (Get-TaskLabel $_) + ' ' + [string] (Get-ScheduledTask -TaskName $_ -ErrorAction SilentlyContinue).State })
    $ok = ($err.Count -eq 0 -and $w -gt 0)
    Add-Check $Nr 'Aufgabe des Kontos wieder eingeschaltet und gestartet: sync --watch genau mit -Exe laeuft wieder fuer -SelfAccount' $ok ('Zustand: ' + ($states -join ', ') + ', sync --watch fuer das Konto: ' + $w + $(if ($err.Count -gt 0) { "`nFehler: " + ($err -join "`n") } else { '' }))
    # Einmal versucht: das Ergebnis steht im Protokoll (bei FAIL mit der
    # Zeile AUFGABEN AUS); kein zweiter Versuch, keine zweite FAIL-Zeile.
    $script:HeldTasks = @()
    if (-not $ok) {
        Write-TasksOff 'B.1: die Aufgabe des Kontos liess sich nicht wieder einschalten, oder ihr sync --watch laeuft nicht' $names 'von Hand einschalten (Aufgabenplanung, Aufgabe, Rechtsklick, Aktivieren, dann Ausfuehren); Claude prueft danach mit Get-ScheduledTask, dass sie Running ist'
    }
    return $ok
}

# ---- B.1 Gmail-Vorlagen (A16, mit Handgriff)

function Invoke-Templates {
    $word = 'Vorlagenprobe' + (Get-Random -Minimum 1000 -Maximum 9999)
    Write-Log ('--- B.1: Gmail-Vorlagen; Kennwort der Probe (Betreff, zum Kopieren): ' + $word)
    $script:HeldSel = Get-AccountTasks $SelfAccount
    Suspend-AccountTasks 'B.1a'
    $s = Invoke-SyncOnce $script:ExeFull $SelfAccount
    $t = Get-SelfTemplates
    $res = '(kein Feld gmail_templates: kein Gmail-Konto?)'
    $hits0 = 0
    if ($null -ne $t) { $res = [string] $t.result; $hits0 = [int] $t.server_hits }
    Add-Check 'B.1b' 'sync ohne --watch fragt die Vorlagen ab (doctor: result ok); sonst ist kein Handgriff noetig' ($s.Exit -eq 0 -and $res -eq 'ok') ('exit ' + $s.Exit + ', Ergebnis ' + $res + ', Treffer am Server ' + $hits0)
    if ($s.Exit -ne 0 -or $res -ne 'ok') { return }

    # Handgriff 1: Vorlage speichern
    Write-Log ('JETZT 1 (Frist ' + $HandMinutes + ' Minuten): in Gmail am Computer eine Vorlage mit dem Betreff ' + $word + ' speichern, OHNE Empfaenger, danach das Fenster mit dem Papierkorb-Symbol verwerfen (abnahme_D24.md Abschnitt 5, Handgriff 1)')
    $w = Wait-Probe $word { param($S) $S.Template.Count -gt 0 }
    $st = $w.State
    if (-not $w.Done) {
        if ($st.Ok -and $st.All.Count -eq 0) {
            Add-Skip 'B.1c' ('Handgriff 1 nicht gesehen (Frist ' + $HandMinutes + ' Minuten): keine Nachricht mit dem Kennwort im Entwuerfe-Ordner. Wiederholen mit -Steps B.1. ' + $st.Line)
        } else {
            Add-Check 'B.1c' 'is:template findet die Probe-Vorlage' $false ($st.Line + "`nLaeufe: " + $w.Runs + ', gescheitert: ' + $w.Failed + "`nBedienfehler moeglich: nur ein Entwurf, nicht als Vorlage gespeichert, oder mit Empfaenger. Sonst: Die Abfrage nennt die Vorlage nicht")
        }
        Write-Log ('AUFRAEUMEN: in Gmail nachsehen, ob eine Vorlage oder ein Entwurf mit dem Betreff ' + $word + ' liegt, und loeschen (abnahme_D24.md Abschnitt 5, Handgriff 3)')
        return
    }
    $tplIds = @($st.Template)
    $hits1 = $st.Hits
    Add-Check 'B.1c' 'is:template findet die Probe-Vorlage' $true ($st.Line + ', Laeufe: ' + $w.Runs)
    $both = @($tplIds | Where-Object { $st.Draft -contains $_ })
    Add-Check 'B.1d' 'is:draft nennt die Probe-Vorlage nicht' ($both.Count -eq 0) $st.Line
    if ($st.Draft.Count -gt 0) { Add-Info 'B.1d' 'daneben liegt noch ein Entwurf mit demselben Betreff (das Fenster wurde nicht verworfen?); kein Fehler' }
    $sh = Invoke-Pk $script:ExeFull @('show', $tplIds[0], '--json')
    Add-Check 'B.1e' 'show --json nennt template true' ($sh.Exit -eq 0 -and $sh.Out -match '"template"\s*:\s*true') ('exit ' + $sh.Exit)

    # Handgriff 2: Entwurf aus der Vorlage
    Write-Log ('JETZT 2 (Frist ' + $HandMinutes + ' Minuten): in Gmail eine neue Mail oeffnen, An: die EIGENE Adresse, die Vorlage ' + $word + ' einfuegen (Betreff pruefen), das Fenster mit dem X schliessen, NICHT senden (abnahme_D24.md Abschnitt 5, Handgriff 2)')
    $w = Wait-Probe $word { param($S) $S.Recipient.Count -gt 0 }
    $st = $w.State
    if (-not $w.Done) {
        Add-Skip 'B.1f' ('Handgriff 2 nicht gesehen (Frist ' + $HandMinutes + ' Minuten): kein Entwurf mit dem Kennwort im Betreff und einem Empfaenger. ' + $st.Line)
    } else {
        $wrong = @($st.Recipient | Where-Object { $st.Template -contains $_ })
        Add-Check 'B.1f' 'der Entwurf aus der Vorlage (mit Empfaenger) ist nicht is:template' ($wrong.Count -eq 0) ($st.Line + ', Laeufe: ' + $w.Runs)
        $notDraft = @($st.Recipient | Where-Object { $st.Draft -notcontains $_ })
        Add-Check 'B.1g' 'is:draft nennt diesen Entwurf' ($notDraft.Count -eq 0) $st.Line
        Add-Info 'B.1h' ('Treffer am Server: vor der Probe ' + $hits0 + ', mit Vorlage ' + $hits1 + ', mit Vorlage und Entwurf ' + $st.Hits + $(if ($st.Hits -gt $hits1) { ' (das Label trifft auch den Entwurf aus der Vorlage; die Pruefung auf Empfaenger faengt das ab)' } else { ' (das Label trifft den Entwurf aus der Vorlage nicht)' }))
    }

    # Handgriff 3: beides loeschen
    Write-Log ('JETZT 3 (Frist ' + $HandMinutes + ' Minuten): in Gmail den Entwurf ' + $word + ' verwerfen und die Vorlage ' + $word + ' loeschen (abnahme_D24.md Abschnitt 5, Handgriff 3)')
    $w = Wait-Probe $word { param($S) $S.All.Count -eq 0 }
    $st = $w.State
    if (-not $w.Done) {
        Add-Skip 'B.1i' ('Handgriff 3 nicht vollstaendig (Frist ' + $HandMinutes + ' Minuten): im Entwuerfe-Ordner liegt noch etwas mit dem Kennwort. ' + $st.Line)
        Write-Log ('AUFRAEUMEN: Entwurf und Vorlage mit dem Betreff ' + $word + ' in Gmail noch loeschen (abnahme_D24.md Abschnitt 5, Handgriff 3)')
        return
    }
    Add-Check 'B.1i' 'nach dem Loeschen findet is:template die Probe-Vorlage nicht mehr' ($st.Template.Count -eq 0) ($st.Line + ', Laeufe: ' + $w.Runs)
    if ($st.Hits -ne $hits0) { Add-Info 'B.1j' ('Treffer am Server nach dem Loeschen: ' + $st.Hits + ', vor der Probe: ' + $hits0) }
}

# ---- B.2 zehn Minuten Betrieb ohne BUSY (A17 Teil 1 und 2; ohne Handgriff)

function Invoke-Busy {
    Write-Log ('--- B.2: ' + $script:BusyMinutes + ' Minuten lang jede Minute eine lesende Operation, waehrend die Sync-Aufgaben laufen; danach die neuen BUSY-Zeilen im Log')
    $from = Get-PkLogLength
    $starts = @()
    foreach ($p in @(Get-PkProcesses)) {
        if (([string] $p.ExecutablePath) -ieq $script:ExeFull -and ([string] $p.CommandLine) -match '(?i)\ssync(\s|$)' -and $null -ne $p.CreationDate) { $starts += $p.CreationDate }
    }
    if ($starts.Count -gt 0) {
        $first = @($starts | Sort-Object)[0]
        Add-Info 'B.2a' ('Sync-Prozesse: ' + $starts.Count + ', der aelteste laeuft seit ' + [int] ((Get-Date) - $first).TotalMinutes + ' Minuten (am besten gleich nach Teil A); zusaetzlich fordert das Skript jetzt fuer alle Konten zugleich einen vollstaendigen Lauf an (sync request)')
    }
    foreach ($acc in $Accounts) { Request-Sync $acc }
    $bad = @()
    $slow = 0.0
    for ($i = 0; $i -lt $script:BusyMinutes; $i++) {
        $t0 = Get-Date
        $r = Invoke-Pk $script:ExeFull @('mailbox', 'list', '-a', $Accounts[$i % $Accounts.Count], '--json') -TimeoutSec 300
        $sec = ((Get-Date) - $t0).TotalSeconds
        if ($sec -gt $slow) { $slow = $sec }
        if ($r.Exit -ne 0) { $bad += ('Aufruf ' + ($i + 1) + ': exit ' + $r.Exit + ' ' + (Get-DenyReason $r)) }
        $rest = 60 - $sec
        if ($rest -gt 0) { Start-Sleep -Seconds ([int] $rest) }
    }
    $log = Read-PkLog $from
    if (-not $log.Ok) { Add-Warn 'B.2' 'Log des Programms nicht lesbar; BUSY-Zeilen nicht gezaehlt'; return }
    $busy = @($log.Lines | Where-Object { $_.Busy })
    $sum = 'Zeilen im Log: ' + $log.Lines.Count + '; lesende Aufrufe: ' + $script:BusyMinutes + ', gescheitert: ' + $bad.Count + ', laengster ' + $slow.ToString('0.0', [System.Globalization.CultureInfo]::InvariantCulture) + ' s'
    if ($busy.Count -eq 0 -and $bad.Count -eq 0) {
        Add-Check 'B.2' 'keine neue BUSY-Zeile im Log und kein gescheiterter Aufruf' $true $sum
        return
    }
    $who = @{}
    foreach ($b in $busy) {
        $k = 'pid ' + $(if ($b.Pid) { $b.Pid } else { '(ohne, rc13 oder aelter)' }) + ', cmd ' + $(if ($b.Cmd) { $b.Cmd } else { '-' }) + ', ' + $(if ($b.Account) { Get-AccLabel $b.Account } else { 'ohne Konto' })
        if ($who.ContainsKey($k)) { $who[$k]++ } else { $who[$k] = 1 }
    }
    $det = $sum
    foreach ($k in @($who.Keys | Sort-Object)) { $det += "`n" + $who[$k] + ' x ' + $k }
    foreach ($x in $bad) { $det += "`n" + $x }
    Add-Warn 'B.2' ('neue BUSY-Zeilen im Log: ' + $busy.Count + ', gescheiterte lesende Aufrufe: ' + $bad.Count + ' (kein FAIL: ein Stau des Datentraegers kann von aussen kommen; Claude sieht im Log die Zeilen "slow write transaction" an)') $det
}

function Invoke-TeilB {
    Write-Log '--- Teil B: B.1 Gmail-Vorlagen (mit Handgriff; haelt nur die Aufgabe von -SelfAccount an), B.2 zehn Minuten Betrieb. Das Skript sendet nichts und legt keinen Entwurf an'
    $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
    Add-Check 'BV.1' ('Programm meldet ' + $ExpectVersion + ' und ' + $ExpectGo) ($v.Exit -eq 0 -and $v.Out -match [regex]::Escape($ExpectVersion) -and (Get-GoVersion $v.Out) -ceq $ExpectGo) $v.Text
    $al = Invoke-Pk $script:ExeFull @('accounts', 'list', '--json')
    $aj = Get-Json $al.Out
    $known = @()
    if ($null -ne $aj -and $null -ne $aj.accounts) { $known = @(Get-Arr $aj.accounts | ForEach-Object { [string] $_.name }) }
    Register-AccountNames $known
    $diff = @($Accounts | Where-Object { $known -notcontains $_ }).Count + @($known | Where-Object { $Accounts -notcontains $_ }).Count
    Add-Check 'BV.2' '-Accounts entspricht genau den konfigurierten Konten' ($Accounts.Count -gt 0 -and $al.Exit -eq 0 -and $diff -eq 0) ('angegeben: ' + $Accounts.Count + ', konfiguriert: ' + $known.Count + ', Abweichungen: ' + $diff + ', exit ' + $al.Exit)
    $w = @(Get-OwnWatch)
    $without = @($Accounts | Where-Object { $acc = $_; @($w | Where-Object { @($_.Accounts) -contains '*' -or @($_.Accounts) -icontains $acc }).Count -eq 0 })
    Add-Check 'BV.3' 'je Konto laeuft ein sync --watch genau mit -Exe' ($Accounts.Count -gt 0 -and $without.Count -eq 0) ('sync --watch: ' + $w.Count + ', Konten ohne: ' + $without.Count)
    if ($Steps -contains 'B.1') {
        $okSelf = ($SelfAccount -and @($known | Where-Object { $_ -ieq $SelfAccount }).Count -eq 1)
        Add-Check 'BV.4' '-SelfAccount ist ein konfiguriertes Konto' $okSelf ('gefunden: ' + $okSelf)
        $sel = Get-AccountTasks $SelfAccount
        Add-Check 'BV.6' '-Tasks nennt die Aufgabe, die -SelfAccount synct (B.1 haelt sie an)' (@($sel.Names).Count -gt 0) ('Aufgaben fuer das Konto: ' + @($sel.Names).Count + $(if ($sel.All) { ' (sync --watch --all: waehrend B.1 ruhen ALLE Konten)' } else { '' }))
    }
    $unknownSteps = @($Steps | Where-Object { @('B.1', 'B.2') -notcontains $_ })
    if ($unknownSteps.Count -gt 0) { Add-Check 'BV.7' '-Steps nennt nur B.1 und B.2' $false ($unknownSteps -join ', ') }
    # K11 (D20): ein stdio-MCP (mcp ohne --http) von vor dem Tausch ist noch
    # das alte Programm. sync --watch zaehlt nicht.
    $ref = Get-SwapReference
    $old = @()
    $nStdio = 0
    foreach ($p in @(Get-PkProcesses | Where-Object { Test-StdioMcp $_ })) {
        $nStdio++
        if ($null -ne $ref -and $null -ne $p.CreationDate -and $p.CreationDate -lt $ref) { $old += [string] $p.ProcessId }
    }
    if ($null -eq $ref) {
        Add-Warn 'BV.5' 'Zeitpunkt des Tauschs nicht bestimmbar; ob die Claude-App neu gestartet wurde, ist nicht geprueft'
    } elseif ($old.Count -gt 0) {
        Add-Warn 'BV.5' ('ein stdio-MCP (mcp ohne --http) laeuft seit vor dem Tausch (PID ' + ($old -join ', ') + ') mit dem alten Programm (rc15; kennt is:template nicht); Claude-App beenden und neu oeffnen (abnahme_D24.md Abschnitt 3)')
    } else {
        Add-Info 'BV.5' ('stdio-MCP-Prozesse: ' + $nStdio + ', davon vor dem Tausch gestartet: 0 (Vergleich mit ' + $ref.ToString('yyyy-MM-dd HH:mm:ss', [System.Globalization.CultureInfo]::InvariantCulture) + ' Ortszeit)')
    }
    if ($script:NFail -gt 0) { Stop-D24 'Voraussetzungen fehlen' }
    if ($Steps -contains 'B.1') {
        try {
            Invoke-Templates
        } finally {
            # Immer, auch nach einem Abbruch: die Aufgabe des Kontos laeuft wieder.
            try { [void] (Resume-AccountTasks 'B.1z') } catch {
                Add-Check 'B.1z' ('Aufgabe des Kontos wieder einschalten: ' + $_.Exception.Message) $false
                Write-TasksOff 'B.1: Wiedereinschalten scheiterte' @($script:HeldTasks) 'von Hand einschalten (Aufgabenplanung, Aufgabe, Rechtsklick, Aktivieren, dann Ausfuehren)'
            }
        }
    } else { Add-Info 'B.1' 'nicht gewaehlt (-Steps)' }
    if ($Steps -contains 'B.2') { Invoke-Busy } else { Add-Info 'B.2' 'nicht gewaehlt (-Steps)' }
    $script:CompleteB = $true
}

# ---------------------------------------------------------------- Rueckweg

# betrieb.md 1.7j: kein Schema-Upgrade (Schema 22), keine neue Herkunft
# einer Aktion, die Konfiguration bleibt, wie sie ist; die Pruefung aus 1.7c (draft_update/draft_discard) bleibt.
function Invoke-Rueckweg {
    Write-Log '--- Rueckweg: altes Programm zurueck (keine Migration in A16, Konfiguration bleibt)'
    Add-Check 'R.0' 'aufgehobenes altes Programm vorhanden (postkauz-rc15.exe)' (Test-Path $OldCopy) '<Ordner des Programms>\postkauz-rc15.exe'
    if (-not (Test-Path $OldCopy)) { Stop-D24 'postkauz-rc15.exe fehlt; nichts geaendert' }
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
    Add-Check 'R.0c' ('postkauz-rc15.exe meldet ' + $OldVersion) ($o.Out -match [regex]::Escape($OldVersion)) $o.Text
    Add-Check 'R.0d' '-Tasks und -Accounts angegeben (Pflicht)' ($Tasks.Count -gt 0 -and $Accounts.Count -gt 0) ('Aufgaben: ' + $Tasks.Count + ', Konten: ' + $Accounts.Count)
    $missingTasks = @($Tasks | Where-Object { $null -eq (Get-ScheduledTask -TaskName $_ -ErrorAction SilentlyContinue) })
    Add-Check 'R.0e' 'jede Aufgabe aus -Tasks vorhanden' ($missingTasks.Count -eq 0) ('Aufgaben: ' + $Tasks.Count + ', nicht gefunden: ' + $missingTasks.Count)
    Test-NoBackupTasks 'R.0f'
    # S3: eine Aufgabe ausserhalb von -Tasks, die postkauz startet und
    # laeuft, haelt das Skript nicht an: vorher abbrechen.
    [void] (Test-NoOutsideRunning 'R.0o' 'vor dem Rueckweg')
    Add-Info 'R.0g' ('[extract] in der Konfiguration: ' + (Test-ExtractInConfig) + ' (bleibt: 0.3.0-rc15 kennt es; D24 aendert die Konfiguration nicht)')
    $tz = Get-TimeZoneKey
    Add-Info 'R.0p' ('[output] time_zone in der Konfiguration: ' + $(if ($tz.Present) { $tz.Value } else { 'nicht gesetzt' }) + ' (rc15 kennt den Schluessel; er bleibt stehen)')
    # K3: vor dem ersten aendernden Schritt accounts list mit dem ALTEN
    # Programm gegen -Accounts (prueft zugleich -DataDir und -Config fuer
    # rc15).
    $al = Invoke-Pk $OldCopy @('accounts', 'list', '--json')
    $aj = Get-Json $al.Out
    $known = @()
    if ($null -ne $aj -and $null -ne $aj.accounts) { $known = @(Get-Arr $aj.accounts | ForEach-Object { [string] $_.name }) }
    Register-AccountNames $known
    $unknown = @($Accounts | Where-Object { $known -notcontains $_ })
    $notGiven = @($known | Where-Object { $Accounts -notcontains $_ })
    Add-Check 'R.0h' 'accounts list mit dem alten Programm (mit -DataDir und -Config) entspricht genau -Accounts' ($al.Exit -eq 0 -and $Accounts.Count -gt 0 -and $unknown.Count -eq 0 -and $notGiven.Count -eq 0) ('exit ' + $al.Exit + ', angegeben: ' + $Accounts.Count + ', konfiguriert: ' + $known.Count + ', nicht konfiguriert: ' + $unknown.Count + ', konfiguriert, aber nicht angegeben: ' + $notGiven.Count)
    Add-Check 'R.0i' 'neues Programm fuer die Pruefung der Aktionen da (postkauz.exe meldet rc16, sonst -NewExe)' ([bool] $checkProg) $(if ($checkProg) { 'ja' } else { 'nein' })
    if ($checkProg) {
        $dj = Get-DoctorJson $checkProg
        if ($null -ne $dj.J) {
            $a = Get-A13Counts $dj.J
            Add-Info 'R.0j' ('gehaltene Entwuerfe: ' + $a.Held + ' (rc15 behandelt sie gleich)') $a.Line
            $dg = Get-DupGroups $dj.J
            Add-Info 'R.0n' ('duplicate_groups vor dem Rueckweg: ' + $dg.Sum + ' (rc15 behandelt sie gleich)') $dg.Line
        } else {
            Add-Warn 'R.0j' ('doctor --json mit dem neuen Programm nicht lesbar (exit ' + $dj.Exit + '); gehaltene Entwuerfe und duplicate_groups nicht gezaehlt')
        }
    }
    $ct2 = Get-CommandTimeout
    Add-Info 'R.0k' ('[imap] command_timeout in der Konfiguration: ' + $(if ($ct2.Present) { $ct2.Value } else { 'nicht gesetzt' }) + ' (nur zur Information; rc15 und rc16 behandeln den Schluessel gleich)')
    if ($script:NFail -gt 0) { Stop-D24 'Rueckweg nicht moeglich; nichts geaendert' }
    # K-d: laufende Sicherung abwarten, bevor Aufgaben angehalten werden.
    if (-not (Wait-NoBackup 'R.0m')) { Stop-D24 'eine Sicherung (postkauz backup) laeuft noch; nichts geaendert' }
    foreach ($tn in $Tasks) { $script:WasEnabled[$tn] = $true }
    $script:Changed = $true
    Stop-Tasks 'R.1'
    if ($script:NFail -gt 0) {
        # W3: nichts getauscht; laeuft rc16 noch an seinem Platz, Aufgaben
        # wieder an (wie Teil A 1.1).
        if ($present) { $script:RestartNew = $true }
        Stop-D24 'es laeuft noch ein postkauz oder ein Hilfsskript (oder eine Aufgabe ausserhalb von -Tasks); nichts getauscht'
    }
    # betrieb.md 1.7c/1.7f: nach dem Anhalten und vor dem Tausch mit dem
    # NEUEN Programm (vollstaendiger sync je Konto, hoechstens drei
    # Durchgaenge).
    if (-not (Clear-DraftActions $checkProg 'R.2')) {
        if ($present) { $script:RestartNew = $true }
        else { $script:KeepTasksOff = $true }
        Stop-D24 'Aktion der Herkunft draft_update/draft_discard bleibt offen; Rueckweg abgebrochen, nichts getauscht (Aufgaben laufen mit dem neuen Programm weiter, betrieb.md 1.7c)'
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
        Stop-D24 'Rueckweg gescheitert; Aufgaben bleiben AUS (von Hand nach abnahme_D24.md Abschnitt 6 weiter)'
    }
    if ($KeepStdioMcp) {
        Add-Info 'R.3c' 'Der stdio-MCP der Claude-App laeuft bis zum naechsten Neustart der App mit dem bisherigen Programm.'
    }
    $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
    $d = Get-Doctor $script:ExeFull
    Add-Check 'R.4' ('altes Programm laeuft mit der Datenbank: ' + $OldVersion + ', database ok, Schema 22') ($v.Out -match [regex]::Escape($OldVersion) -and $d.Database -eq 'ok' -and $d.Schema -eq 22) ($v.Text + "`ndatabase " + $d.Database + ', schema ' + $d.Schema)
    if ($script:NFail -gt 0) {
        $script:KeepTasksOff = $true
        Stop-D24 'R.4 nicht in Ordnung; kein sync, Aufgaben bleiben AUS (von Hand nach abnahme_D24.md Abschnitt 6 weiter)'
    }
    [void] (Invoke-SyncRun $script:ExeFull 'R.5' ('Rueckweg mit ' + $OldVersion))
    if ($script:NFail -gt 0) {
        $script:KeepTasksOff = $true
        Stop-D24 'R.5 nicht in Ordnung; Aufgaben bleiben AUS (von Hand nach abnahme_D24.md Abschnitt 6 weiter)'
    }
    Add-Info 'R.6' 'Fall (betrieb.md 1.7j): ohne Migration (Schema 22), keine neue Herkunft einer Aktion, kein Rueckbau an Datenbank oder Konfiguration. Der Vermerk ueber Gmail-Vorlagen bleibt in der Datenbank, rc15 beachtet ihn nicht: Vorlagen zaehlen wieder als Entwuerfe, is:template ist dort ein Eingabefehler.'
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
    Write-Host ('Abnahme D24: ' + ($missing -join ', ') + ' fehlt (Pflicht, kein Standard; Beispiele: Get-Help ' + $MyInvocation.MyCommand.Path + ' -Examples). Nichts geaendert.')
    exit 2
}
$script:ExeFull = [System.IO.Path]::GetFullPath($Exe)
$dir = Split-Path -Parent $script:ExeFull
$script:ExeDir = $dir
$script:PkLog = Join-Path ([System.IO.Path]::GetFullPath($DataDir)) 'postkauz.log'
if (-not $LogFile) {
    if ($TeilB) { $LogFile = Join-Path $dir 'D24_teilB.txt' } else { $LogFile = Join-Path $dir 'D24_windows.txt' }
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
Register-Path $LogFile '<Protokoll>'
try { Register-Path (Split-Path -Parent ([System.IO.Path]::GetFullPath($LogFile))) '<Ordner des Protokolls>' } catch { }
# K5: Namen vor der ersten Protokollzeile bekannt machen.
Register-TaskNames
Register-AccountNames $Accounts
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
$OldCopy = Join-Path $dir 'postkauz-rc15.exe'
$script:Swapped = $false
$script:Restarted = $false
$mode = 'Teil A, Umstellung'
if ($Rueckweg) { $mode = 'Rueckweg' }
if ($TeilB) { $mode = 'Teil B' }
Write-Log ('=== Abnahme D24 (' + $mode + '), ' + (Get-Date -Format 'yyyy-MM-dd HH:mm:ss') + ' ===')
Write-Log 'Programm: <Programm>; Daten: <Datenordner>; Konfiguration: <Konfiguration> (S4: Pfade stehen im Protokoll nur als Platzhalter, abnahme_D24.md Abschnitt 1)'
$elevated = $false
try { $elevated = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator) } catch { }
Add-Info '0.0' ('PowerShell mit Administratorrechten: ' + $elevated)
Add-Check '0.0a' '-Exe, -DataDir und -Config angegeben und vorhanden (K3: kein Standardwert)' $okDirs ('-Exe vorhanden: ' + (Test-Path -LiteralPath $script:ExeFull -PathType Leaf) + ', -DataDir ist ein Ordner: ' + (Test-Path -LiteralPath $DataDir -PathType Container) + ', -Config ist eine Datei: ' + (Test-Path -LiteralPath $Config -PathType Leaf))

# Fund aus der Abnahme D21: Ohne Administratorrechte scheiterte das
# Abschalten der Aufgaben erst, nachdem die Prozesse schon beendet waren.
# Deshalb vor dem ersten aendernden Schritt; Teil B braucht sie fuer B.1.
$needAdmin = (-not $TeilB -or $Steps -contains 'B.1')
if ($needAdmin) {
    Add-Check '0.0b' 'PowerShell laeuft mit Administratorrechten (IsInRole Administrator; noetig zum Anhalten und Abschalten der Aufgaben)' $elevated $(if ($elevated) { '' } else { 'nichts geaendert; erhoeht neu starten (abnahme_D24.md Abschnitt 3)' })
}

$guard = $false
try {
    if ($needAdmin -and -not $elevated) { Stop-D24 'keine Administratorrechte; nichts geaendert' }
    if (-not $okDirs) { Stop-D24 'Pfade fehlen; nichts geaendert' }
    if ($TeilB) { Invoke-TeilB } elseif ($Rueckweg) { Invoke-Rueckweg } else { Invoke-Umstellung }
} catch {
    $msg = [string] $_.Exception.Message
    if ($msg.StartsWith('D24-ABBRUCH: ')) {
        Write-Log ('Abbruch: ' + $msg.Substring(13))
    } else {
        Add-Check 'X' ('unerwarteter Fehler im Skript: ' + $msg) $false
    }
} finally {
    $guard = Set-CtrlCGuard $true
    if ($guard -and -not $TeilB) { Add-Info 'E.4' 'Strg+C bis zum Ende des Abschlusses abgeschaltet' }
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
            # E.0d (K-b): offene Aktionen draft_update/draft_discard mit rc16
            # ausfuehren (je Konto ein vollstaendiger sync mit
            # Versanderkennung, hoechstens drei Durchgaenge), bevor rc15
            # zurueckkommt (Pruefung aus betrieb.md 1.7c, 1.7e).
            $clear = $true
            if ($script:RanNew -and (Test-Path $script:ExeFull)) { $clear = Clear-DraftActions $script:ExeFull 'E.0d' }
            if (-not $clear) {
                Add-Check 'E.0' 'altes Programm NICHT zurueckgelegt: eine Aktion der Herkunft draft_update/draft_discard bleibt offen; Aufgaben bleiben aus (abnahme_D24.md Abschnitt 8)' $false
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
            Add-Check 'E.1' 'Aufgaben NICHT wieder eingeschaltet: FAIL vor dem Wiedereinschalten oder das richtige Programm liegt nicht sicher an seinem Platz (von Hand nach abnahme_D24.md Abschnitt 6)' $false
            Write-TasksOff $(if ($restoreFailed) { 'das alte Programm liess sich nicht zuruecklegen oder eine Aktion draft_update/draft_discard bleibt offen' } else { 'FAIL vor dem Wiedereinschalten (rc15 bleibt im Ziel oder der Rueckweg scheiterte)' })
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
                        Add-Check 'E.0b' 'Aufgaben nach 4.1 nicht sauber angehalten: altes Programm NICHT zurueckgelegt, Aufgaben bleiben aus (von Hand nach abnahme_D24.md Abschnitt 6)' $false
                        $why41 = '4.1 scheiterte und die Aufgaben liessen sich danach nicht sauber anhalten (E.0b)'
                    } elseif (-not (Clear-DraftActions $script:ExeFull 'E.0d')) {
                        Add-Check 'E.1' 'Aktion der Herkunft draft_update/draft_discard bleibt offen: altes Programm NICHT zurueckgelegt, Aufgaben bleiben aus' $false
                        $why41 = '4.1 scheiterte und eine Aktion draft_update/draft_discard bleibt offen (Pruefung aus betrieb.md 1.7c)'
                    } elseif (Restore-Program $OldCopy 'E.0') {
                        if (-not (Start-Tasks 'E.1' $OldVersion)) { $why41 = '4.1 scheiterte; das alte Programm liegt wieder an seinem Platz, aber das Einschalten der Aufgaben damit (E.1) scheiterte' }
                    } else {
                        Add-Check 'E.1' 'Aufgaben angehalten, altes Programm liess sich nicht zuruecklegen (von Hand nach abnahme_D24.md Abschnitt 6)' $false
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
        # W1 (D20): erst nach 4.1, vor der Schlusszeile. Ein FAIL in 4.2
        # tauscht nicht zurueck (der Dauerbetrieb laeuft mit rc16).
        if ($script:Started41) { Invoke-LogCheck }
        if ($script:Started41) { Invoke-B1Stock } else { Add-Skip '3.1i' 'Aufgaben nicht wieder an (4.1 lief nicht oder scheiterte): Zaehlung aus dem Bestand entfaellt' }
    }
    if ($umst) {
        if (-not $script:Changed) { Write-Log 'Ergebnis: nichts geaendert (Teil 1 nicht begonnen: keine Aufgabe angehalten, kein Programm getauscht, keine Sicherung)' }
        $cur = Get-ProgramVersion $script:ExeFull
        if (-not $cur) { $cur = '(fehlt oder meldet keine Version)' }
        $keep = 'fehlt'
        if (Test-Path $OldCopy) { $keep = (Get-ProgramVersion $OldCopy) }
        Write-Log ('Stand: <Programm> meldet ' + $cur + '; postkauz-rc15.exe: ' + $keep)
    }
    Write-Log ''
    if ($script:Fails.Count -gt 0) { Write-Log ('Fehlgeschlagen: ' + ($script:Fails -join '; ')) }
    if ($script:LogBroken) { try { Write-Host 'ACHTUNG: Das Protokoll liess sich nicht vollstaendig schreiben (Datentraeger voll oder gesperrt).' } catch { } }
    Write-Log ('D24: ' + $script:NOk + ' OK, ' + $script:NFail + ' FAIL, ' + $script:NWarn + ' WARN, ' + $script:NSkip + ' SKIP')
    if ($guard) { [void] (Set-CtrlCGuard $false) }
}
if ($script:NFail -gt 0) { exit 1 }
exit 0
