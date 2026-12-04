package mdwriter

import (
	"bytes"
	"sort"
	"strings"

	"github.com/polestorm/godocxgo/docx"
)

// Options configures Write. The zero value is the default.
type Options struct {
	// DropHeadingNumbers leaves out the automatic number of a numbered heading ("1.2 Scope" becomes "Scope") and
	// reports each as LossHeadingNumberDropped. By default the number is written as text in front of the
	// heading, so that references in the text ("see 4.2") stay true.
	DropHeadingNumbers bool
	// SimplifyListLabels writes a list item whose label Markdown cannot show ("b)", "IV.", "2.1") as an item of an
	// ordered list with its number alone and reports LossListFormatSimplified. By default such a paragraph keeps
	// its label as text and is not a list item, so that references in the text ("see 5.2 b") stay true.
	SimplifyListLabels bool
	// OmitComplexTables leaves out a table that has merged cells, a table in a cell or a cell with more than one
	// line of text, and reports it as LossTableOmitted, for a caller that takes such tables from the model. By
	// default the table is written in the grid of a Markdown table and what the grid cannot hold is reported.
	OmitComplexTables bool
	// ImageURL gives the address written for a picture stored in the file. Nil means the name of its package
	// part without the leading "/word/" ("media/image1.png"), so that a caller who saves each of
	// Document.Resources under that name next to the Markdown file gets working pictures. A function that returns
	// an empty string leaves the picture out. The address is checked against Schemes like that of a link.
	ImageURL func(*docx.Image) string
	// Schemes lists the schemes a link may have, in lower case and without the colon. Nil means http, https,
	// mailto and tel. A link with another scheme is written as its text alone and reported; an address without
	// a scheme (a relative one) is always written.
	Schemes []string
}

