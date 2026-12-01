# Różnice

## Treść: względem pandoc

Stan z 2026-12-01 (po części 7a, z poprawką pól ponad limit zagnieżdżenia i z `gozipgo` v0.2.0), pandoc 3.14; metoda po angielsku: `methodology.md`. Metoda i polecenia: `testing.md`, „Porównanie z pandoc (K3): metoda”;
surowe wyniki: `results/compare-pandoc.tsv` (korpus własny, 23 dokumenty) i `results/compare-pandoc-fetched.tsv`
(zestawy publiczne z `testdata/sources.json`, 3013 dokumentów, z których 2979 czytają oba programy). Różnice
jednego dokumentu pokazuje `go -C tools/compare run . -root ../.. -diff <dokument>` (dla zestawów publicznych
z `-set fetched`), wszystkie naraz `-diff all`.

| Zestaw | Bloki tekstu | Ten sam tekst | Ta sama struktura | Tabele zgodne |
|---|---|---|---|---|
| korpus własny, opcje zgodne z pandoc | 424 | 407 (95,99%) | 403 z 433 (93,07%) | 17 z 26 |
| korpus własny, opcje domyślne | 424 | 374 (88,21%) | 370 z 400 (92,50%) | 17 z 26 |
| zestawy publiczne, opcje zgodne z pandoc | 187 082 | 185 337 (99,07%) | 193 100 z 194 522 (99,27%) | 8851 z 9172 |
| zestawy publiczne, opcje domyślne | 187 114 | 109 482 (58,51%) | 117 442 z 118 667 (98,97%) | 8851 z 9172 |

O dwa bloki więcej niż w części 6h (185 335): w `apache-tika/testWORD_unclosedFields.docx` 70 pól otwartych jedno
w drugim bez końca przekracza limit 64 zagnieżdżonych pól (SAFE-005). Pierwsza wersja limitu (część 7a) pomijała
treść do końca dokumentu (jeden blok mniej); od 2026-12-01 pomijane są tylko znaczniki pól ponad limit, treść
zostaje i dokument ma te same trzy akapity co w pandoc (wcześniej jeden). Dokumentów,
których `godocxgo` nie przyjmuje, jest 34; pandoc daje wynik dla trzech z nich (`deep-table-cell.docx`:
zagnieżdżenie ponad limit głębokości, `unicode-path.docx`: pole ścieżki Unicode podaje inną nazwę niż nagłówek,
`tdf165348_broken_package.docx`: atrybut powtórzony w znaczniku, XML niepoprawny składniowo), pozostałych 31 nie czyta też pandoc (zaszyfrowane, ucięte,
wyniki fuzzerów). Surowego HTML w wyniku `godocxgo` nie ma; pandoc pisze go w 679 z 2979 dokumentów (3936 bloków,
w tym 2909 tabel, i 12 802 elementy w wierszu), na korpusie własnym w 17 z 23.

Oba progi K3 są spełnione na zestawach publicznych: struktura (95%) od części 6e, tekst (99%) od części 6h, w której
wzory dostały budowę i zapis LaTeX (pytanie 12). Wcześniejsze wyniki tekstu: 98,67% (część 6e), 98,84% po zapisaniu
znaków z czcionek symbolowych znakami Unicode (część 6f, PAR-023). Korpus własny jest mały i złożony z przypadków
trudnych, więc kilka różnic zamierzonych daje tam kilka procent.

Wzór liczy się w tekście bloku jako jeden znak (metoda w `testing.md`): zapisu LaTeX nie porównujemy znak po znaku.
Na zestawach publicznych `godocxgo` zapisuje 992 wzory, pandoc 526 w zapisie z dolarem albo w bloku `math`
(pozostałe stoją w tabelach, które pandoc zapisuje jako HTML, a wzór w nich jako MathML); 301 wzorów ma po obu
stronach identyczny zapis LaTeX po usunięciu białych znaków. W pozostałych, które
obejrzeliśmy, różni się zapis, nie treść: na przykład `godocxgo` oznacza tekst prosty (`\mathrm{Brightness=G}`),
a pandoc pisze go bez oznaczenia (`Brightness = G`). Różnic zapisu nie klasyfikujemy dalej; poprawność naszego
zapisu sprawdza `gomathgo` (`tools/check`), nie porównanie z pandoc.

