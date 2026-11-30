package docx

import "strings"

// tri to wartość właściwości przełączanej: nieustawiona, włączona albo wyłączona.
type tri int8

const (
	unset tri = iota
	on
	off
)

// runProps to właściwości przebiegu, które model przenosi, w postaci zapisanej w jednym w:rPr.
type runProps struct {
	bold, italic, strike, dstrike, caps, smallCaps, vanish tri
	underline, vertAlign, highlight                        string // "" = nieustawione
	color, shading                                         string // jak wyżej; "auto" = ustawione na automatyczne
	style                                                  string
	fonts                                                  runFonts
}

// paraProps to właściwości akapitu, które model przenosi, w postaci zapisanej w jednym w:pPr.
type paraProps struct {
	style           string
	outline         int // -1 = nieustawione
	numID, ilvl     int // w:numPr; -1 = nieustawione
	ind             indent
	alignment       string
	pageBreakBefore tri
	dropCap         bool      // w:framePr z inicjałem (w:dropCap "drop" albo "margin")
	mark            *Revision // zmiana śledzona znaku akapitu
	section         *Section  // akapit kończy sekcję
}

// indent to wcięcie z jednego w:ind: lewe i pierwszego wiersza (ujemne przy wysunięciu), każde osobno ustawiane.
type indent struct {
	left, first       int
	hasLeft, hasFirst bool
}

// fill uzupełnia nieustawione jeszcze wartości tymi z from.
func (i *indent) fill(from indent) {
	if !i.hasLeft && from.hasLeft {
		i.left, i.hasLeft = from.left, true
	}
	if !i.hasFirst && from.hasFirst {
		i.first, i.hasFirst = from.first, true
	}
}

func newParaProps() paraProps {
	return paraProps{outline: -1, numID: -1, ilvl: -1}
}

// style to jeden styl z części stylów.
type style struct {
	id, name, kind, basedOn string
	para                    paraProps
	run                     runProps
}

// styleSheet to style dokumentu: według identyfikatora, styl domyślny akapitu i właściwości domyślne.
type styleSheet struct {
	byID        map[string]*style
	defaultPara string
	docRun      runProps
	docPara     paraProps
	chains      map[string][]*style // pamięć łańcuchów basedOn
}

func newStyleSheet() *styleSheet {
	return &styleSheet{byID: map[string]*style{}, docPara: newParaProps(), chains: map[string][]*style{}}
}

// chain zwraca styl i jego style bazowe, od najbliższego; pętla w basedOn kończy łańcuch.
func (s *styleSheet) chain(id string) []*style {
	if c, ok := s.chains[id]; ok {
		return c
	}
	var c []*style
	seen := map[string]bool{}
	for cur := id; cur != "" && !seen[cur]; {
		st := s.byID[cur]
		if st == nil {
			break
		}
		seen[cur] = true
		c = append(c, st)
		cur = st.basedOn
	}
	s.chains[id] = c
	return c
}

// chainRun zwraca właściwości przebiegu z łańcucha stylu: dla każdej właściwości wartość z najbliższego stylu,
// który ją ustawia.
func (s *styleSheet) chainRun(id string) runProps {
	var out runProps
	for _, st := range s.chain(id) {
		r := st.run
		for _, pair := range [][2]*tri{{&out.bold, &r.bold}, {&out.italic, &r.italic}, {&out.strike, &r.strike},
			{&out.dstrike, &r.dstrike}, {&out.caps, &r.caps}, {&out.smallCaps, &r.smallCaps}, {&out.vanish, &r.vanish}} {
			if *pair[0] == unset {
				*pair[0] = *pair[1]
			}
		}
		for _, pair := range [][2]*string{{&out.underline, &r.underline}, {&out.vertAlign, &r.vertAlign}, {&out.highlight, &r.highlight},
			{&out.color, &r.color}, {&out.shading, &r.shading}} {
			if *pair[0] == "" {
				*pair[0] = *pair[1]
			}
		}
		out.fonts.fill(r.fonts)
	}
	return out
}

// fonts wylicza kroje przebiegu w tej samej kolejności co format: formatowanie bezpośrednie, styl znaku, styl
// akapitu, ustawienia domyślne.
func (s *styleSheet) fonts(paraStyle string, direct runProps) runFonts {
	f := direct.fonts
	f.fill(s.chainRun(direct.style).fonts)
	f.fill(s.chainRun(paraStyle).fonts)
	f.fill(s.docRun.fonts)
	return f
}

