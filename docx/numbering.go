package docx

import (
	"strconv"
	"strings"

	"github.com/polestorm/godocxgo/internal/opc"
	"github.com/polestorm/goxmlgo/xmlreader"
)

const (
	relNumbering = relPrefix + "numbering"
	maxLevels    = 9
)

// Loss codes reported while numbering is applied.
const (
	// LossNumberingUndefined: a paragraph points at a numbering definition or a level that the file does not
	// have; the paragraph is left without a number. Detail is the numbering identifier and the level.
	LossNumberingUndefined = "numbering-undefined"
	// LossNumberFormatApproximated: the number format of a list level is one the reader does not produce (words,
	// ordinals, scripts other than Latin); the label is written with decimal numbers. Reported once for a level
	// of a definition, at the first paragraph that uses it. Detail is the name of the format. The same code
	// reports a level text longer than 255 bytes, which is cut to that length; Detail says so.
	LossNumberFormatApproximated = "number-format-approximated"
)

// maxLevelText to największa długość w:lvlText w bajtach; Word pozwala na kilkadziesiąt znaków.
const maxLevelText = 255

// numLevel to definicja jednego poziomu numeracji (w:lvl).
type numLevel struct {
	start   int    // wartość początkowa; bez w:start zero (ECMA-376 część 1, 17.9)
	format  string // w:numFmt; bez niego decimal
	text    string // w:lvlText: tekst etykiety z miejscami %1 do %9
	cut     bool   // tekst etykiety ucięty do maxLevelText
	restart int    // w:lvlRestart; -1 = nieustawione
	legal   bool   // w:isLgl: numery wyższych poziomów zapisane cyframi arabskimi
	style   string // w:pStyle: styl akapitu związany z poziomem
	ind     indent // w:pPr/w:ind: wcięcie akapitów poziomu
}

// abstractNum to definicja numeracji (w:abstractNum) i stan jej liczników w trakcie czytania treści.
type abstractNum struct {
	levels       [maxLevels]*numLevel
	styleLink    string
	numStyleLink string

	value [maxLevels]int
	// cutReported: ucięcie tekstu etykiety poziomu zostało już zgłoszone
	cutReported [maxLevels]bool
	started     [maxLevels]bool
	reported    [maxLevels]bool // zgłoszono już format bez odpowiednika
}

// numInstance to numeracja, na którą wskazują akapity (w:num): definicja i nadpisania poziomów.
type numInstance struct {
	abstract  int
	levels    [maxLevels]*numLevel // w:lvlOverride/w:lvl
	start     [maxLevels]int       // w:startOverride; ważne, gdy hasStart
	hasStart  [maxLevels]bool
	restarted [maxLevels]bool // nadpisany początek został już zastosowany
}

// numbering to część numeracji dokumentu.
type numbering struct {
	abstracts map[int]*abstractNum
	nums      map[int]*numInstance
}

func newNumbering() *numbering {
	return &numbering{abstracts: map[int]*abstractNum{}, nums: map[int]*numInstance{}}
}

// number czyta liczbę całkowitą z atrybutu; ok jest fałszywe dla wartości spoza zakresu, którego używa numeracja.
func number(s string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < -1<<30 || n > 1<<30 {
		return 0, false
	}
	return n, true
}

func levelIndex(t xmlreader.Token) (int, bool) {
	v, _ := wattr(t, "ilvl")
	n, ok := number(v)
	return n, ok && n >= 0 && n < maxLevels
}

