package project

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/polestorm/goxmlgo/xmlreader"
)

var updateInventory = flag.Bool("update-inventory", false, "zbuduj requirements/inventory.tsv od nowa ze schematów ECMA-376")

const (
	inventoryPath = "requirements/inventory.tsv"
	schemaDir     = "testdata/fetched/ecma-376-4-xsd"
	xsdNamespace  = "http://www.w3.org/2001/XMLSchema"
)

// inventoryRoots to elementy główne części, których treść czytamy: dokument, przypisy, komentarze, nagłówki i stopki,
// oraz treść pola tekstowego, do której odwołują się schematy rysunków.
var inventoryRoots = []string{"document", "footnotes", "endnotes", "comments", "hdr", "ftr", "txbxContent"}

// xsdContent to zawartość jednego typu złożonego albo grupy ze schematu: elementy lokalne (nazwa i typ), odwołania
// do grup i typu bazowego oraz to, co prowadzi poza przestrzeń nazw WordprocessingML.
type xsdContent struct {
	elements [][2]string // nazwa, typ
	refs     []string    // grupy i typ bazowy
	foreign  []string    // element albo grupa z innej przestrzeni nazw ("m:oMath"), xsd:any ("any urn:…")
}

// readSchema czyta wml.xsd do mapy „typ albo grupa → zawartość” i mapy elementów głównych. Typ anonimowy elementu
// dostaje nazwę sztuczną. Atrybuty i typy proste nie są potrzebne: inwentarz dotyczy elementów.
func readSchema(path string) (types map[string]*xsdContent, roots map[string]string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	types, roots = map[string]*xsdContent{}, map[string]string{}
	r := xmlreader.New(f, xmlreader.Options{})
	var stack []*xsdContent // zawartość, do której trafiają elementy na danej głębokości; nil poza typem
	var pending *xsdContent // typ anonimowy elementu, który właśnie się otworzył
	anon := 0
	attr := func(t xmlreader.Token, name string) string {
		for _, a := range t.Attrs {
			if a.Name.Space == "" && a.Name.Local == name {
				return a.Value
			}
		}
		return ""
	}
	for {
		t, err := r.Next()
		if err == io.EOF {
			return types, roots, nil
		}
		if err != nil {
			return nil, nil, err
		}
		switch t.Kind {
		case xmlreader.KindEndElement:
			stack = stack[:len(stack)-1]
		case xmlreader.KindStartElement:
			var cur *xsdContent
			if len(stack) > 0 {
				cur = stack[len(stack)-1]
			}
			next := cur
			if t.Name.Space == xsdNamespace {
				name, ref := attr(t, "name"), attr(t, "ref")
				switch t.Name.Local {
				case "complexType", "group":
					switch {
					case name != "":
						next = &xsdContent{}
						types[name] = next
					case t.Name.Local == "complexType" && pending != nil:
						next = pending
					case ref != "" && strings.Contains(ref, ":") && cur != nil:
						cur.foreign = append(cur.foreign, ref)
					case ref != "" && cur != nil:
						cur.refs = append(cur.refs, ref)
					}
					pending = nil
				case "extension", "restriction":
					if base := attr(t, "base"); cur != nil && base != "" && !strings.Contains(base, ":") {
						cur.refs = append(cur.refs, base)
					}
				case "element":
					typ := attr(t, "type")
					switch {
					case cur == nil && name != "":
						roots[name] = typ
					case ref != "" && cur != nil:
						cur.foreign = append(cur.foreign, ref)
					case name != "" && cur != nil:
						if typ == "" {
							anon++
							typ = fmt.Sprintf("(anonymous %d)", anon)
							pending = &xsdContent{}
							types[typ] = pending
						}
						cur.elements = append(cur.elements, [2]string{name, typ})
					}
				case "any":
					if cur != nil {
						cur.foreign = append(cur.foreign, "any "+attr(t, "namespace"))
					}
				}
			}
			stack = append(stack, next)
		}
	}
}

// schemaElements zwraca elementy osiągalne z części czytanych przez bibliotekę: "w:nazwa" → typy ze schematu,
// a dla tego, co prowadzi poza WordprocessingML, nazwę z przedrostkiem schematu ("m:oMath", "any urn:…").
// Druga mapa podaje dla każdego elementu nazwy elementów, w których może wystąpić.
func schemaElements(t *testing.T) (map[string][]string, map[string][]string) {
	types, roots, err := readSchema(filepath.Join(schemaDir, "wml.xsd"))
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]map[string]bool{}
	parents := map[string]map[string]bool{}
	add := func(name, typ, parent string) {
		if found[name] == nil {
			found[name], parents[name] = map[string]bool{}, map[string]bool{}
		}
		found[name][typ] = true
		if parent != "" {
			parents[name][parent] = true
		}
	}
	// Typ odwiedzamy raz dla każdego elementu, który go ma (ten sam typ pod różnymi nazwami daje różnych rodziców);
	// grupy i typy bazowe przekazują rodzica dalej.
	seen := map[[2]string]bool{}
	var walk func(typ, parent string)
	walk = func(typ, parent string) {
		c := types[typ]
		if c == nil || seen[[2]string{typ, parent}] {
			return
		}
		seen[[2]string{typ, parent}] = true
		for _, e := range c.elements {
			add("w:"+e[0], e[1], parent)
			walk(e[1], "w:"+e[0])
		}
		for _, ref := range c.refs {
			walk(ref, parent)
		}
		for _, f := range c.foreign {
			add(f, "", parent)
		}
	}
	for _, root := range inventoryRoots {
		typ, ok := roots[root]
		if !ok {
			t.Fatalf("schemat nie ma elementu głównego %q", root)
		}
		add("w:"+root, typ, "")
		walk(typ, "w:"+root)
	}
	out := map[string][]string{}
	for name, set := range found {
		for typ := range set {
			if typ != "" {
				out[name] = append(out[name], typ)
			}
		}
		sort.Strings(out[name])
		if out[name] == nil {
			out[name] = []string{}
		}
	}
	parentList := map[string][]string{}
	for name, set := range parents {
		for parent := range set {
			parentList[name] = append(parentList[name], parent)
		}
		sort.Strings(parentList[name])
	}
	return out, parentList
}

