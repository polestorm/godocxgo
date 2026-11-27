package docxtest

import (
	"bytes"
	"io"
	"testing"

	"github.com/polestorm/gozipgo/zipreader"
)

// TestDocumentIsStrictAndStable sprawdza narzędzie testów: dokument minimalny jest archiwum, które zipreader
// czyta w trybie ścisłym, ma trzy części w podanej kolejności, a dwa wywołania dają te same bajty.
func TestDocumentIsStrictAndStable(t *testing.T) {
	doc := Document(Paragraph("Zażółć gęślą jaźń &amp; spółka"))
	if !bytes.Equal(doc, Document(Paragraph("Zażółć gęślą jaźń &amp; spółka"))) {
		t.Fatal("dwa wywołania dały różne bajty")
	}
	r, err := zipreader.New(bytes.NewReader(doc), int64(len(doc)), zipreader.Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"[Content_Types].xml", "_rels/.rels", "word/document.xml"}
	entries := r.Entries()
	if len(entries) != len(want) {
		t.Fatalf("%d wpisów zamiast %d", len(entries), len(want))
	}
	for i, e := range entries {
		if e.Name != want[i] {
			t.Errorf("wpis %d: %q zamiast %q", i, e.Name, want[i])
		}
		rc, err := r.Open(e)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		if e.Name == "word/document.xml" && !bytes.Contains(b, []byte("Zażółć gęślą jaźń")) {
			t.Error("część główna nie zawiera podanego tekstu")
		}
	}
}
