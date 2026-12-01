package mdwriter

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/internal/docxtest"
)

// TestHostileDocuments: treść, z której zapis mógłby urosnąć ponad miarę wejścia (scalenie na miliardy kolumn,
// siatka o tysiącach kolumn przy wierszach z jedną komórką, długi wzorzec numeru powtarzany przy każdym akapicie,
// długi adres wskazywany przez tysiące odnośników, wcięcia rosnące bez końca), jest zapisywana w czasie poniżej
// sekundy, a wynik nie przekracza 64 razy rozmiaru treści. Tabela szersza niż 256 kolumn i adres dłuższy niż
// 8192 bajty są zgłaszane.
// REQ: MD-022 SAFE-003 LST-011
func TestHostileDocuments(t *testing.T) {
	const relsNS = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
	numbered := func(extra string) string {
		return `<w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr>` + extra + `</w:pPr><w:r><w:t>x</w:t></w:r></w:p>`
	}
	var indents strings.Builder
	for i := 0; i < 5000; i++ {
		indents.WriteString(numbered(`<w:ind w:left="` + strconv.Itoa(720+i*360) + `" w:hanging="360"/>`))
	}
	for _, c := range []struct {
		name, body, levelText, target string
		loss                          string
	}{
		{name: "scalenie dwustu milionów kolumn (czytnik odrzuca wartość)",
			body: `<w:tbl><w:tr><w:tc><w:tcPr><w:gridSpan w:val="200000000"/></w:tcPr><w:p/></w:tc><w:tc><w:p/></w:tc></w:tr></w:tbl>`},
		{name: "scalenie tysiąca kolumn w każdej komórce", loss: LossTableOmitted,
			body: `<w:tbl>` + strings.Repeat(`<w:tr><w:tc><w:tcPr><w:gridSpan w:val="1000"/></w:tcPr><w:p/></w:tc></w:tr>`, 2000) + `</w:tbl>`},
		{name: "dwieście milionów kolumn przed wierszem",
			body: `<w:tbl><w:tr><w:trPr><w:gridBefore w:val="200000000"/></w:trPr><w:tc><w:p/></w:tc></w:tr></w:tbl>`},
		{name: "wiersz z 20 000 komórek i 2000 wierszy z jedną", loss: LossTableOmitted,
			body: `<w:tbl><w:tr>` + strings.Repeat(`<w:tc><w:p/></w:tc>`, 20000) + `</w:tr>` + strings.Repeat(`<w:tr><w:tc><w:p/></w:tc></w:tr>`, 2000) + `</w:tbl>`},
		{name: "siatka z 20 000 kolumn i 2000 wierszy z jedną komórką", loss: LossTableOmitted,
			body: `<w:tbl><w:tblGrid>` + strings.Repeat(`<w:gridCol/>`, 20000) + `</w:tblGrid>` + strings.Repeat(`<w:tr><w:tc><w:p/></w:tc></w:tr>`, 2000) + `</w:tbl>`},
		{name: "150 tabel jedna w drugiej", loss: LossTableNested,
			body: strings.Repeat(`<w:tbl><w:tr><w:tc>`, 150) + docxtest.Paragraph("x|y") + strings.Repeat(`</w:tc></w:tr></w:tbl>`, 150)},
		{name: "wzorzec numeru 100 000 znaków przy 5000 akapitów",
			body: strings.Repeat(numbered(""), 5000), levelText: strings.Repeat("%1", 50_000)},
		{name: "adres 100 000 znaków w 5000 odnośników", loss: LossLinkTooLong,
			body:   strings.Repeat(`<w:p><w:hyperlink r:id="link"><w:r><w:t>x</w:t></w:r></w:hyperlink></w:p>`, 5000),
			target: "https://example.org/" + strings.Repeat("a", 100_000)},
		{name: "5000 pozycji listy, każda wcięta głębiej", body: indents.String()},
	} {
		t.Run(c.name, func(t *testing.T) {
			levelText := c.levelText
			if levelText == "" {
				levelText = "%1."
			}
			target := c.target
			if target == "" {
				target = "https://example.org/"
			}
			data := docxtest.Package(
				docxtest.Part{Name: "[Content_Types].xml", Content: `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
					`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` +
					`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`},
				docxtest.Part{Name: "_rels/.rels", Content: `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
					`<Relationship Id="rId1" Type="` + relsNS + `officeDocument" Target="word/document.xml"/></Relationships>`},
				docxtest.Part{Name: "word/document.xml", Content: docxtest.DocumentXML(c.body)},
				docxtest.Part{Name: "word/numbering.xml", Content: `<w:numbering xmlns:w="` + docxtest.NamespaceW + `"><w:abstractNum w:abstractNumId="0">` +
					`<w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="upperLetter"/><w:lvlText w:val="` + levelText + `"/></w:lvl></w:abstractNum>` +
					`<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num></w:numbering>`},
				docxtest.Part{Name: "word/_rels/document.xml.rels", Content: `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
					`<Relationship Id="n" Type="` + relsNS + `numbering" Target="numbering.xml"/>` +
					`<Relationship Id="link" Type="` + relsNS + `hyperlink" Target="` + target + `" TargetMode="External"/></Relationships>`},
			)
			doc, _, err := docx.Read(bytes.NewReader(data), int64(len(data)), docx.Options{})
			if err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			md, losses := Write(doc, Options{})
			took := time.Since(start)
			content := len(c.body) + len(levelText) + len(target)
			if took > time.Second {
				t.Errorf("czas %v", took)
			}
			if len(md) > 64*content {
				t.Errorf("wynik ma %d bajtów z %d bajtów treści", len(md), content)
			}
			found := c.loss == ""
			size := 0
			for _, l := range losses {
				found = found || l.Code == c.loss
				size += len(l.Detail)
			}
			if !found {
				t.Errorf("brak straty %s", c.loss)
			}
			if size > 64*content {
				t.Errorf("szczegóły strat mają %d bajtów z %d bajtów treści", size, content)
			}
			t.Logf("treść %d B, wynik %d B, %d strat, %v", content, len(md), len(losses), took.Round(10*time.Microsecond))
		})
	}
}
