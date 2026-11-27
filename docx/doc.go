// Package docx reads a DOCX file (WordprocessingML, ECMA-376) into a document model.
//
// The package is being built in stages. Today Read opens the package, finds the main document part, reads the
// document properties and reports what the package holds that will not be carried over (macros, embedded objects,
// external relationships). The document body (paragraphs, lists, tables, images, notes) comes next.
//
//	doc, losses, err := docx.Read(f, size, docx.Options{})
//
// Nothing is fetched from outside the file and nothing is dropped silently: every item that is not carried over is
// a Loss with a stable code. Limits against hostile archives are on by default.
package docx
