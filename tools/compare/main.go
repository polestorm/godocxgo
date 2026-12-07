// Command compare porównuje Markdown zapisany przez godocxgo z tym, co z tego samego dokumentu robi pandoc
// (kryterium K3, ADR 0001). pandoc jest programem zewnętrznym, uruchamianym jako czarna skrzynka
// (`pandoc -f docx -t gfm --wrap=none --template metadata.gfm`); jego kodu nie czytamy (docs/provenance.md).
//
// Narzędzie czyta każdy dokument zestawu przez godocxgo i zapisuje go dwa razy: z opcjami, które dają ten sam
// zapis numeracji co pandoc (DropHeadingNumbers i SimplifyListLabels), i z opcjami domyślnymi. Oba wyniki oraz
// wynik pandoc rozkłada na bloki (gomdgo) i porównuje: tekst akapitów po normalizacji i strukturę (poziomy
// nagłówków, zagnieżdżenie list, kształt tabel). Metoda: docs/testing.md, „Porównanie z pandoc”.
//
// Użycie (z katalogu głównego repozytorium):
//
//	go -C tools/compare run . -root ../..                                   # korpus własny, tabela na wyjście
//	go -C tools/compare run . -root ../.. -out ../../docs/results/compare-pandoc.tsv
//	go -C tools/compare run . -root ../.. -set fetched -out ../../docs/results/compare-pandoc-fetched.tsv
//	go -C tools/compare run . -root ../.. -diff word-win/01-procedure.docx  # różnice jednego dokumentu
//
// Dokumenty spoza repozytorium (np. próba u odbiorcy, kryterium K8) podaje -list: plik z jedną ścieżką bezwzględną
// w wierszu. -losses zapisuje dla każdego dokumentu kod błędu albo straty czytania i zapisu (opcje domyślne)
// z liczbą wystąpień. Wynik takiego przebiegu zawiera ścieżki i zostaje poza repozytorium; do dokumentów trafiają
// tylko liczby i kody strat (.claude/CLAUDE.md, GODOCXGO_PRIVATE_CORPUS).
//
//	go -C tools/compare run . -root ../.. -list /ścieżka/lista.txt -out /ścieżka/compare.tsv -losses /ścieżka/losses.tsv
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/mdwriter"
	"github.com/polestorm/gozipgo/zipreader"
)

// pandocTimeout to czas, po którym dokument liczy się jako nieprzeczytany przez pandoc.
const pandocTimeout = 2 * time.Minute

// pandocVersion zwraca pierwszy wiersz `pandoc --version`, np. "pandoc 3.14".
func pandocVersion() (string, error) {
	out, err := exec.Command("pandoc", "--version").Output()
	if err != nil {
		return "", fmt.Errorf("pandoc: %w", err)
	}
	line, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(line), nil
}

// runPandoc zwraca Markdown, który pandoc zapisuje dla dokumentu; obrazów nie wypakowuje. Szablon dopisuje przed
// treścią to, co pandoc przenosi z treści do metadanych (akapity o stylach Title, Subtitle, Author, Date,
// Abstract), bo bez niego te akapity znikają z wyniku.
func runPandoc(template, docx string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), pandocTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "pandoc", "-f", "docx", "-t", "gfm", "--wrap=none", "--template", template, docx).Output()
	if err != nil {
		return nil, fmt.Errorf("pandoc %s: %w", docx, err)
	}
	return out, nil
}

// pandocOptions to opcje pisarza, przy których numery nagłówków i etykiety list są zapisane tak jak w pandoc.
var pandocOptions = mdwriter.Options{DropHeadingNumbers: true, SimplifyListLabels: true}

// write czyta dokument przez godocxgo i zapisuje go z podanymi opcjami; zwraca też straty czytania i zapisu.
func write(path string, opts mdwriter.Options) (md []byte, read, written []docx.Loss, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, nil, nil, err
	}
	doc, read, err := docx.Read(f, info.Size(), docx.Options{MaxElements: -1})
	if err != nil {
		return nil, nil, nil, err
	}
	md, written = mdwriter.Write(doc, opts)
	return md, read, written, nil
}

// errorCode zwraca stały kod błędu godocxgo albo gozipgo; inny błąd (np. odczytu pliku) jako "io".
func errorCode(err error) string {
	var de *docx.Error
	var ze *zipreader.Error
	switch {
	case errors.As(err, &de):
		return de.Code
	case errors.As(err, &ze):
		return ze.Code
	}
	return "io"
}