// Loss codes reported by Write. The catalogue is docs/losses.md in the repository.
const (
	// LossFormattingDropped: formatting that Markdown does not have was left out; the text is written. Detail
	// lists what: "color", "highlight", "italic", "shading", "small-caps", "subscript", "superscript",
	// "underline". Reported once per paragraph.
	LossFormattingDropped = "formatting-dropped"
	// LossHeadingNumberDropped: the automatic number of a heading was left out (Options.DropHeadingNumbers);
	// Detail is the number.
	LossHeadingNumberDropped = "heading-number-dropped"
	// LossHeadingLevelLimited: a heading of level 7 to 9 was written at level 6; Detail is the level.
	LossHeadingLevelLimited = "heading-level-limited"
	// LossFieldResultUsed: a field was written as the result stored in the file, which is not recomputed;
	// Detail is the kind of field ("TOC", "REF", "PAGE").
	LossFieldResultUsed = "field-result-used"
	// LossTabReplaced: tab characters were written as spaces. Reported once per paragraph.
	LossTabReplaced = "tab-replaced"
	// LossBreakDropped: a page or column break was left out, or a line break in a heading was written as a
	// space; Detail is the kind of break. Reported once per paragraph and kind.
	LossBreakDropped = "break-dropped"
	// LossHiddenTextDropped: text marked as hidden was left out. Reported once per paragraph.
	LossHiddenTextDropped = "hidden-text-dropped"
	// LossSymbolFont: a character of a symbol font has no known Unicode equivalent. A symbol (docx.Symbol without
	// Unicode) was written as U+FFFD; Detail is the font and the character code. A private use character in text
	// was written as it is; Detail is the character code, reported once per paragraph and character.
	LossSymbolFont = "symbol-font"
	// LossLinkSchemeBlocked: a link with a scheme outside Options.Schemes was written as its text alone; Detail
	// is the address.
	LossLinkSchemeBlocked = "link-scheme-blocked"
	// LossLinkTooLong: a link with an address longer than 8192 bytes was written as its text alone; Detail is
	// the length of the address.
	LossLinkTooLong = "link-too-long"
	// LossLinkAnchorDropped: a link to a place in the document was written as its text alone, because Markdown
	// has no anchors; Detail is the name of the bookmark.
	LossLinkAnchorDropped = "link-anchor-dropped"
	// LossListFormatSimplified: a list item whose label Markdown cannot show (letters, Roman numerals, a number
	// of several levels such as "2.1", text around the number) was written as an item of an ordered list with
	// its number alone (Options.SimplifyListLabels). Reported once per list and level; Detail is the label of
	// the first such item.
	LossListFormatSimplified = "list-format-simplified"
	// LossListNestingInferred: a list was written as nested in the item before it because it is indented
	// further, although the file gives both the same level. Reported once per nested list; Detail is the two
	// indentations in twentieths of a point.
	LossListNestingInferred = "list-nesting-inferred"
	// LossListContinuationInferred: a paragraph without a number was written as part of the list item before it
	// because it is indented like the text of the item and the list goes on after it; the file does not say that
	// it belongs to the item. Detail is the indentation of the paragraph and of the text of the item.
	LossListContinuationInferred = "list-continuation-inferred"
	// LossMathSimplified: a part of an equation has no counterpart in the LaTeX notation and was written in the
	// nearest form. Detail names the part.
	LossMathSimplified = "math-simplified"
	// LossTableMergedCells: a table with merged cells was written in the grid of a Markdown table: the content
	// of a merged cell is in its first cell and the other cells it covers are empty. Reported once per table.
	LossTableMergedCells = "table-merged-cells"
	// LossTableBlockContent: a table cell holds what a cell of a Markdown table cannot (several paragraphs,
	// a list, a heading, a line break); it was written in one line with spaces in between. Reported once per
	// table; Detail lists what: "heading", "line break", "list", "paragraphs".
	LossTableBlockContent = "table-block-content"
	// LossTableNested: a table inside a table cell was written as the text of its cells in that cell. Reported
	// once per outer table.
	LossTableNested = "table-nested"
	// LossTableOmitted: a table that a Markdown table cannot hold without the simplifications above was left
	// out (Options.OmitComplexTables); it is in the model. Detail lists the reasons: "block content", "merged
	// cells", "nested table". A table wider than 256 columns is always left out, with the detail "more than 256
	// columns".
	LossTableOmitted = "table-omitted"
	// LossImagePositionDropped: a picture positioned on the page was written at the place of its anchor in the
	// text.
	LossImagePositionDropped = "image-position-dropped"
	// LossImageFormatUnsupported: the picture is in a format browsers do not show (EMF, WMF); it is written
	// with its address all the same. Detail is the media type.
	LossImageFormatUnsupported = "image-format-unsupported"
	// LossImageOmitted: a picture was left out: it is only linked from the file ("linked", never fetched and
	// never written as an address a reader would fetch), has no data ("no data") or Options.ImageURL gave no
	// address for it ("no address"). Its alternative text is written in its place.
	LossImageOmitted = "image-omitted"
	// LossTextBoxFlattened: the content of a text box was written as ordinary blocks after the paragraph the
	// box is anchored in.
	LossTextBoxFlattened = "text-box-flattened"
	// LossContentControlFlattened: a content control or a form field was written as its content; what kind of
	// control it is stays in the model. Reported once per control; Detail is the kind ("text", "checkbox",
	// "form checkbox").
	LossContentControlFlattened = "content-control-flattened"
	// LossTrackedChangeResolved: the paragraph had tracked changes; it was written as it reads when all changes
	// are accepted. Reported once per paragraph and once per table with a deleted row.
	LossTrackedChangeResolved = "tracked-change-resolved"
	// LossCommentDropped: a reviewer's comment was left out; it is in the model. Reported once per comment.
	LossCommentDropped = "comment-dropped"
	// LossRubyTextDropped: the pronunciation guide written above a text was left out; the text is written.
	// Reported once per paragraph.
	LossRubyTextDropped = "ruby-text-dropped"
	// LossHeaderFooterOmitted: the document has page headers or footers; they are not written (they are in the
	// model). Reported once per document, without a place.
	LossHeaderFooterOmitted = "header-footer-omitted"
)

// lossCodes lists every code the package reports; a test compares it with the catalogue.
var lossCodes = []string{
	LossFormattingDropped, LossHeadingNumberDropped, LossHeadingLevelLimited, LossFieldResultUsed, LossTabReplaced,
	LossBreakDropped, LossHiddenTextDropped, LossSymbolFont, LossLinkSchemeBlocked, LossLinkTooLong, LossLinkAnchorDropped,
	LossListFormatSimplified, LossListNestingInferred, LossListContinuationInferred, LossMathSimplified, LossTableMergedCells, LossTableBlockContent, LossTableNested,
	LossTableOmitted, LossImagePositionDropped, LossImageFormatUnsupported, LossImageOmitted, LossTextBoxFlattened,
	LossContentControlFlattened, LossTrackedChangeResolved, LossCommentDropped, LossRubyTextDropped,
	LossHeaderFooterOmitted,
}

var defaultSchemes = []string{"http", "https", "mailto", "tel"}

