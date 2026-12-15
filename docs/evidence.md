# Pakiet dowodów

Kryterium K9 (ADR 0001): odbiorca, który waliduje bibliotekę u siebie, dostaje jeden pakiet z odpowiedzią na trzy
pytania: co biblioteka ma robić (wymagania), czym to sprawdzamy (testy) i jaki był wynik ostatniego przebiegu.
Pakiet składa `tools/evidence` (osobny moduł bez zależności; wymaganie EVD-003).

## Jak powstaje

```sh
go -C tools/fetch run . -root ../..             # raz: zestawy publiczne do testdata/fetched (testdata/sources.json)
go -C tools/evidence run . -root ../..          # pakiet w out/evidence/<data>-<commit>/
go -C tools/evidence run . -root ../.. -tar     # także archiwum .tar.gz do przekazania
```

Narzędzie uruchamia `go test -count=1 -json ./...` w module biblioteki i w modułach `tools/check`, `tools/compare`,
`tools/fetch`, `tools/fuzz` i `tools/evidence`, czyta pliki repozytorium i zapisuje pakiet. Kończy się kodem 1, gdy
K4 albo K9 nie jest spełnione. Katalog `out/` nie należy do repozytorium: pakiet jest wynikiem przebiegu, a nie
dokumentem, który się poprawia ręcznie. Nazwa katalogu z końcówką `-dirty` oznacza przebieg na drzewie ze zmianami
względem commita; taki pakiet nie opisuje commita i nie nadaje się do przekazania.

Bez pobranych zestawów publicznych testy, które je czytają, mierzą tylko korpus własny; raport pokazuje liczbę
plików, na których biegł `TestWrittenCorpus` (K6).

## Co zawiera

| Plik | Treść |
|---|---|
| `report.md` | raport dla człowieka: tabela K1–K9, przebiegi testów, macierz śledzenia, fuzzing, zależności, decyzje i pytania otwarte |
| `evidence.json` | te same dane do przetwarzania |
| `go-test-*.json` | surowe zdarzenia `go test -json` każdego modułu (z czasami, więc różne w każdym przebiegu) |

## Skąd bierze się stan kryterium

Stan to „spełnione”, „niespełnione” albo „otwarte”. Kryterium jest spełnione tylko wtedy, gdy przeszedł każdy test,
który je mierzy; test, który nie biegł, liczy się jak test, który zawiódł.

| # | Co musi być prawdą | Źródło |
|---|---|---|
| K1 | `TestElementInventory` przechodzi i żaden element inwentarza nie jest bez werdyktu | `requirements/inventory.tsv` |
| K2 | `TestCorpus` (model i raport strat) i `TestWriteCorpus` (Markdown i straty zapisu) przechodzą | wzorce w `testdata/corpus` |
| K3 | zapisany wynik porównania z pandoc na zestawach publicznych: tekst ≥ 99%, struktura ≥ 95% | `docs/results/compare-pandoc-fetched.tsv`; pakiet nie uruchamia pandoc, pomiar powtarza `tools/compare` (`docs/testing.md`) |
| K4 | każde przyjęte wymaganie ma test, który przeszedł; żaden test żadnego modułu nie zawiódł; żadne odwołanie `REQ:` nie wskazuje wymagania, którego nie ma | `requirements/*.md`, wiersze `// REQ:` nad funkcjami testów |
| K5 | `TestHostileArchives`, `TestHostileDocuments` i fuzzery na wejściach regresji przechodzą; „otwarte”, dopóki dziennik ma mniej niż 24 h przebiegów liczonych | `docs/fuzzing.md` |
| K6 | `TestLibraryImports` (biblioteka nie importuje sieci ani systemu plików), `TestWrittenCorpus` i `TestRoundtrip` w `tools/check` przechodzą | `tools/check` |
| K7 | `TestLargeDocument` przechodzi (200 stron, 50 obrazów: < 1 s, < 100 MB) | `mdwriter/acceptance_test.go` |
| K8 | `TestDeterministic` i `TestWrittenCorpus` przechodzą; próbę u odbiorcy zastępuje w wersjach 0.x zestaw dokumentów właściciela, mierzony lokalnie poza pakietem ([ADR 0008](adr/0008-consumer-trial-before-1.0.md), `docs/testing.md`, „Dokumenty prywatne”) | `requirements/determinism.md` |
| K9 | pakiet powstał i K4 jest spełnione | ten dokument |

Godziny fuzzingu do K5: wiersz dziennika liczy się, gdy wynik to „ok”, przebieg był z czystego drzewa, a commit
przebiegu ma ten sam kod biblioteki co commit pakietu. „Ten sam kod biblioteki” znaczy, że `git diff` między nimi jest
pusty poza testami (`*_test.go`), danymi testowymi (`testdata`), dokumentami (`docs`, `requirements`, pliki `.md`),
narzędziami (`tools`) i pakietami pomocniczymi testów (`internal/project`, `internal/docxtest`).

## Czego pakiet nie zawiera

- danych odbiorców: zmienne środowiska `GODOCXGO_*` (w tym `GODOCXGO_PRIVATE_CORPUS`) nie przechodzą do przebiegów;
- wyniku narzędzi zewnętrznych uruchomionych w tym przebiegu: pandoc, Word i LibreOffice nie są uruchamiane;
- fuzzingu: kampanie biegną osobno (`docs/fuzzing.md`), pakiet czyta ich dziennik.
