package docx

import (
	"strings"

	"github.com/polestorm/godocxgo/internal/opc"
)

// Position is a place in the file: the package part and the line and column in its XML, from 1.
type Position struct {
	Part         string
	Line, Column int
}

// Block is a block of the document body, of a table cell or of a text box: *Paragraph, *Table or *ControlBlock.
type Block interface {
	block()
}

// Paragraph is a paragraph or a heading.
type Paragraph struct {
	// Style is the identifier of the paragraph style and StyleName its name; the identifier depends on the
	// language of the program that wrote the file ("Nagwek1"), the name does not ("heading 1"). Both are empty
	// when the paragraph has the default style and the file does not define one.
	Style     string
	StyleName string
	// HeadingLevel is 1 to 9 for a heading and 0 for other paragraphs. It comes from the outline level of the
	// paragraph or its style, or from a style named "heading 1" to "heading 9".
	HeadingLevel int
	// Alignment is "left", "center", "right", "both" or another value of the justification property; empty when
	// neither the paragraph nor its style sets one.
	Alignment string
	// PageBreakBefore: the paragraph starts a new page.
	PageBreakBefore bool
	// DropCap: the paragraph holds the initial letter of the next paragraph, set large in a frame beside its
	// first lines. The two paragraphs read as one.
	DropCap bool
	// Indent is the distance of the text of the paragraph from the start margin in twentieths of a point, without
	// the indentation of its first line, as the paragraph, its list level and its style set it. It can be
	// negative. Together with Numbering.Indent it tells a paragraph that continues a list item from one that
	// follows the list.
	Indent int
	// Numbering is set when the paragraph is an item of a numbered or bulleted list or a numbered heading; nil
	// otherwise.
	Numbering *Numbering
	// Mark is set when the end of the paragraph is a tracked change: an inserted mark means the paragraph was
	// split off here, a deleted mark that it is to be joined with the next one. Nil otherwise.
	Mark *Revision
	// EndsSection is set on the last paragraph of a section that is not the last one of the document: the
	// section ends, and the next one begins, after this paragraph. Nil otherwise.
	EndsSection *Section
	// Inlines is the content of the paragraph. Neighbouring pieces of text with the same formatting are one Text,
	// however the file splits them into runs.
	Inlines []Inline
	// Source is the place of the paragraph in the file.
	Source Position
}

func (*Paragraph) block() {}

// Table is a table. Its shape is a grid of Columns columns; a cell covers one or more grid columns and, when cells
// are merged vertically, more than one row.
type Table struct {
	// Style is the identifier of the table style and StyleName its name; empty when the table names none.
	Style     string
	StyleName string
	// Title and Description are the alternative text of the table, empty when the file gives none.
	Title       string
	Description string
	// Columns is the number of grid columns: the larger of the declared grid and the widest row.
	Columns int
	Rows    []*Row
	// Source is the place of the table in the file.
	Source Position
}

func (*Table) block() {}

// Row is a row of a table.
type Row struct {
	// Header: the row is marked as a header row that is repeated at the top of every page the table spans.
	Header bool
	// Revision is set when the whole row is a tracked insertion or deletion.
	Revision *Revision
	// Controls are the content controls that enclose the row, from the outermost; rows of one control share the
	// same pointer. A repeating section is a control around rows.
	Controls []*ContentControl
	// GridBefore is the number of grid columns the row leaves empty before its first cell.
	GridBefore int
	Cells      []*Cell
}

// Cell is a cell of a table.
type Cell struct {
	// Column is the grid column the cell starts in, from 0, and ColSpan the number of grid columns it covers.
	Column  int
	ColSpan int
	// RowSpan is the number of rows the cell covers: more than 1 for the first cell of a vertical merge.
	RowSpan int
	// MergedAbove: the cell is covered by the cell above it, which counts it in its RowSpan. The file still has
	// the cell, usually with one empty paragraph, and Blocks holds whatever it contains.
	MergedAbove bool
	// Revision is set when the cell is a tracked insertion or deletion.
	Revision *Revision
	// Controls are the content controls that enclose the cell itself (not its content), from the outermost.
	Controls []*ContentControl
	Blocks   []Block
}

