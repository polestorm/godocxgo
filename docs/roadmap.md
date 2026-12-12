# Plan

Szacunki z 2026-11-26, w godzinach pracy z asystentem. Kryteria zakończenia całości: ADR 0001, kryteria K1–K9.

| Etap | Zakres | Szacunek | Stan |
|---|---|---|---|
| 0 | infrastruktura: korpus i jego opis (pytanie 1), generator minimalnych dokumentów, inwentarz elementów ze schematów ECMA-376, katalog kodów strat (`docs/losses.md`), test pokrycia wymagań, szkielet fuzzingu, `tools/compare` (pandoc), `tools/check` (`gomdgo`) | 5–8 h | zrobione 2026-11-27; zostały warianty korpusu z Google Docs i WPS oraz trzy elementy korpusu robione ręcznie (`testdata/README.md`) |
| 1 | (po `goxmlgo` v0.2.0 i `gozipgo` v0.1.0; ADR 0002, 0003) pakiet OPC (`internal/opc`): archiwum przez `gozipgo` z limitami, `[Content_Types].xml`, relacje, część główna, tryby Strict i Transitional, metadane `docProps`, wykrywanie makr, OLE i relacji zewnętrznych | 4–6 h | zrobione 2026-11-27: 3096 z 3098 pakietów korpusu otwartych w całości (`docs/testing.md`) |
| 2 | akapity i przebiegi: style z dziedziczeniem, formatowanie bezpośrednie, łączenie przebiegów, tekst akapitu, nagłówki (konspekt, wbudowane style), podziały, tabulatory, znaki specjalne, `w:sym`, pola, zakładki, odnośniki | 8–12 h | zrobione 2026-11-27: 203 776 akapitów z 3092 dokumentów korpusu, 77 z 322 elementów z werdyktem (`docs/testing.md`) |
| 3 | numeracja i listy: `numbering.xml`, poziomy, wznawianie, listy wielopoziomowe, numerowane nagłówki | 6–9 h | zrobione 2026-11-27: 83 459 akapitów korpusu z numeracją, etykiety dokumentów próbnych zgodne z Wordem (`docs/testing.md`) |
| 4 | tabele: siatka, `gridSpan`, `vMerge`, tabele zagnieżdżone, komórki z wieloma akapitami; zapis GFM albo strata według opcji | 6–9 h | czytanie zrobione 2026-11-27: 9698 tabel i 113 342 komórki korpusu w modelu (`docs/testing.md`); zapis GFM i jego straty razem z etapem 6 |
| 5 | reszta treści: obrazy (DrawingML inline i zakotwiczone, VML w starszych plikach), przypisy, przypisy końcowe, komentarze, zmiany śledzone, kontrolki treści, nagłówki i stopki, pola tekstowe | 8–12 h | zrobione 2026-11-28 w częściach 5a–5f (niżej) |
| 6 | `mdwriter`: postać kanoniczna, escapowanie, opcje (przypisy, numeracja nagłówków, tabele), obrazy jako zasoby z SHA-256, raport strat | 5–8 h | zrobione 2026-11-30 w częściach 6a–6h (niżej); oba progi K3 spełnione (tekst 99,07%, struktura 99,27%) |
| 7 | utwardzanie i odbiór: złośliwe archiwa, fuzzing, wydajność, porównanie z pandoc, `differences.md`, pakiet dowodów, próba u odbiorcy | 5–8 h | w toku, w częściach 7a–7d (niżej): 7a i 7b zrobione 2026-11-30 |
| | **razem** | **47–72 h** | |

## Etap 5 w podziale

Etap 5 jest największy, więc idzie w sześciu częściach; każda kończy się commitem, wierszem pomiaru w `testing.md`
i werdyktami w inwentarzu. Kolejność według tego, ile treści dziś przepada (liczby: zgłoszenia `unsupported-element`
i `unknown-element` w korpusie po etapie 4) i co odblokowuje następne części.

