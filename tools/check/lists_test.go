package main

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/mdwriter"
	"github.com/polestorm/gomdgo/markdown"
)

// listEntry to pozycja listy albo akapit (depth -1) tak, jak ją opisuje model i jak ją czyta gomdgo.
type listEntry struct {
	depth   int
	ordered bool
	number  int
	text    string
}

func (e listEntry) String() string {
	if e.depth < 0 {
		return fmt.Sprintf("p %q", e.text)
	}
	if !e.ordered {
		return fmt.Sprintf("%d - %q", e.depth, e.text)
	}
	return fmt.Sprintf("%d %d. %q", e.depth, e.number, e.text)
}

// readLists czyta Markdown przez gomdgo i zwraca pozycje list i akapity w kolejności dokumentu; problem opisuje
// pierwszą rzecz, której zapis list nie powinien dać (inny blok, lista luźna).
func readLists(src []byte, loose bool) (entries []listEntry, problem string) {
	type open struct {
		ordered     bool
		next        int
		paragraphs  int // akapity bieżącej pozycji
		currentItem int
	}
	var lists []open
	current := -1 // wpis, do którego trafia tekst
	note := func(format string, args ...any) {
		if problem == "" {
			problem = fmt.Sprintf(format, args...)
		}
	}
	markdown.New(markdown.Config{}).Parse(src).Walk(func(n markdown.Node, entering bool) bool {
		switch n.Kind() {
		case markdown.KindDocument, markdown.KindLink, markdown.KindStrong, markdown.KindEmphasis, markdown.KindStrike:
		case markdown.KindList:
			if !entering {
				lists = lists[:len(lists)-1]
				break
			}
			if !n.Tight() && !loose {
				note("loose list")
			}
			lists = append(lists, open{ordered: n.Ordered(), next: n.Start()})
		case markdown.KindItem:
			if !entering {
				break
			}
			l := &lists[len(lists)-1]
			entries = append(entries, listEntry{depth: len(lists) - 1, ordered: l.ordered, number: l.next})
			if !l.ordered {
				entries[len(entries)-1].number = 0
			}
			l.next++
			l.paragraphs, l.currentItem = 0, len(entries)-1
		case markdown.KindParagraph:
			if !entering {
				break
			}
			if len(lists) == 0 {
				entries = append(entries, listEntry{depth: -1})
				current = len(entries) - 1
				break
			}
			l := &lists[len(lists)-1]
			if l.paragraphs++; l.paragraphs > 1 {
				note("item with %d paragraphs", l.paragraphs)
			}
			current = l.currentItem
		case markdown.KindText, markdown.KindHardBreak:
			if !entering || current < 0 {
				break
			}
			if n.Kind() == markdown.KindHardBreak {
				entries[current].text += "\n"
			} else {
				entries[current].text += n.Text()
			}
		default:
			note("node kind %d", n.Kind())
		}
		return true
	})
	return entries, problem
}

// lineText normalizuje tekst tak jak pisarz: bez odstępów na brzegach wierszy i bez pustych wierszy na końcach.
func lineText(s string) string {
	r := []rune(s)
	return string(normalize(r, make([]uint8, len(r))).text)
}

