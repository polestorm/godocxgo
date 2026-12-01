package docx

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/godocxgo/internal/docxtest"
	"github.com/polestorm/gozipgo/zipreader"
)

// Granice z kryterium K5 (ADR 0001): dokument złośliwy jest odrzucony albo przeczytany w tym czasie i z taką
// pamięcią ponad stan sprzed odczytu.
const (
	hostileTime   = time.Second
	hostileMemory = 64 << 20
)

// rawZip składa archiwum pisarzem biblioteki standardowej, z najmocniejszą kompresją i z nazwami, których
// pisarz rodziny nie przyjmuje (ścieżki z „..”).
func rawZip(t *testing.T, parts ...docxtest.Part) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	w.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) { return flate.NewWriter(out, flate.BestCompression) })
	for _, p := range parts {
		f, err := w.CreateHeader(&zip.FileHeader{Name: p.Name, Method: zip.Deflate})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(f, p.Content); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func nest(open, close string, n int, inner string) string {
	return strings.Repeat(open, n) + inner + strings.Repeat(close, n)
}

// hostileCase: dokument, oczekiwany kod błędu ("" to odczyt bez błędu, "*" to dowolny błąd ze stałym kodem)
// i opcje odczytu.
type hostileCase struct {
	name string
	data func(t *testing.T) []byte
	code string
	opts Options
}

func minimalParts(body string) []docxtest.Part {
	return []docxtest.Part{
		contentTypes(wordType, ""),
		rels("_rels/.rels", `<Relationship Id="rId1" Type="`+relOfficeDocument+`" Target="word/document.xml"/>`),
		{Name: "word/document.xml", Content: docxtest.DocumentXML(body)},
	}
}

func hostileCases() []hostileCase {
	para := docxtest.Paragraph("x")
	const mathNS = ` xmlns:m="http://schemas.openxmlformats.org/officeDocument/2006/math"`
	return []hostileCase{
		// Zestaw z K5: bomba ZIP.
		{name: "bomba: 64 MiB zer w części głównej, stosunek kompresji ponad limit", code: zipreader.CodeLimitRatio, data: func(t *testing.T) []byte {
			return rawZip(t, append(minimalParts("")[:2], docxtest.Part{Name: "word/document.xml", Content: strings.Repeat("\x00", 64<<20)})...)
		}},
		{name: "bomba: jeden tekst 64 MiB", code: "limit-text-size", data: func(t *testing.T) []byte {
			return docxtest.Document(`<w:p><w:r><w:t>` + strings.Repeat("a", 64<<20) + `</w:t></w:r></w:p>`)
		}},
		{name: "bomba: 64 MiB odstępów między elementami", code: "limit-text-size", data: func(t *testing.T) []byte {
			return docxtest.Document(para + strings.Repeat(" ", 64<<20) + para)
		}},
		{name: "bomba: 20 000 wpisów archiwum", code: zipreader.CodeLimitEntries, data: func(t *testing.T) []byte {
			parts := minimalParts(para)
			for i := 0; i < 20000; i++ {
				parts = append(parts, docxtest.Part{Name: "word/media/p" + strconv.Itoa(i) + ".xml", Content: "<a/>"})
			}
			return docxtest.Package(parts...)
		}},
		{name: "bomba: encje w DOCTYPE", code: "opc-doctype", data: func(t *testing.T) []byte {
			doctype := `<!DOCTYPE d [<!ENTITY a "aaaaaaaaaa"><!ENTITY b "&a;&a;&a;&a;&a;&a;&a;&a;&a;&a;"><!ENTITY c "&b;&b;&b;&b;&b;&b;&b;&b;&b;&b;">]>`
			parts := minimalParts("")
			parts[2].Content = doctype + `<w:document xmlns:w="` + docxtest.NamespaceW + `"><w:body><w:p><w:r><w:t>&c;</w:t></w:r></w:p></w:body></w:document>`
			return docxtest.Package(parts...)
		}},
		// Zestaw z K5: ścieżki wychodzące poza pakiet.
		{name: "ścieżka: wpis ../evil.xml", code: "*", data: func(t *testing.T) []byte {
			return rawZip(t, append(minimalParts(para), docxtest.Part{Name: "../evil.xml", Content: "<a/>"})...)
		}},
		{name: "ścieżka: wpis word/../../evil.xml", code: "*", data: func(t *testing.T) []byte {
			return rawZip(t, append(minimalParts(para), docxtest.Part{Name: "word/../../evil.xml", Content: "<a/>"})...)
		}},
		{name: "ścieżka: wpis /etc/passwd", code: "*", data: func(t *testing.T) []byte {
			return rawZip(t, append(minimalParts(para), docxtest.Part{Name: "/etc/passwd", Content: "x"})...)
		}},
		{name: "ścieżka: wpis z odwrotnym ukośnikiem", code: "*", data: func(t *testing.T) []byte {
			return rawZip(t, append(minimalParts(para), docxtest.Part{Name: `word\..\..\evil.xml`, Content: "<a/>"})...)
		}},
		{name: "ścieżka: relacja obrazu poza pakiet", data: func(t *testing.T) []byte {
			body := `<w:p><w:r><w:pict><v:shape xmlns:v="urn:schemas-microsoft-com:vml"><v:imagedata r:id="img"/></v:shape></w:pict></w:r></w:p>`
			return docxtest.Package(append(minimalParts(body), rels("word/_rels/document.xml.rels",
				`<Relationship Id="img" Type="`+relPrefix+`image" Target="../../../../etc/passwd"/>`))...)
		}},
		{name: "ścieżka: relacja obrazu do pliku na dysku", data: func(t *testing.T) []byte {
			body := `<w:p><w:r><w:pict><v:shape xmlns:v="urn:schemas-microsoft-com:vml"><v:imagedata r:id="img"/></v:shape></w:pict></w:r></w:p>`
			return docxtest.Package(append(minimalParts(body), rels("word/_rels/document.xml.rels",
				`<Relationship Id="img" Type="`+relPrefix+`image" Target="file:///etc/passwd" TargetMode="External"/>`))...)
		}},
		// Zestaw z K5: zapętlone relacje.
		{name: "pętla: przypis odsyła do siebie", data: func(t *testing.T) []byte {
			ref := `<w:p><w:r><w:footnoteReference w:id="2"/></w:r></w:p>`
			return notesDoc(ref, `<w:footnote w:id="2">`+ref+`</w:footnote>`, "", "")
		}},
		{name: "pętla: komentarz odsyła do siebie", data: func(t *testing.T) []byte {
			ref := `<w:p><w:commentRangeStart w:id="1"/><w:r><w:commentReference w:id="1"/></w:r><w:commentRangeEnd w:id="1"/></w:p>`
			return notesDoc(ref, "", "", `<w:comment w:id="1" w:author="a">`+ref+`</w:comment>`)
		}},
		{name: "pętla: nagłówek z sekcją, która wskazuje ten sam nagłówek", data: func(t *testing.T) []byte {
			sect := `<w:p><w:pPr><w:sectPr><w:headerReference w:type="default" r:id="header1"/></w:sectPr></w:pPr></w:p>`
			return docxtest.Package(append(minimalParts(sect),
				docxtest.Part{Name: "word/header1.xml", Content: `<w:hdr xmlns:w="` + docxtest.NamespaceW + `" xmlns:r="` + docxtest.NamespaceR + `">` + sect + `</w:hdr>`},
				rels("word/_rels/document.xml.rels", `<Relationship Id="header1" Type="`+relHeader+`" Target="header1.xml"/>`),
				rels("word/_rels/header1.xml.rels", `<Relationship Id="header1" Type="`+relHeader+`" Target="header1.xml"/>`))...)
		}},
		{name: "pętla: nagłówkiem jest część główna", data: func(t *testing.T) []byte {
			sect := `<w:p><w:pPr><w:sectPr><w:headerReference w:type="default" r:id="h"/></w:sectPr></w:pPr></w:p>`
			return docxtest.Package(append(minimalParts(sect),
				rels("word/_rels/document.xml.rels", `<Relationship Id="h" Type="`+relHeader+`" Target="document.xml"/>`))...)
		}},
		{name: "pętla: przypisami jest część główna", data: func(t *testing.T) []byte {
			return docxtest.Package(append(minimalParts(`<w:p><w:r><w:footnoteReference w:id="2"/></w:r></w:p>`),
				rels("word/_rels/document.xml.rels", `<Relationship Id="f" Type="`+relFootnotes+`" Target="document.xml"/>`))...)
		}},
		{name: "pętla: obrazem i treścią dołączoną jest część główna", data: func(t *testing.T) []byte {
			body := `<w:p><w:r><w:pict><v:shape xmlns:v="urn:schemas-microsoft-com:vml"><v:imagedata r:id="img"/></v:shape></w:pict></w:r></w:p><w:altChunk r:id="alt"/>`
			return docxtest.Package(append(minimalParts(body), rels("word/_rels/document.xml.rels",
				`<Relationship Id="img" Type="`+relPrefix+`image" Target="document.xml"/><Relationship Id="alt" Type="`+relAltChunk+`" Target="document.xml"/>`))...)
		}},
		{name: "pętla: relacje części relacji", data: func(t *testing.T) []byte {
			return docxtest.Package(append(minimalParts(para),
				rels("word/_rels/document.xml.rels", `<Relationship Id="a" Type="`+relPrefix+`image" Target="_rels/document.xml.rels"/>`),
				rels("word/_rels/_rels/document.xml.rels.rels", `<Relationship Id="a" Type="`+relPrefix+`image" Target="../document.xml.rels"/>`))...)
		}},
		{name: "relacje: 200 000 relacji jednej części", code: "opc-too-many-relationships", data: func(t *testing.T) []byte {
			var b strings.Builder
			for i := 0; i < 200_000; i++ {
				b.WriteString(`<Relationship Id="r` + strconv.Itoa(i) + `" Type="t" Target="x"/>`)
			}
			return docxtest.Package(append(minimalParts(para), rels("word/_rels/document.xml.rels", b.String()))...)
		}},
		// Zestaw z K5: zagnieżdżenie na milion poziomów.
		{name: "głębokość: milion zagnieżdżonych tabel", code: "limit-depth", data: func(t *testing.T) []byte {
			return docxtest.Document(nest(`<w:tbl><w:tr><w:tc>`, `</w:tc></w:tr></w:tbl>`, 1_000_000, para))
		}},
		{name: "głębokość: milion zagnieżdżonych elementów nieznanych", code: "limit-depth", data: func(t *testing.T) []byte {
			return docxtest.Document(nest(`<w:x>`, `</w:x>`, 1_000_000, ""))
		}},
		{name: "głębokość: milion zagnieżdżonych elementów w stylach", code: "limit-depth", data: func(t *testing.T) []byte {
			return docxtest.Package(append(minimalParts(para),
				docxtest.Part{Name: "word/styles.xml", Content: `<w:styles xmlns:w="` + docxtest.NamespaceW + `">` + nest(`<w:style>`, `</w:style>`, 1_000_000, "") + `</w:styles>`},
				rels("word/_rels/document.xml.rels", `<Relationship Id="s" Type="`+relPrefix+`styles" Target="styles.xml"/>`))...)
		}},
		// Zagnieżdżenie tuż pod limitem czytnika XML: odczyt bez błędu i bez kosztu rosnącego z kwadratem głębokości.
		{name: "głębokość: 160 zagnieżdżonych tabel", data: func(t *testing.T) []byte {
			return docxtest.Document(nest(`<w:tbl><w:tr><w:tc>`, `</w:tc></w:tr></w:tbl>`, 160, para))
		}},
		{name: "głębokość: 250 zagnieżdżonych kontrolek", data: func(t *testing.T) []byte {
			return docxtest.Document(nest(`<w:sdt><w:sdtContent>`, `</w:sdtContent></w:sdt>`, 250, para))
		}},
		{name: "głębokość: 500 zagnieżdżonych zmian śledzonych", data: func(t *testing.T) []byte {
			return docxtest.Document(`<w:p>` + nest(`<w:ins w:id="1" w:author="a">`, `</w:ins>`, 500, `<w:r><w:t>x</w:t></w:r>`) + `</w:p>`)
		}},
		{name: "głębokość: 80 zagnieżdżonych pól tekstowych", data: func(t *testing.T) []byte {
			return docxtest.Document(nest(`<w:p><w:r><w:pict><v:shape xmlns:v="urn:schemas-microsoft-com:vml"><v:textbox><w:txbxContent>`,
				`</w:txbxContent></v:textbox></v:shape></w:pict></w:r></w:p>`, 80, para))
		}},
		{name: "głębokość: 160 zagnieżdżonych ułamków we wzorze", data: func(t *testing.T) []byte {
			return docxtest.Document(`<w:p` + mathNS + `><m:oMath>` + nest(`<m:f><m:num>`, `</m:num><m:den/></m:f>`, 160, `<m:r><m:t>x</m:t></m:r>`) + `</m:oMath></w:p>`)
		}},
		// Koszt rosnący szybciej niż rozmiar wejścia (znalezione w etapie 7 i poprawione).
		{name: "koszt: 50 000 pól otwartych jedno w drugim", data: func(t *testing.T) []byte {
			const n = 50_000
			return docxtest.Document(`<w:p>` + strings.Repeat(`<w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText>IF </w:instrText></w:r>`, n) +
				strings.Repeat(`<w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:t>x</w:t></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r>`, n) + `</w:p>`)
		}},
		{name: "koszt: 100 000 pól bez końca", data: func(t *testing.T) []byte {
			return docxtest.Document(`<w:p>` + strings.Repeat(`<w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText>IF </w:instrText></w:r>`, 100_000) + `</w:p>`)
		}},
		{name: "koszt: 100 000 przebiegów sklejanych w jeden tekst", data: func(t *testing.T) []byte {
			return docxtest.Document(`<w:p>` + strings.Repeat(`<w:r><w:t>x</w:t></w:r>`, 100_000) + `</w:p>`)
		}},
		{name: "koszt: scalenie dwóch miliardów kolumn", data: func(t *testing.T) []byte {
			span := `<w:tcPr><w:gridSpan w:val="2000000000"/><w:vMerge w:val="restart"/></w:tcPr>`
			return docxtest.Document(strings.Repeat(`<w:tbl><w:tr><w:tc>`+span+`<w:p/></w:tc><w:tc><w:p/></w:tc></w:tr><w:tr><w:tc>`+
				strings.Replace(span, ` w:val="restart"`, "", 1)+`<w:p/></w:tc></w:tr></w:tbl>`, 1000))
		}},
		{name: "koszt: numer rzymski od dwóch miliardów", data: func(t *testing.T) []byte {
			numbering := `<w:numbering xmlns:w="` + docxtest.NamespaceW + `"><w:abstractNum w:abstractNumId="0"><w:lvl w:ilvl="0"><w:start w:val="2147483647"/>` +
				`<w:numFmt w:val="upperRoman"/><w:lvlText w:val="%1."/></w:lvl></w:abstractNum><w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num></w:numbering>`
			return docxtest.Package(append(minimalParts(strings.Repeat(`<w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr></w:p>`, 1000)),
				docxtest.Part{Name: "word/numbering.xml", Content: numbering},
				rels("word/_rels/document.xml.rels", `<Relationship Id="n" Type="`+relPrefix+`numbering" Target="numbering.xml"/>`))...)
		}},
		// Limit liczby elementów: pamięć modelu rośnie z liczbą elementów, nie z rozmiarem pliku.
		{name: "limit: milion pustych akapitów przy limicie 200 000 elementów", code: "limit-elements", opts: Options{MaxElements: 200_000},
			data: func(t *testing.T) []byte { return docxtest.Document(strings.Repeat(`<w:p/>`, 1_000_000)) }},
		{name: "limit: elementy w stylach liczą się do tego samego limitu", code: "limit-elements", opts: Options{MaxElements: 1000},
			data: func(t *testing.T) []byte {
				return docxtest.Package(append(minimalParts(strings.Repeat(`<w:p/>`, 600)),
					docxtest.Part{Name: "word/styles.xml", Content: `<w:styles xmlns:w="` + docxtest.NamespaceW + `">` + strings.Repeat(`<w:style w:styleId="a"/>`, 600) + `</w:styles>`},
					rels("word/_rels/document.xml.rels", `<Relationship Id="s" Type="`+relPrefix+`styles" Target="styles.xml"/>`))...)
			}},
	}
}

// TestHostileArchives: zestaw dokumentów złośliwych (bomby ZIP, ścieżki poza pakiet, zapętlone relacje,
// zagnieżdżenie na milion poziomów, treść o koszcie większym niż jej rozmiar) jest odrzucany błędem ze stałym
// kodem albo czytany bez błędu, zawsze w czasie poniżej sekundy i z przyrostem pamięci poniżej 64 MB; nic nie
// panikuje, a drugi odczyt daje ten sam wynik.
// REQ: SAFE-003 SAFE-005
func TestHostileArchives(t *testing.T) {
	for _, c := range hostileCases() {
		t.Run(c.name, func(t *testing.T) {
			data := c.data(t)
			var err error
			took, grew := docxtest.Measure(func() { _, _, err = Read(bytes.NewReader(data), int64(len(data)), c.opts) })
			code := ""
			var de *Error
			var ze *zipreader.Error
			switch {
			case errors.As(err, &de):
				code = de.Code
			case errors.As(err, &ze):
				code = ze.Code
			case err != nil:
				t.Fatalf("błąd bez stałego kodu: %v", err)
			}
			switch {
			case c.code == "*" && code == "":
				t.Errorf("dokument przeczytany bez błędu")
			case c.code != "*" && code != c.code:
				t.Errorf("kod błędu %q, ma być %q (%v)", code, c.code, err)
			}
			if took > hostileTime {
				t.Errorf("czas %v, granica %v", took, hostileTime)
			}
			if grew > hostileMemory {
				t.Errorf("pamięć %d MB, granica %d MB", grew>>20, hostileMemory>>20)
			}
			t.Logf("plik %d B, %v, %d KB, kod %q", len(data), took.Round(100*time.Microsecond), grew>>10, code)
		})
	}
}

// TestElementLimit: limit liczy elementy pod elementem głównym każdej części (tu w:body i 3000 akapitów); zero to
// wartość domyślna, wartość ujemna wyłącza limit.
// REQ: SAFE-005
func TestElementLimit(t *testing.T) {
	data := docxtest.Document(strings.Repeat(`<w:p/>`, 3000))
	for _, c := range []struct {
		max  int
		code string
	}{{0, ""}, {-1, ""}, {3001, ""}, {3000, "limit-elements"}} {
		_, _, err := Read(bytes.NewReader(data), int64(len(data)), Options{MaxElements: c.max})
		code := ""
		var de *Error
		if errors.As(err, &de) {
			code = de.Code
		}
		if code != c.code {
			t.Errorf("MaxElements %d: kod %q, ma być %q (%v)", c.max, code, c.code, err)
		}
	}
}

// TestGridLimits: scalenie i odstęp wiersza ponad 1024 kolumny siatki są pomijane i zgłaszane, wartość w limicie
// zostaje; pole złożone otwarte głębiej niż 64 pola jest zgłaszane raz, a tekst etykiety poziomu dłuższy niż
// 255 bajtów jest ucinany i zgłaszany raz.
// REQ: TBL-007 SAFE-005 LST-011
func TestGridLimits(t *testing.T) {
	cell := func(span string) string {
		return `<w:tc><w:tcPr><w:gridSpan w:val="` + span + `"/></w:tcPr><w:p/></w:tc>`
	}
	doc, losses, err := read(docxtest.Document(`<w:tbl><w:tr><w:trPr><w:gridBefore w:val="2000"/><w:gridAfter w:val="1025"/></w:trPr>` +
		cell("1024") + cell("1025") + cell("2000000000") + `</w:tr></w:tbl>`))
	if err != nil {
		t.Fatal(err)
	}
	tbl := doc.Body[0].(*Table)
	row := tbl.Rows[0]
	if row.GridBefore != 0 || row.Cells[0].ColSpan != 1024 || row.Cells[1].ColSpan != 1 || row.Cells[2].ColSpan != 1 || tbl.Columns != 1026 {
		t.Errorf("siatka: przed %d, scalenia %d %d %d, kolumn %d", row.GridBefore, row.Cells[0].ColSpan, row.Cells[1].ColSpan, row.Cells[2].ColSpan, tbl.Columns)
	}
	var details []string
	for _, l := range losses {
		if l.Code != LossUnsupportedElement {
			t.Errorf("strata %+v", l)
		}
		details = append(details, l.Detail)
	}
	if got, want := strings.Join(details, "; "), "w:gridBefore 2000; w:gridAfter 1025; w:gridSpan 1025; w:gridSpan 2000000000"; got != want {
		t.Errorf("straty %q, ma być %q", got, want)
	}

	begin := `<w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText>IF </w:instrText></w:r>`
	end := `<w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:t>x</w:t></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r>`
	doc, losses, err = read(docxtest.Document(`<w:p>` + strings.Repeat(begin, 70) + strings.Repeat(end, 70) + `<w:r><w:t>po</w:t></w:r></w:p>`))
	if err != nil {
		t.Fatal(err)
	}
	if len(losses) != 1 || losses[0].Code != LossUnsupportedElement || losses[0].Detail != "w:fldChar begin nested deeper than 64 fields" {
		t.Errorf("pola: straty %+v", losses)
	}
	// Znaczniki pól ponad limit są pomijane, treść zostaje: wyniki sześciu pól za głębokich i najgłębszego
	// dozwolonego są tekstem pola na 64. poziomie.
	if got := doc.Body[0].(*Paragraph).Text(); got != "xxxxxxxpo" {
		t.Errorf("pola: tekst akapitu %q", got)
	}
	// Pola bez końca (jak w dokumencie testowym Apache Tika testWORD_unclosedFields.docx): tekst dalszych akapitów
	// nie znika.
	link := `<w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText> HYPERLINK "http://example.com/" </w:instrText></w:r>` +
		`<w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:t>odnośnik</w:t></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r>`
	doc, losses, err = read(docxtest.Document(`<w:p>` + strings.Repeat(`<w:r><w:fldChar w:fldCharType="begin"/></w:r>`, 70) +
		`<w:r><w:t>śmieci</w:t></w:r></w:p><w:p>` + link + `</w:p><w:p><w:r><w:t>dalej</w:t></w:r></w:p>`))
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, b := range doc.Body {
		if p, ok := b.(*Paragraph); ok {
			texts = append(texts, p.Text())
		}
	}
	if got := strings.Join(texts, "|"); got != "śmieci|odnośnik|dalej" || len(losses) != 1 {
		t.Errorf("pola bez końca: akapity %q, straty %+v", got, losses)
	}

	numbering := `<w:numbering xmlns:w="` + docxtest.NamespaceW + `"><w:abstractNum w:abstractNumId="0"><w:lvl w:ilvl="0"><w:start w:val="1"/>` +
		`<w:numFmt w:val="decimal"/><w:lvlText w:val="` + strings.Repeat("ż", 200) + `%1"/></w:lvl></w:abstractNum><w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num></w:numbering>`
	doc, losses, err = read(docxtest.Package(append(minimalParts(strings.Repeat(`<w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr></w:p>`, 3)),
		docxtest.Part{Name: "word/numbering.xml", Content: numbering},
		rels("word/_rels/document.xml.rels", `<Relationship Id="n" Type="`+relPrefix+`numbering" Target="numbering.xml"/>`))...))
	if err != nil {
		t.Fatal(err)
	}
	if label := doc.Body[2].(*Paragraph).Numbering.Label; label != strings.Repeat("ż", 127) {
		t.Errorf("etykieta ma %d bajtów", len(label))
	}
	if len(losses) != 1 || losses[0].Code != LossNumberFormatApproximated || losses[0].Detail != "level text longer than 255 bytes" {
		t.Errorf("etykieta: straty %+v", losses)
	}
}
