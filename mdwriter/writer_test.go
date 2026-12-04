package mdwriter

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/polestorm/godocxgo/docx"
)

// Pomocnicze konstruktory modelu.

func txt(s string, flags ...string) *docx.Text {
	t := &docx.Text{Text: s}
	for _, f := range flags {
		switch name, value, _ := strings.Cut(f, "="); name {
		case "b":
			t.Format.Bold = true
		case "i":
			t.Format.Italic = true
		case "s":
			t.Format.Strike = true
		case "u":
			t.Format.Underline = true
		case "sup":
			t.Format.Superscript = true
		case "sub":
			t.Format.Subscript = true
		case "smallcaps":
			t.Format.SmallCaps = true
		case "caps":
			t.Format.AllCaps = true
		case "hidden":
			t.Format.Hidden = true
		case "highlight":
			t.Format.Highlight = value
		case "color":
			t.Format.Color = value
		case "shading":
			t.Format.Shading = value
		default:
			panic(f)
		}
	}
	return t
}

func para(inlines ...docx.Inline) *docx.Paragraph {
	return &docx.Paragraph{Inlines: inlines, Source: docx.Position{Part: "/word/document.xml", Line: 2, Column: 5}}
}

func heading(level int, inlines ...docx.Inline) *docx.Paragraph {
	p := para(inlines...)
	p.HeadingLevel = level
	return p
}

func numbered(p *docx.Paragraph, format, label string) *docx.Paragraph {
	p.Numbering = &docx.Numbering{List: 1, Format: format, Number: 1, Label: label}
	return p
}

func br() *docx.Break { return &docx.Break{Kind: docx.LineBreak} }

func write(opts Options, blocks ...docx.Block) (string, string) {
	md, losses := Write(&docx.Document{Body: blocks}, opts)
	var codes []string
	for _, l := range losses {
		codes = append(codes, strings.TrimSpace(l.Code+" "+l.Detail))
	}
	return string(md), strings.Join(codes, "; ")
}

type sample struct {
	name       string
	blocks     []docx.Block
	md, losses string
}

func run(t *testing.T, opts Options, cases []sample) {
	t.Helper()
	for _, c := range cases {
		md, losses := write(opts, c.blocks...)
		if md != c.md {
			t.Errorf("%s:\n   jest %q\n ma być %q", c.name, md, c.md)
		}
		if losses != c.losses {
			t.Errorf("%s: straty %q, ma być %q", c.name, losses, c.losses)
		}
	}
}

func one(b docx.Block) []docx.Block { return []docx.Block{b} }

// TestDocument: bloki w kolejności, rozdzielone jednym pustym wierszem; akapit bez treści nie daje nic; wynik
// kończy się jednym znakiem nowego wiersza, a pusty dokument daje pusty wynik; ten sam model daje te same bajty.
// REQ: MD-001
func TestDocument(t *testing.T) {
	run(t, Options{}, []sample{
		{"pusty", nil, "", ""},
		{"puste akapity", []docx.Block{para(), para(txt("  ")), para(br())}, "", ""},
		{"dwa akapity", []docx.Block{para(txt("raz")), para(), para(txt("dwa"))}, "raz\n\ndwa\n", ""},
		{"kontrolka bloku", one(&docx.ControlBlock{Blocks: []docx.Block{para(txt("w kontrolce"))}}), "w kontrolce\n", "content-control-flattened"},
	})
	if md, losses := Write(nil, Options{}); len(md) != 0 || len(losses) != 0 {
		t.Errorf("Write(nil) = %q, %v", md, losses)
	}
	doc := &docx.Document{Body: []docx.Block{heading(1, txt("A")), para(txt("b", "b"), txt(" c", "i", "u"))}}
	first, firstLosses := Write(doc, Options{})
	for i := 0; i < 20; i++ {
		md, losses := Write(doc, Options{})
		if string(md) != string(first) || len(losses) != len(firstLosses) {
			t.Fatalf("przebieg %d dał inny wynik", i)
		}
	}
	if l := firstLosses[0]; l.Part != "/word/document.xml" || l.Line != 2 || l.Column != 5 {
		t.Errorf("miejsce straty: %+v", l)
	}
}

// TestHeadings: nagłówki ATX; poziomy powyżej 6 jako 6 ze zgłoszeniem; numer nagłówka jako tekst albo pominięty
// według opcji; pogrubienie nagłówka nie jest zapisywane; podział wiersza w nagłówku to odstęp.
// REQ: MD-002
func TestHeadings(t *testing.T) {
	run(t, Options{}, []sample{
		{"poziomy", []docx.Block{heading(1, txt("Raz")), heading(6, txt("Sześć"))}, "# Raz\n\n###### Sześć\n", ""},
		{"poziom 8", one(heading(8, txt("Głęboko"))), "###### Głęboko\n", "heading-level-limited 8"},
		{"pusty", one(heading(2)), "", ""},
		{"numer", one(numbered(heading(2, txt("Zakres")), "decimal", "1.2")), "## 1.2 Zakres\n", ""},
		{"numer z kropką", one(numbered(heading(1, txt("Wstęp")), "decimal", "1.")), "# 1. Wstęp\n", ""},
		{"punktor", one(numbered(heading(2, txt("Zakres")), "bullet", "\uf0b7")), "## Zakres\n", ""},
		{"pogrubienie i kursywa", one(heading(2, txt("Gruby ", "b"), txt("pochyły", "b", "i"))), "## Gruby _pochyły_\n", ""},
		{"znaki", one(heading(3, txt("C# i # oraz 1. - x #"))), "### C\\# i \\# oraz 1. - x \\#\n", ""},
		{"podział wiersza", one(heading(1, txt("a"), br(), txt("b"))), "# a b\n", "break-dropped line in heading"},
	})
	run(t, Options{DropHeadingNumbers: true}, []sample{
		{"numer pominięty", one(numbered(heading(2, txt("Zakres")), "decimal", "1.2")), "## Zakres\n", "heading-number-dropped 1.2"},
	})
}

// TestParagraphLines: akapit to jeden wiersz; podział wiersza to ukośnik na końcu wiersza; odstępy z końców
// akapitu i przy podziałach oraz podziały z końców znikają; tabulator to odstęp ze zgłoszeniem; podział strony
// albo kolumny to podział wiersza ze zgłoszeniem.
// REQ: MD-003
func TestParagraphLines(t *testing.T) {
	page := &docx.Break{Kind: docx.PageBreak}
	run(t, Options{}, []sample{
		{"podział", one(para(txt("a "), br(), txt(" b"))), "a\\\nb\n", ""},
		{"podziały na końcach", one(para(br(), txt(" a "), br(), br())), "a\n", ""},
		{"dwa podziały", one(para(txt("a"), br(), br(), txt("b"))), "a\\\n\\\nb\n", ""},
		{"tabulatory", one(para(txt("a"), &docx.Tab{}, txt("b\tc"), &docx.Tab{})), "a b c\n", "tab-replaced"},
		{"podział strony", one(para(txt("a"), page, txt("b"), page)), "a\\\nb\n", "break-dropped page"},
		{"sam podział strony", one(para(page)), "", "break-dropped page"},
		{"znak nowego wiersza w tekście", one(para(txt("a\nb"))), "a b\n", ""},
		{"po podziale wiersz zaczyna się od nowa", one(para(txt("a"), br(), txt("- b"), br(), txt("2. c"))), "a\\\n\\- b\\\n2\\. c\n", ""},
	})
}

