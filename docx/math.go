package docx

import (
	"strings"

	"github.com/polestorm/goxmlgo/xmlreader"
)

// MathKind tells what a MathNode is.
type MathKind int

const (
	// MathText is a run of characters: Text, with Script, Style and Normal.
	MathText MathKind = iota + 1
	// MathFraction: Args are the numerator and the denominator; Variant is "" (bar), "skewed", "linear" or
	// "noBar".
	MathFraction
	// MathScript: Args are the base, the subscript and the superscript; an absent script is empty.
	MathScript
	// MathPreScript: Args are the base, the subscript and the superscript written before the base.
	MathPreScript
	// MathRadical: Args are the radicand and the degree; the degree is empty for a square root.
	MathRadical
	// MathNary is an n-ary operator (sum, integral): Char is the operator; Args are the lower limit, the upper
	// limit and the operand; Above tells that the limits stand below and above the operator.
	MathNary
	// MathDelimiters: Args are the parts between the delimiters Begin and End, divided by Separator; an empty
	// string means no delimiter.
	MathDelimiters
	// MathFunction: Args are the name of the function and its argument.
	MathFunction
	// MathAccent: Char is the accent placed over Args[0].
	MathAccent
	// MathBar is a line over (Above) or under Args[0].
	MathBar
	// MathGroupChar is a stretched character (a brace, an arrow) over (Above) or under Args[0]; Char is the
	// character.
	MathGroupChar
	// MathLimit: Args are the base and the text placed over (Above) or under it.
	MathLimit
	// MathMatrix: Rows are the rows of cells.
	MathMatrix
	// MathArray is a column of equations: every row of Rows has one cell. The character & in the text of a row
	// marks an alignment point.
	MathArray
	// MathBox groups Args[0] without drawing anything.
	MathBox
	// MathBorderBox draws a frame around Args[0]; Options lists what differs from a full frame: "hideTop",
	// "hideBottom", "hideLeft", "hideRight", "strikeH", "strikeV", "strikeBLTR", "strikeTLBR".
	MathBorderBox
	// MathPhantom takes the room of Args[0]; Options lists "hidden" (the content is not drawn), "zeroWidth",
	// "zeroAscent", "zeroDescent".
	MathPhantom
)

// MathNode is one element of an equation. Which fields are used depends on Kind.
type MathNode struct {
	Kind MathKind
	// Text holds the characters of a MathText node.
	Text string
	// Script is the alphabet of a MathText node: "", "script", "fraktur", "double-struck", "sans-serif" or
	// "monospace". Style is "" (the default of the character: italic letters), "p" (upright), "b" (bold),
	// "i" (italic) or "bi" (bold italic). Normal marks ordinary text inside the equation.
	Script, Style string
	Normal        bool
	Char          string
	// Begin, End and Separator are the delimiters of a MathDelimiters node.
	Begin, End, Separator string
	Variant               string
	Above                 bool
	Options               []string
	Args                  [][]MathNode
	Rows                  [][][]MathNode
}

// mathReader czyta jeden wzór. Element, którego nie zna, zapamiętuje w unknown: wtedy model nie dostaje drzewa,
// a wzór jest zgłaszany jako strata.
type mathReader struct {
	p       *parser
	text    strings.Builder
	unknown string
}

// mathTransparent to elementy WordprocessingML, których treść we wzorze czytamy tak, jakby ich nie było;
// mathIgnored to znaczniki bez treści wzoru.
var (
	mathTransparent = map[string]bool{"ins": true, "moveTo": true, "hyperlink": true, "smartTag": true, "customXml": true,
		"fldSimple": true, "sdt": true, "sdtContent": true}
	mathIgnored = map[string]bool{"bookmarkStart": true, "bookmarkEnd": true, "proofErr": true, "commentRangeStart": true,
		"commentRangeEnd": true, "permStart": true, "permEnd": true, "sdtPr": true, "sdtEndPr": true, "customXmlPr": true,
		"smartTagPr": true, "del": true, "moveFrom": true, "moveFromRangeStart": true, "moveFromRangeEnd": true,
		"moveToRangeStart": true, "moveToRangeEnd": true, "customXmlInsRangeStart": true, "customXmlInsRangeEnd": true,
		"customXmlDelRangeStart": true, "customXmlDelRangeEnd": true}
)

// mathProps to elementy Office Math, które opisują wygląd (odstępy, łamanie, wyrównanie, rozmiar) i nie są
// stratą (OBJ-022).
var mathProps = map[string]bool{"argPr": true, "ctrlPr": true, "oMathParaPr": true, "mPr": true, "eqArrPr": true,
	"boxPr": true, "sSubPr": true, "sSupPr": true, "sSubSupPr": true, "sPrePr": true, "funcPr": true,
	"limLowPr": true, "limUppPr": true}

