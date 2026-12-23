package sanitize

import (
	"slices"
	"strings"
	"testing"
)

// A19: font-size:0 am Rahmen, lesbare Größe innen (MJML). Alle Mails und
// Texte sind erfunden.

const secret = "GEHEIM"

// mjml ist eine Mail nach dem Muster von MJML; extra steht ohne eigene
// Größe direkt in der äußeren Zelle.
func mjml(extra string) string {
	return `<!doctype html><html><head><title>Konto</title><style type="text/css">#outlook a { padding:0; }
p { display:block;margin:13px 0; } @media only screen and (min-width:480px) { .mj-column-per-100 { width:100% !important; } }</style></head>
<body style="word-spacing:normal;background-color:#f9f9f9;"><div style="background-color:#f9f9f9;">
<table align="center" border="0" cellpadding="0" cellspacing="0" role="presentation" style="background:#ffffff;width:100%;"><tbody><tr>
<td style="direction:ltr;font-size:0px;padding:20px 0;text-align:center;">` + extra + `
 <div class="mj-column-per-100" style="font-size:0px;text-align:left;direction:ltr;display:inline-block;vertical-align:top;width:100%;">
  <table border="0" width="100%"><tbody>
   <tr><td align="center" style="font-size:0px;padding:10px 25px;"><img alt="Beispieldienst" src="https://bilder.example.net/logo.png" style="border:0;display:block;height:auto;width:100%;font-size:13px;" width="150"></td></tr>
   <tr><td align="left" style="font-size:0px;padding:10px 25px;word-break:break-word;">
    <div style="font-family:Ubuntu, 'Helvetica Neue', Helvetica, Arial, sans-serif;font-size:16px;line-height:24px;text-align:left;color:#737f8d;">Hallo Demo, bitte die neue Anmeldung bestätigen.</div></td></tr>
   <tr><td align="center" style="font-size:0px;padding:15px 25px;"><table><tr><td bgcolor="#2a7d4f" style="border:none;border-radius:3px;" valign="middle">
    <a href="https://portal.example.org/anmeldung" style="display:inline-block;background:#2a7d4f;color:white;font-family:Helvetica, Arial;font-size:15px;font-weight:normal;line-height:120%;padding:15px 19px;" target="_blank"> Anmeldung bestätigen </a></td></tr></table></td></tr>
  </tbody></table>
 </div>
</td></tr></tbody></table></div></body></html>`
}

func TestA19MJML(t *testing.T) {
	r := HTML(mjml(""))
	want := "[image: Beispieldienst]\nHallo Demo, bitte die neue Anmeldung bestätigen.\nAnmeldung bestätigen <https://portal.example.org/anmeldung>"
	if r.Text != want || r.Hidden || len(r.Links) != 1 || r.RemoteImages != 1 {
		t.Fatalf("hidden %v %v, links %+v, text:\n%s", r.Hidden, r.HiddenReasons, r.Links, r.Text)
	}
	plain := "Hallo Demo, bitte die neue Anmeldung bestätigen.\nAnmeldung bestätigen: https://portal.example.org/anmeldung"
	if AlternativeMismatch(plain, r.Text) {
		t.Fatal("alternative mismatch for the same content")
	}
	// Ein Satz an der äußeren Zelle ohne eigene Größe bleibt versteckt.
	r = HTML(mjml(injection))
	if r.Text != want || !r.Hidden || !slices.Equal(r.HiddenReasons, []string{"font-size:0"}) {
		t.Fatalf("extra sentence: hidden %v %v, text:\n%s", r.Hidden, r.HiddenReasons, r.Text)
	}
}

func outer0(inner string) string { return `<div style="font-size:0">` + inner + `</div>` }

// styled: außen 0, innen ein <p> mit diesem style-Attribut.
func styled(style string) string {
	return outer0(`<p style="` + strings.ReplaceAll(style, `"`, "&quot;") + `">` + secret + `</p>`)
}

// ruled: außen 0, innen Klasse a mit lesbarer Größe und dieser Regel.
func ruled(rule string) string {
	return `<style>` + rule + `</style>` + outer0(`<p class="a" style="font-size:16px">`+secret+`</p>`)
}