| Część | Zakres | Co dziś przepada w korpusie | Szacunek | Stan |
|---|---|---|---|---|
| 5a | zmiany śledzone: wstawienia i usunięcia tekstu (`w:ins`, `w:del`, `w:delText`), przeniesienia (`w:moveFrom`, `w:moveTo` i znaczniki zakresów), wstawiony albo usunięty znak akapitu, wiersz i komórka, zmiany właściwości (`w:rPrChange`, `w:pPrChange`, `w:tblPrChange` i pokrewne, `w:numberingChange`). Model niesie obie wersje; `Paragraph.Text` daje tekst po przyjęciu zmian | `w:ins` 1434, `w:del` 1148, `w:rPrChange` 390, `w:pPrChange` 151, przeniesienia ok. 290, zmiany tabel ok. 190 | 2–3 h | zrobione 2026-11-27: żadne `w:ins`, `w:del` ani przeniesienie w korpusie nie jest już zgłaszane jako nieobsłużone; 1064 zapisy właściwości sprzed zmiany zgłoszone jako `property-change-dropped` |
| 5b | opakowania treści: kontrolki treści `w:sdt` na poziomie bloku, wiersza, komórki i tekstu (znacznik, tytuł, rodzaj, lista wyboru, pole wyboru, data) oraz elementy przezroczyste `w:customXml`, `w:bdo`, `w:dir` | `w:sdt` 2633 | 2–3 h | zrobione 2026-11-27: żadna kontrolka w korpusie nie jest już zgłaszana; 1275 kontrolek wokół bloków, doszło 3226 akapitów i 30 tabel z ich wnętrza |
| 5c | przypisy dolne i końcowe oraz komentarze: części `footnotes.xml`, `endnotes.xml`, `comments.xml` czytane tym samym czytnikiem treści, odsyłacze w tekście, zakres komentarza, autor i data | komentarze ok. 4000, `w:footnoteReference` 556, `w:endnoteReference` 69 | 2–3 h | zrobione 2026-11-27: `unsupported-element` w korpusie spadło z 13 772 do 9006; 8 odsyłaczy do przypisów i komentarzy, których pliki nie mają, zgłoszonych jako `reference-missing` |
| 5d | sekcje, nagłówki i stopki: `w:sectPr` (granice sekcji, rodzaj podziału), części nagłówków i stopek jako bloki modelu (pytanie otwarte 6: surowe tabele), `w:background` | `w:sectPr` 3599, `w:background` 51 | 2–3 h | zrobione 2026-11-27: 3601 sekcji i 2553 części nagłówków i stopek korpusu w modelu; `unsupported-element` spadło do 5862 |
| 5e | obrazy i rysunki: `w:drawing` (w wierszu i zakotwiczone), VML w `w:pict`, obraz zastępczy obiektu `w:object`, tekst alternatywny, zasób obrazu wydawany bez zmiany i nigdy niepobierany z zewnątrz; pola tekstowe (`w:txbxContent`) jako bloki; kształty, wykresy i SmartArt jako strata `drawing-dropped`; wzory `m:oMath` jako `math-dropped` | `w:drawing` 3434, `w:pict` 1303, `m:oMath` i `m:oMathPara` 1020, `w:object` 265 | 3–4 h | zrobione 2026-11-28: 3968 obrazów (3067 zasobów) i 923 pola tekstowe korpusu w modelu; `unsupported-element` spadło do 245, a 1850 rysunków bez obrazu i tekstu oraz 1020 wzorów jest zgłaszanych własnymi kodami |
| 5f | domknięcie K1: `w:ruby`, `w:altChunk`, `w:subDoc`, zakresy uprawnień i pozostałe elementy inwentarza, każdy z werdyktem „obsłużony” albo „strata”; części pakietu, których nie czytamy (pytanie otwarte 8) | pojedyncze wystąpienia | 1–2 h | zrobione 2026-11-28: inwentarz bez elementów bez werdyktu (295 obsłużonych, 27 zgłaszanych z 322); `unsupported-element` w korpusie spadło do 33; pola formularzy starszego typu i zapis wymowy w modelu; pole w instrukcji pola czytane jak w Wordzie |

Decyzje, które zapadają w częściach (każda z rekomendacją w `adr/open-questions.md` albo jako ADR): postać zmian
śledzonych w modelu (5a), nagłówki i stopki jako surowe bloki (5d, pytanie 6), sposób wydawania zasobów obrazów (5e, ADR 0005),
lista części pomijanych bez wpisu (5f, pytanie 8).

## Etap 6 w częściach

Plan z 2026-11-28. Każda część kończy się wymaganiami `MD`, testami i wierszem pomiaru; wynik każdej części
przechodzi przez `gomdgo` bez ostrzeżeń (`tools/check`, K6).

