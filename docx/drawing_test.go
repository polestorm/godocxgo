package docx

import (
	"io"
	"testing"

	"github.com/polestorm/godocxgo/internal/docxtest"
)

const (
	drawingNS = ` xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"` +
		` xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"` +
		` xmlns:wps="` + nsWPS + `" xmlns:wpg="` + nsWPG + `" xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart"` +
		` xmlns:mc="` + nsMC + `" xmlns:v="` + nsVML + `" xmlns:o="` + nsOffice + `" xmlns:m="` + nsMath + `" xmlns:wp14="urn:x-wp14"`
	imageData = "\x89PNG\r\n\x1a\nnot really a picture"
)

// drawingDoc buduje dokument z obrazem w pakiecie (relacja img), obrazem połączonym (ext), relacją do części,
// której nie ma (gone), i odnośnikiem (link). body to zawartość jednego akapitu.
func drawingDoc(body string) []byte {
	return docxtest.Package(
		contentTypes(wordType, `<Default Extension="png" ContentType="image/png"/>`),
		rels("_rels/.rels", `<Relationship Id="rId1" Type="`+relOfficeDocument+`" Target="word/document.xml"/>`),
		docxtest.Part{Name: "word/document.xml", Content: `<w:document xmlns:w="` + docxtest.NamespaceW + `" xmlns:r="` + docxtest.NamespaceR + `"` +
			drawingNS + ` mc:Ignorable="wp14"><w:body><w:p>` + body + `</w:p></w:body></w:document>`},
		docxtest.Part{Name: "word/media/image1.png", Content: imageData},
		rels("word/_rels/document.xml.rels", `<Relationship Id="img" Type="`+relPrefix+`image" Target="media/image1.png"/>`+
			`<Relationship Id="ext" Type="`+relPrefix+`image" Target="http://example.org/a.png" TargetMode="External"/>`+
			`<Relationship Id="gone" Type="`+relPrefix+`image" Target="media/none.png"/>`+
			`<Relationship Id="link" Type="`+relHyperlink+`" Target="http://example.org/" TargetMode="External"/>`))
}

func pic(name, blip string) string {
	return `<pic:pic><pic:nvPicPr><pic:cNvPr id="0" name="` + name + `" descr="z pic"/><pic:cNvPicPr/></pic:nvPicPr>` +
		`<pic:blipFill>` + blip + `<a:stretch/></pic:blipFill><pic:spPr/></pic:pic>`
}

func graphic(kind, docPr, data string) string {
	return `<w:r><w:drawing><wp:` + kind + `><wp:extent cx="1" cy="1"/>` + docPr + `<wp:cNvGraphicFramePr/>` +
		`<a:graphic><a:graphicData uri="x">` + data + `</a:graphicData></a:graphic></wp:` + kind + `></w:drawing></w:r>`
}

