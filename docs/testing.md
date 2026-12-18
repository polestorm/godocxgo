# Testy i porównania

## Warstwy

| Warstwa | Gdzie | Co sprawdza |
|---|---|---|
| inwentarz | `TestElementInventory` (`internal/project`), `requirements/inventory.tsv` | każdy element ze schematów ECMA-376 dopuszczalny w treści ma werdykt: obsługę z wymaganiem albo kod straty z `losses.md` (K1); lista zgodna ze schematami, gdy są pobrane |
| wymagania | `requirements/*.md`, `TestRequirementsCovered` (`internal/project`) | każde wymaganie ma test albo plik korpusu; każde `REQ:` wskazuje istniejące wymaganie |
| korpus | `testdata/corpus/*/*.model.txt` i `*.losses.txt` obok dokumentów, `TestCorpus` (`docx`) | wzorcowy zrzut modelu (jeden węzeł w wierszu) i raport strat co do bajta; zmiana wzorca przez `go test ./docx -run TestCorpus -update` i przegląd różnicy. Wzorcowy Markdown (`*.md`) dojdzie z etapem 6 |
| inwentarz a kod | `TestElementTables` (`docx`) | tabele elementów, którymi kieruje się czytnik, zgadzają się z werdyktami inwentarza |
| różnicowe | `tools/compare` (osobny moduł) | wzorce korpusu i wynik pandoc (`-t gfm`) rozłożone na bloki; udział tekstu i struktury, lista różnic (K3) |
| zgodność wyjścia | `tools/check` (osobny moduł) | Markdown przez `gomdgo`: bez surowego HTML, adresy tylko z listy schematów, renderowanie bez błędu i stabilne (K6) |
| bezpieczeństwo | `TestSafeByDefault`, `TestHostileArchives` | limity archiwum i XML, relacje zewnętrzne nie pobierane, makra i OLE zgłaszane |
| powtarzalność | `TestDeterministic` | wiele przebiegów, te same bajty |
| archiwum | `TestZipCorpus` (`internal/opc`) | każdy dokument Worda z `testdata/` przez `zipreader` ściśle i z opcjami warstwy OPC, obok `archive/zip`; odstępstwa zgodne z `results/zip-corpus.tsv` (K8 `gozipgo`) |
| pakiet | `TestOPCCorpus` (`internal/opc`), `TestReadCorpus` (`docx`) | każdy dokument czytany jako archiwum: typy zawartości, relacje, treść każdej części, część główna, właściwości, straty pakietu; odstępstwa zgodne z `results/opc-corpus.tsv` i `results/read-corpus.tsv` |
| odporność | fuzzery z `fuzzing.md`, kampanie przez `tools/fuzz` | dowolne archiwum i części XML: bez paniki, czas i pamięć ograniczone (K5) |
| przypadki minimalne | `internal/docxtest` | dokument z kilku wierszy XML, powtarzalny co do bajta: wejście testów wymagań i fuzzerów |
| wydajność | `BenchmarkCorpus` | K7 |

## Pomiary

