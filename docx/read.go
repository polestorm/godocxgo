package docx

import (
	"io"
	"strconv"
	"strings"

	"github.com/polestorm/godocxgo/internal/opc"
	"github.com/polestorm/goxmlgo/xmlreader"
)

// Options configures Read. The zero value is the safe default. For each limit, zero means the default and a
// negative value means no limit.
type Options struct {
	// MaxParts limits the number of entries of the archive. The default is 10000.
	MaxParts int
	// MaxPartSize limits the size in bytes of the content of one part. The default is 256 MiB.
	MaxPartSize int64
	// MaxTotalSize limits the number of bytes of content read from all parts together. The default is 1 GiB.
	MaxTotalSize int64
	// MaxElements limits the number of XML elements read from the parts the document is built from (the main
	// part, notes, comments, headers and footers, styles, numbering), counted together. The memory the document
	// takes grows with this number, not with the size of the file. The default is 1 000 000.
	MaxElements int
}

// DefaultMaxElements is the default of Options.MaxElements.
const DefaultMaxElements = 1_000_000

// Error is an error of Read about the file, with a stable code. Errors about the ZIP archive are returned as the
// *zipreader.Error of gozipgo, unchanged; errors of the io.ReaderAt are returned as they are.
type Error struct {
	// Code is one of the Err* constants, a code of the package layer ("opc-…") or a code of the XML reader ("xml-…").
	Code string
	// Part is the name of the package part the error is about, when it is about one.
	Part string
	// Line and Column are the place in the XML of the part, from 1; zero when the error is not about a place.
	Line, Column int
	Message      string
}

func (e *Error) Error() string {
	s := "docx: " + e.Code
	if e.Part != "" {
		s += " " + e.Part
	}
	if e.Line > 0 {
		s += ":" + strconv.Itoa(e.Line) + ":" + strconv.Itoa(e.Column)
	}
	return s + ": " + e.Message
}

// Error codes of Read. The codes of the package layer are listed in docs/errors.md of the repository.
const (
	// ErrNoMainPart: the package has no office document relationship, or its target is not in the package.
	ErrNoMainPart = "docx-no-main-part"
	// ErrNotWordprocessing: the main part is not a WordprocessingML document (the file may be a spreadsheet or a
	// presentation).
	ErrNotWordprocessing = "docx-not-wordprocessing"
	// ErrMainPartInvalid: the root element of the main part is not w:document.
	ErrMainPartInvalid = "docx-main-part-invalid"
)

// Conformance is the conformance class of the file (ECMA-376 Part 1, clause 2).
type Conformance string

const (
	Transitional Conformance = "transitional"
	Strict       Conformance = "strict"
)

// Document is a document read from a DOCX file.
type Document struct {
	// Conformance says whether the main part is written in the Strict or the Transitional namespaces.
	Conformance Conformance
	// MacroEnabled: the file is a macro-enabled document or template (.docm, .dotm).
	MacroEnabled bool
	// Template: the file is a template (.dotx, .dotm).
	Template bool
	// Metadata holds the document properties.
	Metadata Metadata
	// Body is the content of the document, in document order.
	Body []Block
	// Footnotes, Endnotes and Comments are the notes and the reviewers' comments of the document, in the order of
	// the file, whether or not the text refers to them.
	Footnotes []*Note
	Endnotes  []*Note
	Comments  []*Comment
	// Sections are the sections of the document in document order, with their page headers and footers. A
	// document always has at least the last one when the file describes it.
	Sections []*Section
	// Resources are the image files the content points at, each once, in the order of first use.
	Resources []*Resource
}

const (
	relPrefix          = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
	relOfficeDocument  = relPrefix + "officeDocument"
	relExtendedProps   = relPrefix + "extended-properties"
	relHyperlink       = relPrefix + "hyperlink"
	relAltChunk        = relPrefix + "aFChunk"
	relCoreProps       = "http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties"
	typeVBA            = "application/vnd.ms-office.vbaproject"
	nsWordTransitional = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	nsWordStrict       = "http://purl.oclc.org/ooxml/wordprocessingml/main"
)

// mainTypes are the content types of a WordprocessingML main part: macro-enabled, template.
var mainTypes = map[string][2]bool{
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml": {false, false},
	"application/vnd.openxmlformats-officedocument.wordprocessingml.template.main+xml": {false, true},
	"application/vnd.ms-word.document.macroenabled.main+xml":                           {true, false},
	"application/vnd.ms-word.template.macroenabledtemplate.main+xml":                   {true, true},
}

// embeddedTypes are the relationship types of content that is embedded in the package and not carried over.
var embeddedTypes = map[string]bool{relPrefix + "oleObject": true, relPrefix + "package": true, relPrefix + "control": true}

