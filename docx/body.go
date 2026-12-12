package docx

import (
	"io"
	"strconv"
	"strings"

	"github.com/polestorm/godocxgo/internal/opc"
	"github.com/polestorm/goxmlgo/xmlreader"
)

const (
	nsMC         = "http://schemas.openxmlformats.org/markup-compatibility/2006"
	nsXML        = "http://www.w3.org/XML/1998/namespace"
	nsRelAttr    = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	nsRelAttrStr = "http://purl.oclc.org/ooxml/officeDocument/relationships"
	relStyles    = relPrefix + "styles"
)

// Loss codes reported while the document body is read.
const (
	// LossUnsupportedElement: an element of the WordprocessingML inventory that is not carried over, or one found
	// where the reader does not expect it; its content is left out. Detail is the name of the element.
	LossUnsupportedElement = "unsupported-element"
	// LossUnknownElement: an element outside the inventory, such as a vendor extension or an element of a newer
	// version of the format, in a namespace the file does not mark as ignorable; its content is left out. Detail
	// is the name and the namespace.
	LossUnknownElement = "unknown-element"
	// LossAlternateContentFallback: of the alternatives the file offers for a piece of content, the fallback was
	// taken. Detail is what the preferred alternative requires.
	LossAlternateContentFallback = "alternate-content-fallback"
	// LossPropertyChangeDropped: a tracked change of formatting or layout (the properties before the change) is
	// not carried over; the current properties apply. Detail is the name of the element.
	LossPropertyChangeDropped = "property-change-dropped"
	// LossRelationshipMissing: an element refers to a relationship that the part does not have. Detail is the
	// relationship identifier.
	LossRelationshipMissing = "relationship-missing"
)

func isW(n xmlreader.Name) bool {
	return n.Space == nsWordTransitional || n.Space == nsWordStrict
}

// wattr zwraca atrybut z przestrzeni WordprocessingML.
func wattr(t xmlreader.Token, local string) (string, bool) {
	for _, a := range t.Attrs {
		if a.Name.Local == local && isW(a.Name) {
			return a.Value, true
		}
	}
	return "", false
}

func wval(t xmlreader.Token) string {
	v, _ := wattr(t, "val")
	return v
}

// colorValue czyta kolor (ST_HexColor): sześć cyfr szesnastkowych wielkimi literami, "auto" dla koloru
// automatycznego i dla wartości, która kolorem nie jest. Pusta wartość to brak ustawienia.
func colorValue(v string) string {
	if v == "" {
		return ""
	}
	if len(v) != 6 {
		return "auto"
	}
	for i := 0; i < len(v); i++ {
		if c := v[i]; !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return "auto"
		}
	}
	return strings.ToUpper(v)
}

// onOff czyta właściwość logiczną (ST_OnOff): brak wartości oznacza włączenie.
func onOff(t xmlreader.Token) tri {
	switch v, ok := wattr(t, "val"); {
	case !ok:
		return on
	case v == "0" || v == "false" || v == "off":
		return off
	}
	return on
}

// frame to jeden element ścieżki: nazwa z numerem wśród rodzeństwa o tej samej nazwie i liczniki jego dzieci.
type frame struct {
	name   string
	counts map[string]int
}

// container zbiera treść w wierszu: akapitu (na dnie stosu), odnośnika albo wyniku pola.
type container struct {
	inlines []Inline
	// text: sklejany tekst ostatniego elementu inlines, gdy doszedł do niego drugi i dalsze przebiegi; trafia do
	// modelu przez flush. Bez tego akapit z n krótkich przebiegów kopiowałby tekst n razy.
	text    []byte
	field   *fieldState
	link    *Link
	change  *Change
	control *ControlInline
}

// fieldState to pole złożone w trakcie czytania; może trwać przez wiele akapitów.
type fieldState struct {
	instr     strings.Builder
	result    bool       // po znaczniku separate: treść jest wynikiem pola
	open      *container // kontener wyniku w bieżącym akapicie
	continued bool       // część wyniku została już wydana we wcześniejszym akapicie
	// parent: pole stoi w instrukcji innego pola; jego wynik jest częścią tamtej instrukcji, a nie treścią
	parent *fieldState
	form   *FormField
}

// maxFieldNesting to największa liczba pól złożonych otwartych naraz; Word dopuszcza w instrukcji pola
// najwyżej dwadzieścia poziomów.
const maxFieldNesting = 64

