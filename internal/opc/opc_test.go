package opc

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/polestorm/godocxgo/internal/docxtest"
	"github.com/polestorm/gozipgo/zipreader"
)

const (
	typesHead = `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`
	relsHead  = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
	mainType  = "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"
)

func types(body string) docxtest.Part {
	return docxtest.Part{Name: "[Content_Types].xml", Content: typesHead + body + `</Types>`}
}

func defaults() string {
	return `<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>`
}

func open(t *testing.T, parts ...docxtest.Part) (*Package, error) {
	t.Helper()
	data := docxtest.Package(parts...)
	return Open(bytes.NewReader(data), int64(len(data)), Options{})
}

func mustOpen(t *testing.T, parts ...docxtest.Part) *Package {
	t.Helper()
	p, err := open(t, parts...)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func wantCode(t *testing.T, err error, code string) *Error {
	t.Helper()
	var oe *Error
	if !errors.As(err, &oe) || oe.Code != code {
		t.Fatalf("błąd %v, oczekiwany kod %s", err, code)
	}
	return oe
}

// TestContentTypes: nadpisanie ma pierwszeństwo przed rozszerzeniem; rozszerzenie i nazwa części są porównywane
// bez względu na wielkość liter; parametry typu są odcinane; wpis bez typu zostaje z pustym typem i uwagą.
// REQ: PKG-003
func TestContentTypes(t *testing.T) {
	p := mustOpen(t,
		types(defaults()+`<Default Extension="PNG" ContentType="Image/PNG; q=1"/>`+
			`<Override PartName="/WORD/document.xml" ContentType="`+mainType+`"/>`),
		docxtest.Part{Name: "word/document.xml", Content: "<a/>"},
		docxtest.Part{Name: "word/styles.xml", Content: "<a/>"},
		docxtest.Part{Name: "word/media/image1.png", Content: "x"},
		docxtest.Part{Name: "word/document.xml~", Content: "x"},
	)
	want := map[string]string{
		"/word/document.xml": mainType, "/word/styles.xml": "application/xml",
		"/word/media/image1.png": "image/png", "/word/document.xml~": "",
	}
	if len(p.Parts()) != len(want) {
		t.Fatalf("%d części zamiast %d", len(p.Parts()), len(want))
	}
	for _, part := range p.Parts() {
		if ct, ok := want[part.Name]; !ok || ct != part.ContentType {
			t.Errorf("%s: typ %q, oczekiwany %q", part.Name, part.ContentType, ct)
		}
	}
	if n := p.Notices(); len(n) != 1 || n[0].Code != NoticeNoContentType || n[0].Part != "/word/document.xml~" {
		t.Errorf("uwagi: %+v", n)
	}
	if part, ok := p.Part("/Word/DOCUMENT.xml"); !ok || part.Name != "/word/document.xml" {
		t.Errorf("część po nazwie równoważnej: %+v %v", part, ok)
	}
	rc, err := p.OpenPart("/word/styles.xml")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(rc)
	rc.Close()
	if string(b) != "<a/>" {
		t.Errorf("treść części: %q", b)
	}
	if _, err := p.OpenPart("/word/none.xml"); err == nil {
		t.Error("brak błędu dla części, której nie ma")
	} else {
		wantCode(t, err, CodeNoPart)
	}
}

// TestPackageErrors: każdy błąd pakietu ma stały kod, nazwę części i, dla XML, wiersz i kolumnę.
// REQ: PKG-003 PKG-007 PKG-009
func TestPackageErrors(t *testing.T) {
	doc := docxtest.Part{Name: "word/document.xml", Content: "<a/>"}
	cases := []struct {
		name  string
		parts []docxtest.Part
		code  string
		line  int
	}{
		{"no content types", []docxtest.Part{doc}, CodeNoContentTypes, 0},
		{"foreign element", []docxtest.Part{types(`<x xmlns="urn:x"/>`), doc}, CodeContentTypesInvalid, 1},
		{"unknown element", []docxtest.Part{types("\n<Other/>"), doc}, CodeContentTypesInvalid, 2},
		{"default without type", []docxtest.Part{types(`<Default Extension="xml"/>`), doc}, CodeContentTypesInvalid, 1},
		{"override without slash", []docxtest.Part{types(`<Override PartName="a.xml" ContentType="a/b"/>`), doc}, CodeContentTypesInvalid, 1},
		{"two types for one extension", []docxtest.Part{types(`<Default Extension="xml" ContentType="a/b"/><Default Extension="XML" ContentType="a/c"/>`), doc}, CodeContentTypesInvalid, 1},
		{"doctype", []docxtest.Part{{Name: "[Content_Types].xml", Content: `<!DOCTYPE Types [<!ENTITY a "b">]>` + typesHead + `</Types>`}, doc}, CodeDoctype, 1},
		{"not well-formed", []docxtest.Part{{Name: "[Content_Types].xml", Content: typesHead + "\n<Default"}, doc}, "", 2},
		{"names differ in case only", []docxtest.Part{types(defaults()), doc, {Name: "Word/Document.xml", Content: "<a/>"}}, CodePartNameDuplicate, 0},
		{"segment ends with a dot", []docxtest.Part{types(defaults()), {Name: "word./a.xml", Content: "<a/>"}}, CodePartNameInvalid, 0},
	}
	for _, c := range cases {
		_, err := open(t, c.parts...)
		var oe *Error
		if !errors.As(err, &oe) {
			t.Errorf("%s: błąd %v nie jest *opc.Error", c.name, err)
			continue
		}
		if c.code != "" && oe.Code != c.code || c.code == "" && !strings.HasPrefix(oe.Code, "xml-") {
			t.Errorf("%s: kod %s, oczekiwany %s", c.name, oe.Code, c.code)
		}
		if oe.Line != c.line {
			t.Errorf("%s: wiersz %d, oczekiwany %d (%v)", c.name, oe.Line, c.line, oe)
		}
	}

	compound := append([]byte(compoundMagic), make([]byte, 512)...)
	_, err := Open(bytes.NewReader(compound), int64(len(compound)), Options{})
	wantCode(t, err, CodeCompoundFile)

	// błąd archiwum przechodzi bez zmiany
	_, err = Open(bytes.NewReader([]byte("to nie jest archiwum")), 20, Options{})
	var ze *zipreader.Error
	if !errors.As(err, &ze) {
		t.Errorf("błąd archiwum %v nie jest *zipreader.Error", err)
	}
}

// TestLimits: limit liczby części i rozmiaru części daje błąd zipreader ze stałym kodem; limit relacji błąd pakietu.
// REQ: PKG-002
func TestLimits(t *testing.T) {
	data := docxtest.Package(types(defaults()),
		docxtest.Part{Name: "_rels/.rels", Content: relsHead + `<Relationship Id="a" Type="t" Target="x"/><Relationship Id="b" Type="t" Target="y"/></Relationships>`},
		docxtest.Part{Name: "word/document.xml", Content: strings.Repeat("<a/>", 100)})
	var ze *zipreader.Error
	if _, err := Open(bytes.NewReader(data), int64(len(data)), Options{MaxParts: 2}); !errors.As(err, &ze) {
		t.Errorf("MaxParts: błąd %v", err)
	}
	p, err := Open(bytes.NewReader(data), int64(len(data)), Options{MaxPartSize: 300, MaxRelationships: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.OpenPart("/word/document.xml"); !errors.As(err, &ze) {
		t.Errorf("MaxPartSize: błąd %v", err)
	}
	_, err = p.Relationships("")
	wantCode(t, err, CodeTooManyRels)
}

// TestRelationships: relacje pakietu i części, cel rozwiązany względem źródła, cel zewnętrzny bez rozwiązania,
// typ z odmiany Strict sprowadzony do Transitional, źródło bez części relacji bez relacji.
// REQ: PKG-004 PKG-006
func TestRelationships(t *testing.T) {
	p := mustOpen(t, types(defaults()),
		docxtest.Part{Name: "_rels/.rels", Content: relsHead +
			`<Relationship Id="rId1" Type="http://purl.oclc.org/ooxml/officeDocument/relationships/officeDocument" Target="word/document.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="/docProps/core.xml"/>` +
			`</Relationships>`},
		docxtest.Part{Name: "word/document.xml", Content: "<a/>"},
		docxtest.Part{Name: "word/_rels/document.xml.rels", Content: relsHead +
			`<Relationship Id="rId1" Type="` + transRelPrefix + `image" Target="media/image1.png"/>` +
			`<Relationship Id="rId2" Type="` + transRelPrefix + `hyperlink" Target="https://example.org/a#b" TargetMode="External"/>` +
			`<Relationship Id="rId3" Type="` + transRelPrefix + `customXml" Target="../customXml/item1.xml#x"/>` +
			`<Relationship Id="rId4" Type="` + transRelPrefix + `image" Target="NULL:x"/>` +
			`<Relationship Id="rId5" Type="` + transRelPrefix + `image" Target="../../outside.png"/>` +
			`</Relationships>`},
	)
	rels, err := p.Relationships("/")
	if err != nil {
		t.Fatal(err)
	}
	if len(rels) != 2 || rels[0].Type != relOfficeDocument || !rels[0].Strict || rels[0].TargetPart != "/word/document.xml" ||
		rels[1].Strict || rels[1].TargetPart != "/docProps/core.xml" {
		t.Errorf("relacje pakietu: %+v", rels)
	}
	rels, err = p.Relationships("/word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		target   string
		external bool
	}{{"/word/media/image1.png", false}, {"", true}, {"/customXml/item1.xml", false}, {"", false}, {"", false}}
	if len(rels) != len(want) {
		t.Fatalf("%d relacji zamiast %d", len(rels), len(want))
	}
	for i, w := range want {
		if rels[i].TargetPart != w.target || rels[i].External != w.external {
			t.Errorf("relacja %s: cel %q, zewnętrzna %v", rels[i].ID, rels[i].TargetPart, rels[i].External)
		}
	}
	if rels, err := p.Relationships("/word/styles.xml"); err != nil || rels != nil {
		t.Errorf("źródło bez części relacji: %v %v", rels, err)
	}
}

// TestRelationshipsErrors: błędy części relacji mają kod, nazwę części i miejsce.
// REQ: PKG-009
func TestRelationshipsErrors(t *testing.T) {
	for name, body := range map[string]string{
		"missing target": `<Relationship Id="a" Type="t"/>`,
		"duplicate id":   `<Relationship Id="a" Type="t" Target="x"/><Relationship Id="a" Type="t" Target="y"/>`,
		"unknown child":  `<Other/>`,
		"foreign":        `<x xmlns="urn:x"/>`,
	} {
		p := mustOpen(t, types(defaults()), docxtest.Part{Name: "_rels/.rels", Content: relsHead + "\n" + body + `</Relationships>`})
		_, err := p.Relationships("")
		if oe := wantCode(t, err, CodeRelationshipsBad); oe.Part != "/_rels/.rels" || oe.Line != 2 {
			t.Errorf("%s: miejsce %s:%d", name, oe.Part, oe.Line)
		}
	}
}

func TestNames(t *testing.T) {
	for source, want := range map[string]string{
		"": "/_rels/.rels", "/": "/_rels/.rels", "/word/document.xml": "/word/_rels/document.xml.rels", "/a.xml": "/_rels/a.xml.rels",
	} {
		if got := RelationshipsName(source); got != want {
			t.Errorf("RelationshipsName(%q) = %q, oczekiwane %q", source, got, want)
		}
	}
	if got := FoldName("/Word/Zażółć.XML"); got != "/word/zażółć.xml" {
		t.Errorf("FoldName: %q", got)
	}
	for _, c := range [][3]string{
		{"/word/document.xml", "media/a.png", "/word/media/a.png"},
		{"/word/document.xml", "./media/../a.png", "/word/a.png"},
		{"/word/document.xml", "/docProps/app.xml", "/docProps/app.xml"},
		{"", "word/document.xml", "/word/document.xml"},
		{"/", "../x", ""},
		{"/word/document.xml", "", ""},
		{"/word/document.xml", "#only", ""},
		{"/word/document.xml", "file:///c:/x.png", ""},
		{"/word/document.xml", `media\a.png`, ""},
		{"/word/document.xml", "a/b:c", "/word/a/b:c"},
	} {
		if got := ResolveTarget(c[0], c[1]); got != c[2] {
			t.Errorf("ResolveTarget(%q, %q) = %q, oczekiwane %q", c[0], c[1], got, c[2])
		}
	}
}
