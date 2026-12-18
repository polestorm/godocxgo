package main

import (
	"bytes"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/mdwriter"
	"github.com/polestorm/gomathgo/formula"
	"github.com/polestorm/gomdgo/markdown"
)

// breaksMarkdown: zapis wzoru ma coś, co zepsułoby Markdown: koniec wiersza, kreskę pionową (dzieli komórki
// tabeli) albo "<" przed znakiem, który zaczyna znacznik.
var breaksMarkdown = regexp.MustCompile(`[\n|]|<[A-Za-z/!?]`)

// accepted sprawdza zapis wzoru niezależnym programem: gomathgo w trybie ścisłym (sam LaTeX i amsmath).
func accepted(t *testing.T, m *docx.Math, where string) bool {
	t.Helper()
	tex, _ := m.LaTeX()
	if tex == "" {
		return true
	}
	if breaksMarkdown.MatchString(tex) {
		t.Errorf("%s: zapis psuje Markdown: %s", where, tex)
		return false
	}
	if _, err := formula.MathML(tex, formula.Options{Display: m.Display, Strict: true}); err != nil {
		t.Errorf("%s: gomathgo: %v w zapisie %s", where, err, tex)
		return false
	}
	return true
}

// TestMathCharacters: każdy znak, sam i w zwykłym tekście, daje zapis, który gomathgo przyjmuje; znak zapisany
// poleceniem wraca z gomathgo jako ten sam znak.
// REQ: OBJ-023
func TestMathCharacters(t *testing.T) {
	// Znaki zapisywane poleceniem znaku o tym samym znaczeniu i innym kodzie.
	other := map[rune]string{'~': "∼", 0x2002: "mspace", 0x2003: "mspace", 0x00B7: "⋅", 0x2206: "Δ", 0x3008: "⟨", 0x3009: "⟩", 0x2329: "⟨", 0x232A: "⟩"}
	command := regexp.MustCompile(`^\\[A-Za-z]+$`)
	n, commands := 0, 0
	defer func() { t.Logf("znaki zapisane poleceniem: %d", commands) }()
	for _, span := range [][2]rune{{0x20, 0x33FF}, {0xFB00, 0xFFFD}, {0x1D400, 0x1D7FF}, {0x1F600, 0x1F64F}} {
		for r := span[0]; r <= span[1]; r++ {
			single := &docx.Math{Nodes: []docx.MathNode{{Kind: docx.MathText, Text: string(r)}}}
			if tex, _ := single.LaTeX(); command.MatchString(tex) {
				commands++
				want := string(r)
				if o, ok := other[r]; ok {
					want = o
				}
				if out, err := formula.MathML(tex, formula.Options{Strict: true}); err != nil || !strings.Contains(string(out), want) {
					t.Errorf("U+%04X: polecenie %s daje %s (%v), a nie znak %s", r, tex, out, err, want)
					n++
				}
			}
			for _, normal := range []bool{false, true} {
				m := &docx.Math{Nodes: []docx.MathNode{{Kind: docx.MathText, Text: "a" + string(r) + "b", Normal: normal}}}
				if !accepted(t, m, "znak") {
					n++
				}
			}
			if n > 20 {
				t.Fatal("za dużo błędów")
			}
		}
	}
}