Opcje domyślne zostawiają numery nagłówków i etykiety list bez odpowiednika w Markdown jako tekst (pytania 4 i 13);
pandoc je pomija, więc porównanie tekstu ma sens tylko przy `DropHeadingNumbers` i `SimplifyListLabels`. Niski
wynik opcji domyślnych na zestawach publicznych to głównie 20 dokumentów próbnych numeracji po 3500 pozycji.

### Różnice tekstu (zestawy publiczne, 1747 bloków bez pary)

Liczby z ostatniego wiersza `results/compare-pandoc-fetched.tsv`; podział jest przybliżony (po samych tekstach).

| Przyczyna | Bloki | `godocxgo` | pandoc | Kto ma rację |
|---|---|---|---|---|
| znak z czcionki symbolowej bez znanego odpowiednika (krój spoza PAR-023) | 1 | znak zastępczy U+FFFD albo znak z obszaru prywatnego i strata `symbol-font` | znak z obszaru prywatnego | nikt: znaku nie da się odczytać bez kroju; u nas jest zgłoszony |
| wzór tylko po jednej stronie albo w innym bloku | 44 | wzór wystawiony w akapicie z tekstem zostaje w akapicie jako `$$…$$` (MD-021); wzór w akapicie o stylu nagłówka jest nagłówkiem | pandoc zawsze pisze wzór wystawiony jako blok `math`, także w środku akapitu i w pozycji listy (akapit dzieli się wtedy na części), a wzór w nagłówku bywa pominięty | `godocxgo`: w Wordzie to jeden akapit |
| wersaliki z atrybutu `w:caps` | 301 | tekst wielkimi literami, tak jak pokazuje go Word (PAR-004) | tekst tak, jak zapisano w pliku | `godocxgo`: nagłówek „DZIAŁ II” w ustawie czyta się wersalikami |
| nagłówek poziomu 7 do 9 | 140 | nagłówek poziomu 6 i `heading-level-limited` | wiersz z siedmioma i więcej znakami `#`, który CommonMark czyta jako zwykły tekst | `godocxgo` |
| wyróżnienie, którego ogranicznik stoi przy odstępie | 320 | ogranicznik przeniesiony do litery (MD-006) | `*basis *< 0`: gwiazdki zostają w tekście | `godocxgo` |
| inne znaki niż litery: odstęp na końcu `w:t` bez `xml:space="preserve"`, połączenie akapitów po usuniętym znaku akapitu, pole wyboru, inny znak Unicode dla tego samego symbolu | 68 | odstęp pominięty (17.3.3.31), akapity połączone bez odstępu (tak robi Word), znak ☒ albo ☐ pola formularza; symbol według tabel Unicode (PAR-023): znak ✓ z Wingdings to U+2713, © z kroju Symbol to U+00A9 | odstęp zostaje albo jest dodany, pole wyboru pominięte; dla kilkunastu symboli inny znak (✔ U+2714, □ zamiast 🞏) albo znak z obszaru prywatnego (U+F6D9 dla ©) | `godocxgo`; w symbolach trzymamy się opublikowanego odwzorowania Unicode |
| blok tylko w `godocxgo` | 800 | tekst pól tekstowych i kształtów, tekst zastępczy kontrolek treści, akapity o stylu „Title” poza pierwszym, akapity ze wzorem | pominięte (pola tekstowe, tekst zastępczy) albo zapisane inaczej (wzory) | `godocxgo`, poza wzorami |
| blok tylko w pandoc | 233 | tekst ukryty pominięty z `hidden-text-dropped`; wiersz tabeli usunięty zmianą śledzoną pominięty | tekst ukryty zapisany; pozostałości znaczników (`**`, `###########`) jako osobne akapity | `godocxgo` |

W korpusie własnym (17 bloków): znak Wingdings w `05-polish-names` (✓ U+2713 u nas, ✔ U+2714 w pandoc), pole wyboru starszego typu w `03-form`, tekst
ukryty i wersaliki w `06-hard`, wzór w `06-hard`.