// TestListRoundtrip sprawdza zapis list niezależnym czytnikiem: losowe ciągi pozycji jednej numeracji (rodzaj,
// numer i poziom każdej pozycji losowe, treść ze znakami składni i podziałami wiersza) przeplatane akapitami.
// gomdgo ma odczytać te same pozycje: głębokość, rodzaj, numer i tekst, w listach zwartych.
// REQ: MD-012 MD-013
func TestListRoundtrip(t *testing.T) {
	n := 20000
	if testing.Short() {
		n = 2000
	}
	rng := rand.New(rand.NewPCG(3, 4))
	failures, items := 0, 0
	for i := 0; i < n; i++ {
		var blocks []docx.Block
		var want []listEntry
		loose := false            // lista podrzędna zaczyna się numerem innym niż 1, więc nadrzędna jest luźna
		level := -1               // poziom poprzedniej pozycji; -1 po akapicie
		next := map[int]int{}     // numer następnej pozycji na poziomie
		kind := map[int]bool{}    // rodzaj listy na poziomie
		delim := map[int]string{} // znak po numerze na poziomie
		for j, count := 0, 2+rng.IntN(9); j < count; j++ {
			text := roundtripTexts[rng.IntN(len(roundtripTexts))]
			if rng.IntN(3) == 0 {
				text += roundtripTexts[rng.IntN(len(roundtripTexts))]
			}
			if lineText(text) == "" {
				text = "x"
			}
			var inlines []docx.Inline
			for k, line := range strings.Split(text, "\n") {
				if k > 0 {
					inlines = append(inlines, &docx.Break{Kind: docx.LineBreak})
				}
				inlines = append(inlines, &docx.Text{Text: line})
			}
			p := &docx.Paragraph{Inlines: inlines}
			blocks = append(blocks, p)
			if rng.IntN(8) == 0 {
				level = -1
				want = append(want, listEntry{depth: -1, text: lineText(text)})
				continue
			}
			previous := level
			level = rng.IntN(min(level+2, 4))
			if level > previous || rng.IntN(4) == 0 { // nowa lista na tym poziomie
				kind[level], next[level], delim[level] = rng.IntN(2) == 0, rng.IntN(12), []string{".", ")", " -"}[rng.IntN(3)]
				if rng.IntN(20) == 0 {
					next[level] = 999999980 + rng.IntN(9) // blisko największego numeru pozycji
				}
			}
			e := listEntry{depth: level, ordered: kind[level], text: lineText(text)}
			p.Numbering = &docx.Numbering{List: 1, Level: level, Format: "bullet", Label: "o", Indent: 360 * level}
			if e.ordered {
				e.number = next[level]
				loose = loose || level > previous && level > 0 && e.number != 1
				next[level]++
				p.Numbering.Format, p.Numbering.Number, p.Numbering.Label = "decimal", e.number, strconv.Itoa(e.number)+delim[level]
			}
			want = append(want, e)
			items++
		}
		md, _ := mdwriter.Write(&docx.Document{Body: blocks}, mdwriter.Options{SimplifyListLabels: true})
		got, problem := readLists(md, loose)
		if problem == "" && fmt.Sprint(got) != fmt.Sprint(want) {
			problem = fmt.Sprintf("read %v, want %v", got, want)
		}
		if problem != "" {
			if failures++; failures <= 10 {
				t.Errorf("%s\n%s", problem, md)
			}
		}
	}
	if failures > 0 {
		t.Errorf("%d of %d documents differ", failures, n)
	}
	t.Logf("%d documents, %d list items", n, items)
}

// readItemParagraphs czyta Markdown przez gomdgo i zwraca akapity w kolejności dokumentu: głębokość listy
// (-1 poza listą), czy akapit otwiera pozycję, numer pozycji listy numerowanej (0 dla punktowanej) i tekst.
func readItemParagraphs(src []byte) (out []string, problem string) {
	type open struct {
		ordered bool
		number  int // numer bieżącej pozycji
		first   bool
	}
	var lists []open
	var text *strings.Builder
	flush := func() {
		if text != nil {
			out[len(out)-1] += fmt.Sprintf(" %q", text.String())
			text = nil
		}
	}
	markdown.New(markdown.Config{}).Parse(src).Walk(func(n markdown.Node, entering bool) bool {
		switch n.Kind() {
		case markdown.KindDocument, markdown.KindLink, markdown.KindStrong, markdown.KindEmphasis, markdown.KindStrike:
		case markdown.KindList:
			if entering {
				lists = append(lists, open{ordered: n.Ordered(), number: n.Start() - 1})
			} else {
				lists = lists[:len(lists)-1]
			}
		case markdown.KindItem:
			if entering {
				lists[len(lists)-1].number++
				lists[len(lists)-1].first = true
			}
		case markdown.KindParagraph:
			if !entering {
				flush()
				break
			}
			if len(lists) == 0 {
				out = append(out, "p")
			} else if l := &lists[len(lists)-1]; !l.first {
				out = append(out, fmt.Sprintf("%d +", len(lists)-1))
			} else if l.first = false; l.ordered {
				out = append(out, fmt.Sprintf("%d %d.", len(lists)-1, l.number))
			} else {
				out = append(out, fmt.Sprintf("%d -", len(lists)-1))
			}
			text = &strings.Builder{}
		case markdown.KindText, markdown.KindHardBreak:
			if entering && text != nil {
				if n.Kind() == markdown.KindHardBreak {
					text.WriteString("\n")
				} else {
					text.WriteString(n.Text())
				}
			}
		default:
			if problem == "" {
				problem = fmt.Sprintf("node kind %d", n.Kind())
			}
		}
		return true
	})
	return out, problem
}

