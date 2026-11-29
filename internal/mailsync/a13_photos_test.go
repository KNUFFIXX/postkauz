package mailsync

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"

	"github.com/KNUFFIXX/postkauz/internal/search"
	"github.com/KNUFFIXX/postkauz/internal/store"
)

// A13 Teil 2 (Befund B4): Fotos inline oder als Anhang erkennen, Logos und
// Schmuck nicht. Synthetische Muster durch den echten Weg (Sync, Parser,
// Magic Bytes, store): Gmail-App mit Handy-Foto in multipart/related,
// dasselbe Foto als Anhang, HEIC nur über Typangabe und Endung, Signatur-
// Logo (Outlook, Gmail) in Mails mit verschiedenen Message-IDs, Newsletter
// mit vielen Bildern, ein winziges Bild (Pixel), ein Bild ohne Dateinamen
// und ohne Disposition, Dubletten derselben Mail.

// fakeJPEG liefert size Bytes, die mit der JPEG-Signatur beginnen (Magic
// Bytes) und je seed verschieden sind (eigener sha256).
func fakeJPEG(size int, seed uint64) []byte {
	b := make([]byte, size)
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	for i := range b {
		b[i] = byte(r.UintN(256))
	}
	copy(b, []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00})
	return b
}

// fakePNG: PNG-Signatur, size Bytes.
func fakePNG(size int, seed uint64) []byte {
	b := fakeJPEG(size, seed)
	copy(b, []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR"))
	return b
}

// fakeHEIC: ftyp heic (http.DetectContentType kennt das nicht:
// application/octet-stream).
func fakeHEIC(size int, seed uint64) []byte {
	b := fakeJPEG(size, seed)
	copy(b, []byte("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic"))
	return b
}

func b64(b []byte) string {
	s := base64.StdEncoding.EncodeToString(b)
	var out strings.Builder
	for len(s) > 76 {
		out.WriteString(s[:76] + "\r\n")
		s = s[76:]
	}
	out.WriteString(s + "\r\n")
	return out.String()
}

// part ist ein Bildteil einer synthetischen Mail.
type part struct {
	ctype, name, disp, cid string
	data                   []byte
}

func (p part) mime() string {
	var h strings.Builder
	ct := p.ctype
	if p.name != "" {
		ct += fmt.Sprintf("; name=%q", p.name)
	}
	fmt.Fprintf(&h, "Content-Type: %s\r\nContent-Transfer-Encoding: base64\r\n", ct)
	if p.disp != "" {
		d := p.disp
		if p.name != "" {
			d += fmt.Sprintf("; filename=%q", p.name)
		}
		fmt.Fprintf(&h, "Content-Disposition: %s\r\n", d)
	}
	if p.cid != "" {
		fmt.Fprintf(&h, "Content-ID: <%s>\r\n", p.cid)
	}
	return h.String() + "\r\n" + b64(p.data)
}

// relatedMail baut eine Mail wie die Gmail-App: multipart/related mit
// multipart/alternative (Text und HTML mit cid:) und den Bildteilen.
func relatedMail(msgID, from, subject string, extra string, parts ...part) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "Message-ID: <%s>\r\nFrom: %s\r\nTo: demo@example.org\r\nSubject: %s\r\n"+
		"Date: Thu, 26 Nov 2026 10:00:00 +0100\r\nMIME-Version: 1.0\r\n%sContent-Type: multipart/related; boundary=\"rel\"\r\n\r\n",
		msgID, from, subject, extra)
	b.WriteString("--rel\r\nContent-Type: multipart/alternative; boundary=\"alt\"\r\n\r\n")
	b.WriteString("--alt\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nHallo, hier das Bild.\r\n")
	b.WriteString("--alt\r\nContent-Type: text/html; charset=utf-8\r\n\r\n<p>Hallo, hier das Bild.</p>")
	for _, p := range parts {
		if p.cid != "" {
			fmt.Fprintf(&b, `<img src="cid:%s">`, p.cid)
		}
	}
	b.WriteString("\r\n--alt--\r\n")
	for _, p := range parts {
		b.WriteString("--rel\r\n" + p.mime())
	}
	b.WriteString("--rel--\r\n")
	return b.Bytes()
}

