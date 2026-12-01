package mdwriter

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/internal/docxtest"
)

// Dokument z kryterium K7: 200 stron z 50 obrazami. Strona to nagłówek, sześć akapitów po około 80 wyrazów
// z wyróżnieniami i odnośnikiem, lista pięciu pozycji i przypis; co czwarta strona ma tabelę 8 × 5 i obraz 64 KiB.
// Treść jest wymyślona i powstaje z licznika, więc dokument jest co do bajta ten sam w każdym przebiegu.
const (
	largePages  = 200
	largeImages = 50
)

func largeDocument() []byte {
	const (
		relsNS = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
		types  = "application/vnd.openxmlformats-officedocument.wordprocessingml."
		head   = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	)
	words := strings.Fields("procedura opisuje sposób nadzoru nad dokumentem od chwili jego opracowania przez sprawdzenie i zatwierdzenie " +
		"do wycofania z użytku a każda zmiana wymaga zapisu kto ją wprowadził kiedy oraz z jakiego powodu & czy wynik < oczekiwany")
	seed := uint32(1)
	next := func() uint32 {
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		return seed
	}
	sentence := func(n int) string {
		var b strings.Builder
		for i := 0; i < n; i++ {
			if i > 0 {
				b.WriteByte(' ')
			}
			w := words[next()%uint32(len(words))]
			b.WriteString(strings.NewReplacer("&", "&amp;", "<", "&lt;").Replace(w))
		}
		return b.String()
	}
	run := func(props, text string) string {
		return `<w:r><w:rPr>` + props + `</w:rPr><w:t xml:space="preserve">` + text + `</w:t></w:r>`
	}
	var body, footnotes, docRels strings.Builder
	docRels.WriteString(`<Relationship Id="num" Type="` + relsNS + `numbering" Target="numbering.xml"/>` +
		`<Relationship Id="fn" Type="` + relsNS + `footnotes" Target="footnotes.xml"/>` +
		`<Relationship Id="link" Type="` + relsNS + `hyperlink" Target="https://example.org/procedury" TargetMode="External"/>`)
	parts := []docxtest.Part{}
	images := 0
	for page := 1; page <= largePages; page++ {
		body.WriteString(`<w:p><w:pPr><w:outlineLvl w:val="` + strconv.Itoa(page%3) + `"/></w:pPr>` + run("", "Rozdział "+strconv.Itoa(page)+" "+sentence(4)) + `</w:p>`)
		for i := 0; i < 6; i++ {
			body.WriteString(`<w:p>` + run("", sentence(30)+" ") + run("<w:b/>", sentence(5)) + run("", " "+sentence(20)+" ") + run("<w:i/>", sentence(5)) +
				`<w:hyperlink r:id="link">` + run("", " "+sentence(3)) + `</w:hyperlink>` + run("", " "+sentence(17)+"."))
			if i == 0 {
				body.WriteString(`<w:r><w:footnoteReference w:id="` + strconv.Itoa(page+1) + `"/></w:r>`)
				footnotes.WriteString(`<w:footnote w:id="` + strconv.Itoa(page+1) + `"><w:p>` + run("", sentence(15)) + `</w:p></w:footnote>`)
			}
			body.WriteString(`</w:p>`)
		}
		for i := 0; i < 5; i++ {
			body.WriteString(`<w:p><w:pPr><w:numPr><w:ilvl w:val="` + strconv.Itoa(i%2) + `"/><w:numId w:val="1"/></w:numPr></w:pPr>` + run("", sentence(12)) + `</w:p>`)
		}
		if page%4 != 0 {
			continue
		}
		body.WriteString(`<w:tbl><w:tblGrid>` + strings.Repeat(`<w:gridCol/>`, 5) + `</w:tblGrid>`)
		for r := 0; r < 8; r++ {
			body.WriteString(`<w:tr>`)
			for c := 0; c < 5; c++ {
				body.WriteString(`<w:tc><w:p>` + run("", sentence(4)) + `</w:p></w:tc>`)
			}
			body.WriteString(`</w:tr>`)
		}
		body.WriteString(`</w:tbl>`)
		images++
		id := "img" + strconv.Itoa(images)
		body.WriteString(`<w:p><w:r><w:pict><v:shape xmlns:v="urn:schemas-microsoft-com:vml"><v:imagedata r:id="` + id + `" o:title="Rysunek ` + strconv.Itoa(images) +
			`" xmlns:o="urn:schemas-microsoft-com:office:office"/></v:shape></w:pict></w:r></w:p>`)
		docRels.WriteString(`<Relationship Id="` + id + `" Type="` + relsNS + `image" Target="media/image` + strconv.Itoa(images) + `.png"/>`)
		pixels := make([]byte, 64<<10)
		copy(pixels, "\x89PNG\r\n\x1a\n")
		for i := 8; i < len(pixels); i++ {
			pixels[i] = byte(next())
		}
		parts = append(parts, docxtest.Part{Name: "word/media/image" + strconv.Itoa(images) + ".png", Content: string(pixels)})
	}
	ns := ` xmlns:w="` + docxtest.NamespaceW + `"`
	numbering := `<w:numbering` + ns + `><w:abstractNum w:abstractNumId="0">` +
		`<w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1."/><w:pPr><w:ind w:left="720" w:hanging="360"/></w:pPr></w:lvl>` +
		`<w:lvl w:ilvl="1"><w:start w:val="1"/><w:numFmt w:val="lowerLetter"/><w:lvlText w:val="%2)"/><w:pPr><w:ind w:left="1440" w:hanging="360"/></w:pPr></w:lvl>` +
		`</w:abstractNum><w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num></w:numbering>`
	return docxtest.Package(append([]docxtest.Part{
		{Name: "[Content_Types].xml", Content: head + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="png" ContentType="image/png"/>` +
			`<Override PartName="/word/document.xml" ContentType="` + types + `document.main+xml"/>` +
			`<Override PartName="/word/numbering.xml" ContentType="` + types + `numbering+xml"/>` +
			`<Override PartName="/word/footnotes.xml" ContentType="` + types + `footnotes+xml"/></Types>`},
		{Name: "_rels/.rels", Content: head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="` + relsNS + `officeDocument" Target="word/document.xml"/></Relationships>`},
		{Name: "word/document.xml", Content: docxtest.DocumentXML(body.String())},
		{Name: "word/_rels/document.xml.rels", Content: head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + docRels.String() + `</Relationships>`},
		{Name: "word/numbering.xml", Content: head + numbering},
		{Name: "word/footnotes.xml", Content: head + `<w:footnotes` + ns + `>` + footnotes.String() + `</w:footnotes>`},
	}, parts...)...)
}

