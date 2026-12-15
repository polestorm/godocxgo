package main

import (
	"fmt"
	"strings"
	"time"
)

// Evidence to pakiet dowodów: wszystko, z czego powstaje raport, w postaci do przetwarzania (evidence.json).
type Evidence struct {
	Generated     string       `json:"generated"`
	Commit        string       `json:"commit"`
	Dirty         bool         `json:"dirty"` // drzewo robocze ma zmiany względem commita
	GoVersion     string       `json:"go_version"`
	Platform      string       `json:"platform"`
	Criteria      []Criterion  `json:"criteria"`
	Runs          []*TestRun   `json:"runs"`
	Traces        []Trace      `json:"traces"`
	UnknownRefs   []Ref        `json:"unknown_refs,omitempty"`
	Inventory     Inventory    `json:"inventory"`
	Comparison    Comparison   `json:"comparison"`
	Fuzz          []FuzzRun    `json:"fuzz"`
	FuzzHours     float64      `json:"fuzz_hours"`
	Dependencies  []Dependency `json:"dependencies"`
	ADRs          []ADR        `json:"adrs"`
	OpenQuestions []string     `json:"open_questions"`
	Files         []string     `json:"files"`
}

// Dependency to moduł, od którego zależy biblioteka, z wersją i sumą z go.sum.
type Dependency struct {
	Path    string `json:"path"`
	Version string `json:"version"`
	Sum     string `json:"sum"`
}

// Criterion to wiersz tabeli K1–K9 (ADR 0001). Status: "met", "not_met" albo "open" (część kryterium jest poza
// tym, co pakiet może zmierzyć, albo pomiar jeszcze trwa).
type Criterion struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

// Inputs to dane, z których powstaje tabela kryteriów.
type Inputs struct {
	Runs       []*TestRun
	Traces     []Trace
	Unknown    []Ref
	Inventory  Inventory
	Comparison Comparison
	FuzzTime   time.Duration
}

func (in Inputs) result(key string) string {
	for _, run := range in.Runs {
		if r, ok := run.results[key]; ok {
			return r
		}
	}
	return "not run"
}

// line zwraca pierwszy wiersz wyjścia testu, który zawiera needle, bez położenia w pliku testu.
func (in Inputs) line(key, needle string) string {
	for _, run := range in.Runs {
		for _, l := range run.output[key] {
			if strings.Contains(l, needle) {
				if _, rest, ok := strings.Cut(l, ".go:"); ok {
					if _, text, ok := strings.Cut(rest, ": "); ok {
						return text
					}
				}
				return l
			}
		}
	}
	return ""
}

const (
	module     = "github.com/polestorm/godocxgo"
	pkgDocx    = module + "/docx"
	pkgWriter  = module + "/mdwriter"
	pkgProject = module + "/internal/project"
	pkgCheck   = module + "/tools/check"
)

