package docx

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/godocxgo/internal/docxtest"
)

var updateProbes = flag.Bool("update-probes", false, "zapisz dokumenty próbne numeracji (docx/testdata/probes/numbering/*.docx) od nowa")

const probeDir = "testdata/probes/numbering"

// numberingProbe to dokument próbny numeracji: definicje, style, akapity i etykiety, których oczekujemy.
type numberingProbe struct {
	name      string
	numbering string // zawartość w:numbering
	styles    string // zawartość w:styles
	body      string // akapity; li() buduje akapit numerowany
	want      string // etykiety akapitów, oddzielone "|"; "-" dla akapitu bez numeru
}

// lvl buduje w:lvl; more to dodatkowe elementy w kolejności schematu przed w:lvlText.
func lvl(ilvl, start, format, text, more string) string {
	s := `<w:lvl w:ilvl="` + ilvl + `">`
	if start != "" {
		s += `<w:start w:val="` + start + `"/>`
	}
	return s + `<w:numFmt w:val="` + format + `"/>` + more + `<w:lvlText w:val="` + text + `"/><w:lvlJc w:val="left"/></w:lvl>`
}

func abstract(id string, levels ...string) string {
	return `<w:abstractNum w:abstractNumId="` + id + `"><w:multiLevelType w:val="multilevel"/>` + strings.Join(levels, "") + `</w:abstractNum>`
}

func num(id, abstractID, overrides string) string {
	return `<w:num w:numId="` + id + `"><w:abstractNumId w:val="` + abstractID + `"/>` + overrides + `</w:num>`
}

// li buduje akapit numerowany bezpośrednio; pusty numID daje akapit zwykły.
func li(numID, ilvl, text string) string {
	if numID == "" {
		return docxtest.Paragraph(text)
	}
	return `<w:p><w:pPr><w:numPr><w:ilvl w:val="` + ilvl + `"/><w:numId w:val="` + numID + `"/></w:numPr></w:pPr><w:r><w:t>` + text + `</w:t></w:r></w:p>`
}

// items buduje akapity z opisu "numId/poziom numId/poziom …"; "-" to akapit zwykły.
func items(spec string) string {
	var b strings.Builder
	for i, f := range strings.Fields(spec) {
		text := "p" + itoa(i+1)
		if f == "-" {
			b.WriteString(li("", "", text))
			continue
		}
		id, level, _ := strings.Cut(f, "/")
		b.WriteString(li(id, level, text))
	}
	return b.String()
}

func styled(style, text string) string {
	return `<w:p><w:pPr><w:pStyle w:val="` + style + `"/></w:pPr><w:r><w:t>` + text + `</w:t></w:r></w:p>`
}

var threeLevels = abstract("0", lvl("0", "1", "decimal", "%1.", ""), lvl("1", "1", "decimal", "%1.%2.", ""), lvl("2", "1", "lowerLetter", "%1.%2.%3)", ""))

