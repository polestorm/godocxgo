package docx

import (
	"io"
	"strings"

	"github.com/polestorm/godocxgo/internal/opc"
	"github.com/polestorm/goxmlgo/xmlreader"
)

const (
	nsVML        = "urn:schemas-microsoft-com:vml"
	nsOffice     = "urn:schemas-microsoft-com:office:office"
	nsMath       = "http://schemas.openxmlformats.org/officeDocument/2006/math"
	nsMathStrict = "http://purl.oclc.org/ooxml/officeDocument/math"
	nsWPS        = "http://schemas.microsoft.com/office/word/2010/wordprocessingShape"
	nsWPG        = "http://schemas.microsoft.com/office/word/2010/wordprocessingGroup"
	nsWPC        = "http://schemas.microsoft.com/office/word/2010/wordprocessingCanvas"
)

// Loss codes reported for images, drawings and equations.
const (
	// LossImageMissing: a picture names no image, or names a part that the package does not have. Detail is the
	// name of the part, empty when the picture names none.
	LossImageMissing = "image-missing"
	// LossDrawingDropped: a drawing that is neither a picture nor a text box (a shape, a chart, a diagram, ink) is
	// not carried over. Detail is the kind of drawing or the name of its element.
	LossDrawingDropped = "drawing-dropped"
	// LossMathDropped: the structure of an equation is not carried over; inside a paragraph the model keeps its
	// characters as Math. Detail is the name of the element.
	LossMathDropped = "math-dropped"
)

// choiceNamespaces to rozszerzenia, których treść czytnik czyta: gałąź mc:Choice, która wymaga tylko ich, jest
// brana zamiast gałęzi zastępczej (kształt, grupa i kanwa rysunku Worda 2010).
var choiceNamespaces = map[string]bool{nsWPS: true, nsWPG: true, nsWPC: true}

func isMath(n xmlreader.Name) bool {
	return n.Space == nsMath || n.Space == nsMathStrict
}

// relAttr zwraca atrybut z przestrzeni relacji (r:id, r:embed, r:link).
func relAttr(t xmlreader.Token, local string) string {
	for _, a := range t.Attrs {
		if a.Name.Local == local && (a.Name.Space == nsRelAttr || a.Name.Space == nsRelAttrStr) {
			return a.Value
		}
	}
	return ""
}

func plainAttr(t xmlreader.Token, local string) string {
	for _, a := range t.Attrs {
		if a.Name.Local == local && a.Name.Space == "" {
			return a.Value
		}
	}
	return ""
}

// Open returns the content of the resource as stored in the file. The io.ReaderAt given to Read must still be
// usable, and the bytes read count towards Options.MaxTotalSize. The caller closes the reader.
func (r *Resource) Open() (io.ReadCloser, error) {
	rc, err := r.pkg.OpenPart(r.Part)
	if err != nil {
		return nil, convertError(err)
	}
	return rc, nil
}

// resource zwraca zasób dla części pakietu; część wskazana z kilku miejsc daje ten sam zasób.
func (c *content) resource(part opc.Part) *Resource {
	if r, ok := c.resources[part.Name]; ok {
		return r
	}
	r := &Resource{Part: part.Name, ContentType: part.ContentType, Size: part.Size, pkg: c.pkg}
	c.resources[part.Name] = r
	c.doc.Resources = append(c.doc.Resources, r)
	return r
}

// imageSource ustala źródło obrazu z relacji: embed to kopia w pakiecie, link to adres na zewnątrz (nigdy
// niepobierany; relację zewnętrzną zgłasza odczyt pakietu).
func (p *parser) imageSource(img *Image, embed, link string, line, column int) {
	if embed == "" && link == "" {
		p.loss(LossImageMissing, line, column, "")
		return
	}
	for _, id := range []string{embed, link} {
		if id == "" {
			continue
		}
		rel, ok := p.rels[id]
		switch {
		case !ok:
			p.loss(LossRelationshipMissing, line, column, id)
		case rel.External:
			img.URL = rel.Target
		default:
			if part, exists := p.content.pkg.Part(rel.TargetPart); exists {
				img.Resource = p.content.resource(part)
			} else {
				p.loss(LossImageMissing, line, column, rel.TargetPart)
			}
		}
	}
}

// drawingProps to opis obiektu rysunku z elementu, który go nazywa (wp:docPr, pic:cNvPr, wps:cNvPr).
type drawingProps struct {
	name, title, descr string
	link               *Link
	floating, object   bool
}

// nonVisual czyta nazwę, tytuł i tekst alternatywny oraz odnośnik obiektu; wartości już ustawione zostają.
func (p *parser) nonVisual(t xmlreader.Token, d *drawingProps) error {
	for dst, name := range map[*string]string{&d.name: "name", &d.title: "title", &d.descr: "descr"} {
		if *dst == "" {
			*dst = plainAttr(t, name)
		}
	}
	return p.each(func(t xmlreader.Token) error {
		if t.Name.Local == "hlinkClick" && d.link == nil {
			if rel, ok := p.rels[relAttr(t, "id")]; ok && rel.Target != "" {
				d.link = &Link{URL: rel.Target, Tooltip: plainAttr(t, "tooltip")}
			}
		}
		return p.skip()
	})
}

