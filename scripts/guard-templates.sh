#!/bin/sh
# Leitplanken der Vorlagen-Abfrage (ADR-011, A16), Teil von make guard:
# rohe IMAP-Kommandos nur in internal/imapx/gmailtemplates.go, und dort nur
# die fünf erlaubten. Aufruf aus dem Wurzelverzeichnis des Repositorys.
set -eu

F=internal/imapx/gmailtemplates.go

fail() {
  echo "guard: $1 (ADR-011)"
  exit 1
}

# hits <Muster> <Pfade…>: Treffer in eigenem Quelltext ohne Tests und
# ohne reine Kommentarzeilen.
hits() {
  pattern=$1
  shift
  grep -rnE --include='*.go' --exclude='*_test.go' "$pattern" "$@" | grep -vE '^[^:]+:[0-9]+:[[:space:]]*//' || true
}

# count <Muster>: Zeilen in F ohne reine Kommentarzeilen.
count() {
  grep -vE '^[[:space:]]*//' "$F" | grep -cE "$1" || true
}

# Genau diese fünf Kommandos, jedes als feste Zeichenkette.
want='AUTHENTICATE PLAIN|CAPABILITY|EXAMINE|LOGOUT|UID SEARCH X-GM-RAW "label:^cr"|'
got=$(grep -oE 'q\.command\(("[^"]*"|`[^`]*`)' "$F" | sed -e 's/^q\.command(.//' -e 's/.$//' | LC_ALL=C sort | tr '\n' '|')
[ "$got" = "$want" ] || fail "$F may send only CAPABILITY, AUTHENTICATE PLAIN, EXAMINE, the template search and LOGOUT, found: $got"
[ "$(count '\.command\b')" = 5 ] || fail "$F must call command only with fixed text"

# Geschrieben wird nur in send, gerufen zweimal aus command (Kommando und
# Antwort auf „+").
[ "$(count '\.(Write|WriteTo|ReadFrom)\b|io\.(Write|Copy)|Fprint')" = 1 ] || fail "$F may write to the connection only in send"
[ "$(count '\.send\b')" = 2 ] || fail "$F may call send only in command"

# IMAP-Verbindungen entstehen nur in openConn (internal/imapx/imapx.go).
bad=$(hits '\bopenConn\(' internal cmd | grep -vE '^internal/imapx/(imapx|gmailtemplates)\.go:' || true)
[ -z "$bad" ] || fail "openConn is only for dial and the template query: $bad"
bad=$(hits 'net\.Dial|tls\.(Dial|Client)\b' internal/imapx internal/provider internal/mailsync | grep -v '^internal/imapx/imapx\.go:' || true)
[ -z "$bad" ] || fail "open IMAP connections only in imapx.openConn: $bad"

bad=$(hits 'X-GM-RAW' internal cmd | grep -v "^$F:" || true)
[ -z "$bad" ] || fail "X-GM-RAW only in $F: $bad"

# Nur der Sync-Prozess fragt, nie ein MCP-Prozess.
bad=$(hits 'QueryGmailTemplates\b' internal cmd | grep -vE '^internal/(imapx/gmailtemplates|mailsync/templates)\.go:' || true)
[ -z "$bad" ] || fail "only the sync process may query templates (internal/mailsync/templates.go): $bad"

bad=$(hits 'internal/gmailtest"' internal cmd)
[ -z "$bad" ] || fail "internal/gmailtest is for tests only: $bad"