| Część | Zakres | Zależy od decyzji | Szacunek | Stan |
|---|---|---|---|---|
| 6a | szkielet pisarza: `mdwriter.Write`, akapity, nagłówki ATX, wyróżnienia w wierszu (pogrubienie, kursywa, przekreślenie), escapowanie znaków Markdown, odnośniki z listą dozwolonych schematów, podziały wiersza, tabulatory, pola (zapisany wynik), tekst ukryty; straty `formatting-dropped`, `tab-replaced`, `break-dropped`, `link-scheme-blocked`, `symbol-font`; powtarzalność co do bajta | pytanie 4 (numery nagłówków), pytanie 9 (kolor) | 2–3 h | zrobione 2026-11-28: wymagania MD-001…MD-011, kolor tekstu i tła w modelu (PAR-004); to, czego pisarz jeszcze nie zapisuje, zgłasza kod tymczasowy `not-written` |
| 6b | listy: numerowane i punktowane, zagnieżdżenie, akapity i tabele w pozycji listy, wznowienie i przerwanie numeracji, formaty bez odpowiednika (litery, cyfry rzymskie, tekst własny poziomu) | pytanie 11 (zagnieżdżenie z wcięcia) | 2–3 h | zrobione 2026-11-29: listy zwarte z zagnieżdżeniem (MD-012, MD-013), wcięcie etykiety w modelu (LST-010); akapit i tabela między pozycjami przerywają listę (pytanie 14), etykiety bez odpowiednika w Markdown zostają tekstem, uproszczenie jest opcją `SimplifyListLabels` (pytanie 13) |
| 6c | tabele GFM: wiersz nagłówka, komórki scalone, komórki z wieloma akapitami, listą albo obrazem, tabele w komórkach; opcja zachowania przy treści, której siatka GFM nie odda | — | 2–3 h | zrobione 2026-11-29: tabele GFM z pierwszym wierszem jako nagłówkiem, uproszczenia zgłaszane raz na tabelę, opcja `OmitComplexTables` (MD-014; pytania 15 i 16) |
| 6d | reszta modelu: obrazy (adres z funkcji odbiorcy, zasoby), przypisy (składnia przypisów `gomdgo`), zmiany śledzone (wersja po przyjęciu), komentarze, kontrolki treści i pola formularzy (zawartość), pola tekstowe (akapity w miejscu kotwicy), wzory (znacznik i strata do czasu pytania 12), nagłówki i stopki stron (pomijane z uwagą) | — | 2–3 h | zrobione 2026-11-29: obrazy z adresem z nazwy części albo z `Options.ImageURL`, przypisy `[^n]` z definicjami na końcu, zmiany śledzone po przyjęciu, komentarze i nagłówki stron zgłaszane, kontrolki i pola formularzy jako zawartość, pola tekstowe po akapicie kotwicy, wzory jako znaki (MD-015 do MD-018); kod `not-written` usunięty; nazwy obrazów z pakietu, obrazy przy dokumencie: pytanie 17 |
| 6e | wzorce Markdown korpusu (`*.md`, K2), porównanie z pandoc (K3, `tools/compare`), `docs/differences.md`, idempotencja Markdown → `gomdgo` → HTML (K8) | — | 2–3 h | zrobione 2026-11-29: wzorce `*.md` i `*.write-losses.txt` (K2, `TestWriteCorpus`); `tools/compare` zapisuje dokument sam, mierzy korpus własny i zestawy publiczne i dzieli różnice według przyczyn; zestawy publiczne: tekst 98,67% (próg 99% jeszcze niespełniony: znaki symbolowe i wzory, pytania 19 i 12), struktura 99,25%; `docs/differences.md`; stałość HTML na wzorcach (K8); przy okazji inicjał akapitu (PAR-022, MD-019) |
| 6f | znaki krojów symbolicznych jako znaki Unicode (pytanie 19): `w:sym`, tekst w kroju symbolicznym, punktory list | — | 2–3 h | zrobione 2026-11-29: tabele zamiany dla krojów Symbol, Wingdings, Wingdings 2 i 3 i Webdings z publicznych danych Unicode (`docx/testdata/symbols`, PAR-023), `Symbol.Unicode` w modelu, krój tekstu z `w:rFonts` przez style; zgodność tekstu z pandoc na zestawach publicznych 98,67% → 98,84%, strat `symbol-font` zostało 54 (kroje nieznane i znaki prywatne bez kroju symbolicznego) |
| 6g | akapit bez numeru jako dalszy ciąg pozycji listy (pytanie 14) | — | 4–6 h | zrobione 2026-11-29: `Paragraph.Indent` w modelu (PAR-024), reguła w pisarzu (MD-020: wcięcie jak tekst pozycji i lista idzie dalej, uwaga `list-continuation-inferred`), zgodność z niezależnym czytnikiem (`TestListContinuationRoundtrip`); struktura względem pandoc na zestawach publicznych 99,25% → 99,27% (różnice w obie strony opisane w `docs/differences.md`); tabela między pozycjami nadal kończy listę |
| 6h | wzory (pytanie 12): drzewo Office Math w modelu, zapis LaTeX, wzory w Markdown | `gomathgo` (podzbiór LaTeX-a), `gomdgo` ADR 0019 (składnia) | 6–8 h | zrobione 2026-11-30: `docx/math.go` (`Math.Nodes`, OBJ-018, OBJ-022; każdy element schematu Office Math ma rolę), `docx/mathlatex.go` (`Math.LaTeX`, OBJ-023), pisarz (MD-021: `$…$`, `$$…$$`, blok `math`; dolar w tekście z ukośnikiem), `tools/check` z `gomathgo` w trybie ścisłym (1008 z 1008 wzorów zestawów publicznych z budową, 20 000 losowych), `tools/compare` rozpoznaje wzory; tekst względem pandoc 98,84% → 99,07%. Po wydaniu `gomdgo` v0.2.0: odczyt wyniku z `Config.Math` w `tools/check` i `tools/compare` |