| Data | Commit | Inwentarz (obsłużone + straty / wszystkie) | Korpus | Zgodność z pandoc | Uwagi |
|---|---|---|---|---|---|
| 2026-11-27 | etap 0 | 0 + 0 / 322 (wszystkie bez werdyktu) | 23 dokumenty, wzorców jeszcze brak | — (pandoc 3.14: `results/compare-pandoc.tsv`) | inwentarz ze schematów ECMA-376 wyd. 5, część 4 |
| 2026-11-27 | etap 2 | 77 + 0 / 322 (16 dalszych częściowo) | 23 dokumenty: model i raport strat zgodne ze wzorcami | — (wzorców Markdown jeszcze brak) | akapity, przebiegi, style, pola, odnośniki |
| 2026-11-27 | etap 3 | 80 + 0 / 322 (16 dalszych częściowo) | 23 dokumenty: model (z numeracją) i raport strat zgodne ze wzorcami | — (wzorców Markdown jeszcze brak) | numeracja i listy; etykiety 10 dokumentów próbnych zgodne z Wordem dla macOS 16.109.3 |
| 2026-11-27 | etap 4 | 123 + 0 / 322 (25 dalszych częściowo) | 23 dokumenty: model (z tabelami) i raport strat zgodne ze wzorcami; 99 etykiet numeracji w 21 dokumentach zgodnych z Wordem | — (wzorców Markdown jeszcze brak) | tabele: siatka, scalenia, tabele w komórkach |
| 2026-11-27 | etap 5a | 127 + 9 / 322 (41 dalszych częściowo) | jak wyżej, wzorce ze zmianami śledzonymi | — | zmiany śledzone: obie wersje w modelu |
| 2026-11-27 | etap 5b | 141 + 9 / 322 (39 dalszych częściowo) | jak wyżej, wzorce z kontrolkami treści | — | kontrolki treści na czterech poziomach, opakowania przezroczyste |
| 2026-11-27 | etap 5c | 152 + 9 / 322 (41 dalszych częściowo) | jak wyżej, wzorce z przypisami i komentarzami | — | przypisy dolne i końcowe, komentarze |
| 2026-11-27 | etap 5d | 182 + 10 / 322 (36 dalszych częściowo) | jak wyżej, wzorce z sekcjami, nagłówkami i stopkami | — | sekcje, nagłówki i stopki jako bloki |
| 2026-11-28 | etap 5e | 196 + 13 / 322 (34 dalsze częściowo) | jak wyżej, wzorce z obrazami, polami tekstowymi i wzorami | — | obrazy z zasobami, pola tekstowe, VML, obiekty osadzone, wzory |
| 2026-11-28 | etap 5f | 295 + 27 / 322 (bez werdyktu: 0) | jak wyżej, wzorce z polami formularzy | — | K1 domknięte: każdy element inwentarza obsłużony albo zgłaszany |
| 2026-11-28 | etap 6a | jak wyżej (`w:color` i `w:shd` przebiegu w modelu) | wzorce modelu z kolorem; wzorce Markdown w części 6e | — | pisarz: akapity, nagłówki, wyróżnienia, odnośniki; zgodność z `gomdgo` niżej (K6) |
| 2026-11-29 | etap 6b | jak wyżej (`w:ind` czytane dla etykiety numeracji) | wzorce modelu z wcięciem etykiety; wzorce Markdown w części 6e | — | pisarz: listy z zagnieżdżeniem; zgodność z `gomdgo` niżej (K6) |
| 2026-11-29 | etap 6c | jak wyżej | jak wyżej | — | pisarz: tabele GFM; zgodność z `gomdgo` niżej (K6) |
| 2026-11-29 | etap 6d | jak wyżej | jak wyżej | — | pisarz: obrazy, przypisy, zmiany śledzone, komentarze, kontrolki, pola tekstowe, wzory; kod `not-written` usunięty; zgodność z `gomdgo` niżej (K6) |
| 2026-11-29 | etap 6e | jak wyżej (`w:framePr` z inicjałem w modelu) | 23 dokumenty: model, raport strat czytania, Markdown i raport strat zapisu zgodne ze wzorcami | zestawy publiczne: tekst 0,9867, struktura 0,9925; korpus własny: 0,9599 i 0,9307 (pandoc 3.14, metoda niżej) | wzorce Markdown (K2), porównanie z pandoc (K3: próg struktury spełniony, tekstu jeszcze nie), stałość HTML (K8) |
| 2026-11-29 | część 6f | jak wyżej (`w:rFonts` czytane dla krojów symbolicznych, PAR-023) | 23 dokumenty zgodne ze wzorcami (punktory i znak Wingdings jako znaki Unicode) | zestawy publiczne: tekst 0,9884, struktura 0,9925; korpus własny: 0,9599 i 0,9307 | znaki krojów Symbol, Wingdings, Wingdings 2 i 3, Webdings jako znaki Unicode (pytanie 19) |
| 2026-11-29 | część 6g | jak wyżej | 23 dokumenty zgodne ze wzorcami (wzorce modelu z wcięciem akapitu `left=`; Markdown bez zmian) | zestawy publiczne: tekst 0,9884, struktura 0,9927; korpus własny: 0,9599 i 0,9307 | akapit bez numeru jako dalszy ciąg pozycji listy (pytanie 14, PAR-024, MD-020) |
| 2026-11-30 | część 6h | jak wyżej (trzy wiersze Office Math w inwentarzu z werdyktem „obsłużone”; 106 elementów schematu Office Math z rolą: `TestMathElements`) | 23 dokumenty zgodne ze wzorcami (wzorce modelu i Markdown ze wzorami w LaTeX-u, bez `math-dropped`) | zestawy publiczne: tekst 0,9907, struktura 0,9927; korpus własny: 0,9599 i 0,9307 | wzory: drzewo Office Math w modelu i zapis LaTeX (pytanie 12, OBJ-018, OBJ-022, OBJ-023, MD-021); próg K3 dla tekstu spełniony |
| 2026-11-30 | część 7a | jak wyżej | 23 dokumenty zgodne ze wzorcami (wzorce bez zmian) | jak wyżej (zapis korpusu i zestawów publicznych bez zmian) | odporność i wydajność: `TestHostileArchives` (K5), `TestHostileDocuments`, `TestLargeDocument` (K7), `TestDeterministic` (K8); liczby w sekcji „Odporność i wydajność” |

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

## Porównanie z pandoc (K3): metoda

`go -C tools/compare run . -root ../.. -out ../../docs/results/compare-pandoc.tsv` (korpus własny) i to samo
z `-set fetched -out ../../docs/results/compare-pandoc-fetched.tsv` (zestawy publiczne pobrane przez
`go -C tools/fetch run . -root ../..` według `testdata/sources.json`). Kandydat odniesienia: pandoc 3.14 (Homebrew),
uruchamiany jako `pandoc -f docx -t gfm --wrap=none --template tools/compare/metadata.gfm <plik>`; wersja jest
w pierwszym wierszu wyniku. Szablon dopisuje przed treścią to, co pandoc przenosi z treści do metadanych (akapity
o stylach „Title”, „Subtitle”, „Author”, „Date”, „Abstract”). Dokument odrzucony przez `godocxgo` albo przez pandoc
(limit dwóch minut) nie jest porównywany i ma własny wiersz.

Narzędzie zapisuje każdy dokument przez `godocxgo` dwa razy: z opcjami `DropHeadingNumbers` i `SimplifyListLabels`,
które dają zapis numeracji taki jak w pandoc, i z opcjami domyślnymi (dwie ostatnie kolumny). Wszystkie trzy wyniki
parsuje `gomdgo` (od 2026-12-18 v0.2.0, wcześniej v0.1.1) z włączonymi przypisami i rozkłada na bloki: nagłówek z poziomem, akapit z głębokością
i rodzajem listy, blok kodu, tabela z kształtem. Tekst jest normalizowany (ciągi białych znaków i spacja niełamiąca
to jedna spacja); znaczniki w wierszu, surowy HTML w wierszu, tekst alternatywny obrazu i znacznik przypisu nie
wchodzą do tekstu, a odnośnik wewnętrzny, który został w tekście jako znaki (`[tekst](#kotwica)`), zostawia sam
tekst. Tabele, które pandoc zapisuje jako HTML, mają kształt liczony z `<tr>` i `<td>`/`<th>`; pusty pierwszy
wiersz tabeli (nagłówek tabeli bez nagłówka w zapisie pandoc) nie liczy się jako wiersz.

