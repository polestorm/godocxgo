package main

import (
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/mdwriter"
	"github.com/polestorm/gomdgo/markdown"
)

// segment to kawałek akapitu próbnego: tekst z wyróżnieniami albo podział wiersza (text == "\n").
type segment struct {
	text                 string
	bold, italic, strike bool
}

// roundtripTexts to kawałki, z których składamy akapity: litery, odstępy (także niełamliwy), interpunkcja i każdy
// znak, który Markdown czyta jako składnię, osobno i w typowych układach.
var roundtripTexts = []string{
	"a", "b c", " ", " d", "e ", ".", ",", "(f)", " ", "1.", "2)", "#", "# g", "-", "- h", "+ i", "=", "===", ">", "> j",
	"*", "**", "_", "__", "k_l", "~", "~~", "`", "``", "[m]", "[n](o)", "![p](q)", "<b>", "<!-- r -->", "&amp;", "&#65;", "& s",
	"|", "| t | u |", "---", "\\", "\\*", "!", "żółć", "---|---", "    v", "1", "12345678901.", "www", "\n",
}

// rendered czyta Markdown przez gomdgo i zwraca tekst oraz wyróżnienia każdego znaku tak, jak wyjdą w HTML;
// drugi wynik opisuje pierwszą rzecz, której w akapicie tekstu nie powinno być.
func rendered(src []byte) (text []rune, marks []uint8, links []string, heading int, problem string) {
	doc := markdown.New(markdown.Config{}).Parse(src)
	var bold, italic, strike, blocks int
	doc.Walk(func(n markdown.Node, entering bool) bool {
		d := -1
		if entering {
			d = 1
		}
		switch n.Kind() {
		case markdown.KindDocument:
		case markdown.KindLink:
			// Tekst, który wygląda jak adres ("www.a"), GFM zamienia na odnośnik; pisarz tego nie blokuje
			// (MD-005). Odnośnik ze składni [tekst](adres) zmieniłby tekst, więc wykryje go porównanie tekstu.
			if entering {
				links = append(links, n.Destination())
			}
		case markdown.KindHeading:
			if entering {
				blocks++
				heading = n.Level()
			}
		case markdown.KindParagraph:
			if entering {
				blocks++
			}
		case markdown.KindStrong:
			bold += d
		case markdown.KindEmphasis:
			italic += d
		case markdown.KindStrike:
			strike += d
		case markdown.KindText, markdown.KindHardBreak:
			if !entering {
				break
			}
			s := n.Text()
			if n.Kind() == markdown.KindHardBreak {
				s = "\n"
			}
			var m uint8
			for i, on := range []bool{bold > 0, italic > 0, strike > 0} {
				if on {
					m |= 1 << i
				}
			}
			for _, r := range s {
				text, marks = append(text, r), append(marks, m)
			}
		default:
			if problem == "" {
				problem = fmt.Sprintf("node kind %d", n.Kind())
			}
		}
		return true
	})
	if blocks > 1 && problem == "" {
		problem = fmt.Sprintf("%d paragraphs", blocks)
	}
	return text, marks, links, heading, problem
}