// TestListContinuationRoundtrip sprawdza niezależnym czytnikiem akapity zapisane jako dalszy ciąg pozycji listy
// (MD-020): losowe listy o trzech poziomach, po losowych pozycjach akapity bez numeru wcięte jak tekst pozycji
// bieżącej albo nadrzędnej, treść ze znakami składni i podziałami wiersza. gomdgo ma odczytać każdy taki akapit
// jako kolejny akapit właściwej pozycji, a pozycje z tą samą głębokością, rodzajem i numerem.
// REQ: MD-020
func TestListContinuationRoundtrip(t *testing.T) {
	n := 20000
	if testing.Short() {
		n = 2000
	}
	rng := rand.New(rand.NewPCG(5, 6))
	failures, continued := 0, 0
	for i := 0; i < n; i++ {
		var blocks []docx.Block
		var want []string
		ordered := [3]bool{rng.IntN(2) == 0, rng.IntN(2) == 0, rng.IntN(2) == 0}
		var next [3]int
		level := -1
		paragraph := func() (*docx.Paragraph, string) {
			text := roundtripTexts[rng.IntN(len(roundtripTexts))] + roundtripTexts[rng.IntN(len(roundtripTexts))]
			if lineText(text) == "" {
				text = "x"
			}
			var inlines []docx.Inline
			for k, line := range strings.Split(text, "\n") {
				if k > 0 {
					inlines = append(inlines, &docx.Break{Kind: docx.LineBreak})
				}
				inlines = append(inlines, &docx.Text{Text: line})
			}
			p := &docx.Paragraph{Inlines: inlines}
			blocks = append(blocks, p)
			return p, fmt.Sprintf(" %q", lineText(text))
		}
		item := func(to int) {
			for l := level + 1; l <= to; l++ {
				next[l] = 1 // lista podrzędna zaczyna się od nowa
			}
			level = to
			p, text := paragraph()
			p.Indent = 360*level + 360
			p.Numbering = &docx.Numbering{List: 1, Level: level, Format: "bullet", Label: "o", Indent: 360 * level}
			if ordered[level] {
				p.Numbering.Format, p.Numbering.Number, p.Numbering.Label = "decimal", next[level], strconv.Itoa(next[level])+"."
				want = append(want, fmt.Sprintf("%d %d.", level, next[level])+text)
				next[level]++
			} else {
				want = append(want, fmt.Sprintf("%d -", level)+text)
			}
		}
		item(0)
		for j, count := 0, 2+rng.IntN(8); j < count; j++ {
			if rng.IntN(3) == 0 {
				depth := rng.IntN(level + 1)
				p, text := paragraph()
				p.Indent = 360*depth + 360 + rng.IntN(200)
				want = append(want, fmt.Sprintf("%d +", depth)+text)
				level = depth
				continued++
				continue
			}
			item(rng.IntN(min(level+2, 3)))
		}
		item(0) // lista idzie dalej po każdym akapicie
		md, _ := mdwriter.Write(&docx.Document{Body: blocks}, mdwriter.Options{})
		got, problem := readItemParagraphs(md)
		if problem == "" && strings.Join(got, "\n") != strings.Join(want, "\n") {
			problem = fmt.Sprintf("read %q, want %q", got, want)
		}
		if findings := check(md); problem == "" && len(findings) > 0 {
			problem = findings[0].String()
		}
		if problem != "" {
			if failures++; failures <= 10 {
				t.Errorf("%s\n%s", problem, md)
			}
		}
	}
	if failures > 0 {
		t.Errorf("%d of %d documents differ", failures, n)
	}
	t.Logf("%d documents, %d continuation paragraphs", n, continued)
}