// toggle łączy właściwość przełączaną (ECMA-376 część 1, 17.7.3): formatowanie bezpośrednie rozstrzyga; bez niego
// wartości z poziomów hierarchii (ustawienia domyślne, styl akapitu, styl znaku) składają się przez różnicę
// symetryczną, więc styl znaku z pogrubieniem w pogrubionym akapicie daje tekst niepogrubiony.
func toggle(direct tri, levels ...tri) bool {
	if direct != unset {
		return direct == on
	}
	v := false
	for _, l := range levels {
		if l == on {
			v = !v
		}
	}
	return v
}

// first zwraca pierwszą niepustą wartość.
func first(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// format wylicza formatowanie przebiegu: ustawienia domyślne dokumentu, łańcuch stylu akapitu, łańcuch stylu znaku
// i formatowanie bezpośrednie.
func (s *styleSheet) format(paraStyle string, direct runProps) Format {
	ps, cs, dd := s.chainRun(paraStyle), s.chainRun(direct.style), s.docRun
	underline := first(direct.underline, cs.underline, ps.underline, dd.underline)
	vert := first(direct.vertAlign, cs.vertAlign, ps.vertAlign, dd.vertAlign)
	highlight := first(direct.highlight, cs.highlight, ps.highlight, dd.highlight)
	f := Format{
		Bold:        toggle(direct.bold, dd.bold, ps.bold, cs.bold),
		Italic:      toggle(direct.italic, dd.italic, ps.italic, cs.italic),
		Strike:      toggle(direct.strike, dd.strike, ps.strike, cs.strike) || toggle(direct.dstrike, dd.dstrike, ps.dstrike, cs.dstrike),
		AllCaps:     toggle(direct.caps, dd.caps, ps.caps, cs.caps),
		SmallCaps:   toggle(direct.smallCaps, dd.smallCaps, ps.smallCaps, cs.smallCaps),
		Hidden:      toggle(direct.vanish, dd.vanish, ps.vanish, cs.vanish),
		Underline:   underline != "" && underline != "none",
		Superscript: vert == "superscript",
		Subscript:   vert == "subscript",
		Style:       direct.style,
	}
	if highlight != "none" {
		f.Highlight = highlight
	}
	if c := first(direct.color, cs.color, ps.color, dd.color); c != "auto" {
		f.Color = c
	}
	if c := first(direct.shading, cs.shading, ps.shading, dd.shading); c != "auto" {
		f.Shading = c
	}
	return f
}

// paragraph uzupełnia akapit o to, co wynika ze stylu: nazwę stylu, poziom nagłówka, wyrównanie, podział strony.
// Zwraca łańcuch stylu, który obowiązuje akapit i jego przebiegi.
func (s *styleSheet) paragraph(p *Paragraph, direct paraProps) (string, []*style) {
	id := direct.style
	if id == "" || s.byID[id] == nil || s.byID[id].kind != "paragraph" {
		id = s.defaultPara
	}
	chain := s.chain(id)
	p.Style = id
	if len(chain) > 0 {
		p.StyleName = chain[0].name
	}
	outline, alignment, pageBreak := direct.outline, direct.alignment, direct.pageBreakBefore
	p.DropCap = direct.dropCap
	for _, st := range chain {
		p.DropCap = p.DropCap || st.para.dropCap
		if outline < 0 {
			outline = st.para.outline
		}
		if alignment == "" {
			alignment = st.para.alignment
		}
		if pageBreak == unset {
			pageBreak = st.para.pageBreakBefore
		}
	}
	if alignment == "" {
		alignment = s.docPara.alignment
	}
	switch {
	case outline >= 0 && outline <= 8:
		p.HeadingLevel = outline + 1
	case outline < 0:
		// Styl nagłówka bez poziomu konspektu (tak zapisują niektóre programy): poziom z nazwy "heading N".
		for _, st := range chain {
			if n := headingName(st.name); n > 0 {
				p.HeadingLevel = n
				break
			}
		}
	}
	p.Alignment = alignment
	p.PageBreakBefore = pageBreak == on
	return id, chain
}

// headingName zwraca N dla nazwy stylu "heading N" (N od 1 do 9, bez względu na wielkość liter), inaczej 0.
func headingName(name string) int {
	rest, ok := strings.CutPrefix(strings.ToLower(name), "heading ")
	if !ok || len(rest) != 1 || rest[0] < '1' || rest[0] > '9' {
		return 0
	}
	return int(rest[0] - '0')
}