// Read reads a DOCX file from r, which holds size bytes. It returns the document, the list of what was not
// carried over, in a fixed order, and an error when the file cannot be read as a WordprocessingML document.
func Read(r io.ReaderAt, size int64, opts Options) (*Document, []Loss, error) {
	pkg, err := opc.Open(r, size, opc.Options{MaxParts: opts.MaxParts, MaxPartSize: opts.MaxPartSize, MaxTotalSize: opts.MaxTotalSize})
	if err != nil {
		return nil, nil, convertError(err)
	}
	var losses []Loss
	for _, n := range pkg.Notices() {
		losses = append(losses, Loss{Code: n.Code, Part: n.Part, Detail: n.Detail})
	}

	rels, err := pkg.Relationships("")
	if err != nil {
		return nil, nil, convertError(err)
	}
	var mainName, coreName, appName string
	for _, rel := range rels {
		switch {
		case rel.External:
		case rel.Type == relOfficeDocument && mainName == "":
			mainName = rel.TargetPart
		case rel.Type == relCoreProps && coreName == "":
			coreName = rel.TargetPart
		case rel.Type == relExtendedProps && appName == "":
			appName = rel.TargetPart
		}
	}
	main, ok := pkg.Part(mainName)
	if mainName == "" || !ok {
		return nil, nil, &Error{Code: ErrNoMainPart, Part: mainName, Message: "the package has no main document part"}
	}
	kind, ok := mainTypes[main.ContentType]
	if !ok {
		return nil, nil, &Error{Code: ErrNotWordprocessing, Part: main.Name, Message: "the main part has content type " + strconv.Quote(main.ContentType)}
	}
	doc := &Document{MacroEnabled: kind[0], Template: kind[1]}
	if doc.Conformance, err = readConformance(pkg, main.Name); err != nil {
		return nil, nil, err
	}
	if err := readMetadata(pkg, coreName, appName, &doc.Metadata); err != nil {
		return nil, nil, err
	}

	// Co pakiet zawiera, a czego nie przenosimy: w kolejności części archiwum, dla każdej części w kolejności relacji.
	for _, part := range pkg.Parts() {
		if part.ContentType == typeVBA {
			losses = append(losses, Loss{Code: LossMacrosDropped, Part: part.Name})
		}
	}
	reported := map[string]bool{} // części zgłoszone w inny sposób: obiekt osadzony, treść dołączona
	sources := []string{""}
	for _, part := range pkg.Parts() {
		sources = append(sources, part.Name)
	}
	for _, source := range sources {
		if strings.HasSuffix(source, ".rels") {
			continue
		}
		rels, err := pkg.Relationships(source)
		if err != nil {
			return nil, nil, convertError(err)
		}
		for _, rel := range rels {
			if !rel.External && (embeddedTypes[rel.Type] || rel.Type == relAltChunk) {
				reported[opc.FoldName(rel.TargetPart)] = true
			}
			short := rel.Type[strings.LastIndexByte(rel.Type, '/')+1:]
			switch {
			case rel.External && rel.Type != relHyperlink:
				losses = append(losses, Loss{Code: LossExternalRelationship, Part: source, Detail: short + " " + rel.Target})
			case !rel.External && embeddedTypes[rel.Type]:
				losses = append(losses, Loss{Code: LossEmbeddedObjectDropped, Part: rel.TargetPart, Detail: short})
			}
		}
	}
	for _, part := range pkg.Parts() {
		if !knownPart(part.ContentType) && !reported[opc.FoldName(part.Name)] {
			losses = append(losses, Loss{Code: LossPartNotRead, Part: part.Name, Detail: part.ContentType})
		}
	}
	var budget *int // nil: bez limitu
	if opts.MaxElements >= 0 {
		n := opts.MaxElements
		if n == 0 {
			n = DefaultMaxElements
		}
		budget = &n
	}
	if err = readContent(pkg, main.Name, doc, &losses, budget); err != nil {
		return nil, nil, err
	}
	return doc, losses, nil
}

// convertError zamienia błąd warstwy pakietu na *Error; pozostałe (archiwum, źródło) zwraca bez zmiany.
func convertError(err error) error {
	if oe, ok := err.(*opc.Error); ok {
		return &Error{Code: oe.Code, Part: oe.Part, Line: oe.Line, Column: oe.Column, Message: oe.Message}
	}
	return err
}

// xmlError zamienia błąd czytnika XML na *Error z nazwą części.
func xmlError(part string, err error) error {
	if xe, ok := err.(*xmlreader.Error); ok {
		return &Error{Code: xe.Code, Part: part, Line: xe.Line, Column: xe.Column, Message: xe.Message}
	}
	return err
}

// readConformance czyta element główny części głównej: w:document w przestrzeni Transitional albo Strict.
func readConformance(pkg *opc.Package, name string) (Conformance, error) {
	rc, err := pkg.OpenPart(name)
	if err != nil {
		return "", convertError(err)
	}
	defer rc.Close()
	r := xmlreader.New(rc, xmlreader.Options{})
	for {
		t, err := r.Next()
		if err != nil {
			if err == io.EOF {
				return "", &Error{Code: ErrMainPartInvalid, Part: name, Message: "the main part has no root element"}
			}
			return "", xmlError(name, err)
		}
		if t.Kind != xmlreader.KindStartElement {
			continue
		}
		switch {
		case t.Name.Local == "document" && t.Name.Space == nsWordTransitional:
			return Transitional, nil
		case t.Name.Local == "document" && t.Name.Space == nsWordStrict:
			return Strict, nil
		}
		return "", &Error{Code: ErrMainPartInvalid, Part: name, Line: t.Line, Column: t.Column,
			Message: "the root element is " + t.Name.Local + " in namespace " + strconv.Quote(t.Name.Space) + ", not a WordprocessingML document"}
	}
}