var numberingProbes = []numberingProbe{
	{name: "multilevel",
		numbering: threeLevels + num("1", "0", ""),
		body:      items("1/0 1/1 1/1 1/0 1/1 1/2 1/2 1/1 - 1/0"),
		want:      "1.|1.1.|1.2.|2.|2.1.|2.1.a)|2.1.b)|2.2.|-|3."},
	{name: "skipped-levels",
		numbering: threeLevels + num("1", "0", ""),
		body:      items("1/1 1/0 1/2 1/0 1/1"),
		want:      "1.1.|2.|2.1.a)|3.|3.1."},
	{name: "shared-definition",
		numbering: threeLevels + num("1", "0", "") + num("2", "0", ""),
		body:      items("1/0 1/0 2/0 2/0 1/0"),
		want:      "1.|2.|3.|4.|5."},
	{name: "start-override",
		numbering: threeLevels + num("1", "0", "") +
			num("2", "0", `<w:lvlOverride w:ilvl="0"><w:startOverride w:val="1"/></w:lvlOverride>`) +
			num("3", "0", `<w:lvlOverride w:ilvl="0"><w:startOverride w:val="7"/></w:lvlOverride>`),
		body: items("1/0 1/0 2/0 2/0 1/0 2/0 3/0 3/1 3/0"),
		want: "1.|2.|1.|2.|3.|4.|7.|7.1.|8."},
	{name: "level-override",
		numbering: threeLevels + num("1", "0", "") +
			num("2", "0", `<w:lvlOverride w:ilvl="0">`+lvl("0", "4", "upperRoman", "(%1)", "")+`</w:lvlOverride>`),
		body: items("1/0 2/0 2/1 1/0"),
		want: "1.|(II)|II.1.|3."},
	{name: "level-restart",
		numbering: abstract("0", lvl("0", "1", "decimal", "%1", ""),
			lvl("1", "1", "decimal", "%1.%2", `<w:lvlRestart w:val="0"/>`),
			lvl("2", "1", "decimal", "%1.%2.%3", `<w:lvlRestart w:val="1"/>`)) + num("1", "0", ""),
		body: items("1/0 1/1 1/2 1/1 1/2 1/0 1/1 1/2"),
		want: "1|1.1|1.1.1|1.2|1.2.2|2|2.3|2.3.1"},
	{name: "formats",
		numbering: abstract("0", lvl("0", "3", "upperRoman", "%1.", ""), lvl("1", "26", "lowerLetter", "%2)", ""),
			lvl("2", "9", "decimalZero", "%1-%3", ""), lvl("3", "1", "decimal", "%1.%2.%4", `<w:isLgl/>`),
			lvl("4", "27", "upperLetter", "%5", ""), lvl("5", "1", "lowerRoman", "[%6]", ""), lvl("6", "0", "decimal", "%7", ""),
			lvl("7", "", "decimal", "%8", ""), lvl("8", "1", "none", "x%9y", "")) + num("1", "0", ""),
		body: items("1/0 1/0 1/1 1/1 1/2 1/2 1/3 1/4 1/4 1/5 1/5 1/5 1/5 1/6 1/6 1/7 1/7 1/8"),
		want: "III.|IV.|z)|aa)|IV-09|IV-10|4.27.1|AA|BB|[i]|[ii]|[iii]|[iv]|0|1|0|1|xy"},
	{name: "bullets",
		numbering: abstract("0", lvl("0", "1", "decimal", "%1.", ""), lvl("1", "1", "bullet", "o", ""),
			lvl("2", "1", "decimal", "%1.%3", "")) + num("1", "0", ""),
		body: items("1/0 1/1 1/1 1/2 1/0 1/1"),
		want: "1.|o|o|1.1|2.|o"},
	{name: "style-numbering",
		numbering: abstract("0", lvl("0", "1", "decimal", "%1", `<w:pStyle w:val="H1"/>`), lvl("1", "1", "decimal", "%1.%2", `<w:pStyle w:val="H2"/>`),
			lvl("2", "1", "decimal", "%1.%2.%3", "")) + num("1", "0", ""),
		styles: `<w:style w:type="paragraph" w:default="1" w:styleId="N"><w:name w:val="Normal"/></w:style>` +
			`<w:style w:type="paragraph" w:styleId="H1"><w:name w:val="heading 1"/><w:basedOn w:val="N"/><w:pPr><w:numPr><w:numId w:val="1"/></w:numPr><w:outlineLvl w:val="0"/></w:pPr></w:style>` +
			`<w:style w:type="paragraph" w:styleId="H2"><w:name w:val="heading 2"/><w:basedOn w:val="N"/><w:pPr><w:numPr><w:ilvl w:val="1"/><w:numId w:val="1"/></w:numPr><w:outlineLvl w:val="1"/></w:pPr></w:style>` +
			`<w:style w:type="paragraph" w:styleId="H2b"><w:name w:val="Heading 2 b"/><w:basedOn w:val="H2"/></w:style>` +
			`<w:style w:type="paragraph" w:styleId="L3"><w:name w:val="Level 3"/><w:basedOn w:val="N"/><w:pPr><w:numPr><w:ilvl w:val="2"/><w:numId w:val="1"/></w:numPr></w:pPr></w:style>`,
		body: styled("H1", "p1") + styled("H2", "p2") + styled("H2b", "p3") + styled("L3", "p4") +
			`<w:p><w:pPr><w:pStyle w:val="H1"/><w:numPr><w:numId w:val="0"/></w:numPr></w:pPr><w:r><w:t>p5</w:t></w:r></w:p>` +
			`<w:p><w:pPr><w:pStyle w:val="H1"/><w:numPr><w:ilvl w:val="1"/></w:numPr></w:pPr><w:r><w:t>p6</w:t></w:r></w:p>` +
			styled("H1", "p7"),
		want: "1|1.1|1.2|1.2.1|-|1.3|2"},
	{name: "style-link",
		numbering: abstract("0", `<w:styleLink w:val="LS"/>`, lvl("0", "1", "lowerLetter", "%1)", ""), lvl("1", "1", "decimal", "%1.%2", "")) +
			abstract("1", `<w:numStyleLink w:val="LS"/>`) + num("1", "0", "") + num("2", "1", ""),
		styles: `<w:style w:type="paragraph" w:default="1" w:styleId="N"><w:name w:val="Normal"/></w:style>` +
			`<w:style w:type="numbering" w:styleId="LS"><w:name w:val="List style"/><w:pPr><w:numPr><w:numId w:val="1"/></w:numPr></w:pPr></w:style>`,
		body: items("2/0 2/0 2/1 1/0"),
		want: "a)|b)|b.1|a)"},
}

