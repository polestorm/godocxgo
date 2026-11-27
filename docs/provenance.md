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
