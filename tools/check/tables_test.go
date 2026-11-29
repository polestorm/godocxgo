package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/mdwriter"
	"github.com/polestorm/gomdgo/markdown"
)

// readTables czyta Markdown przez gomdgo i zwraca tabele jako wiersze tekstów komórek (pierwszy wiersz to
// nagłówek), adresy odnośników w kolejności oraz pierwszą rzecz, której zapis tabel nie powinien dać.
func readTables(src []byte) (tables [][][]string, links []string, problem string) {
	note := func(format string, args ...any) {
		if problem == "" {
			problem = fmt.Sprintf(format, args...)
		}
	}
	inCell := false
	markdown.New(markdown.Config{}).Parse(src).Walk(func(n markdown.Node, entering bool) bool {
		switch n.Kind() {
		case markdown.KindDocument, markdown.KindStrong, markdown.KindEmphasis, markdown.KindStrike:
		case markdown.KindLink:
			if entering {
				links = append(links, n.Destination())
			}
		case markdown.KindTable:
			if entering {
				tables = append(tables, nil)
			}
		case markdown.KindTableRow:
			if entering {
				t := &tables[len(tables)-1]
				if n.Header() != (len(*t) == 0) {
					note("header row at %d", len(*t))
				}
				*t = append(*t, nil)
			}
		case markdown.KindTableCell:
			if inCell = entering; entering {
				t := tables[len(tables)-1]
				t[len(t)-1] = append(t[len(t)-1], "")
			}
		case markdown.KindText:
			if !entering {
				break
			}
			if !inCell {
				note("text outside a table: %q", n.Text())
				break
			}
			t := tables[len(tables)-1]
			row := t[len(t)-1]
			row[len(row)-1] += n.Text()
		default:
			note("node kind %d", n.Kind())
		}
		return true
	})
	return tables, links, problem
}

// cellText to tekst komórki tak, jak go zapisuje pisarz: podział wiersza i ciąg odstępów to jeden odstęp, bez
// odstępów na końcach.
func cellText(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '\n' }), " ")
}

// TestTableRoundtrip sprawdza zapis tabel niezależnym czytnikiem: losowe tabele (stałe ziarno) z treścią komórek
// ze znaków składni Markdown, z wyróżnieniami, podziałami wiersza i odnośnikami, których adres ma znak "|".
// gomdgo ma odczytać tabelę o tych samych wierszach i kolumnach, z tym samym tekstem każdej komórki i z tymi
// samymi adresami.
// REQ: MD-014
func TestTableRoundtrip(t *testing.T) {
	n := 20000
	if testing.Short() {
		n = 2000
	}
	const address = "https://example.org/a|b?c=(d)\\|e"
	rng := rand.New(rand.NewPCG(5, 6))
	failures, cellCount := 0, 0
	for i := 0; i < n; i++ {
		columns := 1 + rng.IntN(4)
		table := &docx.Table{Columns: columns}
		var want [][]string
		var wantLinks []string
		for r, rows := 0, 1+rng.IntN(4); r < rows; r++ {
			row := &docx.Row{}
			var texts []string
			for c := 0; c < columns; c++ {
				var inlines []docx.Inline
				text := ""
				for k, count := 0, rng.IntN(4); k < count; k++ {
					piece := roundtripTexts[rng.IntN(len(roundtripTexts))]
					text += piece
					if piece == "\n" {
						inlines = append(inlines, &docx.Break{Kind: docx.LineBreak})
						continue
					}
					m := rng.IntN(8)
					inlines = append(inlines, &docx.Text{Text: piece, Format: docx.Format{Bold: m&1 != 0, Italic: m&2 != 0, Strike: m&4 != 0}})
				}
				if rng.IntN(6) == 0 && cellText(text) != "" {
					inlines = []docx.Inline{&docx.Link{URL: address, Inlines: inlines}}
					wantLinks = append(wantLinks, address)
				}
				row.Cells = append(row.Cells, &docx.Cell{Column: c, ColSpan: 1, RowSpan: 1, Blocks: []docx.Block{&docx.Paragraph{Inlines: inlines}}})
				texts = append(texts, cellText(text))
				cellCount++
			}
			table.Rows = append(table.Rows, row)
			want = append(want, texts)
		}
		md, _ := mdwriter.Write(&docx.Document{Body: []docx.Block{table}}, mdwriter.Options{})
		got, links, problem := readTables(md)
		for _, rows := range got {
			for _, row := range rows {
				for c := range row {
					row[c] = cellText(row[c])
				}
			}
		}
		switch {
		case problem != "":
		case len(got) != 1:
			problem = fmt.Sprintf("%d tables", len(got))
		case fmt.Sprintf("%q", got[0]) != fmt.Sprintf("%q", want):
			problem = fmt.Sprintf("read %q, want %q", got[0], want)
		case fmt.Sprint(links) != fmt.Sprint(wantLinks):
			problem = fmt.Sprintf("links %q, want %q", links, wantLinks)
		}
		if problem != "" {
			if failures++; failures <= 10 {
				t.Errorf("%s\n%s", problem, md)
			}
		}
	}
	if failures > 0 {
		t.Errorf("%d of %d tables differ", failures, n)
	}
	t.Logf("%d tables, %d cells", n, cellCount)
}
