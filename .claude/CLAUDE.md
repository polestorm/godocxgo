# godocxgo — instrukcje dla Claude Code

Projekt: DOCX w czystym Go. MVP to czytnik (WordprocessingML, ECMA-376) do modelu dokumentu i zapis tego modelu jako
Markdown w postaci kanonicznej; zapis DOCX przyjdzie po 1.0 (ADR 0004). Cele: zero cgo, zależności tylko od modułów
rodziny (`goxmlgo` dla XML, `gozipgo` dla ZIP; ADR 0002 i 0003), żadnej cichej straty (każdy element przeniesiony albo
zgłoszony ze stałym kodem i miejscem), powtarzalny wynik co do bajta, bezpieczny wobec złośliwych archiwów, mały kod,
który da się przeczytać i zwalidować. Projekt jest agnostyczny wobec odbiorców.

Zacznij od `README.md`, potem `docs/roadmap.md`, `docs/adr/0001-scope-and-acceptance.md`,
`docs/adr/0002-xml-reader.md`, `docs/adr/0003-zip-reader.md`, `docs/adr/0004-read-first-write-later.md`, `docs/adr/0005-image-resources.md`, `docs/adr/0006-why-markdown.md`, `docs/adr/0007-minimum-go-version.md`, `docs/adr/0008-consumer-trial-before-1.0.md`, `docs/provenance.md` i `docs/adr/open-questions.md`.

## Po co i w jakim układzie (stan 2026-11-26)

- Odbiorcy mają dokumentację w Wordzie i przenoszą ją do systemu, w którym treść jest w Markdown. Dwa typowe użycia:
  1. **procedury i instrukcje** → Markdown (potem `gomdgo` → HTML → `gopdfgo` → PDF). Wierność wyglądu nie jest celem:
     przeniesienie to nowe wydanie dokumentu, uproszczenie jest dozwolone, ale odbiorca musi dostać **raport strat**,
     żeby autor wiedział, co sprawdzić;
  2. **formularze** → szkic definicji formularza po stronie odbiorcy. Odbiorca szuka w tekście znaczników
     (np. `[[Etykieta | date | wymagane]]`) i w tabelach wierszy powtarzanych, więc potrzebuje **modelu**, a nie
     Markdown: tekstu akapitu niezależnego od podziału na przebiegi (Word dzieli tekst w dowolnych miejscach przez
     `w:proofErr`, `w:rsid*`, zmianę formatowania), tabel ze scaleniami i kontrolek treści (`w:sdt`).
- Rodzina: `../gomdgo`, `../goxmlgo`, `../gozipgo`, `../goxsdgo`, `../gomermaidgo`, `../gopdfgo` powstają tak samo (od zera ze specyfikacji, czarna
  skrzynka jako odniesienie, korpus, wymagania, datowane pomiary). Wzoruj układ testów i dokumentów na `../goxsdgo`
  (`docs/testing.md`, `requirements/`, `tools/compare` jako osobny moduł, `TestRequirementsCovered`, pakiet dowodów
  `tools/evidence`). Kodu innych konwerterów DOCX nie czytaj (`docs/provenance.md`).
- Wynik Markdown musi przejść przez `gomdgo` bez ostrzeżeń i bez surowego HTML; sprawdza to osobny moduł `tools/check`
  (zależność od `gomdgo` tylko tam, nie w bibliotece).

## Kryteria gotowości (skrót ADR 0001)

