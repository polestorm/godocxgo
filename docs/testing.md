# Testy i porównania

## Warstwy

| Warstwa | Gdzie | Co sprawdza |
|---|---|---|
| inwentarz | `TestElementInventory` | każdy element ze schematów ECMA-376 dopuszczalny w treści ma obsługę albo kod straty (K1) |
| wymagania | `requirements/*.md`, `TestRequirementsCovered` | każde wymaganie ma test albo plik korpusu; każde `REQ:` wskazuje istniejące wymaganie |
| korpus | `testdata/corpus/*.docx` + `*.md` + `*.losses.json`, `TestCorpus` | wzorcowy Markdown i raport strat co do bajta; zmiana wzorca przez `go test -update` i przegląd różnicy |
| model | `testdata/corpus/*.model.json` | zrzut modelu dokumentu (tekst akapitów, tabele ze scaleniami, kontrolki treści) dla odbiorców modelu |
| różnicowe | `tools/compare` (osobny moduł) | ten sam korpus przez `godocxgo` i pandoc (`-t gfm`); raport różnic tekstu i struktury (K3) |
| zgodność wyjścia | `tools/check` (osobny moduł) | Markdown przez `gomdgo`: bez ostrzeżeń, bez surowego HTML, renderowanie idempotentne |
| bezpieczeństwo | `TestSafeByDefault`, `TestHostileArchives` | limity archiwum i XML, relacje zewnętrzne nie pobierane, makra i OLE zgłaszane |
| powtarzalność | `TestDeterministic` | wiele przebiegów, te same bajty |
| archiwum | `TestZipCorpus` (`internal/opc`) | każdy dokument Worda z `testdata/` przez `zipreader` ściśle i z opcjami warstwy OPC, obok `archive/zip`; odstępstwa zgodne z `results/zip-corpus.tsv` (K8 `gozipgo`) |
| odporność | `FuzzRead` | dowolne archiwum i części XML: bez paniki, czas i pamięć ograniczone |
| wydajność | `BenchmarkCorpus` | K7 |

## Pomiary

| Data | Commit | Inwentarz (obsłużone + straty / wszystkie) | Korpus | Zgodność z pandoc | Uwagi |
|---|---|---|---|---|---|
| — | — | — | — | — | jeszcze bez kodu |

## Archiwum: czy `gozipgo` czyta korpus (K8 `gozipgo`)

`go test ./internal/opc -run TestZipCorpus -v` (po `go -C tools/fetch run . -root ../..`; bez zestawów pobranych test
sprawdza tylko korpus własny). Każdy plik `.docx`, `.docm`, `.dotx`, `.dotm` z `testdata/` jest otwierany przez
`zipreader.New`, a każdy wpis czytany przez `Open` do końca (rozmiar i CRC-32 sprawdza czytnik). „Z opcjami” to
`AllowVersionHostByte` i `AllowUnusedZip64`. Kolumna `archive/zip`: ile plików otwiera `zip.NewReader` (czarna
skrzynka, tylko w teście). Odrzucane pliki z kodami: `differences.md`; surowy wynik: `results/zip-corpus.tsv`
(odtwarzany przez `-update-zip-corpus`). Mac, Apple Silicon, Go 1.26.6, przebieg ok. 3 s.

| Data | Commit `godocxgo` | `gozipgo` | Pliki | Ściśle | Z opcjami | `archive/zip` | Zmiany w `gozipgo` |
|---|---|---|---|---|---|---|---|
| 2026-11-27 | `26b2d8a` | v0.1.1-0.20261127114746-1469779effaf (`1469779`) | 3126 | 3094 | 3098 | 3100 | żadne |

Według zestawów (pliki / ściśle / z opcjami / `archive/zip`): `corpus` 23/23/23/23, `apache-poi` 138/120/120/122,
`apache-tika` 65/61/61/61, `ecma-376-1` 5/5/5/5, `fedramp` 3/3/3/3, `gov-pl` 4/4/4/4, `libreoffice`
1547/1539/1543/1543, `open-xml-powertools` 638/638/638/638, `open-xml-sdk` 505/503/503/503, `python-docx` 45/45/45/45,
`sejm` 153/153/153/153.