### Różnice struktury (zestawy publiczne, 1088 bloków o tym samym tekście)

Liczone z wyniku `-set fetched -diff all` (wpisy `structure`).

| Przypadek | Bloki | `godocxgo` | pandoc | Uzasadnienie |
|---|---|---|---|---|
| akapit bez numeru w pozycji listy u nas, poza listą w pandoc | 189 | akapit wcięty co najmniej jak tekst pozycji (z tolerancją 5 pt) albo głębiej, po którym lista idzie dalej, jest dalszym ciągiem pozycji (MD-020, uwaga `list-continuation-inferred`) | w zmierzonych dokumentach pandoc wciąga akapit tylko przy wcięciu identycznym z pozycją (obserwacja wyniku) | `godocxgo`: akapity z myślnikiem wcięte głębiej niż punkt i akapity przesunięte o 1 do 3 pt wyglądają w Wordzie jak część punktu |
| akapit bez numeru poza listą u nas, w pozycji listy w pandoc | 76 | akapit po ostatniej pozycji listy zostaje zwykłym akapitem, bo lista po nim nie idzie dalej (MD-020) | akapit o tym samym wcięciu co pozycja jest jej częścią także po ostatniej pozycji | nierozstrzygalne z pliku: w dokumentach, których cały tekst jest wcięty, pandoc wciąga do ostatniego punktu dalszą treść rozdziału; zostajemy przy ostrożnej regule |
| inna głębokość albo rodzaj pozycji listy | 381 | zagnieżdżenie z poziomu numeracji, a przy osobnych numeracjach z wcięcia etykiety (LST-010, MD-013) | listy o osobnych numeracjach zapisane płasko, jedna pod drugą | `godocxgo`: tak wygląda dokument w Wordzie (style „List Number 2”, pytanie 11) |
| nagłówek u nas, akapit w pandoc | 285 | nagłówek z poziomu konspektu `w:outlineLvl` stylu albo akapitu (PAR-006) | nagłówek tylko dla stylów o nazwie „heading N” | `godocxgo`: Word pokazuje te akapity w konspekcie |
| nagłówek u nas, pozycja listy w pandoc | 128 | nagłówek numerowany jest nagłówkiem (MD-002) | pozycja listy numerowanej | `godocxgo` |
| akapit u nas, nagłówek w pandoc | 27 | tytuł spisu treści („Contents”, „Spis treści”): styl „TOC Heading” ma `w:outlineLvl` równe 9, czyli tekst podstawowy | nagłówek poziomu 1 | `godocxgo`: Word nie pokazuje tytułu spisu treści w konspekcie ani w samym spisie |

W korpusie własnym (21 bloków w trzech wydaniach `01-procedure`): listy ze stylów „List Number 2” i „List Bullet 2”,
które pandoc zapisuje płasko.

### Tabele (zestawy publiczne: 321 z 9172 o innym kształcie)

| Przypadek | `godocxgo` | pandoc | Uzasadnienie |
|---|---|---|---|
| tabela bez wiersza nagłówka | pierwszy wiersz jest nagłówkiem (MD-014) | pusty wiersz nagłówka nad tabelą | pytanie otwarte 15; porównanie nie liczy pustego wiersza nagłówka, więc ta różnica nie obniża wyniku |
| komórki scalone | siatka z pustymi komórkami w miejscu scalenia i `table-merged-cells` | tabela HTML ze `colspan`; porównanie liczy w niej komórki, nie kolumny siatki | różnica zapisu, nie treści |
| wiersz usunięty zmianą śledzoną | pominięty (MD-018) | pusty wiersz | `godocxgo`: tak wygląda tabela po przyjęciu zmian |
| tabela w komórce tabeli | treść w komórce i `table-nested` | osobna tabela HTML | różnica zapisu |

### Pozostałe różnice zapisu, które porównanie wyrównuje