// Write returns the document body as Markdown and the losses of the conversion, in document order. A loss names
// the part and the line and column of the paragraph or table it is about; its Path is empty. The losses of
// reading the file are those returned by docx.Read; Write does not repeat them.
func Write(doc *docx.Document, opts Options) ([]byte, []docx.Loss) {
	w := &writer{shared: &shared{opts: opts, schemes: map[string]bool{}, simplified: map[[2]int]bool{},
		labels: map[*docx.Note]string{}, controls: map[*docx.ContentControl]bool{}}}
	schemes := opts.Schemes
	if schemes == nil {
		schemes = defaultSchemes
	}
	for _, s := range schemes {
		w.schemes[strings.ToLower(s)] = true
	}
	if doc != nil {
		w.headersAndFooters(doc)
		w.blocks(doc.Body)
		for _, def := range w.notes {
			w.block(def)
		}
	}
	if w.out.Len() > 0 {
		w.out.WriteByte('\n')
	}
	return w.out.Bytes(), w.losses
}

// shared to stan jednego zapisu wspólny dla treści dokumentu i treści zapisywanych osobno (przypis, pole tekstowe
// w komórce).
type shared struct {
	opts       Options
	schemes    map[string]bool
	losses     []docx.Loss
	simplified map[[2]int]bool               // numeracja i poziom, dla których zgłoszono już uproszczenie etykiety
	labels     map[*docx.Note]string         // etykiety przypisów, do których treść już odsyła; pusta dla przypisu bez treści
	notes      []string                      // definicje przypisów w kolejności pierwszego odesłania
	controls   map[*docx.ContentControl]bool // kontrolki już zgłoszone
}

type writer struct {
	*shared
	out bytes.Buffer
	at  docx.Position // miejsce bieżącego bloku, dla strat

	lists      []listLevel     // otwarte listy, od zewnętrznej; pusty poza listą
	afterLabel bool            // ostatnio zapisano akapit z etykietą w tekście
	boxes      []*docx.TextBox // pola tekstowe akapitu, który jest właśnie zapisywany
	inNote     bool            // zapisywana jest treść przypisu
}

func (w *writer) loss(code, detail string) {
	w.losses = append(w.losses, docx.Loss{Code: code, Part: w.at.Part, Line: w.at.Line, Column: w.at.Column, Detail: detail})
}

// block dopisuje gotowy blok; bloki dzieli jeden pusty wiersz.
func (w *writer) block(text string) {
	if text == "" {
		return
	}
	if w.out.Len() > 0 {
		w.out.WriteString("\n\n")
	}
	w.out.WriteString(text)
	w.lists, w.afterLabel = nil, false
}

func (w *writer) blocks(blocks []docx.Block) {
	var carry []docx.Inline // treść akapitu, który łączy się z następnym: usunięty znak końca albo inicjał
	var carried *docx.Revision
	joining := false
	for i, b := range blocks {
		switch b := b.(type) {
		case *docx.Paragraph:
			m := b.Mark
			if joining {
				joined := *b
				joined.Inlines = append(carry[:len(carry):len(carry)], b.Inlines...)
				if carried != nil {
					joined.Mark = carried // zmiana jest zgłaszana przy akapicie, który powstał z połączenia
				}
				b, carry, carried, joining = &joined, nil, nil, false
			}
			if b.DropCap && i+1 < len(blocks) {
				if _, ok := blocks[i+1].(*docx.Paragraph); ok {
					// Inicjał to początek następnego akapitu (MD-019); zmiana jego znaku końca idzie dalej.
					carry, joining = b.Inlines, true
					if m != nil {
						carried = m
					}
					continue
				}
			}
			if m != nil && (m.Kind == docx.Deleted || m.Kind == docx.MovedFrom) && i+1 < len(blocks) {
				if _, ok := blocks[i+1].(*docx.Paragraph); ok {
					// Po przyjęciu zmian akapit łączy się z następnym i przyjmuje jego właściwości (MD-018).
					carry, carried, joining = b.Inlines, m, true
					continue
				}
			}
			w.paragraph(b, w.continuation(blocks, i))
		case *docx.Table:
			w.table(b)
		case *docx.ControlBlock:
			w.control(&b.ContentControl)
			w.blocks(b.Blocks)
		}
	}
}

// paraState zbiera to, co zgłaszamy raz na akapit.
type paraState struct {
	heading    bool
	cell       map[string]bool // akapit w komórce tabeli: zbiór tego, czego siatka nie oddała
	formatting map[string]bool
	once       map[string]bool // kod i szczegół już zgłoszone
	colors     map[string]bool
	shadings   map[string]bool
}

