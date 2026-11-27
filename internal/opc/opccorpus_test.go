package opc

import (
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

var updateOPCCorpus = flag.Bool("update-opc-corpus", false, "zapisz docs/results/opc-corpus.tsv od nowa")

const opcCorpusResult = "../../docs/results/opc-corpus.tsv"

const relOfficeDocument = transRelPrefix + "officeDocument"

// openWholePackage otwiera pakiet, czyta relacje pakietu i każdej części oraz treść każdej części do końca.
// Zwraca "ok" albo opis błędu, uwagi pakietu i nazwę części głównej.
func openWholePackage(data []byte) (result string, notices []Notice, main string) {
	describe := func(err error) string {
		var oe *Error
		var ze *zipreader.Error
		switch {
		case errors.As(err, &oe):
			return fmt.Sprintf("%s %s:%d:%d", oe.Code, oe.Part, oe.Line, oe.Column)
		case errors.As(err, &ze):
			return fmt.Sprintf("%s entry=%d offset=%d", ze.Code, ze.Entry, ze.Offset)
		}
		return "other: " + err.Error()
	}
	p, err := Open(bytes.NewReader(data), int64(len(data)), Options{})
	if err != nil {
		return describe(err), nil, ""
	}
	rels, err := p.Relationships("")
	if err != nil {
		return describe(err), p.Notices(), ""
	}
	for _, r := range rels {
		if r.Type == relOfficeDocument && main == "" {
			main = r.TargetPart
		}
	}
	for _, part := range p.Parts() {
		if _, err := p.Relationships(part.Name); err != nil {
			return describe(err), p.Notices(), main
		}
		rc, err := p.OpenPart(part.Name)
		if err != nil {
			return describe(err), p.Notices(), main
		}
		_, err = io.Copy(io.Discard, rc)
		rc.Close()
		if err != nil {
			return describe(err), p.Notices(), main
		}
	}
	if _, ok := p.Part(main); !ok {
		return "no-main-part " + main, p.Notices(), main
	}
	return "ok", p.Notices(), main
}

// TestOPCCorpus otwiera przez pakiet opc każdy dokument Worda z testdata/, który zipreader czyta z opcjami warstwy
// OPC: typy zawartości, relacje pakietu i każdej części, treść każdej części, część główna. Dokumenty korpusu
// własnego muszą dać "ok"; pozostałe odstępstwa i uwagi muszą zgadzać się z docs/results/opc-corpus.tsv.
// REQ: PKG-003 PKG-008
func TestOPCCorpus(t *testing.T) {
	var rows []string
	files, ok := 0, 0
	noticeCount := map[string]int{}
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
		if readWithZipreader(data, relaxedZipOptions) != "ok" {
			return nil // odstępstwa archiwum: TestZipCorpus
		}
		files++
		rel, _ := filepath.Rel(zipCorpusRoot, p)
		rel = filepath.ToSlash(rel)
		result, notices, _ := openWholePackage(data)
		var ns []string
		for _, n := range notices {
			noticeCount[n.Code]++
			ns = append(ns, n.Code+" "+n.Part+" "+n.Detail)
		}
		if result == "ok" {
			ok++
		} else if strings.HasPrefix(rel, "corpus/") {
			t.Errorf("%s: dokument korpusu własnego: %s", rel, result)
		}
		if result != "ok" || len(ns) > 0 {
			rows = append(rows, rel+"\t"+result+"\t"+strings.TrimSpace(strings.Join(ns, "; ")))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(rows)
	t.Logf("pliki czytane jako archiwum: %d; pakiet otwarty w całości: %d; uwagi: %v", files, ok, noticeCount)

	fetched := false
	if _, err := os.Stat(filepath.Join(zipCorpusRoot, "fetched")); err == nil {
		fetched = true
	}
	if *updateOPCCorpus {
		if !fetched {
			t.Fatal("brak testdata/fetched: najpierw go -C tools/fetch run . -root ../..")
		}
		body := "# plik\twynik\tuwagi\n" + strings.Join(rows, "\n") + "\n"
		if err := os.WriteFile(opcCorpusResult, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if !fetched {
		t.Log("brak testdata/fetched: sprawdzony tylko korpus własny")
		return
	}
	golden, err := os.ReadFile(opcCorpusResult)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(golden)), "\n") {
		if !strings.HasPrefix(line, "#") {
			want[strings.SplitN(line, "\t", 2)[0]] = line
		}
	}
	for _, row := range rows {
		name := strings.SplitN(row, "\t", 2)[0]
		if w, ok := want[name]; !ok {
			t.Errorf("nowy plik z odstępstwem: %s", row)
		} else if w != row {
			t.Errorf("inny wynik niż zapisany:\n  jest:  %s\n  zapis: %s", row, w)
		}
		delete(want, name)
	}
	for name := range want {
		if _, err := os.Stat(filepath.Join(zipCorpusRoot, filepath.FromSlash(name))); err == nil {
			t.Errorf("%s: zapisane odstępstwo, a pakiet jest teraz czytany bez uwag", name)
		}
	}
}