| Przypadek | `godocxgo` | pandoc |
|---|---|---|
| akapity o stylach „Title”, „Subtitle”, „Author”, „Date”, „Abstract” | zwykłe akapity w miejscu wystąpienia | metadane dokumentu, których zapis `gfm` bez szablonu nie pokazuje; porównanie dopisuje je szablonem `tools/compare/metadata.gfm` |
| wiersz spisu treści | tekst z zapisanego wyniku pola | odnośnik w odnośniku, który CommonMark czyta jako tekst z nawiasami; porównanie zdejmuje nawiasy |
| obraz | `![tekst alternatywny](adres)` | znacznik `<img>` z wymiarami; tekst alternatywny nie wchodzi do porównania |
| przypis końcowy | etykieta `[^e1]`, osobna numeracja | wspólna numeracja z przypisami dolnymi |
| podkreślenie, indeks górny i dolny, kapitaliki, tło | pominięte z `formatting-dropped` | surowy HTML (`<u>`, `<sup>`, `<span>`), którego wynik `godocxgo` nie może zawierać (K6) |
| inicjał akapitu | jeden akapit razem z następnym (MD-019) | tak samo |

## Archiwum ZIP: względem Worda i `archive/zip`

Stan z 2026-11-27, `gozipgo` v0.1.1-0.20261127114746-1469779effaf, 3126 dokumentów z `testdata/` (23 własne i 3103
pobrane według `testdata/sources.json`). Pomiar: `go test ./internal/opc -run TestZipCorpus -v`; surowy wynik
z numerem wpisu i przesunięciem błędu: `results/zip-corpus.tsv`. Warstwa OPC włącza `AllowVersionHostByte`
i `AllowUnusedZip64` (ADR 0003, pkt 6).

Czytane dzięki opcjom (prawdziwe dokumenty LibreOffice; tryb ścisły je odrzuca):

| Dokument | Kod w trybie ścisłym | Przyczyna |
|---|---|---|
| `libreoffice/ooxmlexport/symbol_chicago_list.docx` | `unsupported-version` (wpis 8) | „wersja wymagana” 788: w starszym bajcie numer systemu |
| `libreoffice/ooxmlimport/tdf101627.docx` | `unsupported-version` (wpis 8) | jak wyżej |
| `libreoffice/ooxmlexport/fdo70812.docx` | `zip64-inconsistent` (wpis 0) | puste pole ZIP64 w nagłówku lokalnym obok zwykłych rozmiarów |
| `libreoffice/ooxmlexport/tdf128245.docx` | `zip64-inconsistent` (wpis 0) | jak wyżej |

Odrzucane, choć `archive/zip` je otwiera (pliki celowo uszkodzone; zostają odrzucone):

| Dokument | Kod | Przyczyna |
|---|---|---|
| `apache-poi/unicode-path.docx` | `name-unicode-path` (wpis 4) | pole ścieżki Unicode podaje inną nazwę niż nagłówek: dwie nazwy jednego wpisu |
| `apache-poi/clusterfuzz-testcase-minimized-POIXWPFFuzzer-6733884933668864.docx` | `zip-local-header-mismatch` (wpis 13) | próbka z fuzzera; `archive/zip` otwiera archiwum, ale nie czyta wszystkich wpisów |

Odrzucane także przez `archive/zip` (26 plików):

| Grupa | Liczba | Kod |
|---|---|---|
| dokumenty zaszyfrowane hasłem (kontener OLE, nie ZIP): 2 z `apache-poi`, 3 z `apache-tika`, 4 z `libreoffice`, 2 z `open-xml-sdk` | 11 | `zip-no-directory-end` |
| pliki ucięte i inne nie-ZIP (`truncated62886.docx`, `testWORD_truncated.docx`, `…hello_world.docm`) | 3 | `zip-no-directory-end` |
| próbki z fuzzerów `apache-poi` (`clusterfuzz-*`, `crash-*`) | 12 | `zip-no-directory-end` (6), `zip-directory-out-of-bounds` (5), `zip-trailing-data` (1) |

## Pakiet: dokumenty czytane jako archiwum, których `Read` nie przyjmuje

Stan z 2026-11-27 (`results/read-corpus.tsv`). Z 3098 dokumentów czytanych jako archiwum `Read` nie przyjmuje dwóch:

