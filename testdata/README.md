# Dane testowe

| Katalog | Zawartość | Źródło | W repozytorium |
|---|---|---|---|
| `corpus/` | dokumenty syntetyczne z wzorcowym Markdown, raportem strat i zrzutem modelu | generator `tools/corpus` (Word przez automatyzację) | tak |
| `minimal/` | minimalne dokumenty pod pojedyncze wymagania i inwentarz (K1) | generator w teście | tak |
| `hostile/` | złośliwe archiwa (bomba ZIP, `../`, zapętlone relacje) | generator w teście, nie pliki | — |
| `fetched/` | schematy XSD z ECMA-376 do inwentarza; zestawy publiczne | pobierane narzędziem z sumą kontrolną | nie |

## Korpus własny (stan 2026-11-27)

Dokumenty buduje generator `tools/corpus` (przepis w repozytorium, treść wymyślona); szczegóły i ograniczenia
w `tools/corpus/README.md`. Dwa warianty tego samego zestawu:

| Katalog | Program | Uwagi |
|---|---|---|
| `corpus/word-win/` | Word 365 dla Windows, 16.0.20625 | autorzy fikcyjni (Autor Testowy, Anna Przykładowa, Jan Testowy) |
| `corpus/word-mac/` | Word dla macOS 16.109.3, ponowny zapis plików z `word-win` | zapis z usunięciem informacji osobistych: autorzy zmian anonimowi |
| `corpus/libreoffice/` | LibreOffice 26.8.3.1, ponowny zapis plików `.docx` z `word-win` bez okna, z pustym profilem | bez `07` (`.docm`) |

| Plik | Zawartość |
|---|---|
| `01-procedure` | tabela ze scaleniem w nagłówku strony, numer strony w stopce, spis treści (pole TOC), nagłówki 3 poziomów z numeracją wielopoziomową, listy numerowane i punktowane do 3 poziomów, przypis dolny i końcowy, odsyłacze do rozdziału (tekst i numer), hiperłącze, tabela z wierszem nagłówkowym i podpisem, cytat, formatowanie znaków, historia zmian |
| `02-work-instruction` | kroki numerowane z obrazami PNG i JPEG (tekst alternatywny, podpis), ostrzeżenie w tabeli jednokomórkowej i w cieniowanym akapicie z ramką, podział wiersza, tabulator, tabela parametrów z jednostkami (µS/cm, °C, cm³, MΩ·cm) |
| `03-form` | tabela ze scaleniami w pionie i poziomie, kontrolki treści: 6 pól wyboru, lista rozwijana, pole kombi, data, tekst zwykły (wypełniony i pusty), tekst sformatowany; pola formularza starszego typu; znaczniki `[[…]]` rozcięte na przebiegi zmianą formatowania; wiersz powtarzany `[[#each …]]` |
| `04-tracked-changes` | wstawienia, usunięcia, zmiana formatowania, usunięty akapit, nowy punkt listy, zmiana w komórce, dodany i usunięty wiersz tabeli; komentarze dwóch autorów z odpowiedzią i oznaczeniem „rozwiązany” |
| `05-polish-names` | polskie znaki w nazwach stylów (akapitu, znaku, pochodnego od nagłówka), zakładki, pliku obrazu, właściwości dokumentu i adresu; znaki niełamiące, miękki łącznik, ligatury, inne pisma, znak spoza BMP, znak z czcionki symbolowej |
| `06-hard` | tabele zagnieżdżone na 3 poziomy, pole tekstowe, równanie, kształt z tekstem, SmartArt, pola (data, liczba stron, pole z błędem, SYMBOL), sekcje (kolumny, orientacja), tekst ukryty, kapitaliki, inicjał, linia pozioma, znak wodny w nagłówku |
| `07-hard-macro` (`.docm`) | to samo co 06 w typie dokumentu z makrami (bez modułu VBA) |
| `08-embedded` | wykres z osadzonym skoroszytem |

Sumy kontrolne: `corpus/SHA256SUMS`. Kontrola danych osobowych: `tools/corpus/check-privacy.sh`.

Do zrobienia: warianty z Google Docs i WPS (wymagają tych programów albo eksportu ręcznego),
osadzony arkusz i makro (ręcznie), dokument pisany ręcznie ze znacznikami `w:proofErr`, wzorce Markdown
i raporty strat (powstają z etapami 2–5).

## Zestawy publiczne (pobierane, nie w repozytorium)

Nie ma oficjalnego zestawu zgodności dla WordprocessingML (sprawdzone 2026-11-27: pobrania ECMA-376 zawierają tylko
tekst normy i schematy). Korzystamy z publicznych zbiorów, przypiętych w `sources.json` commitem i sumą SHA-256
każdego pliku. Pobranie do `fetched/` (ok. 3100 plików, 134 MB):

```
go -C tools/fetch run . -root ../..                    # wszystko, czego brakuje
go -C tools/fetch run . -root ../.. -set open-xml-sdk  # jeden zestaw
go -C tools/fetch run . -root ../.. -verify            # tylko sprawdzenie sum
```

Stan z pobrania 2026-11-27:

