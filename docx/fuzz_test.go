package docx

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/polestorm/godocxgo/internal/docxtest"
	"github.com/polestorm/gozipgo/zipreader"
)

// FuzzRead podaje dowolne bajty jako dokument (docs/fuzzing.md). Niezmienniki: bez paniki; błąd to *Error albo
// *zipreader.Error; drugi odczyt tych samych bajtów daje ten sam dokument, te same straty i ten sam błąd.
// REQ: SAFE-002
func FuzzRead(f *testing.F) {
	f.Add(docxtest.Document(docxtest.Paragraph("a")))
	f.Add(docxtest.Package(contentTypes(wordType, ""),
		rels("_rels/.rels", `<Relationship Id="rId1" Type="`+relOfficeDocument+`" Target="word/document.xml"/>`+
			`<Relationship Id="rId2" Type="`+relCoreProps+`" Target="docProps/core.xml"/>`),
		docxtest.Part{Name: "word/document.xml", Content: docxtest.DocumentXML("")},
		rels("word/_rels/document.xml.rels", `<Relationship Id="rId1" Type="`+relPrefix+`image" Target="http://example.org/a.png" TargetMode="External"/>`),
		docxtest.Part{Name: "docProps/core.xml", Content: `<a xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>t</dc:title></a>`}))
	for _, probe := range numberingProbes {
		f.Add(probe.document())
	}
	f.Add(buildDoc(`<w:tbl><w:tblGrid><w:gridCol/></w:tblGrid>`+tr(`<w:gridBefore w:val="1"/>`, tc(`<w:gridSpan w:val="2"/><w:vMerge w:val="restart"/>`, "a"))+
		tr("", tc(`<w:gridSpan w:val="2"/><w:vMerge/>`, "b"), `<w:tc><w:tbl>`+tr("", tc("", "c"))+`</w:tbl><w:p/></w:tc>`)+`</w:tbl>`, "", ""))
	f.Add(notesDoc(`<w:p><w:commentRangeStart w:id="0"/><w:r><w:footnoteReference w:id="1"/></w:r><w:r><w:commentReference w:id="0"/></w:r></w:p>`,
		`<w:footnote w:id="1"><w:p><w:r><w:t>a</w:t></w:r></w:p></w:footnote>`, `<w:endnote w:id="1"><w:p/></w:endnote>`,
		`<w:comment w:id="0" w:author="a"><w:p/></w:comment>`))
	f.Add(sectionDoc(`<w:p><w:pPr><w:sectPr><w:headerReference w:type="default" r:id="header1"/></w:sectPr></w:pPr></w:p>`+
		`<w:sectPr><w:footerReference w:type="first" r:id="footer1"/><w:titlePg/></w:sectPr>`, "header1", `<w:p/>`, "footer1", `<w:p/>`))
	f.Add(drawingDoc(graphic("anchor", `<wp:docPr id="1" name="a" descr="b"/>`, pic("p", `<a:blip r:embed="img" r:link="ext"/>`)+
		`<wps:wsp><wps:txbx><w:txbxContent><w:p/></w:txbxContent></wps:txbx></wps:wsp>`) +
		`<w:r><w:pict><v:shape alt="a"><v:imagedata r:id="img"/><v:textbox><w:txbxContent><w:p/></w:txbxContent></v:textbox></v:shape></w:pict></w:r>` +
		`<m:oMath><m:r><m:t>x</m:t></m:r></m:oMath>`))
	files, _ := filepath.Glob(filepath.Join(corpusRoot, "corpus", "*", "*.doc[xm]"))
	for _, p := range files {
		if b, err := os.ReadFile(p); err == nil && len(b) < 64<<10 {
			f.Add(b)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		doc, losses, err := read(data)
		if err != nil {
			var de *Error
			var ze *zipreader.Error
			if !errors.As(err, &de) && !errors.As(err, &ze) {
				t.Fatalf("błąd spoza katalogu: %v", err)
			}
		}
		doc2, losses2, err2 := read(data)
		if (err == nil) != (err2 == nil) || err != nil && err.Error() != err2.Error() {
			t.Fatalf("drugi odczyt dał inny błąd: %v, %v", err, err2)
		}
		if err == nil && (dump(doc) != dump(doc2) || dumpLosses(losses) != dumpLosses(losses2)) {
			t.Fatal("drugi odczyt dał inny wynik")
		}
	})
}