// TestEmphasis: pogrubienie, kursywa i przekreślenie, zagnieżdżone poprawnie także wtedy, gdy zakresy się
// krzyżują.
// REQ: MD-004
func TestEmphasis(t *testing.T) {
	run(t, Options{}, []sample{
		{"każde osobno", one(para(txt("a", "b"), txt(" b ", "i"), txt("c", "s"))), "**a** _b_ ~~c~~\n", ""},
		{"razem", one(para(txt("abc", "b", "i", "s"))), "~~**_abc_**~~\n", ""},
		{"zagnieżdżone", one(para(txt("a ", "b"), txt("b", "b", "i"), txt(" c", "b"))), "**a _b_ c**\n", ""},
		{"dłuższe na zewnątrz", one(para(txt("a ", "b", "i"), txt("b", "i"))), "_**a** b_\n", ""},
		{"skrzyżowane", one(para(txt("a ", "b"), txt("b ", "b", "i"), txt("c", "i"))), "**a _b_** _c_\n", ""},
		{"sklejone przebiegi", one(para(txt("a", "b"), txt("b", "b"))), "**ab**\n", ""},
		{"przez pole i zmianę", one(para(txt("a ", "b"), &docx.Field{Instruction: "REF x", Result: []docx.Inline{txt("b", "b")}},
			&docx.Change{Revision: docx.Revision{Kind: docx.Inserted}, Inlines: []docx.Inline{txt(" c", "b")}},
			&docx.Change{Revision: docx.Revision{Kind: docx.Deleted}, Inlines: []docx.Inline{txt(" d", "b")}})),
			"**a b c**\n", "field-result-used REF; tracked-change-resolved"},
	})
}

// TestEscaping: znaki, które Markdown czytałby jako składnię, są poprzedzone ukośnikiem; znaki otwierające blok
// tylko na początku wiersza.
// REQ: MD-005
func TestEscaping(t *testing.T) {
	text := func(s string) []docx.Block { return one(para(txt(s))) }
	run(t, Options{}, []sample{
		{"zawsze", text("a*b_c`d[e]f<g>h~i|j\\k"), "a\\*b\\_c\\`d\\[e\\]f\\<g>h\\~i\\|j\\\\k\n", ""},
		{"odwołania znakowe", text("&amp; &#65; A&B a & b &"), "\\&amp; \\&#65; A\\&B a & b &\n", ""},
		{"nagłówek", text("# a # b"), "\\# a # b\n", ""},
		{"cytat", text("> a > b"), "\\> a > b\n", ""},
		{"lista", text("- a - b"), "\\- a - b\n", ""},
		{"lista plus", text("+ a + b"), "\\+ a + b\n", ""},
		{"linia", text("---"), "\\---\n", ""},
		{"podkreślenie nagłówka", text("=== a = b"), "\\=== a = b\n", ""},
		{"lista numerowana", text("1. a 2. b"), "1\\. a 2. b\n", ""},
		{"lista z nawiasem", text("12) a"), "12\\) a\n", ""},
		{"liczba dziesięciocyfrowa", text("1234567890. a"), "1234567890. a\n", ""},
		{"ułamek", text("1.5 a"), "1.5 a\n", ""},
		{"sama liczba z kropką", text("7."), "7\\.\n", ""},
		{"wcięcie", text("     kod"), "kod\n", ""},
		{"po ograniczniku", one(para(txt("1. a", "b"))), "**1. a**\n", ""},
		{"polskie znaki i odstęp niełamliwy", text("zażółć\u00a0gęślą – „jaźń”"), "zażółć\u00a0gęślą – „jaźń”\n", ""},
	})
}

// TestDelimiterRules: ogranicznik nie stoi przy odstępie od środka wyróżnienia ani między znakiem interpunkcyjnym
// a literą; kursywa w środku wyrazu jest zapisana gwiazdką; wyróżnień, których reguły CommonMark w środku wyrazu
// nie oddadzą, pisarz nie zapisuje i to zgłasza.
// REQ: MD-006
func TestDelimiterRules(t *testing.T) {
	run(t, Options{}, []sample{
		{"odstępy na brzegach", one(para(txt("a"), txt(" b ", "b"), txt("c"))), "a **b** c\n", ""},
		{"sam odstęp", one(para(txt("a"), txt(" ", "b"), txt("c"))), "a c\n", ""},
		{"odstęp między wyróżnionymi", one(para(txt("a", "b"), txt(" "), txt("b", "b"))), "**a b**\n", ""},
		{"interpunkcja przed literą", one(para(txt("(a)", "b"), txt("b"))), "**(a**)b\n", ""},
		{"interpunkcja po literze", one(para(txt("a"), txt("(b)", "b"))), "a(**b)**\n", ""},
		{"interpunkcja przy odstępie", one(para(txt("a "), txt("(b),", "b"), txt(" c"))), "a **(b),** c\n", ""},
		{"sama interpunkcja między literami", one(para(txt("a"), txt("-", "b"), txt("b"))), "a-b\n", ""},
		{"w środku wyrazu", one(para(txt("nie"), txt("praw", "b"), txt("da"))), "nie**praw**da\n", ""},
		{"kursywa w środku wyrazu", one(para(txt("2"), txt("x", "i"), txt(" i "), txt("y", "i"))), "2*x* i _y_\n", ""},
		{"kursywa i pogrubienie w środku wyrazu", one(para(txt("a"), txt("b", "b", "i"))), "a**b**\n", "formatting-dropped italic"},
		{"dwa wyróżnienia w środku wyrazu", one(para(txt("a"), txt("b", "b", "s"))), "a~~b~~\n", "formatting-dropped bold"},
		{"odnośnik dzieli wyróżnienie", one(para(txt("a ", "b"), &docx.Link{URL: "https://example.org", Inlines: []docx.Inline{txt("b", "b"), txt(" c")}})),
			"**a** [**b** c](https://example.org)\n", ""},
	})
}

// TestFormattingWithoutEquivalent: formatowanie, którego Markdown nie ma, jest zgłaszane raz na akapit; wersaliki
// zmieniają tekst; kolor i tło są zgłaszane tylko wtedy, gdy ma je część tekstu akapitu; tekst ukryty jest
// pomijany ze zgłoszeniem.
// REQ: MD-007
func TestFormattingWithoutEquivalent(t *testing.T) {
	run(t, Options{}, []sample{
		{"raz na akapit", one(para(txt("a", "u"), txt("b", "sup"), txt("c", "sub"), txt("d", "smallcaps"), txt("e", "highlight=yellow"), txt("f", "u"))),
			"abcdef\n", "formatting-dropped highlight, small-caps, subscript, superscript, underline"},
		{"wersaliki", one(para(txt("Uwaga: żółć", "caps"))), "UWAGA: ŻÓŁĆ\n", ""},
		{"cały akapit w kolorze", one(para(txt("a ", "color=FF0000"), txt("b", "color=FF0000", "b"))), "a **b**\n", ""},
		{"część akapitu w kolorze", one(para(txt("a "), txt("b", "color=FF0000"))), "a b\n", "formatting-dropped color"},
		{"czarny to kolor automatyczny", one(para(txt("a "), txt("b", "color=000000", "shading=FFFFFF"))), "a b\n", ""},
		{"odstęp bez koloru", one(para(txt("a", "color=FF0000"), txt(" "), txt("b", "color=FF0000"))), "a b\n", ""},
		{"tło części akapitu", one(para(txt("a "), txt("b", "shading=FFFF00"))), "a b\n", "formatting-dropped shading"},
		{"tekst ukryty", one(para(txt("a"), txt(" tajne", "hidden"), txt(" i to", "hidden"), txt(" b"))), "a b\n", "hidden-text-dropped"},
		{"odnośnik podkreślony i w kolorze", one(para(txt("a "), &docx.Link{URL: "https://example.org", Inlines: []docx.Inline{txt("b", "u", "color=0563C1")}})),
			"a [b](https://example.org)\n", ""},
	})
}