| # | Kryterium | Gdzie mierzone | ROADIE |
|---|---|---|---|
| K1 | inwentarz elementów: każdy element WordprocessingML, który może wystąpić w treści (`w:body`, przypisy, komentarze), jest obsłużony albo zgłaszany jako strata; nieznany element = strata, nigdy cisza | `TestElementInventory` | I |
| K2 | korpus: wszystkie dokumenty z `testdata/corpus/` (Word 365, Word 2016, LibreOffice, Google Docs, WPS) dają wzorcowy Markdown i wzorcowy raport strat | `TestCorpus` | R |
| K3 | porównanie z pandoc (`docx` → `gfm`, czarna skrzynka): tekst akapitów po normalizacji identyczny dla ≥ 99%; struktura (poziomy nagłówków, zagnieżdżenie list, kształt tabel) identyczna dla ≥ 95%; każda różnica w `docs/differences.md` | `tools/compare` (osobny moduł) | R |
| K4 | każde wymaganie z `requirements/` ma test; testy przechodzą | `TestRequirementsCovered` | R |
| K5 | fuzzing ≥ 24 h łącznie bez paniki (archiwum i XML); bomby ZIP i głębokie zagnieżdżenia odrzucone w ograniczonym czasie i pamięci | `FuzzRead`, `FuzzWrite`, `TestHostileArchives`, `TestHostileDocuments` | I |
| K6 | wynik bezpieczny: bez surowego HTML, adresy tylko z listy schematów, relacje zewnętrzne nigdy nie pobierane (zgłaszane); Markdown przechodzi `gomdgo` bez ostrzeżeń | `TestLibraryImports`, `tools/check` (`TestWrittenCorpus`) | I |
| K7 | dokument 200 stron z 50 obrazami w < 1 s i < 100 MB pamięci | `TestLargeDocument`, `BenchmarkCorpus` | E |
| K8 | powtarzalność i idempotencja: ten sam plik → te same bajty; Markdown → `gomdgo` → HTML stabilny; pierwszy odbiorca przenosi swój zestaw próbny bez poprawek w kodzie | `TestDeterministic`, u odbiorcy | D |
| K9 | pakiet dowodów: wymagania → testy → wynik ostatniego przebiegu | `tools/evidence` (`docs/evidence.md`) | R |

Po każdym etapie dopisz wiersz do tabeli pomiarów w `docs/testing.md` (data, commit, liczby K1–K3) i zaktualizuj
kolumnę „Stan” w `docs/roadmap.md`.

## Jak pracujemy