// emit dokłada obiekt rysunku do akapitu, w odnośniku, jeśli obiekt go ma.
func (p *parser) emit(in Inline, d drawingProps) {
	if d.link != nil {
		link := *d.link
		link.Inlines = []Inline{in}
		in = &link
	}
	p.add(in)
}

// drawing czyta w:drawing: obiekt w wierszu (wp:inline) albo zakotwiczony (wp:anchor). Położenie, rozmiar,
// opływanie i efekty to wygląd i są pomijane. Wewnątrz rysunku elementy rozpoznajemy po nazwie lokalnej: schemat
// DrawingML nie miesza tu przestrzeni nazw, a odmiana Strict ma te same nazwy w innych przestrzeniach.
func (p *parser) drawing(object bool) error {
	quiet := p.quiet
	p.quiet = true
	defer func() { p.quiet = quiet }()
	return p.each(func(t xmlreader.Token) error {
		if t.Name.Local != "inline" && t.Name.Local != "anchor" {
			return p.unsupported(t)
		}
		d := drawingProps{floating: t.Name.Local == "anchor", object: object}
		return p.each(func(t xmlreader.Token) error {
			switch t.Name.Local {
			case "docPr":
				return p.nonVisual(t, &d)
			case "graphic":
				return p.graphic(d)
			}
			return p.skip()
		})
	})
}

// graphic czyta a:graphic: obiekty w a:graphicData.
func (p *parser) graphic(d drawingProps) error {
	return p.each(func(t xmlreader.Token) error {
		if t.Name.Local != "graphicData" {
			return p.skip()
		}
		return p.each(func(t xmlreader.Token) error { return p.graphicObject(t, d) })
	})
}

// graphicObject czyta jeden obiekt rysunku: obraz i pole tekstowe trafiają do modelu, grupa i kanwa oddają swoje
// obiekty po kolei, reszta (kształt bez tekstu, wykres, diagram, pismo odręczne) jest zgłaszana.
func (p *parser) graphicObject(t xmlreader.Token, d drawingProps) error {
	kind := ""
	switch t.Name.Local {
	case "pic":
		return p.picture(t, d)
	case "wsp":
		return p.wordShape(t, d)
	case "wgp", "grpSp", "wpc", "lockedCanvas":
		inner := drawingProps{floating: d.floating, object: d.object}
		return p.each(func(t xmlreader.Token) error {
			switch t.Name.Local {
			case "pic", "wsp", "wgp", "grpSp", "graphicFrame", "sp", "cxnSp", "contentPart":
				return p.graphicObject(t, inner)
			}
			return p.skip()
		})
	case "graphicFrame":
		return p.each(func(t xmlreader.Token) error {
			if t.Name.Local == "graphic" {
				return p.graphic(d)
			}
			return p.skip()
		})
	case "chart":
		kind = "chart"
	case "relIds":
		kind = "diagram"
	case "contentPart":
		kind = "ink"
	case "sp", "cxnSp":
		kind = "shape"
	default:
		kind = qname(t.Name)
	}
	p.loss(LossDrawingDropped, t.Line, t.Column, kind)
	return p.skip()
}

// picture czyta pic:pic: opis z pic:cNvPr (gdy nie dał go wp:docPr) i obraz z a:blip.
func (p *parser) picture(t xmlreader.Token, d drawingProps) error {
	line, column := t.Line, t.Column
	embed, link := "", ""
	err := p.each(func(t xmlreader.Token) error {
		switch t.Name.Local {
		case "nvPicPr":
			return p.each(func(t xmlreader.Token) error {
				if t.Name.Local == "cNvPr" {
					return p.nonVisual(t, &d)
				}
				return p.skip()
			})
		case "blipFill":
			return p.each(func(t xmlreader.Token) error {
				if t.Name.Local == "blip" {
					embed, link = relAttr(t, "embed"), relAttr(t, "link")
				}
				return p.skip()
			})
		}
		return p.skip()
	})
	img := &Image{Name: d.name, Title: d.title, Description: d.descr, Floating: d.floating, Object: d.object}
	p.imageSource(img, embed, link, line, column)
	p.emit(img, d)
	return err
}

// wordShape czyta wps:wsp: kształt z tekstem jest polem tekstowym; kształt bez tekstu jest zgłaszany. Kształt,
// który tylko kontynuuje tekst innego pola (wps:linkedTxbx), nie ma własnej treści.
func (p *parser) wordShape(t xmlreader.Token, d drawingProps) error {
	line, column := t.Line, t.Column
	found := false
	err := p.each(func(t xmlreader.Token) error {
		switch t.Name.Local {
		case "cNvPr":
			return p.nonVisual(t, &d)
		case "linkedTxbx":
			found = true
		case "txbx":
			return p.each(func(t xmlreader.Token) error {
				if !isW(t.Name) || t.Name.Local != "txbxContent" {
					return p.skip()
				}
				found = true
				return p.textBox(d)
			})
		}
		return p.skip()
	})
	if !found {
		p.loss(LossDrawingDropped, line, column, "shape")
	}
	return err
}

