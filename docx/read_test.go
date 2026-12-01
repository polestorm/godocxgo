package docx

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/polestorm/godocxgo/internal/docxtest"
	"github.com/polestorm/gozipgo/zipreader"
)

var updateReadCorpus = flag.Bool("update-read-corpus", false, "zapisz docs/results/read-corpus.tsv od nowa")

const (
	corpusRoot       = "../testdata"
	readCorpusResult = "../docs/results/read-corpus.tsv"
	relsHead         = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
)

func read(data []byte) (*Document, []Loss, error) {
	return Read(bytes.NewReader(data), int64(len(data)), Options{})
}

func contentTypes(mainType, more string) docxtest.Part {
	return docxtest.Part{Name: "[Content_Types].xml", Content: `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/word/document.xml" ContentType="` + mainType + `"/>` + more + `</Types>`}
}

func rels(name, body string) docxtest.Part {
	return docxtest.Part{Name: name, Content: relsHead + body + `</Relationships>`}
}

const wordType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"

// TestReadMinimal: najmniejszy dokument daje odmianę Transitional, puste właściwości i żadnych strat.
// REQ: PKG-004
func TestReadMinimal(t *testing.T) {
	doc, losses, err := read(docxtest.Document(docxtest.Paragraph("a")))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := dump(doc), "document conformance=transitional\np @2:170\n  text \"a\"\n"; got != want || len(losses) != 0 {
		t.Errorf("dokument:\n%s\noczekiwany:\n%s\nstraty %+v", got, want, losses)
	}
}

// TestReadPackageFacts: odmiana Strict rozpoznana po relacji i przestrzeni nazw, szablon z makrami po typie części
// głównej, właściwości z obu części, straty pakietu w kolejności części i relacji; odnośnik zewnętrzny nie jest stratą.
// REQ: PKG-004 PKG-005 PKG-006 PKG-010
func TestReadPackageFacts(t *testing.T) {
	data := docxtest.Package(
		contentTypes("application/vnd.ms-word.template.macroEnabledTemplate.main+xml",
			`<Default Extension="bin" ContentType="application/vnd.openxmlformats-officedocument.oleObject"/>`+
				`<Override PartName="/word/vbaProject.bin" ContentType="application/vnd.ms-office.vbaProject"/>`),
		rels("_rels/.rels",
			`<Relationship Id="rId1" Type="http://purl.oclc.org/ooxml/officeDocument/relationships/officeDocument" Target="word/document.xml"/>`+
				`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>`+
				`<Relationship Id="rId3" Type="http://purl.oclc.org/ooxml/officeDocument/relationships/extended-properties" Target="docProps/app.xml"/>`),
		docxtest.Part{Name: "word/document.xml", Content: `<w:document xmlns:w="http://purl.oclc.org/ooxml/wordprocessingml/main"><w:body/></w:document>`},
		rels("word/_rels/document.xml.rels",
			`<Relationship Id="rId1" Type="`+relPrefix+`hyperlink" Target="https://example.org/" TargetMode="External"/>`+
				`<Relationship Id="rId2" Type="`+relPrefix+`image" Target="https://example.org/a.png" TargetMode="External"/>`+
				`<Relationship Id="rId3" Type="`+relPrefix+`oleObject" Target="embeddings/oleObject1.bin"/>`+
				`<Relationship Id="rId4" Type="http://schemas.microsoft.com/office/2006/relationships/vbaProject" Target="vbaProject.bin"/>`),
		docxtest.Part{Name: "word/vbaProject.bin", Content: "x"},
		docxtest.Part{Name: "word/embeddings/oleObject1.bin", Content: "x"},
		docxtest.Part{Name: "word/notes.txt", Content: "x"},
		docxtest.Part{Name: "docProps/core.xml", Content: `<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" ` +
			`xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/">` +
			`<dc:title>Procedura &amp; zał.</dc:title><dc:creator>Autor Testowy</dc:creator><cp:revision>3</cp:revision>` +
			`<dcterms:created>2026-11-27T09:57:00Z</dcterms:created><cp:other><dc:title>nie ten</dc:title></cp:other></cp:coreProperties>`},
		docxtest.Part{Name: "docProps/app.xml", Content: `<Properties xmlns="http://purl.oclc.org/ooxml/officeDocument/extendedProperties">` +
			`<Application>Microsoft Office Word</Application><AppVersion>16.0000</AppVersion></Properties>`},
	)
	doc, losses, err := read(data)
	if err != nil {
		t.Fatal(err)
	}
	want := Document{Conformance: Strict, MacroEnabled: true, Template: true, Metadata: Metadata{
		Title: "Procedura & zał.", Creator: "Autor Testowy", Revision: "3", Created: "2026-11-27T09:57:00Z",
		Application: "Microsoft Office Word", AppVersion: "16.0000"}}
	if dump(doc) != dump(&want) {
		t.Errorf("dokument:\n jest:       %s\n oczekiwany: %s", dump(doc), dump(&want))
	}
	wantLosses := []Loss{
		{Code: LossPartWithoutContentType, Part: "/word/notes.txt"},
		{Code: LossMacrosDropped, Part: "/word/vbaProject.bin"},
		{Code: LossExternalRelationship, Part: "/word/document.xml", Detail: "image https://example.org/a.png"},
		{Code: LossEmbeddedObjectDropped, Part: "/word/embeddings/oleObject1.bin", Detail: "oleObject"},
	}
	if fmt.Sprint(losses) != fmt.Sprint(wantLosses) {
		t.Errorf("straty:\n jest:       %+v\n oczekiwane: %+v", losses, wantLosses)
	}
	again, lossesAgain, _ := read(data)
	if dump(again) != dump(doc) || fmt.Sprint(lossesAgain) != fmt.Sprint(losses) {
		t.Error("drugi odczyt dał inny wynik")
	}
}