| Dokument | Kod | Przyczyna |
|---|---|---|
| `libreoffice/ooxmlexport/tdf171025_pageAfter.docx` | `opc-no-content-types` | plik OpenDocument (ma `mimetype` i `content.xml`) z rozszerzeniem `.docx` |
| `libreoffice/ooxmlexport/tdf171038_pageAfter.docx` | `opc-no-content-types` | jak wyżej |

Dwanaście plików, które w pomiarze archiwum dawały `zip-no-directory-end`, bo są kontenerami OLE (11 dokumentów
zaszyfrowanych hasłem i jeden plik w formacie `.doc`), `Read` zgłasza teraz kodem `opc-compound-file`.

Przyjmowane z uwagą, choć norma tego nie przewiduje: 33 dokumenty mają wpisy bez typu zawartości (pozostałości edytorów
`document.xml~`, `.DS_Store`, katalog `[trash]`, obrazy bez wpisu `Default`); każdy taki wpis to
`part-without-content-type`, a wpis zostaje dostępny, bo może na niego wskazywać relacja.

## Treść: dokumenty odrzucane przy czytaniu części głównej

Stan z 2026-11-27 (`results/read-corpus.tsv`). Wszystkie cztery to pliki testowe zbudowane po to, żeby sprawdzić
zachowanie programu wobec złego wejścia:

| Dokument | Kod | Przyczyna |
|---|---|---|
| `apache-poi/ExternalEntityInText.docx` | `opc-doctype` | część główna z deklaracją DOCTYPE i encją zewnętrzną (próba XXE) |
| `apache-poi/deep-table-cell.docx` | `limit-depth` | tabele zagnieżdżone głębiej, niż pozwala limit czytnika XML |
| `libreoffice/ooxmlimport/math-malformed_xml.docx` | `wfc-element-type-match` | część główna nie jest poprawnym XML (LibreOffice otwiera ją w trybie naprawy) |
| `libreoffice/ooxmlimport/tdf165348_broken_package.docx` | `wfc-unique-att-spec` | atrybut powtórzony w znaczniku; jak wyżej |

Naprawiania uszkodzonych dokumentów nie ma w zakresie: błąd ma stały kod, część i miejsce.

## Numeracja: względem Worda i ECMA-376

Stan z 2026-11-27 (etap 3). ECMA-376 opisuje definicje numeracji, ale nie każdy przypadek liczenia; tam wzorcem jest
Word dla macOS 16.109.3 jako czarna skrzynka (`TestNumberingAgainstWord`, dziesięć dokumentów próbnych, wszystkie
etykiety zgodne; `TestCorpusLabelsAgainstWord`, 21 dokumentów korpusu własnego, 99 etykiet, wszystkie zgodne).

| Przypadek | Co robi `godocxgo` | Skąd |
|---|---|---|
| dwie numeracje `w:num` tej samej definicji | liczą dalej razem (1, 2, 3, 4), nie od nowa | Word; próba `shared-definition` |
| `w:startOverride` | początek stosowany raz, przy pierwszym akapicie numeracji na tym poziomie; potem numeracja liczy dalej wspólnym licznikiem definicji | Word; próba `start-override` |
| pierwszy akapit na poziomie głębszym, gdy poziom wyższy nie miał akapitu | poziom wyższy zaczyna się wartością początkową i jest zużyty: po „1.1.” akapit poziomu wyższego ma „2.” | Word; próba `skipped-levels` |
| definicja z `w:numStyleLink` | poziomy z definicji wskazanej przez styl, liczniki własne | Word; próba `style-link` |
| `w:start` pominięty | zero | ECMA-376 i Word; próba `formats` |
| formaty słowne i porządkowe (`ordinal`, `cardinalText`, `ordinalText`), pisma inne niż łacińskie | cyfry arabskie i `number-format-approximated`; Word pisze je w języku dokumentu | ograniczenie; LST-009 |
| akapity numerowane w treści jeszcze nieczytanej (pola tekstowe, przypisy) | nie są liczone, więc numery kolejnych akapitów tej samej listy mogą być niższe niż w Wordzie; element nadrzędny jest zgłoszony jako `unsupported-element`. Akapity w komórkach tabel są liczone od etapu 4 | ograniczenie do etapu 5 |
| listy zbudowane stylami „List Number 2”, „List Bullet 3” | każdy styl to osobna numeracja na poziomie 0; zagnieżdżenie widać w Wordzie tylko po wcięciu, którego model nie niesie | pytanie otwarte 11 |