// TestImages: obraz w wierszu i zakotwiczony z tekstem alternatywnym, obraz z odnośnikiem, obraz połączony
// (adres w modelu, nic nie jest pobierane), obraz bez danych; zasób wydawany bez zmiany, raz na część.
// REQ: OBJ-012
func TestImages(t *testing.T) {
	doc, losses, err := read(drawingDoc(`<w:r><w:t>a</w:t></w:r>` +
		graphic("inline", `<wp:docPr id="1" name="Obraz 1" title="Tytuł" descr="Opis"/>`, pic("image1.png", `<a:blip r:embed="img"/>`)) +
		graphic("anchor", `<wp:docPr id="2" name="Obraz 2"><a:hlinkClick r:id="link" tooltip="dalej"/></wp:docPr>`, pic("p", `<a:blip r:embed="img" r:link="ext"/>`)) +
		graphic("inline", `<wp:docPr id="3" name="Obraz 3"/>`, pic("p", `<a:blip r:link="ext"/>`)) +
		graphic("inline", `<wp:docPr id="4" name="Obraz 4"/>`, pic("p", `<a:blip r:embed="gone"/>`)) +
		graphic("inline", `<wp:docPr id="5" name="Obraz 5"/>`, pic("p", `<a:blip r:embed="brak"/>`)) +
		graphic("inline", `<wp:docPr id="6" name="Obraz 6"/>`, pic("p", `<a:blip/>`))))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "model", dumpWithoutPositions(doc), `p
  text "a"
  image part=/word/media/image1.png type=image/png name="Obraz 1" title="Tytuł" descr="Opis"
  link url="http://example.org/" tooltip="dalej"
    image part=/word/media/image1.png type=image/png url="http://example.org/a.png" name="Obraz 2" descr="z pic" floating
  image url="http://example.org/a.png" name="Obraz 3" descr="z pic"
  image name="Obraz 4" descr="z pic"
  image name="Obraz 5" descr="z pic"
  image name="Obraz 6" descr="z pic"
resource /word/media/image1.png type=image/png size=28`)
	check(t, "straty", lossCodesOf(losses), "external-relationship image http://example.org/a.png; image-missing /word/media/none.png; "+
		"relationship-missing brak; image-missing ")
	if got := doc.Body[0].(*Paragraph).Text(); got != "a" {
		t.Errorf("tekst akapitu: %q", got)
	}
	rc, err := doc.Resources[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	if b, err := io.ReadAll(rc); err != nil || string(b) != imageData {
		t.Errorf("zasób: %q, %v", b, err)
	}
}

// TestTextBoxes: pole tekstowe DrawingML i VML jako bloki w miejscu kotwicy; gałąź Choice z kształtem Worda 2010
// brana bez zgłoszenia; akapity pola w Paragraphs i w numeracji części; pole w polu.
// REQ: OBJ-013 OBJ-017
func TestTextBoxes(t *testing.T) {
	box := func(content string) string {
		return `<wps:wsp><wps:cNvPr id="1" name="Pole" descr="opis pola"/><wps:spPr/><wps:txbx><w:txbxContent>` + content + `</w:txbxContent></wps:txbx><wps:bodyPr/></wps:wsp>`
	}
	vml := `<w:pict><v:shapetype id="t"/><v:shape type="#t" alt="stare" style="position:absolute;width:1pt"><v:textbox><w:txbxContent><w:p><w:r><w:t>vml</w:t></w:r></w:p></w:txbxContent></v:textbox></v:shape></w:pict>`
	doc, losses, err := read(drawingDoc(`<w:r><w:t>przed</w:t></w:r>` +
		`<w:r><mc:AlternateContent><mc:Choice Requires="wps"><w:drawing><wp:anchor>` +
		`<mc:AlternateContent><mc:Choice Requires="wp14"><wp:positionH/></mc:Choice><mc:Fallback><wp:positionH/></mc:Fallback></mc:AlternateContent>` +
		`<wp:docPr id="1" name="Pole tekstowe 1"/><a:graphic><a:graphicData uri="x">` +
		box(`<w:p><w:r><w:t>w polu</w:t></w:r>`+graphic("inline", `<wp:docPr id="2" name="Wewnątrz"/>`, box(`<w:tbl><w:tr><w:tc><w:p><w:r><w:t>głębiej</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`))+`</w:p>`) +
		`</a:graphicData></a:graphic></wp:anchor></w:drawing></mc:Choice><mc:Fallback>` + vml + `</mc:Fallback></mc:AlternateContent></w:r>` +
		`<w:r>` + vml + `<w:t>po</w:t></w:r>` +
		`<w:r><mc:AlternateContent><mc:Choice Requires="wps wp14">` + graphic("inline", "", box("")) + `</mc:Choice><mc:Fallback><w:t>zastępczo</w:t></mc:Fallback></mc:AlternateContent></w:r>`))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "model", dumpWithoutPositions(doc), `p
  text "przed"
  textbox name="Pole tekstowe 1" descr="opis pola" floating
    p
      text "w polu"
      textbox name="Wewnątrz" descr="opis pola"
        table cols=1
          row
            cell col=0
              p
                text "głębiej"
  textbox descr="stare" floating
    p
      text "vml"
  text "pozastępczo"`)
	check(t, "straty", lossCodesOf(losses), "external-relationship image http://example.org/a.png; alternate-content-fallback requires wps wp14")
	var texts []string
	for _, p := range Paragraphs(doc.Body) {
		texts = append(texts, p.Text())
	}
	check(t, "akapity", joinLines(texts), "przedpozastępczo\nw polu\ngłębiej\nvml")
}

