package opc

import (
	"archive/zip" // tylko jako czarna skrzynka do porównania; biblioteka czyta przez zipreader (ADR 0003)
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/polestorm/gozipgo/zipreader"
)

var updateZipCorpus = flag.Bool("update-zip-corpus", false, "zapisz docs/results/zip-corpus.tsv od nowa")

const (
	zipCorpusRoot   = "../../testdata"
	zipCorpusResult = "../../docs/results/zip-corpus.tsv"
)

// relaxedZipOptions to opcje, z którymi warstwa OPC otwiera archiwum (docs/differences.md, „Archiwum ZIP”).
var relaxedZipOptions = zipreader.Options{AllowVersionHostByte: true, AllowUnusedZip64: true}

// zipCorpusRow to wynik jednego pliku: "ok" albo kod błędu z numerem wpisu i przesunięciem.
type zipCorpusRow struct {
	path, strict, relaxed, std string
}

func (r zipCorpusRow) String() string {
	return r.path + "\t" + r.strict + "\t" + r.relaxed + "\t" + r.std
}

// readWithZipreader otwiera archiwum i czyta każdy wpis do końca; rozmiar i CRC-32 sprawdza czytnik.
func readWithZipreader(data []byte, opts zipreader.Options) string {
	r, err := zipreader.New(bytes.NewReader(data), int64(len(data)), opts)
	if err != nil {
		return describeZipError(err)
	}
	for _, e := range r.Entries() {
		rc, err := r.Open(e)
		if err != nil {
			return describeZipError(err)
		}
		_, err = io.Copy(io.Discard, rc)
		rc.Close()
		if err != nil {
			return describeZipError(err)
		}
	}
	return "ok"
}

func describeZipError(err error) string {
	var ze *zipreader.Error
	if errors.As(err, &ze) {
		return fmt.Sprintf("%s entry=%d offset=%d", ze.Code, ze.Entry, ze.Offset)
	}
	return "other: " + err.Error()
}

// readWithArchiveZip mówi, co z tym samym plikiem robi archive/zip: "ok" (otwiera i czyta wszystkie wpisy),
// "opens" (otwiera, ale któregoś wpisu nie czyta) albo "fails".
func readWithArchiveZip(data []byte) string {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "fails"
	}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			return "opens"
		}
		_, err = io.Copy(io.Discard, io.LimitReader(rc, 1<<30))
		rc.Close()
		if err != nil {
			return "opens"
		}
	}
	return "ok"
}

func isWordFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".docx", ".docm", ".dotx", ".dotm":
		return true
	}
	return false
}

// TestZipCorpus mierzy kryterium K8 gozipgo: każdy dokument Worda z testdata/ (korpus własny i zestawy pobrane
// przez tools/fetch, jeśli są na dysku) otwiera przez zipreader ściśle i z opcjami warstwy OPC oraz, dla
// porównania, przez archive/zip. Pliki, których któryś przebieg nie przeczytał, muszą zgadzać się z
// docs/results/zip-corpus.tsv; dokumenty korpusu własnego muszą być czytane ściśle.
// REQ: PKG-001
func TestZipCorpus(t *testing.T) {
	var rows []zipCorpusRow
	sets := map[string]*[4]int{} // pliki, ściśle, z opcjami, archive/zip otwiera
	var total [4]int
	err := filepath.WalkDir(zipCorpusRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !isWordFile(p) {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(zipCorpusRoot, p)
		row := zipCorpusRow{
			path:    filepath.ToSlash(rel),
			strict:  readWithZipreader(data, zipreader.Options{}),
			relaxed: readWithZipreader(data, relaxedZipOptions),
			std:     readWithArchiveZip(data),
		}
		parts := strings.Split(row.path, "/")
		set := parts[0]
		if set == "fetched" && len(parts) > 1 {
			set = parts[1]
		}
		if sets[set] == nil {
			sets[set] = new([4]int)
		}
		for _, c := range []*[4]int{sets[set], &total} {
			c[0]++
			if row.strict == "ok" {
				c[1]++
			}
			if row.relaxed == "ok" {
				c[2]++
			}
			if row.std != "fails" {
				c[3]++
			}
		}
		if set == "corpus" && row.strict != "ok" {
			t.Errorf("%s: dokument korpusu własnego nie jest czytany ściśle: %s", row.path, row.strict)
		}
		if row.strict != "ok" || row.relaxed != "ok" || row.std != "ok" {
			rows = append(rows, row)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].path < rows[j].path })

	names := make([]string, 0, len(sets))
	for name := range sets {
		names = append(names, name)
	}
	sort.Strings(names)
	t.Logf("%-20s %6s %6s %6s %6s", "zestaw", "pliki", "ściśle", "opcje", "a/zip")
	for _, name := range names {
		c := sets[name]
		t.Logf("%-20s %6d %6d %6d %6d", name, c[0], c[1], c[2], c[3])
	}
	t.Logf("%-20s %6d %6d %6d %6d", "razem", total[0], total[1], total[2], total[3])

	fetched := len(sets) > 1
	if *updateZipCorpus {
		if !fetched {
			t.Fatal("brak testdata/fetched: najpierw go -C tools/fetch run . -root ../..")
		}
		var b strings.Builder
		b.WriteString("# plik\tzipreader ściśle\tzipreader z opcjami OPC\tarchive/zip\n")
		for _, row := range rows {
			b.WriteString(row.String() + "\n")
		}
		if err := os.WriteFile(zipCorpusResult, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if !fetched {
		t.Log("brak testdata/fetched: sprawdzony tylko korpus własny")
		return
	}

	golden, err := os.ReadFile(zipCorpusResult)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(golden)), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		want[strings.SplitN(line, "\t", 2)[0]] = line
	}
	for _, row := range rows {
		if w, ok := want[row.path]; !ok {
			t.Errorf("nowy plik z odstępstwem: %s", row)
		} else if w != row.String() {
			t.Errorf("inny wynik niż zapisany:\n  jest:  %s\n  zapis: %s", row, w)
		}
		delete(want, row.path)
	}
	for p := range want {
		if _, err := os.Stat(filepath.Join(zipCorpusRoot, filepath.FromSlash(p))); err == nil {
			t.Errorf("%s: zapisane odstępstwo, a plik jest teraz czytany wszędzie", p)
		}
	}
}
