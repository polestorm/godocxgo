package docx

import (
	"github.com/polestorm/goxmlgo/xmlreader"
)

const (
	relHeader = relPrefix + "header"
	relFooter = relPrefix + "footer"
)

// section czyta w:sectPr: rodzaj podziału, stronę tytułową oraz nagłówki i stopki z części, na które wskazuje.
// Układ strony (rozmiar, marginesy, kolumny, numeracja stron i przypisów) jest pomijany.
func (p *parser) section() (*Section, error) {
	sec := &Section{}
	err := p.each(func(t xmlreader.Token) error {
		if !isW(t.Name) {
			return p.unsupported(t)
		}
		switch t.Name.Local {
		case "type":
			sec.Break = wval(t)
		case "titlePg":
			sec.TitlePage = onOff(t) == on
		case "headerReference", "footerReference":
			hf := &HeaderFooter{Kind: wval(t)}
			if v, ok := wattr(t, "type"); ok {
				hf.Kind = v
			}
			id := ""
			for _, a := range t.Attrs {
				if a.Name.Local == "id" && (a.Name.Space == nsRelAttr || a.Name.Space == nsRelAttrStr) {
					id = a.Value
				}
			}
			footer := t.Name.Local == "footerReference"
			line, column := t.Line, t.Column
			if err := p.skip(); err != nil {
				return err
			}
			rel, ok := p.rels[id]
			if _, exists := p.content.pkg.Part(rel.TargetPart); !ok || rel.External || !exists {
				p.loss(LossRelationshipMissing, line, column, id)
				return nil
			}
			blocks, err := p.content.headerFooter(rel.TargetPart)
			if err != nil {
				return err
			}
			hf.Part, hf.Blocks = rel.TargetPart, blocks
			if footer {
				sec.Footers = append(sec.Footers, hf)
			} else {
				sec.Headers = append(sec.Headers, hf)
			}
			return nil
		case "sectPrChange":
			return p.propertyChange(t)
		default:
			if !sectionPresentation[t.Name.Local] {
				return p.unsupported(t)
			}
		}
		return p.skip()
	})
	p.content.doc.Sections = append(p.content.doc.Sections, sec)
	return sec, err
}

// headerFooter czyta część nagłówka albo stopki; część wskazana przez kilka sekcji jest czytana raz.
func (c *content) headerFooter(part string) ([]Block, error) {
	if blocks, ok := c.headers[part]; ok {
		return blocks, nil
	}
	c.headers[part] = nil // część, która odsyła sama do siebie, nie jest czytana drugi raz
	p, done, err := c.open(part, &c.headerLosses)
	if err != nil {
		return nil, err
	}
	defer done()
	var blocks []Block
	err = p.each(func(t xmlreader.Token) error {
		return p.block(t, func(b Block) { blocks = append(blocks, b) })
	})
	c.headers[part] = blocks
	return blocks, err
}
