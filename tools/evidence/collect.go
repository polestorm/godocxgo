package main

import (
	"bufio"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Requirement to jeden wiersz tabeli wymagań z requirements/*.md.
type Requirement struct {
	ID       string `json:"id"`
	File     string `json:"file"`
	Accepted bool   `json:"accepted"` // tabela pod wierszem „Status: przyjęte”
	Text     string `json:"text"`
}

var (
	requirementRow = regexp.MustCompile(`^\| ([A-Z]+-[0-9]+) \| (.*) \|$`)
	requirementID  = regexp.MustCompile(`\b[A-Z]+-[0-9]+\b`)
)

// parseRequirements czyta tabele wymagań; status tabeli podaje ostatni wiersz „Status:” nad nią
// (requirements/README.md).
func parseRequirements(root string) ([]Requirement, error) {
	files, err := filepath.Glob(filepath.Join(root, "requirements", "*.md"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	var reqs []Requirement
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		accepted := false
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if status, ok := strings.CutPrefix(line, "Status:"); ok {
				accepted = strings.TrimSpace(status) == "przyjęte"
				continue
			}
			if m := requirementRow.FindStringSubmatch(line); m != nil {
				reqs = append(reqs, Requirement{ID: m[1], File: "requirements/" + filepath.Base(f), Accepted: accepted, Text: m[2]})
			}
		}
	}
	return reqs, nil
}

// Ref to odwołanie testu do wymagania: wiersz „// REQ:” w komentarzu nad funkcją testu.
type Ref struct {
	ID      string `json:"id"`
	Package string `json:"package"` // ścieżka importu pakietu z testem
	Test    string `json:"test"`
	File    string `json:"file"`
}

// Key to nazwa testu w wynikach go test: pakiet i funkcja.
func (r Ref) Key() string { return r.Package + "." + r.Test }

var testFunc = regexp.MustCompile(`^func ((?:Test|Fuzz|Benchmark)[A-Za-z0-9_]*)\(`)

// collectRefs zbiera odwołania REQ ze wszystkich plików testów repozytorium, poza danymi pobranymi i katalogami
// roboczymi. Odwołanie dotyczy pierwszej funkcji testu pod komentarzem.
func collectRefs(root string) ([]Ref, error) {
	var refs []Ref
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "testdata/fetched" || rel == "out" || rel == "ref" || (strings.HasPrefix(d.Name(), ".") && rel != ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		pkg, err := importPath(root, filepath.Dir(p))
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var pending []string
		for _, line := range strings.Split(string(b), "\n") {
			switch {
			case strings.HasPrefix(line, "// REQ:"):
				pending = append(pending, requirementID.FindAllString(line, -1)...)
			case strings.HasPrefix(line, "//"):
			default:
				if m := testFunc.FindStringSubmatch(line); m != nil {
					for _, id := range pending {
						refs = append(refs, Ref{ID: id, Package: pkg, Test: m[1], File: rel})
					}
				}
				pending = nil
			}
		}
		return nil
	})
	sort.SliceStable(refs, func(i, j int) bool {
		if refs[i].ID != refs[j].ID {
			return refs[i].ID < refs[j].ID
		}
		return refs[i].Key() < refs[j].Key()
	})
	return refs, err
}

// importPath składa ścieżkę importu katalogu z wiersza module najbliższego go.mod.
func importPath(root, dir string) (string, error) {
	for d := dir; ; d = filepath.Dir(d) {
		b, err := os.ReadFile(filepath.Join(d, "go.mod"))
		if err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if mod, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
					rel, _ := filepath.Rel(d, dir)
					if rel == "." {
						return strings.TrimSpace(mod), nil
					}
					return strings.TrimSpace(mod) + "/" + filepath.ToSlash(rel), nil
				}
			}
		}
		if d == root || d == filepath.Dir(d) {
			return "", &os.PathError{Op: "importPath", Path: dir, Err: os.ErrNotExist}
		}
	}
}

// TestRun to wynik jednego przebiegu go test -json w jednym module.
type TestRun struct {
	Name     string   `json:"name"`
	Command  string   `json:"command"`
	Packages int      `json:"packages"`
	Passed   int      `json:"passed"`
	Failed   int      `json:"failed"`
	Skipped  int      `json:"skipped"`
	Failures []string `json:"failures,omitempty"`
	// BuildFailed: pakiet się nie zbudował albo przebieg skończył się błędem poza testem.
	BuildFailed bool `json:"build_failed,omitempty"`

	results map[string]string
	output  map[string][]string
}

// OK: przebieg ma testy, żaden nie zawiódł i każdy pakiet się zbudował.
func (r *TestRun) OK() bool { return r.Passed > 0 && r.Failed == 0 && !r.BuildFailed }

type testEvent struct {
	Action, Package, Test, Output string
}

// parseTestEvents czyta zdarzenia go test -json. Liczone są testy najwyższego poziomu; wynik testu zagnieżdżonego
// jest częścią wyniku testu, który go uruchomił.
func parseTestEvents(name, command string, r io.Reader) (*TestRun, error) {
	run := &TestRun{Name: name, Command: command, results: map[string]string{}, output: map[string][]string{}}
	packages := map[string]bool{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var ev testEvent
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			run.BuildFailed = true // wiersz spoza strumienia zdarzeń: błąd narzędzia go
			continue
		}
		if ev.Package != "" {
			packages[ev.Package] = true
		}
		if ev.Test == "" {
			if ev.Action == "fail" {
				run.BuildFailed = run.BuildFailed || run.Failed == 0
			}
			continue
		}
		key := ev.Package + "." + ev.Test
		top := !strings.Contains(ev.Test, "/")
		switch ev.Action {
		case "output":
			if top && len(run.output[key]) < 40 {
				if line := strings.TrimSpace(ev.Output); line != "" && !strings.HasPrefix(line, "=== ") && !strings.HasPrefix(line, "--- ") {
					run.output[key] = append(run.output[key], line)
				}
			}
		case "pass", "fail", "skip":
			if !top {
				continue
			}
			run.results[key] = ev.Action
			switch ev.Action {
			case "pass":
				run.Passed++
			case "fail":
				run.Failed++
				run.Failures = append(run.Failures, key)
			case "skip":
				run.Skipped++
			}
		}
	}
	run.Packages = len(packages)
	sort.Strings(run.Failures)
	return run, sc.Err()
}

// TraceTest to test wskazany przez wymaganie i jego wynik w ostatnim przebiegu.
type TraceTest struct {
	Test   string `json:"test"`
	File   string `json:"file"`
	Result string `json:"result"` // pass, fail, skip albo "not run"
}

// Trace to wiersz macierzy śledzenia: wymaganie, testy, wynik.
type Trace struct {
	Requirement
	Tests []TraceTest `json:"tests"`
	// Status: "covered" (co najmniej jeden test przeszedł, żaden nie zawiódł), "failed", "untested" (wymaganie
	// przyjęte bez testu, który przeszedł) albo "draft" (szkic: test nie jest wymagany).
	Status string `json:"status"`
}

// buildTraces łączy wymagania z testami i wynikami; zwraca też odwołania do wymagań, których nie ma.
func buildTraces(reqs []Requirement, refs []Ref, runs []*TestRun) ([]Trace, []Ref) {
	result := func(key string) string {
		for _, run := range runs {
			if r, ok := run.results[key]; ok {
				return r
			}
		}
		return "not run"
	}
	known := map[string]bool{}
	var traces []Trace
	for _, req := range reqs {
		known[req.ID] = true
		tr := Trace{Requirement: req}
		passed, failed := false, false
		for _, ref := range refs {
			if ref.ID != req.ID {
				continue
			}
			res := result(ref.Key())
			tr.Tests = append(tr.Tests, TraceTest{Test: ref.Key(), File: ref.File, Result: res})
			passed = passed || res == "pass"
			failed = failed || res == "fail"
		}
		switch {
		case failed:
			tr.Status = "failed"
		case passed:
			tr.Status = "covered"
		case !req.Accepted:
			tr.Status = "draft"
		default:
			tr.Status = "untested"
		}
		traces = append(traces, tr)
	}
	var unknown []Ref
	for _, ref := range refs {
		if !known[ref.ID] {
			unknown = append(unknown, ref)
		}
	}
	return traces, unknown
}

// FuzzRun to wiersz tabeli „Przebiegi” z docs/fuzzing.md.
type FuzzRun struct {
	Date     string `json:"date"`
	Commit   string `json:"commit"`
	Dirty    bool   `json:"dirty"` // przebieg z drzewa ze zmianami: nie liczy się do K5
	Host     string `json:"host"`
	Fuzzer   string `json:"fuzzer"`
	Duration string `json:"duration"`
	Procs    string `json:"procs"`
	CoreTime string `json:"core_time"` // godziny rdzenia: czas zegarowy × procesy × współczynnik stacji
	Result   string `json:"result"`
	Counted  bool   `json:"counted"` // liczy się do K5: wynik ok, czyste drzewo, kod biblioteki jak u kandydata
}

var fuzzCommit = regexp.MustCompile("`([0-9a-f]{7,40})`")

// parseFuzzJournal czyta tabelę „Przebiegi”: data, commit, host, fuzzer, czas zegarowy, procesy, godziny rdzenia,
// wykonania, wynik.
func parseFuzzJournal(text string) []FuzzRun {
	_, table, ok := strings.Cut(text, "\n## Przebiegi")
	if !ok {
		return nil
	}
	var runs []FuzzRun
	for _, line := range strings.Split(table, "\n") {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if len(cells) != 9 {
			continue
		}
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		m := fuzzCommit.FindStringSubmatch(cells[1])
		if m == nil {
			continue
		}
		runs = append(runs, FuzzRun{Date: cells[0], Commit: m[1], Dirty: strings.Contains(cells[1], "zmiany"), Host: cells[2],
			Fuzzer: strings.ReplaceAll(cells[3], "`", ""), Duration: cells[4], Procs: cells[5], CoreTime: cells[6], Result: cells[8]})
	}
	return runs
}

// countFuzz oznacza przebiegi, które liczą się do K5, i zwraca ich łączne godziny rdzenia (reguła rodziny
// z 2026-12-01: ta sama praca podzielona między rdzenie liczy się tak samo jak na jednym rdzeniu; docs/fuzzing.md).
func countFuzz(runs []FuzzRun, sameLibrary func(commit string) bool) time.Duration {
	var total time.Duration
	same := map[string]bool{}
	for i := range runs {
		r := &runs[i]
		d, err := time.ParseDuration(r.CoreTime)
		if err != nil || r.Result != "ok" || r.Dirty {
			continue
		}
		if _, ok := same[r.Commit]; !ok {
			same[r.Commit] = sameLibrary(r.Commit)
		}
		if same[r.Commit] {
			r.Counted = true
			total += d
		}
	}
	return total
}

// Comparison to wiersz „razem” z wyników porównania z pandoc (docs/results/compare-pandoc-fetched.tsv).
type Comparison struct {
	File        string  `json:"file"`
	Method      string  `json:"method"` // pierwszy wiersz pliku: wersja pandoc i polecenie
	TextSame    int     `json:"text_same"`
	TextAll     int     `json:"text_all"`
	TextShare   float64 `json:"text_share"`
	StructSame  int     `json:"structure_same"`
	StructAll   int     `json:"structure_all"`
	StructShare float64 `json:"structure_share"`
	Found       bool    `json:"found"`
}

var (
	compareText   = regexp.MustCompile(`ten sam tekst (\d+) z (\d+) \(`)
	compareStruct = regexp.MustCompile(`ta sama struktura (\d+) z (\d+) \(`)
)

// parseComparison czyta podsumowanie porównania z opcjami zgodnymi z pandoc.
func parseComparison(file, text string) Comparison {
	c := Comparison{File: file}
	for i, line := range strings.Split(text, "\n") {
		if i == 0 {
			c.Method = strings.TrimSpace(strings.TrimPrefix(line, "#"))
		}
		if !strings.HasPrefix(line, "# razem, opcje zgodne z pandoc") {
			continue
		}
		t, s := compareText.FindStringSubmatch(line), compareStruct.FindStringSubmatch(line)
		if t == nil || s == nil {
			continue
		}
		c.TextSame, c.TextAll = atoi(t[1]), atoi(t[2])
		c.StructSame, c.StructAll = atoi(s[1]), atoi(s[2])
		if c.TextAll > 0 && c.StructAll > 0 {
			c.TextShare = float64(c.TextSame) / float64(c.TextAll)
			c.StructShare = float64(c.StructSame) / float64(c.StructAll)
			c.Found = true
		}
	}
	return c
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

// Inventory to liczby werdyktów z requirements/inventory.tsv (K1).
type Inventory struct {
	Elements  int `json:"elements"`
	Handled   int `json:"handled"`
	Loss      int `json:"loss"`
	Undecided int `json:"undecided"`
}

func parseInventory(text string) Inventory {
	var inv Inventory
	for _, line := range strings.Split(text, "\n") {
		cells := strings.Split(line, "\t")
		if len(cells) < 4 || strings.HasPrefix(line, "#") {
			continue
		}
		inv.Elements++
		switch verdict, _, _ := strings.Cut(cells[3], " "); verdict {
		case "handled":
			inv.Handled++
		case "loss":
			inv.Loss++
		default:
			inv.Undecided++
		}
	}
	return inv
}

// ADR to decyzja z docs/adr: plik i tytuł.
type ADR struct {
	File  string `json:"file"`
	Title string `json:"title"`
}

func readADRs(root string) []ADR {
	files, _ := filepath.Glob(filepath.Join(root, "docs", "adr", "[0-9]*.md"))
	sort.Strings(files)
	var adrs []ADR
	for _, f := range files {
		b, _ := os.ReadFile(f)
		title, _, _ := strings.Cut(string(b), "\n")
		adrs = append(adrs, ADR{File: "docs/adr/" + filepath.Base(f), Title: strings.TrimSpace(strings.TrimLeft(title, "# "))})
	}
	return adrs
}

var openQuestion = regexp.MustCompile(`(?m)^(\d+)\. \*\*(.+?)\*\*`)

// openQuestions zwraca pytania bez decyzji z docs/adr/open-questions.md (rozstrzygnięte są przekreślone).
func openQuestions(text string) []string {
	var out []string
	for _, m := range openQuestion.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1]+". "+strings.TrimSuffix(m[2], "."))
	}
	return out
}