// parser czyta jedną część XML.
type parser struct {
	r         *xmlreader.Reader
	part      string
	losses    *[]Loss
	silent    bool // część stylów: nic nie zgłaszamy, definicje spoza modelu są pomijane
	path      []frame
	ignorable []ignorableScope
	styles    *styleSheet
	numbering *numbering
	content   *content
	rels      map[string]opc.Relationship

	// budget: ile elementów wolno jeszcze przeczytać ze wszystkich części razem (Options.MaxElements); nil to bez limitu
	budget *int

	quiet bool // wewnątrz rysunku i wzoru: wybór gałęzi zastępczej dotyczy wyglądu i nie jest zgłaszany

	stack  []*container
	fields []*fieldState
	// fieldOverflow: liczba otwartych pól ponad maxFieldNesting; ich znaczniki są pomijane, treść zostaje
	fieldOverflow int
	pending       []Inline // zakładki spoza akapitu, do dołączenia do następnego
	paraStyle     string
}

type ignorableScope struct {
	depth  int
	spaces map[string]bool
}

func newParser(src io.Reader, part string, losses *[]Loss, budget *int) *parser {
	return &parser{r: xmlreader.New(src, xmlreader.Options{}), part: part, losses: losses, path: []frame{{}}, budget: budget}
}

func qname(n xmlreader.Name) string {
	if n.Prefix == "" {
		return n.Local
	}
	return n.Prefix + ":" + n.Local
}

func (p *parser) push(t xmlreader.Token) {
	parent := &p.path[len(p.path)-1]
	if parent.counts == nil {
		parent.counts = map[string]int{}
	}
	name := qname(t.Name)
	parent.counts[name]++
	p.path = append(p.path, frame{name: name + "[" + strconv.Itoa(parent.counts[name]) + "]"})
	for _, a := range t.Attrs {
		if a.Name.Space != nsMC || a.Name.Local != "Ignorable" {
			continue
		}
		scope := ignorableScope{depth: len(p.path), spaces: map[string]bool{}}
		for _, prefix := range strings.Fields(a.Value) {
			if uri, ok := p.r.LookupNamespace(prefix); ok {
				scope.spaces[uri] = true
			}
		}
		p.ignorable = append(p.ignorable, scope)
	}
}

func (p *parser) pop() {
	if n := len(p.ignorable); n > 0 && p.ignorable[n-1].depth == len(p.path) {
		p.ignorable = p.ignorable[:n-1]
	}
	p.path = p.path[:len(p.path)-1]
}

func (p *parser) isIgnorable(space string) bool {
	for _, s := range p.ignorable {
		if s.spaces[space] {
			return true
		}
	}
	return false
}

// pathString zwraca ścieżkę elementu na głębokości depth (liczonej jak len(p.path)).
func (p *parser) pathString(depth int) string {
	var b strings.Builder
	for _, f := range p.path[1:depth] {
		b.WriteByte('/')
		b.WriteString(f.name)
	}
	return b.String()
}

func (p *parser) loss(code string, line, column int, detail string) {
	p.lossAt(len(p.path), code, line, column, detail)
}

// lossAt zgłasza stratę dla elementu nadrzędnego bieżącego, leżącego na głębokości depth.
func (p *parser) lossAt(depth int, code string, line, column int, detail string) {
	if p.silent {
		return
	}
	*p.losses = append(*p.losses, Loss{Code: code, Part: p.part, Path: p.pathString(depth), Line: line, Column: column, Detail: detail})
}

func (p *parser) skip() error {
	return xmlError(p.part, p.r.Skip())
}

// revisionKinds to elementy zmian śledzonych treści i ich rodzaje.
var revisionKinds = map[string]RevisionKind{"ins": Inserted, "del": Deleted, "moveFrom": MovedFrom, "moveTo": MovedTo,
	"cellIns": Inserted, "cellDel": Deleted}

// revision czyta opis zmiany śledzonej z atrybutów znacznika.
func revision(t xmlreader.Token) *Revision {
	r := &Revision{Kind: revisionKinds[t.Name.Local]}
	r.Author, _ = wattr(t, "author")
	r.Date, _ = wattr(t, "date")
	return r
}

// propertyChange zgłasza zapis właściwości sprzed zmiany śledzonej i pomija go: obowiązują właściwości bieżące.
func (p *parser) propertyChange(t xmlreader.Token) error {
	p.loss(LossPropertyChangeDropped, t.Line, t.Column, qname(t.Name))
	return p.skip()
}

