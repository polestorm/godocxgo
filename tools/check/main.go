// Command check sprawdza, czy Markdown zapisany przez godocxgo jest bezpieczny i czytelny dla gomdgo (kryterium K6,
// ADR 0001): parsuje każdy plik przez gomdgo z ustawieniami domyślnymi, przypisami i wzorami (Config.Math, ADR 0019
// gomdgo) i zgłasza surowy HTML, adresy ze schematem spoza listy dozwolonych, wzór, którego gomathgo w trybie ścisłym
// nie przyjmuje, błąd renderowania oraz wynik HTML, który różni się między dwoma przebiegami.
//
// Zależności od gomdgo i gomathgo są tylko tutaj, nie w bibliotece. Użycie (z katalogu głównego repozytorium):
//
//	go -C tools/check run . -root ../..                 # wszystkie wzorce *.md z testdata/corpus
//	go -C tools/check run . plik.md inny.md             # wskazane pliki
//
// Kod wyjścia 1, gdy jest choć jedno znalezisko.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/polestorm/gomathgo/formula"
	"github.com/polestorm/gomdgo/markdown"
)

// finding to jedno znalezisko: stały kod, miejsce w pliku Markdown i szczegół.
type finding struct {
	code         string
	line, column int
	detail       string
}

func (f finding) String() string {
	return fmt.Sprintf("%d:%d: %s: %s", f.line, f.column, f.code, f.detail)
}

// Kody znalezisk.
const (
	codeRawHTML  = "raw-html"
	codeScheme   = "scheme-not-allowed"
	codeRender   = "render-failed"
	codeUnstable = "render-unstable"
	codeMath     = "math-rejected"
)

// config to ustawienia gomdgo dla zapisu mdwriter: przypisy (MD-016) i wzory (MD-021). Każdy wzór, który gomdgo
// znajdzie w tekście albo w bloku math, trafia do fn.
func config(fn markdown.MathFunc) markdown.Config {
	return markdown.Config{Enable: markdown.Footnotes, Math: fn}
}

// check zwraca znaleziska dla jednego dokumentu Markdown, w kolejności dokumentu.
func check(src []byte) []finding {
	var out []finding
	// Wzór sprawdza gomathgo w trybie ścisłym (sam LaTeX i amsmath); błąd jest znaleziskiem, a nie błędem
	// renderowania, żeby raport podał wszystkie wzory. Znaleziska zbiera tylko pierwszy przebieg.
	first := true
	conv := markdown.New(config(func(m markdown.Math) ([]byte, error) {
		html, err := formula.MathML(m.Source, formula.Options{Display: m.Display, Strict: true})
		if err != nil {
			if first {
				out = append(out, finding{codeMath, m.Line, m.Column, fmt.Sprintf("%v: %s", err, firstLine(m.Source))})
			}
			return []byte("<code>formula</code>"), nil
		}
		return html, nil
	}))
	doc := conv.Parse(src)
	doc.Walk(func(n markdown.Node, entering bool) bool {
		if !entering {
			return true
		}
		line, column := n.Position()
		switch n.Kind() {
		case markdown.KindHTMLBlock, markdown.KindHTMLInline:
			out = append(out, finding{codeRawHTML, line, column, firstLine(n.Text())})
		case markdown.KindLink, markdown.KindImage:
			if s := scheme(n.Destination()); s != "" && !allowed(s) {
				out = append(out, finding{codeScheme, line, column, n.Destination()})
			}
		}
		return true
	})
	html, err := doc.HTML()
	if err != nil {
		return append(out, finding{codeRender, 0, 0, err.Error()})
	}
	first = false
	// Wzory sprawdza renderowanie, po przejściu drzewa: znaleziska wracają do kolejności dokumentu.
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].line < out[j].line || out[i].line == out[j].line && out[i].column < out[j].column
	})
	again, err := conv.Render(src)
	if err != nil || !bytes.Equal(html, again) {
		out = append(out, finding{codeUnstable, 0, 0, "two renderings differ"})
	}
	return out
}

// scheme zwraca schemat adresu małymi literami albo "" dla adresu względnego (RFC 3986, 3.1).
func scheme(dest string) string {
	for i := 0; i < len(dest); i++ {
		c := dest[i]
		switch {
		case c == ':':
			if i == 0 {
				return ""
			}
			return strings.ToLower(dest[:i])
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case i > 0 && (c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.'):
		default:
			return ""
		}
	}
	return ""
}

func allowed(s string) bool {
	for _, a := range markdown.DefaultSchemes {
		if s == a {
			return true
		}
	}
	return false
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

func main() {
	root := flag.String("root", ".", "katalog główny repozytorium")
	flag.Parse()
	files := flag.Args()
	if len(files) == 0 {
		filepath.WalkDir(filepath.Join(*root, "testdata", "corpus"), func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(p, ".md") {
				files = append(files, p)
			}
			return nil
		})
		sort.Strings(files)
	}
	bad := 0
	for _, p := range files {
		src, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		for _, f := range check(src) {
			fmt.Printf("%s:%s\n", p, f)
			bad++
		}
	}
	fmt.Printf("%d files, %d findings\n", len(files), bad)
	if bad > 0 {
		os.Exit(1)
	}
}