// textBox czyta w:txbxContent: treść blokową pola tekstowego. Stan akapitu, w którym pole jest zakotwiczone
// (kontenery, pola, zakładki oczekujące), nie przechodzi do pola ani z powrotem.
func (p *parser) textBox(d drawingProps) error {
	stack, fields, pending, style, quiet := p.stack, p.fields, p.pending, p.paraStyle, p.quiet
	p.stack, p.fields, p.pending, p.quiet = nil, nil, nil, false
	box := &TextBox{Name: d.name, Title: d.title, Description: d.descr, Floating: d.floating}
	err := p.each(func(t xmlreader.Token) error {
		return p.block(t, func(b Block) { box.Blocks = append(box.Blocks, b) })
	})
	p.stack, p.fields, p.pending, p.paraStyle, p.quiet = stack, fields, pending, style, quiet
	p.emit(box, d)
	return err
}

// vmlShapes to elementy VML, które są kształtami; v:shapetype to definicja bez treści.
var vmlShapes = map[string]bool{
	"shape": true, "group": true, "rect": true, "roundrect": true, "line": true, "polyline": true, "oval": true,
	"arc": true, "curve": true, "image": true,
}

// pict czyta w:pict albo w:object: rysunek VML albo DrawingML. W w:object obraz jest podglądem obiektu
// osadzonego; sam obiekt (o:OLEObject, w:objectEmbed, w:objectLink, w:control) zgłasza odczyt pakietu jako
// embedded-object-dropped albo external-relationship, więc tutaj jest pomijany.
func (p *parser) pict(object bool) error {
	return p.each(func(t xmlreader.Token) error {
		switch {
		case isW(t.Name) && t.Name.Local == "drawing":
			return p.drawing(object)
		case isW(t.Name) && (t.Name.Local == "control" || t.Name.Local == "objectEmbed" || t.Name.Local == "objectLink"):
			return p.skip()
		case t.Name.Space == nsOffice:
			return p.skip()
		case t.Name.Space == nsVML && t.Name.Local == "shapetype":
			return p.skip()
		case t.Name.Space == nsVML && vmlShapes[t.Name.Local]:
			return p.vmlShape(t, object)
		}
		return p.unsupported(t)
	})
}

// vmlShape czyta kształt VML: obraz (v:imagedata) i pole tekstowe (v:textbox z w:txbxContent) trafiają do
// modelu, grupa oddaje swoje kształty, a kształt bez jednego i drugiego jest zgłaszany.
func (p *parser) vmlShape(t xmlreader.Token, object bool) error {
	name, line, column := qname(t.Name), t.Line, t.Column
	group := t.Name.Local == "group"
	d := drawingProps{descr: plainAttr(t, "alt"), object: object,
		floating: strings.Contains(strings.ReplaceAll(plainAttr(t, "style"), " ", ""), "position:absolute")}
	found := false
	err := p.each(func(t xmlreader.Token) error {
		if t.Name.Space != nsVML {
			return p.skip()
		}
		switch {
		case t.Name.Local == "imagedata":
			found = true
			img := &Image{Description: d.descr, Floating: d.floating, Object: object}
			embed := relAttr(t, "id")
			if embed == "" {
				embed = relAttr(t, "pict")
			}
			p.imageSource(img, embed, relAttr(t, "href"), t.Line, t.Column)
			p.add(img)
		case t.Name.Local == "textbox":
			return p.each(func(t xmlreader.Token) error {
				if !isW(t.Name) || t.Name.Local != "txbxContent" {
					return p.skip()
				}
				found = true
				return p.textBox(d)
			})
		case group && t.Name.Local != "shapetype" && vmlShapes[t.Name.Local]:
			return p.vmlShape(t, object)
		}
		return p.skip()
	})
	if !found && !group {
		p.loss(LossDrawingDropped, line, column, name)
	}
	return err
}

// math czyta wzór (m:oMath, m:oMathPara): budowa wzoru nie jest przenoszona i jest zgłaszana; zwraca same znaki
// wzoru w kolejności zapisu.
func (p *parser) math(t xmlreader.Token) (*Math, error) {
	p.loss(LossMathDropped, t.Line, t.Column, qname(t.Name))
	m := &Math{Display: t.Name.Local == "oMathPara"}
	var b strings.Builder
	var walk func(t xmlreader.Token) error
	walk = func(t xmlreader.Token) error {
		if isMath(t.Name) && t.Name.Local == "t" {
			s, err := p.text()
			b.WriteString(s)
			return err
		}
		return p.each(walk)
	}
	quiet := p.quiet
	p.quiet = true
	err := p.each(walk)
	p.quiet = quiet
	m.Text = b.String()
	return m, err
}
