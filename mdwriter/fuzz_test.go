package mdwriter

import (
	"bytes"
	"strings"
	"testing"

	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/internal/docxtest"
)

// fuzzDocument buduje dokument z treści w:body i zawartości w:numbering.
func fuzzDocument(body, numbering string) []byte {
	const (
		types = "application/vnd.openxmlformats-officedocument.wordprocessingml."
		rels  = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
		head  = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	)
	return docxtest.Package(
		docxtest.Part{Name: "[Content_Types].xml", Content: head + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Override PartName="/word/document.xml" ContentType="` + types + `document.main+xml"/>` +
			`<Override PartName="/word/numbering.xml" ContentType="` + types + `numbering+xml"/></Types>`},
		docxtest.Part{Name: "_rels/.rels", Content: head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="` + rels + `officeDocument" Target="word/document.xml"/></Relationships>`},
		docxtest.Part{Name: "word/document.xml", Content: docxtest.DocumentXML(body)},
		docxtest.Part{Name: "word/_rels/document.xml.rels", Content: head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="` + rels + `numbering" Target="numbering.xml"/>` +
			`<Relationship Id="rId2" Type="` + rels + `hyperlink" Target="https://example.org/a b?c=(d)&amp;e" TargetMode="External"/>` +
			`<Relationship Id="rId3" Type="` + rels + `hyperlink" Target="javascript:alert(1)" TargetMode="External"/></Relationships>`},
		docxtest.Part{Name: "word/numbering.xml", Content: head + `<w:numbering xmlns:w="` + docxtest.NamespaceW + `">` + numbering + `</w:numbering>`},
	)
}

// canonical sprawdza postać wyniku bez czytnika Markdown: bloki dzieli jeden pusty wiersz, wynik kończy się
// jednym końcem wiersza, nie ma znaków sterujących ani wiersza zaczynającego się od tabulatora, a każdy znak
// "<" ma ukośnik, otwiera adres odnośnika albo (we wzorze) stoi przed odstępem, więc w wyniku nie ma surowego HTML.
func canonical(md []byte) string {
	s := string(md)
	switch {
	case s == "":
		return ""
	case !strings.HasSuffix(s, "\n") || strings.HasSuffix(s, "\n\n") || strings.HasPrefix(s, "\n"):
		return "końce wyniku"
	case strings.Contains(s, "\n\n\n"):
		return "dwa puste wiersze"
	}
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c < 0x20 && c != '\n' || c == 0x7f:
			return "znak sterujący"
		case c == '<':
			slashes := 0
			for j := i - 1; j >= 0 && s[j] == '\\'; j-- {
				slashes++
			}
			// We wzorze "<" nie ma ukośnika, ale stoi przed odstępem albo końcem wzoru, więc nie zaczyna znacznika.
			tag := i+1 < len(s) && s[i+1] != ' ' && s[i+1] != '$' && s[i+1] != '\n'
			if slashes%2 == 0 && tag && !strings.HasSuffix(s[:i], "](") {
				return "znak < bez ukośnika"
			}
		}
	}
	return ""
}

// FuzzWrite podaje dowolną treść w:body i dowolne definicje numeracji (docs/fuzzing.md). Dokument, który czytnik
// przyjmie, jest zapisywany. Niezmienniki: bez paniki; dwa zapisy dają te same bajty i te same straty; wynik ma
// postać kanoniczną i nie zawiera surowego HTML; każda strata ma kod z katalogu pisarza; wynik nie jest większy
// niż 1024 razy treść i 64 KiB (MD-022).
// REQ: MD-001 MD-005 MD-022
func FuzzWrite(f *testing.F) {
	const numbering = `<w:abstractNum w:abstractNumId="0">` +
		`<w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1."/><w:pPr><w:ind w:left="720" w:hanging="360"/></w:pPr></w:lvl>` +
		`<w:lvl w:ilvl="1"><w:start w:val="3"/><w:numFmt w:val="lowerLetter"/><w:lvlText w:val="%2)"/><w:pPr><w:ind w:left="1440" w:hanging="360"/></w:pPr></w:lvl>` +
		`<w:lvl w:ilvl="2"><w:numFmt w:val="bullet"/><w:lvlText w:val="-"/></w:lvl></w:abstractNum>` +
		`<w:abstractNum w:abstractNumId="1"><w:lvl w:ilvl="0"><w:start w:val="5"/><w:numFmt w:val="decimal"/><w:lvlText w:val="%1)"/><w:pPr><w:ind w:left="1000"/></w:pPr></w:lvl></w:abstractNum>` +
		`<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num><w:num w:numId="2"><w:abstractNumId w:val="1"/></w:num>`
	li := func(id, level, runs string) string {
		return `<w:p><w:pPr><w:numPr><w:ilvl w:val="` + level + `"/><w:numId w:val="` + id + `"/></w:numPr></w:pPr>` + runs + `</w:p>`
	}
	r := func(props, text string) string {
		return `<w:r><w:rPr>` + props + `</w:rPr><w:t xml:space="preserve">` + text + `</w:t></w:r>`
	}
	f.Add(docxtest.Paragraph("a"), "")
	f.Add(`<w:p><w:pPr><w:outlineLvl w:val="1"/></w:pPr>`+r("<w:b/>", "# a_b* ")+r("<w:i/><w:strike/>", "c ~d~ ")+`<w:r><w:br/><w:tab/></w:r>`+r("", "1. &lt;b&gt; [x](y) | `z` &amp;amp;")+`</w:p>`, numbering)
	f.Add(li("1", "0", r("", "a"))+li("1", "1", r("<w:b/>", "b")+`<w:r><w:br/></w:r>`+r("", "- c"))+li("1", "2", r("", "d"))+li("2", "0", r("", "e"))+
		`<w:p/>`+li("2", "0", r("<w:i/>", "f"))+li("1", "0", r("", "g"))+docxtest.Paragraph("h")+li("1", "1", ""), numbering)
	f.Add(`<w:p><w:hyperlink r:id="rId2" w:tooltip="t &quot;u&quot;">`+r("<w:u w:val=\"single\"/>", "a ]b[")+`</w:hyperlink><w:hyperlink r:id="rId3">`+r("", "c")+
		`</w:hyperlink><w:hyperlink w:anchor="d">`+r("<w:color w:val=\"FF0000\"/>", "e")+`</w:hyperlink>`+
		`<w:fldSimple w:instr=" PAGE ">`+r("<w:vanish/>", "1")+r("<w:vertAlign w:val=\"superscript\"/>", "2")+`</w:fldSimple></w:p>`, numbering)
	f.Add(`<w:tbl><w:tblGrid><w:gridCol/></w:tblGrid><w:tr><w:tc>`+li("1", "0", r("", "a"))+`</w:tc><w:tc><w:p/></w:tc></w:tr></w:tbl>`+
		`<w:sdt><w:sdtContent>`+li("1", "0", r("<w:smallCaps/>", "b"))+`</w:sdtContent></w:sdt>`, numbering)
	const nsM = ` xmlns:m="http://schemas.openxmlformats.org/officeDocument/2006/math"`
	mrun := func(text string) string { return `<m:r><m:t xml:space="preserve">` + text + `</m:t></m:r>` }
	f.Add(`<w:p>`+r("", "$5 i ")+`<m:oMath`+nsM+`>`+mrun("a&lt;b|c$ ")+`<m:f><m:num>`+mrun("x")+`</m:num><m:den>`+mrun("y_1")+`</m:den></m:f>`+
		`<m:d><m:dPr><m:begChr m:val="|"/><m:endChr m:val="⟧"/></m:dPr><m:e><m:r><m:rPr><m:nor/></m:rPr><m:t>&lt;b> `+"``` "+`\</m:t></m:r></m:e></m:d></m:oMath>`+
		r("", "7")+`</w:p><m:oMathPara`+nsM+`><m:oMath><m:eqArr><m:e>`+mrun("- a&amp;=1")+`</m:e><m:e>`+mrun("# b")+`</m:e></m:eqArr></m:oMath></m:oMathPara>`+
		li("1", "0", `<m:oMathPara`+nsM+`><m:oMath><m:nary><m:naryPr><m:chr m:val="∑"/></m:naryPr><m:sub>`+mrun("i")+`</m:sub><m:sup/><m:e>`+mrun("i")+`</m:e></m:nary></m:oMath></m:oMathPara>`), numbering)
	known := map[string]bool{}
	for _, code := range lossCodes {
		known[code] = true
	}
	f.Fuzz(func(t *testing.T, body, numbering string) {
		data := fuzzDocument(body, numbering)
		doc, _, err := docx.Read(bytes.NewReader(data), int64(len(data)), docx.Options{})
		if err != nil {
			return
		}
		for _, opts := range []Options{{}, {DropHeadingNumbers: true, SimplifyListLabels: true, Schemes: []string{}}} {
			md, losses := Write(doc, opts)
			md2, losses2 := Write(doc, opts)
			if !bytes.Equal(md, md2) || len(losses) != len(losses2) {
				t.Fatal("drugi zapis dał inny wynik")
			}
			if limit := 1024*(len(body)+len(numbering)) + 1<<16; len(md) > limit {
				t.Fatalf("wynik ma %d bajtów z %d bajtów treści", len(md), len(body)+len(numbering))
			}
			if problem := canonical(md); problem != "" {
				t.Fatalf("%s: %q", problem, md)
			}
			for i, l := range losses {
				if !known[l.Code] || l != losses2[i] {
					t.Fatalf("strata %+v, w drugim zapisie %+v", l, losses2[i])
				}
			}
		}
	})
}
