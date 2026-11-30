# Rodowód kodu

`godocxgo` powstaje od zera, ze specyfikacji. Ten plik mówi, z czego wolno korzystać, a z czego nie.

## Źródła, z których piszemy

- ECMA-376 Office Open XML File Formats, 5th edition: część 1 (WordprocessingML, DrawingML, schematy XSD), część 2
  (Open Packaging Conventions), część 4 (Transitional); tekst normy ECMA jest dostępny bezpłatnie;
- otwarte specyfikacje Microsoft: `[MS-DOCX]` (rozszerzenia Word), `[MS-OI29500]` (jak Office implementuje ISO/IEC
  29500), `[MS-OE376]`;
- CommonMark 0.31.2 i GFM 0.29-gfm dla strony wyjściowej;
- format ZIP i XML czytają moduły rodziny `gozipgo` i `goxmlgo` (ADR 0002, 0003), pisane według własnych zasad
  rodowodu ze specyfikacji (APPNOTE.TXT, RFC 1951, rekomendacje W3C); tutaj tych specyfikacji nie stosujemy wprost.

- tabele znaków krojów symbolicznych (PAR-023) z danych opublikowanych przez Unicode, skopiowanych do
  `docx/testdata/symbols` razem z notą źródła: `adobe-symbol.txt` to tabela „Adobe Symbol Encoding to Unicode”
  (`https://www.unicode.org/Public/MAPPINGS/VENDORS/ADOBE/symbol.txt`, bez zmian, z notą o prawie do kopiowania);
  `wingdings.txt` to rozdział 7 dokumentu UTC L2/12-368 (WG2 N4384, „Status of encoding of Wingdings and Webdings
  Symbols”, 2012), po jednym wpisie w wierszu; `symbol-supplement.txt` to nasze uzupełnienie: części wysokich
  nawiasów i przedłużenia strzałek, które tabela Adobe z 2011 r. kieruje do obszaru prywatnego, a Unicode 3.2 i 4.0
  mają jako znaki (U+239B do U+23AE, U+23AF, U+23D0), wskazane po nazwach znaków; wynik porównaliśmy z tabelą
  Apple „Mac OS Symbol” z tego samego katalogu `MAPPINGS`, której nie kopiujemy. Tabel zamiany z innych
  programów nie używamy;
- tabela poleceń LaTeX dla znaków wzoru (`docx/mathsymbols.go`, OBJ-023) jest wypisana z zamkniętej listy poleceń
  modułu rodziny `gomathgo` (`requirements/commands.md`, bez skrótów Wikipedii); nazwy poleceń pochodzą
  z dokumentacji LaTeX-a i amsmath, a znaki z tablic Unicode. Budowę wzoru czytamy z ECMA-376 część 1,
  rozdział 22.1 (Office Math), a zapis składamy sami: kodu programów zamieniających Office Math na LaTeX
  nie czytaliśmy; pandoc służy tylko jako czarna skrzynka w porównaniu;

ISO/IEC 29500 jest równoważna ECMA-376; korzystamy z wersji ECMA (bezpłatnej). Tekstów norm płatnych nie wczytujemy do
kontekstu ani do repozytorium.

## Czego nie robimy

Nie czytamy, nie kopiujemy i nie przenosimy kodu konwerterów ani czytników DOCX: pandoc, mammoth (JS, Python), docx4j,
Apache POI, python-docx, docx2python, LibreOffice, OnlyOffice, unioffice (gooxml), nguyenthenguyen/docx,
fumiama/go-docx, lukasjarosch/go-docx i ich portów.

## Co wolno

- uruchamiać pandoc i LibreOffice (`soffice --convert-to`) jako czarną skrzynkę i porównywać wynik (`tools/compare`);
- otwierać pliki korpusu w Wordzie i LibreOffice, żeby ustalić zamierzone znaczenie;
- czytać publiczną dokumentację użytkową (opisy opcji pandoc, pomoc Worda).