// mval zwraca atrybut val elementu Office Math.
func mval(t xmlreader.Token) (string, bool) {
	for _, a := range t.Attrs {
		if a.Name.Local == "val" && (isMath(a.Name) || a.Name.Space == "") {
			return a.Value, true
		}
	}
	return "", false
}

// mon czyta przełącznik Office Math: sam element znaczy „włączone”.
func mon(t xmlreader.Token) bool {
	v, ok := mval(t)
	return !ok || v == "1" || v == "true" || v == "on"
}

// math czyta wzór (m:oMath, m:oMathPara) do drzewa. Gdy wzór ma element, którego czytnik nie zna, drzewa nie ma:
// zostają same znaki, a wzór jest zgłaszany.
func (p *parser) math(t xmlreader.Token) (*Math, error) {
	m := &Math{Display: t.Name.Local == "oMathPara"}
	mr := &mathReader{p: p}
	quiet := p.quiet
	p.quiet = true
	var err error
	if m.Display {
		var lines [][][]MathNode
		var line func(c xmlreader.Token) error
		line = func(c xmlreader.Token) error {
			switch {
			case isMath(c.Name) && c.Name.Local == "oMath":
				nodes, err := mr.nodes()
				lines = append(lines, [][]MathNode{nodes})
				return err
			case isW(c.Name) && mathTransparent[c.Name.Local]:
				return p.each(line)
			}
			return p.skip() // właściwości, podziały wiersza między wzorami, wzory usunięte zmianą śledzoną
		}
		err = p.each(line)
		switch len(lines) {
		case 0:
		case 1:
			m.Nodes = lines[0][0]
		default:
			m.Nodes = []MathNode{{Kind: MathArray, Rows: lines}}
		}
	} else {
		m.Nodes, err = mr.nodes()
	}
	p.quiet = quiet
	m.Text = mr.text.String()
	if mr.unknown != "" {
		m.Nodes = nil
		p.loss(LossMathDropped, t.Line, t.Column, qname(t.Name)+": "+mr.unknown)
	}
	return m, err
}

// nodes czyta treść argumentu wzoru: elementu, którego znacznik otwierający został właśnie przeczytany.
func (mr *mathReader) nodes() ([]MathNode, error) {
	var out []MathNode
	err := mr.p.each(func(t xmlreader.Token) error { return mr.element(t, &out) })
	return out, err
}

// arg czyta argument i wpisuje go na miejsce i w args.
func (mr *mathReader) arg(args [][]MathNode, i int) error {
	nodes, err := mr.nodes()
	args[i] = nodes
	return err
}

func (mr *mathReader) fail(t xmlreader.Token) error {
	if mr.unknown == "" {
		mr.unknown = qname(t.Name)
	}
	return mr.p.skip()
}

