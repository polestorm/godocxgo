# Pytania otwarte

1. ~~**Skąd korpus.**~~ Rozstrzygnięte 2026-11-27: korpus własny buduje generator `tools/corpus` przez automatyzację
   Worda (Windows i macOS), z treścią wymyśloną i kontrolą danych osobowych; pliki i przepis są w repozytorium
   (`testdata/README.md`). Zestawy publiczne: pytanie 7.
2. ~~`encoding/xml` czy `goxsdgo/xmlreader`.~~ Rozstrzygnięte 2026-11-26: `xmlreader` z modułu `goxmlgo`
   ([ADR 0002](0002-xml-reader.md)).
3. **Odbiorca formularzy.** Czy rozpoznawanie znaczników pól (`[[Etykieta | typ | atrybuty]]`) robi odbiorca na modelu
   (rekomendacja: tak, składnia znaczników należy do odbiorcy), czy `godocxgo` oferuje ogólne „wyszukaj znaczniki
   według wyrażenia z mapą pozycji w tabelach”?
4. **Numeracja nagłówków w Markdown.** Pomijać („1.2 Zakres” → „## Zakres”, numer generuje szablon odbiorcy) czy
   zachować jako tekst? Rekomendacja: opcja, domyślnie pomijać i zgłaszać stratę informacyjną `heading-number-dropped`.
5. **ODT.** Czy czytnik OpenDocument Text (LibreOffice) wchodzi do zakresu jako druga warstwa wejścia do tego samego
   modelu? Rekomendacja: po 1.0, jeśli pojawi się odbiorca.
6. **Nagłówki i stopki jako metadane.** Procedury mają w nagłówku strony tabelę z numerem, wydaniem, datą. Czy model
   wystawia gotowe pary „etykieta: wartość” z tabel nagłówka (heurystyka), czy tylko surowe tabele? Rekomendacja:
   surowe tabele w modelu; heurystyka po stronie odbiorcy.
7. ~~**Zestawy publiczne.**~~ Rozstrzygnięte 2026-11-27 (decyzja właściciela): pobieramy według manifestu
   (`testdata/sources.json`, `tools/fetch`); do repozytorium trafiają tylko zbiory, których licencja pozwala na
   publikację i których rozmiar oraz metadane tego nie wykluczają, na dziś żaden (`testdata/README.md`). Pliki testowe
   z repozytoriów innych czytników DOCX to dane, nie kod: wolno ich używać.
8. **Części, których nie czytamy.** Motyw, ustawienia, tabela krojów, `customXml`, miniatura: zgłaszać każdą jako
   `part-not-read` (pełny raport, ale szum w każdym dokumencie), czy tylko części o typie spoza listy znanych?
   Rekomendacja: lista znanych typów pomijanych bez wpisu (opisana w `docs/losses.md`), wpis tylko dla typu spoza
   listy. Do rozstrzygnięcia w etapie 5, gdy lista części czytanych będzie pełna.
9. **Kolor i cieniowanie tekstu.** Etap 2 pomija kolor (`w:color`), cieniowanie (`w:shd`) i obramowanie znaków bez
   zgłoszenia, jako wygląd (PAR-020); wyróżnienie tłem (`w:highlight`) jest w modelu. Jeśli u odbiorców kolor niesie
   znaczenie (np. czerwony tekst jako uwaga), zamiast tego model powinien go przenosić albo zgłaszać
   `formatting-dropped` raz na akapit. Rekomendacja: zostawić, sprawdzić na próbie u pierwszego odbiorcy (K8).
