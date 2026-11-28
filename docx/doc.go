// Package docx reads a DOCX file (WordprocessingML, ECMA-376) into a document model.
//
// The package is being built in stages. Today Read gives the paragraphs, headings and tables of the document body:
// text that does not depend on how the file splits it into runs, the formatting the model keeps, fields, links and
// bookmarks, the numbers and bullets of lists, tables with merged cells, tracked changes, content controls, and
// the document properties; footnotes, endnotes, comments and the sections with their page headers and footers
// are in the Document next to the body. Images are in the text with their alternative text, and their data is
// read from the file on request (Resource.Open); text boxes are read as blocks. Shapes, charts and the structure
// of equations are not carried over and are reported as losses.
//
//	doc, losses, err := docx.Read(f, size, docx.Options{})
//	for _, p := range docx.Paragraphs(doc.Body) { // the paragraphs in table cells too
//		fmt.Println(p.HeadingLevel, p.Text())
//	}
//
// Nothing is fetched from outside the file and nothing is dropped silently: every item that is not carried over is
// a Loss with a stable code and its place in the file. Limits against hostile archives are on by default.
package docx
