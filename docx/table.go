package docx

import (
	"errors"
	"strconv"
	"strings"

	"github.com/polestorm/goxmlgo/xmlreader"
)

// block czyta jeden element treści blokowej (w:body, komórka tabeli) i oddaje powstały blok przez add.
func (p *parser) block(t xmlreader.Token, add func(Block)) error {
	if isMath(t.Name) && (t.Name.Local == "oMath" || t.Name.Local == "oMathPara") {
		// Wzór między blokami dostaje własny akapit w stylu domyślnym.
		m, err := p.math(t)
		if err == nil {
			para := &Paragraph{Inlines: []Inline{m}}
			p.styles.paragraph(para, newParaProps())
			add(para)
		}
		return err
	}
	if !isW(t.Name) {
		return p.unsupported(t)
	}
	switch t.Name.Local {
	case "p":
		para, err := p.paragraph(t)
		if err == nil {
			add(para)
		}
		return err
	case "tbl":
		tbl, err := p.table(t)
		if err == nil {
			add(tbl)
		}
		return err
	case "sdt":
		cb := &ControlBlock{}
		err := p.sdt(&cb.ContentControl, func(t xmlreader.Token) error {
			return p.block(t, func(b Block) { cb.Blocks = append(cb.Blocks, b) })
		})
		if err == nil {
			add(cb)
		}
		return err
	case "customXml":
		return p.transparent(func(t xmlreader.Token) error { return p.block(t, add) })
	}
	return p.marker(t)
}

// marker czyta element, który może stać między blokami, wierszami i komórkami, a nie jest treścią: zakładkę
// (trafia do następnego akapitu), znaczniki zakresów; inny element zgłasza.
func (p *parser) marker(t xmlreader.Token) error {
	if isW(t.Name) {
		switch {
		case t.Name.Local == "bookmarkStart":
			if name, ok := wattr(t, "name"); ok {
				p.pending = append(p.pending, &Bookmark{Name: name})
			}
			return p.skip()
		case t.Name.Local == "commentRangeStart" || t.Name.Local == "commentRangeEnd":
			if m := p.commentMark(t); m != nil {
				p.pending = append(p.pending, m)
			}
			return p.skip()
		case t.Name.Local == "bookmarkEnd" || t.Name.Local == "proofErr" || t.Name.Local == "permStart" || t.Name.Local == "permEnd" || rangeMarkers[t.Name.Local]:
			return p.skip()
		}
	}
	return p.unsupported(t)
}

// presentation czyta element właściwości, z którego model nie bierze nic: elementy z listy wyglądu pomija, inne
// (zmiany śledzone, elementy spoza schematu) zgłasza.
func (p *parser) presentation(t xmlreader.Token) error {
	if isW(t.Name) && tablePresentation[t.Name.Local] {
		return p.skip()
	}
	if isW(t.Name) && propertyChanges[t.Name.Local] {
		return p.propertyChange(t)
	}
	return p.unsupported(t)
}

// table czyta w:tbl.
func (p *parser) table(t xmlreader.Token) (*Table, error) {
	tbl := &Table{Source: Position{Part: p.part, Line: t.Line, Column: t.Column}}
	merges := map[int]*Cell{} // kolumna siatki → komórka, którą scalenie pionowe może przedłużyć w następnym wierszu
	grid := 0
	var child func(controls []*ContentControl) func(t xmlreader.Token) error
	child = func(controls []*ContentControl) func(t xmlreader.Token) error {
		return func(t xmlreader.Token) error {
			if !isW(t.Name) {
				return p.unsupported(t)
			}
			switch t.Name.Local {
			case "tblPr":
				return p.each(func(t xmlreader.Token) error {
					if isW(t.Name) {
						switch t.Name.Local {
						case "tblStyle":
							tbl.Style = wval(t)
							if st := p.styles.byID[tbl.Style]; st != nil {
								tbl.StyleName = st.name
							}
							return p.skip()
						case "tblCaption":
							tbl.Title = wval(t)
							return p.skip()
						case "tblDescription":
							tbl.Description = wval(t)
							return p.skip()
						}
					}
					return p.presentation(t)
				})
			case "tblGrid":
				return p.each(func(t xmlreader.Token) error {
					if isW(t.Name) && t.Name.Local == "gridCol" {
						grid++
						return p.skip()
					}
					return p.presentation(t)
				})
			case "tr":
				row, width, err := p.row(merges)
				if err != nil {
					return err
				}
				row.Controls = controls
				tbl.Rows = append(tbl.Rows, row)
				if width > tbl.Columns {
					tbl.Columns = width
				}
				return nil
			case "sdt":
				// kontrolka wokół wierszy: wiersze trafiają do tabeli z odesłaniem do kontrolki
				c := &ContentControl{}
				return p.sdt(c, child(append(controls[:len(controls):len(controls)], c)))
			case "customXml":
				return p.transparent(child(controls))
			}
			return p.marker(t)
		}
	}
	err := p.each(child(nil))
	if grid > tbl.Columns {
		tbl.Columns = grid
	}
	return tbl, err
}