// lossCodes czyta kody z tabel docs/losses.md: pierwsza kolumna w odwróconych apostrofach.
func lossCodes(t *testing.T) map[string]bool {
	b, err := os.ReadFile("docs/losses.md")
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]bool{}
	row := regexp.MustCompile("(?m)^\\| `([a-z0-9-]+)` \\|")
	for _, m := range row.FindAllStringSubmatch(string(b), -1) {
		if codes[m[1]] {
			t.Errorf("docs/losses.md: kod %s zdefiniowany dwa razy", m[1])
		}
		codes[m[1]] = true
	}
	return codes
}

// TestElementInventory mierzy kryterium K1: każdy element, który według schematów ECMA-376 (część 4,
// Transitional) może wystąpić w dokumencie, przypisach, komentarzach, nagłówkach i stopkach, ma wiersz
// w requirements/inventory.tsv z werdyktem: "handled" z wymaganiem, "loss" z kodem z docs/losses.md albo
// "pending" (jeszcze bez werdyktu; do zera przed 1.0). Gdy schematy są pobrane (tools/fetch), lista elementów
// musi zgadzać się ze schematem.
// REQ: EVD-002
func TestElementInventory(t *testing.T) {
	type row struct{ types, parents, verdict, note string }
	rows := map[string]row{}
	var order []string
	if b, err := os.ReadFile(inventoryPath); err == nil {
		for i, line := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
			if strings.HasPrefix(line, "#") {
				continue
			}
			f := strings.Split(line, "\t")
			if len(f) != 5 {
				t.Fatalf("%s:%d: %d kolumn zamiast 5", inventoryPath, i+1, len(f))
			}
			if _, dup := rows[f[0]]; dup {
				t.Errorf("%s:%d: element %s dwa razy", inventoryPath, i+1, f[0])
			}
			rows[f[0]] = row{f[1], f[2], f[3], f[4]}
			order = append(order, f[0])
		}
	} else if !*updateInventory {
		t.Fatal(err)
	}

	if _, err := os.Stat(schemaDir); err == nil {
		schema, parents := schemaElements(t)
		if *updateInventory {
			names := make([]string, 0, len(schema))
			for name := range schema {
				names = append(names, name)
			}
			sort.Strings(names)
			var b strings.Builder
			b.WriteString("# element\ttypy w schemacie\tw elementach\twerdykt\tuwagi\n")
			for _, name := range names {
				old, ok := rows[name]
				if !ok {
					old.verdict = "pending"
				}
				fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\n", name, strings.Join(schema[name], " "), strings.Join(parents[name], " "), old.verdict, old.note)
			}
			if err := os.WriteFile(inventoryPath, []byte(b.String()), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("zapisano %d elementów", len(names))
			return
		}
		for name := range schema {
			if _, ok := rows[name]; !ok {
				t.Errorf("element %s jest w schemacie, a nie ma go w inwentarzu (go test ./internal/project -run TestElementInventory -update-inventory)", name)
			}
		}
		for name := range rows {
			if _, ok := schema[name]; !ok {
				t.Errorf("element %s jest w inwentarzu, a nie ma go w schemacie", name)
			}
		}
	} else if *updateInventory {
		t.Fatal("brak schematów: go -C tools/fetch run . -root ../.. -set ecma-376-4-xsd")
	} else {
		t.Log("brak pobranych schematów: lista elementów nie jest porównana ze schematem")
	}

	if !sort.StringsAreSorted(order) {
		t.Errorf("%s nie jest posortowany", inventoryPath)
	}
	codes := lossCodes(t)
	counts := map[string]int{}
	for _, name := range order {
		kind, arg, _ := strings.Cut(rows[name].verdict, " ")
		counts[kind]++
		switch kind {
		case "pending":
			if arg != "" {
				t.Errorf("%s: pending nie ma argumentu", name)
			}
		case "handled":
			if !anyID.MatchString(arg) {
				t.Errorf("%s: handled bez wymagania", name)
			}
		case "loss":
			if !codes[arg] {
				t.Errorf("%s: kod straty %q nie jest w docs/losses.md", name, arg)
			}
		default:
			t.Errorf("%s: nieznany werdykt %q", name, rows[name].verdict)
		}
	}
	t.Logf("K1: %d elementów; obsłużone %d, strata %d, bez werdyktu %d", len(order), counts["handled"], counts["loss"], counts["pending"])
}