- etapy w kolejności z `docs/roadmap.md`; etap 0 jest zrobiony (2026-11-27): inwentarz `requirements/inventory.tsv`
  (322 elementy, werdykt dopisuje etap, który element obsługuje), katalog `docs/losses.md`, testy całego repozytorium
  w `internal/project`, dokumenty minimalne z `internal/docxtest`, fuzzing przez `tools/fuzz` (`docs/fuzzing.md`),
  `tools/compare` (pandoc) i `tools/check` (`gomdgo`). Etap 1 też jest zrobiony (2026-11-27): `internal/opc`
  i `docx.Read` z faktami o pakiecie, właściwościami i stratami pakietu; kody błędów w `docs/errors.md`;
  etap 2 (akapity, przebiegi, style, pola, odnośniki;
  wymagania `PAR`, wzorce `testdata/corpus/*/*.model.txt` zmieniane przez `go test ./docx -run TestCorpus -update`,
  tabele elementów `docx/elements.go` zgodne z inwentarzem) także; etap 3 (numeracja i listy: `docx/numbering.go`,
  wymagania `LST`, etykiety porównane z Wordem na dokumentach próbnych `docx/testdata/probes/numbering`, które
  zapisuje `go test ./docx -run TestNumberingAgainstWord -update-probes`, a etykiety Worda `tools/corpus/labels-mac.sh`)
  również; etap 4 w części czytania (tabele: `docx/table.go`, wymagania `TBL`; etykiety numeracji korpusu porównane
  z Wordem przez `TestCorpusLabelsAgainstWord`) też; zapis tabel w Markdown należy do etapu 6;
  etap 5 idzie w częściach 5a–5f (`docs/roadmap.md`, wymagania `OBJ`): 5a (zmiany śledzone, obie wersje w modelu,
  `Paragraph.Text` po przyjęciu zmian) i 5b (kontrolki treści `w:sdt` na poziomie bloku, wiersza, komórki i tekstu:
  `docx/control.go`) i 5c (przypisy i komentarze z osobnych części: `docx/notes.go`, wspólny stan części w `content`)
  i 5d (sekcje, nagłówki i stopki jako bloki: `docx/section.go`) i 5e (obrazy z zasobami czytanymi na żądanie,
  pola tekstowe, VML, wzory: `docx/drawing.go`, ADR 0005) i 5f (inwentarz K1 bez elementów bez werdyktu, pola formularzy
  starszego typu i zapis wymowy: `docx/form.go`, lista znanych typów części: `docx/parts.go`) zrobione, więc etap 5
  jest zamknięty; etap 6 (`mdwriter`, wymagania `MD`) idzie w częściach 6a–6h: 6a zrobione (akapity, nagłówki,
  wyróżnienia, escapowanie, odnośniki, pola; zgodność z niezależnym czytnikiem mierzy `tools/check`:
  `TestRoundtrip`, `TestListRoundtrip`, `TestTableRoundtrip`, `TestObjectRoundtrip` i `TestWrittenCorpus`) i 6b
  (listy: `mdwriter/list.go`, zagnieżdżenie z poziomu, a przy równych poziomach z wcięcia etykiety
  `Numbering.Indent`; etykieta bez odpowiednika w Markdown zostaje tekstem: decyzja właściciela z 2026-11-29,
  pytanie 13: wierność treści przed zwięzłym zapisem, uproszczenie tylko jako opcja ze zgłoszeniem; pytanie 14
  czeka na porównanie z pandoc) i 6c (tabele GFM: `mdwriter/table.go`, pierwszy wiersz jako nagłówek, uproszczenia
  zgłaszane raz na tabelę, opcja `OmitComplexTables`; pytania 15 i 16 czekają na decyzję)
  i 6d (obrazy z adresem z nazwy części albo z `Options.ImageURL`, przypisy `[^n]`, zmiany śledzone po przyjęciu,
  komentarze, kontrolki, pola tekstowe, wzory jako znaki: `mdwriter/objects.go`; `tools/check` czyta wynik
  z włączonymi przypisami `gomdgo`; kod `not-written` usunięty)
  i 6e (wzorce Markdown korpusu `*.md` i `*.write-losses.txt` zmieniane przez
  `go test ./mdwriter -run TestWriteCorpus -update`; porównanie z pandoc na korpusie własnym i na zestawach
  publicznych: `tools/compare`, wyniki w `docs/results/compare-pandoc*.tsv`, opis w `docs/differences.md`; próg K3
  dla struktury spełniony) i 6f (znaki krojów symbolicznych jako znaki Unicode: `docx/symbols.go`, tabele
  `docx/symboltable.go` zapisuje `go test ./docx -run TestSymbolTables -update-symbols` z danych
  w `docx/testdata/symbols`; próg K3 dla tekstu 98,84% z 99%) i 6g (akapit bez numeru jako dalszy ciąg pozycji
  listy: `Paragraph.Indent`, `mdwriter/list.go`, MD-020) i 6h (wzory, pytanie 12: drzewo Office Math w modelu
  `docx/math.go`, zapis LaTeX `Math.LaTeX` w `docx/mathlatex.go` z tabelą poleceń `docx/mathsymbols.go`, w Markdown
  `$…$`, `$$…$$` i blok `math` (MD-021); zapis sprawdza `tools/check` przez `gomathgo` v0.1.0 w trybie ścisłym,
  a od 2026-12-18 `tools/check` i `tools/compare` czytają wzory przez `gomdgo` v0.2.0 (`Config.Math`); oba progi K3
  spełnione), więc etap 6 jest zamknięty;
  etap 7 idzie w częściach 7a–7d (`docs/roadmap.md`): 7a zrobione (odporność i wydajność: `TestHostileArchives`
  i `TestGridLimits` w `docx/hostile_test.go`, `TestHostileDocuments` w `mdwriter/hostile_test.go`,
  `TestLargeDocument`, `TestDeterministic` i `BenchmarkCorpus` w `mdwriter/acceptance_test.go`; limit
  `Options.MaxElements`, wymagania SAFE-003, SAFE-005, DET, TBL-007, LST-011, MD-022; pomiar czasu i pamięci:
  `internal/docxtest.Measure`) i 7b (pakiet dowodów: `go -C tools/evidence run . -root ../..`, opis
  w `docs/evidence.md`, EVD-003; nowy test, który mierzy kryterium, dopisz do `buildCriteria`
  w `tools/evidence/report.go` i do tabeli w `docs/evidence.md`); 7c zrobione (2026-12-05: kampania 24 h na `8619229` bez błędów, dziennik `docs/test-log.md`; zmiana kodu biblioteki
  zeruje godziny liczone do K5, więc po każdej takiej zmianie przed wydaniem potrzebna nowa kampania); 7d: odbiorców
  na razie nie ma, więc w wersjach 0.x próbę u odbiorcy zastępuje zestaw dokumentów właściciela (ADR 0008, pomiar
  w `docs/testing.md`, „Dokumenty prywatne”, powtarzany przed każdym wydaniem 0.x); 2026-12-15 K1–K9 spełnione,
  v0.1.0 wydane 2026-12-15 (podpisany tag); **dalej**: próba u odbiorcy i pytania otwarte przed 1.0; domyślny limit to 1 mln elementów, pytanie 20, a narzędzia mierzące zestawy
  publiczne czytają z `MaxElements: -1`); `tools/check` i `tools/compare` czytają wzory przez `gomdgo` v0.2.0
  (`Config.Math`, jego ADR 0019) od 2026-12-18;
