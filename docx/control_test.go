package docx

import "testing"

func sdt(props, content string) string {
	return `<w:sdt><w:sdtPr>` + props + `</w:sdtPr><w:sdtEndPr><w:rPr><w:b/></w:rPr></w:sdtEndPr><w:sdtContent>` + content + `</w:sdtContent></w:sdt>`
}

// TestContentControls: kontrolka treści wokół bloków i w akapicie, z właściwościami, które model przenosi.
// REQ: OBJ-005 OBJ-006
func TestContentControls(t *testing.T) {
	doc, losses, err := read(buildDoc(
		sdt(`<w:rPr><w:b/></w:rPr><w:alias w:val="Uwagi"/><w:tag w:val="uwagi"/><w:id w:val="7"/><w:lock w:val="sdtLocked"/>`+
			`<w:placeholder><w:docPart w:val="DefaultPlaceholder_1"/></w:placeholder><w:temporary/><w:label w:val="1"/><w:tabIndex w:val="2"/>`,
			`<w:p><w:r><w:t>raz</w:t></w:r></w:p>`+sdt(`<w:docPartObj><w:docPartGallery w:val="Table of Contents"/><w:docPartUnique/></w:docPartObj>`, `<w:p/>`))+
			`<w:p><w:r><w:t xml:space="preserve">Data: </w:t></w:r>`+
			sdt(`<w:tag w:val="data"/><w:showingPlcHdr/><w:dataBinding w:xpath="/a/b" w:storeItemID="{1}"/>`+
				`<w:date w:fullDate="2027-03-02T00:00:00Z"><w:dateFormat w:val="yyyy-MM-dd"/><w:lid w:val="pl-PL"/><w:storeMappedDataAs w:val="dateTime"/><w:calendar w:val="gregorian"/></w:date>`,
				`<w:r><w:t>2027-</w:t></w:r><w:r><w:rPr><w:b/></w:rPr><w:t>03</w:t></w:r>`)+
			sdt(`<w:dropDownList><w:listItem w:displayText="tak" w:value="1"/><w:listItem w:value="0"/></w:dropDownList>`, `<w:r><w:t>tak</w:t></w:r>`)+
			sdt(`<w:comboBox><w:listItem w:displayText="a" w:value="a"/></w:comboBox>`, ``)+
			sdt(`<w14:checkbox xmlns:w14="`+nsW14+`"><w14:checked w14:val="1"/><w14:checkedState w14:val="2612"/></w14:checkbox>`, `<w:r><w:t>☒</w:t></w:r>`)+
			sdt(`<w:text w:multiLine="1"/>`, `<w:r><w:t>x</w:t></w:r>`)+sdt(`<w:picture/>`, ``)+sdt(`<w:equation/>`, ``)+sdt(`<w:citation/>`, ``)+
			sdt(`<w:bibliography/>`, ``)+sdt(`<w:group/>`, ``)+sdt(`<w:richText/><w:unknown/>`, ``)+`</w:p>`, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "model", dumpWithoutPositions(doc), `control kind=rich-text tag="uwagi" title="Uwagi" lock=sdtLocked
  p
    text "raz"
  control kind=doc-part gallery="Table of Contents"
    p
p
  text "Data: "
  control kind=date tag="data" placeholder date=2027-03-02T00:00:00Z format="yyyy-MM-dd" binding="/a/b"
    text "2027-"
    text "03" [b]
  control kind=drop-down items=[{"tak" "1"} {"0" "0"}]
    text "tak"
  control kind=combo-box items=[{"a" "a"}]
  control kind=checkbox checked=true
    text "☒"
  control kind=text
    text "x"
  control kind=picture
  control kind=equation
  control kind=citation
  control kind=bibliography
  control kind=group
  control kind=rich-text`)
	check(t, "tekst", doc.Body[1].(*Paragraph).Text(), "Data: 2027-03tak☒x")
	if got := len(Paragraphs(doc.Body)); got != 3 {
		t.Errorf("Paragraphs: %d akapitów", got)
	}
	check(t, "straty", lossCodesOf(losses), "unknown-element w:unknown http://schemas.openxmlformats.org/wordprocessingml/2006/main")
}

// TestRowAndCellControls: kontrolka wokół wierszy (sekcja powtarzana) i wokół komórki zostaje przy wierszu
// i komórce; opakowania w:customXml, w:bdo i w:dir są przezroczyste.
// REQ: OBJ-005 OBJ-007
func TestRowAndCellControls(t *testing.T) {
	const w15 = ` xmlns:w15="` + nsW15 + `"`
	doc, losses, err := read(buildDoc(`<w:tbl>`+tr("", tc("", "nagłówek"))+
		sdt(`<w:tag w:val="pozycje"/><w15:repeatingSection`+w15+`/>`,
			sdt(`<w15:repeatingSectionItem`+w15+`/>`, tr("", tc("", "a"), sdt(`<w:tag w:val="ok"/>`, tc("", "b"))))+
				sdt(`<w15:repeatingSectionItem`+w15+`/>`, tr("", tc("", "c"))))+
		`<w:customXml w:element="x"><w:customXmlPr><w:attr w:name="n" w:val="v"/></w:customXmlPr>`+tr("", `<w:customXml w:element="y">`+tc("", "d")+`</w:customXml>`)+`</w:customXml>`+
		`</w:tbl><w:customXml w:element="z"><w:p><w:customXml w:element="q"><w:r><w:t>e</w:t></w:r></w:customXml>`+
		`<w:bdo w:val="rtl"><w:r><w:t>f</w:t></w:r></w:bdo><w:dir w:val="ltr"><w:r><w:t>g</w:t></w:r></w:dir></w:p></w:customXml>`, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "model", dumpWithoutPositions(doc), `table cols=2
  row
    cell col=0
      p
        text "nagłówek"
  row control[kind=repeating-section tag="pozycje"] control[kind=repeating-item]
    cell col=0
      p
        text "a"
    cell col=1 control[kind=rich-text tag="ok"]
      p
        text "b"
  row control[kind=repeating-section tag="pozycje"] control[kind=repeating-item]
    cell col=0
      p
        text "c"
  row
    cell col=0
      p
        text "d"
p
  text "efg"`)
	rows := doc.Body[0].(*Table).Rows
	if rows[1].Controls[0] != rows[2].Controls[0] || rows[1].Controls[1] == rows[2].Controls[1] {
		t.Errorf("wiersze jednej sekcji powinny dzielić kontrolkę sekcji i mieć osobne kontrolki pozycji")
	}
	if len(losses) != 0 {
		t.Errorf("straty: %s", lossCodesOf(losses))
	}
}
