# Różnice

## Treść: względem pandoc

Każda różnica tekstu albo struktury między `godocxgo` a pandoc na korpusie ma wpis: dokument, blok, oba wyniki, co mówi
ECMA-376 albo co widać w Wordzie, kto ma rację.

| Dokument / blok | `godocxgo` | pandoc | Uzasadnienie |
|---|---|---|---|
| — | — | — | jeszcze bez kodu |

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
| wzór | znaki wzoru w `Math.Text` (ułamek `a/b` daje „ab”), w tekście akapitu znak U+FFFC i strata `math-dropped`; pandoc zapisuje wzór w LaTeX | przekład Office Math na zapis wzorów w Markdown to pytanie otwarte 12; do tego czasu odbiorca dostaje zgłoszenie z miejscem |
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
