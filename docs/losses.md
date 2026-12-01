# Katalog kodów strat

Każdy element dokumentu, którego biblioteka nie przenosi do modelu albo do Markdown bez zmiany znaczenia, trafia do
raportu strat jako wpis ze **stałym kodem** z tej listy, miejscem (część pakietu i ścieżka bloku) i szczegółem
(nazwa elementu albo wartość). Kod nie zmienia znaczenia po przyjęciu; komunikat po angielsku jest tylko opisem, tłumaczy
go wywołujący według kodu. Wymagania: `../requirements/losses.md`.

Status: **szkic** z etapu 0 (2026-11-27). Kod przyjmuje etap, który wprowadza jego zgłaszanie; do tego czasu lista może
się zmieniać. Inwentarz elementów (`../requirements/inventory.tsv`) wolno wiązać tylko z kodami z tej listy
(`TestElementInventory`).

Waga: **strata** (treść albo znaczenie nie przeszły), **uproszczenie** (treść przeszła, wygląd albo struktura nie),
**uwaga** (nic nie zginęło, ale autor powinien wiedzieć).

## Pakiet

| Kod | Waga | Kiedy |
|---|---|---|
| `zip-relaxed` | uwaga | archiwum przeczytane dzięki opcji poluzowania `gozipgo` (ADR 0003, pkt 6); szczegół: nazwa opcji i wpis |
| `part-without-content-type` | uwaga | wpis archiwum bez typu zawartości w `[Content_Types].xml` (pozostałość edytora, obraz bez wpisu `Default`) |
| `macros-dropped` | strata | pakiet ma projekt VBA (`vbaProject.bin`); makra nie są przenoszone |
| `embedded-object-dropped` | strata | obiekt OLE albo osadzony pakiet (arkusz, inny dokument); przechodzi najwyżej obraz zastępczy |
| `external-relationship` | uwaga | relacja z celem zewnętrznym (obraz, szablon, dane); nigdy nie jest pobierana |
| `part-not-read` | uwaga | część pakietu o typie zawartości, którego biblioteka nie zna (podpis cyfrowy, rozszerzenie programu); części znane a nieczytane (motyw, ustawienia, kroje, dane własne XML i inne z listy w PKG-012) nie dają wpisu; szczegół: typ zawartości |

## Treść ogólnie

| Kod | Waga | Kiedy |
|---|---|---|
| `unknown-element` | strata | element spoza inwentarza (rozszerzenie producenta, nowsza wersja formatu); szczegół: nazwa z przestrzenią nazw |
| `unsupported-element` | strata | element z inwentarza, którego treść nie jest przenoszona; szczegół: nazwa; także wartość spoza zakresu, którą czytnik pomija: scalenie ponad 1024 kolumny (TBL-007), pole złożone zagnieżdżone głębiej niż 64 (SAFE-005) |
| `reference-missing` | strata | tekst odsyła do przypisu albo komentarza, którego plik nie ma; szczegół: rodzaj i identyfikator |
| `relationship-missing` | strata | element wskazuje relację, której część nie ma (odnośnik, obraz); szczegół: identyfikator relacji |
| `alternate-content-fallback` | uwaga | z `mc:AlternateContent` wzięto gałąź zastępczą (poza rysunkiem; gałąź z kształtem, grupą albo kanwą Worda 2010 jest czytana wprost) |

## Akapity i tekst