// lossCounts zapisuje straty jako „kod×liczba” w kolejności kodów.
func lossCounts(losses []docx.Loss) string {
	n := map[string]int{}
	for _, l := range losses {
		n[l.Code]++
	}
	codes := make([]string, 0, len(n))
	for c := range n {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	for i, c := range codes {
		codes[i] = fmt.Sprintf("%s×%d", c, n[c])
	}
	return strings.Join(codes, " ")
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

// row to wynik jednego dokumentu: porównanie z opcjami zgodnymi z pandoc i z opcjami domyślnymi albo powód,
// dla którego dokumentu nie porównano.
type row struct {
	skipped            string // "godocxgo" albo "pandoc": kto nie przeczytał dokumentu
	pandocReads        bool   // dla dokumentu, którego nie przyjmuje godocxgo: czy pandoc daje wynik
	theirs             []block
	matched, plain     result
	oursErr, theirsErr error
	// Wzory: ile zapisał każdy program i ile ma identyczny zapis LaTeX (bez białych znaków).
	oursFormulas, theirsFormulas, sameFormulas int
	// Surowy HTML: w zapisie godocxgo z opcjami domyślnymi i w zapisie pandoc.
	oursHTML, theirsHTML htmlCount
	// Straty godocxgo: czytania i zapisu z opcjami domyślnymi.
	readLosses, writeLosses []docx.Loss
}

func measure(template, path string) row {
	ours, _, _, err := write(path, pandocOptions)
	if err != nil {
		_, perr := runPandoc(template, path)
		return row{skipped: "godocxgo", oursErr: err, pandocReads: perr == nil}
	}
	plain, readLosses, writeLosses, _ := write(path, mdwriter.Options{})
	md, err := runPandoc(template, path)
	if err != nil {
		return row{skipped: "pandoc", theirsErr: err, readLosses: readLosses, writeLosses: writeLosses}
	}
	oursHTML, theirsHTML := rawHTML(plain), rawHTML(md)
	md, theirsTeX := formulas(md)
	ours, oursTeX := formulas(ours)
	plain, _ = formulas(plain)
	theirs := blocks(md)
	return row{theirs: theirs, matched: compare(blocks(ours), theirs), plain: compare(blocks(plain), theirs),
		oursFormulas: len(oursTeX), theirsFormulas: len(theirsTeX), sameFormulas: sameFormulas(oursTeX, theirsTeX),
		oursHTML: oursHTML, theirsHTML: theirsHTML, readLosses: readLosses, writeLosses: writeLosses}
}

func main() {
	root := flag.String("root", ".", "katalog główny repozytorium")
	set := flag.String("set", "corpus", "zestaw dokumentów: katalog w testdata (corpus albo fetched)")
	out := flag.String("out", "", "plik TSV z wynikiem (domyślnie wyjście standardowe)")
	diff := flag.String("diff", "", "pokaż różnice dla jednego dokumentu (ścieżka względem zestawu) albo dla wszystkich (all)")
	jobs := flag.Int("jobs", 4, "ile dokumentów naraz")
	list := flag.String("list", "", "plik z listą dokumentów (jedna ścieżka bezwzględna w wierszu) zamiast zestawu z testdata")
	lossesOut := flag.String("losses", "", "plik TSV ze stratami albo kodem błędu każdego dokumentu")
	flag.Parse()

	version, err := pandocVersion()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	template, _ := filepath.Abs(filepath.Join(*root, "tools", "compare", "metadata.gfm"))
	corpus := filepath.Join(*root, "testdata", *set)
	var docs []string
	if *list != "" {
		b, err := os.ReadFile(*list)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
				docs = append(docs, line)
			}
		}
		*set = "z listy " + *list
	} else {
		filepath.WalkDir(corpus, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && isWordFile(p) {
				docs = append(docs, p)
			}
			return nil
		})
	}
	sort.Strings(docs)
	name := func(p string) string {
		if *list != "" {
			return p
		}
		rel, _ := filepath.Rel(corpus, p)
		return filepath.ToSlash(rel)
	}

	if *diff != "" {
		for _, p := range docs {
			if name(p) != *diff && *diff != "all" {
				continue
			}
			r := measure(template, p)
			if *diff == "all" {
				fmt.Println("== " + name(p))
			}
			if r.skipped != "" {
				fmt.Println("nie porównano:", r.skipped, r.oursErr, r.theirsErr)
			}
			for _, d := range r.matched.differences {
				fmt.Printf("%s\n  godocxgo: %s\n  pandoc:   %s\n", d.kind, d.ours, d.theirs)
			}
		}
		return
	}

	rows := make([]row, len(docs))
	var wg sync.WaitGroup
	next := make(chan int)
	for w := 0; w < max(*jobs, 1); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				rows[i] = measure(template, docs[i])
			}
		}()
	}
	for i := range docs {
		next <- i
	}
	close(next)
	wg.Wait()

	if *lossesOut != "" {
		var l strings.Builder
		l.WriteString("# dokument\tbłąd godocxgo\tstraty czytania\tstraty zapisu (opcje domyślne)\n")
		for i, p := range docs {
			r := rows[i]
			code := ""
			if r.oursErr != nil {
				code = errorCode(r.oursErr)
			}
			fmt.Fprintf(&l, "%s\t%s\t%s\t%s\n", name(p), code, lossCounts(r.readLosses), lossCounts(r.writeLosses))
		}
		if err := os.WriteFile(*lossesOut, []byte(l.String()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}

	setName := "testdata/" + *set
	if *list != "" {
		setName = *set
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s; pandoc -f docx -t gfm --wrap=none --template tools/compare/metadata.gfm; zestaw %s; bloki przez gomdgo\n", version, setName)
	b.WriteString("# dokument\tpandoc: nagłówki\takapity\tpozycje list\ttabele\tgodocxgo: bloki tekstu\tten sam tekst\tta sama struktura\ttabele\ttabele zgodne\tudział tekstu\tudział struktury\topcje domyślne: udział tekstu\tudział struktury\n")
	var total, totalPlain result
	why := map[string]int{}
	compared, byUs, byPandoc, byUsPandocReads := 0, 0, 0, 0
	oursFormulas, theirsFormulas, same := 0, 0, 0
	var oursHTML, theirsHTML htmlCount
	oursHTMLDocs, theirsHTMLDocs := 0, 0
	for i, p := range docs {
		r := rows[i]
		switch r.skipped {
		case "godocxgo":
			byUs++
			pandoc := "pandoc też nie"
			if r.pandocReads {
				byUsPandocReads++
				pandoc = "pandoc daje wynik"
			}
			fmt.Fprintf(&b, "%s\tnie porównano: godocxgo nie przyjmuje dokumentu (%s)\n", name(p), pandoc)
			continue
		case "pandoc":
			byPandoc++
			fmt.Fprintf(&b, "%s\tnie porównano: pandoc nie przyjmuje dokumentu\n", name(p))
			continue
		}
		compared++
		oursFormulas, theirsFormulas, same = oursFormulas+r.oursFormulas, theirsFormulas+r.theirsFormulas, same+r.sameFormulas
		total.add(r.matched)
		for _, x := range []struct {
			h    htmlCount
			sum  *htmlCount
			docs *int
		}{{r.oursHTML, &oursHTML, &oursHTMLDocs}, {r.theirsHTML, &theirsHTML, &theirsHTMLDocs}} {
			x.sum.blocks, x.sum.inline, x.sum.tables = x.sum.blocks+x.h.blocks, x.sum.inline+x.h.inline, x.sum.tables+x.h.tables
			if x.h.any() {
				*x.docs++
			}
		}
		causes(r.matched.differences, why)
		totalPlain.add(r.plain)
		m := r.matched
		fmt.Fprintf(&b, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%.4f\t%.4f\t%.4f\t%.4f\n", name(p),
			count(r.theirs, func(x block) bool { return x.kind == "heading" }),
			count(r.theirs, func(x block) bool { return x.kind == "paragraph" && x.depth == 0 }),
			count(r.theirs, func(x block) bool { return x.kind == "paragraph" && x.depth > 0 }),
			m.theirsTables, m.oursText, m.sameText, m.sameStructure, m.oursTables, m.sameTables,
			m.textShare(), m.structureShare(), r.plain.textShare(), r.plain.structureShare())
	}
	fmt.Fprintf(&b, "# razem: %d dokumentów, porównanych %d, nieprzyjętych przez godocxgo %d (z nich pandoc daje wynik dla %d), przez pandoc %d\n", len(docs), compared, byUs, byUsPandocReads, byPandoc)
	fmt.Fprintf(&b, "# razem, opcje zgodne z pandoc: bloki tekstu godocxgo %d, pandoc %d, ten sam tekst %d z %d (%.4f); ta sama struktura %d z %d (%.4f); tabele godocxgo %d, pandoc %d, zgodne %d\n",
		total.oursText, total.theirsText, total.sameText, total.textOf, total.textShare(),
		total.sameStructure+total.sameTables, total.structureOf, total.structureShare(), total.oursTables, total.theirsTables, total.sameTables)
	fmt.Fprintf(&b, "# razem, opcje domyślne: ten sam tekst %d z %d (%.4f); ta sama struktura %d z %d (%.4f)\n",
		totalPlain.sameText, totalPlain.textOf, totalPlain.textShare(),
		totalPlain.sameStructure+totalPlain.sameTables, totalPlain.structureOf, totalPlain.structureShare())
	fmt.Fprintf(&b, "# wzory (w tekście bloku każdy wzór to znak %s; opcje zgodne z pandoc): godocxgo %d, pandoc %d, z identycznym zapisem LaTeX bez białych znaków %d\n",
		formulaMark, oursFormulas, theirsFormulas, same)
	fmt.Fprintf(&b, "# surowy HTML (komentarze się nie liczą; godocxgo z opcjami domyślnymi): godocxgo w %d dokumentach (bloki %d, w wierszu %d, tabele %d), pandoc w %d dokumentach (bloki %d, w wierszu %d, tabele %d)\n",
		oursHTMLDocs, oursHTML.blocks, oursHTML.inline, oursHTML.tables, theirsHTMLDocs, theirsHTML.blocks, theirsHTML.inline, theirsHTML.tables)
	b.WriteString("# różnice tekstu według przyczyn (opcje zgodne z pandoc; podział przybliżony):")
	for _, c := range causeOrder {
		fmt.Fprintf(&b, " %s %d;", c, why[c])
	}
	b.WriteString("\n")
	if *out == "" {
		fmt.Print(b.String())
		return
	}
	if err := os.WriteFile(*out, []byte(b.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
