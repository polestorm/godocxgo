package docx

import "testing"

// TestTrackedChanges: wstawienia, usunięcia i przeniesienia tekstu trafiają do modelu jako Change; tekst akapitu
// to wersja po przyjęciu zmian.
// REQ: OBJ-001 OBJ-002
func TestTrackedChanges(t *testing.T) {
	doc, losses, err := read(buildDoc(`<w:p><w:r><w:t xml:space="preserve">Ala </w:t></w:r>`+
		`<w:ins w:id="1" w:author="Anna Przykładowa" w:date="2026-11-27T10:00:00Z"><w:r><w:t xml:space="preserve">nie </w:t></w:r>`+
		`<w:del w:id="2" w:author="Jan Testowy"><w:r><w:delText>wcale </w:delText></w:r></w:del></w:ins>`+
		`<w:r><w:t xml:space="preserve">ma </w:t></w:r><w:del w:id="3" w:author="Jan Testowy" w:date="2026-11-27T11:00:00Z"><w:r><w:rPr><w:b/></w:rPr><w:delText>psa</w:delText></w:r></w:del>`+
		`<w:ins w:id="4" w:author="Jan Testowy"><w:r><w:t>kota</w:t></w:r></w:ins><w:ins w:id="5" w:author="x"/>`+
		`<w:moveFromRangeStart w:id="6" w:name="move1"/><w:moveFrom w:id="7" w:author="Jan Testowy"><w:r><w:t>.</w:t></w:r></w:moveFrom><w:moveFromRangeEnd w:id="6"/>`+
		`<w:moveToRangeStart w:id="8" w:name="move1"/><w:moveTo w:id="9" w:author="Jan Testowy"><w:r><w:t>!</w:t></w:r></w:moveTo><w:moveToRangeEnd w:id="8"/>`+
		`<w:customXmlInsRangeStart w:id="10"/><w:customXmlInsRangeEnd w:id="10"/></w:p>`+
		`<w:p><w:del w:id="11" w:author="Jan Testowy"><w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:delInstrText> PAGE </w:delInstrText></w:r>`+
		`<w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:delText>7</w:delText></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r></w:del></w:p>`, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "tekst", doc.Body[0].(*Paragraph).Text(), "Ala nie ma kota!")
	check(t, "tekst pola usuniętego", doc.Body[1].(*Paragraph).Text(), "")
	check(t, "model", dumpWithoutPositions(doc), `p
  text "Ala "
  inserted author="Anna Przykładowa" date=2026-11-27T10:00:00Z
    text "nie "
    deleted author="Jan Testowy" date=
      text "wcale"
  text "ma "
  deleted author="Jan Testowy" date=2026-11-27T11:00:00Z
    text "psa" [b]
  inserted author="Jan Testowy" date=
    text "kota"
  moved-from author="Jan Testowy" date=
    text "."
  moved-to author="Jan Testowy" date=
    text "!"
p
  deleted author="Jan Testowy" date=
    field "PAGE"
      text "7"`)
	if len(losses) != 0 {
		t.Errorf("straty: %s", lossCodesOf(losses))
	}
}

// TestTrackedStructure: zmiana śledzona znaku akapitu, wiersza i komórki jest w modelu; zapis właściwości sprzed
// zmiany jest zgłaszany jako property-change-dropped, a obowiązują właściwości bieżące.
// REQ: OBJ-003 OBJ-004
func TestTrackedStructure(t *testing.T) {
	doc, losses, err := read(buildDoc(
		`<w:p><w:pPr><w:jc w:val="center"/><w:rPr><w:del w:id="1" w:author="Jan Testowy" w:date="2026-11-27T10:00:00Z"/><w:rPrChange w:id="2"><w:rPr><w:b/></w:rPr></w:rPrChange></w:rPr>`+
			`<w:pPrChange w:id="3"><w:pPr><w:jc w:val="right"/></w:pPr></w:pPrChange></w:pPr>`+
			`<w:r><w:rPr><w:i/><w:rPrChange w:id="4"><w:rPr><w:b/></w:rPr></w:rPrChange></w:rPr><w:t>a</w:t></w:r></w:p>`+
			`<w:tbl><w:tblPr><w:tblPrChange w:id="5"><w:tblPr/></w:tblPrChange></w:tblPr>`+
			`<w:tr><w:tblPrEx><w:tblPrExChange w:id="6"/></w:tblPrEx><w:trPr><w:ins w:id="7" w:author="Anna Przykładowa"/><w:trPrChange w:id="8"/></w:trPr>`+
			`<w:tc><w:tcPr><w:cellDel w:id="9" w:author="Jan Testowy"/><w:cellMerge w:id="10" w:vMerge="rest"/><w:tcPrChange w:id="11"/></w:tcPr><w:p/></w:tc>`+
			`<w:tc><w:tcPr><w:cellIns w:id="12" w:author="Jan Testowy"/></w:tcPr><w:p/></w:tc></w:tr>`+
			`<w:tr><w:trPr><w:del w:id="13" w:author="Jan Testowy"/></w:trPr><w:tc><w:p/></w:tc></w:tr></w:tbl>`, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "model", dumpWithoutPositions(doc), `p align=center mark-deleted author="Jan Testowy" date=2026-11-27T10:00:00Z
  text "a" [i]
table cols=2
  row inserted author="Anna Przykładowa" date=
    cell col=0 deleted author="Jan Testowy" date=
      p
    cell col=1 inserted author="Jan Testowy" date=
      p
  row deleted author="Jan Testowy" date=
    cell col=0
      p`)
	check(t, "straty", lossCodesOf(losses), "property-change-dropped w:rPrChange; property-change-dropped w:pPrChange; property-change-dropped w:rPrChange; "+
		"property-change-dropped w:tblPrChange; property-change-dropped w:tblPrExChange; property-change-dropped w:trPrChange; "+
		"property-change-dropped w:cellMerge; property-change-dropped w:tcPrChange")
	if l := losses[1]; l.Path != "/w:document[1]/w:body[1]/w:p[1]/w:pPr[1]/w:pPrChange[1]" || l.Line == 0 {
		t.Errorf("miejsce straty: %+v", l)
	}
}
