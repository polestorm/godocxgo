package mdwriter

import (
	"sort"
	"strconv"
	"strings"

	"github.com/polestorm/godocxgo/docx"
)

// maxTableColumns to największa szerokość tabeli zapisywanej w Markdown; Word pozwala na 63 kolumny.
const maxTableColumns = 256

// table zapisuje tabelę jako tabelę GFM (MD-014): pierwszy wiersz jest wierszem nagłówka, bo składnia go wymaga,
// każdy wiersz ma tyle komórek, ile kolumn ma siatka tabeli. Komórka scalona ma treść w pierwszej komórce,
// a pozostałe, które zajmuje, są puste. To, czego siatka nie odda, jest zgłaszane raz na tabelę.
func (w *writer) table(t *docx.Table) {
	// Szerokość siatki liczona bez budowania wierszy: model może pochodzić od wywołującego, a tabela szersza niż
	// maxTableColumns nie jest zapisywana (MD-022), bo każdy wiersz kosztowałby tyle znaków, ile siatka ma kolumn.
	columns := t.Columns
	for _, r := range t.Rows {
		width := r.GridBefore
		for _, c := range r.Cells {
			width = max(width, c.Column) + max(c.ColSpan, 1)
			if width > maxTableColumns {
				break
			}
		}
		columns = max(columns, width)
	}
	if columns > maxTableColumns {
		w.at = t.Source
		w.loss(LossTableOmitted, "more than "+strconv.Itoa(maxTableColumns)+" columns")
		return
	}
	mark, notes := len(w.losses), len(w.notes)
	content := map[string]bool{} // czego nie oddały komórki: "paragraphs", "list", "heading", "line break"
	merged, nested, revised := false, false, false
	var controls []*docx.ContentControl
	var rows [][]string
	for _, r := range t.Rows {
		if r.Revision != nil {
			revised = true
			if r.Revision.Kind == docx.Deleted || r.Revision.Kind == docx.MovedFrom {
				continue // wiersz usunięty zmianą śledzoną: zapis po przyjęciu zmian
			}
		}
		controls = append(controls, r.Controls...)
		row := make([]string, 0, t.Columns)
		for i := 0; i < r.GridBefore; i++ {
			row = append(row, "")
		}
		for _, c := range r.Cells {
			for len(row) < c.Column {
				row = append(row, "")
			}
			if c.ColSpan > 1 || c.RowSpan > 1 || c.MergedAbove {
				merged = true
			}
			controls = append(controls, c.Controls...)
			row = append(row, w.cell(c.Blocks, content, &nested))
			for i := 1; i < c.ColSpan; i++ {
				row = append(row, "")
			}
		}
		rows = append(rows, row)
	}
	for _, row := range rows {
		columns = max(columns, len(row))
	}
	if len(rows) == 0 || columns == 0 {
		return
	}
	w.at = t.Source
	var reasons []string
	if len(content) > 0 {
		reasons = append(reasons, "block content")
	}
	if merged {
		reasons = append(reasons, "merged cells")
	}
	if nested {
		reasons = append(reasons, "nested table")
	}
	if w.opts.OmitComplexTables && len(reasons) > 0 {
		w.losses = w.losses[:mark] // straty treści, której nie zapisano, nie dotyczą wyniku
		w.forget(notes)
		w.loss(LossTableOmitted, strings.Join(reasons, ", "))
		return
	}
	if revised {
		w.loss(LossTrackedChangeResolved, "")
	}
	for _, c := range controls {
		w.control(c)
		w.at = t.Source
	}
	if merged {
		w.loss(LossTableMergedCells, "")
	}
	if len(content) > 0 {
		var kinds []string
		for kind := range content {
			kinds = append(kinds, kind)
		}
		sort.Strings(kinds)
		w.loss(LossTableBlockContent, strings.Join(kinds, ", "))
	}
	if nested {
		w.loss(LossTableNested, "")
	}
	var b strings.Builder
	line := func(cells []string) {
		b.WriteByte('|')
		for i := 0; i < columns; i++ {
			b.WriteByte(' ')
			if i < len(cells) && cells[i] != "" {
				b.WriteString(cells[i])
				b.WriteByte(' ')
			}
			b.WriteByte('|')
		}
	}
	line(rows[0])
	b.WriteString("\n|" + strings.Repeat(" --- |", columns))
	for _, row := range rows[1:] {
		b.WriteByte('\n')
		line(row)
	}
	w.block(b.String())
}

// cell zapisuje treść komórki w jednym wierszu: akapity kolejno, oddzielone odstępem; tabela w komórce jako
// tekst swoich komórek.
func (w *writer) cell(blocks []docx.Block, content map[string]bool, nested *bool) string {
	var parts []string
	var walk func(blocks []docx.Block)
	walk = func(blocks []docx.Block) {
		glue := false // poprzedni akapit to inicjał: ten akapit jest jego dalszym ciągiem (MD-019)
		for _, b := range blocks {
			switch b := b.(type) {
			case *docx.Paragraph:
				line, _ := w.line(b, content)
				boxes := w.boxes
				w.boxes = nil
				switch {
				case line == "":
				case glue:
					parts[len(parts)-1] += escapePipes(line)
				default:
					parts = append(parts, escapePipes(line))
				}
				glue = b.DropCap && line != ""
				for _, box := range boxes {
					walk(box.Blocks)
				}
			case *docx.Table:
				glue = false
				*nested = true
				for _, r := range b.Rows {
					for _, c := range r.Cells {
						walk(c.Blocks)
					}
				}
			case *docx.ControlBlock:
				w.control(&b.ContentControl)
				walk(b.Blocks)
			}
		}
	}
	walk(blocks)
	if len(parts) > 1 {
		content["paragraphs"] = true
	}
	return strings.Join(parts, " ")
}

// escapePipes stawia ukośnik przed każdym znakiem "|", który go nie ma: w tekście pisarz stawia go zawsze, ale
// w adresie i podpowiedzi odnośnika nie, a podział wiersza tabeli na komórki dzieje się przed czytaniem treści
// (GFM 4.10), więc dzieli go każdy znak "|" bez ukośnika.
func escapePipes(s string) string {
	if !strings.Contains(s, "|") {
		return s
	}
	var b strings.Builder
	slashes := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			slashes++
		case '|':
			if slashes%2 == 0 {
				b.WriteByte('\\')
			}
			slashes = 0
		default:
			slashes = 0
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