// Paragraphs returns every paragraph of the blocks in document order, including the paragraphs in table cells,
// in content controls and in text boxes; the paragraphs of a text box follow the paragraph it is anchored in.
func Paragraphs(blocks []Block) []*Paragraph {
	var out []*Paragraph
	var walk func(blocks []Block)
	var boxes func(inlines []Inline)
	boxes = func(inlines []Inline) {
		for _, in := range inlines {
			switch in := in.(type) {
			case *TextBox:
				walk(in.Blocks)
			case *Link:
				boxes(in.Inlines)
			case *Field:
				boxes(in.Result)
			case *Change:
				boxes(in.Inlines)
			case *ControlInline:
				boxes(in.Inlines)
			case *Ruby:
				boxes(in.Base)
			}
		}
	}
	walk = func(blocks []Block) {
		for _, b := range blocks {
			switch b := b.(type) {
			case *Paragraph:
				out = append(out, b)
				boxes(b.Inlines)
			case *Table:
				for _, r := range b.Rows {
					for _, c := range r.Cells {
						walk(c.Blocks)
					}
				}
			case *ControlBlock:
				walk(b.Blocks)
			}
		}
	}
	walk(blocks)
	return out
}

// Numbering is the automatic number or bullet of a paragraph. The file stores the definition of the list, not the
// numbers: they are counted while the document is read, in document order.
type Numbering struct {
	// List is the identifier of the numbering the paragraph points at (w:numId). Paragraphs of one list share it;
	// a list that starts again usually has a new one.
	List int
	// Level is the depth of the item, from 0 to 8.
	Level int
	// Format is the number format of the level as the file names it: "decimal", "lowerLetter", "upperRoman",
	// "bullet", "none" and others.
	Format string
	// Number is the value of the counter of the level for this paragraph. Bullets are counted too.
	Number int
	// Label is the text the program shows before the paragraph, built from the pattern of the level: "3.", "2.1",
	// "b)". For a bullet it is the bullet character as written in the file, often a private use character of a
	// symbol font. A format the reader does not produce is written with decimal numbers and reported.
	Label string
	// Indent is the distance of the label from the start margin in twentieths of a point, as the paragraph, the
	// list level and the style set it (the indentation of the text plus that of its first line). It can be
	// negative. It tells a list drawn under another from a new list when their levels are the same.
	Indent int
}

// Text returns the visible text of the paragraph without its automatic number, independent of formatting and of
// how the file splits it into runs: a tab is "\t", a line break "\n", hidden text is left out, a field gives its
// result, a link its text, ruby its base text, and a symbol from a symbol font its Unicode character, or U+FFFD when it has none. Tracked changes are read as accepted: inserted
// text is included and deleted text left out. An equation gives U+FFFC, the object replacement character:
// the text shows that something stood there without passing off the characters of the equation as prose.
// Images and the content of text boxes are not part of the text.
func (p *Paragraph) Text() string {
	var b strings.Builder
	writeText(&b, p.Inlines)
	return b.String()
}

func writeText(b *strings.Builder, inlines []Inline) {
	for _, in := range inlines {
		switch in := in.(type) {
		case *Text:
			if !in.Format.Hidden {
				b.WriteString(in.Text)
			}
		case *Tab:
			b.WriteByte('\t')
		case *Break:
			if in.Kind == LineBreak {
				b.WriteByte('\n')
			}
		case *Symbol:
			if in.Unicode != 0 {
				b.WriteRune(in.Unicode)
			} else {
				b.WriteRune('�')
			}
		case *Link:
			writeText(b, in.Inlines)
		case *Field:
			writeText(b, in.Result)
		case *Change:
			if in.Kind == Inserted || in.Kind == MovedTo {
				writeText(b, in.Inlines)
			}
		case *ControlInline:
			writeText(b, in.Inlines)
		case *Math:
			b.WriteRune('\uFFFC')
		case *Ruby:
			writeText(b, in.Base)
		}
	}
}