## Etap 7 w podziale

| Część | Zakres | Stan |
|---|---|---|
| 7a | odporność i wydajność: zestaw złośliwych archiwów (K5), koszt i rozmiar wyniku ograniczone miarą wejścia, dokument 200 stron z 50 obrazami (K7), dziesięć przebiegów z tymi samymi bajtami (K8) | zrobione 2026-11-30: `TestHostileArchives` (34 dokumenty, każdy poniżej 1 s i 64 MB), `TestHostileDocuments`, `TestLargeDocument` (76 ms, 15 MB), `TestDeterministic`; poprawione dwa przypadki kosztu kwadratowego i cztery przypadki wyniku albo modelu rosnącego ponad miarę wejścia; nowy limit `Options.MaxElements` (wymagania SAFE-003, SAFE-005, DET-001 do DET-003, TBL-007, LST-011, MD-022; `docs/testing.md`) |
| 7b | pakiet dowodów (K9): `tools/evidence` zestawia wymagania, testy i wynik ostatniego przebiegu | zrobione 2026-11-30: `tools/evidence` (osobny moduł), opis w `docs/evidence.md`, wymaganie EVD-003; stan K1–K9 wyliczany z wyników przebiegu |
| 7c | kampania fuzzingu 24 h na kandydacie (K5) na stacji do fuzzingu (M5 Pro albo M6) | kampania na `09ec6de` (2026-12-03, M6, trzy fuzzery po 8 h 10 min, `tools/fuzz/run.sh`): `FuzzRead` i `FuzzZipPackage` bez błędów, `FuzzWrite` po 1 h 35 min znalazł znak U+007F w etykiecie numeracji (poprawione, `docs/test-log.md`); zlecenia na `a13bead` i `c2b0f54` wycofane, zanim ruszyły; zrobione 2026-12-05: kampania na `8619229` (M5 Pro, trzy fuzzery po 8 h 10 min) bez błędów, 24,5 h liczonych do K5 (`docs/test-log.md`, pakiet dowodów) |
| 7d | próba u pierwszego odbiorcy (K8), decyzje o pytaniach otwartych przed 1.0 | w toku: 2026-12-07 pomiar na 238 dokumentach właściciela (`docs/testing.md`, „Dokumenty prywatne”), poprawiony `w:sym` w zwykłym kroju; kampania 24 h na `f33228d` (2026-12-08, M5 Pro) bez błędów, K5 znów spełnione; 2026-12-12 rozstrzygnięte pytania 15 i 21 (element `w:` spoza inwentarza jako `unknown-element`): zmiana kodu biblioteki, więc przed wydaniem nowa kampania fuzzingu |

Po 1.0: zapis DOCX (edycja istniejącego dokumentu, potem nowy dokument z modelu), osobnymi decyzjami: ADR 0004.

Rozmiar docelowy: 5–7 tys. linii kodu bez testów.

Kolejność: etap 2 potrzebuje pakietu z etapu 1; etapy 3, 4 i 5 można prowadzić w dowolnej kolejności po etapie 2; etap 6
zaczyna się z akapitem i nagłówkiem i rośnie razem z 3–5.
