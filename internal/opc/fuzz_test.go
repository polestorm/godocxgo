package opc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/godocxgo/internal/docxtest"
	"github.com/polestorm/gozipgo/zipreader"
)

// FuzzZipPackage podaje dowolne bajty jako archiwum dokumentu (docs/fuzzing.md). Niezmienniki: bez paniki;
// wynik to "ok" albo błąd zipreader ze stałym kodem; archiwum czytane ściśle jest czytane także z opcjami warstwy
// OPC (opcje tylko poluzowują). Wejścia startowe: dokumenty minimalne i korpus własny.
func FuzzZipPackage(f *testing.F) {
	f.Add(docxtest.Document(docxtest.Paragraph("a")))
	f.Add(docxtest.Document(`<w:tbl><w:tr><w:tc><w:p/></w:tc></w:tr></w:tbl>`))
	f.Add([]byte("PK\x05\x06" + strings.Repeat("\x00", 18)))
	files, _ := filepath.Glob(filepath.Join(zipCorpusRoot, "corpus", "*", "*.doc[xm]"))
	for _, p := range files {
		if b, err := os.ReadFile(p); err == nil && len(b) < 64<<10 {
			f.Add(b)
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		strict := readWithZipreader(data, zipreader.Options{})
		relaxed := readWithZipreader(data, relaxedZipOptions)
		for _, res := range []string{strict, relaxed} {
			if strings.HasPrefix(res, "other: ") {
				t.Fatalf("błąd spoza katalogu kodów: %s", res)
			}
		}
		if strict == "ok" && relaxed != "ok" {
			t.Fatalf("czytane ściśle, a z opcjami nie: %s", relaxed)
		}
	})
}