// checkRoundtrip zapisuje akapit z kawałków przez mdwriter i sprawdza, że gomdgo czyta z niego jeden akapit z tym
// samym tekstem i z tymi samymi wyróżnieniami liter. Wyróżnienie odstępu i znaku interpunkcyjnego pisarz może
// zmienić (wymaganie MD-006), a wyróżnienie wolno mu pominąć tylko ze zgłoszeniem. Tryby: akapit, nagłówek
// (jeden wiersz, bez pogrubienia) i akapit, którego cała treść jest tekstem odnośnika.
func checkRoundtrip(segs []segment, mode int) string {
	const address = "https://example.org/a_b(c)?d=1&amp;e=<2>#f*g"
	var inlines []docx.Inline
	var wantText []rune
	var wantMarks []uint8
	for _, s := range segs {
		if s.text == "\n" {
			inlines = append(inlines, &docx.Break{Kind: docx.LineBreak})
			wantText, wantMarks = append(wantText, '\n'), append(wantMarks, 0)
			continue
		}
		inlines = append(inlines, &docx.Text{Text: s.text, Format: docx.Format{Bold: s.bold, Italic: s.italic, Strike: s.strike}})
		var m uint8
		for i, on := range []bool{s.bold && mode != modeHeading, s.italic, s.strike} {
			if on {
				m |= 1 << i
			}
		}
		for _, r := range s.text {
			wantText, wantMarks = append(wantText, r), append(wantMarks, m)
		}
	}
	para := &docx.Paragraph{Inlines: inlines}
	switch mode {
	case modeHeading:
		para.HeadingLevel = 2
	case modeLink:
		para.Inlines = []docx.Inline{&docx.Link{URL: address, Inlines: inlines}}
	}
	md, losses := mdwriter.Write(&docx.Document{Body: []docx.Block{para}}, mdwriter.Options{})
	var dropped uint8 // wyróżnienia, które pisarz pominął ze zgłoszeniem
	for _, l := range losses {
		if l.Code != mdwriter.LossFormattingDropped {
			return "loss " + l.Code + " " + l.Detail
		}
		for _, name := range strings.Split(l.Detail, ", ") {
			bit, ok := map[string]uint8{"bold": 1, "italic": 2, "strikethrough": 4}[name]
			if !ok {
				return "loss " + l.Code + " " + l.Detail
			}
			dropped |= bit
		}
	}
	// Pisarz obcina odstępy i podziały z końców i odstępy przy podziałach wiersza (MD-003).
	want := normalize(wantText, wantMarks)
	gotText, gotMarks, links, heading, problem := rendered(md)
	got := normalize(gotText, gotMarks)
	if problem != "" {
		return problem
	}
	if (heading == 2) != (mode == modeHeading && len(want.text) > 0) {
		return fmt.Sprintf("heading level %d", heading)
	}
	if mode == modeLink && len(want.text) > 0 && (len(links) != 1 || links[0] != address) {
		return fmt.Sprintf("links %q", links)
	}
	if string(want.text) != string(got.text) {
		return fmt.Sprintf("text %q, want %q", string(got.text), string(want.text))
	}
	for i, r := range want.text {
		if strings.ContainsRune("  \n", r) || !isWord(r) {
			continue
		}
		w, g := want.marks[i], got.marks[i]
		// Wyróżnienie zgłoszone jako pominięte może zniknąć, ale nie może się pojawić.
		if g&^w != 0 || (w&^g)&^dropped != 0 {
			return fmt.Sprintf("marks of %q at %d: %03b, want %03b", r, i, g, w)
		}
	}
	return ""
}

const (
	modeParagraph = iota
	modeHeading
	modeLink
)

type marked struct {
	text  []rune
	marks []uint8
}

// normalize usuwa odstępy z końców wierszy i puste wiersze z końców tekstu.
func normalize(text []rune, marks []uint8) marked {
	var out marked
	flushSpaces := func() {
		for len(out.text) > 0 && out.text[len(out.text)-1] == ' ' {
			out.text, out.marks = out.text[:len(out.text)-1], out.marks[:len(out.marks)-1]
		}
	}
	for i, r := range text {
		atStart := len(out.text) == 0 || out.text[len(out.text)-1] == '\n'
		if r == ' ' && atStart {
			continue
		}
		if r == '\n' {
			flushSpaces()
			if len(out.text) == 0 {
				continue
			}
		}
		out.text, out.marks = append(out.text, r), append(out.marks, marks[i])
	}
	for len(out.text) > 0 && (out.text[len(out.text)-1] == ' ' || out.text[len(out.text)-1] == '\n') {
		out.text, out.marks = out.text[:len(out.text)-1], out.marks[:len(out.marks)-1]
	}
	return out
}

func isWord(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r > 0x7f && r != 0xa0
}