// mixedMail: multipart/mixed mit Text und Anhängen.
func mixedMail(msgID, from, subject string, parts ...part) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "Message-ID: <%s>\r\nFrom: %s\r\nTo: demo@example.org\r\nSubject: %s\r\n"+
		"Date: Thu, 26 Nov 2026 11:00:00 +0100\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=\"mix\"\r\n\r\n",
		msgID, from, subject)
	b.WriteString("--mix\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nAnbei.\r\n")
	for _, p := range parts {
		b.WriteString("--mix\r\n" + p.mime())
	}
	b.WriteString("--mix--\r\n")
	return b.Bytes()
}

func TestA13Photos(t *testing.T) {
	addr, u := memServer(t, false)
	_ = u.Create("Archiv", nil)
	photo := fakeJPEG(42<<10, 1) // B4: 42 KB, inline, mit Dateinamen
	logo := fakePNG(4<<10, 2)    // Signatur: wenige KB
	bigLogo := fakePNG(30<<10, 3)
	mails := map[string][]byte{
		// Gmail-App: Foto inline in multipart/related.
		"app": relatedMail("app@example.com", "Handy <handy@example.com>", "Foto vom Zaehler", "",
			part{ctype: "image/jpeg", name: "IMG_20261126_093012.jpg", disp: "inline", cid: "ii_abc", data: photo}),
		// Dasselbe Foto als Anhang (eine Weiterleitung: andere Message-ID).
		"attached": mixedMail("fwd@example.com", "Demo <demo@example.org>", "WG: Foto vom Zaehler",
			part{ctype: "image/jpeg", name: "IMG_20261126_093012.jpg", disp: "attachment", data: photo}),
		// HEIC: Magic Bytes kennen es nicht; Typangabe bzw. Endung.
		"heic": mixedMail("heic@example.com", "Handy <handy@example.com>", "HEIC",
			part{ctype: "image/heic", name: "IMG_0001.HEIC", disp: "attachment", data: fakeHEIC(60<<10, 4)}),
		"heicname": mixedMail("heicname@example.com", "Handy <handy@example.com>", "HEIC ohne Typ",
			part{ctype: "application/octet-stream", name: "IMG_0002.heic", disp: "attachment", data: fakeHEIC(60<<10, 5)}),
		// Bild ohne Dateinamen und ohne Disposition (gilt als inline).
		"noname": relatedMail("noname@example.com", "Handy <handy@example.com>", "ohne Namen", "",
			part{ctype: "image/jpeg", cid: "x1", data: fakeJPEG(80<<10, 6)}),
		// Winziges Bild (Pixel) als MIME-Teil.
		"pixel": relatedMail("pixel@example.com", "Shop <news@example.net>", "Pixel", "",
			part{ctype: "image/gif", name: "p.gif", disp: "inline", cid: "px", data: append([]byte("GIF89a"), make([]byte, 37)...)}),
		// Newsletter mit vielen Bildern: kleine Symbole und ein großes Bild.
		"news": relatedMail("news1@example.net", "Shop <news@example.net>", "Newsletter", "",
			part{ctype: "image/png", name: "icon1.png", disp: "inline", cid: "i1", data: fakePNG(3<<10, 10)},
			part{ctype: "image/png", name: "icon2.png", disp: "inline", cid: "i2", data: fakePNG(2<<10, 11)},
			part{ctype: "image/png", name: "icon3.png", disp: "inline", cid: "i3", data: fakePNG(5<<10, 12)},
			part{ctype: "image/jpeg", name: "angebot.jpg", disp: "inline", cid: "i4", data: fakeJPEG(90<<10, 13)}),
	}
	// Signatur-Logo (klein) und ein großes Firmenlogo in drei Mails mit
	// verschiedenen Message-IDs (Outlook: image001.png; Gmail: ohne Namen).
	for i := range 3 {
		mails[fmt.Sprintf("sig%d", i)] = relatedMail(fmt.Sprintf("sig%d@example.com", i), "Firma <info@example.com>",
			fmt.Sprintf("Angebot %d", i), "",
			part{ctype: "image/png", name: "image001.png", disp: "inline", cid: "image001.png@01DB", data: logo},
			part{ctype: "image/png", cid: fmt.Sprintf("logo%d", i), data: bigLogo})
	}
	// Dubletten derselben Mail (gleiche Message-ID, eine Kopfzeile mehr:
	// zwei Nachrichten im Archiv) mit einem eigenen Foto: bleibt Foto.
	dupPhoto := fakeJPEG(50<<10, 20)
	mails["dup1"] = relatedMail("dup@example.com", "Handy <handy@example.com>", "Dublette", "",
		part{ctype: "image/jpeg", name: "a.jpg", disp: "inline", cid: "d", data: dupPhoto})
	mails["dup2"] = relatedMail("dup@example.com", "Handy <handy@example.com>", "Dublette", "X-Copy: 1\r\n",
		part{ctype: "image/jpeg", name: "a.jpg", disp: "inline", cid: "d", data: dupPhoto})
	for name, raw := range mails {
		box := "INBOX"
		if name == "dup2" {
			box = "Archiv"
		}
		if _, err := u.Append(box, lit(raw), &imap.AppendOptions{Time: time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)}); err != nil {
			t.Fatal(err)
		}
	}
	e := newEnv(t, addr)
	ctx := context.Background()
	if _, err := e.engine(t, connect(t, addr, 0)).SyncAll(ctx, Options{}); err != nil {
		t.Fatal(err)
	}
	idOf := func(mid string) []int64 {
		t.Helper()
		var out []int64
		n, err := e.st.QueryIntForTest(`SELECT count(*) FROM messages WHERE message_id_header = ?`, mid)
		if err != nil || n == 0 {
			t.Fatalf("%s: %d messages, %v", mid, n, err)
		}
		for i := range n {
			id, err := e.st.QueryIntForTest(`SELECT id FROM messages WHERE message_id_header = ? ORDER BY id LIMIT 1 OFFSET ?`, mid, i)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, int64(id))
		}
		return out
	}
	search1 := func(q string) map[int64]store.SearchHit {
		t.Helper()
		pq, err := search.Parse(q, time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		res, err := e.st.Search(ctx, store.SearchParams{Query: pq, Limit: 100, Now: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		out := map[int64]store.SearchHit{}
		for _, h := range res.Hits {
			out[h.ID] = h
		}
		return out
	}
	photos, atts, noPhotos := search1("has:photo"), search1("has:attachment"), search1("-has:photo")
	for _, alias := range []string{"has:photos", "has:image", "has:images"} {
		if got := search1(alias); len(got) != len(photos) {
			t.Fatalf("%s: %d hits, has:photo %d", alias, len(got), len(photos))
		}
	}
	images := func(id int64) []string {
		t.Helper()
		list, err := e.st.AttachmentsByMessage(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, a := range list {
			out = append(out, a.Image)
		}
		return out
	}
	check := func(mid string, wantPhoto, wantAtt bool, wantImages string) {
		t.Helper()
		for _, id := range idOf(mid) {
			_, p := photos[id]
			_, a := atts[id]
			_, np := noPhotos[id]
			if p != wantPhoto || np == wantPhoto || a != wantAtt {
				t.Errorf("%s (id %d): has:photo %v, -has:photo %v, has:attachment %v; want photo %v, attachment %v", mid, id, p, np, a,
					wantPhoto, wantAtt)
			}
			if h, ok := photos[id]; ok && (!h.HasPhotos || h.HasAttachments != wantAtt) {
				t.Errorf("%s: hit %+v", mid, h)
			}
			if h, ok := noPhotos[id]; ok && h.HasPhotos {
				t.Errorf("%s: -has:photo hit with has_photos", mid)
			}
			if got := strings.Join(images(id), ","); got != wantImages {
				t.Errorf("%s: images %q, want %q", mid, got, wantImages)
			}
		}
	}
	check("app@example.com", true, false, "photo")     // B4: inline, has_attachments false
	check("fwd@example.com", true, true, "photo")      // als Anhang: beide; einmal weitergeleitet bleibt Foto
	check("heic@example.com", true, true, "photo")     // declared_type image/heic
	check("heicname@example.com", true, true, "photo") // Endung .heic
	check("noname@example.com", true, false, "photo")  // ohne Namen und Disposition: groß genug
	check("pixel@example.com", false, false, "other")  // winzig
	check("news1@example.net", true, false, "other,other,other,photo")
	for i := range 3 {
		check(fmt.Sprintf("sig%d@example.com", i), false, false, "other,other") // klein bzw. in drei Mails
	}
	check("dup@example.com", true, false, "photo") // zwei Nachrichten, dieselbe Message-ID
	if n := len(idOf("dup@example.com")); n != 2 {
		t.Fatalf("duplicates: %d messages", n)
	}
	// Ein Foto, das ein drittes Mal (mit neuer Message-ID) kommt, gilt
	// rückwirkend in allen als „other“ (Entschiedene Frage 95).
	if _, err := u.Append("INBOX", lit(mixedMail("fwd2@example.com", "Demo <demo@example.org>", "WG: WG: Foto",
		part{ctype: "image/jpeg", name: "IMG.jpg", disp: "attachment", data: photo})), &imap.AppendOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.engine(t, connect(t, addr, 0)).SyncAll(ctx, Options{}); err != nil {
		t.Fatal(err)
	}
	photos, atts, noPhotos = search1("has:photo"), search1("has:attachment"), search1("-has:photo")
	check("app@example.com", false, false, "other")
}

// A13 Teil 2: Zeilen in attachments, wie ein älteres Programm sie schrieb
// (nur die Spalten von Migration 0003), werden ohne Neuaufbereitung
// erkannt; has_attachments bleibt, wie es ist.
func TestA13PhotosLegacyRows(t *testing.T) {
	addr, _ := memServer(t, false)
	e := newEnv(t, addr)
	ctx := context.Background()
	for i, q := range []string{
		`INSERT INTO messages(id, account_id, message_id_header, subject, has_attachments, created_at) VALUES (501, ?, 'alt1@example.com', 'alt', 0, 0)`,
		`INSERT INTO messages(id, account_id, message_id_header, subject, has_attachments, created_at) VALUES (502, ?, 'alt2@example.com', 'alt', 1, 0)`,
	} {
		if err := e.st.ExecForTest(q, e.acct); err != nil {
			t.Fatalf("%d: %v", i, err)
		}
	}
	for _, q := range []string{
		`INSERT INTO attachments(message_id, part_id, filename, content_type, declared_type, size, inline) VALUES (501, '2', 'IMG_1.jpg', 'image/jpeg', 'image/jpeg', 43008, 1)`,
		`INSERT INTO attachments(message_id, part_id, filename, content_type, declared_type, size, inline) VALUES (502, '2', 'logo.png', 'image/png', 'image/png', 3000, 0)`,
	} {
		if err := e.st.ExecForTest(q); err != nil {
			t.Fatal(err)
		}
	}
	pq, _ := search.Parse("has:photo", time.UTC)
	res, err := e.st.Search(ctx, store.SearchParams{Query: pq, Limit: 10, Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Hits) != 1 || res.Hits[0].ID != 501 || !res.Hits[0].HasPhotos || res.Hits[0].HasAttachments {
		t.Fatalf("hits = %+v", res.Hits)
	}
	list, _ := e.st.AttachmentsByMessage(ctx, 502)
	if len(list) != 1 || list[0].Image != store.ImageOther {
		t.Fatalf("logo = %+v", list)
	}
}