// paragraph zapisuje akapit; within to głębokość pozycji listy, której jest dalszym ciągiem, albo -1.
func (w *writer) paragraph(p *docx.Paragraph, within int) {
	line, kind := w.line(p, nil)
	boxes := w.boxes
	w.boxes = nil
	defer func() {
		// Pole tekstowe to akapity w miejscu kotwicy: zaraz po akapicie, w którym jest zakotwiczone (MD-017).
		for _, box := range boxes {
			w.blocks(box.Blocks)
		}
	}()
	if line == "" {
		return
	}
	if kind != noItem {
		w.item(p, kind, line)
		return
	}
	if within >= 0 && within < len(w.lists) {
		w.continued(p, within, line)
		return
	}
	if m := displayMath(p); m != nil && p.HeadingLevel == 0 {
		// Wzór wystawiony, który jest całym akapitem: blok kodu math, każdy wiersz wzoru w osobnym wierszu (MD-021).
		if tex, _ := m.LaTeX(); line == "$$"+tex+"$$" {
			w.block("```math\n" + strings.ReplaceAll(tex, ` \\ `, " \\\\\n") + "\n```")
			return
		}
	}
	if p.HeadingLevel > 0 {
		level := p.HeadingLevel
		if level > 6 {
			w.loss(LossHeadingLevelLimited, string(rune('0'+level)))
			level = 6
		}
		line = strings.Repeat("#", level) + " " + line
	}
	w.block(line)
}

// displayMath zwraca wzór wystawiony, gdy jest jedyną treścią akapitu.
func displayMath(p *docx.Paragraph) *docx.Math {
	var found *docx.Math
	for _, in := range p.Inlines {
		switch in := in.(type) {
		case *docx.Math:
			if found != nil || !in.Display || in.Nodes == nil {
				return nil
			}
			found = in
		case *docx.Bookmark:
		default:
			return nil
		}
	}
	return found
}

// line zapisuje treść akapitu jako jeden blok tekstu i zgłasza jego straty. kind mówi, czym akapit jest wśród list
// (MD-012); etykieta zapisywana jako tekst jest już w wierszu. Z cell akapit jest częścią komórki tabeli (MD-014):
// każda etykieta jest tekstem (punktor jako „•”), nagłówek jest zwykłym tekstem, podział wiersza odstępem,
// a cell zbiera to, czego siatka tabeli nie oddała.
func (w *writer) line(p *docx.Paragraph, cell map[string]bool) (line string, kind int) {
	w.at = p.Source
	st := &paraState{heading: p.HeadingLevel > 0 && cell == nil, cell: cell, formatting: map[string]bool{}, once: map[string]bool{},
		colors: map[string]bool{}, shadings: map[string]bool{}}
	if p.Mark != nil {
		w.once(st, LossTrackedChangeResolved, "")
	}
	var items []item
	if !st.heading && cell == nil {
		kind = itemKind(p.Numbering, w.opts.SimplifyListLabels)
	}
	if n := p.Numbering; n != nil && n.Label != "" && (st.heading && n.Format != "bullet" || kind == labelled || cell != nil) {
		// Etykieta jako tekst: numer nagłówka (MD-002), etykieta, której lista Markdown nie pokaże (MD-012),
		// i każda etykieta w komórce tabeli.
		label := n.Label
		if n.Format == "bullet" {
			label = "•"
		}
		if st.heading && w.opts.DropHeadingNumbers {
			w.loss(LossHeadingNumberDropped, n.Label)
		} else {
			for _, r := range label {
				if r < ' ' || r == 0x7f { // w:lvlText może mieć znak sterujący (DEL); jak w tekście akapitu: odstęp
					r = ' '
				}
				items = append(items, item{kind: char, r: r})
			}
			items = append(items, item{kind: char, r: ' '})
		}
	}
	items = w.flatten(items, p.Inlines, st, context{})
	line = w.render(items, st, !st.heading && cell == nil)
	if len(st.colors) > 1 {
		st.formatting["color"] = true
	}
	if len(st.shadings) > 1 {
		st.formatting["shading"] = true
	}
	if len(st.formatting) > 0 {
		var names []string
		for name := range st.formatting {
			names = append(names, name)
		}
		sort.Strings(names)
		w.loss(LossFormattingDropped, strings.Join(names, ", "))
	}
	if cell != nil && line != "" {
		if p.HeadingLevel > 0 {
			cell["heading"] = true
		} else if p.Numbering != nil && p.Numbering.Label != "" {
			cell["list"] = true
		}
	}
	return line, kind
}

// once zgłasza stratę raz na akapit i szczegół.
func (w *writer) once(st *paraState, code, detail string) {
	if key := code + " " + detail; !st.once[key] {
		st.once[key] = true
		w.loss(code, detail)
	}
}