Wzory (od części 6h): każdy wzór w obu wynikach jest w tekście bloku znakiem `⟦wzór⟧`, więc tekst bloku jest ten
sam, gdy oba programy mają wzór w tym samym miejscu; zapisu LaTeX nie porównujemy w tekście bloku znak po znaku, bo
ten sam wzór ma wiele poprawnych zapisów. Wzór to `$…$`, `$$…$$` i blok kodu `math`; od 2026-12-18 rozpoznaje je
parser `gomdgo` v0.2.0 (`Config.Math`, jego ADR 0019), a wcześniej własne rozpoznanie dolarów w
`tools/compare/formulas.go`. Pandoc 3.14 w formacie `gfm` pisze wzór w wierszu jako ``$`…`$`` (zapis GitHuba,
którego `gomdgo` nie zna), więc narzędzie zamienia go przed parsowaniem na `$$…$$` (`githubMath`); wzór wystawiony
pandoc pisze jako blok `math`, a wzór w tabeli zapisanej jako HTML jako MathML (takiego wzoru narzędzie nie liczy).
Osobny wiersz podsumowania podaje liczbę wzorów po obu stronach i liczbę wzorów o identycznym zapisie LaTeX po
usunięciu białych znaków.

- **udział tekstu**: bloki tekstu dopasowane najdłuższym wspólnym podciągiem (kolejność dokumentu, tekst identyczny),
  podzielone przez większą z dwóch liczb bloków dokumentu; w sumie zestawu licznik i mianownik to sumy z dokumentów;
  próg K3: 0,99. Dokument, dla którego tablica dopasowania przekracza 64 mln pól, jest dzielony w blokach o tekście
  jedynym po obu stronach, co może zaniżyć wynik, nigdy zawyżyć;
- **udział struktury**: wśród bloków dopasowanych tekstem te o tym samym rodzaju, poziomie nagłówka, głębokości
  i rodzaju listy, plus tabele o tym samym kształcie (najdłuższy wspólny podciąg kształtów), podzielone przez liczbę
  dopasowanych bloków i większą z liczb tabel; próg K3: 0,95;
- ostatni wiersz wyniku dzieli różnice tekstu według przyczyn rozpoznawalnych po samych tekstach (przybliżenie);
- różnice jednego dokumentu: `-diff word-win/01-procedure.docx`, wszystkich: `-diff all`; opis w `differences.md`.

Wynik jest deterministyczny dla danej wersji pandoc; po zmianie wersji pandoc albo `gomdgo` pomiar powtarzamy.
Przebieg na zestawach publicznych trwa ok. 40 s (Mac, Apple Silicon, sześć dokumentów naraz).

| Data | Commit | Zestaw | Dokumenty porównane | Tekst | Struktura |
|---|---|---|---|---|---|
| 2026-11-29 | część 6e | korpus własny | 23 z 23 | 407 z 424 (0,9599) | 403 z 433 (0,9307) |
| 2026-11-29 | część 6e | zestawy publiczne | 2979 z 3013 (34 odrzuca `godocxgo`) | 184 592 z 187 083 (0,9867) | 192 319 z 193 777 (0,9925) |
| 2026-11-29 | część 6f | korpus własny | 23 z 23 | 407 z 424 (0,9599) | 403 z 433 (0,9307) |
| 2026-11-29 | część 6f | zestawy publiczne | 2979 z 3013 (34 odrzuca `godocxgo`) | 184 914 z 187 082 (0,9884) | 192 640 z 194 099 (0,9925) |
| 2026-11-29 | część 6g | korpus własny | 23 z 23 | 407 z 424 (0,9599) | 403 z 433 (0,9307) |
| 2026-11-29 | część 6g | zestawy publiczne | 2979 z 3013 (34 odrzuca `godocxgo`) | 184 914 z 187 082 (0,9884) | 192 680 z 194 099 (0,9927) |
| 2026-11-30 | część 6h | korpus własny | 23 z 23 | 407 z 424 (0,9599) | 403 z 433 (0,9307) |
| 2026-11-30 | część 6h | zestawy publiczne; wzór w tekście bloku to jeden znak (metoda niżej); wzory: `godocxgo` 992, pandoc 526 (pozostałe pisze jako MathML w tabelach HTML), 301 z identycznym zapisem LaTeX | 2979 z 3013 (34 odrzuca `godocxgo`) | 185 335 z 187 082 (0,9907) | 193 098 z 194 520 (0,9927) |
| 2026-12-01 | część 7a z poprawką pól ponad limit i `gozipgo` v0.2.0 | zestawy publiczne; nowe wiersze wyniku: czy pandoc czyta dokumenty, których nie przyjmuje `godocxgo` (3 z 34), i surowy HTML (`godocxgo` 0 dokumentów, pandoc 679) | 2979 z 3013 (34 odrzuca `godocxgo`) | 185 337 z 187 082 (0,9907) | 193 100 z 194 522 (0,9927) |
| 2026-12-18 | `0f13527` z przepiętym `tools/compare` | korpus własny | 23 z 23 | 407 z 424 (0,9599) | 403 z 433 (0,9307) |
| 2026-12-18 | jak wyżej | zestawy publiczne; wzory rozpoznaje `gomdgo` v0.2.0: `godocxgo` 992, pandoc 511 (dawniej 526: własne rozpoznanie liczyło 16 „wzorów” z dolarów w surowym HTML pandoc, np. formaty liczb `#,##0.00;-` w ECMA-376, a pomijało pusty wzór ``$``$``), 301 z identycznym zapisem LaTeX | 2979 z 3013 (34 odrzuca `godocxgo`) | 185 337 z 187 082 (0,9907) | 193 103 z 194 522 (0,9927) |

## Dokumenty prywatne (K8): niepowtarzalne z zewnątrz

