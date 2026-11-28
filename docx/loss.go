package docx

// Loss says that something in the file was not carried over, was simplified, or needs the author's attention.
// Code is one of the Loss* constants and never changes its meaning; the catalogue is docs/losses.md in the
// repository.
type Loss struct {
	Code string
	// Part is the name of the package part the item is in or refers to, for example "/word/document.xml".
	Part string
	// Path is the place of the element in the XML of the part, for example "/w:document[1]/w:body[1]/w:tbl[3]":
	// each step is an element name as written and its number among the siblings of that name. Line and Column
	// are the same place counted in characters, from 1. All three are empty or zero for a loss about the package.
	Path         string
	Line, Column int
	// Detail names the item: an element, an option, a relationship type and target.
	Detail string
}

// Loss codes reported by Read.
const (
	// LossZipRelaxed: the archive was accepted only because a rule of the ZIP reader was relaxed; Detail is the
	// name of the option.
	LossZipRelaxed = "zip-relaxed"
	// LossPartWithoutContentType: an entry of the archive has no content type in [Content_Types].xml.
	LossPartWithoutContentType = "part-without-content-type"
	// LossMacrosDropped: the package holds a VBA project; macros are not carried over.
	LossMacrosDropped = "macros-dropped"
	// LossEmbeddedObjectDropped: an OLE object, an embedded package or an ActiveX control; Part is the embedded part.
	LossEmbeddedObjectDropped = "embedded-object-dropped"
	// LossExternalRelationship: a relationship other than a hyperlink points outside the package (a linked image,
	// a template, linked data). The target is never fetched. Detail is the relationship type and the target.
	LossExternalRelationship = "external-relationship"
)

// lossCodes lists every code the package reports; a test compares it with the catalogue.
var lossCodes = []string{
	LossZipRelaxed, LossPartWithoutContentType, LossMacrosDropped, LossEmbeddedObjectDropped, LossExternalRelationship,
	LossUnsupportedElement, LossUnknownElement, LossAlternateContentFallback, LossRelationshipMissing,
	LossNumberingUndefined, LossNumberFormatApproximated, LossPropertyChangeDropped, LossReferenceMissing,
	LossImageMissing, LossDrawingDropped, LossMathDropped, LossFieldWithoutResult, LossPartNotRead,
}
