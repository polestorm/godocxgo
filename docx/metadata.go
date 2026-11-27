package docx

import (
	"io"
	"strings"

	"github.com/polestorm/godocxgo/internal/opc"
	"github.com/polestorm/goxmlgo/xmlreader"
)

// Metadata holds the document properties as the file gives them (ECMA-376 Part 2, clause 11, and Part 1,
// clause 22.2). A property the file does not have is empty. Dates are kept as written, in the W3CDTF form
// (for example "2026-11-27T09:57:00Z"); they are not parsed.
type Metadata struct {
	Title          string
	Subject        string
	Creator        string
	Keywords       string
	Description    string
	Category       string
	ContentStatus  string
	Language       string
	LastModifiedBy string
	Revision       string
	Created        string
	Modified       string
	// Application and AppVersion name the program that wrote the file; Company and DocumentTemplate come from the
	// same part (the extended properties).
	Application      string
	AppVersion       string
	Company          string
	DocumentTemplate string
}

const (
	nsCore     = "http://schemas.openxmlformats.org/package/2006/metadata/core-properties"
	nsDC       = "http://purl.org/dc/elements/1.1/"
	nsDCTerms  = "http://purl.org/dc/terms/"
	nsExtended = "http://schemas.openxmlformats.org/officeDocument/2006/extended-properties"
	nsExtStr   = "http://purl.oclc.org/ooxml/officeDocument/extendedProperties"
)

// readMetadata czyta właściwości podstawowe i rozszerzone; części, której pakiet nie ma, nie czyta.
func readMetadata(pkg *opc.Package, coreName, appName string, m *Metadata) error {
	core := map[[2]string]*string{
		{nsDC, "title"}: &m.Title, {nsDC, "subject"}: &m.Subject, {nsDC, "creator"}: &m.Creator,
		{nsDC, "description"}: &m.Description, {nsDC, "language"}: &m.Language,
		{nsCore, "keywords"}: &m.Keywords, {nsCore, "category"}: &m.Category, {nsCore, "contentStatus"}: &m.ContentStatus,
		{nsCore, "lastModifiedBy"}: &m.LastModifiedBy, {nsCore, "revision"}: &m.Revision,
		{nsDCTerms, "created"}: &m.Created, {nsDCTerms, "modified"}: &m.Modified,
	}
	if err := readProperties(pkg, coreName, core); err != nil {
		return err
	}
	app := map[[2]string]*string{}
	for _, ns := range []string{nsExtended, nsExtStr} {
		app[[2]string{ns, "Application"}] = &m.Application
		app[[2]string{ns, "AppVersion"}] = &m.AppVersion
		app[[2]string{ns, "Company"}] = &m.Company
		app[[2]string{ns, "Template"}] = &m.DocumentTemplate
	}
	return readProperties(pkg, appName, app)
}

// readProperties czyta część właściwości: tekst elementów drugiego poziomu, których nazwa jest w fields.
func readProperties(pkg *opc.Package, name string, fields map[[2]string]*string) error {
	if _, ok := pkg.Part(name); !ok {
		return nil
	}
	rc, err := pkg.OpenPart(name)
	if err != nil {
		return convertError(err)
	}
	defer rc.Close()
	r := xmlreader.New(rc, xmlreader.Options{})
	depth := 0
	var target *string
	var text strings.Builder
	for {
		t, err := r.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return xmlError(name, err)
		}
		switch t.Kind {
		case xmlreader.KindDoctype:
			return &Error{Code: opc.CodeDoctype, Part: name, Line: t.Line, Column: t.Column, Message: "DOCTYPE is not allowed in a package"}
		case xmlreader.KindStartElement:
			depth++
			if depth == 2 {
				target = fields[[2]string{t.Name.Space, t.Name.Local}]
				text.Reset()
			}
		case xmlreader.KindText:
			if target != nil && depth == 2 {
				text.Write(t.Data)
			}
		case xmlreader.KindEndElement:
			if depth == 2 && target != nil {
				*target = text.String()
				target = nil
			}
			depth--
		}
	}
}