Dokumenty właściciela z jego dysku (dokumentacje programów, instrukcje użytkownika, wnioski, umowy), czytane lokalnie
z miejsc, w których leżą; nie trafiają do repozytorium, a tu są tylko liczby i kody. Pomiar tym samym narzędziem co
zestawy publiczne: `go -C tools/compare run . -root ../.. -list <lista> -out <tsv> -losses <tsv>` (lista ścieżek
bezwzględnych, wynik poza repozytorium). Publiczny odpowiednik: zestawy pobierane (`testdata/sources.json`).

| Data | Commit | Dokumenty | Odrzucone przez godocxgo | Tekst jak w pandoc | Struktura jak w pandoc | Surowy HTML | Co znaleziono |
|---|---|---|---|---|---|---|---|
| 2026-12-07 | `4d6ab9c` z poprawką `w:sym` | 238 (433 pliki, bez duplikatów treści) | 3: `opc-compound-file` 2, `zip-no-directory-end` 1 (pandoc też ich nie czyta) | 14449 z 15213 (0,9498) | 13991 z 14827 (0,9436) | godocxgo 0 dokumentów, pandoc 137 (176 tabel HTML) | `w:sym` w zwykłym kroju (pole wyboru U+2610 w MS Gothic) dawał U+FFFD: poprawione (PAR-009), ten sam błąd w korpusie własnym (`libreoffice/06-hard`, Ω w Aptos). Różnice z pandoc według przyczyn: wersaliki z `w:caps` 455 bloków, blok tylko w godocxgo 179 (pola tekstowe, pola wyboru, które pandoc pomija), znak z kroju symbolicznego 73, blok tylko w pandoc 47; opisane w `differences.md` |
| 2026-12-15 | `0812b58` (kod biblioteki jak w `d42f49f`) | 238, te same | 3, te same | 14449 z 15213 (0,9498) | 13991 z 14827 (0,9436) | godocxgo 0 dokumentów, pandoc 137 | nic do poprawy w bibliotece: wynik jak 2026-12-07, jedyna zmiana to `unsupported-element` → `unknown-element` w 1 dokumencie (5 wystąpień; pytanie 21). Pomiar zastępuje w wersjach 0.x próbę u odbiorcy (K8, ADR 0008) |

Straty zapisu w tych dokumentach (dokumenty z kodem, wystąpienia): `tab-replaced` 137 i 3372, `formatting-dropped` 102
i 1292, `header-footer-omitted` 79, `break-dropped` 75 i 151, `field-result-used` 52 i 970, `table-merged-cells` 47
i 136, `table-block-content` 41 i 94, `list-nesting-inferred` 28 i 64, `list-continuation-inferred` 28 i 115,
`content-control-flattened` 13 i 149, `image-format-unsupported` 11 i 42, `text-box-flattened` 10 i 39,
`image-position-dropped` 10 i 25, `link-scheme-blocked` 9 i 20, `heading-level-limited` 7, `link-anchor-dropped` 5 i 58,
`comment-dropped` 5 i 50, `symbol-font` 4 i 4 (przed poprawką 6 i 90), `tracked-change-resolved` 3 i 70,
`hidden-text-dropped` 1 i 29. Straty czytania: `drawing-dropped` 14 i 146, `embedded-object-dropped` 5 i 20,
`external-relationship` 5 i 15, `property-change-dropped` 4 i 39, `unsupported-element` 1 i 5.

## Odporność i wydajność (K5, K7, K8): etap 7

Metoda. `go test ./docx -run TestHostileArchives -v` buduje każdy dokument złośliwy w pamięci, czyta go z opcjami
domyślnymi (dwa przypadki limitu elementów z opcją `MaxElements`) i mierzy czas odczytu oraz największy przyrost
pamięci obiektów na stercie (`internal/docxtest.Measure`: próbka co 200 µs, razem ze śmieciami, których odśmiecacz
jeszcze nie zebrał; od 2026-12-16 z progiem odśmiecacza 25 na czas pomiaru, bo przy domyślnym 100 ten sam przypadek
dawał 42–51 MB lokalnie i raz 66 MB na runnerze CI z macOS). Granice z K5: 1 s i 64 MB na każdy przypadek. `go test ./mdwriter -run TestHostileDocuments -v`
czyta i zapisuje treść, z której Markdown mógłby urosnąć ponad miarę wejścia; granice: 1 s i wynik najwyżej 64 razy
większy niż treść. `go test ./mdwriter -run 'TestLargeDocument|TestDeterministic' -v` mierzy K7 i K8 na dokumencie
syntetycznym (200 stron, 50 obrazów po 64 KiB, plik 3,4 MB, Markdown 837 KB) i na korpusie własnym;
`go test ./mdwriter -run xxx -bench BenchmarkCorpus` podaje czas i alokacje. Sprzęt: MacBook (darwin/arm64, 10 rdzeni).

