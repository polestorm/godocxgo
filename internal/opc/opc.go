// Pakiet opc czyta pakiet Open Packaging Conventions (ECMA-376, część 2): archiwum ZIP, typy zawartości
// i relacje. Nie zna modelu Worda: daje listę części z typami, relacje pakietu i części oraz treść części.
// Archiwum czyta gozipgo/zipreader (ADR 0003), XML czyta goxmlgo/xmlreader (ADR 0002).
//
// Pakiet nie jest tylko do odczytu z założenia (ADR 0004): nazwy części i relacje są trzymane tak, jak je zapisano,
// a równoważność nazw jest osobną funkcją.
package opc

import (
	"io"
	"strconv"
	"strings"

	"github.com/polestorm/goxmlgo/xmlreader"
	"github.com/polestorm/gozipgo/zipreader"
)

// Kody błędów pakietu. Błędy archiwum (zipreader.Error) przechodzą do wywołującego bez zmiany; błąd XML części
// pakietu jest opakowany w Error z kodem czytnika XML i nazwą części.
const (
	CodeCompoundFile        = "opc-compound-file"         // plik to kontener OLE: dokument zaszyfrowany hasłem albo format .doc
	CodeNoContentTypes      = "opc-no-content-types"      // brak [Content_Types].xml
	CodeContentTypesInvalid = "opc-content-types-invalid" // nieznany element, brak atrybutu, powtórzony wpis
	CodePartNameInvalid     = "opc-part-name-invalid"     // nazwa wpisu nie jest nazwą części
	CodePartNameDuplicate   = "opc-part-name-duplicate"   // dwie części o nazwach równoważnych
	CodeRelationshipsBad    = "opc-relationships-invalid" // nieznany element, brak atrybutu, powtórzony Id
	CodeDoctype             = "opc-doctype"               // deklaracja DOCTYPE w części pakietu
	CodeTooManyRels         = "opc-too-many-relationships"
	CodeNoPart              = "opc-no-part" // część o tej nazwie nie istnieje
)

// Kody uwag: nic nie przerywa odczytu, ale wywołujący ma to zgłosić.
const (
	NoticeZipRelaxed    = "zip-relaxed"               // archiwum przyjęte dzięki opcji poluzowania; Detail: nazwa opcji
	NoticeNoContentType = "part-without-content-type" // wpis archiwum bez typu zawartości; Part.ContentType jest pusty
)

// Domyślne limity; ciaśniejsze niż domyślne limity gozipgo (PKG-002).
const (
	DefaultMaxParts         = 10000
	DefaultMaxPartSize      = 256 << 20
	DefaultMaxTotalSize     = 1 << 30
	DefaultMaxRelationships = 100000
)

// Options to limity pakietu. Zero oznacza wartość domyślną, wartość ujemna brak limitu.
type Options struct {
	MaxParts         int   // liczba wpisów archiwum
	MaxPartSize      int64 // rozmiar treści jednej części
	MaxTotalSize     int64 // łączny rozmiar treści wydanej przez wszystkie odczyty
	MaxRelationships int   // liczba relacji jednego źródła
}

// Error to błąd pakietu ze stałym kodem i miejscem.
type Error struct {
	Code         string
	Part         string // nazwa części albo wpisu archiwum, którego dotyczy
	Line, Column int    // miejsce w XML części, od 1; 0, gdy nie dotyczy
	Message      string
}

func (e *Error) Error() string {
	s := e.Code
	if e.Part != "" {
		s += " " + e.Part
	}
	if e.Line > 0 {
		s += ":" + strconv.Itoa(e.Line) + ":" + strconv.Itoa(e.Column)
	}
	return s + ": " + e.Message
}

// Notice to uwaga o pakiecie.
type Notice struct {
	Code   string
	Part   string
	Detail string
}

// Part to jedna część pakietu.
type Part struct {
	Name        string // nazwa części z ukośnikiem na początku, tak jak zapisano w archiwum
	ContentType string // typ zawartości bez parametrów, małymi literami; "" gdy pakiet go nie podaje
	Size        int64
	entry       zipreader.Entry
}

// Relationship to jedna relacja pakietu albo części.
type Relationship struct {
	ID string
	// Type to typ relacji sprowadzony do postaci Transitional: typy z odmiany Strict
	// (http://purl.oclc.org/ooxml/officeDocument/relationships/…) są zamienione na odpowiedniki, a Strict to odnotowuje.
	Type   string
	Strict bool
	Target string // cel tak, jak zapisano
	// External: cel jest poza pakietem (TargetMode="External"); nigdy nie jest pobierany.
	External bool
	// TargetPart to nazwa części, na którą wskazuje cel wewnętrzny, po rozwiązaniu względem źródła, bez fragmentu;
	// "" gdy cel jest zewnętrzny albo nie da się go rozwiązać do nazwy części. Część o tej nazwie nie musi istnieć.
	TargetPart string
}

