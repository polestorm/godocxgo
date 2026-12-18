package main

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

// TestBlocks sprawdza rozkład na bloki: nagłówek z poziomem, akapit z tekstem bez znaczników i bez surowego HTML
// w wierszu, pozycje list z głębokością, tabela GFM i tabela HTML z kształtem, komentarz HTML pominięty.
func TestBlocks(t *testing.T) {
	src := "# Cel  i zakres\n\nTekst **gruby** z <span class=\"mark\">tłem</span> i `kodem`.\n\n" +
		"1.  raz\n\n    - w środku\n\n2.  dwa\n\n<!-- -->\n\n- osobna\n\n" +
		"| a | b |\n|---|---|\n| 1 | 2 |\n| 3 | 4 |\n\n" +
		"<table><tr><th>x</th></tr><tr><td colspan=\"2\">y</td><td>z</td></tr></table>\n"
	want := []block{
		{kind: "heading", text: "Cel i zakres", level: 1},
		{kind: "paragraph", text: "Tekst gruby z tłem i kodem."},
		{kind: "paragraph", text: "raz", depth: 1, ordered: true},
		{kind: "paragraph", text: "w środku", depth: 2},
		{kind: "paragraph", text: "dwa", depth: 1, ordered: true},
		{kind: "paragraph", text: "osobna", depth: 1},
		{kind: "table", rows: 3, cols: 2},
		{kind: "table", rows: 2, cols: 2},
	}
	got := blocks([]byte(src))
	if !reflect.DeepEqual(got, want) {
		t.Errorf("bloki:\n jest:        %+v\n oczekiwane:  %+v", got, want)
	}
}

// TestCompare sprawdza liczby K3 na przykładzie: jeden akapit zgubiony, jeden nagłówek o innym poziomie, jedna
// tabela o innym kształcie.
func TestCompare(t *testing.T) {
	ours := blocks([]byte("# A\n\npierwszy\n\n### B\n\ntrzeci\n\n| a |\n|---|\n| 1 |\n"))
	theirs := blocks([]byte("# A\n\npierwszy\n\ndrugi\n\n## B\n\ntrzeci\n\n| a | b |\n|---|---|\n| 1 | 2 |\n"))
	r := compare(ours, theirs)
	if r.oursText != 4 || r.theirsText != 5 || r.sameText != 4 || r.sameStructure != 3 || r.sameTables != 0 {
		t.Fatalf("wynik: %+v", r)
	}
	if got := r.textShare(); got != 0.8 {
		t.Errorf("udział tekstu %v, oczekiwane 0.8", got)
	}
	if got := r.structureShare(); got != 0.6 {
		t.Errorf("udział struktury %v, oczekiwane 0.6", got)
	}
	kinds := []string{}
	for _, d := range r.differences {
		kinds = append(kinds, d.kind)
	}
	if want := []string{"only-pandoc", "structure", "table", "table"}; !reflect.DeepEqual(kinds, want) {
		t.Errorf("różnice %v, oczekiwane %v", kinds, want)
	}
	if same := compare(theirs, theirs); same.textShare() != 1 || same.structureShare() != 1 || len(same.differences) != 0 {
		t.Errorf("dokument porównany ze sobą: %+v", same)
	}
}

// TestPandocOnCorpus uruchamia pandoc na dokumencie korpusu i sprawdza, że rozkład na bloki widzi jego nagłówki
// i tabelę. Bez programu pandoc test jest pomijany.
func TestPandocOnCorpus(t *testing.T) {
	if _, err := exec.LookPath("pandoc"); err != nil {
		t.Skip("pandoc nie jest zainstalowany")
	}
	template, _ := filepath.Abs("metadata.gfm")
	md, err := runPandoc(template, "../../testdata/corpus/word-win/01-procedure.docx")
	if err != nil {
		t.Fatal(err)
	}
	bs := blocks(md)
	found := false
	for _, b := range bs {
		if b.kind == "heading" && b.level == 1 && b.text == "Cel i zakres" {
			found = true
		}
	}
	if len(bs) == 0 || bs[0].text != "Nadzór nad dokumentami i zapisami" {
		t.Error("brak tytułu dokumentu z metadanych pandoc na początku")
	}
	if !found {
		t.Error("brak nagłówka pierwszego poziomu „Cel i zakres”")
	}
	if count(bs, func(b block) bool { return b.kind == "table" }) == 0 {
		t.Error("brak tabeli")
	}
}

// TestBlocksForComparison sprawdza rzeczy, które porównanie wyrównuje między zapisami: pusty wiersz nagłówka
// tabeli nie liczy się jako wiersz, tekst zastępczy obrazu nie jest tekstem akapitu, odnośnik wewnętrzny
// zapisany w odnośniku zostawia sam tekst, a przypis jest blokiem z własnym tekstem bez znacznika w akapicie.
func TestBlocksForComparison(t *testing.T) {
	src := "|   |   |\n|---|---|\n| a | b |\n\nPrzed ![opis](x.png) po[^1].\n\n[Wstęp [3](#wstep)](#wstep)\n\n[^1]: Treść przypisu.\n"
	want := []block{
		{kind: "table", rows: 1, cols: 2},
		{kind: "paragraph", text: "Przed po."},
		{kind: "paragraph", text: "Wstęp 3"},
		{kind: "paragraph", text: "Treść przypisu."},
	}
	if got := blocks([]byte(src)); !reflect.DeepEqual(got, want) {
		t.Errorf("bloki:\n jest:        %+v\n oczekiwane:  %+v", got, want)
	}
}