| Data | Stan | Pomiar | Wynik |
|---|---|---|---|
| 2026-11-30 | część 7a | `TestHostileArchives`: 34 dokumenty (bomby ZIP 5, ścieżki poza pakiet 6, zapętlone relacje 7, limit relacji 1, zagnieżdżenie na milion poziomów 3 i tuż pod limitem 5, koszt ponad rozmiar wejścia 5, limit elementów 2) | wszystkie w granicach; najdłuższy odczyt około 0,2 s (50 000 pól otwartych jedno w drugim), największa pamięć 50 MB (jeden tekst 64 MiB, odrzucony jako `limit-text-size`); 15 odrzuconych błędem ze stałym kodem, 19 przeczytanych bez błędu |
| 2026-11-30 | część 7a | `TestHostileDocuments`: 9 dokumentów | wszystkie w granicach; największy wynik 3,7 MB z 635 KB treści (wzorzec numeru ucięty do 255 bajtów przy 5000 akapitów), najdłuższy zapis 111 ms |
| 2026-11-30 | część 7a | `TestLargeDocument` (K7: < 1 s, < 100 MB) | 76 ms, 15 MB (odczyt, zapis Markdown i odczyt 50 obrazów) |
| 2026-11-30 | część 7a | `BenchmarkCorpus` (20 przebiegów) | dokument z K7: 58 ms na przebieg, 60 MB/s, 83 MB alokacji łącznie w 302 tys. alokacji; korpus własny (23 dokumenty): 31 ms na przebieg |
| 2026-11-30 | część 7a | `TestDeterministic` (K8: 10 przebiegów) | 23 dokumenty korpusu i dokument z K7: te same bajty Markdown, strat i obrazów |
| 2026-12-16 | `00833fa` (v0.1.0) z progiem odśmiecacza 25 w `Measure` | `TestHostileArchives`: 34 dokumenty | wszystkie w granicach; najdłuższy odczyt 0,17 s, największa pamięć 42 MB (jeden tekst 64 MiB i 64 MiB odstępów, oba `limit-text-size`), stała w kolejnych przebiegach i przy `GOMAXPROCS` 1–3; 15 odrzuconych błędem ze stałym kodem, 19 przeczytanych bez błędu |
| 2026-12-16 | jak wyżej | `TestLargeDocument` (K7: < 1 s, < 100 MB) | 68 ms, 7 MB |

Co pomiar znalazł i co zostało poprawione (wzorce korpusu się nie zmieniły; pierwsza wersja limitu
zagnieżdżonych pól odebrała jeden blok z 187 082 w dokumencie testowym Apache Tika, czego zapis z 2026-11-30 nie
zauważył: wykrył to ponowny pomiar 2026-12-01, a poprawka z tego dnia zostawia treść pól ponad limit,
`differences.md`):

| Wejście | Przed | Po | Poprawka |
|---|---|---|---|
| 200 000 pól złożonych otwartych jedno w drugim i zamkniętych (plik 195 KB) | 30,2 s | 0,8 s | najwyżej 64 pola otwarte naraz; głębsze są zgłaszane i pomijane (SAFE-005) |
| 300 000 przebiegów o tym samym formatowaniu w jednym akapicie (plik 760 KB) | 2,7 s, 44 GB alokacji łącznie | 0,4 s, 0,3 GB | tekst sklejany bez kopiowania całości przy każdym przebiegu (SAFE-005) |
| 10 mln pustych akapitów (plik 100 KB, 60 MB XML) | przeczytane: 4,0 s, 2,0 GB | odrzucone jako `limit-elements` po 1 mln elementów: 0,3 s, 205 MB (pomiar 2026-12-01) | `Options.MaxElements`, domyślnie 1 000 000 (SAFE-005; wartość domyślna: pytanie 20, decyzja właściciela z 2026-12-01) |
| tabela ze scaleniem 200 mln kolumn (plik 983 bajty) | Markdown 1,6 GB, 3,4 s | wartość pominięta i zgłoszona przy czytaniu | scalenie ponad 1024 kolumny to błąd pliku (TBL-007) |
| siatka 20 000 kolumn i 2000 wierszy z jedną komórką (plik 1,7 KB) | Markdown 80 MB | tabela pominięta z `table-omitted` | tabela szersza niż 256 kolumn nie jest zapisywana (MD-022) |
| wzorzec numeru 100 000 znaków przy 5000 akapitów | etykieta 100 000 znaków w każdym akapicie modelu | etykieta do 255 bajtów wzorca, zgłoszona | LST-011 |
| adres 100 000 znaków wskazany przez 5000 odnośników | adres zapisany 5000 razy | odnośnik zapisany samym tekstem z `link-too-long` | MD-022 |
| znak U+007F w tekście (znalezisko `FuzzWrite`) | znak sterujący w wyniku | odstęp | MD-003 |

Liczba elementów w dokumentach zestawów publicznych i korpusu własnego (3100 plików, policzone znaczniki otwierające
w częściach `word/*.xml`): mediana 862, 99. percentyl 30 tys., pięć plików ponad 100 tys., jeden ponad 500 tys.
(2,05 mln elementów, 61 MB XML w pliku 15 MB). Wartość domyślna limitu to 1 mln (pytanie 20): przyjmuje 3099 z 3100 plików, a największy wymaga podniesienia
limitu przez wywołującego. Testy i narzędzia, które mierzą zestawy publiczne (`TestReadCorpus`, `tools/check`,
`tools/compare`), czytają z `MaxElements: -1`, żeby ich liczby nie zależały od wartości domyślnej.

## Pakiet dowodów (K9): etap 7

`go -C tools/evidence run . -root ../..` (opis: `evidence.md`). Stan kryteriów w pakiecie pochodzi z wyników tego
przebiegu, nie z tej tabeli; tabela zapisuje, co pakiet pokazał w danym dniu.