func joinLines(s []string) string {
	out := ""
	for i, x := range s {
		if i > 0 {
			out += "\n"
		}
		out += x
	}
	return out
}

// TestDrawingsDropped: kształt bez tekstu, wykres, diagram i element nieznany są zgłaszane z rodzajem; grupa
// oddaje swoje obrazy i pola tekstowe; kształt kontynuujący tekst innego pola nie jest stratą.
// REQ: OBJ-014
func TestDrawingsDropped(t *testing.T) {
	doc, losses, err := read(drawingDoc(
		graphic("inline", `<wp:docPr id="1" name="Kształt"/>`, `<wps:wsp><wps:spPr/><wps:bodyPr/></wps:wsp>`) +
			graphic("inline", `<wp:docPr id="2" name="Wykres"/>`, `<c:chart r:id="img"/>`) +
			graphic("inline", `<wp:docPr id="3" name="Diagram"/>`, `<dgm:relIds xmlns:dgm="http://schemas.openxmlformats.org/drawingml/2006/diagram"/>`) +
			graphic("inline", `<wp:docPr id="4" name="Inne"/>`, `<x:y xmlns:x="urn:x"><w:p/></x:y>`) +
			graphic("anchor", `<wp:docPr id="5" name="Grupa" descr="opis grupy"/>`, `<wpg:wgp><wpg:cNvGrpSpPr/><wpg:grpSpPr/>`+pic("w grupie", `<a:blip r:embed="img"/>`)+
				`<wpg:grpSp><wps:wsp><wps:spPr/></wps:wsp><wps:wsp><wps:txbx><w:txbxContent><w:p><w:r><w:t>t</w:t></w:r></w:p></w:txbxContent></wps:txbx></wps:wsp>`+
				`<wps:wsp><wps:linkedTxbx id="1" seq="1"/></wps:wsp></wpg:grpSp></wpg:wgp>`) +
			`<w:r><w:drawing><wp:obcy/></w:drawing></w:r>`))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "model", dumpWithoutPositions(doc), `p
  image part=/word/media/image1.png type=image/png name="w grupie" descr="z pic" floating
  textbox floating
    p
      text "t"
resource /word/media/image1.png type=image/png size=28`)
	check(t, "straty", lossCodesOf(losses), "external-relationship image http://example.org/a.png; drawing-dropped shape; drawing-dropped chart; drawing-dropped diagram; "+
		"drawing-dropped x:y; drawing-dropped shape; unknown-element wp:obcy http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing")
	if l := losses[5]; l.Path != "/w:document[1]/w:body[1]/w:p[1]/w:r[5]/w:drawing[1]/wp:anchor[1]/a:graphic[1]/a:graphicData[1]/wpg:wgp[1]/wpg:grpSp[1]/wps:wsp[1]" {
		t.Errorf("miejsce straty: %s", l.Path)
	}
}