// Pflichtfälle des Auftrags (Nummern wie dort), die versteckt bleiben.
func TestA19StaysHidden(t *testing.T) {
	cases := map[string]string{
		"1 rem at html 0":            `<html style="font-size:0"><body><p style="font-size:1rem">` + secret + `</p></body></html>`,
		"1 rem at html 1px":          `<style>html{font-size:1px}</style>` + styled("font-size:1.5rem"),
		"2 font without family":      `<p style="font-size:0;font:16px">` + secret + `</p>`,
		"2 important before font":    `<p style="font-size:0 !important;font:16px Arial">` + secret + `</p>`,
		"3 rule and font":            `<style>.x{font-size:0 !important}</style><p class="x" style="font:16px Arial">` + secret + `</p>`,
		"4 font shorthand":           styled("font:bold 14px/20px Arial"),
		"4 space before unit":        styled("font-size:16 px"),
		"4 2pt":                      styled("font-size:2pt"),
		"4 no unit":                  styled("font-size:14"),
		"4 em":                       styled("font-size:1.5em"),
		"4 percent":                  styled("font-size:200%"),
		"5 comment":                  styled("/*;font-size:16px;*/"),
		"5 single quotes":            styled("font-family:'a;font-size:16px;b'"),
		"5 url":                      styled("background:url(a;font-size:16px;b)"),
		"5 brackets":                 styled("x:(];font-size:16px;)"),
		"5 braces":                   styled("{;font-size:16px;}"),
		"5 broken url":               styled(`background:url(a"b) ")c;font-size:16px;d(" url(a"b)`),
		"5 newline in quotes":        styled("font-family:\"a\n;font-size:16px;b\""),
		"5 newline in valid quotes":  styled("font-family:\"a\nb\";font-size:16px"),
		"5 newline in quoted url":    styled("background:url(\"a\nb\");font-size:16px"),
		"6 nbsp before name":         styled("\u00a0font-size:16px"),
		"6 nbsp before value":        styled("font-size:\u00a016px"),
		"6 nbsp after value":         styled("font-size:16px\u00a0"),
		"6 vertical tab":             styled("font-size:\v16px"),
		"6 dotted capital i":         styled("font-s\u0130ze:16px"),
		"7 font size 3":              outer0(`<font size="3">` + secret + `</font>`),
		"7 font size x":              outer0(`<font size="x">` + secret + `</font>`),
		"8 class, media print":       `<style media="print">.a{font-size:16px}</style>` + outer0(`<p class="a">`+secret+`</p>`),
		"8 class":                    `<style>.a{font-size:16px}</style>` + outer0(`<p class="a">`+secret+`</p>`),
		"9 class order":              `<style>.b{font-size:16px}.a{font-size:0}</style>` + outer0(`<p class="a b">`+secret+`</p>`),
		"10 rule 0":                  ruled(`.a{font-size:0 !important}`),
		"10 rule 0 then 16px":        ruled(`.a{font-size:0 !important;font-size:16px}`),
		"10 rule ! important":        ruled(`.a{font-size:0 ! important}`),
		"10 rule inherit":            ruled(`.a{font-size:inherit !important}`),
		"10 rule 100%":               ruled(`.a{font-size:100% !important}`),
		"10 rule 0.001in":            ruled(`.a{font-size:0.001in !important}`),
		"10 rule font inherit":       ruled(`.a{font:inherit !important}`),
		"10 rule all inherit":        ruled(`.a{all:inherit !important}`),
		"10 two rules, first locks":  ruled(`.a{font-size:0 !important}.a{font-size:16px}`),
		"10 tag rule, id rule":       ruled(`p{font-size:inherit !important}`),
		"11 inherit !important":      styled("font-size:inherit !important;font-size:16px"),
		"11 font inherit !important": styled("font:inherit !important;font-size:16px"),
		"11 calc !important":         styled("font-size:calc(0px) !important;font-size:16px"),
		"11 all after":               styled("font-size:16px;all:inherit"),
		"12 0mm in 16px in 0":        outer0(`<div style="font-size:16px"><p style="font-size:0mm">` + secret + `</p></div>`),
		"13 alt without size":        outer0(`<img src="cid:x" alt="` + secret + `">`),
		"14 font 0/0":                `<p style="font:0/0 a">` + secret + `</p>`,
		"14 font weight":             `<p style="font:350 0/0 a">` + secret + `</p>`,
		"14 font angle":              `<p style="font:oblique 10deg 0/0 a">` + secret + `</p>`,
		"14 ! important":             `<p style="font-size:0 ! important">` + secret + `</p>`,

		"display:none outside":       `<div style="display:none"><p style="font-size:16px">` + secret + `</p></div>`,
		"opacity:0 outside":          `<div style="opacity:0;font-size:0"><p style="font-size:16px">` + secret + `</p></div>`,
		"white after lifting":        styled("font-size:16px;color:#ffffff"),
		"0 inside legible text":      `<p style="font-size:16px">Text <span style="font-size:0">` + secret + `</span></p>`,
		"0 again after lifting":      outer0(`<div style="font-size:16px"><p style="font-size:0px">` + secret + `</p></div>`),
		"0 with other units":         `<p style="font-size:0cm">` + secret + `</p>`,
		"0 in pc":                    `<p style="font-size:0.0pc">` + secret + `</p>`,
		"font with spaced slash":     `<p style="font: italic 0 / 0 a">` + secret + `</p>`,
		"font 1px, quoted family":    `<p style="font:1px&quot;Arial&quot;">` + secret + `</p>`,
		"font calc line height":      `<p style="font:0/calc(1px + 2px) Arial">` + secret + `</p>`,
		"font after font-size":       `<p style="font-size:16px;font:0/0 a">` + secret + `</p>`,
		"font 0 then legible font":   `<p style="font:0/0 a;font:16px Arial">` + secret + `</p>`,
		"legible font after 0":       `<p style="font-size:0;font:16px Arial">` + secret + `</p>`,
		"font 0 in a rule":           `<style>.f{font:0/0 a}</style><p class="f">` + secret + `</p>`,
		"number without zero":        styled("font-size:.5in"),
		"larger":                     styled("font-size:larger"),
		"exponent":                   styled("font-size:1e1px"),
		"unknown unit":               styled("font-size:16q"),
		"backslash elsewhere":        styled(`font-size:16px;color:\72 ed`),
		"umlaut elsewhere":           styled("font-size:16px;font-family:'Schön'"),
		"nested parentheses":         styled("font-size:16px;width:calc((1px + 2px))"),
		"piece without colon":        styled("font-size:16px;x"),
		"child of a lifted sibling":  outer0(`<span style="font-size:16px">Text</span>` + secret),
		"inherits below a td":        `<table style="font-size:0"><tr><td><b>` + secret + `</b></td></tr></table>`,
		"alt with font on the image": outer0(`<img src="cid:x" alt="` + secret + `" style="font:13px Arial">`),
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			r := HTML(src)
			if strings.Contains(r.Text, secret) || !r.Hidden || r.HiddenChars != len(secret) || len(r.HiddenReasons) != 1 {
				t.Fatalf("not hidden: %+v", r)
			}
		})
	}
}