- korpus własny buduje generator `tools/corpus` (Word przez automatyzację, treść wymyślona, kontrola danych
  osobowych `check-privacy.sh` przed każdym commitem korpusu); zestawy publiczne pobiera `tools/fetch` według
  `testdata/sources.json` do `testdata/fetched/` (poza repozytorium); pandoc i LibreOffice są zainstalowane lokalnie;
  pytania otwarte (`docs/adr/open-questions.md`) rozstrzygamy w etapach, z rekomendacją;
- **MVP tylko czyta, ale zapisu DOCX nie zamykamy** (ADR 0004): elementy modelu z odesłaniem do źródła,
  `internal/opc` bez założenia „tylko odczyt”, żadnego kodu pisarza na zapas;
- wymagania piszemy razem z etapem, w plikach według prefiksów z `requirements/README.md`;
- najpierw test (plik korpusu albo przypadek z wymagań), potem kod;
- repozytorium `github.com/polestorm/godocxgo` (prywatne do upublicznienia); commit i push tylko na prośbę właściciela.

Zasady:
- **reguły wspólne rodziny go*go** są w globalnym `~/.claude/CLAUDE.md` (sekcja „Układ repozytoriów go*go” oraz
  sekcje o atrybucji commitów, tagach, języku kodu, porównaniach i fuzzingu) i nie są tu powtarzane; ten plik podaje
  tylko to, co własne dla projektu, oraz odstępstwa, które mają pierwszeństwo;
- **czysty rodowód** (`docs/provenance.md`): piszemy z ECMA-376 i z otwartych specyfikacji Microsoft. Nie czytaj, nie
  kopiuj i nie przenoś kodu konwerterów i czytników DOCX (pandoc, mammoth, docx4j, Apache POI, python-docx, LibreOffice,
  unioffice, gooxml, nguyenthenguyen/docx, fumiama/go-docx i podobnych). Wolno uruchamiać je jako czarną skrzynkę;
- **Go 1.26 albo nowsze** (decyzja właściciela z 2026-11-27, ADR 0007): `go 1.26` we wszystkich `go.mod`;
- **zero cgo, zależności tylko z rodziny**: jedyne wiersze `require` w `go.mod` w katalogu głównym to
  `github.com/polestorm/goxmlgo` (XML, ADR 0002) i `github.com/polestorm/gozipgo` (ZIP, ADR 0003), oba bez dalszych
  zależności. XML czytamy przez `xmlreader`, nie przez `encoding/xml`; archiwum przez `zipreader`, nie przez
  `archive/zip`. Braki naprawiamy w tych modułach, nie obchodzimy lokalnie. Stan zależności (2026-12-01): `goxmlgo` v0.4.0, `gozipgo` v0.2.0
  (opcje `AllowVersionHostByte`, `AllowUnusedZip64`; dokumenty próbne numeracji zapisuje jego `zipwriter`, więc zmiana
  bajtów pisarza wymaga `-update-probes` i sprawdzenia, że treść części się nie zmieniła). Warstwa OPC to pakiet wewnętrzny `internal/opc`, bez zależności
  od modelu Worda;
- **żadnych prawdziwych dokumentów klientów w korpusie**: procedury i formularze odbiorców są poufne. Korpus to dokumenty
  syntetyczne (`testdata/README.md`); pliki odbiorców wolno użyć lokalnie przez zmienną `GODOCXGO_PRIVATE_CORPUS`,
  a do dokumentów trafiają tylko liczby i kody strat, bez nazw plików i treści;
- dokumenty projektowe (ADR, plan, pomiary, wymagania, różnice, pakiet dowodów) są po polsku; README odsyła do nich
  z dopiskiem „in Polish”, jak w `gozipgo`; strony dla użytkownika (`docs/errors.md`, `docs/losses.md`,
  `docs/methodology.md`, `docs/provenance.md`, `docs/CHANGELOG.md`) są po angielsku;
- każdy obsługiwany element ma wymaganie w `requirements/` i test, który je wskazuje.