| Data | Stan | Testy | Wymagania | Kryteria |
|---|---|---|---|---|
| 2026-11-30 | część 7b, drzewo ze zmianami na `5c5db44` (przed commitem części 7a i 7b), zestawy publiczne pobrane | 128 testów w 6 modułach (biblioteka 96, `tools/check` 11, `tools/compare` 7, `tools/fetch` 5, `tools/fuzz` 6, `tools/evidence` 3), żaden nie zawiódł | 108 przyjętych, każde z testem, który przeszedł; szkiców 3 | K1, K2, K3, K4, K6, K7 i K9 spełnione; K5 otwarte (0,0 h fuzzingu liczonego z 24 h: kod biblioteki zmienił się w części 7a); K8 otwarte (próba u odbiorcy poza pakietem) |
| 2026-12-07 | część 7c, drzewo ze zmianami na `8619229` (tylko dziennik fuzzingu i dokumenty), zestawy publiczne pobrane | 129 testów w 6 modułach (biblioteka 96, `tools/check` 11, `tools/compare` 8, `tools/fetch` 5, `tools/fuzz` 6, `tools/evidence` 3), żaden nie zawiódł | 108 przyjętych, każde z testem, który przeszedł | K1–K7 i K9 spełnione; K5: 24,5 h fuzzingu na kodzie biblioteki kandydata `8619229` (kampania 2026-12-05 na M5 Pro); K8 otwarte (próba u odbiorcy poza pakietem) |
| 2026-12-08 | część 7d, drzewo ze zmianami na `f33228d` (tylko dziennik fuzzingu i dokumenty), zestawy publiczne pobrane | 129 testów w 6 modułach (biblioteka 96, `tools/check` 11, `tools/compare` 8, `tools/fetch` 5, `tools/fuzz` 6, `tools/evidence` 3), żaden nie zawiódł | 108 przyjętych, każde z testem, który przeszedł | K1–K7 i K9 spełnione; K5: 24,5 h fuzzingu na kodzie biblioteki kandydata `f33228d` (kampania 2026-12-08 na M5 Pro); K8 otwarte (próba u odbiorcy poza pakietem) |
| 2026-12-12 | część 7d, drzewo ze zmianami na `d42f49f` (tylko dziennik fuzzingu i dokumenty), zestawy publiczne pobrane | 130 testów w 6 modułach (biblioteka 97, `tools/check` 11, `tools/compare` 8, `tools/fetch` 5, `tools/fuzz` 6, `tools/evidence` 3), żaden nie zawiódł | 108 przyjętych, każde z testem, który przeszedł | K1–K7 i K9 spełnione; K5: 49,5 h rdzenia fuzzingu na kodzie biblioteki kandydata `d42f49f` (kampania 2026-12-12 na M5 Pro i M6, od niej K5 liczone w godzinach rdzenia); K8 otwarte (próba u odbiorcy poza pakietem) |
| 2026-12-15 | część 7d, drzewo ze zmianami na `0812b58` (dziennik fuzzingu, dokumenty, ADR 0008 i `tools/evidence`), zestawy publiczne pobrane | 130 testów w 6 modułach (biblioteka 97, `tools/check` 11, `tools/compare` 8, `tools/fetch` 5, `tools/fuzz` 6, `tools/evidence` 3), żaden nie zawiódł | 108 przyjętych, każde z testem, który przeszedł | K1–K9 spełnione; K5: 148,7 h rdzenia na kodzie biblioteki kandydata (kampanie 2026-12-12 na darwin/arm64 i 2026-12-13/14 na linux/arm64 i linux/amd64); K8 według ADR 0008 (zestaw właściciela 2026-12-15) |

## Wzorce Markdown korpusu (K2) i powtarzalność (K8)

`go test ./mdwriter -run TestWriteCorpus` zapisuje każdy dokument korpusu własnego z opcjami domyślnymi i porównuje
wynik ze wzorcem `<dokument>.md`, a raport strat zapisu ze wzorcem `<dokument>.write-losses.txt` (ten sam układ
wiersza co `*.losses.txt` czytnika); `-update` zapisuje wzorce od nowa, a zmianę przegląda się w różnicy commita.
Ten sam test zapisuje dokument dwa razy i wymaga tych samych bajtów. Stałość Markdown → `gomdgo` → HTML sprawdza
`tools/check` (niżej): dwa renderowania tego samego wyniku muszą dać te same bajty, na wzorcach korpusu własnego
(23 pliki, bez znalezisk) i na każdym dokumencie zestawów publicznych (`TestWrittenCorpus`).

## Zgodność wyjścia (K6): metoda

`go -C tools/check run . -root ../..` sprawdza wszystkie wzorce `.md` z `testdata/corpus`: węzły surowego HTML
(`raw-html`), adresy odnośników i obrazów ze schematem spoza `http`, `https`, `mailto`, `tel` (`scheme-not-allowed`;
adres względny jest dozwolony), błąd renderowania (`render-failed`) i dwa renderowania o różnych bajtach
(`render-unstable`). Kod wyjścia 1 przy pierwszym znalezisku.

Testy tego samego modułu (`go -C tools/check test .`) mierzą pisarza niezależnym czytnikiem:

- `TestRoundtrip` składa akapity z kawałków tekstu (litery, odstępy, interpunkcja i każdy znak składni Markdown)
  z każdym zestawem pogrubienia, kursywy i przekreślenia, jako akapit, nagłówek i tekst odnośnika: wszystkie pary
  kawałków i 100 000 dłuższych układów losowych ze stałym ziarnem. Dla każdego `gomdgo` musi odczytać jeden blok
  z tym samym tekstem i z tymi samymi wyróżnieniami liter; wyróżnienie wolno pominąć tylko ze zgłoszeniem;
- `TestListRoundtrip` (od części 6b, z opcją `SimplifyListLabels`, żeby każda pozycja była listą) składa losowe
  ciągi pozycji list ze stałym ziarnem: poziom, rodzaj, numer
  i znak po numerze każdej pozycji losowe, treść z tych samych kawałków, między pozycjami zwykłe akapity. `gomdgo`
  musi odczytać te same pozycje: głębokość, rodzaj, numer i tekst, w listach zwartych (luźna tylko tam, gdzie
  lista podrzędna numerowana nie zaczyna się od 1);
- `TestTableRoundtrip` (od części 6c) składa losowe tabele ze stałym ziarnem: do czterech kolumn i wierszy, treść
  komórek z tych samych kawałków z wyróżnieniami, podziałami wiersza i odnośnikami, których adres ma znak `|`.
  `gomdgo` musi odczytać jedną tabelę o tych samych wierszach i kolumnach, z tym samym tekstem każdej komórki
  i z tymi samymi adresami;
