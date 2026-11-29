// Package mdwriter writes the document model of package docx as Markdown in a canonical form: CommonMark with
// the GitHub Flavored Markdown extensions, without raw HTML, one line per paragraph, the same bytes for the same
// model. Whatever Markdown cannot express is reported as a docx.Loss with a stable code.
//
//	doc, readLosses, err := docx.Read(f, size, docx.Options{})
//	md, writeLosses := mdwriter.Write(doc, mdwriter.Options{})
//
// The package is being built in stages. Today Write gives paragraphs and headings with bold, italic and
// struck-through text, links, line breaks, the stored results of fields and bulleted and numbered lists with
// their nesting, tables, images (with the address the caller chooses) and footnotes in the [^n] syntax, which
// the reader of the result must have turned on. Tracked changes are written as accepted; comments and page
// headers and footers are left out and reported.
package mdwriter