func (probe numberingProbe) document() []byte {
	styles := probe.styles
	if styles == "" {
		styles = `<w:style w:type="paragraph" w:default="1" w:styleId="N"><w:name w:val="Normal"/></w:style>`
	}
	const types = "application/vnd.openxmlformats-officedocument.wordprocessingml."
	return docxtest.Package(
		contentTypes(wordType, `<Override PartName="/word/styles.xml" ContentType="`+types+`styles+xml"/>`+
			`<Override PartName="/word/numbering.xml" ContentType="`+types+`numbering+xml"/>`),
		rels("_rels/.rels", `<Relationship Id="rId1" Type="`+relOfficeDocument+`" Target="word/document.xml"/>`),
		docxtest.Part{Name: "word/document.xml", Content: docxtest.DocumentXML(probe.body)},
		rels("word/_rels/document.xml.rels", `<Relationship Id="rId1" Type="`+relStyles+`" Target="styles.xml"/>`+
			`<Relationship Id="rId2" Type="`+relNumbering+`" Target="numbering.xml"/>`),
		docxtest.Part{Name: "word/styles.xml", Content: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" + stylesHead + styles + `</w:styles>`},
		docxtest.Part{Name: "word/numbering.xml", Content: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
			`<w:numbering xmlns:w="` + docxtest.NamespaceW + `">` + probe.numbering + `</w:numbering>`},
	)
}

// labels zwraca etykiety akapitów dokumentu oddzielone "|", "-" dla akapitu bez numeru.
func labels(doc *Document) string {
	var out []string
	for _, p := range Paragraphs(doc.Body) {
		if p.Numbering != nil {
			out = append(out, p.Numbering.Label)
		} else {
			out = append(out, "-")
		}
	}
	return strings.Join(out, "|")
}

// TestNumberingLabels sprawdza liczniki i etykiety na dokumentach próbnych: poziomy, wznawianie, nadpisania,
// formaty numerów, numerację ze stylu.
// REQ: LST-001 LST-002 LST-003 LST-004 LST-005 LST-006 LST-007
func TestNumberingLabels(t *testing.T) {
	for _, probe := range numberingProbes {
		doc, losses, err := read(probe.document())
		if err != nil {
			t.Errorf("%s: %v", probe.name, err)
			continue
		}
		if got := labels(doc); got != probe.want {
			t.Errorf("%s:\n   jest %s\noczekiwane %s", probe.name, got, probe.want)
		}
		if len(losses) != 0 {
			t.Errorf("%s: straty: %s", probe.name, lossCodesOf(losses))
		}
	}
}

// TestNumberingAgainstWord porównuje etykiety z tym, co dla tych samych dokumentów pokazuje Word: pliki
// *.labels.txt zapisuje tools/corpus/labels-mac.sh (Word jako czarna skrzynka). Dokumenty próbne leżą
// w repozytorium, żeby pomiar dało się powtórzyć; -update-probes zapisuje je od nowa.
// REQ: LST-008
func TestNumberingAgainstWord(t *testing.T) {
	for _, probe := range numberingProbes {
		path := filepath.Join(probeDir, probe.name+".docx")
		data := probe.document()
		if *updateProbes {
			if err := os.MkdirAll(probeDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		stored, err := os.ReadFile(path)
		if err != nil || string(stored) != string(data) {
			t.Errorf("%s: dokument próbny nie odpowiada testowi (go test ./docx -run TestNumberingAgainstWord -update-probes, potem tools/corpus/labels-mac.sh)", path)
			continue
		}
		word, err := os.ReadFile(filepath.Join(probeDir, probe.name+".labels.txt"))
		if err != nil {
			t.Errorf("%s: brak etykiet z Worda (tools/corpus/labels-mac.sh)", probe.name)
			continue
		}
		doc, _, err := read(data)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, p := range Paragraphs(doc.Body) {
			label := ""
			if p.Numbering != nil {
				label = p.Numbering.Label
			}
			got = append(got, label+"\t"+p.Text())
		}
		if want := strings.TrimSuffix(string(word), "\n"); strings.Join(got, "\n") != want {
			t.Errorf("%s: etykiety inne niż w Wordzie:\n--- jest ---\n%s\n--- Word ---\n%s", probe.name, strings.Join(got, "\n"), want)
		}
	}
}

// REQ: LST-001 LST-009
func TestNumberingLosses(t *testing.T) {
	numberingXML := abstract("0", lvl("0", "1", "ordinal", "%1", ""), lvl("1", "1", "decimal", "%1.%2", "")) + num("1", "0", "") + num("5", "9", "")
	doc, losses, err := read(numberingProbe{numbering: numberingXML,
		body: items("1/0 1/0 1/1 7/0 5/0 1/4") +
			`<w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/><w:ins w:id="1" w:author="a"/></w:numPr></w:pPr></w:p>`}.document())
	if err != nil {
		t.Fatal(err)
	}
	check(t, "etykiety", labels(doc), "1|2|2.1|-|-|-|3")
	check(t, "straty", lossCodesOf(losses), "number-format-approximated ordinal; numbering-undefined numId 7; "+
		"numbering-undefined numId 5; numbering-undefined numId 1 level 4; property-change-dropped w:ins")
	if l := losses[1]; l.Path != "/w:document[1]/w:body[1]/w:p[4]" || l.Line == 0 {
		t.Errorf("miejsce straty: %+v", l)
	}
	p := doc.Body[2].(*Paragraph)
	if n := p.Numbering; n == nil || n.List != 1 || n.Level != 1 || n.Format != "decimal" || n.Number != 1 || p.Text() != "p3" {
		t.Errorf("numeracja akapitu: %+v, tekst %q", n, p.Text())
	}
}

// TestBulletSymbols: punktor zapisany kodem kroju symbolicznego jest w etykiecie znakiem Unicode; bez kroju
// symbolicznego zostaje, jak jest.
// REQ: PAR-023 LST-005
func TestBulletSymbols(t *testing.T) {
	font := func(name string) string {
		return `<w:rPr><w:rFonts w:ascii="` + name + `" w:hAnsi="` + name + `" w:hint="default"/><w:b/></w:rPr>`
	}
	bullet := func(ilvl, text, more string) string {
		return `<w:lvl w:ilvl="` + ilvl + `"><w:numFmt w:val="bullet"/><w:lvlText w:val="` + text + `"/><w:lvlJc w:val="left"/>` + more + `</w:lvl>`
	}
	numberingXML := abstract("0", bullet("0", "\uf0b7", font("Symbol")), bullet("1", "\uf0a7", font("Wingdings")),
		bullet("2", "\uf0b7", ""), bullet("3", "o", font("Courier New"))) + num("1", "0", "")
	doc, losses, err := read(numberingProbe{numbering: numberingXML, body: items("1/0 1/1 1/2 1/3")}.document())
	if err != nil {
		t.Fatal(err)
	}
	check(t, "etykiety", labels(doc), "•|▪|\uf0b7|o")
	check(t, "straty", lossCodesOf(losses), "")
}

// TestNumberingIndent sprawdza wcięcie etykiety: z poziomu numeracji, z akapitu (osobno wcięcie i pierwszy wiersz)
// i ze stylu, który nadaje numerację.
// REQ: LST-010 PAR-024
func TestNumberingIndent(t *testing.T) {
	ind := func(attrs string) string { return `<w:pPr><w:ind ` + attrs + `/></w:pPr>` }
	numberingXML := abstract("0",
		lvl("0", "1", "decimal", "%1.", ind(`w:left="720" w:hanging="360"`)),
		lvl("1", "1", "decimal", "%2)", ind(`w:start="1440" w:firstLine="100"`)),
		lvl("2", "1", "decimal", "%3", "")) + num("1", "0", "")
	styles := `<w:docDefaults><w:pPrDefault><w:pPr><w:ind w:left="50"/></w:pPr></w:pPrDefault></w:docDefaults>` +
		`<w:style w:type="paragraph" w:styleId="Own"><w:pPr><w:numPr><w:numId w:val="1"/></w:numPr><w:ind w:left="900" w:hanging="200"/></w:pPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Child"><w:basedOn w:val="Own"/><w:pPr><w:ind w:hanging="0"/></w:pPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Plain"><w:pPr><w:ind w:left="3000"/></w:pPr></w:style>`
	direct := func(more, text string) string {
		return `<w:p><w:pPr>` + more + `<w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr><w:ind w:left="1000"/></w:pPr><w:r><w:t>` + text + `</w:t></w:r></w:p>`
	}
	doc, _, err := read(numberingProbe{numbering: numberingXML, styles: styles,
		body: items("1/0 1/1 1/2") + direct("", "d") + direct(`<w:pStyle w:val="Plain"/>`, "e") +
			styled("Own", "f") + styled("Child", "g")}.document())
	if err != nil {
		t.Fatal(err)
	}
	var got, text []string
	for _, p := range Paragraphs(doc.Body) {
		got = append(got, itoa(p.Numbering.Indent))
		text = append(text, itoa(p.Indent))
	}
	check(t, "wcięcia tekstu", strings.Join(text, " "), "720 1440 50 1000 1000 900 900")
	// poziom: 720-360; 1440+100; bez wcięcia poziomu zostaje domyślne dokumentu; akapit zmienia samo wcięcie,
	// wysunięcie zostaje z poziomu; styl bez numeracji ustępuje poziomowi; styl z numeracją ma pierwszeństwo.
	check(t, "wcięcia", strings.Join(got, " "), "360 1540 50 640 640 700 900")
}