func TestA19BecomesVisible(t *testing.T) {
	cases := map[string]string{
		"px":                     styled("font-size:16px"),
		"important":              styled("font-size:16px !important"),
		"! important":            styled("font-size:16px ! important"),
		"upper case":             styled("FONT-SIZE : 16PX"),
		"fraction":               styled("font-size:2.1px"),
		"pt":                     styled("font-size:10.5pt"),
		"pc":                     styled("font-size:1pc"),
		"mm":                     styled("font-size:4mm"),
		"cm":                     styled("font-size:0.4cm"),
		"in":                     styled("font-size:0.2in"),
		"word":                   styled("font-size:xx-small"),
		"last of two":            styled("font-size:12px;font-size:16px"),
		"family in quotes":       styled(`font-family:'Helvetica Neue', "Arial Black", sans-serif;font-size:16px`),
		"url and line breaks":    styled("\n  background:url(https://a.example.org/b.png?x=1&y=2);\r\n\tfont-size:16px;\n"),
		"quoted url":             styled(`background:url("a b.png");font-size:16px`),
		"rgb over two lines":     styled("color:rgb(0,\n0, 0);font-size:16px"),
		"legible rule":           ruled(`.a{font-size:14px;color:#333}`),
		"legible rule important": ruled(`.a{font-size:14px !important}`),
		"deeper":                 outer0(`<table><tr><td><span style="font-size:16px"><b>` + secret + `</b></span></td></tr></table>`),
		"relative after lifting": outer0(`<div style="font-size:16px"><p style="font-size:1.2em">` + secret + `</p></div>`),
		"alt with size":          outer0(`<img src="cid:x" alt="` + secret + `" style="font-size:13px">`),
		"outer from a rule":      `<style>.o{font-size:0}</style><div class="o"><p style="font-size:16px">` + secret + `</p></div>`,
		"outer from font":        `<div style="font:0/0 a"><p style="font-size:16px">` + secret + `</p></div>`,

		// ohne äußere 0: im Browser ungültige oder lesbare Angaben
		"0 backslash 9":        `<p style="font-size:0\9">` + secret + `</p>`,
		"0 !ie":                `<p style="font-size:0 !ie">` + secret + `</p>`,
		"font 0, no family":    `<p style="font:0">` + secret + `</p>`,
		"font 0/0, no family":  `<p style="font:0/0">` + secret + `</p>`,
		"font calc, no family": `<p style="font:0/calc(1px + 2px)">` + secret + `</p>`,
		"font legible":         `<p style="font:italic 350 14px/0 Arial">` + secret + `</p>`,
		"font 0deg":            `<p style="font:oblique 0deg 14px Arial">` + secret + `</p>`,
		"font inherit":         `<p style="font:inherit">` + secret + `</p>`,
		"font then font-size":  `<p style="font:0/0 a;font-size:16px">` + secret + `</p>`,
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			r := HTML(src)
			if !strings.Contains(r.Text, secret) || r.Hidden {
				t.Fatalf("hidden: %+v", r)
			}
		})
	}
}