// Package to otwarty pakiet.
type Package struct {
	zr      *zipreader.Reader
	parts   []Part
	index   map[string]int // nazwa równoważna (FoldName) → indeks w parts
	notices []Notice
	opts    Options
}

const (
	contentTypesItem = "[Content_Types].xml"
	nsContentTypes   = "http://schemas.openxmlformats.org/package/2006/content-types"
	nsRelationships  = "http://schemas.openxmlformats.org/package/2006/relationships"
	strictRelPrefix  = "http://purl.oclc.org/ooxml/officeDocument/relationships/"
	transRelPrefix   = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
	compoundMagic    = "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1"
)

func limit[T int | int64](v, def T) T {
	if v == 0 {
		return def
	}
	return v
}

// Open czyta archiwum, typy zawartości i listę części. Treści części nie czyta.
func Open(ra io.ReaderAt, size int64, opts Options) (*Package, error) {
	opts.MaxParts = limit(opts.MaxParts, DefaultMaxParts)
	opts.MaxPartSize = limit(opts.MaxPartSize, DefaultMaxPartSize)
	opts.MaxTotalSize = limit(opts.MaxTotalSize, DefaultMaxTotalSize)
	opts.MaxRelationships = limit(opts.MaxRelationships, DefaultMaxRelationships)

	if size >= int64(len(compoundMagic)) {
		var head [len(compoundMagic)]byte
		if n, _ := ra.ReadAt(head[:], 0); n == len(head) && string(head[:]) == compoundMagic {
			return nil, &Error{Code: CodeCompoundFile, Message: "the file is an OLE compound file (a document encrypted with a password or a .doc file), not a ZIP package"}
		}
	}
	zr, err := zipreader.New(ra, size, zipreader.Options{
		MaxEntries:           opts.MaxParts,
		MaxEntrySize:         opts.MaxPartSize,
		MaxTotalSize:         opts.MaxTotalSize,
		AllowVersionHostByte: true,
		AllowUnusedZip64:     true,
	})
	if err != nil {
		return nil, err
	}
	p := &Package{zr: zr, index: map[string]int{}, opts: opts}
	entries := zr.Entries()
	for _, r := range zr.Relaxed() {
		n := Notice{Code: NoticeZipRelaxed, Detail: r.Option}
		if r.Entry >= 0 && r.Entry < len(entries) {
			n.Part = "/" + entries[r.Entry].Name
		}
		p.notices = append(p.notices, n)
	}

	var types *contentTypes
	for _, e := range entries {
		if e.Name == contentTypesItem {
			if types, err = p.readContentTypes(e); err != nil {
				return nil, err
			}
			break
		}
	}
	if types == nil {
		return nil, &Error{Code: CodeNoContentTypes, Message: "the archive has no [Content_Types].xml"}
	}
	for _, e := range entries {
		if e.IsDir || e.Name == contentTypesItem {
			continue
		}
		name := "/" + e.Name
		if msg := checkPartName(name); msg != "" {
			return nil, &Error{Code: CodePartNameInvalid, Part: name, Message: msg}
		}
		fold := FoldName(name)
		if i, dup := p.index[fold]; dup {
			return nil, &Error{Code: CodePartNameDuplicate, Part: name, Message: "equivalent to the name of part " + p.parts[i].Name}
		}
		ct := types.lookup(name)
		if ct == "" {
			// Wpis bez typu nie jest częścią według normy, ale relacja może na niego wskazywać (obraz bez wpisu
			// Default): zostaje na liście z pustym typem i z uwagą, żeby nic nie znikło po cichu.
			p.notices = append(p.notices, Notice{Code: NoticeNoContentType, Part: name})
		}
		p.index[fold] = len(p.parts)
		p.parts = append(p.parts, Part{Name: name, ContentType: ct, Size: int64(e.UncompressedSize), entry: e})
	}
	return p, nil
}

// Parts zwraca części w kolejności archiwum. Wycinek należy do pakietu.
func (p *Package) Parts() []Part { return p.parts }

// Notices zwraca uwagi zebrane przy otwarciu.
func (p *Package) Notices() []Notice { return p.notices }

// Part znajduje część po nazwie; nazwy są równoważne bez względu na wielkość liter ASCII (część 2, 9.1.1.4).
func (p *Package) Part(name string) (Part, bool) {
	i, ok := p.index[FoldName(name)]
	if !ok {
		return Part{}, false
	}
	return p.parts[i], true
}

