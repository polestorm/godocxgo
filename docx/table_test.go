package docx

import (
	"strings"
	"testing"
)

// tc buduje komórkę z jednym akapitem; props to zawartość w:tcPr.
func tc(props, text string) string {
	s := `<w:tc>`
	if props != "" {
		s += `<w:tcPr>` + props + `</w:tcPr>`
	}
	return s + `<w:p><w:r><w:t>` + text + `</w:t></w:r></w:p></w:tc>`
}

func tr(props string, cells ...string) string {
	s := `<w:tr>`
	if props != "" {
		s += `<w:trPr>` + props + `</w:trPr>`
	}
	return s + strings.Join(cells, "") + `</w:tr>`
}

// REQ: TBL-001 TBL-002 TBL-004
func TestTable(t *testing.T) {
	got, losses := body(t, `<w:p><w:r><w:t>przed</w:t></w:r></w:p><w:tbl><w:tblPr><w:tblStyle w:val="Siatka"/><w:tblW w:w="0" w:type="auto"/>`+
		`<w:tblCaption w:val="Zapisy"/><w:tblDescription w:val="Wykaz zapisów"/></w:tblPr><w:tblGrid><w:gridCol w:w="100"/><w:gridCol w:w="100"/></w:tblGrid>`+
		tr(`<w:tblHeader/>`, tc("", "A"), tc("", "B"))+tr(`<w:tblHeader w:val="0"/>`, tc("", "1"), `<w:tc><w:p/><w:p><w:r><w:t>2</w:t></w:r></w:p></w:tc>`)+
		`</w:tbl><w:p><w:r><w:t>po</w:t></w:r></w:p>`,
		`<w:style w:type="table" w:styleId="Siatka"><w:name w:val="Table Grid"/></w:style>`, "")
	check(t, "bloki", got, `p
  text "przed"
table cols=2 style=Siatka name="Table Grid" title="Zapisy" description="Wykaz zapisów"
  row header
    cell col=0
      p
        text "A"
    cell col=1
      p
        text "B"
  row
    cell col=0
      p
        text "1"
    cell col=1
      p
      p
        text "2"
p
  text "po"`)
	if len(losses) != 0 {
		t.Errorf("straty: %s", lossCodesOf(losses))
	}
}