// unsupported zgłasza element, którego czytnik nie przenosi, i pomija go z zawartością.
func (p *parser) unsupported(t xmlreader.Token) error {
	if isW(t.Name) && inventory[t.Name.Local] {
		p.loss(LossUnsupportedElement, t.Line, t.Column, qname(t.Name))
	} else {
		p.loss(LossUnknownElement, t.Line, t.Column, qname(t.Name)+" "+t.Name.Space)
	}
	return p.skip()
}

// each woła fn dla każdego elementu potomnego elementu, którego znacznik otwierający został właśnie przeczytany.
// fn musi zużyć element razem ze znacznikiem zamykającym (przez each albo skip). Elementy z przestrzeni nazw
// oznaczonych jako Ignorable są pomijane, a mc:AlternateContent jest zastępowany treścią gałęzi zastępczej
// (ECMA-376 część 3).
func (p *parser) each(fn func(t xmlreader.Token) error) error {
	for {
		t, err := p.r.Next()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return xmlError(p.part, err)
		}
		switch t.Kind {
		case xmlreader.KindEndElement:
			return nil
		case xmlreader.KindDoctype:
			return &Error{Code: opc.CodeDoctype, Part: p.part, Line: t.Line, Column: t.Column, Message: "DOCTYPE is not allowed in a package"}
		case xmlreader.KindStartElement:
			if p.budget != nil {
				if *p.budget <= 0 {
					return &Error{Code: xmlreader.CodeLimitElements, Part: p.part, Line: t.Line, Column: t.Column, Message: "more elements than the limit"}
				}
				*p.budget--
			}
			p.push(t)
			switch {
			case p.isIgnorable(t.Name.Space) && !understood[xmlreader.Name{Space: t.Name.Space, Local: t.Name.Local}]:
				err = p.skip()
			case t.Name.Space == nsMC && t.Name.Local == "AlternateContent":
				err = p.alternate(t, fn)
			default:
				err = fn(t)
			}
			p.pop()
			if err != nil {
				return err
			}
		}
	}
}

// alternate czyta mc:AlternateContent: bierze pierwszą gałąź Choice, która wymaga tylko rozszerzeń czytanych przez
// czytnik (choiceNamespaces); gdy takiej nie ma, bierze Fallback i zgłasza to; bez Fallback treść przepada i jest
// zgłaszana jako element nieznany.
func (p *parser) alternate(t xmlreader.Token, fn func(t xmlreader.Token) error) error {
	line, column := t.Line, t.Column
	var requires []string
	found, chosen := false, false
	err := p.each(func(c xmlreader.Token) error {
		if c.Name.Space != nsMC || found {
			return p.skip()
		}
		if c.Name.Local == "Fallback" {
			found = true
			return p.each(fn)
		}
		for _, a := range c.Attrs {
			if a.Name.Local != "Requires" {
				continue
			}
			requires = append(requires, a.Value)
			prefixes := strings.Fields(a.Value)
			known := len(prefixes) > 0
			for _, prefix := range prefixes {
				if uri, ok := p.r.LookupNamespace(prefix); !ok || !choiceNamespaces[uri] {
					known = false
				}
			}
			if known && c.Name.Local == "Choice" {
				found, chosen = true, true
				return p.each(fn)
			}
		}
		return p.skip()
	})
	detail := "requires " + strings.Join(requires, " ")
	switch {
	case chosen || found && p.quiet:
	case found:
		p.loss(LossAlternateContentFallback, line, column, detail)
	default:
		p.loss(LossUnknownElement, line, column, "mc:AlternateContent "+detail)
	}
	return err
}

// text czyta tekst elementu, którego znacznik otwierający został właśnie przeczytany.
func (p *parser) text() (string, error) {
	var b strings.Builder
	for {
		t, err := p.r.Next()
		if err != nil {
			if err == io.EOF {
				return b.String(), nil
			}
			return "", xmlError(p.part, err)
		}
		switch t.Kind {
		case xmlreader.KindEndElement:
			return b.String(), nil
		case xmlreader.KindText:
			b.Write(t.Data)
		case xmlreader.KindStartElement:
			if err := p.skip(); err != nil {
				return "", err
			}
		}
	}
}

// root czyta do elementu głównego części i zwraca jego znacznik.
func (p *parser) root() (xmlreader.Token, error) {
	for {
		t, err := p.r.Next()
		if err != nil {
			if err == io.EOF {
				return t, &Error{Code: ErrMainPartInvalid, Part: p.part, Message: "the part has no root element"}
			}
			return t, xmlError(p.part, err)
		}
		switch t.Kind {
		case xmlreader.KindDoctype:
			return t, &Error{Code: opc.CodeDoctype, Part: p.part, Line: t.Line, Column: t.Column, Message: "DOCTYPE is not allowed in a package"}
		case xmlreader.KindStartElement:
			p.push(t)
			return t, nil
		}
	}
}

