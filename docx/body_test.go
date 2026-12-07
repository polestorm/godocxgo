package docx

import (
	"strconv"
	"strings"
	"testing"

	"github.com/polestorm/godocxgo/internal/docxtest"
)

const stylesHead = `<w:styles xmlns:w="` + docxtest.NamespaceW + `">`

// buildDoc składa dokument z treścią w:body, częścią stylów i dodatkowymi relacjami części głównej.
func buildDoc(body, styles, moreRels string) []byte {
	return docxtest.Package(
		contentTypes(wordType, ""),
		rels("_rels/.rels", `<Relationship Id="rId1" Type="`+relOfficeDocument+`" Target="word/document.xml"/>`),
		docxtest.Part{Name: "word/document.xml", Content: `<w:document xmlns:w="` + docxtest.NamespaceW + `" xmlns:r="` + docxtest.NamespaceR + `" ` +
			`xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" xmlns:w14="urn:w14" xmlns:x="urn:x" mc:Ignorable="w14"><w:body>` +
			body + `</w:body></w:document>`},
		rels("word/_rels/document.xml.rels", `<Relationship Id="rIdS" Type="`+relStyles+`" Target="styles.xml"/>`+moreRels),
		docxtest.Part{Name: "word/styles.xml", Content: stylesHead + styles + `</w:styles>`},
	)
}

