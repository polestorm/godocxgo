package main

import (
	"strings"

	"github.com/polestorm/gomdgo/markdown"
)

// htmlCount to surowy HTML w jednym wyniku: bloki i elementy w wierszu (komentarze HTML się nie liczą) oraz
// tabele zapisane jako HTML.
type htmlCount struct {
	blocks, inline, tables int
}

func (h htmlCount) any() bool { return h.blocks+h.inline > 0 }

// rawHTML liczy surowy HTML, który czytnik CommonMark (gomdgo) widzi w dokumencie Markdown.
func rawHTML(src []byte) htmlCount {
	var h htmlCount
	markdown.New(markdown.Config{Enable: markdown.Footnotes}).Parse(src).Walk(func(n markdown.Node, entering bool) bool {
		if !entering {
			return true
		}
		text := strings.TrimSpace(n.Text())
		if strings.HasPrefix(text, "<!--") {
			return true
		}
		switch n.Kind() {
		case markdown.KindHTMLBlock:
			h.blocks++
			if strings.HasPrefix(strings.ToLower(text), "<table") {
				h.tables++
			}
		case markdown.KindHTMLInline:
			h.inline++
		}
		return true
	})
	return h
}