// element czyta jeden element treści wzoru i dopisuje jego węzły do out.
func (mr *mathReader) element(t xmlreader.Token, out *[]MathNode) error {
	p := mr.p
	if isW(t.Name) {
		switch {
		case t.Name.Local == "r":
			return mr.run(out, true)
		case mathTransparent[t.Name.Local]:
			return p.each(func(c xmlreader.Token) error { return mr.element(c, out) })
		case mathIgnored[t.Name.Local]:
			return p.skip()
		}
		return mr.fail(t)
	}
	if !isMath(t.Name) {
		return mr.fail(t)
	}
	if mathProps[t.Name.Local] {
		return p.skip()
	}
	n := MathNode{}
	// parts czyta elementy potomne według nazw: argumenty na kolejne miejsca Args, właściwości przez props.
	parts := func(kind MathKind, props string, prop func(c xmlreader.Token) error, names ...string) error {
		n.Kind = kind
		n.Args = make([][]MathNode, len(names))
		err := p.each(func(c xmlreader.Token) error {
			if !isMath(c.Name) {
				return mr.fail(c)
			}
			for i, name := range names {
				if c.Name.Local == name {
					return mr.arg(n.Args, i)
				}
			}
			switch {
			case c.Name.Local == props && prop != nil:
				return p.each(func(pr xmlreader.Token) error {
					if err := prop(pr); err != nil {
						return err
					}
					return p.skip()
				})
			case c.Name.Local == props || mathProps[c.Name.Local]:
				return p.skip()
			}
			return mr.fail(c)
		})
		*out = append(*out, n)
		return err
	}
	option := func(pr xmlreader.Token, names map[string]string) {
		if name, ok := names[pr.Name.Local]; ok && isMath(pr.Name) && mon(pr) {
			n.Options = append(n.Options, name)
		}
	}
	switch t.Name.Local {
	case "r":
		return mr.run(out, false)
	case "oMath": // wzór we wzorze nie ma znaczenia własnego
		return p.each(func(c xmlreader.Token) error { return mr.element(c, out) })
	case "f":
		return parts(MathFraction, "fPr", func(pr xmlreader.Token) error {
			if v, _ := mval(pr); isMath(pr.Name) && pr.Name.Local == "type" {
				n.Variant = map[string]string{"skw": "skewed", "lin": "linear", "noBar": "noBar"}[v]
			}
			return nil
		}, "num", "den")
	case "sSub":
		return parts(MathScript, "sSubPr", nil, "e", "sub")
	case "sSup":
		return parts(MathScript, "sSupPr", nil, "e", "", "sup")
	case "sSubSup":
		return parts(MathScript, "sSubSupPr", nil, "e", "sub", "sup")
	case "sPre":
		return parts(MathPreScript, "sPrePr", nil, "e", "sub", "sup")
	case "rad":
		hide := false
		err := parts(MathRadical, "radPr", func(pr xmlreader.Token) error {
			if isMath(pr.Name) && pr.Name.Local == "degHide" {
				hide = mon(pr)
			}
			return nil
		}, "e", "deg")
		if hide {
			(*out)[len(*out)-1].Args[1] = nil
		}
		return err
	case "nary":
		n.Char = "∫"
		var hideSub, hideSup bool
		loc := ""
		err := parts(MathNary, "naryPr", func(pr xmlreader.Token) error {
			if !isMath(pr.Name) {
				return nil
			}
			switch v, _ := mval(pr); pr.Name.Local {
			case "chr":
				n.Char = v
			case "limLoc":
				loc = v
			case "subHide":
				hideSub = mon(pr)
			case "supHide":
				hideSup = mon(pr)
			}
			return nil
		}, "sub", "sup", "e")
		last := &(*out)[len(*out)-1]
		// Bez zapisu położenia obowiązuje domyślne: przy całkach z boku, przy pozostałych nad i pod znakiem.
		last.Above = loc == "undOvr" || loc == "" && !mathIntegrals[last.Char]
		if hideSub {
			last.Args[0] = nil
		}
		if hideSup {
			last.Args[1] = nil
		}
		return err
	case "d":
		n.Kind, n.Begin, n.End, n.Separator = MathDelimiters, "(", ")", "|"
		err := p.each(func(c xmlreader.Token) error {
			switch {
			case isMath(c.Name) && c.Name.Local == "e":
				nodes, err := mr.nodes()
				n.Args = append(n.Args, nodes)
				return err
			case isMath(c.Name) && c.Name.Local == "dPr":
				return p.each(func(pr xmlreader.Token) error {
					if isMath(pr.Name) {
						switch v, _ := mval(pr); pr.Name.Local {
						case "begChr":
							n.Begin = v
						case "endChr":
							n.End = v
						case "sepChr":
							n.Separator = v
						}
					}
					return p.skip()
				})
			}
			return mr.fail(c)
		})
		*out = append(*out, n)
		return err
	case "func":
		return parts(MathFunction, "funcPr", nil, "fName", "e")
	case "acc":
		n.Char = "̂"
		return parts(MathAccent, "accPr", func(pr xmlreader.Token) error {
			if isMath(pr.Name) && pr.Name.Local == "chr" {
				n.Char, _ = mval(pr)
			}
			return nil
		}, "e")
	case "bar":
		return parts(MathBar, "barPr", func(pr xmlreader.Token) error {
			if v, _ := mval(pr); isMath(pr.Name) && pr.Name.Local == "pos" {
				n.Above = v == "top"
			}
			return nil
		}, "e")
	case "groupChr":
		n.Char = "⏟"
		return parts(MathGroupChar, "groupChrPr", func(pr xmlreader.Token) error {
			if !isMath(pr.Name) {
				return nil
			}
			switch v, _ := mval(pr); pr.Name.Local {
			case "chr":
				n.Char = v
			case "pos":
				n.Above = v == "top"
			}
			return nil
		}, "e")
	case "limLow":
		return parts(MathLimit, "limLowPr", nil, "e", "lim")
	case "limUpp":
		n.Above = true
		return parts(MathLimit, "limUppPr", nil, "e", "lim")
	case "box":
		return parts(MathBox, "boxPr", nil, "e")
	case "borderBox":
		return parts(MathBorderBox, "borderBoxPr", func(pr xmlreader.Token) error {
			option(pr, map[string]string{"hideTop": "hideTop", "hideBot": "hideBottom", "hideLeft": "hideLeft",
				"hideRight": "hideRight", "strikeH": "strikeH", "strikeV": "strikeV", "strikeBLTR": "strikeBLTR",
				"strikeTLBR": "strikeTLBR"})
			return nil
		}, "e")
	case "phant":
		show := true
		err := parts(MathPhantom, "phantPr", func(pr xmlreader.Token) error {
			if isMath(pr.Name) && pr.Name.Local == "show" {
				show = mon(pr)
			}
			option(pr, map[string]string{"zeroWid": "zeroWidth", "zeroAsc": "zeroAscent", "zeroDesc": "zeroDescent"})
			return nil
		}, "e")
		if !show {
			last := &(*out)[len(*out)-1]
			last.Options = append([]string{"hidden"}, last.Options...)
		}
		return err
	case "m", "eqArr":
		n.Kind = MathArray
		if t.Name.Local == "m" {
			n.Kind = MathMatrix
		}
		err := p.each(func(c xmlreader.Token) error {
			switch {
			case !isMath(c.Name):
				return mr.fail(c)
			case mathProps[c.Name.Local]:
				return p.skip()
			case c.Name.Local == "e" && n.Kind == MathArray:
				nodes, err := mr.nodes()
				n.Rows = append(n.Rows, [][]MathNode{nodes})
				return err
			case c.Name.Local == "mr" && n.Kind == MathMatrix:
				var row [][]MathNode
				err := p.each(func(e xmlreader.Token) error {
					if !isMath(e.Name) || e.Name.Local != "e" {
						return mr.fail(e)
					}
					nodes, err := mr.nodes()
					row = append(row, nodes)
					return err
				})
				n.Rows = append(n.Rows, row)
				return err
			}
			return mr.fail(c)
		})
		*out = append(*out, n)
		return err
	}
	return mr.fail(t)
}

