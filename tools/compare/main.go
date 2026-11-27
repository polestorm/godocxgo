// Command compare porównuje Markdown zapisany przez godocxgo z tym, co z tego samego dokumentu robi pandoc
// (kryterium K3, ADR 0001). pandoc jest programem zewnętrznym, uruchamianym jako czarna skrzynka
// (`pandoc -f docx -t gfm --wrap=none`); jego kodu nie czytamy (docs/provenance.md).
//
// Dla każdego dokumentu z testdata/corpus narzędzie uruchamia pandoc i rozkłada jego wynik na bloki (gomdgo).
// Gdy obok dokumentu leży wzorzec godocxgo (ta sama nazwa z rozszerzeniem .md, zapisywany przez TestCorpus),
// porównuje oba ciągi bloków: tekst akapitów po normalizacji i strukturę (poziomy nagłówków, zagnieżdżenie list,
// kształt tabel). Bez wzorca wiersz podaje same liczby pandoc. Metoda: docs/testing.md, „Porównanie z pandoc”.
//
// Użycie (z katalogu głównego repozytorium):
//
//	go -C tools/compare run . -root ../..                                   # tabela na wyjście
//	go -C tools/compare run . -root ../.. -out ../../docs/results/compare-pandoc.tsv
//	go -C tools/compare run . -root ../.. -diff word-win/01-procedure.docx  # różnice jednego dokumentu
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// pandocVersion zwraca pierwszy wiersz `pandoc --version`, np. "pandoc 3.14".
func pandocVersion() (string, error) {
	out, err := exec.Command("pandoc", "--version").Output()
	if err != nil {
		return "", fmt.Errorf("pandoc: %w", err)
	}
	line, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(line), nil
}

// runPandoc zwraca Markdown, który pandoc zapisuje dla dokumentu; obrazów nie wypakowuje.
func runPandoc(docx string) ([]byte, error) {
	cmd := exec.Command("pandoc", "-f", "docx", "-t", "gfm", "--wrap=none", docx)
	cmd.Stderr = nil
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("pandoc %s: %w", docx, err)
	}
	return out, nil
}

func isWordFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".docx", ".docm":
		return true
	}
	return false
}

func count(bs []block, pred func(block) bool) int {
	n := 0
	for _, b := range bs {
		if pred(b) {
			n++
		}
	}
	return n
}

func main() {
	root := flag.String("root", ".", "katalog główny repozytorium")
	out := flag.String("out", "", "plik TSV z wynikiem (domyślnie wyjście standardowe)")
	diff := flag.String("diff", "", "pokaż różnice dla jednego dokumentu (ścieżka względem testdata/corpus)")
	flag.Parse()

	version, err := pandocVersion()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	corpus := filepath.Join(*root, "testdata", "corpus")
	var docs []string
	filepath.WalkDir(corpus, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && isWordFile(p) {
			docs = append(docs, p)
		}
		return nil
	})
	sort.Strings(docs)

	var b strings.Builder
	fmt.Fprintf(&b, "# %s; pandoc -f docx -t gfm --wrap=none; bloki przez gomdgo\n", version)
	b.WriteString("# dokument\tpandoc: nagłówki\takapity\tpozycje list\ttabele\tgodocxgo: bloki tekstu\tten sam tekst\tta sama struktura\ttabele zgodne\tudział tekstu\tudział struktury\n")
	var total result
	compared := 0
	for _, p := range docs {
		rel, _ := filepath.Rel(corpus, p)
		rel = filepath.ToSlash(rel)
		md, err := runPandoc(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		theirs := blocks(md)
		fmt.Fprintf(&b, "%s\t%d\t%d\t%d\t%d", rel,
			count(theirs, func(x block) bool { return x.kind == "heading" }),
			count(theirs, func(x block) bool { return x.kind == "paragraph" && x.depth == 0 }),
			count(theirs, func(x block) bool { return x.kind == "paragraph" && x.depth > 0 }),
			count(theirs, func(x block) bool { return x.kind == "table" }))
		golden, err := os.ReadFile(strings.TrimSuffix(p, filepath.Ext(p)) + ".md")
		if err != nil {
			b.WriteString("\t—\t—\t—\t—\t—\t—\n")
			continue
		}
		r := compare(blocks(golden), theirs)
		compared++
		total.oursText += r.oursText
		total.theirsText += r.theirsText
		total.sameText += r.sameText
		total.sameStructure += r.sameStructure
		total.oursTables += r.oursTables
		total.theirsTables += r.theirsTables
		total.sameTables += r.sameTables
		fmt.Fprintf(&b, "\t%d\t%d\t%d\t%d\t%.4f\t%.4f\n", r.oursText, r.sameText, r.sameStructure, r.sameTables, r.textShare(), r.structureShare())
		if *diff == rel {
			for _, d := range r.differences {
				fmt.Printf("%s\n  godocxgo: %s\n  pandoc:   %s\n", d.kind, d.ours, d.theirs)
			}
		}
	}
	if compared > 0 {
		fmt.Fprintf(&b, "# razem (%d dokumentów ze wzorcem)\t\t\t\t\t%d\t%d\t%d\t%d\t%.4f\t%.4f\n", compared,
			total.oursText, total.sameText, total.sameStructure, total.sameTables, total.textShare(), total.structureShare())
	} else {
		fmt.Fprintf(&b, "# razem: dokumentów %d, żaden nie ma jeszcze wzorca godocxgo (.md)\n", len(docs))
	}
	if *diff != "" {
		return
	}
	if *out == "" {
		fmt.Print(b.String())
		return
	}
	if err := os.WriteFile(*out, []byte(b.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
