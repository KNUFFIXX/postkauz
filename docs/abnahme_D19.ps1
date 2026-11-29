<#
.SYNOPSIS
    Abnahme D19 (PostKauz, Auftrag A13 "Vorlagedatum, Fotos, Verlauf im
    Papierkorb, Watchdog beim Schreiben"): Umstellung des Dauerbetriebs von
    0.3.0-rc10 auf 0.3.0-rc11 mit zwei vollstaendigen Laeufen und Rueckweg
    (Teil A) und Proben zu Vorlagedatum, Fotos, Verlauf im Papierkorb,
    zurueckgeholten Kopien und grossen Entwuerfen (Teil B).

.DESCRIPTION
    Laeuft auf dem Buero-PC (Windows 11, Windows PowerShell 5.1) am
    Live-Datenverzeichnis des Dauerbetriebs, ohne Go und ohne Docker.
    Anleitung: docs/abnahme_D19.md. Claude fuehrt das Skript aus.
    Muster: abnahme_D18.ps1 (Tausch, zwei Laeufe, Rueckweg, Teil B ueber den
    MCP-Server, W1 bis W3); D18 bleibt als Protokoll unveraendert. Neu: K-a
    bis K-f aus der Gegenpruefung des Skripts D17 und N1, N2, N4, N5, N7 aus
    der Nachpruefung von A12 (abnahme_D19.md, Abschnitt 9).

    Konfiguration: D19 aendert sie nicht ([extract] aus D18 und
    [imap] command_timeout = "3m" bleiben bis nach der Abnahme). Die einzige
    temporaere Konfiguration ist die Kopie in B.6: NEBEN config.toml (Name
    mit GUID, in finally geloescht), gleich bis auf die fehlende Zeile
    [imap] command_timeout.

    PATH: Alle Aufrufe laufen mit dem PATH der geplanten Aufgaben (Machine
    und User aus der Registry), wie D18.

    Teil A "Umstellung" (Standard):
      Teil 0  Voraussetzungen (aendert nichts): wie D18 ohne -PdfToText;
              Zaehler nur aus doctor --json (K-a; attach list nur fuer
              -ExtractMessages); gehaltene Entwuerfe, zurueckgeholte Kopien,
              [imap] command_timeout, Audit seit -AuditSince (Entwuerfe mit
              Aufraeum-Aktion draft_update, davon spaeter sent_by_human bzw.
              copy_gone).
      Teil 1  Mit rc10: laufende Sicherung abwarten (K-d), Aufgaben anhalten
              und abschalten, doctor vorher, offene Entwuerfe, Marke im
              Audit, Sicherung nur mit -BackupTo.
      Teil 2  Programm tauschen (altes als postkauz-rc10.exe); doctor
              nachher: Schema 22, keine neue Warnung, pdftotext.probe.
      Teil 3  ZWEI vollstaendige Laeufe mit rc11. Nach dem ersten: Zaehler
              aus doctor (extract_failed, drafts_held, drafts_hold_overdue,
              draft_copies_restored), taken_over/missing/moved, je Konto
              has:photo und has:attachment.
      Teil 4  Aufgaben wieder an, nur ohne FAIL. Sonst kommt rc10 zurueck
              (E.0); W1/N5: bleiben Aufgaben aus, sagt eine Zeile
              "AUFGABEN AUS: ..." welche und warum.

    Teil B (-TeilB -SelfAccount <konto> -AgentKeyFile <datei> -Tasks ...,
    nach Teil A, nichts wird gesendet). Reihenfolge: B.6, B.1 (Start), B.2,
    B.3, B.4, B.1 (Abschluss), B.5 (nur mit -Steps B.5), B.9 (finally):
      B.6  grosser Entwurf (-BigMB) mit der Standard-Schweigefrist: die
           Aufgabe des Kontos ruht kurz (Zeile AUFGABEN AUS), ein einmaliger
           sync mit der Kopie der Konfiguration ohne command_timeout legt
           ihn ab, keine Meldung des Watchdogs, nie taken_over; danach die
           Aufgabe wieder an (vor B.1).
      B.1  Entwurf mit hold_until = jetzt + 10 min: remote held, nach einem
           vollstaendigen Lauf keine Kopie; Abschluss nach B.4: Audit
           drafts.hold_released mit Ausgang pushed hoechstens 12 min nach
           hold_until, Kopie im Entwuerfe-Ordner.
      B.2  Ablehnungsprobe: hold_until in der Vergangenheit ->
           invalid_input; an einem abgelegten Entwurf -> copy_in_drafts,
           nichts geaendert; dann verworfen.
      B.3  (Mensch) -PhotoMessage: has_photos, has:photo, image je Anhang,
           has_attachments unveraendert; optional -LogoMessage.
      B.4  Handgriffe im Webmail: Mail an sich selbst in den Papierkorb,
           Antwort-Entwurf -> Warnung und thread_in_trash; Aenderung ->
           fruehere Kopie in den Papierkorb; Konversation zurueck in den
           Posteingang -> Kopie restored, nach einem weiteren Lauf noch da,
           Warnung weg.
      B.5  (optional) Antwort im Webmail senden: Messung fuer B5, nur INFO.
      B.9  in finally (K-c): offene Probe-Entwuerfe verwerfen, auch
           gehaltene und missing; bei totem MCP oder [delete] agent_may =
           none als Mensch an der CLI (draft discard <id>); Liste immer im
           Protokoll.

    Start: im Hintergrund (Start-Process, Protokoll mitlesen mit
    Get-Content -Wait), nicht synchron; abnahme_D19.md Abschnitte 3, 5, 6.

    Modus "Rueckweg" (-Rueckweg): wie D18 nach betrieb.md 1.7e: R.0j nennt
      gehaltene Entwuerfe (das alte Programm legt sie beim ersten Lauf ab),
      R.0k ob [imap] command_timeout gesetzt ist (rc10 braucht fuer grosse
      Entwuerfe etwa 3 min), R.2 keine Aktion draft_update/draft_discard
      offen; W3: FAIL in R.1 (nichts getauscht) -> Aufgaben wieder an, wenn
      rc11 noch an seinem Platz liegt.

    Jede Pruefung ist eine Zeile "OK <Nr> ...", "FAIL <Nr> ...", "WARN
    <Nr> ...", "INFO <Nr> ..." oder "SKIP <Nr> ...". Betreff, Adressen,
    Mailtext, Ordnernamen, Dateinamen, Schluessel, Konto- und Aufgabennamen
    stehen nie im Protokoll (Konten als "Konto <n>", Aufgaben als "Aufgabe
    <n>"; W2: in jedem Modus werden alle Konten aus accounts list vor der
    ersten Protokollzeile maskiert). Letzte Zeile: "D19: <n> OK, <m> FAIL,
    <w> WARN, <s> SKIP". Exit 0 nur ohne FAIL.

.PARAMETER Exe
    Pflicht: das Programm des Dauerbetriebs (postkauz.exe). Kein Standard.

.PARAMETER NewExe
    Teil A: das neue Programm (postkauz-windows-amd64.exe, Build
    0.3.0-rc11); daneben SHA256SUMS. Rueckweg, optional: rc11 fuer die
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
    Teil A, Rueckweg und Teil B (B.6), Pflicht: alle geplanten Aufgaben, die
    PostKauz dauerhaft betreiben (sync --watch, mcp --http, audit export),
    mit Komma. NICHT die Sicherungsaufgabe.

.PARAMETER ExpectSha256
    SHA-256 der neuen Programmdatei (CHANGELOG, Abschnitt 0.3.0-rc11).

.PARAMETER ExpectVersion
    Version des neuen Programms (Standard 0.3.0-rc11).

.PARAMETER OldVersion
    Version des alten Programms (Standard 0.3.0-rc10). Lesetest: 0.0.0-probe.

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
    Teil B, Pflicht fuer B.1, B.2, B.4, B.5 und B.6: Datei mit dem
    API-Schluessel eines Agenten (pk_key_...). Nie im Protokoll.

.PARAMETER PhotoMessage
    Teil B, B.3: lokale ID einer Mail aus der Gmail-App mit Foto.

.PARAMETER LogoMessage
    Teil B, B.3, optional: lokale ID einer Mail, die nur ein Signatur-Logo
    hat.

.PARAMETER Steps
    Teil B, optional: nur diese Schritte (Standard B.6,B.1,B.2,B.3,B.4; B.5
    nur, wenn hier genannt). Die Reihenfolge legt das Skript fest.

.PARAMETER BigMB
    Teil B, B.6: Groesse des erzeugten Anhangs in MB (Standard 11).

.PARAMETER AuditSince
    Teil A: Beginn der Zaehlung im Audit (Standard 2026-11-24, Beginn von
    A11 im Dauerbetrieb).

.PARAMETER ExtractMessages
    Teil A, optional: lokale Nachrichten-IDs (mit Komma), deren Anhaenge
    aus dem Betrieb als gescheitert bekannt sind (attach list nur fuer
    diese, K-a).

.PARAMETER WaitBackupMinutes
    Teil A und Rueckweg: so lange auf eine laufende Sicherung warten, bevor
    Aufgaben angehalten werden (Standard 30; K-d).

.PARAMETER WaitPushMinutes
    Teil B: Frist fuer das Ablegen einer Kopie (Standard 12).

.PARAMETER WaitCleanupMinutes
    Teil B: Frist fuer die Papierkorb-Aktion (Standard 2).

.PARAMETER WaitRunMinutes
    Teil B: Frist fuer einen weiteren vollstaendigen Lauf (Standard 10,
    hoechstens 5 Minuten bis zum Lauf ueber alle Ordner).

.PARAMETER WaitEditMinutes
    Teil B: Frist fuer einen Handgriff samt Lauf (Standard 20).

.PARAMETER LogFile
    Protokolldatei. Standard: D19_windows.txt (Teil B: D19_teilB.txt) neben
    dem Programm. Fuer den Lesetest eine eigene Datei angeben.

.EXAMPLE
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D19.ps1 -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe <Ablage>\postkauz-windows-amd64.exe -ExpectSha256 <sha256> -Accounts <konto1>,<konto2> -Tasks "<Aufgabe 1>,<Aufgabe 2>" -KeepStdioMcp -BackupTo '<Sicherungsordner>'

.EXAMPLE
    Lesetest vor dem Tausch (aendert nichts; erwartet nur 0.4 und E.2 als FAIL):
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D19.ps1 -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe <Ablage>\postkauz-windows-amd64.exe -ExpectSha256 <sha256> -Accounts <konto1>,<konto2> -Tasks "<Aufgabe 1>,<Aufgabe 2>" -KeepStdioMcp -OldVersion 0.0.0-probe -LogFile <Ablage>\D19_lesetest.txt

.EXAMPLE
    Rueckweg:
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D19.ps1 -Rueckweg -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -NewExe <Ablage>\postkauz-windows-amd64.exe -Accounts <konto1>,<konto2> -Tasks "<Aufgabe 1>,<Aufgabe 2>" -KeepStdioMcp

.EXAMPLE
    Teil B:
    powershell.exe -NoProfile -ExecutionPolicy Bypass -File <Ablage>\abnahme_D19.ps1 -TeilB -Exe '<Ordner des Programms>\postkauz.exe' -DataDir '<Datenordner>' -Config '<Datenordner>\config.toml' -SelfAccount <eigenes Konto> -AgentKeyFile '<Datei mit dem Agentenschluessel>' -Tasks "<Aufgabe 1>,<Aufgabe 2>" -PhotoMessage <id>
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
    [string] $ExpectVersion = '0.3.0-rc11',
    [string] $OldVersion = '0.3.0-rc10',
    [switch] $Rueckweg,
    [switch] $KeepStdioMcp,
    [switch] $TeilB,
    [string] $SelfAccount = '',
    [string] $SelfAddress = '',
    [string] $AgentKeyFile = '',
    [string] $PhotoMessage = '',
    [string] $LogoMessage = '',
    [string[]] $Steps = @(),
    [int] $BigMB = 11,
    [string] $AuditSince = '2026-11-24',
    [string[]] $ExtractMessages = @(),
    [int] $WaitBackupMinutes = 30,
    [int] $WaitPushMinutes = 12,
    [int] $WaitCleanupMinutes = 2,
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
# B.5 nur, wenn ausdruecklich genannt (A13 Teil 5).
if ($Steps.Count -eq 0) { $Steps = @('B.6', 'B.1', 'B.2', 'B.3', 'B.4') }
$SelfAccount = $SelfAccount.Trim()
$PhotoMessage = $PhotoMessage.Trim()
$LogoMessage = $LogoMessage.Trim()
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
# Zeitgrenze der Marke im Audit (D18: $script:AuditSince; umbenannt, weil
# -AuditSince jetzt ein Parameter ist).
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
# Teil B
$script:AgentTrash = $false
$script:DeleteAgentMay = '(unbekannt)'
$script:B1Draft = ''
$script:B1Until = $null
$script:B4Draft = ''
$script:B4Restored = $false
$script:B6Draft = ''
$script:B6Sel = @()
$script:B6Tasks = @()
$script:B6Was = @{}
$script:B6ResumeFailed = $false
$script:StepsDone = $false
# B.1: Vorlagedatum jetzt + so viele Minuten (A13 Teil 5).
$script:HoldMinutes = 10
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

# Das Zeichen vor dem Text ($Tag: "OK 1.2 " usw.) wird nicht maskiert, damit
# ein Konto namens "ok" oder "info" die Zeile nicht unkenntlich macht.
function Write-Log {
    param([string] $Text, [string] $Tag = '')
    $t = $Tag + (Format-Labels (Hide-Names (Hide-Secrets $Text)))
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
    if ($Ok) { $script:NOk++; $tag = 'OK' } else { $script:NFail++; $tag = 'FAIL'; $script:Fails.Add($Nr + ' ' + (Hide-Names (Hide-Secrets $Desc))) }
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

function Stop-D19 {
    param([string] $Why)
    throw ('D19-ABBRUCH: ' + $Why)
}

# ---- Prozesse und Aufgaben (K1)

# Alle Prozesse des Programms (auch umbenannte: postkauz-rc10.exe). Ein
# Fehler von Get-CimInstance ist ein Fehler, nicht "0 Prozesse".
function Get-PkProcesses {
    try {
        return @(Get-CimInstance Win32_Process -Filter "Name LIKE 'postkauz%'" -OperationTimeoutSec 15 -ErrorAction Stop)
    } catch {
        throw ('D19-ABBRUCH: Prozessliste nicht lesbar (Get-CimInstance): ' + $_.Exception.Message)
    }
}

function Get-PsProcesses {
    try {
        return @(Get-CimInstance Win32_Process -Filter "Name = 'powershell.exe' OR Name = 'pwsh.exe'" -OperationTimeoutSec 15 -ErrorAction Stop |
            Where-Object { $_.ProcessId -ne $PID })
    } catch {
        throw ('D19-ABBRUCH: Prozessliste nicht lesbar (Get-CimInstance): ' + $_.Exception.Message)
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

# K1: Aufgaben anhalten und abschalten; JEDES PowerShell beenden, dessen
# Skript in einer Aktion einer Aufgabe aus -Tasks steht (nicht nur
# run-sync-watch.ps1, auch die Huelle der Aufgabe fuer mcp --http);
# danach postkauz.exe (sync, --http, audit) aus dem Ordner von -Exe; dann
# pruefen, dass kein postkauz-Prozess mehr laeuft (ausser dem stdio-MCP
# mit -KeepStdioMcp) und nach 75 s keiner neu gestartet ist.
function Stop-Tasks {
    param([string] $Nr)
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
    $helpers = @(Get-HelperProcesses $scripts)
    $otherPs = @(Get-PsProcesses | Where-Object { ([string] $_.CommandLine) -match '(?i)run-?sync-?watch\.ps1' -and -not ((Test-TaskScriptProcess $_ $scripts) -or (Test-OwnHelper $_)) })
    foreach ($h in $helpers) { try { Stop-Process -Id $h.ProcessId -Force -ErrorAction Stop } catch { } }
    $isService = { param($P) ([string] $P.CommandLine) -match '(?i)\s(sync|audit)(\s|$)|--http' }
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

# Aufgaben aus -Tasks wieder einschalten und (ausser audit export) starten
# (wie D16): nach 20 s noch Running, je Konto ein sync --watch genau mit
# -Exe, das $Version meldet.
function Start-Tasks {
    param([string] $Nr, [string] $Version)
    $hint = 'Claude-App danach wieder starten'
    if ($KeepStdioMcp) { $hint = 'Claude-App nach D19 neu starten, damit ihr MCP das aktuelle Programm nimmt' }
    $all = $true
    $todo = @()
    foreach ($tn in $Tasks) {
        if ($null -eq (Get-ScheduledTask -TaskName $tn -ErrorAction SilentlyContinue)) { continue }
        if ($script:WasEnabled.ContainsKey($tn) -and -not $script:WasEnabled[$tn]) { continue }
        $err = ''
        try {
            Enable-ScheduledTask -TaskName $tn -ErrorAction Stop | Out-Null
            if (-not (Test-AuditTask $tn)) { Start-ScheduledTask -TaskName $tn -ErrorAction Stop }
        } catch { $err = Hide-TaskNames $_.Exception.Message }
        $todo += New-Object PSObject -Property @{ Name = $tn; Err = $err }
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

function Get-NewCopyName { return (Get-FreeName 'postkauz-rc11') }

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
    # D19 fasst die Konfiguration nicht an (rc10 kennt [extract]); N7: je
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
# cleanup_actions/cleanup_copies, ausgefuehrte Aktionen, Auszuege).
function Invoke-SyncOnce {
    param([string] $Prog, [string] $Acc)
    $s = Invoke-Pk $Prog @('sync', '-a', $Acc, '--json') -TimeoutSec 3600
    $j = Get-Json $s.Out
    $line = 'exit ' + $s.Exit + ', stderr ' + (Get-LineCount $s.Err) + ' Zeilen'
    $ca = 0; $cc = 0
    if ($null -ne $j) {
        $line += ', neu ' + $j.new + ', Fehler ' + $j.errors
        $dc = $j.draft_check
        if ($null -ne $dc) {
            $ca = [int] $dc.cleanup_actions
            $cc = [int] $dc.cleanup_copies
            $line += ', sent_by_message_id ' + [int] $dc.sent_by_message_id + ', sent_by_fallback ' + [int] $dc.sent_by_fallback +
                ', sent_by_thread ' + [int] $dc.sent_by_thread + ', sent_by_subject ' + [int] $dc.sent_by_subject +
                ', replaced_in_thread ' + [int] $dc.replaced_in_thread + ', copy_gone ' + [int] $dc.copy_gone +
                ', missing ' + [int] $dc.missing + ', taken_over ' + [int] $dc.taken_over +
                ', scheduled ' + [int] $dc.scheduled + ', sent_by_scheduled ' + [int] $dc.sent_by_scheduled +
                ', cleanup_actions ' + $ca + ', cleanup_copies ' + $cc
        }
        if ($null -ne $j.actions) {
            $line += ', Aktionen ausgefuehrt ' + [int] $j.actions.actions + ' (ok ' + [int] $j.actions.ok + ', failed ' + [int] $j.actions.failed + ', stale ' + [int] $j.actions.stale + ')'
        }
        if ($null -ne $j.attachments_extracted) { $line += ', Auszuege ' + [int] $j.attachments_extracted }
    }
    $clean = ($s.Exit -eq 0 -and $null -ne $j -and [int] $j.errors -eq 0)
    return New-Object PSObject -Property @{ Exit = $s.Exit; Json = $j; Line = $line; Clean = $clean; CleanupActions = $ca; CleanupCopies = $cc }
}

# sync je Konto (ein vollstaendiger Lauf); ein Fehler ist nur WARN, wenn
# ein sofortiger zweiter Versuch ohne Fehler endet. Liefert die Summe der
# im Nachlauf angelegten Aktionen und Kopien.
function Invoke-SyncRun {
    param([string] $Prog, [string] $Nr, [string] $Label)
    $sumA = 0; $sumC = 0
    foreach ($acc in $Accounts) {
        $r = Invoke-SyncOnce $Prog $acc
        if (-not $r.Clean) {
            $again = Invoke-SyncOnce $Prog $acc
            if ($again.Clean) {
                Add-Warn $Nr ((Get-AccLabel $acc) + ': sync (' + $Label + '): erster Versuch mit Fehler, sofortige Wiederholung ohne Fehler (voruebergehend)') ("erster Versuch: " + $r.Line + "`nWiederholung: " + $again.Line)
            } else {
                Add-Check $Nr ((Get-AccLabel $acc) + ': sync (' + $Label + '): Exit 0 und errors 0 (auch die Wiederholung scheiterte)') $false ("erster Versuch: " + $r.Line + "`nWiederholung: " + $again.Line)
            }
            $sumA += $r.CleanupActions + $again.CleanupActions; $sumC += $r.CleanupCopies + $again.CleanupCopies
            continue
        }
        Add-Check $Nr ((Get-AccLabel $acc) + ': sync (' + $Label + '): Exit 0 und errors 0') $true $r.Line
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
    $foreign = @($cr.Reasons.Keys | Where-Object { $beforeIds -notcontains $_ } | ForEach-Object { [int64] $_ })
    $sent = @(); $withAdded = @(); $bySched = @(); $replaced = @(); $gone = @(); $superseded = @(); $discarded = @(); $odd = @(); $lines = @()
    foreach ($f in $foreign) { $lines += ('draft ' + $f + ': vorher nicht offen, Grund ' + $cr.Reasons[$f]) }
    foreach ($c in $closed) {
        $r = $c.Reason
        $shown = $r
        if (-not $shown) { $shown = '(kein Audit-Eintrag des Systems)' }
        $line = 'draft ' + $c.Id + ': ' + $c.Status + ', Grund ' + $shown
        if ($c.Added -gt 0) { $line += ', recipients_added ' + $c.Added }
        $lines += $line
        if ($c.Status -eq 'sent_by_human' -and @('message_id', 'fallback', 'thread', 'subject', 'scheduled') -contains $r) {
            $sent += $c.Id
            if ($c.Added -gt 0) { $withAdded += $c.Id }
            if ($r -eq 'scheduled') { $bySched += $c.Id }
        }
        elseif ($c.Status -eq 'abandoned' -and $r -eq 'replaced') { $replaced += $c.Id }
        elseif ($c.Status -eq 'abandoned' -and $r -eq 'copy_gone') { $gone += $c.Id }
        elseif ($c.Status -eq 'abandoned' -and $r -eq 'superseded_by_draft') { $superseded += $c.Id }
        elseif ($c.Status -eq 'abandoned' -and $r -eq 'discarded') { $discarded += $c.Id }
        else { $odd += $c.Id }
    }
    return New-Object PSObject -Property @{ After = $after; AuditOk = $cr.Ok; Closed = $closed; Vanished = $vanished; Sent = $sent;
        WithAdded = $withAdded; BySched = $bySched; Replaced = $replaced; Gone = $gone; Superseded = $superseded; Discarded = $discarded; Odd = $odd; Foreign = $foreign; Lines = $lines }
}

function Test-Closed {
    param([string] $Nr, [string] $Label)
    $g = Get-Closed $script:ExeFull
    $ok = ($g.After.Exit -eq 0 -and $g.After.Parsed -and $g.After.List.Count -lt 500 -and $g.AuditOk -and $g.Odd.Count -eq 0 -and
        $g.Vanished.Count -eq 0 -and $g.Foreign.Count -eq 0)
    Add-Check $Nr ('nach dem ' + $Label + ': alle seit der Marke geschlossenen Entwuerfe mit Grund aus dem Audit (' + $g.Closed.Count + ')') $ok ((@($g.Lines) -join "`n") + "`nohne passenden Grund: " + (Format-Ids $g.Odd) + "`nvorher offen, jetzt weder offen noch geschlossen lesbar: " + (Format-Ids $g.Vanished) + "`nim Audit, aber vorher nicht offen: " + (Format-Ids $g.Foreign))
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

# A11 Teil 1 (c): [draft] previous_copies (rc10 und rc11 kennen ihn). Jede
# nicht auskommentierte Zeile previous_copies = ... zaehlt, gleich in
# welchem Abschnitt; Teil B verlangt einen anderen Wert als keep (BV.6).
function Test-PreviousCopiesKey {
    return ((Get-ConfigText) -match '(?m)^\s*previous_copies\s*=')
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

function Format-Action {
    param($A)
    if ($null -eq $A) { return 'action show liefert nichts' }
    $res = @{}
    foreach ($t in (Get-Arr $A.targets)) {
        $k = [string] $t.result
        if (-not $k) { $k = '(offen)' }
        if ($res.ContainsKey($k)) { $res[$k]++ } else { $res[$k] = 1 }
    }
    $rs = (@($res.Keys | Sort-Object | ForEach-Object { $_ + ' ' + $res[$_] }) -join ', ')
    if (-not $rs) { $rs = '(keine Ziele gelesen)' }
    return ('Aktion ' + [string] $A.id + ': kind ' + [string] $A.kind + ', state ' + [string] $A.state + ', source ' + [string] $A.source + ', draft_id ' + [string] $A.draft_id + ', Ziele ' + @(Get-Arr $A.targets).Count + ' (' + $rs + ')')
}

# Wartet bis $Minutes, bis die Aktion $Id abgeschlossen ist (done,
# partial, failed, rejected, expired). Liefert das letzte action show.
function Wait-ActionDone {
    param([string] $Id, [double] $Minutes)
    $deadline = (Get-Date).AddMinutes($Minutes)
    $a = $null
    while ($true) {
        $a = Get-ActionView $script:ExeFull $Id
        if ($null -ne $a -and @('done', 'partial', 'failed', 'rejected', 'expired') -contains [string] $a.state) { break }
        if ((Get-Date) -ge $deadline) { break }
        Start-Sleep -Seconds 5
    }
    return $a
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
# Liefert $true, wenn keine mehr offen ist.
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
    for ($round = 1; $round -le 3; $round++) {
        foreach ($acc in $Accounts) {
            $s = Invoke-SyncOnce $Prog $acc
            Add-Info ($Nr + 'a') ((Get-AccLabel $acc) + ': vollstaendiger sync mit dem neuen Programm (Durchgang ' + $round + ' von hoechstens 3)') $s.Line
        }
        $g2 = Get-OpenDraftActions $Prog
        if (-not $g2.Ok) {
            Add-Check ($Nr + 'b') 'offene Aktionen nach dem sync lesbar' $false ('exit ' + $g2.Exit)
            return $false
        }
        if ($g2.Draft.Count -eq 0) {
            Add-Check ($Nr + 'b') ('nach dem sync: keine Aktion der Herkunft draft_update oder draft_discard mehr offen (Durchgang ' + $round + ')') $true
            return $true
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
# offenem Entwurf draft show (remote_previous_uids: seit A11, also mit rc10
# und rc11, nur die laut Spiegel noch im Entwuerfe-Ordner).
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
# und prueft danach die Entwuerfe samt Nachlauf. Die Ablage spiegelt seit
# rc10 nur den Entwuerfe-Ordner, IDLE nur den Posteingang; deshalb zaehlt
# erst, wenn JEDER bisher gespiegelte Ordner des Kontos nach dem Beginn
# des Wartens neu gespiegelt ist, und danach 60 s fuer die Pruefung der
# Entwuerfe nach dem letzten Ordner. sync request ohne Ordner am Anfang
# und alle 4 Minuten. Liefert Ok und Why.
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
                return New-Object PSObject -Property @{ Ok = $true; Why = ('vollstaendiger Lauf: alle ' + $ids.Count + ' Ordner nach ' + (Format-At $t0) + ' gespiegelt (letzter ' + (Format-At $tmax) + '), danach 60 s fuer die Pruefung der Entwuerfe') }
            }
        }
        if (((Get-Date) - $lastRequest).TotalSeconds -ge 240) { Request-Sync $Acc; $lastRequest = Get-Date }
    }
    return New-Object PSObject -Property @{ Ok = $false; Why = ('kein vollstaendiger Lauf in ' + $Minutes + ' Minuten erkennbar: ' + $missing + ' von ' + $ids.Count + ' Ordnern seit ' + (Format-At $t0) + ' nicht neu gespiegelt') }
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


# policy_version aus doctor --json ($Prog mit gueltiger Konfiguration;
# -1 ohne Programm oder unlesbar).
function Get-PolicyVersion {
    param([string] $Prog)
    if (-not $Prog -or -not (Test-Path -LiteralPath $Prog)) { return [int64] -1 }
    $j = Get-Json (Invoke-Pk $Prog @('doctor', '--json')).Out
    if ($null -eq $j -or $null -eq $j.policy_version) { return [int64] -1 }
    return [int64] $j.policy_version
}

# doctor --json (seit rc10 mit pdftotext und den Zaehlern aus A12).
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

# extract_failed je Konto aus doctor --json (rc10 und rc11; K-a).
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



# ---------------------------------------------------------------- neu in D19

# ---- W1/N5: klare Zeile, wenn Aufgaben aus bleiben

# Schreibt "AUFGABEN AUS: <Aufgaben mit Zustand>. Grund: ... Default ...".
# $Names: nur diese Aufgaben (B.6), sonst alle aus -Tasks. N5: jeder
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
            $def = 'nicht von Hand einschalten; Claude meldet den Stand (postkauz.exe meldet ' + $cur + '), der Betreiber entscheidet: Rueckweg von Hand nach abnahme_D19.md Abschnitt 6 fertig machen (postkauz-rc10.exe an seinen Platz, doctor, Aufgaben an) oder rc11 behalten (Aufgaben mit postkauz.exe einschalten)'
        } else {
            $def = 'nicht von Hand einschalten; Claude meldet den Stand (postkauz.exe meldet ' + $cur + '), der Betreiber entscheidet, ob rc11 bleibt (Aufgaben mit postkauz.exe einschalten) oder der Rueckweg laeuft (-Rueckweg)'
        }
    }
    Write-Log ('AUFGABEN AUS: ' + ($labels -join ', ') + '. Grund: ' + $Why + '. Default (abnahme_D19.md Abschnitt 8): ' + $def + '.')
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

# ---- Konfiguration (nur lesen; einzige Kopie in B.6)

function Test-ExtractInConfig {
    try { return ([System.IO.File]::ReadAllText($Config) -match '(?m)^\s*\[extract\]\s*(#.*)?$') } catch { return $false }
}

function Get-PreviousCopiesValue {
    $m = [regex]::Match((Get-ConfigText), '(?m)^\s*previous_copies\s*=\s*["'']?([A-Za-z_]+)')
    if ($m.Success) { return $m.Groups[1].Value.ToLowerInvariant() }
    return ''
}

# [imap] command_timeout: Zeile in der Tabelle [imap] (Present, Value,
# Index der Zeile in config.toml).
function Get-CommandTimeout {
    $res = New-Object PSObject -Property @{ Present = $false; Value = ''; Index = -1 }
    $text = Get-ConfigText
    if (-not $text) { return $res }
    $ls = $text -split "`r?`n"
    $table = ''
    for ($i = 0; $i -lt $ls.Count; $i++) {
        $l = $ls[$i]
        if ($l -match '^\s*\[') {
            $m = [regex]::Match($l, '^\s*\[\s*([A-Za-z0-9_.-]+)\s*\]\s*(#.*)?$')
            if ($m.Success) { $table = $m.Groups[1].Value.ToLowerInvariant() } else { $table = '(andere)' }
            continue
        }
        if ($table -ne 'imap') { continue }
        $m = [regex]::Match($l, '^\s*command_timeout\s*=\s*(.*?)\s*(#.*)?$')
        if ($m.Success) {
            $res.Present = $true
            $res.Value = $m.Groups[1].Value
            $res.Index = $i
            break
        }
    }
    return $res
}

# B.6: Kopie von config.toml NEBEN der Datei (policy.toml wird im Ordner
# der Konfiguration gesucht, internal/policy/file.go), Name mit GUID, gleich
# bis auf die Zeile [imap] command_timeout. Wird in finally geloescht.
function New-ConfigWithoutTimeout {
    param([int] $Index)
    $all = [System.IO.File]::ReadAllText($Config) -split "`r?`n"
    $ls = New-Object System.Collections.Generic.List[string]
    for ($i = 0; $i -lt $all.Count; $i++) { if ($i -ne $Index) { $ls.Add($all[$i]) } }
    $t = Join-Path (Split-Path -Parent ([System.IO.Path]::GetFullPath($Config))) ('config.d19-b6-' + [guid]::NewGuid().ToString('N') + '.toml')
    [System.IO.File]::WriteAllText($t, ($ls -join "`r`n"), $script:Utf8)
    return $t
}

# ---- Zaehler aus doctor --json (K-a; A13 Teil 1 (e), Teil 3 (b))

# drafts_held, drafts_hold_overdue, draft_copies_restored und
# capabilities_probed je Konto. 0.3.0-rc10 kennt die Felder nicht: dann 0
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

# ---- B.6: Aufgabe des Kontos kurz anhalten (Kontosperre je Konto)

# Ruft dieser Text (Aktion einer Aufgabe oder eine Zeile ihres Skripts)
# sync fuer das Konto $Acc auf? 'konto' (-a/--account/-Konto <Konto>),
# 'alle' (--all) oder ''.
function Get-SyncKind {
    param([string] $T, [string] $Acc)
    if ($T -notmatch '(?i)(^|[\s"''])sync($|[\s"''])' -and $T -notmatch '(?i)run-?sync-?watch') { return '' }
    $toks = Split-CommandLine $T
    $kind = ''
    for ($i = 0; $i -lt $toks.Count; $i++) {
        $t = ([string] $toks[$i]).Trim("'")
        if ($t -ieq '--all' -or $t -ieq '--all=true') { if (-not $kind) { $kind = 'alle' }; continue }
        if ($t -match '^(?i)(-a|--account|-konto|-account)$') {
            if ($i + 1 -lt $toks.Count -and (([string] $toks[$i + 1]).Trim("'") -ieq $Acc)) { return 'konto' }
            continue
        }
        $m = [regex]::Match($t, '^(?i)(?:--account=|-a=|-konto:)(.*)$')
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
function Get-OwnSync {
    param([string] $Acc)
    $list = @()
    foreach ($p in @(Get-PkProcesses)) {
        if (-not (Test-OwnPk $p)) { continue }
        $toks = Split-CommandLine ([string] $p.CommandLine)
        $rest = @($toks | Select-Object -Skip 1)
        if (-not ($rest -icontains 'sync') -or ($rest -icontains 'request')) { continue }
        $acc = Get-WatchAccounts $toks
        if (@($acc) -contains '*' -or @($acc) -icontains $Acc) { $list += $p }
    }
    return $list
}

# B.6: Aufgaben aus $script:B6Sel anhalten und abschalten (Zeile AUFGABEN
# AUS wie W1), ihre Hilfsskripte fuer das Konto und die sync-Prozesse des
# Kontos beenden; danach darf kein sync fuer das Konto laufen.
function Suspend-AccountTasks {
    param([string] $Nr)
    $names = @($script:B6Sel.Names)
    $script:B6Tasks = $names
    foreach ($tn in $names) {
        $t = Get-ScheduledTask -TaskName $tn -ErrorAction SilentlyContinue
        $script:B6Was[$tn] = ($null -ne $t -and [string] $t.State -ne 'Disabled')
    }
    $why = 'B.6 haelt die Aufgabe an, die das Konto synct (die Kontosperre gilt je Konto; der einmalige sync scheiterte sonst, weil schon ein sync laeuft)'
    if ($script:B6Sel.All) { $why += '; die Aufgabe synct alle Konten (sync --watch --all): waehrend B.6 ruht der Dauerbetrieb ALLER Konten' }
    foreach ($tn in $names) {
        try { Stop-ScheduledTask -TaskName $tn -ErrorAction SilentlyContinue } catch { }
        try {
            Disable-ScheduledTask -TaskName $tn -ErrorAction Stop | Out-Null
        } catch {
            Add-Check $Nr ((Get-TaskLabel $tn) + ' (Nummer in -Tasks) abschalten') $false (Hide-TaskNames $_.Exception.Message)
        }
    }
    Write-TasksOff $why $names 'das Skript schaltet sie nach B.6 selbst wieder ein (finally, vor B.1; Zeile OK B.6i); steht dort FAIL oder bricht das Skript hart ab, von Hand einschalten: Aufgabenplanung, Aufgabe, Rechtsklick, Aktivieren, dann Ausfuehren'
    $scripts = Get-TaskScripts $names
    $helpers = @(Get-PsProcesses | Where-Object { (Test-TaskScriptProcess $_ $scripts) -and ($script:B6Sel.All -or (Test-AccountToken ([string] $_.CommandLine) $SelfAccount)) })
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
    Add-Check $Nr ('Aufgabe des Kontos angehalten (' + $names.Count + ' Aufgabe(n)' + $(if ($script:B6Sel.All) { ', sync --watch --all: alle Konten ruhen' } else { '' }) + '): kein sync fuer -SelfAccount laeuft mehr') ($left.Count -eq 0) ('Hilfsskripte beendet: ' + $helpers.Count + ', sync beendet: ' + $killed + ', noch laufend: ' + $left.Count)
    if ($left.Count -gt 0) { Stop-Step 'das Konto wird noch gesynct (eine weitere Aufgabe oder ein Hilfsskript ausserhalb von -Tasks?)' }
}

# B.6 (finally; Teil B und Skript nur als Rueckfall): Aufgaben aus B.6
# wieder ein und starten; ok, wenn danach ein sync --watch genau mit -Exe
# fuer das Konto laeuft. Sonst Zeile AUFGABEN AUS.
function Resume-AccountTasks {
    param([string] $Nr)
    $names = @($script:B6Tasks)
    if ($names.Count -eq 0) { return $true }
    $err = @()
    foreach ($tn in $names) {
        if ($script:B6Was.ContainsKey($tn) -and -not $script:B6Was[$tn]) { continue }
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
    $script:B6Tasks = @()
    if (-not $ok) {
        Write-TasksOff 'B.6: die Aufgabe des Kontos liess sich nicht wieder einschalten, oder ihr sync --watch laeuft nicht' $names 'von Hand einschalten (Aufgabenplanung, Aufgabe, Rechtsklick, Aktivieren, dann Ausfuehren); Claude prueft danach mit Get-ScheduledTask, dass sie Running ist'
    }
    return $ok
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

# Ereignisse $Op zum Entwurf $Id seit der Marke, jede gespeicherte Zeile
# (--raw: Start und Ende eines Pushs einzeln).
function Get-DraftAuditRaw {
    param([string] $Op, [string] $Id)
    if ($script:AuditMark -gt 0) {
        $au = Get-AuditPaged $script:ExeFull $Op '36500d' $script:AuditMark -Raw
    } else {
        $since = $script:MarkSince
        if (-not $since) { $since = Format-Rfc3339 ([DateTimeOffset] $script:Started.AddMinutes(-10)) }
        $au = Get-AuditPaged $script:ExeFull $Op $since 0 -Raw
    }
    $list = @()
    foreach ($ev in $au.Events) {
        foreach ($tg in (Get-Arr $ev.targets)) {
            if ([string] $tg -eq ('draft:' + $Id)) { $list += $ev; break }
        }
    }
    return New-Object PSObject -Property @{ Ok = ($au.Exit -eq 0); Events = $list }
}

# ---------------------------------------------------------------- Teil A

function Invoke-Umstellung {
    Write-Log '--- Teil 0: Voraussetzungen (aendert nichts)'
    $newFull = ''
    if ($NewExe) { $newFull = [System.IO.Path]::GetFullPath($NewExe) }
    Add-Check '0.1' 'neues Programm angegeben und vorhanden' ($newFull -and (Test-Path $newFull)) $newFull
    if (-not ($newFull -and (Test-Path $newFull))) { Stop-D19 'neues Programm fehlt; nichts geaendert' }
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
    Add-Info '0.7' ('[draft] attach_deny_dirs/attach_deny_files in der Konfiguration: ' + $(if (Test-DenyKeys) { 'ja' } else { 'nein' }) + ' (rc10 und rc11 kennen sie)')
    $pcv = Get-PreviousCopiesValue
    Add-Info '0.7b' ('[draft] previous_copies: ' + $(if ($pcv) { $pcv } else { 'nicht gesetzt (Standard trash)' }) + ' (rc10 und rc11 kennen ihn; fuer Teil B nicht keep)')
    Test-MailboxRoles $script:ExeFull '0.8'
    $c = Get-CopyCounts $script:ExeFull
    if ($c.Ok) { Add-Info '0.9' ('vorher (rc10): ' + $c.Line) } else { Add-Warn '0.9' 'draft list --json nicht lesbar; fruehere Kopien nicht gezaehlt' }
    # K-a: Zaehler je Konto nur aus doctor --json (die hat schon rc10).
    $dj0 = Get-DoctorJson $script:ExeFull
    if ($null -ne $dj0.J) {
        Add-Info '0.10' ('Anhaenge failed je Konto vorher (doctor --json, rc10, alle Anhaenge; K-a): ' + (Get-FailedFromDoctor $dj0.J).Line)
    } else {
        Add-Warn '0.10' ('doctor --json mit dem alten Programm nicht lesbar (exit ' + $dj0.Exit + '); Zaehler vorher fehlen')
    }
    $script:TransientList = Measure-ExtractMessages $script:ExeFull '0.10b' 'vorher, rc10'
    if ($null -eq $script:TransientList) { $script:TransientList = @() }
    $pp = $null
    if ($null -ne $dj0.J) { $pp = $dj0.J.pdftotext }
    $script:ProbeBefore = ''
    if ($null -ne $pp) { $script:ProbeBefore = [string] $pp.probe }
    Add-Info '0.11' ('pdftotext laut doctor --json (rc10): ' + $(if ($null -ne $pp) { 'setting ' + [string] $pp.setting + ', version ' + [string] $pp.version + ', probe ' + [string] $pp.probe } else { 'nicht lesbar' }) + '; D19 aendert die Konfiguration nicht')
    Add-Info '0.11c' ('[extract] steht in der Konfiguration: ' + (Test-ExtractInConfig) + ' (aus D18; rc10 und rc11 kennen es)')
    $rc = Get-RemoteCounts $script:ExeFull
    $script:RemoteBefore = $rc
    if ($rc.Ok) { Add-Info '0.12' ('offene Entwuerfe vor dem Anhalten der Aufgaben (rc10): ' + $rc.Line) } else { Add-Warn '0.12' 'draft list --json nicht lesbar; taken_over/missing nicht gezaehlt' }
    # A13 Teil 5, Teil A: gehaltene Entwuerfe (vor dem Tausch 0), zurueck-
    # geholte Kopien, [imap] command_timeout, Audit seit -AuditSince.
    if ($null -ne $dj0.J) {
        $a0 = Get-A13Counts $dj0.J
        Add-Info '0.13' ('vor dem Tausch (rc10): gehaltene Entwuerfe ' + $a0.Held + ' (erwartet 0: rc10 haelt nicht), zurueckgeholte Kopien bei ' + @($a0.Restored).Count + ' Entwuerfen') $a0.Line
    }
    $ct = Get-CommandTimeout
    Add-Info '0.13b' ('[imap] command_timeout in der Konfiguration: ' + $(if ($ct.Present) { $ct.Value } else { 'nicht gesetzt' }) + ' (bleibt bis nach der Abnahme; B.6 prueft rc11 ohne die Zeile; betrieb.md 1.7e)')
    if ($AuditSince -match '^[0-9]{4}-[0-9]{2}-[0-9]{2}([T ][0-9:.]+(Z|[+-][0-9:]+)?)?$') {
        $ch = Get-CleanupHistory $script:ExeFull
        if ($ch.Ok) { Add-Info '0.14' ('Audit (rc10): ' + $ch.Line + ' (nur Zahlen; Beleg fuer B5)') } else { Add-Warn '0.14' ('Audit seit ' + $AuditSince + ' nicht vollstaendig lesbar; ' + $ch.Line) }
    } else {
        Add-Warn '0.14' '-AuditSince ist kein Datum (YYYY-MM-DD oder RFC 3339); Zaehlung im Audit entfaellt'
    }
    if ($script:NFail -gt 0) { Stop-D19 'Voraussetzungen fehlen; nichts geaendert' }

    Write-Log '--- Teil 1: Stand vorher (altes Programm)'
    # K-d: eine laufende Sicherung blockiert das Anhalten; vor dem ersten
    # aendernden Schritt abwarten, sonst Abbruch vor dem Tausch.
    if (-not (Wait-NoBackup '1.0')) { Stop-D19 'eine Sicherung (postkauz backup) laeuft noch; nichts geaendert' }
    $script:Changed = $true
    Stop-Tasks '1.1'
    if ($script:NFail -gt 0) { Stop-D19 'es laeuft noch ein postkauz oder ein Hilfsskript, oder eine Aufgabe liess sich nicht abschalten; nichts getauscht' }
    $script:DocBefore = Get-Doctor $script:ExeFull
    Add-Check '1.2' 'doctor vorher: database ok, Schema 22' ($script:DocBefore.Database -eq 'ok' -and $script:DocBefore.Schema -eq 22) ('database ' + $script:DocBefore.Database + ', schema ' + $script:DocBefore.Schema + "`n" + (($script:DocBefore.Warnings) -join "`n"))
    $script:Before = Get-Drafts $script:ExeFull @('draft', 'pending_approval', 'ready')
    $beforeAt = [DateTimeOffset]::Now
    Add-Check '1.3' ('draft list vorher: ' + $script:Before.List.Count + ' offene Entwuerfe (unter der Grenze von 500)') ($script:Before.Exit -eq 0 -and $script:Before.Parsed -and $script:Before.List.Count -lt 500) ('JSON lesbar: ' + $script:Before.Parsed + "`n" + (Format-Drafts $script:Before.List))
    Set-AuditMark $script:ExeFull '1.3a' $beforeAt
    if ($script:NFail -gt 0) { Stop-D19 'Stand vorher nicht lesbar; nichts getauscht' }
    if ($BackupTo) {
        if (Test-Path -LiteralPath (Join-Path $BackupTo 'manifest.json')) {
            Add-Info '1.4a' 'im Ziel von -BackupTo liegt schon eine Sicherung (manifest.json): der Schnappschuss vor dem Tausch ersetzt den aelteren (etwa den der letzten Wochensicherung); Blobs, die schon dort liegen, werden nicht neu kopiert'
        }
        $b = Invoke-Pk $script:ExeFull @('backup', 'create', '--to', $BackupTo) -TimeoutSec 7200
        Add-Check '1.4' 'Sicherung geschrieben (betrieb.md 2.2): Exit 0 und "backup written to"' ($b.Exit -eq 0 -and $b.Out -match 'backup written to') ('exit ' + $b.Exit)
        if ($script:NFail -gt 0) { Stop-D19 'Sicherung gescheitert; nichts getauscht' }
    } else {
        Add-Info '1.4' 'keine Sicherung (ohne -BackupTo, empfohlen): ein Abschluss oder eine Verschiebung in den Papierkorb in Teil 3 bleibt auch nach dem Rueckweg'
    }
    $c = Get-CopyCounts $script:ExeFull
    $script:CopiesBefore = $c
    if ($c.Ok) {
        Add-Info '1.5' ('vor dem Tausch (rc10, Aufgaben aus): ' + $c.Line)
    } else {
        Add-Warn '1.5' 'draft list --json nicht lesbar; fruehere Kopien nicht gezaehlt'
    }

    Write-Log '--- Teil 2: Programm tauschen'
    $why = ''
    try {
        Install-Program $newFull $OldCopy
        $script:SwapAt = [DateTimeOffset]::Now.AddSeconds(-5)
        $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
        Add-Check '2.1' ('getauscht: ' + $script:ExeFull + ' meldet ' + $ExpectVersion + ', altes Programm als postkauz-rc10.exe aufgehoben') ($v.Out -match [regex]::Escape($ExpectVersion) -and (Test-Path $OldCopy)) $v.Text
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
            Add-Info '2.7' ('nach dem Tausch, vor dem ersten Lauf (rc11): gehaltene Entwuerfe ' + $a2.Held + ', ueberfaellig ' + $a2.Overdue + ', zurueckgeholte Kopien bei ' + @($a2.Restored).Count + ' Entwuerfen') $a2.Line
        }
        if ($script:NFail -gt 0) { $why = 'Tausch nicht in Ordnung' }
    } catch {
        Add-Check '2.x' ('Fehler beim Tausch: ' + $_.Exception.Message) $false
        $why = 'Fehler beim Tausch'
    }
    if ($why) { Stop-D19 ($why + '; kein sync mit dem neuen Programm') }
    if ($KeepStdioMcp) {
        Add-Info '2.4' 'Der stdio-MCP der Claude-App laeuft bis zum naechsten Neustart der App mit dem alten Programm (postkauz-rc10.exe).'
    }

    Write-Log '--- Teil 3: zwei vollstaendige Laeufe mit dem neuen Programm'
    $failsBefore = $script:NFail
    $script:RanNew = $true
    $s1 = Invoke-SyncRun $script:ExeFull '3.1' 'erster Lauf'
    $oa = Get-DraftOriginActions $script:ExeFull @('draft_update') $script:SwapAt
    $c1 = Get-CopyCounts $script:ExeFull
    Add-Info '3.1b' ('fruehere Kopien nach dem ersten Lauf: Nachlauf hat ' + $s1.Actions + ' Papierkorb-Aktionen mit ' + $s1.Copies + ' Kopien angelegt (Herkunft draft_update; zurueckgeholte Kopien nicht, A13 Teil 3 (b)). Vorher (1.5): Summe older_copies ' + $script:CopiesBefore.Sum + ', Kandidaten ' + $script:CopiesBefore.Cand) ('jetzt (rc11): ' + $c1.Line + "`nAktionen draft_update seit dem Tausch: " + $oa.Line)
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
        Add-Info '3.1g' ('nach dem ersten Lauf (rc11): gehaltene Entwuerfe ' + $a3.Held + ', ueberfaellig ' + $a3.Overdue + ', zurueckgeholte Kopien bei ' + @($a3.Restored).Count + ' Entwuerfen (' + (Format-Ids $a3.Restored) + '; nur der Mensch entfernt sie: draft cleanup <id>)') $a3.Line
    } else {
        Add-Warn '3.1e' ('doctor --json nach dem ersten Lauf nicht lesbar (exit ' + $dj.Exit + ')')
    }
    $rc = Get-RemoteCounts $script:ExeFull
    $mv = Get-AuditOp $script:ExeFull 'drafts.remote_check'
    $nMoved = @($mv.Events | Where-Object { [string] $_.reason -eq 'moved' }).Count
    $nRestored = @($mv.Events | Where-Object { [string] $_.reason -eq 'restored' }).Count
    $nEdited = @($mv.Events | Where-Object { [string] $_.reason -eq 'taken_over' -and (($_ | ConvertTo-Json -Depth 6 -Compress) -match 'edited_elsewhere') }).Count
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
        Add-Info '3.1h' 'Nachrichten mit has:photo und has:attachment je Konto (rc11; Beleg fuer A13 Teil 2: Fotos inline zaehlen bei has:photo, nicht bei has:attachment)' ($parts -join "`n")
    }
    [void] (Test-Closed '3.2' 'ersten Lauf')
    if ($script:NFail -gt $failsBefore) { Stop-D19 'FAIL nach dem ersten Lauf; kein zweiter Lauf mit dem neuen Programm' }
    $s2 = Invoke-SyncRun $script:ExeFull '3.3' 'zweiter Lauf'
    $oa = Get-DraftOriginActions $script:ExeFull @('draft_update') $script:SwapAt
    $c2 = Get-CopyCounts $script:ExeFull
    Add-Info '3.3b' ('Papierkorb-Aktionen draft_update seit dem Tausch nach dem zweiten Lauf: ' + $oa.Line + '; neu angelegt im zweiten Lauf (Wiederholungen): ' + $s2.Actions) ('jetzt (rc11): ' + $c2.Line + "`nvorher (1.5, rc10): " + $script:CopiesBefore.Line)
    $bad = 0
    foreach ($k in @('failed', 'partial')) { if ($oa.States.ContainsKey($k)) { $bad += $oa.States[$k] } }
    if ($bad -gt 0) { Add-Warn '3.3b' ('Aktionen draft_update failed oder partial: ' + $bad + ' (z. B. stale: Kopie im Mailprogramm geaendert; der Nachlauf versucht es bis zu dreimal, danach bleibt die Kopie liegen)') }
    $g = Test-Closed '3.4' 'zweiten Lauf'
    Add-Info '3.4c' 'Summe nach zwei Laeufen' ('sent_by_human: ' + (Format-Ids $g.Sent) + "`n  davon Grund scheduled: " + (Format-Ids $g.BySched) + "`n  davon mit ergaenzten Empfaengern: " + (Format-Ids $g.WithAdded) + "`nersetzt: " + (Format-Ids $g.Replaced) + "`ncopy_gone: " + (Format-Ids $g.Gone) + "`nsupersede: " + (Format-Ids $g.Superseded) + "`ndiscarded: " + (Format-Ids $g.Discarded))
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
        Add-Info '3.8' 'FAIL in Teil 3: Abschluesse und Verschiebungen in den Papierkorb bleiben; offene Aktionen draft_update fuehrt E.0d mit rc11 aus (je Konto ein vollstaendiger sync mit Versanderkennung, hoechstens drei Durchgaenge), dann kommt das alte Programm zurueck (E.0).'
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
    $init = Send-Mcp 'initialize' @{ protocolVersion = '2025-06-18'; capabilities = @{}; clientInfo = @{ name = 'abnahme-d19'; version = '1' } }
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
    Stop-D19 ('MCP-Server antwortet nicht; Teil B beendet (' + $script:McpDead + ')')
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
    throw ('D19-SCHRITT: ' + $Why)
}

function Invoke-Step {
    param([string] $Nr, [scriptblock] $Body)
    if ($Steps -notcontains $Nr) { Add-Info $Nr 'nicht gewaehlt (-Steps)'; return }
    try {
        & $Body
    } catch {
        $msg = [string] $_.Exception.Message
        if ($msg.StartsWith('D19-SCHRITT: ')) {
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

# mail_update_draft mit beliebigen Feldern ($A mit draft_id). Liefert Ok,
# Reason (Grund einer Ablehnung oder Code, etwa invalid_input) und R.
function Update-AgentDraft {
    param([string] $Nr, [hashtable] $A)
    if (-not $A.ContainsKey('dry_run')) { $A['dry_run'] = $false }
    $r = Invoke-McpTool 'mail_update_draft' $A
    Test-McpAlive $Nr
    $ok = ($null -ne $r -and -not $r.code)
    $reason = ''
    if (-not $ok) { $reason = Get-McpReason $r }
    return New-Object PSObject -Property @{ Ok = $ok; Reason = $reason; R = $r }
}

# Warnung zum Verlauf im Papierkorb (A13 Teil 3 (a)) in warnings?
function Test-TrashWarning {
    param($O)
    foreach ($w in (Get-Arr $O.warnings)) { if (([string] $w).Contains('Gmail may file the sent reply in the trash too')) { return $true } }
    return $false
}

# drafts.update mit neuem Text (MCP mail_update_draft oder draft edit
# --body-file). $Dry: Trockenlauf. Liefert Ok und Reason.
function Update-ProbeDraft {
    param([string] $Id, [string] $Text, [switch] $Dry, [string] $Nr)
    if ($AgentKeyFile) {
        $r = Invoke-McpTool 'mail_update_draft' @{ draft_id = [int64] $Id; body_markdown = $Text; dry_run = [bool] $Dry }
        Test-McpAlive $Nr
        $ok = ($null -ne $r -and -not $r.code)
        $reason = ''
        if (-not $ok) { $reason = Get-McpReason $r }
        return New-Object PSObject -Property @{ Ok = $ok; Reason = $reason; Exit = 0 }
    }
    $body = Join-Path ([System.IO.Path]::GetTempPath()) ('d19-teilb-' + [guid]::NewGuid().ToString('N') + '.md')
    [System.IO.File]::WriteAllText($body, $Text, $script:Utf8)
    try {
        $a = @('draft', 'edit', $Id, '--body-file', $body, '--json')
        if ($Dry) { $a += '--dry-run' }
        $c = Invoke-Pk $script:ExeFull $a
    } finally {
        Remove-Item -LiteralPath $body -Force -ErrorAction SilentlyContinue
    }
    return New-Object PSObject -Property @{ Ok = ($c.Exit -eq 0); Reason = (Get-DenyReason $c); Exit = $c.Exit }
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

# Aufruf, bei copy_not_mirrored nach 10 s erneut, hoechstens bis 30 s nach
# dem ersten Aufruf (wie D18).
function Invoke-DraftCloseRetry {
    param([string] $Op, [string] $Id, [string] $By, [string] $Nr, [switch] $Human)
    $start = Get-Date
    $calls = 0
    $notMirrored = 0
    while ($true) {
        $calls++
        $r = Invoke-DraftClose $Op $Id $By $Nr -Human:$Human
        if ($r.Ok -or $r.Reason -ne 'copy_not_mirrored') { break }
        $notMirrored++
        if (((Get-Date) - $start).TotalSeconds -ge 30) { break }
        Start-Sleep -Seconds 10
    }
    $r | Add-Member -NotePropertyName Calls -NotePropertyValue $calls
    $r | Add-Member -NotePropertyName NotMirrored -NotePropertyValue $notMirrored
    $r | Add-Member -NotePropertyName Seconds -NotePropertyValue ([int] ((Get-Date) - $start).TotalSeconds)
    return $r
}

# Ist die Kopie (lokale Nachricht $Mid) laut show im Papierkorb (Rolle
# trash) und nicht mehr unter Rolle drafts mit UID $OldUid?
function Test-InTrash {
    param([string] $Mid, [int64] $OldUid)
    $r = Invoke-Pk $script:ExeFull @('show', $Mid, '--json')
    $j = $null
    if ($r.Exit -eq 0) { $j = Get-Json $r.Out }
    $roles = @()
    $inDrafts = $false
    if ($null -ne $j) {
        foreach ($l in (Get-Arr $j.mailboxes)) {
            $roles += [string] $l.role
            if ([string] $l.role -eq 'drafts' -and [int64] $l.uid -eq $OldUid) { $inDrafts = $true }
        }
    }
    $ok = ($null -ne $j -and $roles -contains 'trash' -and -not $inDrafts)
    return New-Object PSObject -Property @{ Ok = $ok; Why = ('show ' + $Mid + ': exit ' + $r.Exit + ', Rollen ' + ((@($roles | Where-Object { $_ } | Sort-Object -Unique)) -join ', ') + ', noch im Entwuerfe-Ordner mit alter UID: ' + $inDrafts) }
}

# Aktion zu einem Entwurf pruefen: abgeschlossen binnen $Minutes, kind
# trash, source $Source, draft_id $DraftId, state done, jedes Ziel ok, und
# jede Kopie laut show im Papierkorb.
function Test-CleanupAction {
    param([string] $Nr, [string] $ActionId, [string] $Source, [string] $DraftId, [double] $Minutes, [int64] $OldUid = 0)
    $a = Wait-ActionDone $ActionId $Minutes
    $targets = @(Get-Arr $a.targets)
    $allOk = ($targets.Count -gt 0)
    foreach ($t in $targets) { if ([string] $t.result -ne 'ok') { $allOk = $false } }
    if ($OldUid -gt 0 -and @($targets | Where-Object { [int64] $_.uid -eq $OldUid }).Count -eq 0) { $allOk = $false }
    $ok = ($null -ne $a -and [string] $a.kind -eq 'trash' -and [string] $a.source -eq $Source -and [string] $a.draft_id -eq $DraftId -and [string] $a.state -eq 'done' -and $allOk)
    Add-Check $Nr ('Aktion ' + $ActionId + ': kind trash, source ' + $Source + ', draft_id ' + $DraftId + ', state done, jedes Ziel ok (Frist ' + $Minutes + ' Minuten, -WaitCleanupMinutes)') $ok (Format-Action $a)
    if (-not $ok) { return $false }
    $all = $true
    $why = @()
    foreach ($t in $targets) {
        $tr = Test-InTrash ([string] $t.message_id) ([int64] $t.uid)
        if (-not $tr.Ok) { $all = $false }
        $why += $tr.Why
    }
    Add-Check ($Nr + 'b') 'die Kopie liegt laut Spiegel im Papierkorb (Rolle trash), nicht mehr im Entwuerfe-Ordner' $all ($why -join "`n")
    return $all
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
    return ('D19 Probe ' + $Step + ' ' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
}

# Aktionen mit draft_id $Id (action list).
function Get-ActionsOfDraft {
    param([string] $Id)
    $alj = Get-Json (Invoke-Pk $script:ExeFull @('action', 'list', '--limit', '500', '--json')).Out
    if ($null -eq $alj) { return -1 }
    return @(Get-Arr $alj.actions | Where-Object { [string] $_.draft_id -eq $Id }).Count
}

# Wartet bis $Minutes auf einen Zustand des Entwurfs ($Test bekommt das
# Detail und liefert $true); fordert alle 2 Minuten einen Lauf an.
function Wait-DraftState {
    param([string] $Id, [int] $Minutes, [scriptblock] $Test)
    $deadline = (Get-Date).AddMinutes($Minutes)
    $lastRequest = Get-Date
    $d = $null
    while ((Get-Date) -lt $deadline) {
        $d = Get-DraftDetail $script:ExeFull $Id
        if ($null -ne $d -and (& $Test $d)) { return New-Object PSObject -Property @{ Ok = $true; D = $d } }
        if (((Get-Date) - $lastRequest).TotalSeconds -ge 120) { Request-Sync $SelfAccount; $lastRequest = Get-Date }
        Start-Sleep -Seconds 15
    }
    return New-Object PSObject -Property @{ Ok = $false; D = $d }
}

# ---- Teil B: Bausteine (neu in D19)

# Erlaubte Groessen aus der Konfiguration ([imap] max_message_bytes,
# [draft] max_attachment_bytes); Standard 256 MiB bzw. 25 MiB (wie D18).
function Get-SizeLimits {
    $mm = [int64] 268435456
    $ma = [int64] 26214400
    try {
        $t = [System.IO.File]::ReadAllText($Config)
        $x = [regex]::Match($t, '(?m)^\s*max_message_bytes\s*=\s*([0-9_]+)')
        if ($x.Success) { $v = [int64] ($x.Groups[1].Value -replace '_', ''); if ($v -gt 0) { $mm = $v } }
        $y = [regex]::Match($t, '(?m)^\s*max_attachment_bytes\s*=\s*([0-9_]+)')
        if ($y.Success) { $v = [int64] ($y.Groups[1].Value -replace '_', ''); if ($v -gt 0) { $ma = $v } }
    } catch { }
    return New-Object PSObject -Property @{ Message = $mm; Attachment = $ma }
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

# Liegt eine Kopie mit der Message-ID unter Rolle drafts im Spiegel?
function Test-AnyDraftsCopy {
    param([string] $MsgId)
    return (@(Get-MirrorLocations $MsgId | Where-Object { $_.Role -eq 'drafts' }).Count -gt 0)
}

# ---- B.6 grosser Entwurf mit der Standard-Schweigefrist (A13 Teil 4)

function Invoke-B6 {
    Write-Log ('--- B.6: grosser Entwurf (Anhang etwa ' + $BigMB + ' MB) mit der Standard-Schweigefrist: ein einmaliger sync legt ihn ab, kein Watchdog, nie taken_over')
    if (-not $AgentKeyFile) { Add-Skip 'B.6' 'ohne -AgentKeyFile'; return }
    $lim = Get-SizeLimits
    $bytes = [int64] $BigMB * 1024 * 1024
    # base64: 4 Zeichen je 3 Bytes, CRLF nach je 76 Zeichen, dazu Kopf und Text.
    $b64 = [int64] ([math]::Ceiling($bytes / 3.0) * 4)
    $estimate = [int64] ($b64 + [math]::Ceiling($b64 / 76.0) * 2 + 200000)
    if ($lim.Message -le $estimate -or $lim.Attachment -lt $bytes) {
        Add-Skip 'B.6' ('[imap] max_message_bytes (' + $lim.Message + ') nicht groesser als die Nachricht (etwa ' + $estimate + ') oder [draft] max_attachment_bytes (' + $lim.Attachment + ') kleiner als der Anhang')
        return
    }
    $doc = Get-DoctorJson $script:ExeFull
    $attachDir = ''
    if ($null -ne $doc.J) { $attachDir = [string] $doc.J.attach_dir }
    if (-not $attachDir -or -not (Test-Path -LiteralPath $attachDir -PathType Container)) {
        Add-Check 'B.6a' 'attach_dir aus doctor vorhanden (dort legt das Skript den Anhang ab)' $false ('attach_dir: ' + [bool] $attachDir)
        Stop-Step 'kein attach_dir'
    }
    # Die einzige temporaere Konfiguration in D19: neben config.toml, ohne
    # [imap] command_timeout (Standard-Schweigefrist). Fehlt die Zeile
    # schon, laeuft der Schritt mit config.toml selbst.
    $ct = Get-CommandTimeout
    $useCfg = $Config
    $tmpCfg = ''
    $file = ''
    $pv0 = Get-PolicyVersion $script:ExeFull
    try {
        if ($ct.Present) {
            $tmpCfg = New-ConfigWithoutTimeout $ct.Index
            $useCfg = $tmpCfg
            Add-Info 'B.6b' ('Kopie der Konfiguration neben config.toml (Name mit GUID, wird geloescht), gleich bis auf die Zeile [imap] command_timeout (im Original ' + $ct.Value + ')')
        } else {
            Add-Info 'B.6b' '[imap] command_timeout fehlt schon in config.toml: der Schritt laeuft mit config.toml selbst (keine Kopie)'
        }
        Suspend-AccountTasks 'B.6c'
        $name = 'D19-probe-' + (Get-Date -Format 'yyyyMMddHHmmss') + '.bin'
        $file = Join-Path $attachDir $name
        $rng = New-Object System.Random
        $buf = New-Object byte[] (1024 * 1024)
        $fs = [System.IO.File]::Create($file)
        try { for ($i = 0; $i -lt $BigMB; $i++) { $rng.NextBytes($buf); $fs.Write($buf, 0, $buf.Length) } } finally { $fs.Dispose() }
        $c = New-AgentDraft 'B.6d' ('Probe-Entwurf mit Anhang von ' + $BigMB + ' MB ueber MCP angelegt (Datei vom Skript erzeugt, danach geloescht; die Aufgabe ruht, also noch nicht abgelegt)') @{ kind = 'new'; to = @($SelfAddress); subject = (Get-ProbeSubject 'B.6'); body_markdown = "Hallo,`n`ndas ist Abnahme D19 Teil B.6 (grosser Anhang, Zufallsdaten).`n`nViele Gruesse"; attachments = @(@{ file = $name }) }
        Remove-Item -LiteralPath $file -Force -ErrorAction SilentlyContinue
        $id = $c.Id
        if (-not $id) { Stop-Step 'kein Probe-Entwurf' }
        $script:B6Draft = $id
        $t0 = Get-Date
        $s = Invoke-Pk $script:ExeFull @('sync', '--account', $SelfAccount, '--json') -TimeoutSec 3600 -Cfg $useCfg
        $sec = [int] ((Get-Date) - $t0).TotalSeconds
        $sj = Get-Json $s.Out
        $wd = (($s.Out + "`n" + $s.Err) -match 'watchdog closed the connection')
        $pushed = -1
        if ($null -ne $sj -and $null -ne $sj.drafts) { $pushed = [int] $sj.drafts.pushed }
        $dd = Get-DraftDetail $script:ExeFull $id
        $pe = Get-DraftAuditRaw 'drafts.push' $id
        $start = @($pe.Events | Where-Object { [string] $_.reason -eq 'append' })
        $done = @($pe.Events | Where-Object { [string] $_.reason -eq 'appended' })
        $cf = @($pe.Events | Where-Object { [string] $_.reason -eq 'connection_failed' })
        $remote = ''
        $note = ''
        if ($null -ne $dd) { $remote = [string] $dd.remote; $note = [string] $dd.remote_note }
        $failNote = ($note -match 'the last attempt to store it in the Drafts folder failed')
        $okPush = ($null -ne $dd -and $remote -eq 'pushed' -and $null -ne $dd.remote_uid -and $done.Count -gt 0 -and $cf.Count -eq 0)
        $det = 'sync: exit ' + $s.Exit + ', stderr ' + (Get-LineCount $s.Err) + ' Zeilen, drafts.pushed ' + $pushed + ', Dauer des Laufs ' + $sec + ' s' +
            "`nEntwurf: remote " + $remote + ', remote_uid ' + [string] $dd.remote_uid + ', Vermerk gescheiterter Ablage: ' + $failNote +
            "`nAudit drafts.push: append " + $start.Count + ', appended ' + $done.Count + ', connection_failed ' + $cf.Count
        Add-Check 'B.6e' 'abgelegt in diesem einen sync (Kopie ohne [imap] command_timeout): remote pushed, Audit drafts.push appended, kein connection_failed' $okPush $det
        Add-Check 'B.6f' 'keine Meldung des Watchdogs ("watchdog closed the connection") in der Ausgabe des Laufs' (-not $wd) ('stdout und stderr des sync durchsucht; Treffer: ' + $wd)
        $dur = '?'
        if ($start.Count -gt 0 -and $done.Count -gt 0) {
            $ta = ConvertTo-Dto $start[$start.Count - 1].ts
            $tb = ConvertTo-Dto $done[$done.Count - 1].ts
            if ($null -ne $ta -and $null -ne $tb) { $dur = [string] [int] ($tb - $ta).TotalSeconds }
        }
        Add-Info 'B.6g' ('Dauer der Ablage laut Audit (append bis appended): ' + $dur + ' s; Dauer des ganzen sync: ' + $sec + ' s (rc10 brach ohne command_timeout nach 30 s ab, D18 B.2b)')
        $rcA = Get-DraftAudit 'drafts.remote_check' $id
        $reasons = @($rcA.Events | ForEach-Object { [string] $_.reason })
        Add-Check 'B.6h' 'nie taken_over (Audit drafts.remote_check des Entwurfs, Stand jetzt)' ($rcA.Ok -and $reasons -notcontains 'taken_over' -and $remote -ne 'taken_over') ('Audit remote_check: ' + $(if ($reasons.Count -gt 0) { $reasons -join ', ' } else { '(keine)' }))
    } finally {
        if ($file) { Remove-Item -LiteralPath $file -Force -ErrorAction SilentlyContinue }
        if ($tmpCfg) { Remove-Item -LiteralPath $tmpCfg -Force -ErrorAction SilentlyContinue }
        if (@($script:B6Tasks).Count -gt 0) {
            if (-not (Resume-AccountTasks 'B.6i')) { $script:B6ResumeFailed = $true }
        }
        # N4: nennt doctor vorher keine policy_version (<= 0), nur WARN;
        # FAIL nur bei einem Wert > 0, der sich aendert.
        if ($tmpCfg) {
            $pv1 = Get-PolicyVersion $script:ExeFull
            if ($pv0 -le 0) {
                Add-Warn 'B.6j' ('policy_version vor B.6 nicht lesbar (' + $pv0 + '); unveraendert nicht pruefbar (nachher ' + $pv1 + ')')
            } elseif ($pv1 -le 0) {
                Add-Warn 'B.6j' ('policy_version nach B.6 nicht lesbar (vorher ' + $pv0 + ')')
            } else {
                Add-Check 'B.6j' 'policy_version durch den sync mit der Kopie unveraendert (die Kopie liegt neben config.toml und liest dieselbe policy.toml)' ($pv1 -eq $pv0) ('vorher ' + $pv0 + ', nachher ' + $pv1)
            }
        }
    }
}

# ---- B.1 Vorlagedatum (A13 Teil 1)

function Invoke-B1Start {
    Write-Log ('--- B.1: Vorlagedatum jetzt + ' + $script:HoldMinutes + ' min: gehalten, nach einem vollstaendigen Lauf keine Kopie; Abschluss nach B.4')
    if (-not $AgentKeyFile) { Add-Skip 'B.1' 'ohne -AgentKeyFile'; return }
    $until = [DateTimeOffset]::UtcNow.AddMinutes($script:HoldMinutes)
    $hu = Format-Rfc3339 $until
    $c = New-AgentDraft 'B.1a' ('Probe-Entwurf mit hold_until (jetzt + ' + $script:HoldMinutes + ' min) ueber MCP angelegt') @{ kind = 'new'; to = @($SelfAddress); subject = (Get-ProbeSubject 'B.1'); body_markdown = "Hallo,`n`ndas ist Abnahme D19 Teil B.1 (Vorlagedatum). Nichts tun.`n`nViele Gruesse"; hold_until = $hu }
    $id = $c.Id
    if (-not $id) { Stop-Step 'kein Probe-Entwurf' }
    $r = $c.R
    $outUntil = ConvertTo-Dto $r.hold_until
    $okOut = ([string] $r.remote -eq 'held' -and $null -ne $outUntil -and [math]::Abs(($outUntil - $until).TotalSeconds) -le 2 -and ([string] $r.hold_by).StartsWith('key:') -and ([string] $r.remote_note).StartsWith('held until '))
    Add-Check 'B.1b' ('mail_create_draft: remote held, hold_until = ' + $hu + ', hold_by key:<name>, remote_note "held until ..."') $okOut ('remote ' + [string] $r.remote + ', hold_until ' + [string] $r.hold_until + ', hold_by beginnt mit key: ' + ([string] $r.hold_by).StartsWith('key:') + ', remote_note beginnt mit "held until ": ' + ([string] $r.remote_note).StartsWith('held until '))
    $script:B1Draft = $id
    $script:B1Until = $until
    if ($null -ne $outUntil) { $script:B1Until = $outUntil }
    $l = Get-Drafts $script:ExeFull @('draft', 'pending_approval', 'ready')
    $mine = @($l.List | Where-Object { [string] $_.Id -eq $id })
    $d = Get-DraftDetail $script:ExeFull $id
    $okList = ($mine.Count -eq 1 -and $mine[0].Remote -eq 'held' -and [bool] $mine[0].HoldUntil -and $null -ne $d -and [string] $d.remote -eq 'held' -and [bool] ([string] $d.hold_until))
    Add-Check 'B.1c' 'draft list --json und draft show --json: remote held mit hold_until' $okList ('draft list: ' + $(if ($mine.Count -eq 1) { 'remote ' + $mine[0].Remote + ', hold_until gesetzt ' + [bool] $mine[0].HoldUntil } else { 'nicht gefunden' }) + "`n" + (Format-DraftState $d))
    $run = Wait-FullRun $SelfAccount $WaitRunMinutes
    $d = Get-DraftDetail $script:ExeFull $id
    $inDrafts = $false
    if ($null -ne $d -and [string] $d.message_id) { $inDrafts = Test-AnyDraftsCopy ([string] $d.message_id) }
    if ([DateTimeOffset]::UtcNow -ge $script:B1Until) {
        Add-Info 'B.1d' ('nicht pruefbar: der vollstaendige Lauf endete erst nach hold_until (' + $run.Why + '); der Abschluss nach B.4 zaehlt')
        return
    }
    $okHeld = ($run.Ok -and $null -ne $d -and [string] $d.remote -eq 'held' -and ($null -eq $d.remote_uid -or [int64] $d.remote_uid -eq 0) -and -not $inDrafts)
    Add-Check 'B.1d' 'nach einem vollstaendigen Lauf (vor hold_until): weiter remote held, keine Kopie im Entwuerfe-Ordner' $okHeld ((Format-DraftState $d) + "`nKopie mit der Message-ID unter Rolle drafts: " + $inDrafts + "`n" + $run.Why)
}

# Abschluss von B.1 (nach B.4): OK, wenn im Audit drafts.hold_released mit
# Ausgang pushed hoechstens -WaitPushMinutes nach hold_until steht
# (Zeitstempel aus dem Audit), auch wenn die Pruefung spaeter laeuft.
function Invoke-B1Final {
    Write-Log '--- B.1 (Abschluss): Ablage am Vorlagedatum'
    $id = $script:B1Draft
    $until = $script:B1Until
    $limit = $until.AddMinutes($WaitPushMinutes)
    $ev = $null
    $lastRequest = (Get-Date).AddMinutes(-10)
    while ($true) {
        $au = Get-DraftAudit 'drafts.hold_released' $id
        $ev = @($au.Events) | Select-Object -Last 1
        if ($null -ne $ev) { break }
        if ([DateTimeOffset]::UtcNow -gt $limit.AddMinutes(1)) { break }
        if ([DateTimeOffset]::UtcNow -ge $until -and ((Get-Date) - $lastRequest).TotalSeconds -ge 120) { Request-Sync $SelfAccount; $lastRequest = Get-Date }
        Start-Sleep -Seconds 20
    }
    if ($null -eq $ev) {
        $d = Get-DraftDetail $script:ExeFull $id
        Add-Check 'B.1e' ('Audit drafts.hold_released mit Ausgang pushed hoechstens ' + $WaitPushMinutes + ' min nach hold_until') $false ('kein drafts.hold_released bis ' + (Format-At $limit) + "`n" + (Format-DraftState $d))
        Stop-Step 'nicht am Vorlagedatum abgelegt'
    }
    $outcome = [string] $ev.reason
    if (-not $outcome -and $null -ne $ev.params) { $outcome = [string] $ev.params.outcome }
    $at = ConvertTo-Dto $ev.ts
    $late = '?'
    if ($null -ne $at) { $late = [string] [int] ($at - $until).TotalSeconds }
    $okEv = ($outcome -eq 'pushed' -and $null -ne $at -and $at -le $limit)
    Add-Check 'B.1e' ('Audit drafts.hold_released mit Ausgang pushed hoechstens ' + $WaitPushMinutes + ' min nach hold_until (Zeitstempel aus dem Audit)') $okEv ('Ausgang ' + $outcome + ', ' + $late + ' s nach hold_until')
    $w = Wait-MirrorCopy $id $WaitPushMinutes
    $d = $w.Detail
    $okC = ($w.Ok -and $null -ne $d -and -not [string] $d.hold_until)
    Add-Check 'B.1f' 'danach remote pushed, Kopie im Spiegel des Entwuerfe-Ordners, hold_until nicht mehr gesetzt' $okC ($w.Why + "`n" + (Format-DraftState $d))
}

# ---- B.2 Ablehnungsprobe (A13 Teil 1 (a))

function Invoke-B2 {
    Write-Log '--- B.2: hold_until an einem abgelegten Entwurf: Vergangenheit -> invalid_input, Zukunft -> copy_in_drafts, nichts geaendert'
    if (-not $AgentKeyFile) { Add-Skip 'B.2' 'ohne -AgentKeyFile'; return }
    $c = New-AgentDraft 'B.2a' 'Probe-Entwurf ueber MCP angelegt (neue Mail an die eigene Adresse)' @{ kind = 'new'; to = @($SelfAddress); subject = (Get-ProbeSubject 'B.2'); body_markdown = "Hallo,`n`ndas ist Abnahme D19 Teil B.2 (Ablehnungsprobe).`n`nViele Gruesse" }
    $id = $c.Id
    if (-not $id) { Stop-Step 'kein Probe-Entwurf' }
    $w = Wait-MirrorCopy $id $WaitPushMinutes
    Add-Check 'B.2b' ('Entwurf ' + $id + ': Kopie abgelegt und im Spiegel des Entwuerfe-Ordners') $w.Ok $w.Why
    if (-not $w.Ok) { Stop-Step 'Kopie nicht abgelegt' }
    $uid0 = $w.Uid
    $past = Format-Rfc3339 ([DateTimeOffset]::UtcNow.AddHours(-1))
    $u = Update-AgentDraft 'B.2c' @{ draft_id = [int64] $id; hold_until = $past }
    Add-Check 'B.2c' 'mail_update_draft mit hold_until in der Vergangenheit -> Eingabefehler (invalid_input)' ((-not $u.Ok) -and $u.Reason -eq 'invalid_input') ('angenommen: ' + $u.Ok + ', Grund ' + $u.Reason)
    $fut = Format-Rfc3339 ([DateTimeOffset]::UtcNow.AddMinutes($script:HoldMinutes))
    $u = Update-AgentDraft 'B.2d' @{ draft_id = [int64] $id; hold_until = $fut }
    Add-Check 'B.2d' 'mail_update_draft mit hold_until = jetzt + 10 min an einem abgelegten Entwurf -> abgelehnt mit copy_in_drafts' ((-not $u.Ok) -and $u.Reason -eq 'copy_in_drafts') ('angenommen: ' + $u.Ok + ', Grund ' + $u.Reason)
    $d = Get-DraftDetail $script:ExeFull $id
    $mine = Get-ActionsOfDraft $id
    $still = $false
    if ($null -ne $d -and [string] $d.message_id) { $still = Test-CopyInMirror ([string] $d.message_id) $uid0 }
    $okN = ($null -ne $d -and [string] $d.remote -eq 'pushed' -and $null -ne $d.remote_uid -and [int64] $d.remote_uid -eq $uid0 -and -not [string] $d.hold_until -and $mine -eq 0 -and $still)
    Add-Check 'B.2e' 'nichts geaendert: remote pushed mit derselben UID, kein hold_until, Kopie weiter im Entwuerfe-Ordner, keine Aktion' $okN ((Format-DraftState $d) + "`nKopie im Spiegel: " + $still + ', Aktionen mit diesem draft_id: ' + $mine)
    $human = -not $script:AgentTrash
    $r = Invoke-DraftCloseRetry 'discard' $id '' 'B.2f' -Human:$human
    $d2 = Get-DraftDetail $script:ExeFull $id
    Add-Check 'B.2f' ('drafts.discard ' + $id + ' (' + $r.Via + $(if ($human) { ', als Mensch: [delete] agent_may erlaubt dem Agenten keinen Papierkorb' } else { '' }) + '): geschlossen') ($r.Ok -and $null -ne $d2 -and [string] $d2.status -eq 'abandoned') ('Grund ' + $r.Reason + ', copies ' + $r.Copies + ', action_id ' + $r.ActionId + "`n" + (Format-DraftState $d2))
    if ($r.Ok -and $r.ActionId -gt 0) { [void] (Test-CleanupAction 'B.2g' ([string] $r.ActionId) 'draft_discard' $id ([double] $WaitCleanupMinutes)) }
}

# ---- B.3 Fotos (A13 Teil 2; Mensch an der CLI)

function Invoke-B3 {
    Write-Log '--- B.3: Fotos (has_photos, has:photo, image je Anhang, has_attachments unveraendert)'
    if (-not $PhotoMessage) { Add-Skip 'B.3' 'ohne -PhotoMessage <ID> (eine Mail aus der Gmail-App mit Foto; die ID nennt der Betreiber beim Aufruf)'; return }
    $m = Get-MessageView $PhotoMessage
    if ($null -eq $m) {
        Add-Check 'B.3a' ('show ' + $PhotoMessage + ' --json lesbar') $false 'Bedienfehler wahrscheinlich: falsche ID'
        Stop-Step 'Nachricht nicht lesbar'
    }
    $atts = @(Get-Arr $m.attachments)
    $photos = @($atts | Where-Object { [string] $_.image -eq 'photo' })
    $others = @($atts | Where-Object { [string] $_.image -eq 'other' })
    Add-Check 'B.3a' ('show ' + $PhotoMessage + ' --json: has_photos true, mindestens ein Anhang mit image photo') ([bool] $m.has_photos -and $photos.Count -gt 0) ('has_photos ' + [bool] $m.has_photos + ', Anhaenge ' + $atts.Count + ', image photo ' + $photos.Count + ', image other ' + $others.Count + ', has_attachments ' + [bool] $m.has_attachments)
    $acc = [string] $m.account
    $tid = [string] $m.thread_id
    $q = 'has:photo'
    if ($tid) { $q = 'thread:' + $tid + ' has:photo' }
    $r = Invoke-Pk $script:ExeFull @('search', $q, '-a', $acc, '--limit', '200', '--json', '--fields', 'id,has_photos,has_attachments') -TimeoutSec 600
    $hit = $null
    foreach ($line in ($r.Out -split "`r?`n")) {
        $t = $line.Trim()
        if (-not $t.StartsWith('{')) { continue }
        $o = Get-Json $t
        if ($null -ne $o -and [string] $o.id -eq $PhotoMessage) { $hit = $o }
    }
    Add-Check 'B.3b' ('search "has:photo" (im Verlauf der Nachricht) findet ' + $PhotoMessage + ', Treffer mit has_photos true') ($null -ne $hit -and [bool] $hit.has_photos) ('exit ' + $r.Exit + ', gefunden: ' + ($null -ne $hit))
    $q2 = 'has:attachment'
    if ($tid) { $q2 = 'thread:' + $tid + ' has:attachment' }
    $r2 = Invoke-Pk $script:ExeFull @('search', $q2, '-a', $acc, '--limit', '200', '--json', '--fields', 'id') -TimeoutSec 600
    $inA = $false
    foreach ($line in ($r2.Out -split "`r?`n")) {
        $t = $line.Trim()
        if (-not $t.StartsWith('{')) { continue }
        $o = Get-Json $t
        if ($null -ne $o -and [string] $o.id -eq $PhotoMessage) { $inA = $true }
    }
    $hitA = $(if ($null -ne $hit) { [bool] $hit.has_attachments } else { [bool] $m.has_attachments })
    Add-Check 'B.3c' 'has_attachments unveraendert (nur Content-Disposition attachment): show, Treffer und has:attachment stimmen ueberein' ($r2.Exit -eq 0 -and $hitA -eq [bool] $m.has_attachments -and $inA -eq [bool] $m.has_attachments) ('has_attachments show ' + [bool] $m.has_attachments + ', Treffer ' + $hitA + ', von has:attachment gefunden ' + $inA)
    $al = Invoke-Pk $script:ExeFull @('attach', 'list', $PhotoMessage, '--json')
    $alj = Get-Json $al.Out
    $same = ($al.Exit -eq 0 -and $null -ne $alj)
    if ($same) {
        foreach ($a in (Get-Arr $alj.attachments)) {
            $x = @($atts | Where-Object { [string] $_.id -eq [string] $a.id }) | Select-Object -First 1
            if ($null -eq $x -or [string] $x.image -ne [string] $a.image) { $same = $false }
        }
    }
    Add-Check 'B.3d' 'attach list --json nennt je Anhang dasselbe image wie show --json' $same ('exit ' + $al.Exit + ', Anhaenge ' + @(Get-Arr $alj.attachments).Count)
    if ($LogoMessage) {
        $lm = Get-MessageView $LogoMessage
        if ($null -eq $lm) {
            Add-Warn 'B.3e' ('show ' + $LogoMessage + ' --json nicht lesbar (falsche ID?)')
        } elseif (-not [bool] $lm.has_photos) {
            $la = @(Get-Arr $lm.attachments)
            Add-Check 'B.3e' ('-LogoMessage ' + $LogoMessage + ': has_photos false (Signatur-Logo ist kein Foto)') $true ('Anhaenge ' + $la.Count + ', image other ' + @($la | Where-Object { [string] $_.image -eq 'other' }).Count)
        } else {
            Add-Warn 'B.3e' ('-LogoMessage ' + $LogoMessage + ': has_photos true; das Logo gilt als Foto (Beleg fuer die Abgrenzung Foto/Logo, Claude meldet es)')
        }
    } else {
        Add-Info 'B.3e' 'ohne -LogoMessage: Abgrenzung Foto/Logo hier nicht belegt'
    }
}

# ---- B.4 Verlauf im Papierkorb und zurueckgeholte Kopie (A13 Teil 3)

function Invoke-B4 {
    Write-Log '--- B.4: Verlauf im Papierkorb (Warnung, thread_in_trash) und zurueckgeholte fruehere Kopie (zwei Handgriffe im Webmail)'
    if (-not $AgentKeyFile) { Add-Skip 'B.4' 'ohne -AgentKeyFile'; return }
    if (-not $script:AgentTrash) { Add-Skip 'B.4' ('[delete] agent_may erlaubt dem Agenten keinen Papierkorb fuer Entwurfskopien (mail_get_policy: delete_agent_may ' + $script:DeleteAgentMay + '); ohne Papierkorb-Aktion draft_update ist B.4 nicht pruefbar'); return }
    Add-Info 'B.4a' ('JETZT: im Webmail eine kurze Mail mit dem Betreff "D19 Probe B.4" an die eigene Adresse senden (der Mensch sendet, nicht PostKauz), dann diese Konversation in den Papierkorb legen. Das Skript sucht sie bis zu ' + $WaitEditMinutes + ' Minuten (-WaitEditMinutes; Betreff, Rolle trash).')
    $f = Find-ProbeMail 'D19 Probe B.4' 'trash' $WaitEditMinutes
    Add-Check 'B.4b' 'Probe-Mail im Papierkorb gefunden (Betreff, Rolle trash)' $f.Ok $(if ($f.Ok) { 'Nachricht ' + $f.Id + ', Datum ' + (Format-At $f.At) } else { 'nicht gefunden: Bedienfehler wahrscheinlich (nicht gesendet, anderer Betreff, nicht in den Papierkorb gelegt) oder kein Lauf in der Frist' })
    if (-not $f.Ok) { Stop-Step 'keine Probe-Mail im Papierkorb' }
    $c = New-AgentDraft 'B.4c' 'Antwort-Entwurf auf die Probe-Mail ueber MCP angelegt (an die eigene Adresse)' @{ kind = 'reply'; in_reply_to = [int64] $f.Id; derive_recipients = $false; to = @($SelfAddress); body_markdown = "Hallo,`n`ndas ist Abnahme D19 Teil B.4 (Antwort, Verlauf im Papierkorb). Nicht senden.`n`nViele Gruesse" }
    $id = $c.Id
    if (-not $id) { Stop-Step 'kein Probe-Entwurf' }
    $script:B4Draft = $id
    $r = $c.R
    $tit = $r.thread_in_trash
    $okW = ((Test-TrashWarning $r) -and $null -ne $tit -and [bool] $tit.original)
    Add-Check 'B.4d' 'mail_create_draft: Warnung "Gmail may file the sent reply in the trash too" und thread_in_trash.original true' $okW ('Warnung: ' + (Test-TrashWarning $r) + ', thread_in_trash: ' + $(if ($null -ne $tit) { 'original ' + [bool] $tit.original + ', others ' + [string] $tit.others + ', own_copies ' + [string] $tit.own_copies } else { 'fehlt (kein Gmail-Konto oder Mail nicht im Papierkorb?)' }))
    $w = Wait-MirrorCopy $id $WaitPushMinutes
    if (-not $w.Ok) {
        $d = Get-DraftDetail $script:ExeFull $id
        $locs = @()
        if ($null -ne $d) { $locs = @(Get-MirrorLocations ([string] $d.message_id)) }
        if (@($locs | Where-Object { $_.Role -eq 'trash' }).Count -gt 0) {
            Add-Warn 'B.4e' 'die Ablage der Antwort liegt laut Spiegel gleich im Papierkorb (Gmail mit einer Konversation im Papierkorb; Vermutung aus A13 Teil 5): benannter WARN, kein FAIL; B.4f bis B.4m entfallen' ((Format-DraftState $d) + "`nRollen: " + ((@($locs | ForEach-Object { $_.Role } | Sort-Object -Unique)) -join ', '))
            Stop-Step 'Ablage im Papierkorb; der Entwurf wird in B.9 verworfen'
        }
        Add-Check 'B.4e' ('Entwurf ' + $id + ': Kopie der Antwort im Entwuerfe-Ordner') $false $w.Why
        Stop-Step 'Kopie nicht abgelegt'
    }
    Add-Check 'B.4e' ('Entwurf ' + $id + ': Kopie der Antwort im Entwuerfe-Ordner') $true $w.Why
    $uid0 = $w.Uid
    $u = Update-ProbeDraft $id "Hallo,`n`ndas ist Abnahme D19 Teil B.4 (Antwort, Verlauf im Papierkorb). Ein Satz mehr. Nicht senden.`n`nViele Gruesse" -Nr 'B.4f'
    Add-Check 'B.4f' ('mail_update_draft ' + $id + ' (ein Satz) ok') $u.Ok ('Grund ' + $u.Reason)
    if (-not $u.Ok) { Stop-Step 'update abgelehnt' }
    $w2 = Wait-MirrorCopy $id $WaitPushMinutes -NotUid $uid0
    Add-Check 'B.4g' 'neue Kopie abgelegt und gespiegelt' $w2.Ok $w2.Why
    if (-not $w2.Ok) { Stop-Step 'neue Kopie nicht abgelegt' }
    $aid = ''
    $deadline = (Get-Date).AddMinutes([math]::Max($WaitCleanupMinutes, 2) + 1)
    while ((Get-Date) -lt $deadline) {
        $dd = Get-DraftDetail $script:ExeFull $id
        foreach ($a in (Get-Arr $dd.cleanup_action_ids)) {
            $v = Get-ActionView $script:ExeFull ([string] $a)
            if ($null -ne $v -and [string] $v.source -eq 'draft_update' -and @(Get-Arr $v.targets | Where-Object { [int64] $_.uid -eq $uid0 }).Count -gt 0) { $aid = [string] $a }
        }
        if ($aid) { break }
        Start-Sleep -Seconds 10
    }
    if (-not $aid) {
        Add-Check 'B.4h' ('Papierkorb-Aktion draft_update fuer die fruehere Kopie (uid ' + $uid0 + ') angelegt') $false (Format-DraftState (Get-DraftDetail $script:ExeFull $id))
        Stop-Step 'keine Papierkorb-Aktion'
    }
    if (-not (Test-CleanupAction 'B.4h' $aid 'draft_update' $id ([double] $WaitCleanupMinutes) $uid0)) { Stop-Step 'fruehere Kopie nicht im Papierkorb' }
    $before = @(Get-Arr (Get-DraftDetail $script:ExeFull $id).cleanup_action_ids | ForEach-Object { [string] $_ })
    Add-Info 'B.4i' ('JETZT: im Webmail den Papierkorb oeffnen und die Konversation "D19 Probe B.4" in den Posteingang verschieben (Gmail: Konversation markieren, "In Posteingang verschieben"). Nicht senden, nichts loeschen. Das Skript wartet bis zu ' + $WaitEditMinutes + ' Minuten, bis die Warnung weg ist.')
    $deadline = (Get-Date).AddMinutes($WaitEditMinutes)
    $lastRequest = Get-Date
    $gone = $false
    $d = $null
    while ((Get-Date) -lt $deadline) {
        Start-Sleep -Seconds 15
        $d = Get-DraftDetail $script:ExeFull $id
        if ($null -ne $d -and -not (Test-TrashWarning $d) -and $null -eq $d.thread_in_trash) { $gone = $true; break }
        if (((Get-Date) - $lastRequest).TotalSeconds -ge 120) { Request-Sync $SelfAccount; $lastRequest = Get-Date }
    }
    if (-not $gone) {
        Add-Check 'B.4j' 'Warnung weg (kein thread_in_trash, keine Warnung "Gmail may file ...")' $false ((Format-DraftState $d) + "`nnoch da: wahrscheinlich Bedienfehler (Konversation nicht aus dem Papierkorb geholt) oder kein vollstaendiger Lauf in der Frist")
        Stop-Step 'Warnung noch da; wiederholen mit -Steps B.4'
    }
    $run = Wait-FullRun $SelfAccount $WaitRunMinutes
    $d = Get-DraftDetail $script:ExeFull $id
    Add-Check 'B.4j' 'Warnung weg (kein thread_in_trash, keine Warnung "Gmail may file ..."), nach einem vollstaendigen Lauf' ($null -ne $d -and -not (Test-TrashWarning $d) -and $null -eq $d.thread_in_trash) ((Format-DraftState $d) + "`n" + $run.Why)
    $cur = [int64] 0
    if ($null -ne $d -and $null -ne $d.remote_uid) { $cur = [int64] $d.remote_uid }
    $older = @(Get-Arr $d.older_copy_uids | ForEach-Object { [int64] $_ })
    Add-Check 'B.4l' ('older_copy_uids ohne die aktuelle remote_uid (' + $cur + ')') ($cur -gt 0 -and $older -notcontains $cur) ('older_copy_uids: ' + (Format-Ids $older))
    $rest = @(Get-Arr $d.restored_copy_uids | ForEach-Object { [int64] $_ })
    if ($rest.Count -eq 0) {
        Add-Info 'B.4k' 'die fruehere Kopie kehrte nicht in den Entwuerfe-Ordner zurueck (Gmail holte sie nicht mit der Konversation zurueck; Beleg fuer B6); B.4m entfaellt'
        return
    }
    $au = Get-DraftAudit 'drafts.remote_check' $id
    $nR = @($au.Events | Where-Object { [string] $_.reason -eq 'restored' }).Count
    $okR = (([string] $d.remote_note).Contains('came back from the trash in the mail client') -and $nR -gt 0)
    Add-Check 'B.4k' ('fruehere Kopie zurueckgeholt: restored_copy_uids (' + $rest.Count + '), remote_note "came back from the trash in the mail client", Audit drafts.remote_check restored') $okR ('restored_copy_uids: ' + (Format-Ids $rest) + ', remote_note mit dem Satz: ' + ([string] $d.remote_note).Contains('came back from the trash in the mail client') + ', Audit restored: ' + $nR)
    $script:B4Restored = $true
    # Muster "B.4 vor B.3" (Gegenpruefung D18): "noch da" pruefen, bevor B.9
    # den Entwurf verwirft.
    $run2 = Wait-FullRun $SelfAccount $WaitRunMinutes
    $d2 = Get-DraftDetail $script:ExeFull $id
    $rest2 = @(Get-Arr $d2.restored_copy_uids | ForEach-Object { [int64] $_ })
    $still = $true
    foreach ($x in $rest) { if (-not (Test-CopyInMirror ([string] $d2.message_id) $x)) { $still = $false } }
    $newActs = @()
    foreach ($a in (Get-Arr $d2.cleanup_action_ids)) {
        if ($before -contains [string] $a) { continue }
        $v = Get-ActionView $script:ExeFull ([string] $a)
        if ($null -ne $v -and @(Get-Arr $v.targets | Where-Object { $rest -contains [int64] $_.uid }).Count -gt 0) { $newActs += [string] $a }
    }
    Add-Check 'B.4m' 'nach einem weiteren vollstaendigen Lauf: die zurueckgeholte Kopie liegt noch im Entwuerfe-Ordner, keine neue Papierkorb-Aktion fuer sie' ($run2.Ok -and $rest2.Count -ge $rest.Count -and $still -and $newActs.Count -eq 0) ('restored_copy_uids jetzt: ' + (Format-Ids $rest2) + ', im Spiegel unter Rolle drafts: ' + $still + ', neue Aktionen fuer sie: ' + (Format-Ids $newActs) + "`n" + $run2.Why)
}

# ---- B.5 (optional) Antwort im Webmail senden (Messung fuer B5, nur INFO)

function Invoke-B5 {
    Write-Log '--- B.5 (optional): Antwort im Webmail gesendet, nachdem eine fruehere Kopie im Papierkorb liegt (nur INFO)'
    if (-not $AgentKeyFile) { Add-Skip 'B.5' 'ohne -AgentKeyFile'; return }
    if (-not $script:AgentTrash) { Add-Skip 'B.5' ('[delete] agent_may erlaubt dem Agenten keinen Papierkorb (delete_agent_may ' + $script:DeleteAgentMay + ')'); return }
    Add-Info 'B.5a' ('JETZT: im Webmail eine kurze Mail mit dem Betreff "D19 Probe B.5" an die eigene Adresse senden; sie bleibt im Posteingang. Das Skript sucht sie bis zu ' + $WaitEditMinutes + ' Minuten.')
    $f = Find-ProbeMail 'D19 Probe B.5' 'inbox' $WaitEditMinutes
    if (-not $f.Ok) { Add-Info 'B.5b' 'Probe-Mail im Posteingang nicht gefunden; B.5 endet'; return }
    $c = New-AgentDraft 'B.5b' 'Antwort-Entwurf auf die Probe-Mail ueber MCP angelegt' @{ kind = 'reply'; in_reply_to = [int64] $f.Id; derive_recipients = $false; to = @($SelfAddress); body_markdown = "Hallo,`n`ndas ist Abnahme D19 Teil B.5 (Antwort).`n`nViele Gruesse" }
    $id = $c.Id
    if (-not $id) { return }
    $w = Wait-MirrorCopy $id $WaitPushMinutes
    if (-not $w.Ok) { Add-Info 'B.5c' ('keine Kopie abgelegt: ' + $w.Why); return }
    $u = Update-ProbeDraft $id "Hallo,`n`ndas ist Abnahme D19 Teil B.5 (Antwort). Ein Satz mehr.`n`nViele Gruesse" -Nr 'B.5c'
    $w2 = Wait-MirrorCopy $id $WaitPushMinutes -NotUid $w.Uid
    Start-Sleep -Seconds ([int] ([math]::Max($WaitCleanupMinutes, 2) * 60))
    Add-Info 'B.5c' ('Aenderung: ok ' + $u.Ok + ', neue Kopie ' + $w2.Ok) (Format-DraftState (Get-DraftDetail $script:ExeFull $id))
    Add-Info 'B.5d' ('JETZT: im Webmail den Entwurf "Re: D19 Probe B.5" oeffnen und SENDEN (der Mensch sendet, nicht PostKauz). Das Skript wartet bis zu ' + $WaitEditMinutes + ' Minuten.')
    $m = Wait-DraftState $id $WaitEditMinutes { param($x) -not (Test-OpenStatus ([string] $x.status)) }
    $run = Wait-FullRun $SelfAccount $WaitRunMinutes
    $d = Get-DraftDetail $script:ExeFull $id
    $sentRoles = '(keine gesendete Nachricht vermerkt)'
    if ($null -ne $d -and $null -ne $d.sent_message_id -and [int64] $d.sent_message_id -gt 0) {
        $sm = Get-MessageView ([string] $d.sent_message_id)
        if ($null -ne $sm) { $sentRoles = ((@(Get-Arr $sm.mailboxes | ForEach-Object { [string] $_.role } | Sort-Object -Unique)) -join ', ') }
    }
    $om = Get-MessageView $f.Id
    $origRoles = '(nicht lesbar)'
    if ($null -ne $om) { $origRoles = ((@(Get-Arr $om.mailboxes | ForEach-Object { [string] $_.role } | Sort-Object -Unique)) -join ', ') }
    Add-Info 'B.5e' ('nach einem vollstaendigen Lauf: Entwurf ' + $(if ($null -ne $d) { [string] $d.status + ', closed_reason ' + [string] $d.closed_reason } else { '?' }) + '; Rollen der gesendeten Antwort: ' + $sentRoles + '; Rollen des Originals: ' + $origRoles + ' (Messung fuer B5, kein Fehler)') $run.Why
}

# ---- B.9 Aufraeumen (K-c: in finally, auch bei totem MCP)

function Invoke-B9 {
    Write-Log '--- B.9: Aufraeumen: offene Probe-Entwuerfe verwerfen (auch gehaltene und missing)'
    $lines = @()
    $open = @()
    $ids = @($script:ProbeDrafts | Select-Object -Unique)
    foreach ($x in $ids) {
        try {
            $dd = Get-DraftDetail $script:ExeFull $x
            if ($null -eq $dd) { $lines += ('draft ' + $x + ': draft show nicht lesbar'); $open += $x; continue }
            $st = [string] $dd.status
            $rm = [string] $dd.remote
            if (-not (Test-OpenStatus $st)) { $lines += ('draft ' + $x + ': schon ' + $st + ' (remote ' + $rm + ')'); continue }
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
    Add-Info 'B.9' ('Probe-Entwuerfe dieser Abnahme: ' + $ids.Count + $(if ($script:McpDead) { ' (MCP tot: ' + $script:McpDead + '; verworfen als Mensch an der CLI)' } elseif (-not $script:AgentTrash) { ' ([delete] agent_may erlaubt dem Agenten keinen Papierkorb: verworfen als Mensch an der CLI)' } else { '' })) ($(if ($lines.Count -gt 0) { $lines -join "`n" } else { '(keine)' }))
    if ($open.Count -gt 0) {
        Add-Info 'B.9b' ('noch offene Probe-Entwuerfe: ' + (Format-Ids $open) + '. Aufraeumen nach abnahme_D19.md Abschnitt 7.')
    }
    if ($script:B4Restored -and $script:B4Draft) {
        Add-Info 'B.9c' ('die in B.4 zurueckgeholte fruehere Kopie von Entwurf ' + $script:B4Draft + ' bleibt (PostKauz legt sie nicht noch einmal in den Papierkorb); der Mensch entfernt sie: postkauz draft cleanup ' + $script:B4Draft + ' (abnahme_D19.md Abschnitt 7)')
    }
    Add-Info 'B.9d' 'Probe-Mails "D19 Probe B.4"/"D19 Probe B.5" loescht der Mensch im Webmail (abnahme_D19.md Abschnitt 7)'
}

function Invoke-TeilB {
    Write-Log '--- Teil B: Proben im eigenen Konto (Entwuerfe nur an die eigene Adresse, nichts wird gesendet)'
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
    Add-Check 'BV.3' 'mailbox list -a <Konto> --json: Ordner mit Rolle drafts, trash und inbox vorhanden' ($mb.Ok -and $roles -contains 'drafts' -and $roles -contains 'trash' -and $roles -contains 'inbox') ('lesbar: ' + $mb.Ok + ', Ordner: ' + @($mb.Boxes).Count)
    if ($AgentKeyFile) {
        $mcpOk = (Test-Path -LiteralPath $AgentKeyFile) -and (Start-Mcp $AgentKeyFile)
        Add-Check 'BV.4' 'Agentenschluessel: Datei vorhanden, MCP-Sitzung angemeldet (Schluessel nie im Protokoll)' $mcpOk ([string] $script:McpDead)
    } else {
        Add-Info 'BV.4' 'ohne -AgentKeyFile: B.1, B.2, B.4, B.5 und B.6 entfallen (SKIP); B.3 laeuft'
    }
    $w = @(Get-OwnWatch)
    $selfWatch = @($w | Where-Object { @($_.Accounts) -contains '*' -or @($_.Accounts) -icontains $SelfAccount }).Count
    Add-Check 'BV.5' 'sync --watch genau mit -Exe laeuft fuer -SelfAccount (legt ab, fuehrt Aktionen aus)' ($selfWatch -gt 0) ('sync --watch: ' + $w.Count + ', davon fuer das Konto: ' + $selfWatch)
    $pcv = Get-PreviousCopiesValue
    Add-Check 'BV.6' '[draft] previous_copies ist nicht keep (fruehere Kopien gehen in den Papierkorb)' ($pcv -ne 'keep') ('Wert: ' + $(if ($pcv) { $pcv } else { 'nicht gesetzt (Standard trash)' }))
    # [delete] agent_may: darf der Agent Entwurfskopien in den Papierkorb
    # legen? Sonst B.4/B.5 SKIP, B.2 und B.9 verwerfen als Mensch.
    if ($AgentKeyFile -and $null -ne $script:Mcp -and -not $script:McpDead) {
        $p = Invoke-McpTool 'mail_get_policy' @{}
        Test-McpAlive 'BV.8'
        if ($null -ne $p -and -not $p.code -and $null -ne $p.limits) { $script:DeleteAgentMay = [string] $p.limits.delete_agent_may }
        $script:AgentTrash = ($script:DeleteAgentMay -eq 'trash_only')
        Add-Info 'BV.8' ('mail_get_policy: [delete] agent_may = ' + $script:DeleteAgentMay + $(if ($script:AgentTrash) { ' (der Agent darf Entwurfskopien in den Papierkorb legen)' } else { ' (kein Papierkorb fuer den Agenten: B.4 und B.5 SKIP, B.2 und B.9 verwerfen als Mensch an der CLI)' }))
    }
    if ($Steps -contains 'B.6' -and $AgentKeyFile) {
        $script:B6Sel = Get-AccountTasks $SelfAccount
        $n = @($script:B6Sel.Names).Count
        Add-Check 'BV.9' ('B.6: Aufgabe in -Tasks gefunden, die -SelfAccount synct (' + $n + $(if ($script:B6Sel.All) { ', mit sync --watch --all: waehrend B.6 ruht der Dauerbetrieb aller Konten' } else { '' }) + ')') ($n -gt 0) ('Aufgaben in -Tasks: ' + $Tasks.Count + $(if ($n -gt 0) { ', fuer das Konto: ' + ((@($script:B6Sel.Names | ForEach-Object { Get-TaskLabel $_ })) -join ', ') } else { "`nBedienfehler wahrscheinlich: -Tasks fehlt oder nennt die Aufgabe des Kontos nicht" }))
    }
    $unknownSteps = @($Steps | Where-Object { @('B.1', 'B.2', 'B.3', 'B.4', 'B.5', 'B.6') -notcontains $_ })
    if ($unknownSteps.Count -gt 0) { Add-Warn 'BV.10' ('unbekannte Schritte in -Steps (ignoriert): ' + ($unknownSteps -join ', ')) }
    if ($script:NFail -gt 0) { Stop-D19 'Voraussetzungen fehlen' }
    Set-AuditMark $script:ExeFull 'BV.7' ([DateTimeOffset]::Now)
    try {
        # A13 Teil 5: B.6 zuerst (haelt die Aufgabe des Kontos kurz an; B.1
        # braucht sie fuer die Ablage am Zeitpunkt), dann B.1 anstossen, B.2
        # bis B.4 in der Wartezeit, danach der Abschluss von B.1.
        Invoke-Step 'B.6' { Invoke-B6 }
        if ($script:B6ResumeFailed) { Stop-D19 'B.6: die Aufgabe des Kontos laeuft nicht wieder; B.1 bis B.5 entfallen' }
        Invoke-Step 'B.1' { Invoke-B1Start }
        Invoke-Step 'B.2' { Invoke-B2 }
        Invoke-Step 'B.3' { Invoke-B3 }
        Invoke-Step 'B.4' { Invoke-B4 }
        if ($script:B1Draft -and $null -ne $script:B1Until) { Invoke-Step 'B.1' { Invoke-B1Final } }
        Invoke-Step 'B.5' { Invoke-B5 }
        $script:StepsDone = $true
    } finally {
        if (@($script:B6Tasks).Count -gt 0) {
            try { [void] (Resume-AccountTasks 'B.6z') } catch { Write-TasksOff ('B.6: Wiedereinschalten scheiterte: ' + $_.Exception.Message) @($script:B6Tasks) 'von Hand einschalten (Aufgabenplanung, Aufgabe, Rechtsklick, Aktivieren, dann Ausfuehren)' }
        }
        try { Invoke-B9 } catch { Add-Check 'B.9' ('Aufraeumen: ' + $_.Exception.Message) $false }
    }
    $script:CompleteB = $script:StepsDone
}

# ---------------------------------------------------------------- Rueckweg

# betrieb.md 1.7e: kein Schema-Upgrade (Schema 22), keine neue Herkunft
# einer Aktion; die Pruefung aus 1.7c (draft_update/draft_discard) bleibt.
function Invoke-Rueckweg {
    Write-Log '--- Rueckweg: altes Programm zurueck (keine Migration in A13)'
    Add-Check 'R.0' 'aufgehobenes altes Programm vorhanden (postkauz-rc10.exe)' (Test-Path $OldCopy) $OldCopy
    if (-not (Test-Path $OldCopy)) { Stop-D19 'postkauz-rc10.exe fehlt; nichts geaendert' }
    $present = Test-Path $script:ExeFull
    $checkProg = ''
    if ($present) {
        $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
        Add-Check 'R.0b' ('laufendes Programm meldet ' + $ExpectVersion) ($v.Out -match [regex]::Escape($ExpectVersion)) $v.Text
        $checkProg = $script:ExeFull
    } else {
        Add-Info 'R.0b' ($script:ExeFull + ' fehlt (harter Abbruch?); das alte Programm kommt an seine Stelle')
        if ($NewExe -and (Test-Path $NewExe)) {
            $nf = [System.IO.Path]::GetFullPath($NewExe)
            if ((Get-ProgramVersion $nf) -eq $ExpectVersion) { $checkProg = $nf }
        }
    }
    $o = Invoke-Pk $OldCopy @('version') -NoDirs
    Add-Check 'R.0c' ('postkauz-rc10.exe meldet ' + $OldVersion) ($o.Out -match [regex]::Escape($OldVersion)) $o.Text
    Add-Check 'R.0d' '-Tasks und -Accounts angegeben (Pflicht)' ($Tasks.Count -gt 0 -and $Accounts.Count -gt 0) ('Aufgaben: ' + $Tasks.Count + ', Konten: ' + $Accounts.Count)
    $missingTasks = @($Tasks | Where-Object { $null -eq (Get-ScheduledTask -TaskName $_ -ErrorAction SilentlyContinue) })
    Add-Check 'R.0e' 'jede Aufgabe aus -Tasks vorhanden' ($missingTasks.Count -eq 0) ('Aufgaben: ' + $Tasks.Count + ', nicht gefunden: ' + $missingTasks.Count)
    Test-NoBackupTasks 'R.0f'
    Add-Info 'R.0g' ('[extract] in der Konfiguration: ' + (Test-ExtractInConfig) + ' (bleibt: 0.3.0-rc10 kennt es; D19 aendert die Konfiguration nicht)')
    # K3: vor dem ersten aendernden Schritt accounts list mit dem ALTEN
    # Programm gegen -Accounts (prueft zugleich -DataDir und -Config fuer
    # rc10). D19: ohne temporaere Konfiguration (rc10 kennt [extract]).
    $al = Invoke-Pk $OldCopy @('accounts', 'list', '--json')
    $aj = Get-Json $al.Out
    $known = @()
    if ($null -ne $aj -and $null -ne $aj.accounts) { $known = @(Get-Arr $aj.accounts | ForEach-Object { [string] $_.name }) }
    Register-AccountNames $known
    $unknown = @($Accounts | Where-Object { $known -notcontains $_ })
    $notGiven = @($known | Where-Object { $Accounts -notcontains $_ })
    Add-Check 'R.0h' 'accounts list mit dem alten Programm (mit -DataDir und -Config) entspricht genau -Accounts' ($al.Exit -eq 0 -and $Accounts.Count -gt 0 -and $unknown.Count -eq 0 -and $notGiven.Count -eq 0) ('exit ' + $al.Exit + ', angegeben: ' + $Accounts.Count + ', konfiguriert: ' + $known.Count + ', nicht konfiguriert: ' + $unknown.Count + ', konfiguriert, aber nicht angegeben: ' + $notGiven.Count)
    Add-Check 'R.0i' 'neues Programm fuer die Pruefung der Aktionen da (postkauz.exe meldet rc11, sonst -NewExe)' ([bool] $checkProg) $checkProg
    # betrieb.md 1.7e: gehaltene Entwuerfe und zurueckgeholte Kopien vorher
    # nennen; [imap] command_timeout fuer grosse Entwuerfe.
    if ($checkProg) {
        $dj = Get-DoctorJson $checkProg
        if ($null -ne $dj.J) {
            $a = Get-A13Counts $dj.J
            Add-Info 'R.0j' ('gehaltene Entwuerfe: ' + $a.Held + ' (das alte Programm legt sie beim ersten Lauf ab: es kennt draft_hold/... nicht; nicht gefaehrlich, nur zu frueh)') $a.Line
            Add-Info 'R.0l' ('Entwuerfe mit zurueckgeholter frueherer Kopie: ' + @($a.Restored).Count + ' (' + (Format-Ids $a.Restored) + '; das alte Programm kennt draft_restored/... nicht und legt solche Kopien wieder in den Papierkorb, B6; beide Vermerke laesst es liegen)')
        } else {
            Add-Warn 'R.0j' ('doctor --json mit dem neuen Programm nicht lesbar (exit ' + $dj.Exit + '); gehaltene Entwuerfe nicht gezaehlt')
        }
    }
    $ct = Get-CommandTimeout
    Add-Info 'R.0k' ('[imap] command_timeout in der Konfiguration: ' + $(if ($ct.Present) { $ct.Value } else { 'nicht gesetzt' }) + ' (0.3.0-rc10 braucht fuer grosse Entwuerfe etwa 3 min: command_timeout = "3m"; sonst legt es Entwuerfe ab etwa 10 MB nie ab, betrieb.md 1.7e)')
    if ($script:NFail -gt 0) { Stop-D19 'Rueckweg nicht moeglich; nichts geaendert' }
    # K-d: laufende Sicherung abwarten, bevor Aufgaben angehalten werden.
    if (-not (Wait-NoBackup 'R.0m')) { Stop-D19 'eine Sicherung (postkauz backup) laeuft noch; nichts geaendert' }
    foreach ($tn in $Tasks) { $script:WasEnabled[$tn] = $true }
    $script:Changed = $true
    Stop-Tasks 'R.1'
    if ($script:NFail -gt 0) {
        # W3: nichts getauscht; laeuft rc11 noch an seinem Platz, Aufgaben
        # wieder an (wie Teil A 1.1).
        if ($present) { $script:RestartNew = $true }
        Stop-D19 'es laeuft noch ein postkauz oder ein Hilfsskript; nichts getauscht'
    }
    # betrieb.md 1.7c/1.7e: nach dem Anhalten und vor dem Tausch mit dem
    # NEUEN Programm (vollstaendiger sync je Konto, hoechstens drei
    # Durchgaenge).
    if (-not (Clear-DraftActions $checkProg 'R.2')) {
        if ($present) { $script:RestartNew = $true }
        else { $script:KeepTasksOff = $true }
        Stop-D19 'Aktion der Herkunft draft_update/draft_discard bleibt offen; Rueckweg abgebrochen, nichts getauscht (Aufgaben laufen mit dem neuen Programm weiter, betrieb.md 1.7c)'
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
        Stop-D19 'Rueckweg gescheitert; Aufgaben bleiben AUS (von Hand nach abnahme_D19.md Abschnitt 6 weiter)'
    }
    if ($KeepStdioMcp) {
        Add-Info 'R.3c' 'Der stdio-MCP der Claude-App laeuft bis zum naechsten Neustart der App mit dem bisherigen Programm.'
    }
    $v = Invoke-Pk $script:ExeFull @('version') -NoDirs
    $d = Get-Doctor $script:ExeFull
    Add-Check 'R.4' ('altes Programm laeuft mit der Datenbank: ' + $OldVersion + ', database ok, Schema 22') ($v.Out -match [regex]::Escape($OldVersion) -and $d.Database -eq 'ok' -and $d.Schema -eq 22) ($v.Text + "`ndatabase " + $d.Database + ', schema ' + $d.Schema)
    if ($script:NFail -gt 0) {
        $script:KeepTasksOff = $true
        Stop-D19 'R.4 nicht in Ordnung; kein sync, Aufgaben bleiben AUS (von Hand nach abnahme_D19.md Abschnitt 6 weiter)'
    }
    [void] (Invoke-SyncRun $script:ExeFull 'R.5' ('Rueckweg mit ' + $OldVersion))
    if ($script:NFail -gt 0) {
        $script:KeepTasksOff = $true
        Stop-D19 'R.5 nicht in Ordnung; Aufgaben bleiben AUS (von Hand nach abnahme_D19.md Abschnitt 6 weiter)'
    }
    Add-Info 'R.6' 'Fall: ohne Migration (Schema 22), keine neue Herkunft einer Aktion. Mit rc11 verschobene Kopien bleiben im Papierkorb, geschlossene Entwuerfe bleiben geschlossen. rc10 kennt die Vermerke draft_hold/... und draft_restored/... nicht und laesst beide liegen: gehaltene Entwuerfe legt es beim ersten Lauf ab (zu frueh, nicht gefaehrlich), zurueckgeholte Kopien legt es wieder in den Papierkorb (B6); ein veralteter draft_hold/... an einem inzwischen abgelegten Entwurf gilt nach dem naechsten Tausch vorwaerts nicht. Den Vermerk eines gescheiterten Ablageversuchs ueberliest rc10. Fuer grosse Entwuerfe braucht rc10 wieder [imap] command_timeout von etwa 3 min (R.0k).'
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
    Write-Host ('Abnahme D19: ' + ($missing -join ', ') + ' fehlt (Pflicht, kein Standard; Beispiele: Get-Help ' + $MyInvocation.MyCommand.Path + ' -Examples). Nichts geaendert.')
    exit 2
}
$script:ExeFull = [System.IO.Path]::GetFullPath($Exe)
$dir = Split-Path -Parent $script:ExeFull
$script:ExeDir = $dir
$script:SelfAddressFound = ''
if (-not $LogFile) {
    if ($TeilB) { $LogFile = Join-Path $dir 'D19_teilB.txt' } else { $LogFile = Join-Path $dir 'D19_windows.txt' }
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
$OldCopy = Join-Path $dir 'postkauz-rc10.exe'
$script:Swapped = $false
$script:Restarted = $false
$mode = 'Teil A, Umstellung'
if ($Rueckweg) { $mode = 'Rueckweg' }
if ($TeilB) { $mode = 'Teil B' }
Write-Log ('=== Abnahme D19 (' + $mode + '), ' + (Get-Date -Format 'yyyy-MM-dd HH:mm:ss') + ' ===')
Write-Log ('Programm: ' + $script:ExeFull + '; Daten: ' + $DataDir + '; Konfiguration: ' + $Config)
$elevated = $false
try { $elevated = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator) } catch { }
Add-Info '0.0' ('PowerShell mit Administratorrechten: ' + $elevated + ' (Anleitung Abschnitt 3: so wie die Aufgaben angelegt sind)')
Add-Check '0.0a' '-Exe, -DataDir und -Config angegeben und vorhanden (K3: kein Standardwert)' $okDirs ('-Exe vorhanden: ' + (Test-Path -LiteralPath $script:ExeFull -PathType Leaf) + ', -DataDir ist ein Ordner: ' + (Test-Path -LiteralPath $DataDir -PathType Container) + ', -Config ist eine Datei: ' + (Test-Path -LiteralPath $Config -PathType Leaf))

$guard = $false
try {
    if (-not $okDirs) { Stop-D19 'Pfade fehlen; nichts geaendert' }
    if ($TeilB) { Invoke-TeilB } elseif ($Rueckweg) { Invoke-Rueckweg } else { Invoke-Umstellung }
} catch {
    $msg = [string] $_.Exception.Message
    if ($msg.StartsWith('D19-ABBRUCH: ')) {
        Write-Log ('Abbruch: ' + $msg.Substring(13))
    } else {
        Add-Check 'X' ('unerwarteter Fehler im Skript: ' + $msg) $false
    }
} finally {
    $guard = Set-CtrlCGuard $true
    if ($guard -and -not $TeilB) { Add-Info 'E.4' 'Strg+C bis zum Ende des Abschlusses abgeschaltet' }
    # Teil B: hat ein harter Fehler B.6 vor dem Wiedereinschalten verlassen,
    # hier noch einmal (sonst Zeile AUFGABEN AUS).
    if ($TeilB -and @($script:B6Tasks).Count -gt 0) {
        try { [void] (Resume-AccountTasks 'B.6z') } catch { Write-TasksOff ('B.6: Wiedereinschalten scheiterte: ' + $_.Exception.Message) @($script:B6Tasks) 'von Hand einschalten (Aufgabenplanung, Aufgabe, Rechtsklick, Aktivieren, dann Ausfuehren)' }
    }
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
            # E.0d (K-b): offene Aktionen draft_update/draft_discard mit rc11
            # ausfuehren (je Konto ein vollstaendiger sync mit
            # Versanderkennung, hoechstens drei Durchgaenge), bevor rc10
            # zurueckkommt (Pruefung aus betrieb.md 1.7c, 1.7e).
            $clear = $true
            if ($script:RanNew -and (Test-Path $script:ExeFull)) { $clear = Clear-DraftActions $script:ExeFull 'E.0d' }
            if (-not $clear) {
                Add-Check 'E.0' 'altes Programm NICHT zurueckgelegt: eine Aktion der Herkunft draft_update/draft_discard bleibt offen; Aufgaben bleiben aus (abnahme_D19.md Abschnitt 8)' $false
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
        if (-not $okNew) { Write-TasksOff 'Rueckweg vor dem Tausch abgebrochen, und die Aufgaben liessen sich mit dem neuen Programm nicht sauber wieder einschalten (E.1)' }
    }
    if ($Rueckweg -and ($script:NFail -gt 0 -or -not $script:Restarted)) { $script:KeepTasksOff = $true }
    if ($script:WasEnabled.Count -gt 0 -and -not $script:Restarted) {
        if ($restoreFailed -or $script:KeepTasksOff) {
            Add-Check 'E.1' 'Aufgaben NICHT wieder eingeschaltet: FAIL vor dem Wiedereinschalten oder das richtige Programm liegt nicht sicher an seinem Platz (von Hand nach abnahme_D19.md Abschnitt 6)' $false
            Write-TasksOff $(if ($restoreFailed) { 'das alte Programm liess sich nicht zuruecklegen oder eine Aktion draft_update/draft_discard bleibt offen' } else { 'FAIL vor dem Wiedereinschalten (rc10 bleibt im Ziel oder der Rueckweg scheiterte)' })
        } elseif ($umst -and $script:Complete -and $script:NFail -eq 0) {
            Write-Log '--- Teil 4: Dauerbetrieb wieder an'
            $started = $false
            try {
                $started = Start-Tasks '4.1' $ExpectVersion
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
                        Add-Check 'E.0b' 'Aufgaben nach 4.1 nicht sauber angehalten: altes Programm NICHT zurueckgelegt, Aufgaben bleiben aus (von Hand nach abnahme_D19.md Abschnitt 6)' $false
                        $why41 = '4.1 scheiterte und die Aufgaben liessen sich danach nicht sauber anhalten (E.0b)'
                    } elseif (-not (Clear-DraftActions $script:ExeFull 'E.0d')) {
                        Add-Check 'E.1' 'Aktion der Herkunft draft_update/draft_discard bleibt offen: altes Programm NICHT zurueckgelegt, Aufgaben bleiben aus' $false
                        $why41 = '4.1 scheiterte und eine Aktion draft_update/draft_discard bleibt offen (Pruefung aus betrieb.md 1.7c)'
                    } elseif (Restore-Program $OldCopy 'E.0') {
                        if (-not (Start-Tasks 'E.1' $OldVersion)) { $why41 = '4.1 scheiterte; das alte Programm liegt wieder an seinem Platz, aber das Einschalten der Aufgaben damit (E.1) scheiterte' }
                    } else {
                        Add-Check 'E.1' 'Aufgaben angehalten, altes Programm liess sich nicht zuruecklegen (von Hand nach abnahme_D19.md Abschnitt 6)' $false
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
            if (-not $okOld) { Write-TasksOff 'nach einem FAIL liessen sich die Aufgaben nicht sauber wieder einschalten (E.1)' }
        }
    }
    if ($umst) {
        if (-not $script:Changed) { Write-Log 'Ergebnis: nichts geaendert (Teil 1 nicht begonnen: keine Aufgabe angehalten, kein Programm getauscht, keine Sicherung)' }
        $cur = Get-ProgramVersion $script:ExeFull
        if (-not $cur) { $cur = '(fehlt oder meldet keine Version)' }
        $keep = 'fehlt'
        if (Test-Path $OldCopy) { $keep = (Get-ProgramVersion $OldCopy) }
        Write-Log ('Stand: ' + $script:ExeFull + ' meldet ' + $cur + '; postkauz-rc10.exe: ' + $keep)
    }
    Write-Log ''
    if ($script:Fails.Count -gt 0) { Write-Log ('Fehlgeschlagen: ' + ($script:Fails -join '; ')) }
    if ($script:LogBroken) { try { Write-Host 'ACHTUNG: Das Protokoll liess sich nicht vollstaendig schreiben (Datentraeger voll oder gesperrt).' } catch { } }
    Write-Log ('D19: ' + $script:NOk + ' OK, ' + $script:NFail + ' FAIL, ' + $script:NWarn + ' WARN, ' + $script:NSkip + ' SKIP')
    if ($guard) { [void] (Set-CtrlCGuard $false) }
}
if ($script:NFail -gt 0) { exit 1 }
exit 0
