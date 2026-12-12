package docx

import (
	"testing"

	"github.com/polestorm/godocxgo/internal/docxtest"
)

// sectionDoc buduje dokument z częściami nagłówków i stopek: parts to pary „nazwa pliku, zawartość elementu
// głównego”; plik o nazwie zaczynającej się od "header" ma element w:hdr, inny w:ftr.
func sectionDoc(body string, parts ...string) []byte {
	ns := ` xmlns:w="` + docxtest.NamespaceW + `" xmlns:r="` + docxtest.NamespaceR + `"`
	out := []docxtest.Part{
		contentTypes(wordType, ""),
		rels("_rels/.rels", `<Relationship Id="rId1" Type="`+relOfficeDocument+`" Target="word/document.xml"/>`),
		{Name: "word/document.xml", Content: docxtest.DocumentXML(body)},
	}
	docRels := `<Relationship Id="ext" Type="` + relHeader + `" Target="http://example.org/h.xml" TargetMode="External"/>`
	for i := 0; i+1 < len(parts); i += 2 {
		rel, root := relFooter, "ftr"
		if len(parts[i]) > 6 && parts[i][:6] == "header" {
			rel, root = relHeader, "hdr"
		}
		docRels += `<Relationship Id="` + parts[i] + `" Type="` + rel + `" Target="` + parts[i] + `.xml"/>`
		out = append(out, docxtest.Part{Name: "word/" + parts[i] + ".xml", Content: `<w:` + root + ns + `>` + parts[i+1] + `</w:` + root + `>`})
	}
	return docxtest.Package(append(out, rels("word/_rels/document.xml.rels", docRels))...)
}

// TestSections: sekcje w kolejności dokumentu, akapit kończący sekcję, nagłówki i stopki jako bloki; układ strony
// pomijany, zmiana śledzona właściwości sekcji i odesłanie bez części zgłaszane.
// REQ: OBJ-010 OBJ-011
func TestSections(t *testing.T) {
	doc, losses, err := read(sectionDoc(
		`<w:p><w:r><w:t>a</w:t></w:r></w:p>`+
			`<w:p><w:pPr><w:sectPr><w:headerReference w:type="default" r:id="header1"/><w:footerReference w:type="first" r:id="footer1"/>`+
			`<w:footnotePr><w:pos w:val="pageBottom"/><w:numFmt w:val="lowerRoman"/><w:numStart w:val="2"/><w:numRestart w:val="eachSect"/></w:footnotePr>`+
			`<w:type w:val="continuous"/><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1417"/><w:pgBorders><w:top w:val="single"/></w:pgBorders>`+
			`<w:pgNumType w:start="1"/><w:cols w:num="2"><w:col w:w="100"/></w:cols><w:titlePg/><w:docGrid w:linePitch="360"/></w:sectPr></w:pPr>`+
			`<w:r><w:t>b</w:t></w:r></w:p><w:p><w:r><w:t>c</w:t></w:r></w:p>`+
			`<w:sectPr><w:headerReference w:type="default" r:id="header1"/><w:headerReference w:type="even" r:id="brak"/>`+
			`<w:headerReference w:type="first" r:id="ext"/><w:pgSz w:w="1"/><w:sectPrChange w:id="1"/><w:nieznany/></w:sectPr>`,
		"header1", `<w:tbl><w:tr><w:tc><w:p><w:r><w:t>P-07</w:t></w:r></w:p></w:tc></w:tr></w:tbl><w:p><w:r><w:nieznany/></w:r></w:p>`,
		"footer1", `<w:p><w:r><w:t xml:space="preserve">Strona </w:t></w:r><w:fldSimple w:instr=" PAGE "><w:r><w:t>1</w:t></w:r></w:fldSimple></w:p>`))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "model", dumpWithoutPositions(doc), `p
  text "a"
p ends-section=1
  text "b"
p
  text "c"
section 1 break=continuous title-page
  header default /word/header1.xml
    table cols=1
      row
        cell col=0
          p
            text "P-07"
    p
  footer first /word/footer1.xml
    p
      text "Strona "
      field "PAGE"
        text "1"
section 2
  header default /word/header1.xml
    table cols=1
      row
        cell col=0
          p
            text "P-07"
    p`)
	if doc.Sections[0].Headers[0].Blocks[0] != doc.Sections[1].Headers[0].Blocks[0] {
		t.Errorf("część nagłówka wskazana przez dwie sekcje powinna być czytana raz")
	}
	check(t, "straty", lossCodesOf(losses), "external-relationship header http://example.org/h.xml; relationship-missing brak; relationship-missing ext; property-change-dropped w:sectPrChange; "+
		"unknown-element w:nieznany http://schemas.openxmlformats.org/wordprocessingml/2006/main; unknown-element w:nieznany http://schemas.openxmlformats.org/wordprocessingml/2006/main")
	if l := losses[5]; l.Part != "/word/header1.xml" || l.Path != "/w:hdr[1]/w:p[1]/w:r[1]/w:nieznany[1]" {
		t.Errorf("miejsce straty w nagłówku: %+v", l)
	}
}

// TestPageBackground: tło strony to wygląd; jest pomijane bez zgłoszenia.
// REQ: OBJ-011
func TestPageBackground(t *testing.T) {
	doc, losses, err := read(docxtest.Package(
		contentTypes(wordType, ""),
		rels("_rels/.rels", `<Relationship Id="rId1" Type="`+relOfficeDocument+`" Target="word/document.xml"/>`),
		docxtest.Part{Name: "word/document.xml", Content: `<w:document xmlns:w="` + docxtest.NamespaceW + `"><w:background w:color="FFFF00"><w:drawing/></w:background>` +
			`<w:body><w:p><w:r><w:t>a</w:t></w:r></w:p></w:body></w:document>`}))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Body) != 1 || len(doc.Sections) != 0 || len(losses) != 0 {
		t.Errorf("bloki %d, sekcje %d, straty: %s", len(doc.Body), len(doc.Sections), lossCodesOf(losses))
	}
}