- `TestObjectRoundtrip` (od części 6d) składa losowe dokumenty ze stałym ziarnem z obrazami (tekst alternatywny ze
  znaków składni, nazwy części z odstępem, nawiasami i znakiem `|`) i przypisami o treści z akapitów i list.
  `gomdgo` z włączonymi przypisami musi odczytać te same obrazy, tyle odesłań, ile zapisano, i definicje z tym
  samym tekstem; wynik nie może mieć znalezisk kontroli;
- `TestWrittenCorpus` czyta każdy dokument z `testdata/` (korpus własny i pobrane zestawy publiczne), zapisuje go
  przez `mdwriter` i sprawdza wynik tak jak plik `.md`.

| Data | Commit | `TestRoundtrip` | Dokumenty zapisane | Ze znaleziskami | Straty zapisu (wpisy) |
|---|---|---|---|---|---|
| 2026-11-28 | etap 6a | 762 590 akapitów, 0 różnic | 3002 z 3036 plików `.docx` i `.docm` | 0 | `tab-replaced` 38 409, `field-result-used` 26 548, `not-written` 16 864, `formatting-dropped` 3475 (z tego `underline` 953, `superscript` 998, `highlight` 642, `shading` 393, `color` 340, `subscript` 221, `small-caps` 129, `italic` 8), `break-dropped` 557, `symbol-font` 295, `hidden-text-dropped` 88, `link-scheme-blocked` 73, `link-anchor-dropped` 43, `heading-level-limited` 24 |
| 2026-11-29 | etap 6b | 762 590 akapitów, 0 różnic; `TestListRoundtrip`: 20 000 dokumentów, 105 057 pozycji list, 0 różnic | 3002 z 3036 | 0 | jak wyżej oraz `list-nesting-inferred` 117 (`list-format-simplified`: 0 domyślnie, 271 z opcją `SimplifyListLabels`) |
| 2026-11-29 | etap 6c | jak wyżej; `TestTableRoundtrip`: 20 000 tabel, 125 540 komórek, 0 różnic | 3002 z 3036 | 0 | `tab-replaced` 38 409, `field-result-used` 26 548, `not-written` 7343, `formatting-dropped` 3475, `table-block-content` 2640, `break-dropped` 555, `table-merged-cells` 331, `symbol-font` 295, `table-nested` 180, `list-nesting-inferred` 114, `hidden-text-dropped` 88, `link-scheme-blocked` 73, `link-anchor-dropped` 43, `heading-level-limited` 17 |
| 2026-11-29 | etap 6d | jak wyżej; `TestObjectRoundtrip`: 20 000 dokumentów, 50 091 obrazów i przypisów, 0 różnic | 3002 z 3036 | 0 | `tab-replaced` 38 686, `field-result-used` 26 422, `formatting-dropped` 3753, `table-block-content` 2672, `content-control-flattened` 1699, `comment-dropped` 1233, `image-format-unsupported` 910, `tracked-change-resolved` 865, `text-box-flattened` 737, `header-footer-omitted` 685, `break-dropped` 556, `table-merged-cells` 333, `symbol-font` 302, `image-position-dropped` 261, `table-nested` 181, `list-nesting-inferred` 114, `hidden-text-dropped` 88, `link-scheme-blocked` 73, `link-anchor-dropped` 44, `ruby-text-dropped` 19, `heading-level-limited` 17, `image-omitted` 8 |
| 2026-11-29 | część 6f | jak wyżej | 3002 z 3036 | 0 | jak wyżej poza `symbol-font`: 54 zamiast 302, choć kod obejmuje teraz także znaki prywatne w tekście (zostają kroje spoza PAR-023 i znaki prywatne bez kroju symbolicznego) |
| 2026-11-29 | część 6g | jak wyżej; `TestListContinuationRoundtrip`: 20 000 dokumentów, 36 405 akapitów w pozycjach list, 0 różnic | 3002 z 3036 | 0 | jak wyżej; nowe `list-continuation-inferred` 417, `list-nesting-inferred` 122 zamiast 114 (lista zostaje otwarta po akapicie w pozycji) |
| 2026-11-30 | część 6h | jak wyżej; wzory przez `gomathgo` w trybie ścisłym (commit `35ed19a`): korpus własny 5 z 5, zestawy publiczne 1008 z 1008 wzorów z budową (z 1015; 7 bez budowy ma `math-dropped`), 20 000 wzorów losowych i każdy znak z zakresów testu bez odrzuceń (`TestMathCorpus`, `TestMathRandom`, `TestMathCharacters`) | 3002 z 3036 | 0 | jak wyżej; nowe `math-simplified` 12; dolar w tekście z ukośnikiem. Wynik czyta `gomdgo` v0.1.1, dla którego wzór jest zwykłym tekstem: odczyt wzorów przez `Config.Math` czeka na `gomdgo` v0.2.0 |
| 2026-12-18 | `0f13527` z przepiętym `tools/check` | `TestMathRoundtrip`: wynik czyta `gomdgo` v0.2.0 ze wzorami (`Config.Math`), a każdy wzór sprawdza `gomathgo` v0.1.0 w trybie ścisłym (znalezisko `math-rejected` w `tools/check`): korpus własny 5 wzorów w 5 dokumentach, zestawy publiczne 1008 wzorów w modelu i 992 odczytane (wzory stojące obok siebie `mdwriter` łączy w jeden, MD-021) w 74 dokumentach, znaki zapisu LaTeX zgodne w każdym dokumencie | 3002 z 3036 | 0 | jak wyżej |

## Pakiet: czy warstwa OPC i `Read` czytają korpus (etap 1)