// readNumbering czyta część numeracji. Jak przy stylach nic nie jest zgłaszane: z definicji poziomu czytnik bierze
// to, z czego powstaje etykieta, a wygląd (wcięcia, krój punktora, wyrównanie numeru) pomija (LST-002).
func readNumbering(pkg *opc.Package, name string, num *numbering, budget *int) error {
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
		case "abstractNum":
			id, _ := wattr(t, "abstractNumId")
			n, ok := number(id)
			a := &abstractNum{}
			err := p.each(func(t xmlreader.Token) error {
				if !isW(t.Name) {
					return p.skip()
				}
				switch t.Name.Local {
				case "styleLink":
					a.styleLink = wval(t)
				case "numStyleLink":
					a.numStyleLink = wval(t)
				case "lvl":
					i, valid := levelIndex(t)
					lvl, err := p.numLevel()
					if valid && a.levels[i] == nil {
						a.levels[i] = lvl
					}
					return err
				}
				return p.skip()
			})
			if _, dup := num.abstracts[n]; ok && !dup {
				num.abstracts[n] = a
			}
			return err
		case "num":
			id, _ := wattr(t, "numId")
			n, ok := number(id)
			inst := &numInstance{abstract: -1}
			err := p.each(func(t xmlreader.Token) error {
				if !isW(t.Name) {
					return p.skip()
				}
				switch t.Name.Local {
				case "abstractNumId":
					if v, ok := number(wval(t)); ok {
						inst.abstract = v
					}
				case "lvlOverride":
					i, valid := levelIndex(t)
					return p.each(func(t xmlreader.Token) error {
						switch {
						case !isW(t.Name) || !valid:
						case t.Name.Local == "startOverride":
							if v, ok := number(wval(t)); ok {
								inst.start[i], inst.hasStart[i] = v, true
							}
						case t.Name.Local == "lvl":
							lvl, err := p.numLevel()
							inst.levels[i] = lvl
							return err
						}
						return p.skip()
					})
				}
				return p.skip()
			})
			if _, dup := num.nums[n]; ok && !dup {
				num.nums[n] = inst
			}
			return err
		}
		return p.skip()
	})
}

// numLevel czyta w:lvl.
func (p *parser) numLevel() (*numLevel, error) {
	lvl := &numLevel{format: "decimal", restart: -1}
	var fonts runFonts
	err := p.each(func(t xmlreader.Token) error {
		if isW(t.Name) {
			switch t.Name.Local {
			case "start":
				if v, ok := number(wval(t)); ok {
					lvl.start = v
				}
			case "numFmt":
				if v := wval(t); v != "" {
					lvl.format = v
				}
			case "lvlText":
				if lvl.text = wval(t); len(lvl.text) > maxLevelText {
					// Wzorzec dłuższy niż limit jest ucinany (na granicy znaku): etykieta powstaje przy każdym
					// akapicie, więc bez limitu pamięć rosłaby z iloczynem długości wzorca i liczby akapitów.
					cut := maxLevelText
					for cut > 0 && lvl.text[cut]&0xC0 == 0x80 {
						cut--
					}
					lvl.text, lvl.cut = lvl.text[:cut], true
				}
			case "lvlRestart":
				if v, ok := number(wval(t)); ok && v >= 0 {
					lvl.restart = v
				}
			case "isLgl":
				lvl.legal = onOff(t) == on
			case "pStyle":
				lvl.style = wval(t)
			case "pPr":
				pp, err := p.paraProps()
				lvl.ind = pp.ind
				return err
			case "rPr": // z właściwości znaków etykiety liczy się tylko krój: symboliczny zmienia znaki punktora
				return p.each(func(t xmlreader.Token) error {
					if isW(t.Name) && t.Name.Local == "rFonts" {
						fonts = fontsOf(t)
					}
					return p.skip()
				})
			}
		}
		return p.skip()
	})
	lvl.text = fonts.symbols(lvl.text)
	return lvl, err
}

// definition zwraca definicję, z której numeracja bierze poziomy i liczniki. Definicja z w:numStyleLink odsyła
// przez styl numeracji do numeracji, której definicja ma poziomy; pętla odesłań kończy szukanie.
func (n *numbering) definition(inst *numInstance, sheet *styleSheet) *abstractNum {
	a := n.abstracts[inst.abstract]
	for hops := 0; a != nil && a.numStyleLink != "" && hops < 8; hops++ {
		st := sheet.byID[a.numStyleLink]
		if st == nil || st.para.numID <= 0 {
			break
		}
		target := n.nums[st.para.numID]
		if target == nil || n.abstracts[target.abstract] == nil {
			break
		}
		a = n.abstracts[target.abstract]
	}
	return a
}