// TestVML: obraz i pole tekstowe z w:pict, definicja kształtu pomijana, grupa oddaje kształty, kształt bez
// obrazu i tekstu zgłaszany; w:object daje obraz podglądu oznaczony jako podgląd obiektu.
// REQ: OBJ-015 OBJ-016
func TestVML(t *testing.T) {
	doc, losses, err := read(drawingDoc(
		`<w:r><w:pict><v:shapetype id="_x0000_t75"><v:stroke/><v:formulas><v:f eqn="x"/></v:formulas></v:shapetype>` +
			`<v:shape id="s" type="#_x0000_t75" alt="Opis VML" style="width:10pt;height:10pt"><v:imagedata r:id="img" o:title="t"/><o:lock/></v:shape></w:pict></w:r>` +
			`<w:r><w:pict><v:group><v:rect/><v:shape><v:imagedata r:href="ext"/></v:shape><v:group><v:line from="0,0" to="1,1"/></v:group></v:group>` +
			`<v:shape><v:textpath string="PROJEKT"/></v:shape><v:shape><v:textbox><div>html</div></v:textbox></v:shape><w:binData/></w:pict></w:r>` +
			`<w:r><w:object><v:shape style="width:1pt"><v:imagedata r:id="img"/></v:shape><o:OLEObject Type="Embed" ProgID="Excel.Sheet.12" r:id="ole"/>` +
			`<w:objectEmbed r:id="ole"/><w:control r:id="ole"/></w:object></w:r>` +
			`<w:r><w:object>` + `<w:drawing><wp:inline><wp:docPr id="1" name="Obiekt"/><a:graphic><a:graphicData uri="x">` + pic("p", `<a:blip r:embed="img"/>`) +
			`</a:graphicData></a:graphic></wp:inline></w:drawing>` + `</w:object></w:r>`))
	if err != nil {
		t.Fatal(err)
	}
	check(t, "model", dumpWithoutPositions(doc), `p
  image part=/word/media/image1.png type=image/png descr="Opis VML"
  image url="http://example.org/a.png"
  image part=/word/media/image1.png type=image/png object
  image part=/word/media/image1.png type=image/png name="Obiekt" descr="z pic" object
resource /word/media/image1.png type=image/png size=28`)
	check(t, "straty", lossCodesOf(losses), "external-relationship image http://example.org/a.png; drawing-dropped v:rect; drawing-dropped v:line; "+
		"drawing-dropped v:shape; drawing-dropped v:shape; unknown-element w:binData http://schemas.openxmlformats.org/wordprocessingml/2006/main")
}

// TestMath: wzór w akapicie daje węzeł z budową i ze znakami wzoru; w tekście akapitu stoi za niego U+FFFC; wzór
// między blokami dostaje własny akapit; właściwość przebiegu w:oMath to wygląd.
// REQ: OBJ-018
func TestMath(t *testing.T) {
	data := drawingDoc(`<w:r><w:rPr><w:oMath/></w:rPr><w:t xml:space="preserve">pole </w:t></w:r>` +
		`<m:oMath><m:r><m:t>S=π</m:t></m:r><m:sSup><m:e><m:r><w:rPr><w:b/></w:rPr><m:t>r</m:t></m:r></m:e><m:sup><m:r><m:t>2</m:t></m:r></m:sup></m:sSup></m:oMath>` +
		`<m:oMathPara><m:oMathParaPr/><m:oMath><m:f><m:num><m:r><m:t>a</m:t></m:r></m:num><m:den><m:r><m:t>b</m:t></m:r></m:den></m:f></m:oMath></m:oMathPara>` +
		`</w:p><m:oMathPara><m:oMath><m:r><m:t>x</m:t></m:r></m:oMath></m:oMathPara><w:p>`)
	doc, losses, err := read(data)
	if err != nil {
		t.Fatal(err)
	}
	check(t, "model", dumpWithoutPositions(doc), `p
  text "pole "
  math "S=πr2" latex "S=\\pi r^{2}"
  math "ab" latex "\\frac{a}{b}" display
p
  math "x" latex "x" display
p`)
	check(t, "straty", lossCodesOf(losses), "external-relationship image http://example.org/a.png")
	if got := doc.Body[0].(*Paragraph).Text(); got != "pole \uFFFC\uFFFC" {
		t.Errorf("tekst akapitu: %q", got)
	}
}