`go test ./internal/opc -run TestOPCCorpus -v` i `go test ./docx -run TestReadCorpus -v` (po pobraniu zestawów; bez
nich testy sprawdzają korpus własny). Pierwszy otwiera każdy dokument, który `zipreader` czyta z opcjami warstwy
pakietu, czyta relacje pakietu i każdej części oraz treść każdej części do końca; drugi woła `docx.Read` na każdym
pliku. Surowe wyniki: `results/opc-corpus.tsv` (błędy i uwagi pakietu), `results/read-corpus.tsv` (błędy, odmiana
Strict, liczby strat pakietu według kodu); odtwarzane przez `-update-opc-corpus` i `-update-read-corpus`.

| Data | Commit | Pliki | Czytane jako archiwum | Pakiet otwarty w całości | `Read` bez błędu | w tym Strict | Straty pakietu (wpisy) |
|---|---|---|---|---|---|---|---|
| 2026-11-27 | etap 1 | 3126 | 3098 | 3096 | 3096 | 67 | `embedded-object-dropped` 828, `external-relationship` 140, `part-without-content-type` 40, `zip-relaxed` 26, `macros-dropped` 7 |

Dwa pakiety nieotwarte to pliki OpenDocument z rozszerzeniem `.docx` (`differences.md`). Największy dokument korpusu
(norma ECMA-376, część 4) ma 1842 wpisy, część o rozmiarze 61 MB i 112 MB treści łącznie; limity domyślne (10 000
wpisów, 256 MiB, 1 GiB) zostawiają zapas co najmniej czterokrotny.

## Treść: co czytnik przenosi, a co zgłasza (etap 2)

`go test ./docx -run TestReadCorpus -v` wypisuje liczbę bloków i najczęstsze straty treści w całym korpusie (wiersze
dziennika testu; do pliku wyników trafiają tylko straty pakietu, bo straty treści zmieniają się z każdym etapem).

| Data | Commit | `Read` bez błędu | Bloki (akapity) | `unsupported-element` | `unknown-element` | `alternate-content-fallback` |
|---|---|---|---|---|---|---|
| 2026-11-27 | etap 2 | 3092 z 3126 | 203 776 | 98 072 | 514 | 522 |
| 2026-11-27 | etap 3 | 3092 z 3126 | 203 776 | 23 441 | 514 | 522 |
| 2026-11-27 | etap 4 | 3092 z 3126 | 213 089 (akapity z komórkami: 375 082) | 19 770 | 1022 | 549 |
| 2026-11-27 | etap 5a | 3092 z 3126 | 213 089 (akapity z komórkami: 375 082) | 16 297 | 1022 | 553 |
| 2026-11-27 | etap 5b | 3092 z 3126 | 213 855 (akapity z komórkami i kontrolkami: 378 308) | 13 772 | 1022 | 583 |
| 2026-11-27 | etap 5c | 3092 z 3126 | 213 855 (jak wyżej; przypisy i komentarze osobno) | 9006 | 1022 | 583 |
| 2026-11-27 | etap 5d | 3092 z 3126 | 213 855 (oraz 3601 sekcji, 2553 części nagłówków i stopek, 646 przypisów, 1413 komentarzy) | 5862 | 1025 | 764 |
| 2026-11-28 | etap 5e | 3092 z 3126 | 213 856 (akapity z polami tekstowymi: 380 098; 3968 obrazów, 923 pola tekstowe) | 245 | 3 | 13 |
| 2026-11-28 | etap 5f | 3092 z 3126 | 213 856 (jak wyżej) | 33 | 3 | 13 |

Etap 3: 83 459 akapitów dostało numerację (najczęstsze formaty: `decimal` 21 435, `ordinalText` 10 524, `ordinal`
7028, `cardinalText` 7025, `decimalZero` 7005, `bullet` 5308, `lowerLetter` 3746; formaty słowne pochodzą z kilku
dużych plików testowych). `numbering-undefined` 14 razy, `number-format-approximated` 30 razy (raz na poziom
definicji). Etykiety są porównane z Wordem na dziesięciu dokumentach próbnych (`TestNumberingAgainstWord`,
`docx/testdata/probes/numbering`): poziomy, pominięte poziomy, wspólna definicja, nadpisania początku i poziomu,
`w:lvlRestart`, formaty, punktory, numeracja ze stylu, `w:numStyleLink`.

Etap 4: 9698 tabel (z zagnieżdżonymi) i 113 342 komórki, w tym 11 767 komórek scalających kolumny albo wiersze;
`w:hMerge` nie występuje w korpusie ani razu. Akapitów z numeracją jest teraz 86 967, bo liczone są też akapity
w komórkach. Liczby `unknown-element` i `alternate-content-fallback` wzrosły, bo czytnik dociera do treści komórek.
Etykiety numeracji dokumentów korpusu własnego są porównane z Wordem (`TestCorpusLabelsAgainstWord`: 21 dokumentów,
99 etykiet, wszystkie zgodne).

Najczęstsze elementy zgłaszane jako nieobsłużone po etapie 4 (wszystkie etap 5): `w:sectPr` 3599, `w:sdt` 2633,
`w:drawing`, komentarze, `w:ins` 1434, `w:del` 1148, `w:pict`, `w:footnoteReference`. Stan po etapie 3:
`w:tbl` 9313 (etap 4), `w:sectPr` 3599, `w:drawing` 1563, komentarze (`w:commentReference`, `w:commentRangeStart`,
`w:commentRangeEnd`) 3814, `w:sdt` 1264, `w:pict` 990, zmiany śledzone (`w:ins`, `w:del`, `w:rPrChange`, `w:pPrChange`)
1927, `w:footnoteReference` 521, `m:oMath` i `m:oMathPara` 512 (wszystkie etap 5).

Cztery dokumenty, które etap 1 przyjmował, czytnik treści odrzuca błędem: `differences.md`.