// randomMath buduje losowe drzewo wzoru ze wszystkich rodzajów węzłów i ze znaków, które mają znaczenie
// w LaTeX-u albo w Markdown.
func randomMath(rng *rand.Rand, depth int) []docx.MathNode {
	texts := []string{"x", "ab", "12", "π", "sin", "lim", "max", "tg", " ", "a b", "x'", "′", "&", "a&=b", "|", "<b>", "$", "_", "^", "~", `\`, "{", "}",
		"%", "#", "→", "∞", "−", "·", "°", "ż", "½", "≤", "]", "[", "(", "′′", "⁡", "`", `"`, "*", "+", "=", ",", "!"}
	chars := []string{"", "(", ")", "[", "]", "{", "}", "|", "‖", "⟨", "⟩", "⌊", "⌉", "⟦", "x", "∑", "∫", "∮", "⋃", "⨃", "̂", "̃", "⃗", "⏞", "⏟", "→", "←", "¯", "/", `\`, "<", ">", "↑"}
	pick := func(list []string) string { return list[rng.IntN(len(list))] }
	arg := func() []docx.MathNode {
		if depth <= 0 || rng.IntN(4) == 0 {
			if rng.IntN(6) == 0 {
				return nil
			}
			return []docx.MathNode{{Kind: docx.MathText, Text: pick(texts)}}
		}
		return randomMath(rng, depth-1)
	}
	var out []docx.MathNode
	for range 1 + rng.IntN(3) {
		n := docx.MathNode{Kind: docx.MathKind(1 + rng.IntN(int(docx.MathPhantom)))}
		switch n.Kind {
		case docx.MathText:
			n.Text = pick(texts)
			n.Script = pick([]string{"", "", "", "script", "fraktur", "double-struck", "sans-serif", "monospace"})
			n.Style = pick([]string{"", "", "p", "b", "i", "bi"})
			n.Normal = rng.IntN(5) == 0
		case docx.MathFraction:
			n.Variant = pick([]string{"", "", "skewed", "linear", "noBar"})
			n.Args = [][]docx.MathNode{arg(), arg()}
		case docx.MathScript, docx.MathPreScript, docx.MathNary:
			n.Char, n.Above = pick(chars), rng.IntN(2) == 0
			n.Args = [][]docx.MathNode{arg(), arg(), arg()}
		case docx.MathDelimiters:
			n.Begin, n.End, n.Separator = pick(chars), pick(chars), pick(chars)
			for range 1 + rng.IntN(3) {
				n.Args = append(n.Args, arg())
			}
		case docx.MathMatrix, docx.MathArray:
			rows, cols := 1+rng.IntN(3), 1
			if n.Kind == docx.MathMatrix {
				cols = 1 + rng.IntN(3)
			}
			for range rows {
				var row [][]docx.MathNode
				for range cols {
					row = append(row, arg())
				}
				n.Rows = append(n.Rows, row)
			}
		case docx.MathBorderBox:
			for _, o := range []string{"hideTop", "hideBottom", "hideLeft", "hideRight", "strikeH", "strikeBLTR"} {
				if rng.IntN(2) == 0 {
					n.Options = append(n.Options, o)
				}
			}
			n.Args = [][]docx.MathNode{arg()}
		case docx.MathPhantom:
			for _, o := range []string{"hidden", "zeroWidth", "zeroAscent", "zeroDescent"} {
				if rng.IntN(2) == 0 {
					n.Options = append(n.Options, o)
				}
			}
			n.Args = [][]docx.MathNode{arg()}
		default: // funkcja, akcent, kreska, znak rozciągany, granica, pudełko
			n.Char, n.Above = pick(chars), rng.IntN(2) == 0
			n.Args = [][]docx.MathNode{arg(), arg()}
		}
		out = append(out, n)
	}
	return out
}

// TestMathRandom: zapis losowych wzorów ze wszystkich rodzajów węzłów jest przyjmowany przez gomathgo i nie psuje
// Markdown.
// REQ: OBJ-023 MD-021
func TestMathRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(12, 2026))
	bad := 0
	for i := range 20000 {
		m := &docx.Math{Display: i%2 == 0, Nodes: randomMath(rng, 3)}
		if !accepted(t, m, "wzór losowy") {
			if bad++; bad > 10 {
				t.Fatal("za dużo błędów")
			}
		}
	}
}

// mathsIn zbiera wzory z bloków.
func mathsIn(blocks []docx.Block, found *[]*docx.Math) {
	var inlines func(list []docx.Inline)
	inlines = func(list []docx.Inline) {
		for _, in := range list {
			switch in := in.(type) {
			case *docx.Math:
				*found = append(*found, in)
			case *docx.Link:
				inlines(in.Inlines)
			case *docx.Field:
				inlines(in.Result)
			case *docx.Change:
				inlines(in.Inlines)
			case *docx.ControlInline:
				inlines(in.Inlines)
			case *docx.TextBox:
				mathsIn(in.Blocks, found)
			}
		}
	}
	for _, b := range blocks {
		switch b := b.(type) {
		case *docx.Paragraph:
			inlines(b.Inlines)
		case *docx.Table:
			for _, row := range b.Rows {
				for _, cell := range row.Cells {
					mathsIn(cell.Blocks, found)
				}
			}
		case *docx.ControlBlock:
			mathsIn(b.Blocks, found)
		}
	}
}

// TestMathCorpus: każdy wzór korpusu własnego i zestawów pobranych (gdy są: tools/fetch), który ma budowę, daje
// zapis przyjmowany przez gomathgo. Liczby trafiają do docs/testing.md.
// REQ: OBJ-023
func TestMathCorpus(t *testing.T) {
	for _, set := range []string{"corpus", "fetched"} {
		root := filepath.Join("..", "..", "testdata", set)
		if _, err := os.Stat(root); err != nil {
			t.Logf("%s: brak zestawu", set)
			continue
		}
		total, structured, ok, bad := 0, 0, 0, 0
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if ext := strings.ToLower(filepath.Ext(path)); err != nil || d.IsDir() || ext != ".docx" && ext != ".docm" {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			doc, _, err := docx.Read(bytes.NewReader(data), int64(len(data)), docx.Options{MaxElements: -1})
			if err != nil {
				return nil
			}
			var found []*docx.Math
			mathsIn(doc.Body, &found)
			for _, m := range found {
				total++
				if m.Nodes == nil {
					continue
				}
				structured++
				if bad > 20 {
					continue
				}
				if accepted(t, m, filepath.Base(path)) {
					ok++
				} else {
					bad++
				}
			}
			return nil
		})
		t.Logf("%s: wzory %d, z budową %d, przyjęte przez gomathgo %d", set, total, structured, ok)
	}
}

// texRunes zwraca znaki zapisów wzorów bez białych znaków, posortowane: miara niezależna od kolejności (przypisy
// i pola tekstowe mdwriter pisze w innym miejscu niż model) i od łączenia wzorów stojących obok siebie (MD-021).
func texRunes(tex []string) string {
	var rs []rune
	for _, t := range tex {
		for _, r := range t {
			if !unicode.IsSpace(r) {
				rs = append(rs, r)
			}
		}
	}
	slices.Sort(rs)
	return string(rs)
}

// TestMathRoundtrip: gomdgo ze wzorami (Config.Math) czyta z zapisu mdwriter dokładnie te wzory, które są w modelu:
// na każdym dokumencie korpusu własnego i zestawów pobranych (gdy są) te same znaki zapisu LaTeX, a każdy wzór
// odczytany przez gomdgo przyjmuje gomathgo w trybie ścisłym. Dolar w tekście, który otworzyłby wzór, albo wzór,
// którego czytnik nie rozpozna, zmienia znaki po jednej ze stron.
// REQ: MD-005 MD-021
func TestMathRoundtrip(t *testing.T) {
	for _, set := range []string{"corpus", "fetched"} {
		root := filepath.Join("..", "..", "testdata", set)
		if _, err := os.Stat(root); err != nil {
			t.Logf("%s: brak zestawu", set)
			continue
		}
		docs, formulas, read, bad := 0, 0, 0, 0
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if ext := strings.ToLower(filepath.Ext(path)); err != nil || d.IsDir() || ext != ".docx" && ext != ".docm" {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			doc, _, err := docx.Read(bytes.NewReader(data), int64(len(data)), docx.Options{MaxElements: -1})
			if err != nil {
				return nil
			}
			var found []*docx.Math
			mathsIn(doc.Body, &found)
			var want []string
			for _, m := range found {
				if tex, _ := m.LaTeX(); m.Nodes != nil && tex != "" {
					want = append(want, tex)
				}
			}
			md, _ := mdwriter.Write(doc, mdwriter.Options{})
			var got []string
			if _, err := markdown.New(config(func(m markdown.Math) ([]byte, error) {
				got = append(got, m.Source)
				return nil, nil
			})).Render(md); err != nil {
				t.Errorf("%s: %v", path, err)
				return nil
			}
			if len(want) > 0 {
				docs++
			}
			formulas, read = formulas+len(want), read+len(got)
			if texRunes(want) != texRunes(got) {
				if bad++; bad <= 10 {
					t.Errorf("%s: wzory w modelu %d, odczytane przez gomdgo %d, znaki zapisu różne", path, len(want), len(got))
				}
			}
			return nil
		})
		t.Logf("%s: dokumenty ze wzorami %d, wzory w modelu %d, odczytane przez gomdgo %d, dokumenty z różnicą %d", set, docs, formulas, read, bad)
	}
}
