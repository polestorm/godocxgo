# 0002 Czytnik XML: `xmlreader` rodziny (`goxmlgo`)

Status: przyjęta · 2026-11-26 (decyzja właściciela; zamyka pytanie 2) · uzupełniona tego samego dnia: czytnik
przechodzi z `goxsdgo` do osobnego modułu `goxmlgo`

**Uzupełnienie 2026-11-26.** Czytnik ma już konsumentów bez związku z XSD i potrzeby wykraczające poza walidację
(pomijanie poddrzew, zapis, edycja, pliki kilku GB), więc właściciel zdecydował o wydzieleniu go do modułu
`github.com/polestorm/goxmlgo` (`../../../goxmlgo`, ADR 0001 tamże). Dla `godocxgo` zmienia to tylko ścieżkę importu
i daje w czytniku to, co niżej planowaliśmy dopisać sami: `Skip`, `Reset` i limit liczby elementów. Etap 1
`godocxgo` rusza po wydaniu `goxmlgo` v0.2.0. Tam, gdzie niżej mowa o `goxsdgo/xmlreader`, docelowo chodzi
o `goxmlgo/xmlreader`; opis sondy zostaje bez zmian, bo mierzyła ten sam kod.

## Kontekst

Części pakietu DOCX to XML, który czytamy tokenami (treść mieszana, `mc:AlternateContent`, elementy nieznane), więc
z `encoding/xml` użylibyśmy tylko `Decoder.Token`. Pierwsza rekomendacja (pytanie 2) wskazywała `encoding/xml`, bo
czytnik rodziny był wtedy pakietem wewnętrznym `goxsdgo`. Od `goxsdgo` v0.3.0 jest pakietem publicznym
`github.com/polestorm/goxsdgo/xmlreader` (`../../../goxsdgo/docs/adr/0004-xml-reader.md`).

Co przesądza:

- **dobra forma**: `encoding/xml` przyjmuje dokumenty, które Word odrzuca (powtórzony atrybut, dwa korzenie; odrzuca
  434 z 951 źle uformowanych przypadków zestawu W3C, `xmlreader` 951 z 951). Czytnik, który czyta „dokument”
  nieotwieralny w Wordzie, to rozbieżność interpretacji, której przy wrogim wejściu nie chcemy (K5, K6);
- **limity** głębokości, długości nazw, liczby atrybutów, rozmiaru tekstu i rozwijania encji są w `xmlreader`
  włączone domyślnie i mają stałe kody `limit-*`; w `encoding/xml` trzeba by je dopisać;
- **UTF-16**: OPC dopuszcza części w UTF-8 i UTF-16; `xmlreader` czyta oba, `encoding/xml` tylko UTF-8;
- **miejsce i kod błędu**: wiersz i kolumna każdego tokenu oraz stały kod błędu pasują do raportu strat;
- **walidacja u odbiorcy**: odbiorca i tak używa `goxsdgo`, więc zależność nie dodaje pozycji do kwalifikacji.

Liczby porównania z `encoding/xml` (zestaw W3C, szybkość, pamięć) wraz z metodą i surowymi wynikami są w `goxsdgo`:
`xmlreader/README.md` i `docs/methodology.md`. Tu ich nie powtarzamy.

## Decyzja

1. XML czytamy wyłącznie przez `github.com/polestorm/goxmlgo/xmlreader`. `encoding/xml` nie jest używany w bibliotece.
2. Reguła zależności brzmi odtąd: **zero cgo; jedyna zależność poza biblioteką standardową to moduł
   `github.com/polestorm/goxmlgo`** (sam bez zależności). CI sprawdza listę modułów (`go list -m all`). Wiersz
   `require` pojawi się w `go.mod` razem z pierwszym importem (etap 1), z przypiętą wersją (co najmniej v0.2.0).
3. Kopii czytnika w repozytorium nie trzymamy.
4. Braki czytnika zgłaszamy i naprawiamy w `goxmlgo`, nie obchodzimy ich lokalnie.

## Sprawdzenie przydatności (sonda robocza, 2026-11-26)

Sonda na syntetycznym XML w stylu Worda, `goxsdgo` commit `cfb54cf`, Apple M4. Kod sondy nie jest w repozytorium;
liczby są orientacyjne i zostaną zastąpione przez `BenchmarkCorpus` (K7).

| Potrzeba | Wynik |
|---|---|
| przestrzenie nazw Transitional i Strict | `Name.Space` rozwiązane dla elementów i atrybutów |
| `mc:Ignorable="w14 wp14"` (lista prefiksów w wartości) | `LookupNamespace` rozwiązuje prefiks w zakresie elementu; niezadeklarowany prefiks daje `false` |
| `xml:space="preserve"` | atrybut w przestrzeni `http://www.w3.org/XML/1998/namespace`; tekst z samych spacji ma `Whitespace` |
| UTF-16 z BOM, UTF-8 z BOM | te same tokeny co UTF-8 |
| encje wbudowane, odwołania znakowe, CDATA | rozwinięte; CDATA dzieli tekst na osobne tokeny (sklejamy) |
| długi tekst (600 kB) | jeden token |
| powtórzony atrybut, znak sterujący w treści | `wfc-unique-att-spec`, `xml-char` |
| zagnieżdżenie 10⁵ poziomów | `limit-depth` przy domyślnym limicie 512 |
| DOCTYPE | token `KindDoctype` przed treścią, więc część z DTD odrzucamy od razu (OPC zabrania DTD) |
| szybkość, 6,6 MB XML z atrybutami `w:rsid*` | ok. 100 MB/s, 4 MB i 160 tys. alokacji (`encoding/xml`: ok. 78 MB/s, 64 MB, 1,86 mln) |

Na XML Worda przewaga szybkości jest mniejsza niż na JPK (tam 207 MB/s), bo wartości atrybutów są alokowane, a Word
pisze ich dużo. Dla K7 to bez znaczenia: 200 stron to kilka MB XML.

## Co robimy po swojej stronie

- `Token.Data` i wycinek `Token.Attrs` żyją do następnego `Next`: tekst i atrybuty, które zatrzymuje model, kopiujemy.
  Napisy (`Attr.Value`, `Name`) są zwykłymi napisami Go i zostają ważne;
- część z `KindDoctype` odrzucamy ze stałym kodem.

Z czytnika (`goxmlgo` etap 2, wymagania XML-019…023 tamże), a nie z własnego kodu: pomijanie poddrzewa (`Skip`:
element nieznany, `mc:Fallback`), ponowne użycie czytnika między częściami pakietu (`Reset`) i limit łącznej liczby
elementów części (`Limits.MaxElements`; ADR 0001, pkt 8).

## Konsekwencje

+ jedna implementacja XML w rodzinie, z własnym zestawem zgodności, fuzzingiem i pakietem dowodów;
+ odrzucamy pliki źle uformowane tak jak Word;
+ fuzzing `godocxgo` (K5) skupia się na pakiecie i modelu, nie na parserze XML;
− `go.mod` ma jedną zależność; odbiorca widzi `goxmlgo` w `go.sum`;
− etap 1 czeka na `goxmlgo` v0.2.0; API przed `goxmlgo` 1.0 może rosnąć: przypinamy wersję;
− czytnik jest ścisły: plik z błędem dobrej formy (np. z niszowego edytora) jest odrzucany w całości. Jeśli korpus
  pokaże taki plik otwierany przez Worda, opisujemy to w `../differences.md` i decydujemy osobno.