// convert czyta dokument, zapisuje go jako Markdown i czyta każdy obraz; zwraca odcisk całego wyniku: Markdown,
// straty czytnika i pisarza oraz skróty SHA-256 obrazów.
func convert(data []byte) (print [sha256.Size]byte, markdown, images int, err error) {
	doc, losses, err := docx.Read(bytes.NewReader(data), int64(len(data)), docx.Options{})
	if err != nil {
		return print, 0, 0, err
	}
	md, written := Write(doc, Options{})
	h := sha256.New()
	h.Write(md)
	for _, l := range append(losses, written...) {
		fmt.Fprintf(h, "%s\t%s\t%s\t%d:%d\t%s\n", l.Code, l.Part, l.Path, l.Line, l.Column, l.Detail)
	}
	for _, r := range doc.Resources {
		rc, err := r.Open()
		if err != nil {
			return print, 0, 0, err
		}
		sum := sha256.New()
		_, err = io.Copy(sum, rc)
		rc.Close()
		if err != nil {
			return print, 0, 0, err
		}
		fmt.Fprintf(h, "%s\t%x\n", r.Part, sum.Sum(nil))
	}
	copy(print[:], h.Sum(nil))
	return print, len(md), len(doc.Resources), nil
}

// TestLargeDocument: dokument 200 stron z 50 obrazami jest czytany, zapisywany jako Markdown i oddaje wszystkie
// obrazy w czasie poniżej sekundy i z przyrostem pamięci poniżej 100 MB (K7).
// REQ: DET-003
func TestLargeDocument(t *testing.T) {
	data := largeDocument()
	var markdown, images int
	var err error
	took, grew := docxtest.Measure(func() { _, markdown, images, err = convert(data) })
	if err != nil {
		t.Fatal(err)
	}
	if images != largeImages {
		t.Errorf("obrazów %d, ma być %d", images, largeImages)
	}
	// Strona maszynopisu to około 1800 znaków; dokument ma mieć co najmniej tyle treści, ile 200 takich stron.
	if markdown < largePages*1800 {
		t.Errorf("Markdown ma %d bajtów, za mało na %d stron", markdown, largePages)
	}
	if took > time.Second {
		t.Errorf("czas %v, granica 1 s", took)
	}
	if grew > 100<<20 {
		t.Errorf("pamięć %d MB, granica 100 MB", grew>>20)
	}
	t.Logf("plik %d KB, Markdown %d KB, %d obrazów, %v, %d MB", len(data)>>10, markdown>>10, images, took.Round(time.Millisecond), grew>>20)
}

// TestDeterministic: dziesięć przebiegów na tych samych bajtach (każdy dokument korpusu własnego i dokument z K7)
// daje ten sam Markdown, te same straty i te same obrazy co do bajta (K8).
// REQ: DET-001
func TestDeterministic(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "testdata", "corpus", "*", "*.do[ct][xm]"))
	if len(files) == 0 {
		t.Fatal("brak dokumentów korpusu")
	}
	inputs := map[string][]byte{"dokument z K7": largeDocument()}
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		inputs[p] = data
	}
	for name, data := range inputs {
		first, _, _, err := convert(data)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for i := 1; i < 10; i++ {
			if again, _, _, _ := convert(data); again != first {
				t.Errorf("%s: przebieg %d dał inny wynik", name, i+1)
				break
			}
		}
	}
	if a, b := largeDocument(), largeDocument(); !bytes.Equal(a, b) {
		t.Error("dokument z K7 nie jest ten sam w dwóch przebiegach")
	}
}

// BenchmarkCorpus mierzy odczyt, zapis Markdown i odczyt obrazów: dokument z K7 i cały korpus własny.
func BenchmarkCorpus(b *testing.B) {
	large := largeDocument()
	b.Run("K7", func(b *testing.B) {
		b.SetBytes(int64(len(large)))
		b.ReportAllocs()
		for b.Loop() {
			if _, _, _, err := convert(large); err != nil {
				b.Fatal(err)
			}
		}
	})
	files, _ := filepath.Glob(filepath.Join("..", "testdata", "corpus", "*", "*.do[ct][xm]"))
	var corpus [][]byte
	total := 0
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			b.Fatal(err)
		}
		corpus = append(corpus, data)
		total += len(data)
	}
	b.Run("korpus", func(b *testing.B) {
		b.SetBytes(int64(total))
		b.ReportAllocs()
		for b.Loop() {
			for _, data := range corpus {
				if _, _, _, err := convert(data); err != nil {
					b.Fatal(err)
				}
			}
		}
	})
}
