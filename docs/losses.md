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
| `unsupported-element` | strata | element z inwentarza, którego treść nie jest przenoszona; szczegół: nazwa |
| `reference-missing` | strata | tekst odsyła do przypisu albo komentarza, którego plik nie ma; szczegół: rodzaj i identyfikator |
| `relationship-missing` | strata | element wskazuje relację, której część nie ma (odnośnik, obraz); szczegół: identyfikator relacji |
| `alternate-content-fallback` | uwaga | z `mc:AlternateContent` wzięto gałąź zastępczą (poza rysunkiem; gałąź z kształtem, grupą albo kanwą Worda 2010 jest czytana wprost) |

## Akapity i tekst

| Kod | Waga | Kiedy |
|---|---|---|
| `formatting-dropped` | uproszczenie | formatowanie bez odpowiednika w Markdown (kolor, krój, rozmiar, podkreślenie, wyróżnienie tłem, wyrównanie, wcięcia) |
| `heading-number-dropped` | uproszczenie | numer nagłówka z numeracji automatycznej pominięty (pytanie otwarte 4) |
| `field-result-used` | uwaga | pole (spis treści, odsyłacz, numer strony, data) przeniesione jako zapisany wynik, bez przeliczenia |
| `field-without-result` | strata | wartość wyliczana przez program bez zapisanego wyniku: element bieżącej daty albo numeru strony (`w:dayLong`, `w:pgNum` i pokrewne); szczegół: nazwa elementu |
| `tab-replaced` | uproszczenie | tabulator zastąpiony odstępem |
| `break-dropped` | uproszczenie | podział strony, kolumny albo sekcji pominięty |
| `symbol-font` | strata | znak z kroju symbolicznego (`w:sym`, obszar prywatny) bez odpowiednika w Unicode |
| `link-scheme-blocked` | strata | odnośnik ze schematem spoza listy dozwolonych; zostaje sam tekst |
| `property-change-dropped` | uwaga | zmiana śledzona formatowania albo układu: zapis właściwości sprzed zmiany nie jest przenoszony, obowiązują właściwości bieżące; szczegół: nazwa elementu (`w:rPrChange`, `w:pPrChange`, `w:tblPrChange` i pokrewne) |
| `tracked-change-resolved` | uwaga | zmiany śledzone: wstawienia przyjęte, usunięcia pominięte |
| `comment-dropped` | strata | komentarz recenzenta nie trafił do Markdown (jest w modelu) |

## Listy

| Kod | Waga | Kiedy |
|---|---|---|
| `numbering-undefined` | strata | akapit wskazuje numerację albo poziom, których definicji nie ma w pliku; akapit zostaje bez numeru; szczegół: identyfikator numeracji i poziom |
| `number-format-approximated` | uproszczenie | format numeru, którego czytnik nie wytwarza (słownie, liczebniki porządkowe, pisma inne niż łacińskie); etykieta zapisana cyframi arabskimi; raz na poziom definicji; szczegół: nazwa formatu |
| `list-format-simplified` | uproszczenie | format numeru bez odpowiednika (litery, cyfry rzymskie, własny tekst poziomu) zapisany jako lista zwykła |
| `list-numbering-broken` | uwaga | numeracja wznowiona albo przerwana w sposób, którego Markdown nie odda |

## Tabele

| Kod | Waga | Kiedy |
|---|---|---|
| `table-merged-cells` | uproszczenie | komórki scalone zapisane w siatce GFM (treść w pierwszej komórce scalenia) |
| `table-nested` | uproszczenie | tabela w komórce tabeli |
| `table-block-content` | uproszczenie | komórka z wieloma akapitami, listą albo obrazem zapisana w jednym wierszu |
| `table-formatting-dropped` | uproszczenie | szerokości, obramowania, cieniowanie, wiersz nagłówka powtarzany na stronach |

## Obiekty

| Kod | Waga | Kiedy |
|---|---|---|
| `image-position-dropped` | uproszczenie | obraz zakotwiczony (oblewany tekstem) zapisany w miejscu kotwicy |
| `image-format-unsupported` | strata | obraz w formacie, którego przeglądarka nie pokaże (EMF, WMF); zasób jest wydawany bez zmiany |
| `image-missing` | strata | obraz nie wskazuje danych albo wskazuje część, której nie ma w pakiecie; obraz zostaje w modelu bez zasobu; szczegół: nazwa części (pusty, gdy obraz nie wskazuje żadnej) |
| `drawing-dropped` | strata | rysunek, który nie jest obrazem ani polem tekstowym: kształt bez tekstu, diagram SmartArt, wykres, pismo odręczne, napis WordArt; szczegół: rodzaj (`shape`, `chart`, `diagram`, `ink`) albo nazwa elementu (`v:rect`) |
| `text-box-flattened` | uproszczenie | pole tekstowe zapisane jako zwykłe akapity w miejscu kotwicy |
| `math-dropped` | strata | wzór (Office Math): budowa wzoru nie jest przenoszona, w modelu zostają same znaki (`Math.Text`); szczegół: nazwa elementu |
| `content-control-flattened` | uproszczenie | kontrolka treści zapisana jako jej zawartość (kontrolka jest w modelu) |
| `header-footer-omitted` | uwaga | nagłówki i stopki stron nie trafiają do Markdown (są w modelu) |
| `footnote-inlined` | uproszczenie | przypis zapisany w sposób wybrany opcją, inaczej niż w dokumencie |
