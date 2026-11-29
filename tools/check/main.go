// Command check sprawdza, czy Markdown zapisany przez godocxgo jest bezpieczny i czytelny dla gomdgo (kryterium K6,
// ADR 0001): parsuje każdy plik przez gomdgo z ustawieniami domyślnymi i zgłasza surowy HTML, adresy ze schematem
// spoza listy dozwolonych, błąd renderowania oraz wynik HTML, który różni się między dwoma przebiegami.
//
// Zależność od gomdgo jest tylko tutaj, nie w bibliotece. Użycie (z katalogu głównego repozytorium):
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
)

// check zwraca znaleziska dla jednego dokumentu Markdown, w kolejności dokumentu.
func check(src []byte) []finding {
	var out []finding
	conv := markdown.New(markdown.Config{Enable: markdown.Footnotes}) // przypisy: zapis mdwriter (MD-016)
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
	first, err := doc.HTML()
	if err != nil {
		return append(out, finding{codeRender, 0, 0, err.Error()})
	}
	second, err := conv.Render(src)
	if err != nil || !bytes.Equal(first, second) {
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