// TestRoundtrip mierzy to, czego pisarz sam nie sprawdzi: czy jego escapowanie i ograniczniki wyróżnień czyta
// tak samo niezależny parser CommonMark. Wszystkie pary kawałków z każdym zestawem wyróżnień, a dłuższe akapity
// losowo ze stałym ziarnem.
// REQ: MD-004 MD-005 MD-006
func TestRoundtrip(t *testing.T) {
	var options []segment
	for _, text := range roundtripTexts {
		if text == "\n" {
			options = append(options, segment{text: text})
			continue
		}
		for m := 0; m < 8; m++ {
			options = append(options, segment{text, m&1 != 0, m&2 != 0, m&4 != 0})
		}
	}
	failures, total := 0, 0
	try := func(segs []segment) {
		for mode := modeParagraph; mode <= modeLink; mode++ {
			if mode == modeHeading && slices.ContainsFunc(segs, func(s segment) bool { return s.text == "\n" }) {
				continue // podział wiersza w nagłówku staje się odstępem ze zgłoszeniem: test pisarza
			}
			total++
			if problem := checkRoundtrip(segs, mode); problem != "" {
				if failures++; failures <= 20 {
					t.Errorf("mode %d %+v: %s", mode, segs, problem)
				}
			}
		}
	}
	for _, a := range options {
		try([]segment{a})
		for _, b := range options {
			try([]segment{a, b})
		}
	}
	n := 100000
	if testing.Short() {
		n = 10000
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < n; i++ {
		segs := make([]segment, 3+rng.IntN(4))
		for j := range segs {
			segs[j] = options[rng.IntN(len(options))]
		}
		try(segs)
	}
	if failures > 0 {
		t.Errorf("%d of %d paragraphs differ", failures, total)
	}
	t.Logf("%d paragraphs", total)
}

// TestWrittenCorpus mierzy kryterium K6 na dokumentach: każdy dokument Worda z testdata/ (korpus własny i, gdy są
// pobrane, zestawy publiczne) jest czytany, zapisywany przez mdwriter i sprawdzany tak jak plik Markdown: bez
// surowego HTML, bez adresów spoza listy schematów, ze stabilnym wynikiem HTML.
// REQ: MD-005 MD-008 SAFE-004 DET-002
func TestWrittenCorpus(t *testing.T) {
	files, written, bad := 0, 0, 0
	codes := map[string]int{}
	filepath.WalkDir(filepath.Join("..", "..", "testdata"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !(strings.HasSuffix(p, ".docx") || strings.HasSuffix(p, ".docm")) {
			return nil
		}
		files++
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		info, _ := f.Stat()
		doc, _, err := docx.Read(f, info.Size(), docx.Options{MaxElements: -1})
		if err != nil {
			return nil // dokumenty, których czytnik nie przyjmuje, liczy TestReadCorpus
		}
		written++
		md, losses := mdwriter.Write(doc, mdwriter.Options{})
		for _, l := range losses {
			codes[l.Code]++
			if l.Code == mdwriter.LossFormattingDropped { // osobno każdy rodzaj pominiętego formatowania
				for _, name := range strings.Split(l.Detail, ", ") {
					codes[l.Code+":"+name]++
				}
			}
		}
		if findings := check(md); len(findings) > 0 {
			if bad++; bad <= 10 {
				t.Errorf("%s: %d znalezisk, pierwsze: %s", p, len(findings), findings[0])
			}
		}
		return nil
	})
	if written == 0 {
		t.Fatal("brak dokumentów")
	}
	if bad > 0 {
		t.Errorf("%d z %d dokumentów ma znaleziska", bad, written)
	}
	var names []string
	for code := range codes {
		names = append(names, code)
	}
	sort.Strings(names)
	for i, code := range names {
		names[i] = fmt.Sprintf("%s %d", code, codes[code])
	}
	t.Logf("%d plików, %d zapisanych, %d ze znaleziskami; straty zapisu: %s", files, written, bad, strings.Join(names, ", "))
}