// TestReadErrors: plik, który nie jest dokumentem Worda, daje błąd ze stałym kodem.
// REQ: PKG-007 PKG-009 PKG-010
func TestReadErrors(t *testing.T) {
	office := `<Relationship Id="rId1" Type="` + relOfficeDocument + `" Target="word/document.xml"/>`
	body := docxtest.Part{Name: "word/document.xml", Content: docxtest.DocumentXML("")}
	cases := []struct {
		name string
		data []byte
		code string
	}{
		{"no office document relationship", docxtest.Package(contentTypes(wordType, ""), rels("_rels/.rels", ""), body), ErrNoMainPart},
		{"target missing", docxtest.Package(contentTypes(wordType, ""), rels("_rels/.rels", office)), ErrNoMainPart},
		{"spreadsheet", docxtest.Package(contentTypes("application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml", ""), rels("_rels/.rels", office), body), ErrNotWordprocessing},
		{"wrong root", docxtest.Package(contentTypes(wordType, ""), rels("_rels/.rels", office), docxtest.Part{Name: "word/document.xml", Content: "<workbook/>"}), ErrMainPartInvalid},
		{"main part not well-formed", docxtest.Package(contentTypes(wordType, ""), rels("_rels/.rels", office), docxtest.Part{Name: "word/document.xml", Content: "<a"}), "xml-"},
		{"doctype in properties", docxtest.Package(contentTypes(wordType, ""),
			rels("_rels/.rels", office+`<Relationship Id="rId2" Type="`+relCoreProps+`" Target="docProps/core.xml"/>`), body,
			docxtest.Part{Name: "docProps/core.xml", Content: `<!DOCTYPE a [<!ENTITY b "c">]><a/>`}), "opc-doctype"},
		{"no content types", docxtest.Package(body), "opc-no-content-types"},
		{"compound file", append([]byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1"), make([]byte, 600)...), "opc-compound-file"},
	}
	for _, c := range cases {
		_, _, err := read(c.data)
		var de *Error
		if !errors.As(err, &de) || !strings.HasPrefix(de.Code, c.code) {
			t.Errorf("%s: błąd %v, oczekiwany kod %s", c.name, err, c.code)
		}
	}
	_, _, err := read([]byte("nie archiwum"))
	var ze *zipreader.Error
	if !errors.As(err, &ze) {
		t.Errorf("błąd archiwum %v nie jest *zipreader.Error", err)
	}
}

// TestLossCodesInCatalogue: każdy kod straty, który zgłasza biblioteka, jest w katalogu docs/losses.md.
// REQ: LOSS-001
func TestLossCodesInCatalogue(t *testing.T) {
	b, err := os.ReadFile("../docs/losses.md")
	if err != nil {
		t.Fatal(err)
	}
	catalogue := map[string]bool{}
	for _, m := range regexp.MustCompile("(?m)^\\| `([a-z0-9-]+)` \\|").FindAllStringSubmatch(string(b), -1) {
		catalogue[m[1]] = true
	}
	for _, code := range lossCodes {
		if !catalogue[code] {
			t.Errorf("kod %s nie jest w docs/losses.md", code)
		}
	}
}

// TestReadCorpus czyta każdy dokument Worda z testdata/. Dokumenty korpusu własnego muszą dać się przeczytać;
// błędy i straty pakietu dokumentów z zestawów publicznych muszą zgadzać się z docs/results/read-corpus.tsv.
// REQ: PKG-004 PKG-008
func TestReadCorpus(t *testing.T) {
	var rows []string
	files, read, strict := 0, 0, 0
	codes, details, blocks := map[string]int{}, map[string]int{}, 0
	numbered, formats := 0, map[string]int{}
	tables, cells, merged, paragraphs, controls := 0, 0, 0, 0, 0
	sectionCount, headerParts, notes, comments := 0, 0, 0, 0
	images, boxes, equations, resources := 0, 0, 0, 0
	err := filepath.WalkDir(corpusRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case ".docx", ".docm", ".dotx", ".dotm":
		default:
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		st, _ := f.Stat()
		files++
		rel, _ := filepath.Rel(corpusRoot, p)
		rel = filepath.ToSlash(rel)
		doc, losses, err := Read(f, st.Size(), Options{MaxElements: -1})
		result := "ok"
		var de *Error
		var ze *zipreader.Error
		switch {
		case err == nil:
			read++
			if doc.Conformance == Strict {
				strict++
				result = "ok strict"
			}
		case errors.As(err, &de):
			result = de.Code + " " + de.Part
		case errors.As(err, &ze):
			result = ze.Code
		default:
			result = "other: " + err.Error()
		}
		if err != nil && strings.HasPrefix(rel, "corpus/") {
			t.Errorf("%s: dokument korpusu własnego: %v", rel, err)
		}
		count := map[string]int{}
		for _, l := range losses {
			codes[l.Code]++
			if l.Path == "" {
				count[l.Code]++ // do pliku wyników trafiają tylko straty pakietu; straty treści zmieniają się z etapami
			} else {
				detail, _, _ := strings.Cut(l.Detail, " ")
				details[l.Code+" "+detail]++
			}
		}
		if doc != nil {
			blocks += len(doc.Body)
			var count func(blocks []Block)
			count = func(blocks []Block) {
				for _, b := range blocks {
					if cb, ok := b.(*ControlBlock); ok {
						controls++
						count(cb.Blocks)
					}
					if tbl, ok := b.(*Table); ok {
						tables++
						for _, r := range tbl.Rows {
							for _, c := range r.Cells {
								cells++
								if c.ColSpan > 1 || c.RowSpan > 1 {
									merged++
								}
								count(c.Blocks)
							}
						}
					}
				}
			}
			count(doc.Body)
			paragraphs += len(Paragraphs(doc.Body))
			sectionCount += len(doc.Sections)
			seen := map[string]bool{}
			for _, sec := range doc.Sections {
				for _, hf := range append(append([]*HeaderFooter{}, sec.Headers...), sec.Footers...) {
					if !seen[hf.Part] {
						seen[hf.Part] = true
						headerParts++
					}
				}
			}
			notes += len(doc.Footnotes) + len(doc.Endnotes)
			resources += len(doc.Resources)
			var inlines func(list []Inline)
			inlines = func(list []Inline) {
				for _, in := range list {
					switch in := in.(type) {
					case *Image:
						images++
					case *TextBox:
						boxes++
					case *Math:
						equations++
					case *Link:
						inlines(in.Inlines)
					case *Field:
						inlines(in.Result)
					case *Change:
						inlines(in.Inlines)
					case *ControlInline:
						inlines(in.Inlines)
					}
				}
			}
			all := append([]Block{}, doc.Body...)
			for _, sec := range doc.Sections {
				for _, hf := range append(append([]*HeaderFooter{}, sec.Headers...), sec.Footers...) {
					all = append(all, hf.Blocks...)
				}
			}
			for _, n := range append(append([]*Note{}, doc.Footnotes...), doc.Endnotes...) {
				all = append(all, n.Blocks...)
			}
			for _, para := range Paragraphs(all) {
				inlines(para.Inlines)
			}
			comments += len(doc.Comments)
			for _, para := range Paragraphs(doc.Body) {
				if n := para.Numbering; n != nil {
					numbered++
					formats[n.Format]++
				}
			}
		}
		var summary []string
		for code, n := range count {
			summary = append(summary, fmt.Sprintf("%s=%d", code, n))
		}
		sort.Strings(summary)
		if result != "ok" || len(summary) > 0 {
			rows = append(rows, rel+"\t"+strings.TrimSpace(result)+"\t"+strings.Join(summary, " "))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(rows)
	t.Logf("pliki %d, przeczytane %d (w tym Strict %d), bloków %d; straty: %v", files, read, strict, blocks, codes)
	t.Logf("akapity z numeracją: %d, formaty: %v", numbered, formats)
	t.Logf("akapity %d, tabele %d, komórki %d (scalające %d), kontrolki blokowe %d", paragraphs, tables, cells, merged, controls)
	t.Logf("sekcje %d, części nagłówków i stopek %d, przypisy %d, komentarze %d", sectionCount, headerParts, notes, comments)
	t.Logf("obrazy %d (zasoby %d), pola tekstowe %d, wzory w akapitach %d", images, resources, boxes, equations)
	var top []string
	for d, n := range details {
		top = append(top, fmt.Sprintf("%7d %s", n, d))
	}
	sort.Sort(sort.Reverse(sort.StringSlice(top)))
	if len(top) > 45 {
		top = top[:45]
	}
	t.Logf("najczęstsze straty treści:\n%s", strings.Join(top, "\n"))

	_, statErr := os.Stat(filepath.Join(corpusRoot, "fetched"))
	fetched := statErr == nil
	if *updateReadCorpus {
		if !fetched {
			t.Fatal("brak testdata/fetched: najpierw go -C tools/fetch run . -root ../..")
		}
		if err := os.WriteFile(readCorpusResult, []byte("# plik\twynik\tstraty pakietu\n"+strings.Join(rows, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	golden, err := os.ReadFile(readCorpusResult)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(golden)), "\n") {
		if !strings.HasPrefix(line, "#") {
			want[strings.SplitN(line, "\t", 2)[0]] = line
		}
	}
	for _, row := range rows {
		name := strings.SplitN(row, "\t", 2)[0]
		if w, ok := want[name]; !ok {
			t.Errorf("nowy wiersz: %s", row)
		} else if w != row {
			t.Errorf("inny wynik niż zapisany:\n  jest:  %s\n  zapis: %s", row, w)
		}
		delete(want, name)
	}
	for name := range want {
		if _, err := os.Stat(filepath.Join(corpusRoot, filepath.FromSlash(name))); err == nil {
			t.Errorf("%s: zapisany wiersz, a dokument jest teraz czytany bez błędu i bez strat pakietu", name)
		}
	}
}