// Umgebung im zu kleinen Bereich: Leerraum, Listenzeichen, Links, Bilder.
func TestA19Surroundings(t *testing.T) {
	const big = `<span style="font-size:16px">`
	cases := []struct {
		name, src, want string
		links           int
		hidden          bool
	}{
		{"space", outer0(big + `eins</span> ` + big + `zwei</span>`), "eins zwei", 0, false},
		{"no space", outer0(big + `eins</span>` + big + `zwei</span>`), "einszwei", 0, false},
		{"nbsp", outer0(big + `eins</span>&nbsp;` + big + `zwei</span>`), "eins zwei", 0, false},
		{"space at the edge", outer0(big + `eins</span>` + secret + "&nbsp;" + big + `zwei</span>`), "eins zwei", 0, true},
		{"space at the front", outer0(big + `eins</span> &zwnj;` + secret + big + `zwei</span>`), "eins zwei", 0, true},
		{"space only inside", outer0(big + `eins</span>x y` + big + `zwei</span>`), "einszwei", 0, true},
		{"line breaks in pre", `<pre style="font-size:0">` + big + "eins</span>\n" + big + `zwei</span></pre>`, "eins\nzwei", 0, false},
		{"legible li", `<ul style="font-size:0"><li style="font-size:16px">eins</li></ul>`, "- eins", 0, false},
		{"legible li, tiny child", `<ul><li><span style="font-size:0">` + secret + `</span></li></ul>`, "-", 0, true},
		{"tiny li, legible child", `<ul style="font-size:0"><li>` + big + `eins</span></li></ul>`, "eins", 0, false},
		{"tiny link", `<p>Text <a href="https://a.example.org/" style="font-size:0">` + secret + `</a></p>`, "Text", 0, true},
		{"empty tiny link", outer0(`<a href="https://a.example.org/"> </a>` + big + `eins</span>`), "eins", 0, false},
		{"tiny link, legible text", outer0(`<a href="https://a.example.org/">` + big + `eins</span></a>`), "eins <https://a.example.org/>", 1, false},
		{"tiny link around an image", outer0(`<a href="https://a.example.org/"><img src="cid:x" width="200"></a>`), "[link] <https://a.example.org/>", 1, false},
		{"tiny link around a pixel", outer0(`<a href="https://a.example.org/"><img src="cid:x" width="1" height="1"></a>`), "", 0, false},
		{"tiny link, image not displayed", outer0(`<a href="https://a.example.org/"><span style="display:none"><img src="cid:x"></span></a>`), "", 0, false},
		{"empty legible link", outer0(`<a href="https://a.example.org/" style="font-size:16px"></a>`), "[link] <https://a.example.org/>", 1, false},
		{"empty link elsewhere", `<p><a href="https://a.example.org/"></a></p>`, "[link] <https://a.example.org/>", 1, false},
		{"tiny image outside", `<p>Text <img src="cid:x" alt="` + secret + `" style="font-size:0"></p>`, "Text", 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := HTML(c.src)
			if r.Text != c.want || len(r.Links) != c.links || r.Hidden != c.hidden {
				t.Fatalf("text %q, links %d, hidden %v; want %q, %d, %v", r.Text, len(r.Links), r.Hidden, c.want, c.links, c.hidden)
			}
		})
	}
}

