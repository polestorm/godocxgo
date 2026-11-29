package mdwriter

import (
	"os"
	"path/filepath"
	"regexp"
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
		{"kontrolka bloku", one(&docx.ControlBlock{Blocks: []docx.Block{para(txt("w kontrolce"))}}), "w kontrolce\n", ""},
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
			"**a b c**\n", "field-result-used REF"},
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

// TestSymbols: znak z kroju symbolicznego to U+FFFD ze zgłoszeniem kroju i kodu.
// REQ: MD-010
func TestSymbols(t *testing.T) {
	run(t, Options{}, []sample{
		{"symbol", one(para(txt("a "), &docx.Symbol{Font: "Wingdings", Char: 0xf0fc})), "a \uFFFD\n", "symbol-font Wingdings U+F0FC"},
	})
}

// TestNotWrittenYet: to, czego pisarz jeszcze nie zapisuje, jest zgłaszane kodem tymczasowym, a treść, którą da
// się zapisać akapitami, przechodzi: pozycja listy jako akapit z numerem, komórki tabeli jako akapity.
// REQ: MD-011
func TestNotWrittenYet(t *testing.T) {
	table := &docx.Table{Rows: []*docx.Row{{Cells: []*docx.Cell{{Blocks: []docx.Block{para(txt("a"))}}, {Blocks: []docx.Block{para(txt("b"))}}}}}}
	run(t, Options{}, []sample{
		{"lista", []docx.Block{numbered(para(txt("raz")), "decimal", "1."), numbered(para(txt("dwa")), "lowerLetter", "a)"), numbered(para(txt("trzy")), "bullet", "\uf0b7")},
			"1\\. raz\n\na) dwa\n\n• trzy\n", ""},
		{"tabela", one(table), "a\n\nb\n", "not-written table"},
		{"obiekty w tekście", one(para(txt("a"), &docx.NoteRef{Kind: docx.Footnote}, &docx.Image{}, &docx.TextBox{}, &docx.Math{Text: "x"},
			&docx.CommentMark{Kind: docx.CommentStart}, &docx.CommentMark{Kind: docx.CommentReference}, &docx.Bookmark{Name: "z"},
			&docx.ControlInline{Inlines: []docx.Inline{txt(" b")}}, &docx.Ruby{Base: []docx.Inline{txt(" c")}, Text: []docx.Inline{txt("d")}})),
			"a b c\n", "not-written footnote; not-written image; not-written text box; not-written equation; not-written comment"},
	})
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

// TestWriteCorpus zapisuje każdy dokument korpusu własnego: bez paniki, dwa razy te same bajty, bez znaków
// sterujących poza końcem wiersza.
// REQ: MD-001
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
		first, _ := Write(doc, Options{})
		second, _ := Write(doc, Options{})
		f.Close()
		if string(first) != string(second) {
			t.Errorf("%s: dwa przebiegi dały różne bajty", p)
		}
		if len(first) == 0 || strings.Contains(string(first), "\n\n\n") || !strings.HasSuffix(string(first), "\n") || strings.HasSuffix(string(first), "\n\n") {
			t.Errorf("%s: wynik nie ma postaci kanonicznej bloków", p)
		}
	}
}
