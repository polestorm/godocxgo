// Pakiet docxtest buduje w testach najmniejsze poprawne dokumenty DOCX z podanych części XML: jeden przypadek
// z wymagań to kilka wierszy XML zamiast pliku z Worda. Wynik jest powtarzalny co do bajta (gozipgo/zipwriter),
// więc nadaje się też na wejścia startowe fuzzerów. Dokumenty pisane przez prawdziwe programy trzyma korpus
// (testdata/corpus).
package docxtest

import (
	"bytes"

	"github.com/polestorm/gozipgo/zipwriter"
)

// Part to jedna część pakietu: nazwa bez ukośnika na początku i treść.
type Part struct {
	Name    string
	Content string
}

// Przestrzenie nazw i typy z ECMA-376 (odmiana Transitional), w brzmieniu, w jakim występują w plikach.
const (
	NamespaceW = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	NamespaceR = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"

	contentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
		`</Types>`
	rootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
		`</Relationships>`
)

// Package składa archiwum z podanych części, w podanej kolejności, bez żadnych dodatków: wywołujący odpowiada za
// [Content_Types].xml i relacje. Służy do przypadków, w których te części są przedmiotem testu.
func Package(parts ...Part) []byte {
	var buf bytes.Buffer
	w := zipwriter.New(&buf)
	for _, p := range parts {
		if err := w.Add(zipwriter.Header{Name: p.Name, Method: zipwriter.Deflate}, []byte(p.Content)); err != nil {
			panic("docxtest: " + err.Error())
		}
	}
	if err := w.Close(); err != nil {
		panic("docxtest: " + err.Error())
	}
	return buf.Bytes()
}

// Document buduje dokument z samą częścią główną: body to zawartość w:body (akapity, tabele; w:sectPr nie jest
// wymagany). Przedrostki w i r są zadeklarowane. Dodatkowe części (style, numeracja, przypisy) wywołujący podaje
// razem z własnymi relacjami przez Package; Document jest dla przypadków, którym wystarcza treść.
func Document(body string) []byte {
	return Package(
		Part{"[Content_Types].xml", contentTypes},
		Part{"_rels/.rels", rootRels},
		Part{"word/document.xml", DocumentXML(body)},
	)
}

// DocumentXML zwraca część główną z podaną zawartością w:body.
func DocumentXML(body string) string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
		`<w:document xmlns:w="` + NamespaceW + `" xmlns:r="` + NamespaceR + `"><w:body>` + body + `</w:body></w:document>`
}

// Paragraph zwraca akapit z jednym przebiegiem; text musi być już zapisany jak treść XML (&amp; &lt;).
func Paragraph(text string) string {
	return `<w:p><w:r><w:t xml:space="preserve">` + text + `</w:t></w:r></w:p>`
}