// buildCriteria wylicza stan K1–K9 z wyników przebiegu i z plików repozytorium. Kryterium jest spełnione tylko
// wtedy, gdy przeszedł każdy test, który je mierzy.
func buildCriteria(in Inputs) []Criterion {
	status := func(ok bool) string {
		if ok {
			return "met"
		}
		return "not_met"
	}
	all := func(keys ...string) (bool, string) {
		var parts []string
		ok := true
		for _, k := range keys {
			r := in.result(k)
			ok = ok && r == "pass"
			parts = append(parts, k[strings.LastIndex(k, "/")+1:]+": "+r)
		}
		return ok, strings.Join(parts, ", ")
	}
	var out []Criterion

	ok, tests := all(pkgProject + ".TestElementInventory")
	inv := in.Inventory
	out = append(out, Criterion{"K1", "inwentarz elementów", status(ok && inv.Undecided == 0 && inv.Elements > 0),
		fmt.Sprintf("%d elementów: %d obsłużonych, %d zgłaszanych jako strata, %d bez werdyktu; %s", inv.Elements, inv.Handled, inv.Loss, inv.Undecided, tests),
		"requirements/inventory.tsv"})

	ok, tests = all(pkgDocx+".TestCorpus", pkgWriter+".TestWriteCorpus")
	out = append(out, Criterion{"K2", "korpus: wzorcowy model, Markdown i raport strat", status(ok), tests, "testdata/corpus"})

	c := in.Comparison
	k3 := Criterion{ID: "K3", Name: "porównanie z pandoc: tekst ≥ 99%, struktura ≥ 95%", Status: "not_met", Value: "brak wyników porównania", Source: c.File}
	if c.Found {
		k3.Status = status(c.TextShare >= 0.99 && c.StructShare >= 0.95)
		k3.Value = fmt.Sprintf("tekst %d z %d (%.2f%%), struktura %d z %d (%.2f%%); wynik zapisany w repozytorium, pakiet nie uruchamia pandoc (%s)",
			c.TextSame, c.TextAll, 100*c.TextShare, c.StructSame, c.StructAll, 100*c.StructShare, c.Method)
	}
	out = append(out, k3)

	accepted, covered, failed, untested := 0, 0, 0, 0
	for _, tr := range in.Traces {
		if !tr.Accepted {
			continue
		}
		accepted++
		switch tr.Status {
		case "covered":
			covered++
		case "failed":
			failed++
		default:
			untested++
		}
	}
	runsOK := len(in.Runs) > 0
	for _, run := range in.Runs {
		runsOK = runsOK && run.OK()
	}
	k4 := accepted > 0 && covered == accepted && len(in.Unknown) == 0 && runsOK
	out = append(out, Criterion{"K4", "każde wymaganie ma test; testy przechodzą", status(k4),
		fmt.Sprintf("%d wymagań przyjętych: %d z testem, który przeszedł, %d z testem, który zawiódł, %d bez testu; odwołań do nieistniejących wymagań: %d",
			accepted, covered, failed, untested, len(in.Unknown)), "requirements/*.md"})

	ok, tests = all(pkgDocx+".TestHostileArchives", pkgWriter+".TestHostileDocuments", pkgDocx+".FuzzRead", pkgWriter+".FuzzWrite")
	k5 := Criterion{ID: "K5", Name: "odporność: fuzzing ≥ 24 h, złośliwe archiwa", Source: "docs/fuzzing.md",
		Value: fmt.Sprintf("fuzzing na kodzie biblioteki kandydata: %s rdzenia z 24 h; %s (fuzzery na wejściach regresji)", hours(in.FuzzTime), tests)}
	switch {
	case !ok:
		k5.Status = "not_met"
	case in.FuzzTime < 24*time.Hour:
		k5.Status = "open"
	default:
		k5.Status = "met"
	}
	out = append(out, k5)

	ok, tests = all(pkgProject+".TestLibraryImports", pkgCheck+".TestWrittenCorpus", pkgCheck+".TestRoundtrip")
	value := tests
	if l := in.line(pkgCheck+".TestWrittenCorpus", "plików"); l != "" {
		value += "; " + cut(l, ";")
	}
	out = append(out, Criterion{"K6", "wynik bezpieczny: bez surowego HTML, adresy z listy schematów, bez sieci", status(ok), value, "tools/check"})

	ok, tests = all(pkgWriter + ".TestLargeDocument")
	value = tests
	if l := in.line(pkgWriter+".TestLargeDocument", "obrazów"); l != "" {
		value += "; " + l
	}
	out = append(out, Criterion{"K7", "wydajność: 200 stron z 50 obrazami w < 1 s i < 100 MB", status(ok), value, "mdwriter/acceptance_test.go"})

	ok, tests = all(pkgWriter+".TestDeterministic", pkgCheck+".TestWrittenCorpus")
	// Próbę u odbiorcy zastępuje w wersjach 0.x pomiar zestawu dokumentów właściciela (ADR 0008); pakiet go nie
	// powtarza, bo nie czyta danych prywatnych, więc stan wynika z testów, a wartość odsyła do pomiaru.
	out = append(out, Criterion{"K8", "powtarzalność i idempotencja; zestaw właściciela bez zmian w kodzie (ADR 0008)", status(ok),
		tests + "; zestaw dokumentów właściciela mierzony lokalnie, poza pakietem (docs/testing.md, „Dokumenty prywatne”); próba u odbiorcy przed 1.0",
		"requirements/determinism.md"})

	out = append(out, Criterion{"K9", "pakiet dowodów", status(k4), "ten pakiet: wymagania, testy i wynik ostatniego przebiegu (stan jak K4)", "docs/evidence.md"})
	return out
}

func cut(s, sep string) string {
	head, _, _ := strings.Cut(s, sep)
	return head
}

func hours(d time.Duration) string {
	return strings.Replace(fmt.Sprintf("%.1f h", d.Hours()), ".", ",", 1)
}

