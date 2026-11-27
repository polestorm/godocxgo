package docx

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "zapisz wzorce korpusu (*.model.txt, *.losses.txt) od nowa")

// TestCorpus czyta każdy dokument korpusu własnego i porównuje model oraz raport strat ze wzorcami leżącymi obok
// dokumentu. Wzorce zmienia się przez -update i przegląd różnicy.
// REQ: PAR-001 LOSS-002 LOSS-004
func TestCorpus(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(corpusRoot, "corpus", "*", "*.doc[xm]"))
	if len(files) == 0 {
		t.Fatal("brak dokumentów korpusu")
	}
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		doc, losses, err := read(data)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		base := strings.TrimSuffix(p, filepath.Ext(p))
		for suffix, got := range map[string]string{".model.txt": dump(doc), ".losses.txt": dumpLosses(losses)} {
			if *update {
				if err := os.WriteFile(base+suffix, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			want, err := os.ReadFile(base + suffix)
			if err != nil {
				t.Errorf("%s: brak wzorca (go test ./docx -run TestCorpus -update)", base+suffix)
				continue
			}
			if string(want) != got {
				t.Errorf("%s: wynik różni się od wzorca; pierwsza różnica: %s", base+suffix, firstDifference(string(want), got))
			}
		}
	}
}

func firstDifference(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) && i < len(g); i++ {
		if w[i] != g[i] {
			return "wiersz " + itoa(i+1) + ": wzorzec " + w[i] + " | jest " + g[i]
		}
	}
	return "różna liczba wierszy"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

// TestCorpusLabelsAgainstWord porównuje etykiety numeracji dokumentów korpusu z tymi, które pokazuje Word: pliki
// *.labels.txt obok dokumentów zapisuje tools/corpus/labels-mac.sh (wiersz „etykieta<TAB>tekst” na akapit Worda).
// Porównywany jest ciąg niepustych etykiet w kolejności dokumentu; akapity bez numeru Word i model dzielą inaczej
// (znaczniki końca wiersza tabeli), więc nie są zestawiane.
// REQ: LST-008
func TestCorpusLabelsAgainstWord(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(corpusRoot, "corpus", "*", "*.labels.txt"))
	if len(files) == 0 {
		t.Fatal("brak etykiet z Worda (tools/corpus/labels-mac.sh)")
	}
	total := 0
	for _, p := range files {
		word, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var want []string
		for _, line := range strings.Split(string(word), "\n") {
			if label, _, ok := strings.Cut(line, "\t"); ok && label != "" {
				want = append(want, label)
			}
		}
		data, err := os.ReadFile(strings.TrimSuffix(p, ".labels.txt") + ".docx")
		if err != nil {
			t.Fatal(err)
		}
		doc, _, err := read(data)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, para := range Paragraphs(doc.Body) {
			if para.Numbering != nil && para.Numbering.Label != "" {
				got = append(got, para.Numbering.Label)
			}
		}
		total += len(want)
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s: etykiety inne niż w Wordzie:\n   jest %q\n   Word %q", p, got, want)
		}
	}
	t.Logf("%d dokumentów, %d etykiet zgodnych z Wordem", len(files), total)
}