## Tabele: względem Worda i ECMA-376

Stan z 2026-11-27 (etap 4).

| Przypadek | Co robi `godocxgo` | Uzasadnienie |
|---|---|---|
| formatowanie ze stylu tabeli (pogrubiony pierwszy wiersz, paski) | nie jest stosowane do tekstu komórek; nagłówek tabeli model podaje tylko wtedy, gdy wiersz ma `w:tblHeader` | formatowanie warunkowe stylu tabeli to wygląd (TBL-005); pogrubienie nadane bezpośrednio w komórce przechodzi |
| `w:vMerge` bez początku nad sobą albo o innej szerokości niż komórka wyżej | komórka sama zaczyna scalenie | plik niespójny; ECMA-376 tego nie rozstrzyga, treść zostaje w modelu |
| `w:hMerge` (scalenie poziome dawnego rodzaju) | zgłaszane jako `unsupported-element`, komórki zostają osobno | w korpusie (3126 dokumentów) nie występuje ani razu |
| komórka przedłużająca scalenie pionowe | zostaje w wierszu z `MergedAbove` i swoją treścią (zwykle pusty akapit) | bez cichej straty: plik może trzymać w niej tekst, którego Word nie pokazuje |
| kontrolka treści albo zmiana śledzona wokół wierszy lub komórek | zgłaszane, wiersze w środku nie trafiają do modelu | ograniczenie do etapu 5 |

## Zmiany śledzone

Stan z 2026-11-27 (część 5a).

| Przypadek | Co robi `godocxgo` | Uzasadnienie |
|---|---|---|
| tekst akapitu przy zmianach śledzonych | `Paragraph.Text` to wersja po przyjęciu zmian; model niesie też treść usuniętą jako `Change` | odbiorca przenosi dokument w stanie docelowym, ale autor musi móc zobaczyć, że zmiany nie były przyjęte |
| akapit z usuniętym znakiem akapitu | zostaje osobnym akapitem z `Mark`; po przyjęciu zmian Word łączy go z następnym | model opisuje plik; łączenie należy do pisarza albo odbiorcy |
| numeracja akapitów usuniętych | akapit usunięty w całości nadal zwiększa licznik listy | tak pokazuje Word z widocznymi zmianami; widok „po przyjęciu” policzyłby inaczej |
| zmiana właściwości (`w:rPrChange` i pokrewne) | obowiązują właściwości bieżące, poprzednie zgłoszone jako `property-change-dropped` | poprzednie formatowanie to historia, nie treść |
| `w:ins` i `w:del` na poziomie bloku (wokół akapitów w kontrolce treści albo `customXml`) | zgłaszane jako `unsupported-element` | w korpusie nie występują |

## Kontrolki treści

Stan z 2026-11-27 (część 5b).

| Przypadek | Co robi `godocxgo` | Uzasadnienie |
|---|---|---|
| `w14:checkbox`, `w15:repeatingSection` w przestrzeniach oznaczonych w pliku jako pomijalne | czytane | pomijalność dotyczy tego, czego program nie rozumie (ECMA-376 część 3); bez tego pole wyboru i wiersze powtarzane formularza byłyby zwykłym tekstem |
| tekst zastępczy pustej kontrolki („Kliknij, aby wprowadzić tekst”) | jest w modelu i w `Paragraph.Text`, kontrolka ma `Placeholder` | tak pokazuje Word; odbiorca formularzy odróżnia wartość od podpowiedzi po znaczniku |
| pole wyboru | stan w `Checked`; znak ☒ albo ☐ zostaje też w treści | treść opisuje to, co widać; stan nie zależy od kroju znaku |
| kontrolka wokół wierszy albo komórki | nie jest osobnym blokiem: wiersze zostają w tabeli z odesłaniem do kontrolki | tabela zachowuje siatkę; sekcja powtarzana to wiersze o wspólnej kontrolce |
| `w:customXml` | przezroczysty, nazwa elementu danych pominięta | mechanizm wycofany z Worda; treść zostaje |