var statusWords = map[string]string{"met": "spełnione", "not_met": "niespełnione", "open": "otwarte",
	"covered": "pokryte", "failed": "test zawiódł", "untested": "bez testu", "draft": "szkic"}

// cell przygotowuje tekst do komórki tabeli Markdown.
func cell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "|", `\|`), "\n", " ")
}

// renderReport składa raport dla człowieka. Wszystko, co w nim jest, pochodzi z Evidence.
func renderReport(e *Evidence) string {
	var b strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	state := "drzewo czyste"
	if e.Dirty {
		state = "drzewo ze zmianami względem commita: pakiet nie opisuje commita"
	}
	w("# Pakiet dowodów godocxgo\n\n")
	w("Wygenerowano %s na commicie `%s` (%s), %s, %s. Opis pakietu: `docs/evidence.md`.\n\n", e.Generated, e.Commit, state, e.GoVersion, e.Platform)

	w("## Kryteria gotowości (ADR 0001)\n\n| # | Kryterium | Stan | Wynik | Źródło |\n|---|---|---|---|---|\n")
	for _, c := range e.Criteria {
		w("| %s | %s | %s | %s | `%s` |\n", c.ID, cell(c.Name), statusWords[c.Status], cell(c.Value), c.Source)
	}

	w("\n## Przebiegi testów\n\n| Moduł | Polecenie | Pakiety | Przeszło | Zawiodło | Pominięte |\n|---|---|---|---|---|---|\n")
	for _, r := range e.Runs {
		w("| %s | `%s` | %d | %d | %d | %d |\n", r.Name, r.Command, r.Packages, r.Passed, r.Failed, r.Skipped)
	}
	for _, r := range e.Runs {
		for _, f := range r.Failures {
			w("\nTest, który zawiódł: `%s`.\n", f)
		}
		if r.BuildFailed {
			w("\nModuł %s: przebieg skończył się błędem poza testem (budowanie albo narzędzie).\n", r.Name)
		}
	}

	w("\n## Macierz śledzenia: wymaganie → testy → wynik\n\n| Wymaganie | Stan | Testy | Treść |\n|---|---|---|---|\n")
	for _, tr := range e.Traces {
		var tests []string
		for _, t := range tr.Tests {
			tests = append(tests, "`"+strings.TrimPrefix(t.Test, module+"/")+"` ("+t.Result+")")
		}
		text := tr.Text
		if r := []rune(text); len(r) > 160 {
			text = string(r[:160]) + "…"
		}
		w("| %s | %s | %s | %s |\n", tr.ID, statusWords[tr.Status], cell(strings.Join(tests, ", ")), cell(text))
	}
	for _, ref := range e.UnknownRefs {
		w("\nOdwołanie do wymagania, którego nie ma: %s w `%s` (%s).\n", ref.ID, ref.File, ref.Test)
	}

	w("\n## Fuzzing (K5)\n\nDo K5 liczy się %s rdzenia (wynik ok, czyste drzewo, kod biblioteki jak u kandydata).\n\n", hours(time.Duration(e.FuzzHours*float64(time.Hour))))
	w("| Data | Commit | Host | Fuzzer | Czas | Procesy | Godziny rdzenia | Wynik | Liczony |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, f := range e.Fuzz {
		commit, counted := "`"+f.Commit+"`", "nie"
		if f.Dirty {
			commit += " (zmiany)"
		}
		if f.Counted {
			counted = "tak"
		}
		w("| %s | %s | %s | %s | %s | %s | %s | %s | %s |\n", f.Date, commit, cell(f.Host), cell(f.Fuzzer), f.Duration, f.Procs, f.CoreTime, f.Result, counted)
	}

	w("\n## Zależności biblioteki\n\n| Moduł | Wersja | Suma |\n|---|---|---|\n")
	for _, d := range e.Dependencies {
		w("| `%s` | `%s` | `%s` |\n", d.Path, d.Version, d.Sum)
	}

	w("\n## Decyzje i pytania otwarte\n\n")
	for _, a := range e.ADRs {
		w("- `%s`: %s\n", a.File, a.Title)
	}
	w("\nPytania w `docs/adr/open-questions.md` (rozstrzygnięte są tam przekreślone):\n\n")
	for _, q := range e.OpenQuestions {
		w("- %s\n", q)
	}

	w("\n## Pliki pakietu\n\n")
	for _, f := range e.Files {
		w("- `%s`\n", f)
	}
	return b.String()
}