// dumpWithoutPositions zwraca zrzut samych bloków (bez wiersza dokumentu) bez pozycji w źródle, które nie są
// przedmiotem testów jednostkowych.
func dumpWithoutPositions(doc *Document) string {
	var lines []string
	for _, line := range strings.Split(strings.TrimSuffix(dump(doc), "\n"), "\n")[1:] {
		if head := strings.TrimLeft(line, " "); strings.HasPrefix(head, "p") || strings.HasPrefix(head, "table ") {
			if i := strings.LastIndex(line, " @"); i >= 0 {
				line = line[:i]
			}
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// body czyta dokument i zwraca zrzut bloków oraz straty.
func body(t *testing.T, bodyXML, styles, moreRels string) (string, []Loss) {
	t.Helper()
	doc, losses, err := read(buildDoc(bodyXML, styles, moreRels))
	if err != nil {
		t.Fatal(err)
	}
	return dumpWithoutPositions(doc), losses
}

func check(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s:\n--- jest ---\n%s\n--- oczekiwane ---\n%s", name, got, want)
	}
}

func lossCodesOf(losses []Loss) string {
	var s []string
	for _, l := range losses {
		s = append(s, l.Code+" "+l.Detail)
	}
	return strings.Join(s, "; ")
}

func run(props, text string) string {
	return `<w:r><w:rPr>` + props + `</w:rPr><w:t xml:space="preserve">` + text + `</w:t></w:r>`
}

// TestParagraphText: tekst akapitu nie zależy od podziału na przebiegi; znaczniki sprawdzania pisowni, numery
// wersji i podział strony z ostatniego renderowania nie dzielą tekstu; odstępy bez xml:space="preserve" są obcinane.
// REQ: PAR-001 PAR-003 PAR-010
func TestParagraphText(t *testing.T) {
	got, losses := body(t, `<w:p w:rsidR="00A1"><w:r w:rsidRPr="00B2"><w:t>[[Data </w:t></w:r><w:proofErr w:type="spellStart"/>`+
		`<w:r><w:t xml:space="preserve"> wyda</w:t></w:r><w:proofErr w:type="spellEnd"/><w:r><w:lastRenderedPageBreak/><w:t>nia | date]]</w:t></w:r>`+
		`<w:r><w:t>  </w:t></w:r></w:p><w:p/>`, "", "")
	check(t, "bloki", got, "p\n  text \"[[Data wydania | date]]\"\np")
	if len(losses) != 0 {
		t.Errorf("straty: %v", losses)
	}
	doc, _, _ := read(buildDoc(`<w:p><w:r><w:t>a</w:t><w:tab/><w:t>b</w:t><w:br/><w:t>c</w:t><w:br w:type="page"/></w:r>`+
		run(`<w:vanish/>`, "ukryte")+`<w:r><w:sym w:font="Wingdings" w:char="F0FC"/></w:r></w:p>`, "", ""))
	if got := doc.Body[0].(*Paragraph).Text(); got != "a\tb\nc✓" {
		t.Errorf("Text() = %q", got)
	}
}

// TestRunFormatting: formatowanie bezpośrednie, wartości wyłączające, sklejanie przebiegów o tym samym formatowaniu,
// kolor tekstu i tła, właściwości wyglądu pomijane bez zgłoszenia, nieznana właściwość zgłaszana.
// REQ: PAR-004 PAR-020
func TestRunFormatting(t *testing.T) {
	got, losses := body(t, `<w:p>`+
		run(`<w:b/><w:rFonts w:ascii="Arial"/><w:sz w:val="24"/><w:color w:val="FF0000"/><w:lang w:val="pl-PL"/><w14:ligatures w14:val="all"/>`, "gruby ")+
		run(`<w:b w:val="1"/><w:noProof/>`, "dalej")+
		run(`<w:b w:val="0"/><w:i w:val="true"/><w:u w:val="single"/>`, " kursywa")+
		run(`<w:strike/><w:vertAlign w:val="superscript"/><w:highlight w:val="yellow"/><w:smallCaps/><w:caps/>`, "x")+
		run(`<w:dstrike/><w:vertAlign w:val="subscript"/><w:u w:val="none"/><w:highlight w:val="none"/><w:color w:val="auto" w:themeColor="text1"/><w:shd w:val="clear" w:color="auto" w:fill="ffff00"/>`, "y")+
		run(`<w:rPrChange w:id="1"/><x:other/>`, "z")+
		`</w:p>`, "", "")
	check(t, "bloki", got, `p
  text "gruby " [b color=FF0000]
  text "dalej" [b]
  text " kursywa" [i u]
  text "x" [strike sup smallcaps caps highlight=yellow]
  text "y" [strike sub shading=FFFF00]
  text "z"`)
	check(t, "straty", lossCodesOf(losses), "property-change-dropped w:rPrChange; unknown-element x:other urn:x")
}

// TestStyles: styl akapitu z dziedziczeniem, styl domyślny, ustawienia domyślne dokumentu, styl znaku; właściwości
// przełączane znoszą się między poziomami, a formatowanie bezpośrednie rozstrzyga.
// REQ: PAR-005 PAR-007
func TestStyles(t *testing.T) {
	styles := `<w:docDefaults><w:rPrDefault><w:rPr><w:sz w:val="22"/></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:jc w:val="both"/></w:pPr></w:pPrDefault></w:docDefaults>` +
		`<w:latentStyles w:count="1"><w:lsdException w:name="Normal"/></w:latentStyles>` +
		`<w:style w:type="paragraph" w:default="1" w:styleId="Normalny"><w:name w:val="Normal"/></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Baza"><w:name w:val="Base"/><w:basedOn w:val="Normalny"/><w:pPr><w:jc w:val="center"/><w:ind w:left="720"/></w:pPr><w:rPr><w:b/><w:i/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Pochodny"><w:name w:val="Derived"/><w:basedOn w:val="Baza"/><w:rPr><w:i w:val="0"/></w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Petla"><w:name w:val="Loop"/><w:basedOn w:val="Petla"/></w:style>` +
		`<w:style w:type="character" w:styleId="Mocny"><w:name w:val="Strong"/><w:rPr><w:b/><w:u w:val="single"/></w:rPr></w:style>` +
		`<w:style w:type="table" w:styleId="Tabela"><w:name w:val="Table"/><w:tblPr/></w:style>`
	got, losses := body(t,
		`<w:p><w:r><w:t>zwykły</w:t></w:r></w:p>`+
			`<w:p><w:pPr><w:pStyle w:val="Pochodny"/></w:pPr><w:r><w:t>po stylu </w:t></w:r>`+run(`<w:rStyle w:val="Mocny"/>`, "znosi")+run(`<w:rStyle w:val="Mocny"/><w:b/>`, "wprost")+`</w:p>`+
			`<w:p><w:pPr><w:pStyle w:val="Brak"/><w:jc w:val="end"/></w:pPr>`+run(`<w:rStyle w:val="Mocny"/>`, "mocny")+`</w:p>`+
			`<w:p><w:pPr><w:pStyle w:val="Petla"/><w:pageBreakBefore/></w:pPr></w:p>`, styles, "")
	check(t, "bloki", got, `p style=Normalny name="Normal" align=both
  text "zwykły"
p style=Pochodny name="Derived" align=center left=720
  text "po stylu" [b]
  text "znosi" [u style=Mocny]
  text "wprost" [b u style=Mocny]
p style=Normalny name="Normal" align=right
  text "mocny" [b u style=Mocny]
p style=Petla name="Loop" align=both page-break-before`)
	if len(losses) != 0 {
		t.Errorf("straty: %v", losses)
	}
}

// TestHeadings: poziom nagłówka z poziomu konspektu akapitu albo stylu, a bez niego z nazwy stylu "heading N";
// poziom 9 konspektu to tekst podstawowy.
// REQ: PAR-006
func TestHeadings(t *testing.T) {
	styles := `<w:style w:type="paragraph" w:default="1" w:styleId="N"><w:name w:val="Normal"/></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Nagwek1"><w:name w:val="heading 1"/><w:basedOn w:val="N"/><w:pPr><w:outlineLvl w:val="0"/></w:pPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Punkt"><w:name w:val="Punkt"/><w:basedOn w:val="Nagwek1"/></w:style>` +
		`<w:style w:type="paragraph" w:styleId="H3"><w:name w:val="Heading 3"/></w:style>` +
		`<w:style w:type="paragraph" w:styleId="H10"><w:name w:val="heading 10"/></w:style>`
	p := func(props string) string { return `<w:p><w:pPr>` + props + `</w:pPr><w:r><w:t>x</w:t></w:r></w:p>` }
	got, _ := body(t, p(`<w:pStyle w:val="Nagwek1"/>`)+p(`<w:pStyle w:val="Punkt"/>`)+p(`<w:pStyle w:val="H3"/>`)+p(`<w:pStyle w:val="H10"/>`)+
		p(`<w:outlineLvl w:val="4"/>`)+p(`<w:pStyle w:val="Nagwek1"/><w:outlineLvl w:val="9"/>`), styles, "")
	check(t, "bloki", got, `p style=Nagwek1 name="heading 1" heading=1
  text "x"
p style=Punkt name="Punkt" heading=1
  text "x"
p style=H3 name="Heading 3" heading=3
  text "x"
p style=H10 name="heading 10"
  text "x"
p style=N name="Normal" heading=5
  text "x"
p style=Nagwek1 name="heading 1"
  text "x"`)
}

// TestSpecialCharacters: tabulator, podziały, łącznik nierozdzielający i miękki, znak z kroju symbolicznego.
// REQ: PAR-008 PAR-009
func TestSpecialCharacters(t *testing.T) {
	got, losses := body(t, `<w:p><w:r><w:t>a</w:t><w:tab/><w:ptab w:relativeTo="margin" w:alignment="right" w:leader="none"/><w:br/><w:cr/>`+
		`<w:br w:type="page"/><w:br w:type="column"/><w:br w:type="textWrapping" w:clear="all"/><w:t>b</w:t><w:noBreakHyphen/><w:t>c</w:t><w:softHyphen/><w:t>d</w:t></w:r>`+
		`<w:r><w:rPr><w:b/></w:rPr><w:sym w:font="Wingdings" w:char="F0FC"/><w:sym w:font="Symbol" w:char="zz"/>`+
		`<w:sym w:font="Symbol" w:char="00B3"/><w:sym w:font="Symbol" w:char="F060"/><w:sym w:font="Other" w:char="F041"/><w:sym w:font="MS Gothic" w:char="2610"/><w:sym w:font="Other" w:char="007F"/></w:r></w:p>`, "", "")
	check(t, "bloki", got, "p\n  text \"a\"\n  tab\n  tab\n  break line\n  break line\n  break page\n  break column\n  break line\n"+
		"  text \"b\u2011c\\u00add\"\n  sym font=\"Wingdings\" char=F0FC unicode=2713 [b]\n  sym font=\"Symbol\" char=00B3 unicode=2265 [b]\n"+
		"  sym font=\"Symbol\" char=F060 [b]\n  sym font=\"Other\" char=F041 [b]\n  sym font=\"MS Gothic\" char=2610 unicode=2610 [b]\n  sym font=\"Other\" char=007F [b]")
	check(t, "straty", lossCodesOf(losses), "unsupported-element w:sym")
}

// TestFields: pole proste i złożone z wynikiem, pole zagnieżdżone, pole bez wyniku, pole przez kilka akapitów,
// instrukcja HYPERLINK jako odnośnik.
// REQ: PAR-011
func TestFields(t *testing.T) {
	fld := func(kind string) string { return `<w:r><w:fldChar w:fldCharType="` + kind + `"/></w:r>` }
	instr := func(s string) string { return `<w:r><w:instrText xml:space="preserve">` + s + `</w:instrText></w:r>` }
	text := func(s string) string { return `<w:r><w:t xml:space="preserve">` + s + `</w:t></w:r>` }
	got, losses := body(t,
		`<w:p>`+text("Strona ")+`<w:fldSimple w:instr=" PAGE "><w:r><w:t>3</w:t></w:r></w:fldSimple>`+text(" z ")+
			fld("begin")+instr(" NUM")+instr("PAGES  \\* Arabic ")+fld("separate")+text("12")+fld("end")+
			fld("begin")+instr("XE \"hasło\"")+fld("end")+`</w:p>`+
			`<w:p>`+fld("begin")+instr(` TOC \o "1-3" `)+fld("separate")+text("Cel ")+
			fld("begin")+instr(" PAGEREF _Toc1 \\h ")+fld("separate")+text("3")+fld("end")+`</w:p>`+
			`<w:p>`+text("Zakres 4")+`</w:p>`+
			`<w:p>`+fld("end")+text("po spisie ")+
			fld("begin")+instr(` HYPERLINK "https://example.org/a b" \l "kotwica" \o "Podpowiedź \"x\"" `)+fld("separate")+text("odnośnik")+fld("end")+
			fld("end")+instr("luzem")+`</w:p>`, "", "")
	check(t, "bloki", got, `p
  text "Strona "
  field "PAGE"
    text "3"
  text " z "
  field "NUMPAGES  \\* Arabic"
    text "12"
  field "XE \"hasło\""
p
  field "TOC \\o \"1-3\"" continues
    text "Cel "
    field "PAGEREF _Toc1 \\h"
      text "3"
p
  field "TOC \\o \"1-3\"" continued continues
    text "Zakres 4"
p
  field "TOC \\o \"1-3\"" continued
  text "po spisie "
  link url="https://example.org/a b" anchor="kotwica" tooltip="Podpowiedź \"x\""
    text "odnośnik"`)
	check(t, "straty", lossCodesOf(losses), "unsupported-element w:fldChar end without a field; unsupported-element w:instrText outside a field instruction")
}

// TestHyperlinksAndBookmarks: odnośnik z relacji zewnętrznej, odnośnik do zakładki, brak relacji zgłoszony,
// zakładka w akapicie i między akapitami, znacznik inteligentny przezroczysty.
// REQ: PAR-012 PAR-013 PAR-014
func TestHyperlinksAndBookmarks(t *testing.T) {
	got, losses := body(t,
		`<w:bookmarkStart w:id="1" w:name="przed"/><w:bookmarkEnd w:id="1"/>`+
			`<w:p><w:bookmarkStart w:id="2" w:name="_Toc1"/><w:r><w:t>Cel</w:t></w:r><w:bookmarkEnd w:id="2"/>`+
			`<w:hyperlink r:id="rId7" w:tooltip="Strona" w:history="1">`+run(`<w:rStyle w:val="Hipercze"/>`, "przykład")+`<w:r><w:t>owy</w:t></w:r></w:hyperlink>`+
			`<w:hyperlink w:anchor="_Toc1"><w:r><w:t>do celu</w:t></w:r></w:hyperlink>`+
			`<w:hyperlink r:id="rId9"><w:r><w:t>bez relacji</w:t></w:r></w:hyperlink>`+
			`<w:smartTag w:uri="urn:schemas-microsoft-com:office:smarttags" w:element="place"><w:smartTagPr><w:attr w:name="a" w:val="b"/></w:smartTagPr><w:r><w:t>Kraków</w:t></w:r></w:smartTag>`+
			`</w:p>`, "",
		`<Relationship Id="rId7" Type="`+relHyperlink+`" Target="https://example.org/?a=1&amp;b=2#c" TargetMode="External"/>`)
	check(t, "bloki", got, `p
  bookmark "przed"
  bookmark "_Toc1"
  text "Cel"
  link url="https://example.org/?a=1&b=2#c" tooltip="Strona"
    text "przykład" [style=Hipercze]
    text "owy"
  link anchor="_Toc1"
    text "do celu"
  link
    text "bez relacji"
  text "Kraków"`)
	check(t, "straty", lossCodesOf(losses), "relationship-missing rId9")
	if l := losses[0]; l.Part != "/word/document.xml" || l.Path != "/w:document[1]/w:body[1]/w:p[1]/w:hyperlink[3]" || l.Line != 1 || l.Column == 0 {
		t.Errorf("miejsce straty: %+v", l)
	}
}

// TestParagraphProperties: wyrównanie w odmianie Strict sprowadzone do nazw Transitional, właściwości układu
// pomijane bez zgłoszenia, zmiana śledzona znaku akapitu w modelu, numeracja bez definicji zgłaszana.
// REQ: PAR-002 PAR-021
func TestParagraphProperties(t *testing.T) {
	got, losses := body(t, `<w:p><w:pPr><w:keepNext/><w:spacing w:after="120"/><w:ind w:left="720"/><w:tabs><w:tab w:val="left" w:pos="100"/></w:tabs>`+
		`<w:pBdr><w:top w:val="single"/></w:pBdr><w:jc w:val="start"/><w:rPr><w:b/><w:ins w:id="1" w:author="Autor Testowy"/></w:rPr>`+
		`<w:numPr><w:ilvl w:val="0"/><w:numId w:val="2"/></w:numPr><w:pPrChange w:id="3"/></w:pPr><w:r><w:t>x</w:t></w:r></w:p>`, "", "")
	check(t, "bloki", got, "p align=left left=720 mark-inserted author=\"Autor Testowy\" date=\n  text \"x\"")
	check(t, "straty", lossCodesOf(losses), "property-change-dropped w:pPrChange; numbering-undefined numId 2")
}

// TestSymbolFontText: tekst w kroju symbolicznym jest zapisany znakami Unicode: kody z obszaru prywatnego i znaki
// wpisane wprost; krój bierze się z przebiegu, ze stylu znaku, ze stylu akapitu i z ustawień domyślnych, krój
// z motywu zasłania nazwę, a znak bez odpowiednika i tekst w zwykłym kroju zostają bez zmian.
// REQ: PAR-023
func TestSymbolFontText(t *testing.T) {
	fonts := func(name string) string { return `<w:rFonts w:ascii="` + name + `" w:hAnsi="` + name + `"/>` }
	styles := `<w:style w:type="character" w:styleId="Sym"><w:rPr>` + fonts("Symbol") + `</w:rPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Wing"><w:rPr>` + fonts("Wingdings") + `</w:rPr></w:style>`
	got, losses := body(t, `<w:p>`+run(fonts("Symbol"), "\uf0b3 a\uf02d2 \uf060")+run(fonts("Arial"), "\uf0b3a")+
		run(`<w:rStyle w:val="Sym"/>`, "m")+run(`<w:rFonts w:asciiTheme="minorHAnsi" w:ascii="Symbol" w:hAnsi="Symbol"/>`, "a\uf0b3")+
		run(`<w:rFonts w:hAnsi="Symbol"/>`, "a\u00b3\uf0b3")+`</w:p>`+
		`<w:p><w:pPr><w:pStyle w:val="Wing"/></w:pPr>`+run("", "\uf0fc")+run(fonts("Times New Roman"), "\uf0fc")+`</w:p>`, styles, "")
	check(t, "bloki", got, "p\n  text \"≥ α−2 \\uf060\\uf0b3a\"\n  text \"μ\" [style=Sym]\n  text \"a≥a≥≥\"\n"+
		"p style=Wing name=\"\"\n  text \"✓\\uf0fc\"")
	check(t, "straty", lossCodesOf(losses), "")
}

// TestParagraphIndent: wcięcie tekstu akapitu z akapitu, ze stylu i z ustawień domyślnych; wysunięcie pierwszego
// wiersza go nie zmienia.
// REQ: PAR-024
func TestParagraphIndent(t *testing.T) {
	styles := `<w:docDefaults><w:pPrDefault><w:pPr><w:ind w:left="50"/></w:pPr></w:pPrDefault></w:docDefaults>` +
		`<w:style w:type="paragraph" w:styleId="Base"><w:pPr><w:ind w:start="900" w:hanging="200"/></w:pPr></w:style>` +
		`<w:style w:type="paragraph" w:styleId="Child"><w:basedOn w:val="Base"/><w:pPr><w:ind w:firstLine="100"/></w:pPr></w:style>`
	p := func(props string) string { return `<w:p><w:pPr>` + props + `</w:pPr><w:r><w:t>x</w:t></w:r></w:p>` }
	doc, _, err := read(buildDoc(p("")+p(`<w:pStyle w:val="Child"/>`)+p(`<w:pStyle w:val="Child"/><w:ind w:left="-300" w:hanging="360"/>`)+
		p(`<w:ind w:hanging="360"/>`), styles, ""))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, para := range Paragraphs(doc.Body) {
		got = append(got, strconv.Itoa(para.Indent))
	}
	check(t, "wcięcia", strings.Join(got, " "), "50 900 -300 50")
}

// TestDropCap: akapit w ramce z inicjałem jest oznaczony, zwykła ramka nie.
// REQ: PAR-022
func TestDropCap(t *testing.T) {
	got, losses := body(t, `<w:p><w:pPr><w:framePr w:dropCap="drop" w:lines="3" w:wrap="around"/></w:pPr><w:r><w:t>A</w:t></w:r></w:p>`+
		`<w:p><w:pPr><w:framePr w:dropCap="margin"/></w:pPr><w:r><w:t>B</w:t></w:r></w:p>`+
		`<w:p><w:pPr><w:framePr w:dropCap="none" w:w="2000"/></w:pPr><w:r><w:t>kapit</w:t></w:r></w:p>`, "", "")
	check(t, "bloki", got, "p drop-cap\n  text \"A\"\np drop-cap\n  text \"B\"\np\n  text \"kapit\"")
	check(t, "straty", lossCodesOf(losses), "")
}

// TestMarkupCompatibility: przestrzeń nazw oznaczona jako Ignorable jest pomijana bez zgłoszenia; z AlternateContent
// brana jest gałąź zastępcza z uwagą; bez gałęzi zastępczej i dla przestrzeni nieznanej treść jest zgłaszana.
// REQ: PAR-015 LOSS-003
func TestMarkupCompatibility(t *testing.T) {
	got, losses := body(t, `<w:p><w14:extra><w:r><w:t>pominięte</w:t></w:r></w14:extra>`+
		`<mc:AlternateContent><mc:Choice Requires="wps"><w:r><w:t>nowe</w:t></w:r></mc:Choice><mc:Fallback><w:r><w:t>zastępcze</w:t></w:r></mc:Fallback></mc:AlternateContent>`+
		`<mc:AlternateContent><mc:Choice Requires="w15"><w:r><w:t>tylko nowe</w:t></w:r></mc:Choice></mc:AlternateContent>`+
		`<x:obce><w:r><w:t>obce</w:t></w:r></x:obce><w:ruby/></w:p><w:altChunk/><x:blok/>`, "", "")
	check(t, "bloki", got, "p\n  text \"zastępcze\"")
	check(t, "straty", lossCodesOf(losses), "alternate-content-fallback requires wps; unknown-element mc:AlternateContent requires w15; "+
		"unknown-element x:obce urn:x; unsupported-element w:ruby; unsupported-element w:altChunk; unknown-element x:blok urn:x")
}