// readStyles czyta część stylów: ustawienia domyślne i style z właściwościami, które model przenosi.
func readStyles(pkg *opc.Package, name string, sheet *styleSheet, budget *int) error {
	rc, err := pkg.OpenPart(name)
	if err != nil {
		return convertError(err)
	}
	defer rc.Close()
	p := newParser(rc, name, nil, budget)
	p.silent = true
	if _, err := p.root(); err != nil {
		return err
	}
	return p.each(func(t xmlreader.Token) error {
		if !isW(t.Name) {
			return p.skip()
		}
		switch t.Name.Local {
		case "docDefaults":
			return p.each(func(t xmlreader.Token) error {
				return p.each(func(t xmlreader.Token) (err error) {
					switch {
					case isW(t.Name) && t.Name.Local == "rPr":
						sheet.docRun, err = p.runProps()
					case isW(t.Name) && t.Name.Local == "pPr":
						sheet.docPara, err = p.paraProps()
					default:
						err = p.skip()
					}
					return err
				})
			})
		case "style":
			st := &style{para: newParaProps()}
			st.id, _ = wattr(t, "styleId")
			st.kind, _ = wattr(t, "type")
			def, _ := wattr(t, "default")
			err := p.each(func(t xmlreader.Token) (err error) {
				if !isW(t.Name) {
					return p.skip()
				}
				switch t.Name.Local {
				case "name":
					st.name = wval(t)
				case "basedOn":
					st.basedOn = wval(t)
				case "pPr":
					st.para, err = p.paraProps()
					return err
				case "rPr":
					st.run, err = p.runProps()
					return err
				}
				return p.skip()
			})
			if err != nil {
				return err
			}
			if st.id != "" {
				if _, dup := sheet.byID[st.id]; !dup {
					sheet.byID[st.id] = st
				}
				if st.kind == "paragraph" && (def == "1" || def == "true" || def == "on") && sheet.defaultPara == "" {
					sheet.defaultPara = st.id
				}
			}
			return nil
		}
		return p.skip()
	})
}

// runProps czyta w:rPr.
func (p *parser) runProps() (runProps, error) {
	var rp runProps
	err := p.each(func(t xmlreader.Token) error {
		if !isW(t.Name) {
			return p.unsupported(t)
		}
		switch t.Name.Local {
		case "b":
			rp.bold = onOff(t)
		case "i":
			rp.italic = onOff(t)
		case "strike":
			rp.strike = onOff(t)
		case "dstrike":
			rp.dstrike = onOff(t)
		case "caps":
			rp.caps = onOff(t)
		case "smallCaps":
			rp.smallCaps = onOff(t)
		case "vanish":
			rp.vanish = onOff(t)
		case "u":
			if rp.underline = wval(t); rp.underline == "" {
				rp.underline = "single"
			}
		case "vertAlign":
			rp.vertAlign = wval(t)
		case "highlight":
			rp.highlight = wval(t)
		case "color":
			rp.color = colorValue(wval(t))
		case "shd":
			fill, _ := wattr(t, "fill")
			rp.shading = colorValue(fill)
		case "rStyle":
			rp.style = wval(t)
		case "rFonts":
			rp.fonts = fontsOf(t)
		case "rPrChange":
			return p.propertyChange(t)
		default:
			if !runPresentation[t.Name.Local] {
				return p.unsupported(t)
			}
		}
		return p.skip()
	})
	return rp, err
}

// fontsOf czyta w:rFonts: krój znaków ASCII i krój pozostałych znaków; krój z motywu ma pierwszeństwo przed nazwą.
func fontsOf(t xmlreader.Token) runFonts {
	var f runFonts
	f.ascii, _ = wattr(t, "ascii")
	f.hAnsi, _ = wattr(t, "hAnsi")
	if _, ok := wattr(t, "asciiTheme"); ok {
		f.ascii = "+"
	}
	if _, ok := wattr(t, "hAnsiTheme"); ok {
		f.hAnsi = "+"
	}
	return f
}

