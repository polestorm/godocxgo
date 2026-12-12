package docx

import (
	"testing"

	"github.com/polestorm/godocxgo/internal/docxtest"
)

func fldChar(kind, inner string) string {
	return `<w:r><w:fldChar w:fldCharType="` + kind + `">` + inner + `</w:fldChar></w:r>`
}

func instrText(s string) string {
	return `<w:r><w:instrText xml:space="preserve">` + s + `</w:instrText></w:r>`
}

// TestNestedFieldInInstruction: pole w instrukcji innego pola jest jej częścią; w modelu jest pole zewnętrzne
// z instrukcją, w której pole wewnętrzne zastąpił jego zapisany wynik (zapisany jako w:instrText albo w:t).
// REQ: PAR-011
func TestNestedFieldInInstruction(t *testing.T) {
	got, losses := body(t, `<w:p>`+fldChar("begin", "")+instrText(` IF "`)+
		fldChar("begin", "")+instrText(" SEQ Zał \\* Alphabetic ")+fldChar("separate", "")+instrText("A")+fldChar("end", "")+
		instrText(`-`)+fldChar("begin", "")+instrText(" DOCPROPERTY x ")+fldChar("separate", "")+`<w:r><w:t>7</w:t></w:r>`+fldChar("end", "")+
		fldChar("begin", "")+instrText(" bez wyniku ")+fldChar("end", "")+
		instrText(`" = "A-7" "tak" "nie" `)+fldChar("separate", "")+`<w:r><w:t>tak</w:t></w:r>`+fldChar("end", "")+`</w:p>`, "", "")
	check(t, "bloki", got, `p
  field "IF \"A-7\" = \"A-7\" \"tak\" \"nie\""
    text "tak"`)
	check(t, "straty", lossCodesOf(losses), "")
}

// TestFormFields: pola formularza starszego typu z opisem z w:ffData; dane prywatne pola pomijane.
// REQ: OBJ-019
func TestFormFields(t *testing.T) {
	got, losses := body(t, `<w:p>`+
		fldChar("begin", `<w:ffData><w:name w:val="Nazwisko"/><w:enabled/><w:calcOnExit w:val="0"/><w:helpText w:type="text" w:val="pomoc"/>`+
			`<w:statusText w:type="text" w:val="stan"/><w:entryMacro w:val="m"/><w:textInput><w:type w:val="date"/><w:default w:val="jutro"/>`+
			`<w:maxLength w:val="10"/><w:format w:val="dd.MM.yyyy"/></w:textInput></w:ffData><w:fldData>AAAA</w:fldData>`)+
		instrText(" FORMTEXT ")+fldChar("separate", "")+`<w:r><w:t>Kowalski</w:t></w:r>`+fldChar("end", "")+
		fldChar("begin", `<w:ffData><w:name w:val="Zgoda"/><w:enabled w:val="0"/><w:checkBox><w:sizeAuto/><w:default w:val="0"/><w:checked/></w:checkBox></w:ffData>`)+
		instrText(" FORMCHECKBOX ")+fldChar("end", "")+
		fldChar("begin", `<w:ffData><w:name w:val="Domyślne"/><w:checkBox><w:size w:val="20"/><w:default w:val="1"/></w:checkBox></w:ffData>`)+
		instrText(" FORMCHECKBOX ")+fldChar("end", "")+
		fldChar("begin", `<w:ffData><w:name w:val="Dział"/><w:ddList><w:result w:val="1"/><w:default w:val="0"/><w:listEntry w:val="Produkcja"/>`+
			`<w:listEntry w:val="Jakość"/></w:ddList><w:obcy/></w:ffData>`)+
		instrText(" FORMDROPDOWN ")+fldChar("end", "")+
		`<w:fldSimple w:instr=" DATE "><w:fldData>AAAA</w:fldData><w:r><w:t>dziś</w:t></w:r></w:fldSimple></w:p>`, "", "")
	check(t, "bloki", got, `p
  field "FORMTEXT" form=text name="Nazwisko" help="pomoc" status="stan" type=date default="jutro" format="dd.MM.yyyy" max=10
    text "Kowalski"
  field "FORMCHECKBOX" form=checkbox name="Zgoda" disabled checked=true
  field "FORMCHECKBOX" form=checkbox name="Domyślne" checked=true
  field "FORMDROPDOWN" form=drop-down name="Dział" items=["Produkcja" "Jakość"] selected=1
  field "DATE"
    text "dziś"`)
	check(t, "straty", lossCodesOf(losses), "unknown-element w:obcy http://schemas.openxmlformats.org/wordprocessingml/2006/main")
}