| Zestaw | Plików | Programy | Licencja plików | Do czego |
|---|---|---|---|---|
| `open-xml-sdk` (`dotnet/Open-XML-SDK`, zasoby testów) | 505 | Word 2007–2016, część w odmianie Strict | MIT, pliki Microsoftu | najszersze pokrycie cech: kontrolki treści, komentarze, Strict |
| `open-xml-powertools` (`OfficeDev/Open-Xml-PowerTools`, archiwum) | 638 | Word 2010–2016 | MIT; pochodzenie pojedynczych plików nieopisane | zmiany śledzone, równania |
| `python-docx` | 45 | Word dla Maca 2011, Word 2016 | MIT | małe pliki pod jedną cechę |
| `ecma-376-1` (norma, wyd. 1, z witryny Ecma) | 5 | Word 2007 | prawa Ecma: kopiowanie bez zmian z notą | duże dokumenty (część 4: ponad 5000 stron), K7 |
| `ecma-376-4-xsd` (schematy XSD normy, wyd. 5, część 4 Transitional) | 26 plików `.xsd` | Ecma | prawa Ecma: kopiowanie bez zmian z notą | źródło inwentarza elementów (K1, `requirements/inventory.tsv`) |
| `sejm` (druki 10. kadencji, co 17. z 2742) | 153 | Word 2013–2016 | materiały urzędowe (art. 4 prawa autorskiego) | polskie dokumenty z prawdziwego obiegu |
| `gov-pl` | 4 | Word 2013–2016 | materiały urzędowe | formularze: setki scaleń, 1282 znaczniki `proofErr` w jednym pliku |
| `fedramp` | 3 | Word 2016 | dokumenty rządu USA | szablony z kontrolkami treści, 608 stron tabel |
| `apache-poi` | 138 (16 celowo uszkodzonych) | Word 2007–2016, LibreOffice | repozytorium Apache 2.0; pliki z numerami zgłoszeń to załączniki użytkowników | tylko odporność (K5) |
| `apache-tika` | 65 (4 uszkodzone) | Word, LibreOffice, WPS Office | repozytorium Apache 2.0, pochodzenie nieopisane | tylko odporność; jedyny wynik WPS |
| `libreoffice` (`sw/qa/extras/ooxml*/data`) | 1547 | Word 2007–2016, LibreOffice, Outlook | MPL 2.0; większość to załączniki zgłoszeń | tylko odporność |

Dlaczego żaden z tych zbiorów nie jest w repozytorium, choć część licencji na to pozwala (MIT, materiały urzędowe):
(1) moduł Go zawiera wszystkie pliki repozytorium, więc każdy użytkownik biblioteki pobierałby dziesiątki megabajtów
cudzych dokumentów; (2) pliki niosą w metadanych nazwiska autorów (urzędników, zgłaszających błędy), a zmieniać ich
nie chcemy, bo przestałyby być plikami z obiegu; (3) pobranie według sumy daje tę samą powtarzalność. Do repozytorium
trafia manifest i narzędzie. Gdy adres bez wersji (gov.pl, FedRAMP, Sejm) zniknie, plik wypada z zestawu, a wpis
zostaje z adnotacją.

Zasady użycia: zestawy z kolumną „tylko odporność” służą do przebiegów „bez paniki, każdy element obsłużony albo
zgłoszony”, bez wzorców wyniku. Z repozytoriów innych czytników DOCX (POI, PowerTools, python-docx) bierzemy
wyłącznie dokumenty testowe; kodu nie czytamy (`docs/provenance.md`). Manifest buduje `tools/fetch/gen-manifest.py`.

Poza zakresem: `test/docx` z pandoc (GPL, a pandoc jest naszą czarną skrzynką), zbiory z przeszukiwania sieci
(docx-corpus: cudze prawa i dane osobowe), GovDocs1 (prawie bez DOCX). Archiwa wrogie (bomby, zagnieżdżenia)
generujemy sami w testach.

## Dane prywatne: nigdy w repozytorium

Dokumenty odbiorców (procedury, formularze) są poufne. Wolno ich użyć lokalnie przez `GODOCXGO_PRIVATE_CORPUS`;
do `docs/testing.md` trafiają tylko liczby i kody strat, bez nazw plików i treści.

## Wzorce

Obok każdego dokumentu korpusu własnego leżą `*.model.txt` (zrzut modelu dokumentu, jeden węzeł w wierszu) i
`*.losses.txt` (raport strat: kod, część, ścieżka, wiersz i kolumna, szczegół). Zapisuje je i sprawdza `TestCorpus`
(`go test ./docx -run TestCorpus -update`); zmianę wzorca przeglądamy jak zmianę kodu.

Od części 6e leżą tam też `*.md` (Markdown zapisany przez `mdwriter` z opcjami domyślnymi) i `*.write-losses.txt`
(raport strat zapisu w tym samym układzie). Zapisuje je i sprawdza `TestWriteCorpus`
(`go test ./mdwriter -run TestWriteCorpus -update`).

Obok dokumentów `.docx` korpusu własnego leżą też `*.labels.txt`: etykiety numeracji, które dla dokumentu pokazuje
Word dla macOS (wiersz „etykieta, tabulator, tekst” na akapit; wersja Worda w `labels.log` katalogu). Zapisuje je
`tools/corpus/labels-mac.sh`, porównuje `TestCorpusLabelsAgainstWord`. Po zmianie dokumentu korpusu trzeba je zapisać
od nowa.

Dokumenty próbne numeracji leżą poza korpusem, w `docx/testdata/probes/numbering/`: buduje je test z kilku wierszy XML
(`go test ./docx -run TestNumberingAgainstWord -update-probes`), a obok każdego jest `*.labels.txt` z etykietami,
które dla tego dokumentu pokazuje Word (`tools/corpus/labels-mac.sh`, wersja Worda w `labels.log`). Nie mają autora
ani treści poza „p1”, „p2”.