// maxGridColumns to największa liczba kolumn siatki, jaką może podać jeden atrybut (w:gridSpan, w:gridBefore,
// w:gridAfter). Word pozwala na 63 kolumny w tabeli; wartość ponad limit jest błędem pliku i bez limitu jeden
// atrybut kazałby odbiorcy modelu przejść po miliardach kolumn, których w pliku nie ma.
const maxGridColumns = 1024

// gridCount czyta liczbę kolumn siatki z w:val; wartość ponad maxGridColumns zgłasza i zwraca zero, jak dla
// wartości, która nie jest liczbą.
func (p *parser) gridCount(t xmlreader.Token) int {
	v := strings.TrimSpace(wval(t))
	n, err := strconv.Atoi(v)
	switch {
	case err == nil && n >= 0 && n <= maxGridColumns:
		return n
	case err == nil && n > maxGridColumns, errors.Is(err, strconv.ErrRange) && !strings.HasPrefix(v, "-"):
		p.loss(LossUnsupportedElement, t.Line, t.Column, qname(t.Name)+" "+v)
	}
	return 0
}

// row czyta w:tr; zwraca wiersz i liczbę kolumn siatki, które zajmuje. merges przenosi między wierszami komórki
// otwarte na scalenie pionowe.
func (p *parser) row(merges map[int]*Cell) (*Row, int, error) {
	row := &Row{}
	column, after := 0, 0
	continued := map[int]*Cell{}
	var child func(controls []*ContentControl) func(t xmlreader.Token) error
	child = func(controls []*ContentControl) func(t xmlreader.Token) error {
		return func(t xmlreader.Token) error {
			if !isW(t.Name) {
				return p.unsupported(t)
			}
			switch t.Name.Local {
			case "trPr":
				return p.each(func(t xmlreader.Token) error {
					if isW(t.Name) {
						switch t.Name.Local {
						case "tblHeader":
							row.Header = onOff(t) == on
							return p.skip()
						case "gridBefore":
							if n := p.gridCount(t); n > 0 && len(row.Cells) == 0 {
								row.GridBefore, column = n, n
							}
							return p.skip()
						case "ins", "del":
							row.Revision = revision(t)
							return p.skip()
						case "gridAfter":
							if n := p.gridCount(t); n > 0 {
								after = n
							}
							return p.skip()
						}
					}
					return p.presentation(t)
				})
			case "tblPrEx":
				return p.each(p.presentation)
			case "tc":
				cell, vmerge, err := p.cell()
				if err != nil {
					return err
				}
				cell.Column, cell.Controls = column, controls
				switch start := merges[column]; {
				case vmerge == "continue" && start != nil && start.ColSpan == cell.ColSpan:
					start.RowSpan++
					cell.MergedAbove = true
					continued[column] = start
				case vmerge != "":
					continued[column] = cell // początek scalenia albo kontynuacja bez początku, która sama je zaczyna
				}
				if column < 1<<30 {
					column += cell.ColSpan
				}
				row.Cells = append(row.Cells, cell)
				return nil
			case "sdt":
				// kontrolka wokół komórek
				c := &ContentControl{}
				return p.sdt(c, child(append(controls[:len(controls):len(controls)], c)))
			case "customXml":
				return p.transparent(child(controls))
			}
			return p.marker(t)
		}
	}
	err := p.each(child(nil))
	for k := range merges {
		delete(merges, k)
	}
	for k, c := range continued {
		merges[k] = c
	}
	return row, column + after, err
}

// cell czyta w:tc; vmerge to "restart", "continue" albo "" dla komórki bez scalenia pionowego.
func (p *parser) cell() (*Cell, string, error) {
	cell := &Cell{ColSpan: 1, RowSpan: 1}
	vmerge := ""
	err := p.each(func(t xmlreader.Token) error {
		if isW(t.Name) && t.Name.Local == "tcPr" {
			return p.each(func(t xmlreader.Token) error {
				if isW(t.Name) {
					switch t.Name.Local {
					case "gridSpan":
						if n := p.gridCount(t); n > 1 {
							cell.ColSpan = n
						}
						return p.skip()
					case "cellIns", "cellDel":
						cell.Revision = revision(t)
						return p.skip()
					case "vMerge":
						if vmerge = wval(t); vmerge != "restart" {
							vmerge = "continue"
						}
						return p.skip()
					}
				}
				return p.presentation(t)
			})
		}
		return p.block(t, func(b Block) { cell.Blocks = append(cell.Blocks, b) })
	})
	return cell, vmerge, err
}