// run czyta przebieg wzoru (m:r) albo przebieg zwykłego tekstu we wzorze (w:r). Przebieg usunięty zmianą
// śledzoną jest pomijany: wzór przenosimy po przyjęciu zmian.
func (mr *mathReader) run(out *[]MathNode, plain bool) error {
	p := mr.p
	n := MathNode{Kind: MathText, Normal: plain}
	var b strings.Builder
	deleted := false
	err := p.each(func(t xmlreader.Token) error {
		switch {
		case isMath(t.Name) && t.Name.Local == "rPr":
			return p.each(func(pr xmlreader.Token) error {
				if isMath(pr.Name) {
					switch v, _ := mval(pr); pr.Name.Local {
					case "nor":
						n.Normal = mon(pr)
					case "scr":
						if v != "roman" {
							n.Script = v
						}
					case "sty":
						n.Style = v
					}
				}
				return p.skip()
			})
		case isMath(t.Name) && t.Name.Local == "t":
			s, err := p.text()
			b.WriteString(s)
			return err
		case !isW(t.Name):
			return mr.fail(t)
		}
		switch t.Name.Local {
		case "rPr":
			return p.each(func(pr xmlreader.Token) error {
				if isW(pr.Name) && (pr.Name.Local == "del" || pr.Name.Local == "moveFrom") {
					deleted = true
				}
				return p.skip()
			})
		case "t":
			s, err := p.text()
			b.WriteString(s)
			return err
		case "tab", "br", "cr":
			b.WriteByte(' ')
		case "noBreakHyphen":
			b.WriteByte('-')
		case "sym":
			font, _ := wattr(t, "font")
			code, _ := wattr(t, "char")
			if r := symbolRune(symbolTable(font), hexRune(code)); r != 0 {
				b.WriteRune(r)
			} else {
				return mr.fail(t)
			}
		case "delText", "softHyphen", "lastRenderedPageBreak", "annotationRef":
		default:
			return mr.fail(t)
		}
		return p.skip()
	})
	if deleted || b.Len() == 0 {
		return err
	}
	n.Text = b.String()
	mr.text.WriteString(n.Text)
	*out = append(*out, n)
	return err
}

// hexRune czyta kod znaku zapisany szesnastkowo; zły zapis daje 0.
func hexRune(s string) rune {
	var r rune
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
			r = r<<4 | (c - '0')
		case c >= 'a' && c <= 'f':
			r = r<<4 | (c - 'a' + 10)
		case c >= 'A' && c <= 'F':
			r = r<<4 | (c - 'A' + 10)
		default:
			return 0
		}
		if r > 0x10FFFF {
			return 0
		}
	}
	return r
}