// Inline is a piece of the content of a paragraph: *Text, *Tab, *Break, *Symbol, *Link, *Field, *Bookmark,
// *Change, *ControlInline, *NoteRef, *CommentMark, *Image, *TextBox, *Math or *Ruby.
type Inline interface {
	inline()
}

// Format is the formatting of text that the model keeps, after the styles of the document have been applied.
// Fonts, sizes and spacing are not kept.
type Format struct {
	Bold, Italic, Underline, Strike bool
	Superscript, Subscript          bool
	SmallCaps, AllCaps              bool
	// Hidden: the text is marked as hidden and is not shown.
	Hidden bool
	// Highlight is the name of the highlight colour ("yellow"), empty for none.
	Highlight string
	// Color is the colour of the text and Shading the colour of the background set as character shading, both as
	// six hexadecimal digits in upper case ("FF0000"); empty for the automatic colour. A colour taken from the
	// theme is given by the value the file stores next to the theme reference.
	Color, Shading string
	// Style is the identifier of the character style of the run, empty for none.
	Style string
}

// Text is text with one formatting.
type Text struct {
	Text   string
	Format Format
}

// Tab is a tab character.
type Tab struct{}

// BreakKind tells the kinds of Break apart.
type BreakKind string

const (
	LineBreak   BreakKind = "line"
	PageBreak   BreakKind = "page"
	ColumnBreak BreakKind = "column"
)

// Break is a line, page or column break inside a paragraph.
type Break struct {
	Kind BreakKind
}

// Symbol is a character from a symbol font (w:sym), as the file gives it: the name of the font and the character
// code, usually in the private use area (U+F000 to U+F0FF).
type Symbol struct {
	Font string
	Char rune
	// Unicode is the Unicode character that the font shows for Char. For the symbol fonts Symbol, Wingdings,
	// Wingdings 2, Wingdings 3 and Webdings it comes from the font's own encoding; for another font Char is itself
	// the Unicode character (Word writes a check box as U+2610 in MS Gothic this way). Zero when there is no
	// equivalent, or when Char is a control character or in a private use area of another font.
	Unicode rune
	Format  Format
}

// Link is a hyperlink.
type Link struct {
	// URL is the target outside the document, as written in the file; empty for a link inside the document. It is
	// not checked: the caller decides which schemes to follow.
	URL string
	// Anchor is the name of a bookmark in the document, when the link points at one.
	Anchor  string
	Tooltip string
	Inlines []Inline
}

// Field is a field: an instruction that the program evaluates (a page number, a cross-reference, a table of
// contents) and the result it stored in the file. The result is not recomputed.
type Field struct {
	// Instruction is the field code, for example `PAGEREF _Toc1 \h`, with white space trimmed.
	Instruction string
	Result      []Inline
	// Continued: the field began in an earlier paragraph. Continues: it goes on in the next one. A table of
	// contents is one field over many paragraphs.
	Continued, Continues bool
	// Form is set when the field is a form field of the older kind (FORMTEXT, FORMCHECKBOX, FORMDROPDOWN).
	Form *FormField
}

// FormFieldKind tells the kinds of FormField apart.
type FormFieldKind string

const (
	FormText     FormFieldKind = "text"
	FormCheckbox FormFieldKind = "checkbox"
	FormDropDown FormFieldKind = "drop-down"
)

// FormField describes a form field of the older kind, kept in a field: a text input, a checkbox or a drop-down
// list. The value of a text input is the result of the field.
type FormField struct {
	// Name is the name of the field, which is also a bookmark.
	Name string
	Kind FormFieldKind
	// Disabled: the field cannot be filled in.
	Disabled bool
	// Help and Status are the help text and the status bar text written by the author of the form.
	Help, Status string
	// TextType, Default, Format and MaxLength describe a text input: its type as the file names it ("regular",
	// "number", "date", "currentDate", "currentTime", "calculated"), the default text, the format pattern and
	// the length limit, 0 for none.
	TextType, Default, Format string
	MaxLength                 int
	// Checked is the state of a checkbox: the stored state, or the default when none is stored.
	Checked bool
	// Items are the entries of a drop-down list and Selected the index of the chosen one.
	Items    []string
	Selected int
}

