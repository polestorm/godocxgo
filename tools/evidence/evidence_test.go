package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fixture zapisuje małe repozytorium: dwa wymagania przyjęte, jeden szkic, test z odwołaniami.
func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"go.mod": "module example.org/lib\n\ngo 1.26\n",
		"requirements/alpha.md": "# Wymagania\n\nStatus: przyjęte\n\n| Id | Wymaganie |\n|---|---|\n| TST-001 | Pierwsze. |\n| TST-002 | Drugie \\| z kreską. |\n\n" +
			"Status: szkic\n\n| Id | Wymaganie |\n|---|---|\n| TST-003 | Szkic. |\n",
		// Wiersze odwołań są sklejane, żeby ten plik sam nie zawierał odwołań do zmyślonych wymagań.
		"pkg/a_test.go": "package pkg\n\n// TestOne sprawdza.\n" + "// " + "REQ: TST-001 TST-002\nfunc TestOne(t *testing.T) {}\n\n" +
			"// " + "REQ: TST-009\nfunc FuzzTwo(f *testing.F) {}\n\nfunc TestThree(t *testing.T) {}\n",
		"testdata/fetched/x_test.go": "package x\n" + "// " + "REQ: TST-777\nfunc TestFetched(t *testing.T) {}\n",
	}
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const events = `{"Action":"run","Package":"example.org/lib/pkg","Test":"TestOne"}
{"Action":"output","Package":"example.org/lib/pkg","Test":"TestOne","Output":"    a_test.go:5: plik 10 KB, 3 obrazów, 5ms\n"}
{"Action":"pass","Package":"example.org/lib/pkg","Test":"TestOne"}
{"Action":"pass","Package":"example.org/lib/pkg","Test":"TestOne/sub"}
{"Action":"skip","Package":"example.org/lib/pkg","Test":"TestThree"}
{"Action":"pass","Package":"example.org/lib/pkg"}
`

