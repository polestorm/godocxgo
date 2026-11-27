package docx

import (
	"github.com/polestorm/goxmlgo/xmlreader"
)

// block czyta jeden element treści blokowej (w:body, komórka tabeli) i oddaje powstały blok przez add.
func (p *parser) block(t xmlreader.Token, add func(Block)) error {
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
	case "bookmarkStart":
		if name, ok := wattr(t, "name"); ok {
			p.pending = append(p.pending, &Bookmark{Name: name})
		}
		return p.skip()
	case "bookmarkEnd", "proofErr":
		return p.skip()
	}
	if rangeMarkers[t.Name.Local] {
		return p.skip()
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
	err := p.each(func(t xmlreader.Token) error {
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
			tbl.Rows = append(tbl.Rows, row)
			if width > tbl.Columns {
				tbl.Columns = width
			}
			return nil
		case "bookmarkStart":
			if name, ok := wattr(t, "name"); ok {
				p.pending = append(p.pending, &Bookmark{Name: name})
			}
			return p.skip()
		case "bookmarkEnd", "proofErr":
			return p.skip()
		}
		if rangeMarkers[t.Name.Local] {
			return p.skip()
		}
		return p.unsupported(t)
	})
	if grid > tbl.Columns {
		tbl.Columns = grid
	}
	return tbl, err
}

// row czyta w:tr; zwraca wiersz i liczbę kolumn siatki, które zajmuje. merges przenosi między wierszami komórki
// otwarte na scalenie pionowe.
func (p *parser) row(merges map[int]*Cell) (*Row, int, error) {
	row := &Row{}
	column, after := 0, 0
	continued := map[int]*Cell{}
	err := p.each(func(t xmlreader.Token) error {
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
						if n, ok := number(wval(t)); ok && n > 0 && len(row.Cells) == 0 {
							row.GridBefore, column = n, n
						}
						return p.skip()
					case "ins", "del":
						row.Revision = revision(t)
						return p.skip()
					case "gridAfter":
						if n, ok := number(wval(t)); ok && n > 0 {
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
			cell.Column = column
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
		case "bookmarkStart":
			if name, ok := wattr(t, "name"); ok {
				p.pending = append(p.pending, &Bookmark{Name: name})
			}
			return p.skip()
		case "bookmarkEnd", "proofErr":
			return p.skip()
		}
		if rangeMarkers[t.Name.Local] {
			return p.skip()
		}
		return p.unsupported(t)
	})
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
						if n, ok := number(wval(t)); ok && n > 1 {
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