## Przypisy i komentarze

Stan z 2026-11-27 (część 5c).

| Przypadek | Co robi `godocxgo` | Uzasadnienie |
|---|---|---|
| numer przypisu | numer kolejny odsyłacza w dokumencie, od 1, osobno dla przypisów dolnych i końcowych | format numeru, numer początkowy i wznawianie co sekcję albo stronę to ustawienia układu (`w:footnotePr`); model podaje kolejność |
| drugi odsyłacz do tego samego przypisu | dostaje własny, kolejny numer | plik odsyła dwa razy; Word numeruje odsyłacze, nie przypisy |
| przypisy linii oddzielającej | pomijane bez zgłoszenia | układ strony, nie treść |
| straty w przypisach i komentarzach | w raporcie po stratach części głównej, z nazwą swojej części | kolejność raportu jest stała (LOSS-004) |
| odpowiedzi na komentarze i stan „rozwiązany” | nie są czytane: odpowiedź jest zwykłym komentarzem bez powiązania | powiązania trzyma część rozszerzeń Worda (`commentsExtended.xml`); do części 5f razem z listą części nieczytanych |
| znacznik zakładki albo komentarza po ostatnim akapicie części | nie trafia do modelu | nie ma akapitu, do którego mógłby należeć; nie niesie treści |

## Sekcje, nagłówki i stopki

Stan z 2026-11-27 (część 5d).

| Przypadek | Co robi `godocxgo` | Uzasadnienie |
|---|---|---|
| sekcja bez własnego nagłówka | `Headers` puste; Word używa nagłówka poprzedniej sekcji | model opisuje plik; dziedziczenie jest jedną pętlą po stronie pisarza albo odbiorcy |
| nagłówki stron parzystych | są w modelu, gdy sekcja je wskazuje, niezależnie od ustawienia dokumentu, które je włącza (`w:evenAndOddHeaders` w części ustawień) | części ustawień czytnik nie czyta; treść nie ginie |
| układ strony (rozmiar, marginesy, kolumny, orientacja) | pomijany bez zgłoszenia | wygląd; przeniesienie to nowe wydanie dokumentu (ADR 0001) |
| numeracja w nagłówkach i stopkach | akapity numerowane w nagłówku zwiększają liczniki w chwili, gdy czytnik dociera do sekcji, która go wskazuje | rzadkie; Word liczy je osobno na każdej stronie |
| pola `PAGE` i `NUMPAGES` w stopce | pole z zapisanym wynikiem, jak każde inne | wynik zależy od strony; pisarz zdecyduje, co z nim zrobić |

## Obrazy, rysunki i wzory

Stan z 2026-11-28 (część 5e).

