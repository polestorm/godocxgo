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
	s = failedLink.ReplaceAllString(s, "$1")
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == ' ' }), " ")
}

// failedLink to odnośnik wewnętrzny, który został w tekście jako znaki: pandoc zapisuje wiersz spisu treści jako
// odnośnik w odnośniku ("[Wstęp [3](#wstep)](#wstep)"), a CommonMark nie zagnieżdża odnośników, więc zewnętrzny
// zostaje tekstem.
var failedLink = regexp.MustCompile(`\[([^\[\]]*)\]\(#[^()\s]*\)`)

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

// blocks rozkłada dokument Markdown na bloki w kolejności dokumentu (zob. blocksAndFormulas).
func blocks(src []byte) []block {
	out, _ := blocksAndFormulas(src)
	return out
}

// noMath włącza w gomdgo składnię wzorów; wyniku HTML porównanie nie używa.
func noMath(markdown.Math) ([]byte, error) { return nil, nil }

// blocksAndFormulas rozkłada dokument Markdown na bloki w kolejności dokumentu i zwraca zapisy wzorów bez białych
// znaków. Parsuje gomdgo z przypisami i wzorami; surowy HTML w wierszu (pandoc pisze nim m.in. wyróżnienie tłem)
// nie wchodzi do tekstu. Wzór w tekście bloku to formulaMark, blok kodu math to blok z samym formulaMark.
func blocksAndFormulas(src []byte) ([]block, []string) {
	var out []block
	var tex []string
	var lists []bool // stos list: czy numerowana
	var text *strings.Builder
	inTable, inRow, cells, inImage, rowIndex := 0, false, 0, 0, 0
	rowText := false
	var table block
	markdown.New(markdown.Config{Enable: markdown.Footnotes, Math: noMath}).Parse(githubMath(src)).Walk(func(n markdown.Node, entering bool) bool {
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
				table, rowIndex = block{kind: "table"}, 0
			} else {
				inTable--
				out = append(out, table)
			}
		case markdown.KindTableRow:
			if entering {
				inRow, cells, rowText = true, 0, false
			} else {
				inRow = false
				if cells > table.cols {
					table.cols = cells
				}
				if rowIndex++; rowIndex == 1 && !rowText {
					return true // pusty wiersz nagłówka: tak pandoc zapisuje tabelę bez nagłówka
				}
				table.rows++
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
			math := strings.EqualFold(n.Language(), "math")
			if entering && math {
				tex = append(tex, texKey(n.Text()))
			}
			if entering && inTable == 0 {
				text := normalize(n.Text())
				if math {
					text = formulaMark
				}
				out = append(out, block{kind: "code", text: text})
			}
		case markdown.KindMath:
			if !entering {
				return true
			}
			tex = append(tex, texKey(n.Text()))
			if inRow {
				rowText = true
			}
			if text != nil && inImage == 0 {
				text.WriteString(formulaMark)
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
		case markdown.KindImage:
			if entering {
				inImage++
			} else {
				inImage--
			}
		case markdown.KindText, markdown.KindCode:
			if entering && inRow && strings.TrimSpace(n.Text()) != "" {
				rowText = true
			}
			if entering && text != nil && inImage == 0 {
				text.WriteString(n.Text())
			}
		case markdown.KindSoftBreak, markdown.KindHardBreak:
			if entering && text != nil {
				text.WriteByte(' ')
			}
		}
		return true
	})
	return out, tex
}