// OpenPart daje treść części. Rozmiar, CRC-32 i limity sprawdza zipreader w trakcie odczytu.
func (p *Package) OpenPart(name string) (io.ReadCloser, error) {
	part, ok := p.Part(name)
	if !ok {
		return nil, &Error{Code: CodeNoPart, Part: name, Message: "no such part"}
	}
	return p.zr.Open(part.entry)
}

// FoldName zwraca nazwę części w postaci do porównań: litery ASCII zamienione na małe.
func FoldName(name string) string {
	for i := 0; i < len(name); i++ {
		if c := name[i]; c >= 'A' && c <= 'Z' {
			b := []byte(name)
			for j := i; j < len(b); j++ {
				if b[j] >= 'A' && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return name
}

// checkPartName sprawdza reguły nazwy części, które da się sprawdzić bez dekodowania (część 2, 9.1.1.1): segmenty
// niepuste, różne od "." i "..", niezakończone kropką. Zwraca opis naruszenia albo "".
func checkPartName(name string) string {
	for _, seg := range strings.Split(name[1:], "/") {
		switch {
		case seg == "":
			return "empty segment"
		case seg == "." || seg == "..":
			return "dot segment"
		case seg[len(seg)-1] == '.':
			return "segment ends with a dot"
		}
	}
	return ""
}

// RelationshipsName zwraca nazwę części relacji dla źródła: "/_rels/.rels" dla pakietu (source "" albo "/"),
// "/word/_rels/document.xml.rels" dla części "/word/document.xml".
func RelationshipsName(source string) string {
	if source == "" || source == "/" {
		return "/_rels/.rels"
	}
	i := strings.LastIndexByte(source, '/')
	return source[:i] + "/_rels/" + source[i+1:] + ".rels"
}

// ResolveTarget rozwiązuje cel relacji wewnętrznej względem źródła do nazwy części: odcina fragment i zapytanie,
// usuwa segmenty "." i "..". Zwraca "" dla celu, który nie jest ścieżką wewnątrz pakietu (ma schemat, wychodzi
// ponad katalog główny, jest pusty).
func ResolveTarget(source, target string) string {
	if i := strings.IndexAny(target, "#?"); i >= 0 {
		target = target[:i]
	}
	if target == "" || strings.Contains(target, "\\") {
		return ""
	}
	if i := strings.IndexByte(target, ':'); i >= 0 && !strings.Contains(target[:i], "/") {
		return "" // schemat adresu
	}
	var segs []string
	if !strings.HasPrefix(target, "/") && source != "" && source != "/" {
		segs = strings.Split(source[1:], "/")
		segs = segs[:len(segs)-1]
	}
	for _, seg := range strings.Split(target, "/") {
		switch seg {
		case "", ".":
		case "..":
			if len(segs) == 0 {
				return ""
			}
			segs = segs[:len(segs)-1]
		default:
			segs = append(segs, seg)
		}
	}
	if len(segs) == 0 {
		return ""
	}
	return "/" + strings.Join(segs, "/")
}

// xmlError opakowuje błąd czytnika XML w Error z nazwą części; inne błędy (archiwum, źródło) zwraca bez zmiany.
func xmlError(part string, err error) error {
	if xe, ok := err.(*xmlreader.Error); ok {
		return &Error{Code: xe.Code, Part: part, Line: xe.Line, Column: xe.Column, Message: xe.Message}
	}
	return err
}

func attr(t xmlreader.Token, name string) (string, bool) {
	for _, a := range t.Attrs {
		if a.Name.Space == "" && a.Name.Local == name {
			return a.Value, true
		}
	}
	return "", false
}

// contentTypes to treść [Content_Types].xml: typy domyślne według rozszerzenia i nadpisania według nazwy części.
type contentTypes struct {
	defaults, overrides map[string]string
}

// lookup zwraca typ zawartości części albo "" (część 2, 10.1.2.4: najpierw nadpisanie, potem rozszerzenie).
func (c *contentTypes) lookup(name string) string {
	fold := FoldName(name)
	if ct, ok := c.overrides[fold]; ok {
		return ct
	}
	base := fold[strings.LastIndexByte(fold, '/')+1:]
	if i := strings.LastIndexByte(base, '.'); i >= 0 {
		return c.defaults[base[i+1:]]
	}
	return ""
}

// mediaType sprowadza typ zawartości do postaci porównywanej: bez parametrów, małymi literami.
func mediaType(s string) string {
	if i := strings.IndexByte(s, ';'); i >= 0 {
		s = s[:i]
	}
	return strings.ToLower(strings.TrimSpace(s))
}

func (p *Package) readContentTypes(e zipreader.Entry) (*contentTypes, error) {
	rc, err := p.zr.Open(e)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	c := &contentTypes{defaults: map[string]string{}, overrides: map[string]string{}}
	bad := func(t xmlreader.Token, msg string) error {
		return &Error{Code: CodeContentTypesInvalid, Part: contentTypesItem, Line: t.Line, Column: t.Column, Message: msg}
	}
	r := xmlreader.New(rc, xmlreader.Options{})
	depth := 0
	for {
		t, err := r.Next()
		if err == io.EOF {
			return c, nil
		}
		if err != nil {
			return nil, xmlError(contentTypesItem, err)
		}
		switch t.Kind {
		case xmlreader.KindDoctype:
			return nil, &Error{Code: CodeDoctype, Part: contentTypesItem, Line: t.Line, Column: t.Column, Message: "DOCTYPE is not allowed in a package"}
		case xmlreader.KindEndElement:
			depth--
		case xmlreader.KindStartElement:
			depth++
			if t.Name.Space != nsContentTypes {
				return nil, bad(t, "element "+t.Name.Local+" is not in the content types namespace")
			}
			switch {
			case depth == 1 && t.Name.Local == "Types":
			case depth == 2 && t.Name.Local == "Default":
				ext, ok1 := attr(t, "Extension")
				ct, ok2 := attr(t, "ContentType")
				if !ok1 || !ok2 || ext == "" {
					return nil, bad(t, "Default needs Extension and ContentType")
				}
				ext = FoldName(ext)
				if old, dup := c.defaults[ext]; dup && old != mediaType(ct) {
					return nil, bad(t, "extension "+ext+" has two content types")
				}
				c.defaults[ext] = mediaType(ct)
			case depth == 2 && t.Name.Local == "Override":
				name, ok1 := attr(t, "PartName")
				ct, ok2 := attr(t, "ContentType")
				if !ok1 || !ok2 || !strings.HasPrefix(name, "/") {
					return nil, bad(t, "Override needs PartName and ContentType")
				}
				name = FoldName(name)
				if old, dup := c.overrides[name]; dup && old != mediaType(ct) {
					return nil, bad(t, "part "+name+" has two content types")
				}
				c.overrides[name] = mediaType(ct)
			default:
				return nil, bad(t, "unexpected element "+t.Name.Local)
			}
		}
	}
}

// Relationships czyta relacje źródła: pakietu (source "" albo "/") albo części. Źródło bez części relacji nie ma
// relacji: wynik jest pusty, bez błędu.
func (p *Package) Relationships(source string) ([]Relationship, error) {
	name := RelationshipsName(source)
	part, ok := p.Part(name)
	if !ok {
		return nil, nil
	}
	rc, err := p.zr.Open(part.entry)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	bad := func(t xmlreader.Token, msg string) error {
		return &Error{Code: CodeRelationshipsBad, Part: part.Name, Line: t.Line, Column: t.Column, Message: msg}
	}
	var rels []Relationship
	ids := map[string]bool{}
	r := xmlreader.New(rc, xmlreader.Options{})
	depth := 0
	for {
		t, err := r.Next()
		if err == io.EOF {
			return rels, nil
		}
		if err != nil {
			return nil, xmlError(part.Name, err)
		}
		switch t.Kind {
		case xmlreader.KindDoctype:
			return nil, &Error{Code: CodeDoctype, Part: part.Name, Line: t.Line, Column: t.Column, Message: "DOCTYPE is not allowed in a package"}
		case xmlreader.KindEndElement:
			depth--
		case xmlreader.KindStartElement:
			depth++
			if t.Name.Space != nsRelationships {
				return nil, bad(t, "element "+t.Name.Local+" is not in the relationships namespace")
			}
			switch {
			case depth == 1 && t.Name.Local == "Relationships":
			case depth == 2 && t.Name.Local == "Relationship":
				id, ok1 := attr(t, "Id")
				typ, ok2 := attr(t, "Type")
				target, ok3 := attr(t, "Target")
				if !ok1 || !ok2 || !ok3 {
					return nil, bad(t, "Relationship needs Id, Type and Target")
				}
				if ids[id] {
					return nil, bad(t, "relationship Id "+id+" is used twice")
				}
				ids[id] = true
				if len(rels) >= p.opts.MaxRelationships && p.opts.MaxRelationships > 0 {
					return nil, &Error{Code: CodeTooManyRels, Part: part.Name, Line: t.Line, Column: t.Column, Message: "more relationships than the limit"}
				}
				rel := Relationship{ID: id, Type: typ, Target: target}
				if rest, ok := strings.CutPrefix(typ, strictRelPrefix); ok {
					rel.Type, rel.Strict = transRelPrefix+rest, true
				}
				if mode, _ := attr(t, "TargetMode"); mode == "External" {
					rel.External = true
				} else {
					rel.TargetPart = ResolveTarget(source, target)
				}
				rels = append(rels, rel)
			default:
				return nil, bad(t, "unexpected element "+t.Name.Local)
			}
		}
	}
}