// TestTraceability: wymagania z tabel ze statusem, odwołania z komentarzy nad funkcjami testów (bez danych
// pobranych), wynik testów najwyższego poziomu i macierz śledzenia: wymaganie pokryte, szkic bez testu,
// odwołanie do wymagania, którego nie ma.
// REQ: EVD-003
func TestTraceability(t *testing.T) {
	root := fixture(t)
	reqs, err := parseRequirements(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(reqs) != 3 || !reqs[0].Accepted || !reqs[1].Accepted || reqs[2].Accepted || reqs[1].Text != `Drugie \| z kreską.` {
		t.Fatalf("wymagania: %+v", reqs)
	}
	refs, err := collectRefs(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range refs {
		got = append(got, r.ID+" "+r.Key())
	}
	if want := "TST-001 example.org/lib/pkg.TestOne; TST-002 example.org/lib/pkg.TestOne; TST-009 example.org/lib/pkg.FuzzTwo"; strings.Join(got, "; ") != want {
		t.Errorf("odwołania %q", got)
	}
	run, err := parseTestEvents("lib", "go test", strings.NewReader(events))
	if err != nil {
		t.Fatal(err)
	}
	if run.Passed != 1 || run.Skipped != 1 || run.Failed != 0 || run.Packages != 1 || !run.OK() {
		t.Errorf("przebieg: %+v", run)
	}
	traces, unknown := buildTraces(reqs, refs, []*TestRun{run})
	if traces[0].Status != "covered" || traces[1].Status != "covered" || traces[2].Status != "draft" || len(unknown) != 1 || unknown[0].ID != "TST-009" {
		t.Errorf("macierz: %+v, nieznane %+v", traces, unknown)
	}
	in := Inputs{Runs: []*TestRun{run}, Traces: traces, Unknown: unknown}
	if l := in.line("example.org/lib/pkg.TestOne", "obrazów"); l != "plik 10 KB, 3 obrazów, 5ms" {
		t.Errorf("wiersz wyjścia %q", l)
	}

	failed, _ := parseTestEvents("lib", "go test", strings.NewReader(`{"Action":"fail","Package":"example.org/lib/pkg","Test":"TestOne"}`+"\n"))
	traces, _ = buildTraces(reqs, refs[:2], []*TestRun{failed})
	if traces[0].Status != "failed" || failed.OK() || len(failed.Failures) != 1 {
		t.Errorf("test, który zawiódł: %+v", traces[0])
	}
	broken, _ := parseTestEvents("lib", "go test", strings.NewReader("pkg/a.go:1: syntax error\n"+`{"Action":"fail","Package":"example.org/lib/pkg"}`+"\n"))
	if !broken.BuildFailed || broken.OK() {
		t.Errorf("pakiet, który się nie zbudował: %+v", broken)
	}
	traces, _ = buildTraces(reqs, nil, []*TestRun{run})
	if traces[0].Status != "untested" {
		t.Errorf("wymaganie przyjęte bez testu: %q", traces[0].Status)
	}
}

// TestCriteria: stan K1–K9 wynika z wyników testów i z plików repozytorium; kryterium bez przebiegu testu, który
// je mierzy, nie jest spełnione, a K5 zostaje otwarte do końca kampanii fuzzingu; K8 zależy tylko od testów
// (zestaw właściciela mierzony poza pakietem, ADR 0008).
// REQ: EVD-003
func TestCriteria(t *testing.T) {
	journal := "# Dziennik\n\n## Przebiegi\n\n| Data | Commit | Host i sprzęt | Fuzzer | Czas zegarowy | Procesy | Godziny rdzenia | Wykonania | Wynik |\n|---|---|---|---|---|---|---|---|---|\n" +
		"| 2026-01-01 10:00 | `aaaaaaa` (zmiany) | lokalnie | `FuzzRead` (./docx) | 5h0m0s | 1 | 5h0m0s | 10 | ok |\n" +
		"| 2026-01-02 10:00 | `bbbbbbb` | serwer | `FuzzRead` (./docx) | 10h15m0s | 2 | 20h30m0s | 10 | ok |\n" +
		"| 2026-01-03 10:00 | `ccccccc` | serwer | `FuzzRead` (./docx) | 9h0m0s | 1 | 9h0m0s | 10 | ok |\n" +
		"| 2026-01-04 10:00 | `bbbbbbb` | serwer | `FuzzWrite` (./mdwriter) | 4h0m0s | 1 | 4h0m0s | 10 | FAIL |\n" +
		"| 2026-01-05 10:00 | `bbbbbbb` | lokalnie | `FuzzWrite` (./mdwriter) | 1h0m0s | — | — | 10 | ok |\n"
	fuzz := parseFuzzJournal(journal)
	if len(fuzz) != 5 || !fuzz[0].Dirty || fuzz[1].Fuzzer != "FuzzRead (./docx)" {
		t.Fatalf("dziennik: %+v", fuzz)
	}
	total := countFuzz(fuzz, func(commit string) bool { return commit != "ccccccc" })
	if total != 20*time.Hour+30*time.Minute || fuzz[0].Counted || !fuzz[1].Counted || fuzz[2].Counted || fuzz[3].Counted || fuzz[4].Counted {
		t.Errorf("godziny %v: %+v", total, fuzz)
	}

	compare := parseComparison("x.tsv", "# pandoc 3.14; polecenie\n# dokument\tkolumny\n"+
		"# razem, opcje zgodne z pandoc: bloki tekstu godocxgo 10, pandoc 10, ten sam tekst 995 z 1000 (0.9950); ta sama struktura 940 z 1000 (0.9400); tabele 1\n"+
		"# razem, opcje domyślne: ten sam tekst 5 z 1000 (0.0050); ta sama struktura 5 z 1000 (0.0050)\n")
	if !compare.Found || compare.TextSame != 995 || compare.StructAll != 1000 || compare.Method != "pandoc 3.14; polecenie" {
		t.Fatalf("porównanie: %+v", compare)
	}
	inventory := parseInventory("# element\ttypy\tw elementach\twerdykt\tuwagi\nw:a\tT\tw:p\thandled PAR-001\t\nw:b\tT\tw:p\tloss unsupported-element\t\nw:c\tT\tw:p\t\t\n")
	if inventory != (Inventory{Elements: 3, Handled: 1, Loss: 1, Undecided: 1}) {
		t.Fatalf("inwentarz: %+v", inventory)
	}

	run := &TestRun{Passed: 1, results: map[string]string{}, output: map[string][]string{}}
	for _, key := range []string{pkgProject + ".TestElementInventory", pkgDocx + ".TestCorpus", pkgWriter + ".TestWriteCorpus", pkgDocx + ".TestHostileArchives",
		pkgWriter + ".TestHostileDocuments", pkgDocx + ".FuzzRead", pkgWriter + ".FuzzWrite", pkgProject + ".TestLibraryImports", pkgCheck + ".TestWrittenCorpus",
		pkgCheck + ".TestRoundtrip", pkgWriter + ".TestDeterministic"} {
		run.results[key] = "pass"
	}
	traces := []Trace{{Requirement: Requirement{ID: "TST-001", Accepted: true}, Status: "covered"}}
	status := func(in Inputs) string {
		var parts []string
		for _, c := range buildCriteria(in) {
			parts = append(parts, c.ID+" "+c.Status)
		}
		return strings.Join(parts, ", ")
	}
	in := Inputs{Runs: []*TestRun{run}, Traces: traces, Inventory: inventory, Comparison: compare, FuzzTime: total}
	// K1: element bez werdyktu; K3: struktura pod progiem; K5: 20,5 h z 24 h; K7: test wydajności nie biegł.
	if got, want := status(in), "K1 not_met, K2 met, K3 not_met, K4 met, K5 open, K6 met, K7 not_met, K8 met, K9 met"; got != want {
		t.Errorf("kryteria:\n%s, ma być\n%s", got, want)
	}
	run.results[pkgWriter+".TestLargeDocument"] = "pass"
	in.Inventory.Undecided, in.Inventory.Handled = 0, 2
	in.Comparison.StructShare = 0.96
	in.FuzzTime = 24 * time.Hour
	if got, want := status(in), "K1 met, K2 met, K3 met, K4 met, K5 met, K6 met, K7 met, K8 met, K9 met"; got != want {
		t.Errorf("kryteria:\n%s, ma być\n%s", got, want)
	}
	run.results[pkgWriter+".TestWriteCorpus"] = "fail"
	run.Failed = 1
	in.Unknown = []Ref{{ID: "TST-009"}}
	if got, want := status(in), "K1 met, K2 not_met, K3 met, K4 not_met, K5 met, K6 met, K7 met, K8 met, K9 not_met"; got != want {
		t.Errorf("kryteria:\n%s, ma być\n%s", got, want)
	}
}

// TestReport: raport podaje stan każdego kryterium, wiersz każdego wymagania z testami i wynikiem, przebiegi
// fuzzingu z oznaczeniem liczonych do K5 i pytania bez decyzji; znak kreski w treści nie rozbija tabeli.
// REQ: EVD-003
func TestReport(t *testing.T) {
	questions := openQuestions("1. ~~**Rozstrzygnięte.**~~ Tekst.\n\n2. **Otwarte pytanie.** Tekst.\n    dalszy ciąg\n20. **Drugie otwarte.** Tekst.\n")
	if len(questions) != 2 || questions[0] != "2. Otwarte pytanie" || questions[1] != "20. Drugie otwarte" {
		t.Fatalf("pytania: %q", questions)
	}
	e := &Evidence{Generated: "2026-01-01 10:00", Commit: "abc1234", Dirty: true, GoVersion: "go1.26", Platform: "linux/amd64",
		Criteria: []Criterion{{"K4", "wymagania", "met", "2 z 2", "requirements/*.md"}, {"K5", "odporność", "open", "1,0 h z 24 h", "docs/fuzzing.md"}},
		Runs:     []*TestRun{{Name: "biblioteka", Command: "go test", Packages: 1, Passed: 2, Failures: []string{"p.TestX"}}},
		Traces: []Trace{{Requirement: Requirement{ID: "TST-002", Accepted: true, Text: "Drugie | z kreską."}, Status: "covered",
			Tests: []TraceTest{{Test: module + "/docx.TestOne", Result: "pass"}}}},
		Fuzz:          []FuzzRun{{Date: "2026-01-02", Commit: "bbbbbbb", Host: "serwer", Fuzzer: "FuzzRead", Duration: "1h0m0s", Procs: "1", CoreTime: "1h0m0s", Result: "ok", Counted: true}},
		FuzzHours:     1,
		ADRs:          []ADR{{File: "docs/adr/0001-a.md", Title: "0001 Zakres"}},
		OpenQuestions: questions,
		Files:         []string{"evidence.json", "report.md"},
	}
	report := renderReport(e)
	for _, want := range []string{
		"commicie `abc1234` (drzewo ze zmianami względem commita: pakiet nie opisuje commita)",
		"| K4 | wymagania | spełnione | 2 z 2 | `requirements/*.md` |",
		"| K5 | odporność | otwarte | 1,0 h z 24 h | `docs/fuzzing.md` |",
		"| TST-002 | pokryte | `docx.TestOne` (pass) | Drugie \\| z kreską. |",
		"Test, który zawiódł: `p.TestX`.",
		"Do K5 liczy się 1,0 h",
		"| 2026-01-02 | `bbbbbbb` | serwer | FuzzRead | 1h0m0s | 1 | 1h0m0s | ok | tak |",
		"- `docs/adr/0001-a.md`: 0001 Zakres",
		"- 20. Drugie otwarte",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("w raporcie brak: %s", want)
		}
	}
}