| Kod | Waga | Kiedy |
|---|---|---|
| `formatting-dropped` | uproszczenie | formatowanie znaków bez odpowiednika w Markdown, raz na akapit; szczegół: lista z `underline`, `highlight`, `superscript`, `subscript`, `small-caps`, `color` i `shading` (kolor tekstu albo tła tylko wtedy, gdy ma go część tekstu akapitu, MD-007) oraz `bold`, `italic`, `strikethrough`, gdy reguły ograniczników nie pozwalają zapisać wyróżnienia w środku wyrazu (MD-006). Kroje, rozmiary, wyrównanie i wcięcia to wygląd pomijany bez wpisu (PAR-020, PAR-021) |
| `heading-number-dropped` | uproszczenie | numer nagłówka z numeracji automatycznej pominięty na życzenie (`Options.DropHeadingNumbers`; domyślnie numer jest zapisany jako tekst); szczegół: numer |
| `heading-level-limited` | uproszczenie | nagłówek poziomu 7 do 9 zapisany na poziomie 6, najgłębszym w Markdown; szczegół: poziom |
| `field-result-used` | uwaga | pole (spis treści, odsyłacz, numer strony, data) zapisane jako wynik z pliku, bez przeliczenia; raz na pole, w miejscu jego początku, bez pól w wyniku innego pola; szczegół: rodzaj pola (`TOC`, `REF`, `PAGE`) |
| `field-without-result` | strata | wartość wyliczana przez program bez zapisanego wyniku: element bieżącej daty albo numeru strony (`w:dayLong`, `w:pgNum` i pokrewne); szczegół: nazwa elementu |
| `tab-replaced` | uproszczenie | tabulator zastąpiony odstępem; raz na akapit |
| `break-dropped` | uproszczenie | podział strony albo kolumny zapisany jako podział wiersza (na końcu akapitu pominięty), podział wiersza w nagłówku zapisany jako odstęp; raz na akapit i rodzaj; szczegół: `page`, `column`, `line in heading` |
| `hidden-text-dropped` | strata | tekst oznaczony jako ukryty nie trafił do Markdown (jest w modelu); raz na akapit |
| `symbol-font` | strata | znak z kroju symbolicznego bez znanego odpowiednika w Unicode (krój spoza PAR-023 albo znak bez odpowiednika): `w:sym` zapisany jako U+FFFD, szczegół: krój i kod znaku; znak z obszaru prywatnego w tekście zapisany bez zmiany, szczegół: kod znaku, raz na akapit i znak |
| `link-scheme-blocked` | strata | odnośnik ze schematem spoza listy dozwolonych; zostaje sam tekst; szczegół: adres |
| `link-too-long` | strata | odnośnik z adresem dłuższym niż 8192 bajty; zostaje sam tekst; szczegół: długość adresu (MD-022) |
| `link-anchor-dropped` | uproszczenie | odnośnik do zakładki w dokumencie zapisany jako sam tekst, bo Markdown nie ma kotwic; odnośniki w wyniku pola (spis treści, odsyłacz) nie dają wpisu; szczegół: nazwa zakładki |
| `property-change-dropped` | uwaga | zmiana śledzona formatowania albo układu: zapis właściwości sprzed zmiany nie jest przenoszony, obowiązują właściwości bieżące; szczegół: nazwa elementu (`w:rPrChange`, `w:pPrChange`, `w:tblPrChange` i pokrewne) |
| `tracked-change-resolved` | uwaga | akapit ze zmianami śledzonymi zapisany tak, jak brzmi po przyjęciu wszystkich zmian (wstawienia zostają, usunięcia znikają, akapit z usuniętym znakiem końca łączy się z następnym); raz na akapit i raz na tabelę z wierszem objętym zmianą |
| `comment-dropped` | strata | komentarz recenzenta nie trafił do Markdown (jest w modelu); raz na komentarz, w miejscu jego zakotwiczenia |

## Listy

| Kod | Waga | Kiedy |
|---|---|---|
| `numbering-undefined` | strata | akapit wskazuje numerację albo poziom, których definicji nie ma w pliku; akapit zostaje bez numeru; szczegół: identyfikator numeracji i poziom |
| `number-format-approximated` | uproszczenie | format numeru, którego czytnik nie wytwarza (słownie, liczebniki porządkowe, pisma inne niż łacińskie); etykieta zapisana cyframi arabskimi; raz na poziom definicji; szczegół: nazwa formatu; także tekst etykiety poziomu dłuższy niż 255 bajtów, ucięty do tej długości (LST-011) |
| `list-format-simplified` | uproszczenie | etykieta pozycji listy, której Markdown nie pokaże (litery, cyfry rzymskie, numer wielopoziomowy „2.1”, tekst przy numerze), zapisana na życzenie (`Options.SimplifyListLabels`) jako pozycja listy numerowanej z samym numerem; domyślnie etykieta zostaje tekstem i wpisu nie ma; raz na numerację i poziom; szczegół: etykieta pierwszej takiej pozycji (MD-012) |
| `list-nesting-inferred` | uwaga | lista zapisana jako podrzędna wobec poprzedniej pozycji, bo jest głębiej wcięta, choć plik daje obu ten sam poziom (style „List Number 2”, „List Bullet 3”); raz na listę podrzędną; szczegół: oba wcięcia etykiet w dwudziestych częściach punktu (MD-013) |
| `list-continuation-inferred` | uwaga | akapit bez numeru zapisany jako dalszy ciąg pozycji listy, bo jest wcięty jak jej tekst, a lista idzie po nim dalej; plik nie mówi, do czego akapit należy; szczegół: wcięcie akapitu i wcięcie tekstu pozycji w dwudziestych częściach punktu (MD-020) |
| `math-simplified` | strata | część wzoru nie ma odpowiednika w zapisie LaTeX i jest zapisana w najbliższej postaci (ramka niepełna albo ze skreśleniem jako pełna ramka); szczegół: nazwa części i jej właściwości |