// indentOf czyta w:ind: wcięcie od strony początku tekstu (w:start, starsza nazwa w:left) i pierwszego wiersza
// (w:hanging ma pierwszeństwo przed w:firstLine), w dwudziestych częściach punktu. Wcięcia w znakach pomijamy.
func indentOf(t xmlreader.Token) indent {
	var in indent
	for _, name := range []string{"start", "left"} {
		if v, ok := wattr(t, name); ok && !in.hasLeft {
			if n, ok := number(v); ok {
				in.left, in.hasLeft = n, true
			}
		}
	}
	if v, ok := wattr(t, "hanging"); ok {
		if n, ok := number(v); ok {
			in.first, in.hasFirst = -n, true
		}
	}
	if v, ok := wattr(t, "firstLine"); ok && !in.hasFirst {
		if n, ok := number(v); ok {
			in.first, in.hasFirst = n, true
		}
	}
	return in
}

// paraProps czyta w:pPr.
func (p *parser) paraProps() (paraProps, error) {
	pp := newParaProps()
	err := p.each(func(t xmlreader.Token) error {
		if !isW(t.Name) {
			return p.unsupported(t)
		}
		switch t.Name.Local {
		case "pStyle":
			pp.style = wval(t)
		case "outlineLvl":
			if n, err := strconv.Atoi(wval(t)); err == nil && n >= 0 && n <= 9 {
				pp.outline = n
			}
		case "jc":
			switch pp.alignment = wval(t); pp.alignment {
			case "start":
				pp.alignment = "left"
			case "end":
				pp.alignment = "right"
			}
		case "pageBreakBefore":
			pp.pageBreakBefore = onOff(t)
		case "ind":
			pp.ind = indentOf(t)
		case "framePr":
			v, _ := wattr(t, "dropCap")
			pp.dropCap = v == "drop" || v == "margin"
		case "numPr":
			return p.each(func(t xmlreader.Token) error {
				if !isW(t.Name) {
					return p.unsupported(t)
				}
				switch t.Name.Local {
				case "numId":
					if n, ok := number(wval(t)); ok && n >= 0 {
						pp.numID = n
					}
				case "ilvl":
					if n, ok := number(wval(t)); ok && n >= 0 {
						pp.ilvl = n
					}
				case "ins", "numberingChange":
					return p.propertyChange(t)
				default:
					return p.unsupported(t)
				}
				return p.skip()
			})
		case "rPr":
			// Formatowanie znaku akapitu nie zmienia treści; zmiana śledzona znaku akapitu trafia do modelu.
			return p.each(func(t xmlreader.Token) error {
				if isW(t.Name) {
					switch t.Name.Local {
					case "ins", "del", "moveFrom", "moveTo":
						pp.mark = revision(t)
					case "rPrChange":
						return p.propertyChange(t)
					}
				}
				return p.skip()
			})
		case "pPrChange":
			return p.propertyChange(t)
		case "sectPr":
			if p.silent || p.content == nil {
				return p.skip()
			}
			sec, err := p.section()
			pp.section = sec
			return err
		default:
			if !paraPresentation[t.Name.Local] {
				return p.unsupported(t)
			}
		}
		return p.skip()
	})
	return pp, err
}

// add dokłada treść do bieżącego kontenera; tekst o tym samym formatowaniu co poprzedni skleja z nim.
func (p *parser) add(in Inline) {
	c := p.stack[len(p.stack)-1]
	if t, ok := in.(*Text); ok && len(c.inlines) > 0 {
		if last, ok := c.inlines[len(c.inlines)-1].(*Text); ok && last.Format == t.Format {
			if c.text == nil {
				c.text = append(c.text, last.Text...)
			}
			c.text = append(c.text, t.Text...)
			return
		}
	}
	c.flush()
	c.inlines = append(c.inlines, in)
}

// flush przenosi sklejany tekst do ostatniego elementu; wołane, zanim ktokolwiek przeczyta inlines.
func (c *container) flush() {
	if c.text != nil {
		c.inlines[len(c.inlines)-1].(*Text).Text = string(c.text)
		c.text = nil
	}
}

// closeTo zdejmuje kontenery ze stosu aż do c włącznie i wydaje ich treść do kontenera pod spodem. Pole zamykane
// wcześniej, niż się kończy (koniec akapitu, koniec odnośnika), jest oznaczane jako ciąg dalszy nastąpi.
func (p *parser) closeTo(c *container, fieldEnds bool) {
	for len(p.stack) > 1 {
		x := p.stack[len(p.stack)-1]
		p.stack = p.stack[:len(p.stack)-1]
		x.flush()
		switch {
		case x.link != nil:
			x.link.Inlines = x.inlines
			p.add(x.link)
		case x.control != nil:
			x.control.Inlines = x.inlines
			p.add(x.control)
		case x.change != nil:
			if len(x.inlines) > 0 {
				x.change.Inlines = x.inlines
				p.add(x.change)
			}
		case x.field != nil:
			ends := fieldEnds && x == c
			if x.field.parent != nil {
				writeText(&x.field.parent.instr, x.inlines)
			} else {
				p.add(makeField(x.field.instr.String(), x.inlines, x.field.continued, !ends, x.field.form))
			}
			x.field.open = nil
			x.field.continued = true
		}
		if x == c {
			return
		}
	}
}

