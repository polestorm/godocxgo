// Package docx reads a DOCX file (WordprocessingML, ECMA-376) into a document model.
//
// The package is being built in stages. Today Read gives the paragraphs and headings of the document body, with
// text that does not depend on how the file splits it into runs, the formatting the model keeps, fields, links and
// bookmarks, together with the document properties. Lists, tables, images and notes come next; until then they are
// reported as losses.
//
//	doc, losses, err := docx.Read(f, size, docx.Options{})
//	for _, block := range doc.Body {
//		if p, ok := block.(*docx.Paragraph); ok {
//			fmt.Println(p.HeadingLevel, p.Text())
//		}
//	}
//
// Nothing is fetched from outside the file and nothing is dropped silently: every item that is not carried over is
// a Loss with a stable code and its place in the file. Limits against hostile archives are on by default.
package docx