## Tabele

| Kod | Waga | Kiedy |
|---|---|---|
| `table-merged-cells` | uproszczenie | tabela z komórkami scalonymi zapisana w siatce GFM: treść jest w pierwszej komórce scalenia, pozostałe zajęte przez nią komórki są puste; raz na tabelę (MD-014) |
| `table-block-content` | uproszczenie | komórka z treścią, której komórka GFM nie pomieści, zapisana w jednym wierszu z odstępami; raz na tabelę; szczegół: lista z `heading`, `line break`, `list` (etykiety jako tekst, punktor jako „•”), `paragraphs` |
| `table-nested` | uproszczenie | tabela w komórce tabeli zapisana jako tekst swoich komórek w tej komórce; raz na tabelę zewnętrzną |
| `table-omitted` | strata | tabela, która wymagałaby uproszczeń powyżej, pominięta na życzenie (`Options.OmitComplexTables`; jest w modelu); szczegół: powody z `block content`, `merged cells`, `nested table`; tabela szersza niż 256 kolumn jest pomijana zawsze, szczegół: `more than 256 columns` (MD-022) |

## Obiekty

| Kod | Waga | Kiedy |
|---|---|---|
| `image-position-dropped` | uproszczenie | obraz zakotwiczony (oblewany tekstem) zapisany w miejscu kotwicy w tekście (MD-015) |
| `image-omitted` | strata | obraz pominięty: tylko połączony z pliku (`linked`; adres nie jest pobierany ani zapisywany jako obraz), bez danych (`no data`) albo bez adresu z `Options.ImageURL` (`no address`); w jego miejscu jest tekst alternatywny |
| `image-format-unsupported` | strata | obraz w formacie, którego przeglądarka nie pokaże (EMF, WMF, TIFF); jest zapisany z adresem, zasób jest wydawany bez zmiany; szczegół: typ zawartości |
| `image-missing` | strata | obraz nie wskazuje danych albo wskazuje część, której nie ma w pakiecie; obraz zostaje w modelu bez zasobu; szczegół: nazwa części (pusty, gdy obraz nie wskazuje żadnej) |
| `drawing-dropped` | strata | rysunek, który nie jest obrazem ani polem tekstowym: kształt bez tekstu, diagram SmartArt, wykres, pismo odręczne, napis WordArt; szczegół: rodzaj (`shape`, `chart`, `diagram`, `ink`) albo nazwa elementu (`v:rect`) |
| `text-box-flattened` | uproszczenie | treść pola tekstowego zapisana jako zwykłe bloki po akapicie, w którym pole jest zakotwiczone (MD-017) |
| `math-dropped` | strata | wzór (Office Math) zawiera element, którego czytnik nie zna: budowa wzoru nie jest przenoszona, w modelu zostają same znaki (`Math.Text`); szczegół: nazwa elementu wzoru i elementu nieznanego |
| `content-control-flattened` | uproszczenie | kontrolka treści albo pole formularza starszego typu zapisane jako to, co w nich widać (kontrolka jest w modelu); raz na kontrolkę; szczegół: rodzaj (`text`, `checkbox`, `form checkbox`) |
| `ruby-text-dropped` | strata | zapis wymowy nad tekstem (`w:ruby`) pominięty, tekst podstawowy zapisany; raz na akapit |
| `header-footer-omitted` | uwaga | dokument ma nagłówki albo stopki stron z treścią; nie trafiają do Markdown (są w modelu); raz na dokument, bez miejsca |