// reopen otwiera na nowo kontenery wyniku pól, które trwają, a zostały zamknięte przez koniec akapitu lub odnośnika.
func (p *parser) reopen() {
	for _, st := range p.fields {
		if st.result && st.open == nil {
			st.open = &container{field: st}
			p.stack = append(p.stack, st.open)
		}
	}
}

func (p *parser) onStack(c *container) bool {
	for _, x := range p.stack {
		if x == c {
			return true
		}
	}
	return false
}

// paragraph czyta w:p.
func (p *parser) paragraph(t xmlreader.Token) (*Paragraph, error) {
	para := &Paragraph{Source: Position{Part: p.part, Line: t.Line, Column: t.Column}}
	p.stack = []*container{{}}
	props := newParaProps()
	styled, depth := false, len(p.path)
	begin := func() {
		if !styled {
			styled = true
			var chain []*style
			p.paraStyle, chain = p.styles.paragraph(para, props)
			para.Mark, para.EndsSection = props.mark, props.section
			if code, detail := p.numbering.numberParagraph(para, props, chain, p.styles); code != "" {
				p.lossAt(depth, code, t.Line, t.Column, detail)
			}
			p.reopen()
			for _, in := range p.pending {
				p.add(in)
			}
			p.pending = nil
		}
	}
	err := p.each(func(t xmlreader.Token) (err error) {
		if isW(t.Name) && t.Name.Local == "pPr" && !styled {
			props, err = p.paraProps()
			return err
		}
		begin()
		return p.inline(t)
	})
	begin()
	p.closeTo(nil, false)
	p.stack[0].flush()
	para.Inlines = p.stack[0].inlines
	p.stack = nil
	return para, err
}

// inline czyta jeden element treści akapitu.
func (p *parser) inline(t xmlreader.Token) error {
	if isMath(t.Name) && (t.Name.Local == "oMath" || t.Name.Local == "oMathPara") {
		m, err := p.math(t)
		p.add(m)
		return err
	}
	if !isW(t.Name) {
		return p.unsupported(t)
	}
	switch t.Name.Local {
	case "r":
		return p.run()
	case "hyperlink":
		return p.hyperlink(t)
	case "fldSimple":
		st := &fieldState{result: true}
		instr, _ := wattr(t, "instr")
		st.instr.WriteString(instr)
		st.open = &container{field: st}
		c := st.open
		p.stack = append(p.stack, c)
		err := p.each(p.inline)
		if p.onStack(c) {
			p.closeTo(c, true)
			p.reopen()
		}
		return err
	case "bookmarkStart":
		if name, ok := wattr(t, "name"); ok {
			p.add(&Bookmark{Name: name})
		}
		return p.skip()
	case "bookmarkEnd", "proofErr", "fldData", "permStart", "permEnd":
		return p.skip()
	case "ins", "del", "moveFrom", "moveTo":
		c := &container{change: &Change{Revision: *revision(t)}}
		p.stack = append(p.stack, c)
		err := p.each(p.inline)
		if p.onStack(c) {
			p.closeTo(c, false)
			p.reopen()
		}
		return err
	case "smartTag":
		return p.each(func(t xmlreader.Token) error {
			if isW(t.Name) && t.Name.Local == "smartTagPr" {
				return p.skip()
			}
			return p.inline(t)
		})
	case "customXml", "bdo", "dir":
		return p.transparent(p.inline)
	case "commentRangeStart", "commentRangeEnd":
		if m := p.commentMark(t); m != nil {
			p.add(m)
		}
		return p.skip()
	case "sdt":
		c := &container{control: &ControlInline{}}
		pushed := false
		push := func() {
			if !pushed {
				pushed = true
				p.stack = append(p.stack, c)
			}
		}
		err := p.sdt(&c.control.ContentControl, func(t xmlreader.Token) error {
			push()
			return p.inline(t)
		})
		push()
		if p.onStack(c) {
			p.closeTo(c, false)
			p.reopen()
		}
		return err
	}
	if rangeMarkers[t.Name.Local] {
		return p.skip()
	}
	return p.unsupported(t)
}