// TestTableMerges: scalenia poziome przez w:gridSpan, pionowe przez w:vMerge, wiersze z pustymi kolumnami siatki.
// REQ: TBL-003 TBL-004
func TestTableMerges(t *testing.T) {
	doc, losses, err := read(buildDoc(`<w:tbl><w:tblGrid><w:gridCol/><w:gridCol/><w:gridCol/></w:tblGrid>`+
		tr("", tc(`<w:gridSpan w:val="2"/>`, "a"), tc(`<w:vMerge w:val="restart"/>`, "b"))+
		tr("", tc(`<w:vMerge w:val="restart"/>`, "c"), tc("", "d"), tc(`<w:vMerge/>`, ""))+
		tr("", tc(`<w:vMerge w:val="continue"/>`, ""), tc(`<w:vMerge/>`, "e"), tc(`<w:vMerge/>`, ""))+
		tr("", tc(`<w:gridSpan w:val="2"/><w:vMerge/>`, "f"), tc("", "g"))+
		tr(`<w:gridBefore w:val="1"/><w:gridAfter w:val="2"/>`, tc("", "h"))+
		tr("", tc(`<w:gridSpan w:val="0"/>`, "i"), tc(`<w:gridSpan w:val="x"/>`, "j"))+`</w:tbl>`, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	tbl := doc.Body[0].(*Table)
	for _, r := range tbl.Rows {
		var cells []string
		for _, c := range r.Cells {
			s := c.Blocks[0].(*Paragraph).Text() + "@" + itoa(c.Column) + " " + itoa(c.ColSpan) + "x" + itoa(c.RowSpan)
			if c.MergedAbove {
				s += " merged"
			}
			cells = append(cells, s)
		}
		rows = append(rows, strings.Join(cells, ", "))
	}
	check(t, "komórki", strings.Join(rows, "\n"), `a@0 2x1, b@2 1x3
c@0 1x2, d@1 1x1, @2 1x1 merged
@0 1x1 merged, e@1 1x1, @2 1x1 merged
f@0 2x1, g@2 1x1
h@1 1x1
i@0 1x1, j@1 1x1`)
	if tbl.Columns != 4 || tbl.Rows[4].GridBefore != 1 {
		t.Errorf("kolumny %d, przed %d", tbl.Columns, tbl.Rows[4].GridBefore)
	}
	if len(losses) != 0 {
		t.Errorf("straty: %s", lossCodesOf(losses))
	}
}

// TestTableContent: tabela w komórce, numeracja liczona przez komórki w kolejności dokumentu, zakładka między
// wierszami, właściwości wyglądu pomijane, zmiany śledzone i scalenie w:hMerge zgłaszane z miejscem.
// REQ: TBL-001 TBL-005 TBL-006 LST-003
func TestTableContent(t *testing.T) {
	doc, losses, err := read(numberingProbe{numbering: threeLevels + num("1", "0", ""),
		body: li("1", "0", "p1") + `<w:tbl><w:tblPr><w:tblW w:w="0"/><w:jc w:val="center"/><w:tblBorders><w:top w:val="single"/><w:insideH w:val="single"/></w:tblBorders>` +
			`<w:tblLayout w:type="fixed"/><w:tblCellMar><w:left w:w="1"/></w:tblCellMar><w:tblLook w:val="04A0"/><w:tblPrChange w:id="1"/></w:tblPr>` +
			`<w:tblGrid><w:gridCol/><w:tblGridChange w:id="2"/></w:tblGrid>` +
			`<w:tr><w:tblPrEx><w:tblBorders><w:top w:val="nil"/></w:tblBorders></w:tblPrEx><w:trPr><w:cantSplit/><w:trHeight w:val="10"/><w:ins w:id="3"/></w:trPr>` +
			`<w:tc><w:tcPr><w:tcW w:w="1"/><w:tcBorders><w:tl2br w:val="single"/></w:tcBorders><w:shd w:val="clear"/><w:vAlign w:val="center"/><w:hMerge w:val="restart"/><w:cellIns w:id="4"/></w:tcPr>` +
			li("1", "0", "p2") + `<w:tbl><w:tr><w:tc>` + li("1", "1", "p3") + `</w:tc></w:tr></w:tbl><w:p/></w:tc></w:tr>` +
			`<w:bookmarkStart w:id="1" w:name="zak"/><w:bookmarkEnd w:id="1"/><w:tr><w:tc>` + li("1", "0", "p4") + `</w:tc><w:sdt/></w:tr></w:tbl>` + li("1", "0", "p5")}.document())
	if err != nil {
		t.Fatal(err)
	}
	check(t, "etykiety", labels(doc), "1.|2.|2.1.|-|3.|4.")
	inner := doc.Body[1].(*Table).Rows[0].Cells[0].Blocks[1].(*Table)
	if inner.Columns != 1 || inner.Rows[0].Cells[0].Blocks[0].(*Paragraph).Text() != "p3" {
		t.Errorf("tabela w komórce: %+v", inner)
	}
	if b, ok := doc.Body[1].(*Table).Rows[1].Cells[0].Blocks[0].(*Paragraph).Inlines[0].(*Bookmark); !ok || b.Name != "zak" {
		t.Errorf("zakładka między wierszami nie trafiła do następnego akapitu")
	}
	check(t, "straty", lossCodesOf(losses), "unsupported-element w:tblPrChange; unsupported-element w:tblGridChange; unsupported-element w:ins; "+
		"unsupported-element w:hMerge; unsupported-element w:cellIns; unsupported-element w:sdt")
	if l := losses[3]; l.Path != "/w:document[1]/w:body[1]/w:tbl[1]/w:tr[1]/w:tc[1]/w:tcPr[1]/w:hMerge[1]" || l.Line == 0 {
		t.Errorf("miejsce straty: %+v", l)
	}
}
