package main

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/polestorm/gomdgo/markdown"
)

// block to jeden blok dokumentu Markdown w postaci, którą porównujemy: rodzaj, tekst po normalizacji i cechy
// struktury. Bloki w komórkach tabel nie są osobnymi blokami: tabela to jeden blok z kształtem.
type block struct {
	kind    string // "heading", "paragraph", "table", "code", "html"
	text    string
	level   int  // poziom nagłówka
	depth   int  // głębokość zagnieżdżenia listy, 0 poza listą
	ordered bool // lista numerowana (dla depth > 0)
	rows    int  // tabela: wiersze razem z nagłówkiem
	cols    int  // tabela: największa liczba komórek w wierszu
}

// structure zwraca cechy struktury bloku jako tekst do porównania i do raportu różnic.
func (b block) structure() string {
	switch b.kind {
	case "heading":
		return "heading " + strconv.Itoa(b.level)
	case "table":
		return "table " + strconv.Itoa(b.rows) + "x" + strconv.Itoa(b.cols)
	case "paragraph":
		if b.depth == 0 {
			return "paragraph"
		}
		kind := "bullet"
		if b.ordered {
			kind = "ordered"
		}
		return "item " + kind + " depth " + strconv.Itoa(b.depth)
	}
	return b.kind
}

// normalize sprowadza tekst do postaci porównywanej: każdy ciąg białych znaków (także spacja niełamiąca) to jedna
// spacja, bez spacji na końcach.
func normalize(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == ' ' }), " ")
}

var (
	htmlRow  = regexp.MustCompile(`(?i)<tr[\s>]`)
	htmlCell = regexp.MustCompile(`(?i)<t[dh][\s>]`)
)

// htmlTableShape liczy wiersze i komórki tabeli zapisanej jako HTML (tak pandoc zapisuje tabele, których GFM nie
// wyrazi). Komórki scalone liczą się raz, więc kształt takiej tabeli to liczba komórek, nie kolumn siatki.
func htmlTableShape(html string) (rows, cols int) {
	parts := htmlRow.Split(html, -1)
	for _, row := range parts[1:] {
		rows++
		if n := len(htmlCell.FindAllStringIndex(row, -1)); n > cols {
			cols = n
		}
	}
	return rows, cols
}

// blocks rozkłada dokument Markdown na bloki w kolejności dokumentu. Parsuje gomdgo z ustawieniami domyślnymi;
// surowy HTML w wierszu (pandoc pisze nim m.in. wyróżnienie tłem) nie wchodzi do tekstu.
func blocks(src []byte) []block {
	var out []block
	var lists []bool // stos list: czy numerowana
	var text *strings.Builder
	inTable, inRow, cells := 0, false, 0
	var table block
	markdown.New(markdown.Config{}).Parse(src).Walk(func(n markdown.Node, entering bool) bool {
		switch n.Kind() {
		case markdown.KindList:
			if entering {
				lists = append(lists, n.Ordered())
			} else {
				lists = lists[:len(lists)-1]
			}
		case markdown.KindTable:
			if entering {
				inTable++
				table = block{kind: "table"}
			} else {
				inTable--
				out = append(out, table)
			}
		case markdown.KindTableRow:
			if entering {
				inRow, cells = true, 0
			} else {
				inRow = false
				table.rows++
				if cells > table.cols {
					table.cols = cells
				}
			}
		case markdown.KindTableCell:
			if entering && inRow {
				cells++
			}
		case markdown.KindHeading, markdown.KindParagraph:
			if inTable > 0 {
				return true
			}
			if entering {
				text = &strings.Builder{}
				return true
			}
			b := block{kind: "paragraph", text: normalize(text.String()), depth: len(lists)}
			if n.Kind() == markdown.KindHeading {
				b.kind, b.level, b.depth = "heading", n.Level(), 0
			} else if len(lists) > 0 {
				b.ordered = lists[len(lists)-1]
			}
			text = nil
			if b.text != "" {
				out = append(out, b)
			}
		case markdown.KindCodeBlock:
			if entering && inTable == 0 {
				out = append(out, block{kind: "code", text: normalize(n.Text())})
			}
		case markdown.KindHTMLBlock:
			if !entering || inTable > 0 {
				return true
			}
			if html := n.Text(); strings.HasPrefix(strings.ToLower(strings.TrimSpace(html)), "<table") {
				rows, cols := htmlTableShape(html)
				out = append(out, block{kind: "table", rows: rows, cols: cols})
			} else if !strings.HasPrefix(strings.TrimSpace(html), "<!--") {
				out = append(out, block{kind: "html"})
			}
		case markdown.KindText, markdown.KindCode:
			if entering && text != nil {
				text.WriteString(n.Text())
			}
		case markdown.KindSoftBreak, markdown.KindHardBreak:
			if entering && text != nil {
				text.WriteByte(' ')
			}
		}
		return true
	})
	return out
}