// levelOf zwraca definicję poziomu numeracji: nadpisaną w numeracji albo z definicji.
func levelOf(inst *numInstance, a *abstractNum, level int) *numLevel {
	if inst.levels[level] != nil {
		return inst.levels[level]
	}
	return a.levels[level]
}

// styleLevel zwraca poziom definicji związany z jednym ze stylów łańcucha (od najbliższego), albo -1.
func styleLevel(inst *numInstance, a *abstractNum, chain []*style) int {
	for _, st := range chain {
		for i := 0; i < maxLevels; i++ {
			if lvl := levelOf(inst, a, i); lvl != nil && lvl.style != "" && lvl.style == st.id {
				return i
			}
		}
	}
	return -1
}

// advance przesuwa licznik poziomu o jeden akapit i zwraca numerację akapitu. Liczniki (a) należą do definicji
// wskazanej przez numerację, więc dwie numeracje tej samej definicji liczą dalej razem; poziomy pochodzą z definicji
// def, która przy w:numStyleLink jest inna i ma własne liczniki. Numeracja z nadpisanym początkiem poziomu zaczyna
// od niego przy pierwszym akapicie tego poziomu. Poziom głębszy zaczyna od nowa po akapicie poziomu
// wyższego, chyba że w:lvlRestart mówi inaczej. Poziom wyższy, który nie miał jeszcze akapitu, zaczyna
// się wartością początkową razem z pierwszym akapitem poziomu głębszego. Tak liczy Word
// (TestNumberingAgainstWord); ECMA-376 nie opisuje tych przypadków.
func advance(inst *numInstance, a, def *abstractNum, level int) (*Numbering, string) {
	lvl := levelOf(inst, def, level)
	for upper := 0; upper < level; upper++ {
		if u := levelOf(inst, def, upper); u != nil && !a.started[upper] {
			a.value[upper], a.started[upper] = u.start, true
		}
	}
	switch {
	case inst.hasStart[level] && !inst.restarted[level]:
		inst.restarted[level] = true
		a.value[level] = inst.start[level]
	case !a.started[level]:
		a.value[level] = lvl.start
	case a.value[level] < 1<<30:
		a.value[level]++
	}
	a.started[level] = true
	for deeper := level + 1; deeper < maxLevels; deeper++ {
		d := levelOf(inst, def, deeper)
		if d == nil || d.restart < 0 || (d.restart > 0 && level < d.restart) {
			a.started[deeper] = false
		}
	}
	out := &Numbering{Level: level, Format: lvl.format, Number: a.value[level]}
	var b strings.Builder
	unsupported := ""
	for i := 0; i < len(lvl.text); i++ {
		c := lvl.text[i]
		if c != '%' || i+1 >= len(lvl.text) || lvl.text[i+1] < '1' || lvl.text[i+1] > '9' {
			b.WriteByte(c)
			continue
		}
		i++
		ref := int(lvl.text[i] - '1')
		r := levelOf(inst, def, ref)
		if ref > level || r == nil {
			continue
		}
		format := r.format
		if lvl.legal && ref != level {
			format = "decimal"
		}
		s, known := formatNumber(a.value[ref], format)
		if !known && !a.reported[ref] {
			a.reported[ref] = true
			unsupported = format
		}
		b.WriteString(s)
	}
	out.Label = b.String()
	if lvl.cut && unsupported == "" && !a.cutReported[level] {
		a.cutReported[level] = true
		unsupported = "level text longer than " + strconv.Itoa(maxLevelText) + " bytes"
	}
	return out, unsupported
}