// TestRuby: tekst z zapisem wymowy; do tekstu akapitu wchodzi tekst podstawowy.
// REQ: OBJ-020
func TestRuby(t *testing.T) {
	doc, losses, err := read(buildDoc(`<w:p><w:r><w:t>a</w:t></w:r><w:r><w:ruby><w:rubyPr><w:rubyAlign w:val="center"/><w:hps w:val="10"/><w:lid w:val="ja-JP"/></w:rubyPr>`+
		`<w:rt><w:r><w:t>とう</w:t></w:r></w:rt><w:rubyBase><w:r><w:rPr><w:b/></w:rPr><w:t>東</w:t></w:r></w:rubyBase><w:obcy/></w:ruby></w:r><w:r><w:t>b</w:t></w:r></w:p>`, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "bloki", dumpWithoutPositions(doc), `p
  text "a"
  ruby
    text "東" [b]
    guide
      text "とう"
  text "b"`)
	check(t, "straty", lossCodesOf(losses), "unknown-element w:obcy http://schemas.openxmlformats.org/wordprocessingml/2006/main")
	if got := doc.Body[0].(*Paragraph).Text(); got != "a東b" {
		t.Errorf("tekst: %q", got)
	}
}

// TestLegacyElements: zakresy uprawnień do edycji są pomijane; elementy wartości wyliczanych bez zapisanego wyniku,
// pismo odręczne, treść dołączona i dokument podrzędny są zgłaszane.
// REQ: OBJ-021
func TestLegacyElements(t *testing.T) {
	got, losses := body(t, `<w:permStart w:id="1" w:edGrp="everyone"/><w:p><w:permStart w:id="2" w:ed="a"/><w:r><w:t>a</w:t><w:dayLong/><w:pgNum/><w:contentPart r:id="x"/></w:r>`+
		`<w:permEnd w:id="2"/><w:subDoc r:id="x"/></w:p><w:permEnd w:id="1"/><w:altChunk r:id="x"><w:altChunkPr><w:matchSrc/></w:altChunkPr></w:altChunk>`, "", "")
	check(t, "bloki", got, "p\n  text \"a\"")
	check(t, "straty", lossCodesOf(losses), "field-without-result w:dayLong; field-without-result w:pgNum; drawing-dropped ink; unsupported-element w:subDoc; unsupported-element w:altChunk")
}

// TestPartsNotRead: część o typie, którego czytnik nie zna, jest zgłaszana; części znane, obrazy, część bez typu
// (zgłoszona osobno) i części zgłoszone jako obiekt osadzony albo treść dołączona nie dają drugiego wpisu.
// REQ: PKG-012
func TestPartsNotRead(t *testing.T) {
	_, losses, err := read(docxtest.Package(
		contentTypes(wordType, `<Default Extension="png" ContentType="image/png"/><Default Extension="sigs" ContentType="application/vnd.openxmlformats-package.digital-signature-origin"/>`+
			`<Default Extension="html" ContentType="text/html"/><Default Extension="xlsx" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"/>`+
			`<Override PartName="/word/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/>`+
			`<Override PartName="/word/nowe.xml" ContentType="application/vnd.example.nowe+xml"/>`),
		rels("_rels/.rels", `<Relationship Id="rId1" Type="`+relOfficeDocument+`" Target="word/document.xml"/>`),
		docxtest.Part{Name: "word/document.xml", Content: docxtest.DocumentXML("")},
		rels("word/_rels/document.xml.rels", `<Relationship Id="a" Type="`+relAltChunk+`" Target="wklejka.html"/><Relationship Id="p" Type="`+relPrefix+`package" Target="arkusz.xlsx"/>`),
		docxtest.Part{Name: "word/theme/theme1.xml", Content: "<a/>"}, docxtest.Part{Name: "word/media/nieużywany.png", Content: "x"},
		docxtest.Part{Name: "word/wklejka.html", Content: "x"}, docxtest.Part{Name: "word/arkusz.xlsx", Content: "x"},
		docxtest.Part{Name: "word/bez.typu", Content: "x"}, docxtest.Part{Name: "_xmlsignatures/origin.sigs", Content: ""},
		docxtest.Part{Name: "word/nowe.xml", Content: "<a/>"}))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "straty", lossCodesOf(losses), "part-without-content-type ; embedded-object-dropped package; "+
		"part-not-read application/vnd.openxmlformats-package.digital-signature-origin; part-not-read application/vnd.example.nowe+xml")
	if l := losses[2]; l.Part != "/_xmlsignatures/origin.sigs" {
		t.Errorf("część: %+v", l)
	}
}
