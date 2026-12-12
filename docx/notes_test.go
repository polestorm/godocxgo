package docx

import (
	"testing"

	"github.com/polestorm/godocxgo/internal/docxtest"
)

// notesDoc buduje dokument z częściami przypisów i komentarzy; pusta część nie trafia do pakietu.
func notesDoc(body, footnotes, endnotes, comments string) []byte {
	const types = "application/vnd.openxmlformats-officedocument.wordprocessingml."
	head := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	ns := ` xmlns:w="` + docxtest.NamespaceW + `" xmlns:r="` + docxtest.NamespaceR + `"`
	parts := []docxtest.Part{
		contentTypes(wordType, ""),
		rels("_rels/.rels", `<Relationship Id="rId1" Type="`+relOfficeDocument+`" Target="word/document.xml"/>`),
		{Name: "word/document.xml", Content: docxtest.DocumentXML(body)},
	}
	docRels := ""
	for _, x := range []struct{ rel, file, root, content string }{
		{relFootnotes, "footnotes", "footnotes", footnotes}, {relEndnotes, "endnotes", "endnotes", endnotes}, {relComments, "comments", "comments", comments},
	} {
		if x.content == "" {
			continue
		}
		docRels += `<Relationship Id="r` + x.file + `" Type="` + x.rel + `" Target="` + x.file + `.xml"/>`
		parts = append(parts, docxtest.Part{Name: "word/" + x.file + ".xml", Content: head + `<w:` + x.root + ns + `>` + x.content + `</w:` + x.root + `>`})
	}
	parts = append(parts, rels("word/_rels/document.xml.rels", docRels),
		rels("word/_rels/footnotes.xml.rels", `<Relationship Id="rId9" Type="`+relHyperlink+`" Target="https://example.org/" TargetMode="External"/>`))
	return docxtest.Package(parts...)
}

// TestNotes: przypisy dolne i końcowe z osobnych części, odsyłacze z numerem kolejnym, przypisy opisujące układ
// strony pomijane, odsyłacz do przypisu, którego nie ma, zgłaszany.
// REQ: OBJ-008
func TestNotes(t *testing.T) {
	doc, losses, err := read(notesDoc(
		`<w:p><w:r><w:t>a</w:t></w:r><w:r><w:footnoteReference w:id="2"/></w:r><w:r><w:t>b</w:t></w:r><w:r><w:endnoteReference w:id="1"/></w:r>`+
			`<w:r><w:footnoteReference w:customMarkFollows="1" w:id="3"/><w:t>*</w:t></w:r><w:r><w:footnoteReference w:id="2"/></w:r><w:r><w:footnoteReference w:id="9"/></w:r></w:p>`,
		`<w:footnote w:type="separator" w:id="-1"><w:p><w:r><w:separator/></w:r></w:p></w:footnote>`+
			`<w:footnote w:type="continuationSeparator" w:id="0"><w:p><w:r><w:continuationSeparator/></w:r></w:p></w:footnote>`+
			`<w:footnote w:id="2"><w:p><w:r><w:footnoteRef/></w:r><w:r><w:t xml:space="preserve"> pierwszy </w:t></w:r>`+
			`<w:hyperlink r:id="rId9"><w:r><w:t>adres</w:t></w:r></w:hyperlink></w:p><w:tbl><w:tr><w:tc><w:p/></w:tc></w:tr></w:tbl></w:footnote>`+
			`<w:footnote w:id="3"><w:p><w:r><w:t>z własnym znakiem</w:t></w:r><w:r><w:nieznany/></w:r></w:p></w:footnote>`+
			`<w:footnote w:id="4"><w:p><w:r><w:t>bez odsyłacza</w:t></w:r></w:p></w:footnote>`,
		`<w:endnote w:id="1"><w:p><w:r><w:endnoteRef/></w:r><w:r><w:t>końcowy</w:t></w:r></w:p></w:endnote>`, ""))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "model", dumpWithoutPositions(doc), `p
  text "a"
  footnote-ref id=2 number=1
  text "b"
  endnote-ref id=1 number=1
  footnote-ref id=3 number=0 custom-mark
  text "*"
  footnote-ref id=2 number=2
  footnote-ref id=9 number=3 missing
footnote id=2
  p
    text " pierwszy "
    link url="https://example.org/"
      text "adres"
  table cols=1
    row
      cell col=0
        p
footnote id=3
  p
    text "z własnym znakiem"
footnote id=4
  p
    text "bez odsyłacza"
endnote id=1
  p
    text "końcowy"`)
	check(t, "tekst", doc.Body[0].(*Paragraph).Text(), "ab*")
	ref := doc.Body[0].(*Paragraph).Inlines[1].(*NoteRef)
	if ref.Note != doc.Footnotes[0] || ref.Note.Blocks[0].(*Paragraph).Text() != " pierwszy adres" {
		t.Errorf("odsyłacz nie wskazuje przypisu: %+v", ref)
	}
	check(t, "straty", lossCodesOf(losses), "reference-missing footnote 9; unknown-element w:nieznany http://schemas.openxmlformats.org/wordprocessingml/2006/main")
	if l := losses[1]; l.Part != "/word/footnotes.xml" || l.Path != "/w:footnotes[1]/w:footnote[4]/w:p[1]/w:r[2]/w:nieznany[1]" {
		t.Errorf("miejsce straty w przypisie: %+v", l)
	}
}

// TestComments: komentarze z osobnej części z autorem i datą; zakres i miejsce komentarza oznaczone w tekście,
// znacznik spomiędzy akapitów przeniesiony do następnego akapitu.
// REQ: OBJ-009
func TestComments(t *testing.T) {
	doc, losses, err := read(notesDoc(
		`<w:commentRangeStart w:id="1"/><w:p><w:r><w:t>a</w:t></w:r><w:commentRangeStart w:id="0"/><w:r><w:t>b</w:t></w:r><w:commentRangeEnd w:id="0"/>`+
			`<w:r><w:commentReference w:id="0"/></w:r><w:commentRangeEnd w:id="1"/><w:r><w:commentReference w:id="1"/></w:r><w:r><w:commentReference w:id="7"/></w:r></w:p>`,
		"", "",
		`<w:comment w:id="0" w:author="Anna Przykładowa" w:initials="AP" w:date="2026-11-27T10:00:00Z"><w:p><w:r><w:annotationRef/></w:r><w:r><w:t>Do sprawdzenia.</w:t></w:r></w:p></w:comment>`+
			`<w:comment w:id="1" w:author="Jan Testowy"><w:p><w:r><w:t>Zgoda.</w:t></w:r></w:p><w:p><w:r><w:t>Drugi akapit.</w:t></w:r></w:p></w:comment>`))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "model", dumpWithoutPositions(doc), `p
  comment-start id=1
  text "a"
  comment-start id=0
  text "b"
  comment-end id=0
  comment-reference id=0
  comment-end id=1
  comment-reference id=1
comment id=0 author="Anna Przykładowa" initials="AP" date=2026-11-27T10:00:00Z
  p
    text "Do sprawdzenia."
comment id=1 author="Jan Testowy" initials="" date=
  p
    text "Zgoda."
  p
    text "Drugi akapit."`)
	check(t, "tekst", doc.Body[0].(*Paragraph).Text(), "ab")
	check(t, "straty", lossCodesOf(losses), "reference-missing comment 7")
}