// TestAlignLarge sprawdza dopasowanie dużych dokumentów przez kotwice: te same bloki z jednym wstawionym po
// stronie pandoc dają wszystkie pary.
func TestAlignLarge(t *testing.T) {
	var a, b []block
	for i := 0; i < 9000; i++ {
		x := block{kind: "paragraph", text: "akapit " + strconv.Itoa(i)}
		a = append(a, x)
		if i == 5000 {
			b = append(b, block{kind: "paragraph", text: "wstawiony"})
		}
		b = append(b, x)
	}
	a[0].text, b[len(b)-1].text = "inny początek", "inny koniec" // bez wspólnego początku i końca
	if len(a)*len(b) <= maxCells {
		t.Fatal("przypadek nie przekracza progu")
	}
	if r := compare(a, b); r.sameText != 8998 || len(r.differences) != 5 {
		t.Errorf("par %d, różnic %d", r.sameText, len(r.differences))
	}
}

// TestCauses sprawdza podział różnic tekstu według przyczyn na przykładach każdej z nich.
func TestCauses(t *testing.T) {
	ds := []difference{
		{"only-ours", "\uf0a7 punkt", ""}, {"only-pandoc", "", "▪ punkt"},
		{"only-ours", "DZIAŁ II", ""}, {"only-pandoc", "", "Dział II"},
		{"structure", "", ""},
		{"only-ours", "a2+b2", ""}, {"only-pandoc", "", "$a^{2} + b^{2}$"},
		{"only-ours", "Tytuł", ""}, {"only-pandoc", "", "####### Tytuł"},
		{"only-ours", "x < 0", ""}, {"only-pandoc", "", "*x *< 0"},
		{"only-ours", "a.b", ""}, {"only-pandoc", "", "a. b"},
		{"only-ours", "pole tekstowe", ""}, {"only-pandoc", "", "tekst ukryty"}, {"only-pandoc", "", "\\frac{1}{2}"},
	}
	got := map[string]int{}
	causes(ds, got)
	want := map[string]int{causeSymbol: 1, causeCase: 1, causeMath: 2, causeHeading: 1, causeEmphasis: 1, causeOther: 1, causeOnlyOurs: 1, causeOnlyPandoc: 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("przyczyny %v, oczekiwane %v", got, want)
	}
}

// TestFormulas: wzory w wierszu, wystawione, w bloku math i w zapisie pandoc $`…`$ czyta gomdgo i zastępuje je znak
// wzoru; kwoty w dolarach, dolar z ukośnikiem, kod w wierszu i inne bloki kodu zostają.
func TestFormulas(t *testing.T) {
	src := "Pole $S = \\pi r^{2}$ i $$\\frac{a}{b}$$, cena $5 i $10.\n\nKod `$kod$` i znak \\$x$ i $a\\$b$1 koniec$.\n\n" +
		"``` math\nx &= 1 \\\\\ny &= 2\n```\n\n```go\n$x$`\n```\n\n- $$\na\n$$ i $`\\sqrt{x}`$2 oraz ```$`k`$``` w wierszu\n\n$`\\mathbb{\\ R}\\`$$`(1)`$\n"
	got, tex := blocksAndFormulas([]byte(src))
	var texts []string
	for _, b := range got {
		texts = append(texts, b.text)
	}
	want := []string{"Pole ⟦wzór⟧ i ⟦wzór⟧, cena $5 i $10.", "Kod $kod$ i znak $x$ i ⟦wzór⟧.", "⟦wzór⟧", "$x$`", "⟦wzór⟧ i ⟦wzór⟧2 oraz $`k`$ w wierszu", "⟦wzór⟧ ⟦wzór⟧"}
	if !reflect.DeepEqual(texts, want) {
		t.Errorf("bloki:\n jest  %q\n chcę  %q", texts, want)
	}
	wantTeX := []string{`S=\pir^{2}`, `\frac{a}{b}`, `a\$b$1koniec`, `x&=1\\y&=2`, "a", `\sqrt{x}`, `\mathbb{\R}\`, "(1)"}
	if !reflect.DeepEqual(tex, wantTeX) {
		t.Errorf("wzory: %q, chcę %q", tex, wantTeX)
	}
	if n := sameFormulas(tex, []string{"a", "a", `\frac{a}{b}`, "b"}); n != 2 {
		t.Errorf("wspólne wzory: %d", n)
	}
}

// TestRawHTML sprawdza liczenie surowego HTML: blok, tabela, element w wierszu; komentarz się nie liczy.
func TestRawHTML(t *testing.T) {
	got := rawHTML([]byte("<table><tr><td>a</td></tr></table>\n\ntekst <mark>b</mark>\n\n<div>c</div>\n\n<!-- d -->\n\nzwykły tekst\n"))
	if want := (htmlCount{blocks: 2, inline: 2, tables: 1}); got != want {
		t.Errorf("rawHTML = %+v, ma być %+v", got, want)
	}
	if rawHTML([]byte("# nagłówek\n\n- a\n- b\n")).any() {
		t.Error("Markdown bez HTML ma surowy HTML")
	}
}