| Przypadek | Co robi `godocxgo` | Uzasadnienie |
|---|---|---|
| rozmiar i położenie obrazu | pomijane; model mówi tylko, czy obraz stoi w wierszu, czy jest zakotwiczony | wygląd; Markdown nie ma rozmiaru obrazu |
| obraz z wersją SVG (rozszerzenie `asvg:svgBlip`) | w modelu jest obraz rastrowy wskazany przez `a:blip`; wersja SVG nie jest wskazywana | rozszerzenie spoza ECMA-376; obraz rastrowy jest zawsze obok |
| format obrazu (EMF, WMF, TIFF) | zasób wydawany bez zmiany, z typem z pakietu | czytnik nie dekoduje obrazów; o tym, czy format nadaje się do wyniku, decyduje pisarz (`image-format-unsupported`, etap 6) |
| grupa kształtów | obrazy i pola tekstowe grupy trafiają do akapitu po kolei; grupa nie jest węzłem | układ w grupie to wygląd |
| kształt z tekstem, który w Wordzie jest etykietą na rysunku (schemat blokowy) | każde pole tekstowe osobno, w kolejności zapisu; strzałki i linie zgłoszone jako `drawing-dropped` | schemat jako całość nie ma odpowiednika w modelu; tekst nie ginie |
| znak wodny i napis WordArt (`v:textpath`) | `drawing-dropped` | napis jest atrybutem kształtu, nie treścią dokumentu |
| pole tekstowe w numeracji | akapity pola liczą się w numeracji w chwili, gdy czytnik dociera do kotwicy | rzadkie; nie porównane z Wordem (dokumenty próbne numeracji nie mają pól tekstowych) |
| tekst w kształcie zapisany jako DrawingML (`a:txBody` w kanwie zablokowanej) | `drawing-dropped shape` | to nie jest treść WordprocessingML, tylko tekst rysunku; strata jest zgłoszona z miejscem |
| wzór | budowa wzoru w modelu (`Math.Nodes`) i zapis LaTeX (`Math.LaTeX`); w tekście akapitu znak U+FFFC. Wzór z elementem, którego czytnik nie zna (odesłanie do przypisu albo komentarza w przebiegu wzoru), zostaje znakami ze stratą `math-dropped`: 7 z 1015 wzorów zestawów publicznych | odesłania we wzorze nie ma dokąd przenieść bez zmiany wzoru; odbiorca dostaje zgłoszenie z miejscem |
| wygląd wzoru | pomijane bez zgłoszenia: odstępy, łamanie i wyrównanie wzoru, rozmiar argumentu, właściwości znaków sterujących (`m:ctrlPr`), kolor i krój przebiegu wzoru | to wygląd; zapis LaTeX oddaje budowę i znaki |
| ramka wzoru narysowana tylko z niektórych stron albo ze skreśleniem innym niż ukośne | pełna ramka `\boxed` i `math-simplified` (12 na zestawach publicznych) | podzbiór LaTeX-a przyjmowany przez `gomathgo` nie ma ramki częściowej |
| podgląd obiektu osadzonego | obraz podglądu w modelu (`Image.Object`), obiekt zgłoszony na poziomie pakietu | obiekt OLE nie jest treścią do przeniesienia; podgląd jest tym, co widzi czytelnik |
| wybór gałęzi w `mc:AlternateContent` | gałąź z kształtem Worda 2010 jest czytana wprost, bez uwagi; wewnątrz rysunku gałąź zastępcza brana bez uwagi | po obu stronach jest ta sama treść; uwaga przy każdym polu tekstowym była szumem (764 → 13 w korpusie) |

## Pola formularzy, pola zagnieżdżone i elementy rzadkie

Stan z 2026-11-28 (część 5f).

| Przypadek | Co robi `godocxgo` | Uzasadnienie |
|---|---|---|
| pole w instrukcji innego pola (`IF { MERGEFIELD x } = …`) | w modelu jest pole zewnętrzne; w jego instrukcji stoi zapisany wynik pola wewnętrznego, a instrukcja pola wewnętrznego przepada | tak instrukcję widzi Word po przeliczeniu; pole wewnętrzne nie jest treścią dokumentu |
| wartość pola formularza | pole tekstowe: wynik pola; pole wyboru i lista: stan w `Field.Form` | tak przechowuje je plik |
| scalenie poziome starszego typu `w:hMerge` | komórki zostają osobne, zgłoszenie `unsupported-element` | zapis sprzed `w:gridSpan`; dwa wystąpienia w korpusie |
| treść dołączona `w:altChunk` (HTML, RTF, inny dokument) | `unsupported-element`; część z treścią nie jest czytana | Word zastępuje ją treścią przy pierwszym zapisie; czytanie HTML albo RTF to inny format |
| elementy bieżącej daty i numeru strony (`w:dayLong`, `w:pgNum`) | `field-without-result`, nic w modelu | plik nie zapisuje wartości |
| część pakietu nieznanego typu | `part-not-read`; części znane a nieczytane bez wpisu | pytanie otwarte 8: pełny raport byłby szumem w każdym dokumencie |
| odpowiedzi i stan komentarzy (`commentsExtended`) | nieczytane, bez wpisu | rozszerzenie Worda; komentarze są w modelu jako lista płaska |
