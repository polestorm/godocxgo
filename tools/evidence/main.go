// Command evidence składa pakiet dowodów godocxgo (kryterium K9, ADR 0001, docs/evidence.md): wynik ostatniego
// przebiegu testów wszystkich modułów, macierz śledzenia wymaganie → testy → wynik, tabelę K1–K9 ze źródłami,
// dziennik fuzzingu z godzinami liczonymi do K5, zależności biblioteki, listę decyzji i pytań otwartych.
//
//	go -C tools/evidence run . -root ../..          # pakiet w out/evidence/<data>-<commit>/
//	go -C tools/evidence run . -root ../.. -tar     # także archiwum .tar.gz
//
// Narzędzie jest osobnym modułem bez zależności: uruchamia go test i git. Nie sięga do sieci, nie uruchamia
// fuzzingu ani pandoc i nie czyta korpusu prywatnego (EVD-003): zmienne środowiska GODOCXGO_* nie przechodzą do
// przebiegów.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// modules to moduły repozytorium, których testy wchodzą do pakietu: nazwa, katalog, plik surowego wyniku.
var modules = []struct{ name, dir, file string }{
	{"biblioteka", ".", "go-test-module.json"},
	{"tools/check", "tools/check", "go-test-check.json"},
	{"tools/compare", "tools/compare", "go-test-compare.json"},
	{"tools/fetch", "tools/fetch", "go-test-fetch.json"},
	{"tools/fuzz", "tools/fuzz", "go-test-fuzz.json"},
	{"tools/evidence", "tools/evidence", "go-test-evidence.json"},
}

func main() {
	root := flag.String("root", ".", "godocxgo repository root")
	outBase := flag.String("out", "", "directory for packages (default <root>/out/evidence)")
	makeTar := flag.Bool("tar", false, "also write <package>.tar.gz")
	flag.Parse()

	abs, err := filepath.Abs(*root)
	if err != nil {
		fail(err)
	}
	if *outBase == "" {
		*outBase = filepath.Join(abs, "out", "evidence")
	}
	now := time.Now()
	e, raw, err := build(abs, now)
	if err != nil {
		fail(err)
	}
	dir := filepath.Join(*outBase, now.Format("2006-01-02")+"-"+e.Commit)
	if e.Dirty {
		dir += "-dirty"
	}
	if err := write(dir, e, raw); err != nil {
		fail(err)
	}
	if *makeTar {
		if err := tarDir(dir, dir+".tar.gz"); err != nil {
			fail(err)
		}
	}
	fmt.Printf("evidence package: %s\n", dir)
	for _, c := range e.Criteria {
		fmt.Printf("  %-3s %-8s %s\n", c.ID, c.Status, c.Value)
	}
	for _, c := range e.Criteria {
		if (c.ID == "K4" || c.ID == "K9") && c.Status != "met" {
			os.Exit(1)
		}
	}
}