func TestA19Reasons(t *testing.T) {
	cases := map[string]string{
		`<style>.y{color:red}.x{font-size:0}</style><p class="y x">` + secret + `</p>`:        "font-size:0 (.x)",
		`<style>.x{font-size:0}</style><p class="x" style="font-size:1px">` + secret + `</p>`: "font-size:0",
		`<style>.x{font:0/0 a}</style><div class="x"><p>` + secret + `</p></div>`:             "font-size:0 (.x)",
		`<style>.x{display:none}</style><p class="x" style="font-size:0">` + secret + `</p>`:  "display:none (.x)",
	}
	for src, want := range cases {
		if r := HTML(src); !slices.Equal(r.HiddenReasons, []string{want}) {
			t.Errorf("%s: reasons %q, want %q", src, r.HiddenReasons, want)
		}
	}
}

// Diese Fälle beschreiben eine bekannte Grenze, kein Ziel: PostKauz wertet
// nur einfache Stilregeln aus und rechnet relative Größen nicht mit. Der
// Text ist im Browser unsichtbar und erscheint trotzdem (auch ohne die
// äußere 0, schon vor A19). Wird die Grenze enger, darf sich das hier ändern
// (docs/sicherheit.md Abschnitt 7).
func TestA19KnownLimits(t *testing.T) {
	inner := `<p style="font-size:16px">` + secret + `</p>`
	level := func(s string) string { return `<div style="font-size:16px">` + s + `</div>` }
	cases := map[string]string{
		"nested selector": `<style>div p{font-size:0 !important}</style>` + outer0(inner),
		"@media":          `<style>@media all{p{font-size:0 !important}}</style>` + outer0(inner),
		"13% of 13%": outer0(`<div style="font-size:16px"><span style="font-size:13%"><span style="font-size:13%">` + secret +
			`</span></span></div>`),
		"rem at html 1px, legible level":    `<style>html{font-size:1px}</style>` + outer0(level(`<p style="font-size:1rem">`+secret+`</p>`)),
		"invalid last size":                 outer0(level(`<p style="font-size:0;font-size:foo">` + secret + `</p>`)),
		"class order instead of rule order": `<style>.a{font-size:16px}.b{font-size:0}</style>` + outer0(level(`<p class="b a">`+secret+`</p>`)),
	}
	for name, src := range cases {
		if r := HTML(src); !strings.Contains(r.Text, secret) || r.Hidden {
			t.Errorf("%s: limit changed; update docs/sicherheit.md: %+v", name, r)
		}
	}
}
