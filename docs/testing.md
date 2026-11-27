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
| odporność | `FuzzRead` | dowolne archiwum i części XML: bez paniki, czas i pamięć ograniczone |
| wydajność | `BenchmarkCorpus` | K7 |

## Pomiary

| Data | Commit | Inwentarz (obsłużone + straty / wszystkie) | Korpus | Zgodność z pandoc | Uwagi |
|---|---|---|---|---|---|
| — | — | — | — | — | jeszcze bez kodu |
