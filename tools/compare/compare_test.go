package main

import (
	"os/exec"
	"reflect"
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
	if want := []string{"only-pandoc", "structure", "table"}; !reflect.DeepEqual(kinds, want) {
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
	md, err := runPandoc("../../testdata/corpus/word-win/01-procedure.docx")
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
	if !found {
		t.Error("brak nagłówka pierwszego poziomu „Cel i zakres”")
	}
	if count(bs, func(b block) bool { return b.kind == "table" }) == 0 {
		t.Error("brak tabeli")
	}
}