// formatNumber zapisuje numer w formacie w:numFmt (17.18.59). Dla formatu, którego nie zna, i dla wartości, której
// format nie obejmuje, zwraca zapis dziesiętny; known jest fałszywe tylko dla nieznanego formatu.
func formatNumber(n int, format string) (s string, known bool) {
	switch format {
	case "decimal":
	case "decimalZero":
		if n >= 0 && n < 10 {
			return "0" + strconv.Itoa(n), true
		}
	case "upperRoman", "lowerRoman":
		if n > 0 && n < 4000 {
			s := roman(n)
			if format == "lowerRoman" {
				s = strings.ToLower(s)
			}
			return s, true
		}
	case "upperLetter", "lowerLetter":
		// a, b, …, z, aa, bb, …: litera powtórzona tyle razy, ile pełnych alfabetów minęło; najwyżej 780.
		if n > 0 && n <= 780 {
			first := byte('a')
			if format == "upperLetter" {
				first = 'A'
			}
			return strings.Repeat(string(first+byte((n-1)%26)), (n-1)/26+1), true
		}
	case "bullet", "none":
		return "", true
	default:
		return strconv.Itoa(n), false
	}
	return strconv.Itoa(n), true
}

func roman(n int) string {
	var b strings.Builder
	for _, x := range []struct {
		value int
		digit string
	}{{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"}, {100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"}, {10, "X"},
		{9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"}} {
		for n >= x.value {
			b.WriteString(x.digit)
			n -= x.value
		}
	}
	return b.String()
}

// numberParagraph nadaje akapitowi numerację wynikającą z jego właściwości i łańcucha stylu: numerację wskazuje
// akapit albo najbliższy styl; numId równe zero ją zdejmuje. Poziom podaje akapit; gdy numeracja pochodzi
// ze stylu, poziomem jest ten, który definicja wiąże ze stylem (w:pStyle w w:lvl), potem w:ilvl stylu, potem zero.
// Zwraca kod straty i szczegół, gdy numeracji nie da się nadać albo format numeru jest przybliżony.
func (n *numbering) numberParagraph(para *Paragraph, direct paraProps, chain []*style, sheet *styleSheet) (code, detail string) {
	id, level, fromStyle, owner := direct.numID, direct.ilvl, false, 0
	for i, st := range chain {
		if id < 0 && st.para.numID >= 0 {
			id, fromStyle, owner = st.para.numID, true, i
		}
	}
	// Wcięcie tekstu akapitu bez numeracji (PAR-024): akapit, łańcuch stylu, ustawienia domyślne.
	plain := direct.ind
	for _, st := range chain {
		plain.fill(st.para.ind)
	}
	plain.fill(sheet.docPara.ind)
	para.Indent = plain.left
	if id <= 0 {
		return "", ""
	}
	inst := n.nums[id]
	var a, counters *abstractNum
	if inst != nil {
		a, counters = n.definition(inst, sheet), n.abstracts[inst.abstract]
	}
	if a == nil {
		return LossNumberingUndefined, "numId " + strconv.Itoa(id)
	}
	if level < 0 && fromStyle {
		level = styleLevel(inst, a, chain)
	}
	for _, st := range chain {
		if level < 0 {
			level = st.para.ilvl
		}
	}
	if level < 0 {
		level = 0
	}
	if level >= maxLevels || levelOf(inst, a, level) == nil {
		return LossNumberingUndefined, "numId " + strconv.Itoa(id) + " level " + strconv.Itoa(level)
	}
	num, format := advance(inst, counters, a, level)
	num.List = id
	// Wcięcie etykiety (LST-010): akapit, potem poziom numeracji, potem style. Gdy numerację nadaje styl,
	// wcięcie tego stylu i stylów bliższych akapitowi ma pierwszeństwo przed poziomem.
	ind := direct.ind
	if fromStyle {
		for _, st := range chain[:owner+1] {
			ind.fill(st.para.ind)
		}
	}
	ind.fill(levelOf(inst, a, level).ind)
	for _, st := range chain {
		ind.fill(st.para.ind)
	}
	ind.fill(sheet.docPara.ind)
	num.Indent = ind.left + ind.first
	para.Indent = ind.left
	para.Numbering = num
	if format != "" {
		return LossNumberFormatApproximated, format
	}
	return "", ""
}