// hyperlink czyta w:hyperlink: cel z relacji albo zakładka w dokumencie.
func (p *parser) hyperlink(t xmlreader.Token) error {
	link := &Link{}
	link.Anchor, _ = wattr(t, "anchor")
	link.Tooltip, _ = wattr(t, "tooltip")
	if id := relAttr(t, "id"); id != "" {
		if rel, ok := p.rels[id]; ok {
			link.URL = rel.Target
		} else {
			p.loss(LossRelationshipMissing, t.Line, t.Column, id)
		}
	}
	c := &container{link: link}
	p.stack = append(p.stack, c)
	err := p.each(p.inline)
	if p.onStack(c) {
		p.closeTo(c, false)
		p.reopen()
	}
	return err
}

// run czyta w:r.
func (p *parser) run() error {
	var props runProps
	var format Format
	formatted := false
	get := func() Format {
		if !formatted {
			formatted = true
			format = p.styles.format(p.paraStyle, props)
		}
		return format
	}
	return p.each(func(t xmlreader.Token) (err error) {
		if !isW(t.Name) {
			return p.unsupported(t)
		}
		switch t.Name.Local {
		case "rPr":
			props, err = p.runProps()
			formatted = false
			return err
		case "t", "delText":
			preserve := false
			for _, a := range t.Attrs {
				if a.Name.Space == nsXML && a.Name.Local == "space" && a.Value == "preserve" {
					preserve = true
				}
			}
			s, err := p.text()
			if err != nil {
				return err
			}
			if !preserve {
				s = strings.Trim(s, " \t\r\n")
			}
			if s != "" {
				if strings.ContainsFunc(s, func(r rune) bool { return r > 0x20 && r != 0xA0 }) {
					s = p.styles.fonts(p.paraStyle, props).symbols(s)
				}
				p.add(&Text{Text: s, Format: get()})
			}
			return nil
		case "tab", "ptab":
			p.add(&Tab{})
		case "br":
			kind := LineBreak
			switch v, _ := wattr(t, "type"); v {
			case "page":
				kind = PageBreak
			case "column":
				kind = ColumnBreak
			}
			p.add(&Break{Kind: kind})
		case "cr":
			p.add(&Break{Kind: LineBreak})
		case "noBreakHyphen":
			p.add(&Text{Text: "‑", Format: get()})
		case "softHyphen":
			p.add(&Text{Text: "­", Format: get()})
		case "sym":
			font, _ := wattr(t, "font")
			code, _ := wattr(t, "char")
			n, err := strconv.ParseUint(code, 16, 32)
			if err != nil || n == 0 || n > 0x10ffff {
				return p.unsupported(t)
			}
			p.add(&Symbol{Font: font, Char: rune(n), Unicode: symChar(font, rune(n)), Format: get()})
		case "footnoteReference":
			p.noteRef(t, Footnote)
		case "endnoteReference":
			p.noteRef(t, Endnote)
		case "commentReference":
			if m := p.commentMark(t); m != nil {
				p.add(m)
			}
		case "lastRenderedPageBreak", "footnoteRef", "endnoteRef", "annotationRef", "separator", "continuationSeparator":
			// znak numeru przypisu i komentarza w jego treści oraz linie oddzielające przypisy: układ, nie treść
		case "drawing":
			return p.drawing(false)
		case "pict":
			return p.pict(false)
		case "object":
			return p.pict(true)
		case "fldChar":
			return p.fieldChar(t)
		case "instrText", "delInstrText":
			s, err := p.text()
			if err != nil {
				return err
			}
			switch n := len(p.fields); {
			case p.fieldOverflow > 0:
			case n > 0 && !p.fields[n-1].result:
				p.fields[n-1].instr.WriteString(s)
			case n > 0 && p.fields[n-1].parent != nil:
				p.add(&Text{Text: s}) // wynik pola zagnieżdżonego w instrukcji: trafi do instrukcji pola nadrzędnego
			default:
				p.loss(LossUnsupportedElement, t.Line, t.Column, "w:instrText outside a field instruction")
			}
			return nil
		case "ruby":
			return p.ruby()
		case "contentPart":
			p.loss(LossDrawingDropped, t.Line, t.Column, "ink")
		case "dayShort", "dayLong", "monthShort", "monthLong", "yearShort", "yearLong", "pgNum":
			p.loss(LossFieldWithoutResult, t.Line, t.Column, qname(t.Name))
		default:
			return p.unsupported(t)
		}
		return p.skip()
	})
}

