package docx

import (
	"os"
	"strings"
	"testing"
)

// TestElementTables wiąże tabele czytnika z inwentarzem (K1): element z werdyktem "handled" jest w tabelach z tym
// samym wymaganiem, a element z tabel ma w inwentarzu werdykt "handled" albo, gdy występuje też w miejscach
// jeszcze nieczytanych, "pending" z uwagą "częściowo" i tym samym wymaganiem.
// REQ: EVD-002
func TestElementTables(t *testing.T) {
	tables := map[string]string{}
	for name, req := range handledElements {
		tables[name] = req
	}
	for name := range runPresentation {
		tables[name] = "PAR-020"
	}
	for name := range paraPresentation {
		if _, both := tables[name]; !both {
			tables[name] = "PAR-021"
		}
	}
	for name := range nestedPresentation {
		tables[name] = "PAR-021"
	}
	for _, m := range []map[string]bool{tablePresentation, tableNested} {
		for name := range m {
			if _, other := tables[name]; !other {
				tables[name] = "TBL-005"
			}
		}
	}
	for _, m := range []map[string]bool{controlPresentation, controlNested} {
		for name := range m {
			if _, other := tables[name]; !other {
				tables[name] = "OBJ-006"
			}
		}
	}
	for _, m := range []map[string]bool{sectionPresentation, sectionNested} {
		for name := range m {
			if _, other := tables[name]; !other {
				tables[name] = "OBJ-011"
			}
		}
	}
	for _, m := range []map[string]bool{formPresentation, formNested} {
		for name := range m {
			if _, other := tables[name]; !other {
				tables[name] = "OBJ-019"
			}
		}
	}
	for name := range rubyNested {
		if _, other := tables[name]; !other {
			tables[name] = "OBJ-020"
		}
	}
	losses := map[string]string{}
	for name := range propertyChanges {
		losses[name] = "loss " + LossPropertyChangeDropped
	}
	b, err := os.ReadFile("../requirements/inventory.tsv")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Split(line, "\t")
		local, ok := strings.CutPrefix(f[0], "w:")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		req, inTables := tables[local]
		seen[local] = true
		if want, isLoss := losses[local]; isLoss || strings.HasPrefix(f[3], "loss "+LossPropertyChangeDropped) {
			if f[3] != want {
				t.Errorf("%s: inwentarz mówi %q, tabele czytnika: %q", f[0], f[3], want)
			}
			continue
		}
		switch {
		case strings.HasPrefix(f[3], "handled "):
			if !inTables || f[3] != "handled "+req {
				t.Errorf("%s: inwentarz mówi %q, tabele czytnika: %q", f[0], f[3], req)
			}
		case inTables && !(f[3] == "pending" && strings.HasPrefix(f[4], "częściowo "+req+";")):
			t.Errorf("%s: jest w tabelach czytnika (%s), a inwentarz mówi %q %q", f[0], req, f[3], f[4])
		}
	}
	for name := range tables {
		if !seen[name] {
			t.Errorf("w:%s jest w tabelach czytnika, a nie ma go w inwentarzu", name)
		}
	}
}

// TestInventoryNames: zbiór nazw, po którym czytnik odróżnia element inwentarza (unsupported-element) od elementu
// spoza niego (unknown-element), jest równy elementom w: z inwentarza, a elementy zgłaszane mają kod z inwentarza
// (LOSS-003).
func TestInventoryNames(t *testing.T) {
	b, err := os.ReadFile("../requirements/inventory.tsv")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Split(line, "\t")
		local, ok := strings.CutPrefix(f[0], "w:")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		seen[local] = true
		if !inventory[local] {
			t.Errorf("%s: jest w inwentarzu, a czytnik zgłosiłby go jako unknown-element", f[0])
		}
		if code, ok := reportedElements[local]; ok && f[3] != "loss "+code {
			t.Errorf("%s: inwentarz mówi %q, reportedElements: %q", f[0], f[3], code)
		}
	}
	for name := range inventory {
		if !seen[name] {
			t.Errorf("w:%s jest w zbiorze inwentarza czytnika, a nie ma go w inwentarzu", name)
		}
	}
}