// build uruchamia przebiegi i składa pakiet. raw to surowe wyniki przebiegów (nazwa pliku → treść).
func build(root string, now time.Time) (*Evidence, map[string][]byte, error) {
	reqs, err := parseRequirements(root)
	if err != nil {
		return nil, nil, err
	}
	refs, err := collectRefs(root)
	if err != nil {
		return nil, nil, err
	}
	raw := map[string][]byte{}
	var runs []*TestRun
	for _, m := range modules {
		out := runCmd(filepath.Join(root, m.dir), testEnv(), "go", "test", "-count=1", "-json", "./...")
		raw[m.file] = out
		cmd := "go test -count=1 -json ./..."
		if m.dir != "." {
			cmd = "go -C " + m.dir + " test -count=1 -json ./..."
		}
		run, err := parseTestEvents(m.name, cmd, bytes.NewReader(out))
		if err != nil {
			return nil, nil, err
		}
		runs = append(runs, run)
	}
	traces, unknown := buildTraces(reqs, refs, runs)

	inventory, _ := os.ReadFile(filepath.Join(root, "requirements", "inventory.tsv"))
	const compareFile = "docs/results/compare-pandoc-fetched.tsv"
	compare, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(compareFile)))
	journal, _ := os.ReadFile(filepath.Join(root, "docs", "fuzzing.md"))
	questions, _ := os.ReadFile(filepath.Join(root, "docs", "adr", "open-questions.md"))

	fuzz := parseFuzzJournal(string(journal))
	fuzzTime := countFuzz(fuzz, func(commit string) bool { return sameLibrary(root, commit) })
	in := Inputs{Runs: runs, Traces: traces, Unknown: unknown, Inventory: parseInventory(string(inventory)),
		Comparison: parseComparison(compareFile, string(compare)), FuzzTime: fuzzTime}

	e := &Evidence{
		Generated:     now.Format("2006-01-02 15:04"),
		Commit:        strings.TrimSpace(string(runCmd(root, nil, "git", "rev-parse", "--short", "HEAD"))),
		Dirty:         strings.TrimSpace(string(runCmd(root, nil, "git", "status", "--porcelain"))) != "",
		GoVersion:     strings.TrimSpace(string(runCmd(root, nil, "go", "env", "GOVERSION"))),
		Platform:      runtime.GOOS + "/" + runtime.GOARCH,
		Criteria:      buildCriteria(in),
		Runs:          runs,
		Traces:        traces,
		UnknownRefs:   unknown,
		Inventory:     in.Inventory,
		Comparison:    in.Comparison,
		Fuzz:          fuzz,
		FuzzHours:     fuzzTime.Hours(),
		Dependencies:  readDeps(root),
		ADRs:          readADRs(root),
		OpenQuestions: openQuestions(string(questions)),
	}
	for name := range raw {
		e.Files = append(e.Files, name)
	}
	e.Files = append(e.Files, "evidence.json", "report.md")
	sort.Strings(e.Files)
	return e, raw, nil
}

// testEnv to środowisko przebiegów bez zmiennych projektu: żadna nie może wskazać korpusu prywatnego ani zmienić
// tego, co testy mierzą (EVD-003).
func testEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GODOCXGO_") {
			env = append(env, kv)
		}
	}
	return env
}

// libraryExcludes: ścieżki, które nie są kodem biblioteki. Przebieg fuzzingu liczy się do K5, gdy różnica między
// jego commitem a kandydatem poza tymi ścieżkami jest pusta (docs/fuzzing.md).
var libraryExcludes = []string{":!*_test.go", ":!*testdata/*", ":!docs", ":!requirements", ":!*.md", ":!tools", ":!internal/project", ":!internal/docxtest", ":!.github", ":!.claude"}

func sameLibrary(root, commit string) bool {
	cmd := exec.Command("git", append([]string{"diff", "--quiet", "HEAD", commit, "--", "."}, libraryExcludes...)...)
	cmd.Dir = root
	return cmd.Run() == nil
}

func runCmd(dir string, env []string, name string, args ...string) []byte {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	cmd.Run()
	return buf.Bytes()
}

func write(dir string, e *Evidence, raw map[string][]byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, b := range raw {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			return err
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(e); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "evidence.json"), buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "report.md"), []byte(renderReport(e)), 0o644)
}

func tarDir(dir, target string) error {
	f, err := os.Create(target)
	if err != nil {
		return err
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, ent := range entries {
		b, err := os.ReadFile(filepath.Join(dir, ent.Name()))
		if err != nil {
			return err
		}
		if err := tw.WriteHeader(&tar.Header{Name: filepath.Base(dir) + "/" + ent.Name(), Mode: 0o644, Size: int64(len(b)), Typeflag: tar.TypeReg}); err != nil {
			return err
		}
		if _, err := tw.Write(b); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "evidence:", err)
	os.Exit(1)
}

// readDeps czyta zależności modułu biblioteki: go list -m all (bez modułu głównego) i sumy h1 z go.sum.
func readDeps(root string) []Dependency {
	sums := map[string]string{}
	b, _ := os.ReadFile(filepath.Join(root, "go.sum"))
	for _, line := range strings.Split(string(b), "\n") {
		if f := strings.Fields(line); len(f) == 3 && !strings.HasSuffix(f[1], "/go.mod") {
			sums[f[0]+" "+f[1]] = f[2]
		}
	}
	var deps []Dependency
	out := runCmd(root, nil, "go", "list", "-m", "-f", "{{if not .Main}}{{.Path}} {{.Version}}{{end}}", "all")
	for _, line := range strings.Split(string(out), "\n") {
		if f := strings.Fields(line); len(f) == 2 {
			deps = append(deps, Dependency{Path: f[0], Version: f[1], Sum: sums[f[0]+" "+f[1]]})
		}
	}
	return deps
}