// Ruby is text with a pronunciation guide set above it, as used in East Asian writing. Base is the text itself
// and Text the guide.
type Ruby struct {
	Base, Text []Inline
}

func (*Ruby) inline() {}

// Bookmark marks the start of a bookmark: a named place that links and cross-references point at.
type Bookmark struct {
	Name string
}

// Resource is a file stored in the document that the content points at: the data of an image. It is given out
// unchanged, in the format the file holds it (PNG, JPEG, EMF and others).
type Resource struct {
	// Part is the name of the package part, for example "/word/media/image1.png", and ContentType its media type
	// as the package declares it, empty when it declares none.
	Part        string
	ContentType string
	// Size is the size of the content in bytes.
	Size int64
	pkg  *opc.Package
}

// Image is a picture in the text.
type Image struct {
	// Resource is the image stored in the file; nil when the picture is only linked or its data is missing (a
	// missing image is reported as a loss).
	Resource *Resource
	// URL is the address of a linked picture as written in the file. It is never fetched.
	URL string
	// Name is the name the program gave the object ("Picture 1"); Title and Description are the alternative
	// text written by the author.
	Name, Title, Description string
	// Floating: the picture is anchored to the paragraph and positioned on the page, not placed in the line.
	Floating bool
	// Object: the picture is the preview of an embedded object (a spreadsheet, an equation of an older editor);
	// the object itself is not carried over.
	Object bool
}

// TextBox is a text box anchored in the paragraph: a shape with content of its own.
type TextBox struct {
	Name, Title, Description string
	// Floating: the box is positioned on the page, not placed in the line.
	Floating bool
	Blocks   []Block
}

// Math is an equation. Nodes holds its structure; Text holds its characters in the order of the file. When the
// equation contains an element the reader does not know, Nodes is nil and the equation is reported as a loss.
type Math struct {
	Text string
	// Display: the equation is set on a line of its own.
	Display bool
	Nodes   []MathNode
}

func (*Image) inline()   {}
func (*TextBox) inline() {}
func (*Math) inline()    {}

// Section is a part of the document with its own page layout, headers and footers. Document.Sections lists the
// sections in document order; the last one runs to the end of the document, each of the others ends at the
// paragraph whose EndsSection points at it.
type Section struct {
	// Break says where the section starts, as the file names it: "nextPage", "continuous", "evenPage", "oddPage",
	// "nextColumn"; empty means the default, a new page.
	Break string
	// TitlePage: the first page of the section uses the headers and footers of kind "first".
	TitlePage bool
	// Headers and Footers are those the section names itself. A section that names none of a kind uses that of
	// the previous section.
	Headers, Footers []*HeaderFooter
}

// HeaderFooter is a page header or footer.
type HeaderFooter struct {
	// Kind is "default", "first" (the first page) or "even" (even pages).
	Kind string
	// Part is the name of the package part that holds the content; sections that share a header name the same
	// part.
	Part   string
	Blocks []Block
}

// NoteKind tells footnotes and endnotes apart.
type NoteKind string

const (
	Footnote NoteKind = "footnote"
	Endnote  NoteKind = "endnote"
)

// Note is a footnote or an endnote. The notes of a document are in Document.Footnotes and Document.Endnotes in the
// order of the file; the text points at them with NoteRef.
type Note struct {
	Kind NoteKind
	// ID is the identifier the references use, as written in the file. It is not the number the reader sees.
	ID     string
	Blocks []Block
}

// NoteRef is the reference mark of a footnote or an endnote in the text.
type NoteRef struct {
	Kind NoteKind
	ID   string
	// Note is the note the reference points at; nil when the file does not have it (reported as a loss).
	Note *Note
	// Number is the position of the reference among the references of its kind in the document, from 1: the
	// number a program shows with the default numbering. It is 0 when CustomMark is set.
	Number int
	// CustomMark: the author replaced the automatic number with a mark of their own, which follows the reference
	// as ordinary text.
	CustomMark bool
}

// Comment is a comment of a reviewer. The comments of a document are in Document.Comments in the order of the
// file; the text marks the commented range and the place of the comment with CommentMark.
type Comment struct {
	ID                     string
	Author, Initials, Date string
	Blocks                 []Block
}

