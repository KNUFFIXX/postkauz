package store

import "strconv"

// Fotos in Nachrichten (A13 Teil 2, Befund B4): Handy-Apps (etwa die
// Gmail-App) schicken Fotos oft inline in multipart/related, nicht als
// Anhang; has_attachments (nur Content-Disposition attachment) bleibt dann
// falsch. Die Einordnung liest nur Spalten, die attachments schon hat
// (content_type aus Magic Bytes, declared_type, filename, size, sha256):
// Sie gilt für den Bestand sofort, ohne Neuaufbereitung und ohne Schema-
// Upgrade.
//
// Bild: content_type JPEG, PNG, GIF oder WebP (Magic Bytes) oder, weil
// HEIC/HEIF dort als application/octet-stream endet, application/octet-
// stream mit declared_type image/heic|heif bzw. Endung .heic|.heif.
//
// Foto: ein Bild, das nicht nach Signatur-Logo oder Schmuck aussieht:
//   - mindestens PhotoMinBytes groß (Logos, Symbole, Trenner und
//     Tracking-Pixel als MIME-Teil haben meist wenige KB; das Foto aus B4
//     hat 42 KB, Handyfotos sonst meist mehrere 100 KB), und
//   - derselbe Inhalt (sha256) steht in höchstens PhotoMaxOtherMessages
//     anderen Nachrichten (gezählt nach Message-ID: Dubletten derselben
//     Mail, etwa ein Import neben der Serverkopie, zählen einmal). Ein Logo
//     kommt mit jeder Mail des Absenders; ein Foto einmal, weitergeleitet
//     oder in einer Antwort zitiert zweimal. Die Wiederkehr wirkt
//     rückwirkend: Ein mehrfach weitergeleitetes Foto wird in allen
//     Nachrichten „other“.
//
// Dateinamen typischer Signaturen sind kein Kriterium: Outlook nennt auch
// eingefügte Fotos image001.jpg, und die Gmail-App schickt Fotos teils ohne
// Dateinamen. Bildmaße und EXIF stehen nicht in attachments (sie
// verlangten eine neue Spalte und eine Neuaufbereitung).
const (
	// PhotoMinBytes ist die kleinste Größe eines Fotos (dekodiert).
	PhotoMinBytes = 20 << 10
	// PhotoMaxOtherMessages: so oft darf derselbe Inhalt in anderen
	// Nachrichten stehen (mit anderer Message-ID), damit er ein Foto bleibt.
	PhotoMaxOtherMessages = 1
)

// Bildklassen eines Anhangs (store.Attachment.Image, Ausgabe image).
const (
	ImagePhoto = "photo"
	ImageOther = "other"
)

// imageSQL ist die Bedingung „Teil a ist ein Bild“ (Alias a = attachments).
const imageSQL = `(a.content_type IN ('image/jpeg', 'image/png', 'image/gif', 'image/webp')
	OR (a.content_type = 'application/octet-stream' AND (lower(COALESCE(a.declared_type, '')) IN
		('image/heic', 'image/heif', 'image/heic-sequence', 'image/heif-sequence')
		OR lower(COALESCE(a.filename, '')) LIKE '%.heic' OR lower(COALESCE(a.filename, '')) LIKE '%.heif')))`

// msgKeySQL ist der Schlüssel einer Nachricht für die Wiederkehr: die
// Message-ID, ohne sie die lokale ID (zwei Nachrichten ohne Message-ID
// sind verschieden).
func msgKeySQL(alias string) string {
	return `COALESCE(NULLIF(` + alias + `.message_id_header, ''), '#' || ` + alias + `.id)`
}

// photoSQL ist die Bedingung „Teil a ist ein Foto“ (Alias a = attachments).
// Die Wiederkehr nutzt den Index attachments_sha256 und läuft nur für
// Bilder ab PhotoMinBytes.
var photoSQL = imageSQL + ` AND a.size >= ` + strconv.Itoa(PhotoMinBytes) + ` AND (a.sha256 IS NULL OR
	(SELECT count(DISTINCT ` + msgKeySQL("m2") + `) FROM attachments a2 JOIN messages m2 ON m2.id = a2.message_id
		WHERE a2.sha256 = a.sha256 AND a2.message_id <> a.message_id
		AND ` + msgKeySQL("m2") + ` <> (SELECT ` + msgKeySQL("mo") + ` FROM messages mo WHERE mo.id = a.message_id)) <= ` +
	strconv.Itoa(PhotoMaxOtherMessages) + `)`

// imageClassSQL liefert je Teil 'photo', 'other' oder ” (kein Bild).
var imageClassSQL = `CASE WHEN ` + imageSQL + ` THEN (CASE WHEN ` + photoSQL + ` THEN '` + ImagePhoto + `' ELSE '` +
	ImageOther + `' END) ELSE '' END`

// hasPhotosSQL ist „die Nachricht m hat mindestens ein Foto“ (0/1).
var hasPhotosSQL = `EXISTS (SELECT 1 FROM attachments a WHERE a.message_id = m.id AND ` + photoSQL + `)`

// photoFilterSQL ist der Suchfilter has:photo als Menge (eine Unterabfrage
// für alle Nachrichten, wie in: und tag:).
var photoFilterSQL = `m.id IN (SELECT a.message_id FROM attachments a WHERE ` + photoSQL + `)`
