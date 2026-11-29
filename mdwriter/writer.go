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
	// LossSymbolFont: a character of a symbol font has no Unicode equivalent and was written as U+FFFD; Detail
	// is the font and the character code.
	LossSymbolFont = "symbol-font"
	// LossLinkSchemeBlocked: a link with a scheme outside Options.Schemes was written as its text alone; Detail
	// is the address.
	LossLinkSchemeBlocked = "link-scheme-blocked"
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
	// LossNotWritten: a part of the model that Write does not write yet; Detail is its kind. The code is
	// temporary and goes away when the writer is complete.
	LossNotWritten = "not-written"
)

// lossCodes lists every code the package reports; a test compares it with the catalogue.
var lossCodes = []string{
	LossFormattingDropped, LossHeadingNumberDropped, LossHeadingLevelLimited, LossFieldResultUsed, LossTabReplaced,
	LossBreakDropped, LossHiddenTextDropped, LossSymbolFont, LossLinkSchemeBlocked, LossLinkAnchorDropped,
	LossListFormatSimplified, LossListNestingInferred,
	LossNotWritten,
}

var defaultSchemes = []string{"http", "https", "mailto", "tel"}

// Write returns the document body as Markdown and the losses of the conversion, in document order. A loss names
// the part and the line and column of the paragraph or table it is about; its Path is empty. The losses of
// reading the file are those returned by docx.Read; Write does not repeat them.
func Write(doc *docx.Document, opts Options) ([]byte, []docx.Loss) {
	w := &writer{opts: opts, schemes: map[string]bool{}}
	schemes := opts.Schemes
	if schemes == nil {
		schemes = defaultSchemes
	}
	for _, s := range schemes {
		w.schemes[strings.ToLower(s)] = true
	}
	if doc != nil {
		w.blocks(doc.Body)
	}
	if w.out.Len() > 0 {
		w.out.WriteByte('\n')
	}
	return w.out.Bytes(), w.losses
}

type writer struct {
	opts    Options
	schemes map[string]bool
	out     bytes.Buffer
	losses  []docx.Loss
	at      docx.Position // miejsce bieżącego bloku, dla strat

	lists      []listLevel     // otwarte listy, od zewnętrznej; pusty poza listą
	afterLabel bool            // ostatnio zapisano akapit z etykietą w tekście
	simplified map[[2]int]bool // numeracja i poziom, dla których zgłoszono już uproszczenie etykiety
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
	for _, b := range blocks {
		switch b := b.(type) {
		case *docx.Paragraph:
			w.paragraph(b)
		case *docx.Table:
			// Do części 6c: treść komórek jako kolejne bloki, tabela zgłoszona.
			w.at = b.Source
			w.loss(LossNotWritten, "table")
			for _, r := range b.Rows {
				for _, c := range r.Cells {
					w.lists = nil
					w.blocks(c.Blocks)
				}
			}
			w.lists = nil
		case *docx.ControlBlock:
			w.blocks(b.Blocks)
		}
	}
}

// paraState zbiera to, co zgłaszamy raz na akapit.
type paraState struct {
	heading    bool
	formatting map[string]bool
	once       map[string]bool // kod i szczegół już zgłoszone
	colors     map[string]bool
	shadings   map[string]bool
}

func (w *writer) paragraph(p *docx.Paragraph) {
	w.at = p.Source
	st := &paraState{heading: p.HeadingLevel > 0, formatting: map[string]bool{}, once: map[string]bool{},
		colors: map[string]bool{}, shadings: map[string]bool{}}
	var items []item
	kind := noItem
	if !st.heading {
		kind = itemKind(p.Numbering, w.opts.SimplifyListLabels)
	}
	if n := p.Numbering; n != nil && n.Label != "" && (st.heading && n.Format != "bullet" || kind == labelled) {
		// Etykieta jako tekst: numer nagłówka (MD-002) i etykieta, której lista Markdown nie pokaże (MD-012).
		if st.heading && w.opts.DropHeadingNumbers {
			w.loss(LossHeadingNumberDropped, n.Label)
		} else {
			for _, r := range n.Label {
				items = append(items, item{kind: char, r: r})
			}
			items = append(items, item{kind: char, r: ' '})
		}
	}
	items = w.flatten(items, p.Inlines, st, context{})
	line := w.render(items, st, !st.heading)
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
	if line == "" {
		return
	}
	if kind != noItem {
		w.item(p.Numbering, kind, line)
		return
	}
	if st.heading {
		level := p.HeadingLevel
		if level > 6 {
			w.loss(LossHeadingLevelLimited, string(rune('0'+level)))
			level = 6
		}
		line = strings.Repeat("#", level) + " " + line
	}
	w.block(line)
}

// once zgłasza stratę raz na akapit i szczegół.
func (w *writer) once(st *paraState, code, detail string) {
	if key := code + " " + detail; !st.once[key] {
		st.once[key] = true
		w.loss(code, detail)
	}
}