// fieldChar obsługuje znacznik pola złożonego: początek, rozdzielenie instrukcji od wyniku, koniec. Pole, które
// zaczyna się w instrukcji innego pola, jest jej częścią: do modelu trafia pole zewnętrzne z instrukcją, w której
// pole wewnętrzne zastąpił jego zapisany wynik.
func (p *parser) fieldChar(t xmlreader.Token) error {
	kind, _ := wattr(t, "fldCharType")
	line, column := t.Line, t.Column
	var form *FormField
	err := p.each(func(t xmlreader.Token) (err error) {
		if isW(t.Name) {
			switch t.Name.Local {
			case "ffData":
				form, err = p.formField()
				return err
			case "fldData":
				return p.skip() // dane prywatne programu; treść pola jest w instrukcji i wyniku
			case "numberingChange":
				return p.propertyChange(t)
			}
		}
		return p.unsupported(t)
	})
	n := len(p.fields)
	switch {
	case kind == "begin" && n >= maxFieldNesting:
		// Pole zagnieżdżone głębiej niż limit: jego znaczniki są pomijane do pasującego końca, a treść należy do
		// pola na najgłębszym dozwolonym poziomie, tak jakby znaczników nie było; plik z polami bez końca nie traci
		// przez to tekstu do końca dokumentu. Bez limitu każdy znacznik kosztowałby przejście po wszystkich
		// otwartych polach.
		if p.fieldOverflow == 0 {
			p.loss(LossUnsupportedElement, line, column, "w:fldChar begin nested deeper than "+strconv.Itoa(maxFieldNesting)+" fields")
		}
		p.fieldOverflow++
	case p.fieldOverflow > 0:
		if kind == "end" {
			p.fieldOverflow--
		}
	case kind == "begin":
		st := &fieldState{form: form}
		if n > 0 && !p.fields[n-1].result {
			st.parent = p.fields[n-1]
		}
		p.fields = append(p.fields, st)
	case n == 0:
		p.loss(LossUnsupportedElement, line, column, "w:fldChar "+kind+" without a field")
	case kind == "separate":
		if st := p.fields[n-1]; !st.result {
			st.result = true
			p.reopen()
		}
	case kind == "end":
		st := p.fields[n-1]
		p.fields = p.fields[:n-1]
		switch {
		case st.open != nil && p.onStack(st.open):
			p.closeTo(st.open, true)
			p.reopen()
		case st.parent != nil:
		case !st.result || st.continued:
			p.add(makeField(st.instr.String(), nil, st.continued, false, st.form))
		}
	}
	return err
}

// makeField buduje pole albo, dla instrukcji HYPERLINK, odnośnik.
func makeField(instr string, result []Inline, continued, continues bool, form *FormField) Inline {
	instr = strings.TrimSpace(instr)
	args := fieldArgs(instr)
	if len(args) > 0 && strings.EqualFold(args[0], "HYPERLINK") {
		link := &Link{Inlines: result}
		for i := 1; i < len(args); i++ {
			switch {
			case args[i] == `\l` && i+1 < len(args):
				i++
				link.Anchor = args[i]
			case args[i] == `\o` && i+1 < len(args):
				i++
				link.Tooltip = args[i]
			case (args[i] == `\t` || args[i] == `\m`) && i+1 < len(args):
				i++
			case strings.HasPrefix(args[i], `\`):
			case link.URL == "":
				link.URL = args[i]
			}
		}
		return link
	}
	return &Field{Instruction: instr, Result: result, Continued: continued, Continues: continues, Form: form}
}

// fieldArgs dzieli instrukcję pola na argumenty: odstępy rozdzielają, cudzysłów obejmuje argument z odstępami,
// a w cudzysłowie odwrotny ukośnik chroni następny znak (ECMA-376 część 1, 17.16.1). Przełącznik (\l) zostaje
// z ukośnikiem.
func fieldArgs(instr string) []string {
	var args []string
	for i := 0; i < len(instr); {
		for i < len(instr) && (instr[i] == ' ' || instr[i] == '\t' || instr[i] == '\n' || instr[i] == '\r') {
			i++
		}
		if i >= len(instr) {
			break
		}
		var b strings.Builder
		if instr[i] == '"' {
			for i++; i < len(instr) && instr[i] != '"'; i++ {
				if instr[i] == '\\' && i+1 < len(instr) {
					i++
				}
				b.WriteByte(instr[i])
			}
			i++
		} else {
			for ; i < len(instr) && instr[i] != ' ' && instr[i] != '\t' && instr[i] != '\n' && instr[i] != '\r'; i++ {
				b.WriteByte(instr[i])
			}
		}
		args = append(args, b.String())
	}
	return args
}