// CommentMarkKind tells the marks of a comment apart.
type CommentMarkKind string

const (
	CommentStart     CommentMarkKind = "start"     // the commented range begins
	CommentEnd       CommentMarkKind = "end"       // the commented range ends
	CommentReference CommentMarkKind = "reference" // the place where the program anchors the comment
)

// CommentMark marks a place in the text that belongs to a comment. A mark the file puts between paragraphs is
// moved to the start of the next paragraph.
type CommentMark struct {
	Kind    CommentMarkKind
	Comment *Comment
}

func (*NoteRef) inline()     {}
func (*CommentMark) inline() {}

// ControlKind tells the kinds of content control apart.
type ControlKind string

const (
	ControlRichText         ControlKind = "rich-text" // also a control that names no kind
	ControlText             ControlKind = "text"
	ControlDate             ControlKind = "date"
	ControlDropDown         ControlKind = "drop-down"
	ControlComboBox         ControlKind = "combo-box"
	ControlCheckbox         ControlKind = "checkbox"
	ControlPicture          ControlKind = "picture"
	ControlDocPart          ControlKind = "doc-part" // a building block: a table of contents, a cover page
	ControlGroup            ControlKind = "group"
	ControlEquation         ControlKind = "equation"
	ControlCitation         ControlKind = "citation"
	ControlBibliography     ControlKind = "bibliography"
	ControlRepeatingSection ControlKind = "repeating-section"
	ControlRepeatingItem    ControlKind = "repeating-item"
)

// ControlItem is a choice of a drop-down list or a combo box.
type ControlItem struct {
	Display, Value string
}

// ContentControl describes a content control (a structured document tag): a region of the document that a form
// or a template marks for filling in. Its content is in the element that holds the description: ControlBlock,
// ControlInline, or the rows and cells that list it in Controls.
type ContentControl struct {
	// Tag is the identifier given by the author of the template and Title the name shown to the user.
	Tag, Title string
	Kind       ControlKind
	// Placeholder: the content is the prompt text of an empty control, not a value.
	Placeholder bool
	// Checked is the state of a checkbox.
	Checked bool
	// Items are the choices of a drop-down list or a combo box.
	Items []ControlItem
	// Date is the value of a date control as the file stores it (ISO 8601) and DateFormat its display pattern.
	Date, DateFormat string
	// Gallery names the kind of building block of a doc-part control, for example "Table of Contents".
	Gallery string
	// Lock is the editing restriction as written: "sdtLocked", "contentLocked", "sdtContentLocked" or empty.
	Lock string
	// Binding is the XPath of the custom XML data the control is bound to, empty when it is not bound.
	Binding string
}

// ControlBlock is a content control around blocks.
type ControlBlock struct {
	ContentControl
	Blocks []Block
}

func (*ControlBlock) block() {}

// ControlInline is a content control inside a paragraph.
type ControlInline struct {
	ContentControl
	Inlines []Inline
}

func (*ControlInline) inline() {}

// RevisionKind tells the kinds of tracked change apart.
type RevisionKind string

const (
	Inserted  RevisionKind = "inserted"
	Deleted   RevisionKind = "deleted"
	MovedFrom RevisionKind = "moved-from" // the old place of moved content; gone when the change is accepted
	MovedTo   RevisionKind = "moved-to"   // the new place of moved content
)

// Revision describes a tracked change: what was done, by whom and when, as the file records it. Date is the
// timestamp as written (ISO 8601), empty when the file gives none.
type Revision struct {
	Kind   RevisionKind
	Author string
	Date   string
}

// Change is content inside a tracked change. The model keeps both versions of the document: content that was
// inserted or moved here, and content that was deleted or moved away and that disappears when the change is
// accepted.
type Change struct {
	Revision
	Inlines []Inline
}

func (*Change) inline()   {}
func (*Text) inline()     {}
func (*Tab) inline()      {}
func (*Break) inline()    {}
func (*Symbol) inline()   {}
func (*Link) inline()     {}
func (*Field) inline()    {}
func (*Bookmark) inline() {}