// TestLinks: odnośnik z adresem, tytułem i zakładką; schemat spoza listy i odnośnik do zakładki dają sam tekst
// ze zgłoszeniem; odnośnik bez tekstu nie daje nic; adres jest zapisany tak, żeby czytnik odczytał go bez zmian.
// REQ: MD-008
func TestLinks(t *testing.T) {
	link := func(url, anchor, tip string, inlines ...docx.Inline) *docx.Link {
		return &docx.Link{URL: url, Anchor: anchor, Tooltip: tip, Inlines: inlines}
	}
	run(t, Options{}, []sample{
		{"zwykły", one(para(txt("zob. "), link("https://example.org/a", "", "", txt("stronę")), txt("."))), "zob. [stronę](https://example.org/a).\n", ""},
		{"tytuł i zakładka", one(para(link("https://example.org/a", "b", `tytuł "x" \`, txt("a")))), `[a](https://example.org/a#b "tytuł \"x\" \\")` + "\n", ""},
		{"tekst ze składnią", one(para(link("mailto:a@example.org", "", "", txt("[a] *b*")))), "[\\[a\\] \\*b\\*](mailto:a@example.org)\n", ""},
		{"adres względny", one(para(link("inny dokument (1).docx", "", "", txt("a")))), "[a](<inny dokument (1).docx>)\n", ""},
		{"nawiasy i odwołanie w adresie", one(para(link("https://example.org/a_(b)?c=1&amp;d=<e>\\", "", "", txt("a")))),
			"[a](https://example.org/a_\\(b\\)?c=1\\&amp;d=\\<e\\>\\\\)\n", ""},
		{"schemat spoza listy", one(para(link("javascript:alert(1)", "", "", txt("a", "b")), txt(" "), link("FILE:///etc/passwd", "", "", txt("b")))),
			"**a** b\n", "link-scheme-blocked javascript:alert(1); link-scheme-blocked FILE:///etc/passwd"},
		{"zakładka w dokumencie", one(para(txt("zob. "), link("", "_Ref1", "", txt("pkt 4.2", "u", "color=0563C1")))), "zob. pkt 4.2\n", "link-anchor-dropped _Ref1"},
		{"bez tekstu", one(para(txt("a"), link("https://example.org", "", ""), link("https://example.org", "", "", txt(" ")))), "a\n", ""},
		{"odnośnik w odnośniku", one(para(link("https://example.org/a", "", "", txt("a "), link("https://example.org/b", "", "", txt("b"))))),
			"[a b](https://example.org/a)\n", ""},
		{"podział wiersza w tekście", one(para(link("https://example.org", "", "", txt("a"), br(), txt("- b")))), "[a\\\n\\- b](https://example.org)\n", ""},
	})
	run(t, Options{Schemes: []string{"ftp"}}, []sample{
		{"własna lista", one(para(link("FTP://example.org/a", "", "", txt("a")), link("https://example.org", "", "", txt("b")), link("a.docx", "", "", txt("c")))),
			"[a](FTP://example.org/a)b[c](a.docx)\n", "link-scheme-blocked https://example.org"},
	})
}

// TestFields: pole daje zapisany wynik i jedno zgłoszenie w miejscu, w którym się zaczyna; pola w wyniku innego
// pola i dalsze akapity pola wieloakapitowego nie są zgłaszane osobno.
// REQ: MD-009
func TestFields(t *testing.T) {
	toc := func(continued bool, text, page string) *docx.Paragraph {
		return para(&docx.Field{Instruction: `TOC \o "1-3"`, Continued: continued, Continues: true, Result: []docx.Inline{
			&docx.Link{Anchor: "_Toc1", Inlines: []docx.Inline{txt(text), &docx.Tab{},
				&docx.Field{Instruction: "PAGEREF _Toc1 \\h", Result: []docx.Inline{txt(page)}}}}}})
	}
	run(t, Options{}, []sample{
		{"numer strony", one(para(txt("Strona "), &docx.Field{Instruction: "page", Result: []docx.Inline{txt("3")}}, txt(" z "), &docx.Field{Instruction: "NUMPAGES"})),
			"Strona 3 z\n", "field-result-used PAGE; field-result-used NUMPAGES"},
		{"spis treści", []docx.Block{toc(false, "Zakres", "2"), toc(true, "Opis", "3")}, "Zakres 2\n\nOpis 3\n", "field-result-used TOC; tab-replaced; tab-replaced"},
	})
}

// TestSymbols: znak z kroju symbolicznego jest zapisany swoim znakiem Unicode; bez odpowiednika to U+FFFD ze
// zgłoszeniem kroju i kodu, a znak prywatny w tekście zostaje ze zgłoszeniem, raz na akapit i znak.
// REQ: MD-010
func TestSymbols(t *testing.T) {
	run(t, Options{}, []sample{
		{"symbol", one(para(txt("a "), &docx.Symbol{Font: "Wingdings", Char: 0xf0fc, Unicode: '✓'}, txt(" −2 ≥ α"))), "a ✓ −2 ≥ α\n", ""},
		{"unknown", one(para(txt("a "), &docx.Symbol{Font: "Other", Char: 0xf0fc})), "a \uFFFD\n", "symbol-font Other U+F0FC"},
		{"private", one(para(txt("a \uf060 \uf060"), txt("\ue123"))), "a \uf060 \uf060\ue123\n", "symbol-font U+F060; symbol-font U+E123"},
	})
}

// li buduje pozycję listy: numeracja, poziom, format, numer, etykieta i wcięcie etykiety.
func li(text string, list, level int, format string, number int, label string, indent int) *docx.Paragraph {
	p := para(txt(text))
	p.Numbering = &docx.Numbering{List: list, Level: level, Format: format, Number: number, Label: label, Indent: indent}
	return p
}

// dec i dot to pozycje listy numerowanej z etykietą "N." i punktowanej na poziomie zero.
func dec(text string, list, number int) *docx.Paragraph {
	return li(text, list, 0, "decimal", number, strconv.Itoa(number)+".", 0)
}

func dot(text string, list int) *docx.Paragraph { return li(text, list, 0, "bullet", 1, "\uf0b7", 0) }

// TestLists: pozycje list jako listy zwarte, numer z modelu, znak po numerze z etykiety, osobne listy rozdzielone
// tak, żeby czytnik ich nie połączył, etykiety bez odpowiednika zgłoszone raz.
// REQ: MD-012
func TestLists(t *testing.T) {
	run(t, Options{}, []sample{
		{"punktowana", []docx.Block{para(txt("przed")), dot("a", 1), dot("b", 1), para(txt("po"))}, "przed\n\n- a\n- b\n\npo\n", ""},
		{"numerowana", []docx.Block{dec("a", 1, 1), dec("b", 1, 2), dec("c", 1, 3)}, "1. a\n2. b\n3. c\n", ""},
		{"numer początkowy i nawias", []docx.Block{li("a", 1, 0, "decimal", 7, "7)", 0), li("b", 1, 0, "decimal", 8, "8)", 0)}, "7) a\n8) b\n", ""},
		{"akapit przerywa listę", []docx.Block{dec("a", 1, 1), para(txt("uwaga")), dec("b", 1, 2)}, "1. a\n\nuwaga\n\n2. b\n", ""},
		{"pusty akapit nie przerywa", []docx.Block{dec("a", 1, 1), para(), dec("b", 1, 2)}, "1. a\n2. b\n", ""},
		{"numeracja od nowa", []docx.Block{dec("a", 1, 1), dec("b", 1, 2), dec("c", 2, 1), dec("d", 2, 2), dec("e", 3, 1)},
			"1. a\n2. b\n\n1) c\n2) d\n\n1. e\n", ""},
		{"pusta pozycja zabiera numer", []docx.Block{dec("a", 1, 1), dec("", 1, 2), dec("c", 1, 3)}, "1. a\n\n3) c\n", ""},
		{"inna numeracja z kolejnym numerem", []docx.Block{dec("a", 1, 1), dec("b", 2, 2)}, "1. a\n2. b\n", ""},
		{"rodzaj listy", []docx.Block{dot("a", 1), dec("b", 2, 1), dot("c", 1), dot("d", 3)}, "- a\n\n1. b\n\n- c\n- d\n", ""},
		{"etykieta literowa zostaje", []docx.Block{li("a", 1, 0, "lowerLetter", 1, "a)", 0), li("b", 1, 0, "lowerLetter", 2, "b)", 0), li("c", 2, 0, "upperRoman", 4, "IV.", 0), dec("d", 3, 4)},
			"a) a\n\nb) b\n\nIV. c\n\n4. d\n", ""},
		{"etykieta wielopoziomowa zostaje", []docx.Block{li("a", 1, 0, "decimal", 1, "§ 1", 0), li("b", 1, 1, "decimal", 1, "1.1.", 360), li("c", 1, 2, "bullet", 1, "o", 720), li("d", 1, 1, "decimal", 2, "1.2.", 360)},
			"§ 1 a\n\n1.1. b\n\n- c\n\n1.2. d\n", ""},
		{"etykieta w pozycji listy", []docx.Block{dec("a", 1, 1), li("b", 1, 1, "lowerLetter", 1, "a)", 360), &docx.Paragraph{Inlines: []docx.Inline{txt("c"), br(), txt("d")},
			Numbering: &docx.Numbering{List: 1, Level: 1, Format: "lowerLetter", Number: 2, Label: "b)", Indent: 360}}, li("e", 1, 2, "bullet", 1, "o", 720), li("f", 1, 2, "bullet", 1, "o", 720), dec("g", 1, 2), dec("h", 1, 3)},
			"1. a\n\n   a) b\n\n   b) c\\\n   d\n\n   - e\n   - f\n2. g\n3. h\n", ""},
		{"podział wiersza", []docx.Block{dec("a", 1, 9), li("b", 1, 1, "bullet", 1, "o", 0), &docx.Paragraph{Inlines: []docx.Inline{txt("c"), br(), txt("- d")},
			Numbering: &docx.Numbering{List: 1, Format: "decimal", Number: 10, Label: "10."}}, li("e", 1, 1, "bullet", 1, "o", 0)},
			"9. a\n   - b\n10. c\\\n    \\- d\n    - e\n", ""},
		{"lista podrzędna nie od 1", []docx.Block{dot("a", 1), li("b", 2, 1, "decimal", 3, "3.", 0), li("c", 2, 1, "decimal", 4, "4.", 0), dot("d", 1), li("e", 2, 1, "decimal", 1, "1.", 0)},
			"- a\n\n  3. b\n  4. c\n- d\n  1. e\n", ""},
		{"treść jak składnia", []docx.Block{dot("- a", 1), dot("1. b", 1), dot("[ ] c", 1), dot("# d", 1)}, "- \\- a\n- 1\\. b\n- \\[ \\] c\n- \\# d\n", ""},
		{"bez numeru i poza zakresem", []docx.Block{li("a", 1, 0, "none", 1, "Uwaga:", 0), li("b", 1, 0, "none", 1, "", 0), li("c", 1, 0, "decimal", -1, "-1.", 0),
			li("d", 1, 0, "decimal", 1000000000, "1000000000.", 0), li("e", 1, 0, "bullet", 1, "", 0)},
			"Uwaga: a\n\nb\n\n\\-1. c\n\n1000000000. d\n\ne\n", ""},
		{"znaki sterujące w etykiecie", []docx.Block{li("a", 1, 0, "lowerLetter", 1, "a\x7f)", 0), li("b", 1, 0, "none", 1, "\x7f", 0)}, "a ) a\n\nb\n", ""},
		{"nagłówek z numeracją nie jest pozycją", []docx.Block{dec("a", 1, 1), numbered(heading(2, txt("b")), "decimal", "2."), dec("c", 1, 3)},
			"1. a\n\n## 2. b\n\n3. c\n", ""},
	})
}

// TestListLabelsSimplified: z opcją SimplifyListLabels etykieta bez odpowiednika daje pozycję listy numerowanej
// z samym numerem i zgłoszenie raz na numerację i poziom.
// REQ: MD-012
func TestListLabelsSimplified(t *testing.T) {
	run(t, Options{SimplifyListLabels: true}, []sample{
		{"etykieta literowa", []docx.Block{li("a", 1, 0, "lowerLetter", 1, "a)", 0), li("b", 1, 0, "lowerLetter", 2, "b)", 0), li("c", 2, 0, "upperRoman", 4, "IV.", 0)},
			"1. a\n2. b\n\n4) c\n", "list-format-simplified a); list-format-simplified IV."},
		{"etykieta z tekstem", []docx.Block{li("a", 1, 0, "decimal", 1, "§ 1", 0), li("b", 1, 1, "decimal", 1, "1.1.", 0)},
			"1. a\n   1. b\n", "list-format-simplified § 1; list-format-simplified 1.1."},
		{"bez numeru", []docx.Block{li("a", 1, 0, "none", 1, "Uwaga:", 0), li("b", 1, 0, "decimal", -1, "-1.", 0)}, "Uwaga: a\n\n\\-1. b\n", ""},
	})
}

// TestListContinuation: akapit bez numeru jest dalszym ciągiem pozycji listy, gdy pasuje do niej wcięciem,
// a lista idzie po nim dalej; inaczej kończy listę jak dotąd.
// REQ: MD-020
func TestListContinuation(t *testing.T) {
	at := func(left int, p *docx.Paragraph) *docx.Paragraph {
		p.Indent = left
		return p
	}
	n := func(text string, number int) *docx.Paragraph { // etykieta 360, tekst 720
		return at(720, li(text, 1, 0, "decimal", number, strconv.Itoa(number)+".", 360))
	}
	b := func(text string) *docx.Paragraph { return at(1080, li(text, 2, 1, "bullet", 1, "-", 720)) }
	x := func(left int, text string) *docx.Paragraph { return at(left, para(txt(text))) }
	const loss = "list-continuation-inferred "
	run(t, Options{}, []sample{
		{"dalszy ciąg pozycji", []docx.Block{n("a", 1), x(720, "x"), n("b", 2)}, "1. a\n\n   x\n\n2. b\n", loss + "720 >= 720"},
		{"kilka akapitów i podział wiersza", []docx.Block{n("a", 1), x(720, "x"), para(), at(900, para(txt("y"), br(), txt("z"))), n("b", 2), n("c", 3)},
			"1. a\n\n   x\n\n   y\\\n   z\n\n2. b\n3. c\n", loss + "720 >= 720; " + loss + "900 >= 720"},
		{"bez wcięcia", []docx.Block{n("a", 1), x(0, "x"), n("b", 2)}, "1. a\n\nx\n\n2. b\n", ""},
		{"wcięcie jak etykieta", []docx.Block{n("a", 1), x(360, "x"), n("b", 2)}, "1. a\n\nx\n\n2. b\n", ""},
		{"mała różnica wcięć", []docx.Block{n("a", 1), x(621, "x"), n("b", 2), x(620, "y"), n("c", 3)},
			"1. a\n\n   x\n\n2. b\n\ny\n\n3. c\n", loss + "621 >= 720"},
		{"po ostatniej pozycji", []docx.Block{n("a", 1), n("b", 2), x(720, "x"), x(0, "y")}, "1. a\n2. b\n\nx\n\ny\n", ""},
		{"lista nie idzie dalej", []docx.Block{n("a", 1), x(720, "x"), x(0, "y"), n("b", 2)}, "1. a\n\nx\n\ny\n\n2. b\n", ""},
		{"nagłówek albo tabela po drodze", []docx.Block{n("a", 1), x(720, "x"), heading(2, txt("h")), n("b", 2), x(720, "y"), tbl(cells("t")), n("c", 3)},
			"1. a\n\nx\n\n## h\n\n2. b\n\ny\n\n| t |\n| --- |\n\n3. c\n", ""},
		{"w pozycji zagnieżdżonej i nadrzędnej", []docx.Block{n("a", 1), b("p"), x(1080, "x"), b("q"), x(720, "y"), n("b", 2)},
			"1. a\n   - p\n\n     x\n\n   - q\n\n   y\n\n2. b\n", loss + "1080 >= 1080; " + loss + "720 >= 720"},
		{"inna lista po drodze", []docx.Block{n("a", 1), x(720, "x"), b("p"), n("b", 2)}, "1. a\n\n   x\n\n   - p\n2. b\n", loss + "720 >= 720"},
		{"pod akapitem z etykietą w tekście", []docx.Block{at(720, li("a", 1, 0, "lowerLetter", 1, "a)", 360)), x(720, "x"), at(720, li("b", 1, 0, "lowerLetter", 2, "b)", 360))},
			"a) a\n\nx\n\nb) b\n", ""},
	})
}

// TestListNesting: głębokość pozycji z poziomu numeracji, a między numeracjami o równym poziomie z wcięcia
// etykiety, ze zgłoszeniem.
// REQ: MD-013
func TestListNesting(t *testing.T) {
	n := func(text string, level, number int) *docx.Paragraph {
		return li(text, 1, level, "decimal", number, strconv.Itoa(number)+".", 360*level)
	}
	b := func(text string, list, level, indent int) *docx.Paragraph {
		return li(text, list, level, "bullet", 1, "-", indent)
	}
	run(t, Options{}, []sample{
		{"poziomy", []docx.Block{n("a", 0, 1), n("b", 1, 1), n("c", 2, 1), n("d", 1, 2), n("e", 0, 2), n("f", 1, 1)},
			"1. a\n   1. b\n      1. c\n   2. d\n2. e\n   1. f\n", ""},
		{"poziom pominięty", []docx.Block{n("a", 0, 1), n("b", 2, 1), n("c", 1, 1), n("d", 0, 2)}, "1. a\n   1. b\n   1) c\n2. d\n", ""},
		{"lista zaczyna się głębiej", []docx.Block{n("a", 1, 1), n("b", 1, 2), n("c", 0, 1), n("d", 1, 1)}, "1. a\n2. b\n\n1) c\n   1. d\n", ""},
		{"inna numeracja głębszego poziomu", []docx.Block{n("a", 0, 1), b("b", 2, 1, 0), b("c", 2, 1, 0), n("d", 0, 2)}, "1. a\n   - b\n   - c\n2. d\n", ""},
		{"wcięcie przy równych poziomach", []docx.Block{n("a", 0, 1), b("b", 2, 0, 283), b("c", 2, 0, 283), b("d", 3, 0, 566), n("e", 0, 2), b("f", 2, 0, 283), b("g", 4, 0, 50)},
			"1. a\n   - b\n   - c\n     - d\n2. e\n   - f\n\n- g\n",
			"list-nesting-inferred 0 < 283; list-nesting-inferred 283 < 566; list-nesting-inferred 0 < 283"},
		{"mała różnica wcięć", []docx.Block{b("a", 1, 0, 0), b("b", 2, 0, 99), b("c", 3, 0, 100)}, "- a\n- b\n  - c\n", "list-nesting-inferred 0 < 100"},
		{"powrót według wcięcia", []docx.Block{b("a", 1, 0, 0), b("b", 2, 0, 300), b("c", 3, 0, 600), b("d", 4, 0, 320), b("e", 5, 0, -200)},
			"- a\n  - b\n    - c\n  - d\n- e\n", "list-nesting-inferred 0 < 300; list-nesting-inferred 300 < 600"},
		{"płytszy poziom innej numeracji", []docx.Block{n("a", 0, 1), n("b", 1, 1), b("c", 2, 0, 5000), b("d", 3, 1, 0)},
			"1. a\n   1. b\n   - c\n     - d\n", "list-nesting-inferred 0 < 5000"},
	})
}

// Konstruktory tabel: komórka z akapitami, wiersz, tabela o liczbie kolumn najszerszego wiersza.
func tc(blocks ...docx.Block) *docx.Cell { return &docx.Cell{ColSpan: 1, RowSpan: 1, Blocks: blocks} }

func cells(texts ...string) *docx.Row {
	r := &docx.Row{}
	for _, text := range texts {
		r.Cells = append(r.Cells, tc(para(txt(text))))
	}
	return r
}

func tbl(rows ...*docx.Row) *docx.Table {
	t := &docx.Table{Rows: rows, Source: docx.Position{Part: "/word/document.xml", Line: 9, Column: 1}}
	for _, r := range rows {
		width := r.GridBefore
		for _, c := range r.Cells {
			c.Column = width
			width += c.ColSpan
		}
		t.Columns = max(t.Columns, width)
	}
	return t
}

// TestTables: tabela jako tabela GFM z pierwszym wierszem w roli nagłówka; treść komórki w jednym wierszu; to,
// czego siatka nie odda (scalenia, kilka akapitów, lista, tabela w komórce), zgłoszone raz na tabelę.
// REQ: MD-014
func TestTables(t *testing.T) {
	span := func(c *docx.Cell, cols, rows int) *docx.Cell { c.ColSpan, c.RowSpan = cols, rows; return c }
	above := tc(para())
	above.MergedAbove = true
	deleted := cells("x", "y")
	deleted.Revision = &docx.Revision{Kind: docx.Deleted}
	shifted := cells("d")
	shifted.GridBefore = 1
	run(t, Options{}, []sample{
		{"prosta", []docx.Block{para(txt("przed")), tbl(cells("A", "B"), cells("1", "2"), cells("3", "4")), para(txt("po"))},
			"przed\n\n| A | B |\n| --- | --- |\n| 1 | 2 |\n| 3 | 4 |\n\npo\n", ""},
		{"jeden wiersz i puste komórki", []docx.Block{tbl(cells("A", "")), tbl(&docx.Row{Cells: []*docx.Cell{tc(), tc(para())}})},
			"| A | |\n| --- | --- |\n\n| | |\n| --- | --- |\n", ""},
		{"bez wierszy", []docx.Block{tbl(), para(txt("a"))}, "a\n", ""},
		{"znaki składni", one(tbl(cells("a|b", "- c", "# d"), cells("1. e", "\\", "*f* `g`"))),
			"| a\\|b | - c | # d |\n| --- | --- | --- |\n| 1. e | \\\\ | \\*f\\* \\`g\\` |\n", ""},
		{"wyróżnienia i odnośnik", one(tbl(&docx.Row{Cells: []*docx.Cell{tc(para(txt("a ", "b"), txt("b"), &docx.Link{URL: "https://example.org/x|y", Inlines: []docx.Inline{txt("c")}}))}})),
			"| **a** b[c](https://example.org/x\\|y) |\n| --- |\n", ""},
		{"scalenia", one(tbl(&docx.Row{Cells: []*docx.Cell{span(tc(para(txt("A"))), 2, 1), span(tc(para(txt("B"))), 1, 2)}}, &docx.Row{Cells: []*docx.Cell{tc(para(txt("1"))), tc(para(txt("2"))), above}})),
			"| A | | B |\n| --- | --- | --- |\n| 1 | 2 | |\n", "table-merged-cells"},
		{"krótszy i przesunięty wiersz", one(tbl(cells("A", "B", "C"), cells("1"), shifted)),
			"| A | B | C |\n| --- | --- | --- |\n| 1 | | |\n| | d | |\n", ""},
		{"treść blokowa", one(tbl(&docx.Row{Cells: []*docx.Cell{tc(para(txt("a")), para(), para(txt("b"))), tc(para(txt("c"), br(), txt("d"))),
			tc(dec("e", 1, 1), dot("f", 2), li("g", 3, 0, "lowerLetter", 2, "b)", 0)), tc(numbered(heading(2, txt("h")), "decimal", "1.2"))}})),
			"| a b | c d | 1. e • f b) g | 1.2 h |\n| --- | --- | --- | --- |\n", "table-block-content heading, line break, list, paragraphs"},
		{"tabela w komórce", one(tbl(&docx.Row{Cells: []*docx.Cell{tc(para(txt("a")), tbl(cells("b", "c"), cells("d", "e"))), tc(&docx.ControlBlock{Blocks: []docx.Block{para(txt("f"))}})}})),
			"| a b c d e | f |\n| --- | --- |\n", "content-control-flattened; table-block-content paragraphs; table-nested"},
		{"wiersz usunięty zmianą śledzoną", one(tbl(cells("A", "B"), deleted, cells("1", "2"))), "| A | B |\n| --- | --- |\n| 1 | 2 |\n", "tracked-change-resolved"},
		{"straty akapitów komórek", one(tbl(&docx.Row{Cells: []*docx.Cell{tc(para(txt("a", "u"), &docx.Tab{}, txt("b")))}})), "| a b |\n| --- |\n", "tab-replaced; formatting-dropped underline"},
		{"lista przed i po tabeli", []docx.Block{dec("a", 1, 1), tbl(cells("A")), dec("b", 1, 2)}, "1. a\n\n| A |\n| --- |\n\n2. b\n", ""},
	})
	run(t, Options{OmitComplexTables: true}, []sample{
		{"prosta zostaje", one(tbl(cells("A", "B"), cells("1", "2"))), "| A | B |\n| --- | --- |\n| 1 | 2 |\n", ""},
		{"złożona pominięta", []docx.Block{para(txt("a")), tbl(&docx.Row{Cells: []*docx.Cell{span(tc(para(txt("A", "u")), para(txt("B"))), 2, 1)}}, cells("1", "2")), para(txt("b"))},
			"a\n\nb\n", "table-omitted block content, merged cells"},
		{"z tabelą w komórce pominięta", one(tbl(&docx.Row{Cells: []*docx.Cell{tc(tbl(cells("b")))}})), "", "table-omitted nested table"},
	})
}

// TestImages: obraz jako ![tekst alternatywny](adres "tytuł") z adresem z nazwy części albo z funkcji odbiorcy;
// obraz bez adresu daje tekst alternatywny i zgłoszenie.
// REQ: MD-015
func TestImages(t *testing.T) {
	png := &docx.Resource{Part: "/word/media/image1.png", ContentType: "image/png"}
	emf := &docx.Resource{Part: "/customXml/a b.emf", ContentType: "image/x-emf"}
	run(t, Options{}, []sample{
		{"w tekście", one(para(txt("a "), &docx.Image{Resource: png, Name: "Obraz 1", Description: "Schemat [1]\nobiegu", Title: "Tytuł \"x\""}, txt(" b"))),
			"a ![Schemat \\[1\\] obiegu](media/image1.png \"Tytuł \\\"x\\\"\") b\n", ""},
		{"bez opisu", one(para(&docx.Image{Resource: png, Name: "Obraz 1"})), "![](media/image1.png)\n", ""},
		{"tytuł jako opis", one(para(&docx.Image{Resource: png, Title: "T"})), "![T](media/image1.png)\n", ""},
		{"zakotwiczony w nieobsługiwanym formacie", one(para(&docx.Image{Resource: emf, Floating: true})),
			"![](<customXml/a b.emf>)\n", "image-position-dropped; image-format-unsupported image/x-emf"},
		{"połączony i bez danych", one(para(&docx.Image{URL: "https://example.org/a.png", Description: "opis"}, txt(" "), &docx.Image{Description: "*drugi*"}, &docx.Image{})),
			"opis \\*drugi\\*\n", "image-omitted linked; image-omitted no data; image-omitted no data"},
		{"w odnośniku, pozycji listy i komórce", []docx.Block{para(&docx.Link{URL: "https://example.org/", Inlines: []docx.Inline{&docx.Image{Resource: png, Description: "a"}}}),
			&docx.Paragraph{Inlines: []docx.Inline{&docx.Image{Resource: png}}, Numbering: &docx.Numbering{List: 1, Format: "decimal", Number: 1, Label: "1."}},
			tbl(&docx.Row{Cells: []*docx.Cell{tc(para(&docx.Image{Resource: &docx.Resource{Part: "/word/media/a|b.png"}, Description: "c|d"}))}})},
			"[![a](media/image1.png)](https://example.org/)\n\n1. ![](media/image1.png)\n\n| ![c\\|d](media/a\\|b.png) |\n| --- |\n", ""},
	})
	address := func(img *docx.Image) string {
		switch img.Description {
		case "brak":
			return ""
		case "schemat":
			return "data:image/png;base64,AAAA"
		}
		return "https://cdn.example.org/" + strings.TrimPrefix(img.Resource.Part, "/word/media/")
	}
	run(t, Options{ImageURL: address}, []sample{
		{"adres z funkcji", one(para(&docx.Image{Resource: png, Description: "a"}, &docx.Image{Resource: png, Description: "brak"}, &docx.Image{Resource: png, Description: "schemat"})),
			"![a](https://cdn.example.org/image1.png)brakschemat\n", "image-omitted no address; link-scheme-blocked data:image/png;base64,AAAA"},
	})
}

// TestNotes: odesłanie do przypisu to [^etykieta], a definicje stoją na końcu dokumentu w kolejności pierwszego
// odesłania, z treścią blokową wciętą o cztery odstępy.
// REQ: MD-016
func TestNotes(t *testing.T) {
	ref := func(kind docx.NoteKind, number int, blocks ...docx.Block) *docx.NoteRef {
		return &docx.NoteRef{Kind: kind, Number: number, Note: &docx.Note{Kind: kind, Blocks: blocks}}
	}
	first := ref(docx.Footnote, 1, para(txt("pierwszy ", "b"), txt("przypis")), para(txt("drugi akapit")), dot("x", 1), dot("y", 1), tbl(cells("A", "B")))
	again := &docx.NoteRef{Kind: docx.Footnote, Number: 3, Note: first.Note}
	custom := ref(docx.Footnote, 0, para(txt("* własny")))
	custom.CustomMark = true
	inner := ref(docx.Footnote, 9, para(txt("w przypisie")))
	run(t, Options{}, []sample{
		{"przypisy", []docx.Block{para(txt("a"), first, txt(" b"), ref(docx.Endnote, 1, para(txt("końcowy"), inner)), again), heading(1, txt("c"), ref(docx.Footnote, 2, para(txt("# drugi")))),
			tbl(&docx.Row{Cells: []*docx.Cell{tc(para(txt("d"), custom, txt("*")))}})},
			"a[^1] b[^e1][^1]\n\n# c[^2]\n\n| d[^c1]\\* |\n| --- |\n\n" +
				"[^1]: **pierwszy** przypis\n\n    drugi akapit\n\n    - x\n    - y\n\n    | A | B |\n    | --- | --- |\n\n" +
				"[^e1]: końcowy\n\n[^2]: \\# drugi\n\n[^c1]: \\* własny\n", ""},
		{"wykrzyknik przed odesłaniem i odnośnikiem", one(para(txt("a!"), ref(docx.Footnote, 1, para(txt("b"))), txt(" c!", "b"), &docx.Link{URL: "https://example.org/", Inlines: []docx.Inline{txt("d")}})),
			"a\\![^1] **c!**[d](https://example.org/)\n\n[^1]: b\n", ""},
		{"bez przypisu i bez treści", one(para(txt("a"), &docx.NoteRef{Kind: docx.Footnote, Number: 1}, ref(docx.Footnote, 2, para()), ref(docx.Footnote, 3, para(txt("b"))))),
			"a[^3]\n\n[^3]: b\n", ""},
		{"powtórzony numer", one(para(ref(docx.Footnote, 1, para(txt("a"))), ref(docx.Footnote, 1, para(txt("b"))))), "[^1][^1a]\n\n[^1]: a\n\n[^1a]: b\n", ""},
		{"straty treści przypisu", one(para(txt("a"), ref(docx.Footnote, 1, para(txt("b", "u"))), txt("c", "sup"))),
			"a[^1]c\n\n[^1]: b\n", "formatting-dropped underline; formatting-dropped superscript"},
	})
	run(t, Options{OmitComplexTables: true}, []sample{
		{"przypis w pominiętej tabeli", []docx.Block{tbl(&docx.Row{Cells: []*docx.Cell{tc(para(txt("a"), ref(docx.Footnote, 1, para(txt("x")))), para(txt("b")))}}), para(txt("c"), ref(docx.Footnote, 2, para(txt("y"))))},
			"c[^2]\n\n[^2]: y\n", "table-omitted block content"},
	})
}

// TestObjects: kontrolki treści i pola formularzy jako to, co w nich widać; pole tekstowe jako bloki po akapicie
// kotwicy; wzór jako jego znaki; zapis wymowy pominięty.
// REQ: MD-017
func TestObjects(t *testing.T) {
	control := &docx.ContentControl{Kind: docx.ControlKind("text")}
	row := cells("a", "b")
	row.Controls = []*docx.ContentControl{control}
	row2 := cells("c", "d")
	row2.Controls = []*docx.ContentControl{control}
	form := func(f *docx.FormField, result ...docx.Inline) *docx.Field {
		return &docx.Field{Instruction: "FORM", Result: result, Form: f}
	}
	box := &docx.TextBox{Blocks: []docx.Block{para(txt("w polu")), dot("x", 1)}}
	run(t, Options{}, []sample{
		{"kontrolki", []docx.Block{&docx.ControlBlock{ContentControl: docx.ContentControl{Kind: "rich-text"}, Blocks: []docx.Block{para(txt("a "), &docx.ControlInline{ContentControl: docx.ContentControl{Kind: "checkbox"}, Inlines: []docx.Inline{txt("☒")}})}},
			tbl(row, row2)}, "a ☒\n\n| a | b |\n| --- | --- |\n| c | d |\n", "content-control-flattened rich-text; content-control-flattened checkbox; content-control-flattened text"},
		{"pola formularza", one(para(form(&docx.FormField{Kind: docx.FormText}, txt("Jan")), txt(" "), form(&docx.FormField{Kind: docx.FormCheckbox, Checked: true}), form(&docx.FormField{Kind: docx.FormCheckbox}), txt(" "),
			form(&docx.FormField{Kind: docx.FormDropDown, Items: []string{"tak", "nie"}, Selected: 1}), txt(" "), form(&docx.FormField{Kind: docx.FormDropDown, Items: []string{"tak"}, Selected: 5}))),
			"Jan ☒☐ nie\n", "content-control-flattened form text; content-control-flattened form checkbox; content-control-flattened form checkbox; content-control-flattened form drop-down; content-control-flattened form drop-down"},
		{"pole tekstowe", []docx.Block{para(txt("przed "), box, txt("po")), para(&docx.TextBox{Blocks: []docx.Block{para(txt("samo"))}}), tbl(&docx.Row{Cells: []*docx.Cell{tc(para(txt("k"), &docx.TextBox{Blocks: []docx.Block{para(txt("w komórce"))}}))}})},
			"przed po\n\nw polu\n\n- x\n\nsamo\n\n| k w komórce |\n| --- |\n", "text-box-flattened; text-box-flattened; text-box-flattened; table-block-content paragraphs"},
		{"wzór i wymowa", one(para(txt("E "), &docx.Math{Text: "x_1=a*b"}, txt(" "), &docx.Ruby{Base: []docx.Inline{txt("東京")}, Text: []docx.Inline{txt("とうきょう")}}, &docx.Bookmark{Name: "z"})),
			"E x\\_1=a\\*b 東京\n", "ruby-text-dropped"},
	})
}

// TestMath: wzór z budową jest zapisany w LaTeX-u: w wierszu między dolarami, wystawiony między podwójnymi,
// a wzór wystawiony będący całym akapitem jako blok kodu math. Dolar w tekście ma ukośnik.
// REQ: MD-021 MD-005
func TestMath(t *testing.T) {
	text := func(s string) docx.MathNode { return docx.MathNode{Kind: docx.MathText, Text: s} }
	frac := docx.MathNode{Kind: docx.MathFraction, Args: [][]docx.MathNode{{text("a")}, {text("b")}}}
	inline := &docx.Math{Text: "ab", Nodes: []docx.MathNode{frac}}
	display := &docx.Math{Text: "ab", Display: true, Nodes: []docx.MathNode{frac}}
	lines := &docx.Math{Text: "x=1y=2", Display: true, Nodes: []docx.MathNode{{Kind: docx.MathArray,
		Rows: [][][]docx.MathNode{{{text("x&=1")}}, {{text("y&=2")}}}}}}
	norm := &docx.Math{Text: "a<b", Nodes: []docx.MathNode{{Kind: docx.MathDelimiters, Begin: "|", End: "|", Args: [][]docx.MathNode{{text("a<b$")}}}}}
	partial := &docx.Math{Text: "a", Nodes: []docx.MathNode{{Kind: docx.MathBorderBox, Options: []string{"hideTop"}, Args: [][]docx.MathNode{{text("a")}}}}}
	run(t, Options{}, []sample{
		{"w wierszu", one(para(txt("Iloraz "), inline, txt(" i koniec."))), "Iloraz $\\frac{a}{b}$ i koniec.\n", ""},
		{"cyfra za wzorem", one(para(inline, txt("5 i "), inline, txt("a"))), "$\\frac{a}{b}$&#53; i $\\frac{a}{b}$a\n", ""},
		{"wyróżnienie obok", one(para(txt("x", "b"), inline, txt("y", "b"))), "**x**$\\frac{a}{b}$**y**\n", ""},
		{"wystawiony sam w akapicie", one(para(display, &docx.Bookmark{Name: "z"})), "```math\n\\frac{a}{b}\n```\n", ""},
		{"wystawiony z wierszami", []docx.Block{para(txt("przed")), para(lines), para(txt("po"))},
			"przed\n\n```math\n\\begin{aligned} x&=1 \\\\\ny&=2 \\end{aligned}\n```\n\npo\n", ""},
		{"wystawiony w tekście", one(para(txt("Stąd "), display, txt("."))), "Stąd $$\\frac{a}{b}$$.\n", ""},
		{"wystawiony w nagłówku i w liście", []docx.Block{heading(1, display), dec("a", 1, 1), dec("", 1, 2)}, "# $$\\frac{a}{b}$$\n\n1. a\n", ""},
		{"w pozycji listy", one(numbered(para(display), "decimal", "1.")), "1. $$\\frac{a}{b}$$\n", ""},
		{"w komórce tabeli", one(tbl(&docx.Row{Cells: []*docx.Cell{tc(para(norm)), tc(para(display))}})),
			"| $\\left\\vert a< b\\$\\right\\vert$ | $$\\frac{a}{b}$$ |\n| --- | --- |\n", ""},
		{"wzory obok siebie", one(para(inline, inline, display, inline, display, display, txt("."))),
			"$\\frac{a}{b} \\frac{a}{b}$ $$\\frac{a}{b}$$ $\\frac{a}{b}$ $$\\frac{a}{b}$$ $$\\frac{a}{b}$$.\n", ""},
		{"uproszczenie", one(para(partial)), "$\\boxed{a}$\n", "math-simplified borderBox hideTop"},
		{"bez budowy", one(para(txt("E "), &docx.Math{Text: "x_1=a*b"})), "E x\\_1=a\\*b\n", ""},
		{"pusty", one(para(txt("a"), &docx.Math{Nodes: []docx.MathNode{}}, txt("b"))), "ab\n", ""},
		{"dolar w tekście", one(para(txt("od $5 do 10$ zł"))), "od \\$5 do 10\\$ zł\n", ""},
	})
}

// TestDropCap: inicjał jest początkiem następnego akapitu.
// REQ: MD-019
func TestDropCap(t *testing.T) {
	cap := func(s string) *docx.Paragraph {
		p := para(txt(s))
		p.DropCap = true
		return p
	}
	run(t, Options{}, []sample{
		{"akapit", []docx.Block{cap("A"), para(txt("kapit z inicjałem.")), para(txt("Następny."))}, "Akapit z inicjałem.\n\nNastępny.\n", ""},
		{"nagłówek", []docx.Block{cap("T"), heading(2, txt("ytuł"))}, "## Tytuł\n", ""},
		{"bez następnego", []docx.Block{cap("A"), tbl(cells("x"))}, "A\n\n| x |\n| --- |\n", ""},
		{"w komórce", one(tbl(&docx.Row{Cells: []*docx.Cell{{ColSpan: 1, Blocks: []docx.Block{cap("A"), para(txt("kapit"))}}}})), "| Akapit |\n| --- |\n", ""},
	})
}

// TestReviewAndPageContent: zmiany śledzone zapisane po przyjęciu, komentarze pominięte, nagłówki i stopki stron
// pominięte z jedną uwagą.
// REQ: MD-018
func TestReviewAndPageContent(t *testing.T) {
	change := func(kind docx.RevisionKind, text string) *docx.Change {
		return &docx.Change{Revision: docx.Revision{Kind: kind}, Inlines: []docx.Inline{txt(text)}}
	}
	marked := func(kind docx.RevisionKind, p *docx.Paragraph) *docx.Paragraph {
		p.Mark = &docx.Revision{Kind: kind}
		return p
	}
	run(t, Options{}, []sample{
		{"w tekście", one(para(txt("a "), change(docx.Inserted, "nowe"), change(docx.Deleted, "stare"), change(docx.MovedFrom, "stąd"), change(docx.MovedTo, " tu"))), "a nowe tu\n", "tracked-change-resolved"},
		{"znak akapitu", []docx.Block{marked(docx.Deleted, para(txt("pierwszy "))), marked(docx.Deleted, heading(1, txt("drugi "))), heading(2, txt("trzeci")),
			marked(docx.Inserted, para(txt("czwarty"))), marked(docx.Deleted, para(txt("ostatni"))), tbl(cells("A"))},
			"## pierwszy drugi trzeci\n\nczwarty\n\nostatni\n\n| A |\n| --- |\n", "tracked-change-resolved; tracked-change-resolved; tracked-change-resolved"},
		{"komentarz", one(para(&docx.CommentMark{Kind: docx.CommentStart}, txt("a"), &docx.CommentMark{Kind: docx.CommentEnd}, &docx.CommentMark{Kind: docx.CommentReference})), "a\n", "comment-dropped"},
	})
	doc := &docx.Document{Body: one(para(txt("a"))), Sections: []*docx.Section{{Headers: []*docx.HeaderFooter{{Kind: "default"}}},
		{Footers: []*docx.HeaderFooter{{Kind: "default", Blocks: one(para(txt("Strona")))}, {Kind: "first", Blocks: one(para(txt("x")))}}}}}
	md, losses := Write(doc, Options{})
	if string(md) != "a\n" || len(losses) != 1 || losses[0].Code != LossHeaderFooterOmitted || losses[0].Line != 0 {
		t.Errorf("nagłówki i stopki: %q %+v", md, losses)
	}
}

// TestLossCodesInCatalogue: każdy kod straty, który zgłasza pisarz, jest w katalogu docs/losses.md.
// REQ: LOSS-001
func TestLossCodesInCatalogue(t *testing.T) {
	b, err := os.ReadFile("../docs/losses.md")
	if err != nil {
		t.Fatal(err)
	}
	catalogue := map[string]bool{}
	for _, m := range regexp.MustCompile("(?m)^\\| `([a-z0-9-]+)` \\|").FindAllStringSubmatch(string(b), -1) {
		catalogue[m[1]] = true
	}
	for _, code := range lossCodes {
		if !catalogue[code] {
			t.Errorf("kod %s nie jest w docs/losses.md", code)
		}
	}
}

var update = flag.Bool("update", false, "zapisz wzorce korpusu (*.md, *.write-losses.txt) od nowa")

// TestWriteCorpus zapisuje każdy dokument korpusu własnego i porównuje Markdown oraz raport strat zapisu ze wzorcami
// leżącymi obok dokumentu (kryterium K2); wzorce zmienia się przez -update i przegląd różnicy. Dwa przebiegi dają
// te same bajty, a wynik ma postać kanoniczną bloków.
// REQ: MD-001 MD-008
func TestWriteCorpus(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "testdata", "corpus", "*", "*.doc[xm]"))
	if len(files) == 0 {
		t.Fatal("brak dokumentów korpusu")
	}
	for _, p := range files {
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		info, _ := f.Stat()
		doc, _, err := docx.Read(f, info.Size(), docx.Options{})
		if err != nil {
			t.Errorf("%s: %v", p, err)
			f.Close()
			continue
		}
		first, losses := Write(doc, Options{})
		second, _ := Write(doc, Options{})
		f.Close()
		if string(first) != string(second) {
			t.Errorf("%s: dwa przebiegi dały różne bajty", p)
		}
		if len(first) == 0 || strings.Contains(string(first), "\n\n\n") || !strings.HasSuffix(string(first), "\n") || strings.HasSuffix(string(first), "\n\n") {
			t.Errorf("%s: wynik nie ma postaci kanonicznej bloków", p)
		}
		var report strings.Builder
		for _, l := range losses {
			fmt.Fprintf(&report, "%s\t%s\t%s\t%d:%d\t%s\n", l.Code, l.Part, l.Path, l.Line, l.Column, l.Detail)
		}
		base := strings.TrimSuffix(p, filepath.Ext(p))
		for _, g := range []struct{ suffix, got string }{{".md", string(first)}, {".write-losses.txt", report.String()}} {
			if *update {
				if err := os.WriteFile(base+g.suffix, []byte(g.got), 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			want, err := os.ReadFile(base + g.suffix)
			if err != nil {
				t.Errorf("%s: brak wzorca (go test ./mdwriter -run TestWriteCorpus -update)", base+g.suffix)
				continue
			}
			if string(want) != g.got {
				t.Errorf("%s: wynik różni się od wzorca", base+g.suffix)
			}
		}
	}
}
