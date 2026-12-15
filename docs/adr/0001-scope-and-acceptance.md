# 0001 Zakres i kryteria gotowości

Status: przyjęta (robocza) · 2026-11-26

## Kontekst

Odbiorcy przenoszą dokumentację z Worda do systemu z treścią w Markdown: procedury (tekst) i formularze (struktura
z polami). Istniejące konwertery są albo programami zewnętrznymi (pandoc: Haskell, GPL, dodatkowa pozycja IQ), albo
bibliotekami Go o wąskim zakresie, bez raportu strat. Przeniesienie dokumentu nadzorowanego wymaga, żeby autor
wiedział, co zginęło po drodze, więc „bez cichej straty” jest wymaganiem, nie dodatkiem.

## Decyzja

1. **Źródło: ECMA-376 5th edition, część 1** (WordprocessingML, DrawingML w zakresie obrazów), część 2 (Open Packaging
   Conventions) i otwarte specyfikacje Microsoft rozszerzeń (`[MS-DOCX]`, `[MS-OI29500]`) dla elementów, które Word
   zapisuje poza normą (np. `w14:`, `w15:`). Pliki w trybie zgodności (Strict i Transitional) czytane oba.
2. **Dwie warstwy.**
   - `docx`: model dokumentu. Bloki: akapit (styl, poziom konspektu, numeracja, tekst z przebiegami połączonymi według
     formatowania), tabela (wiersze, komórki z `gridSpan` i `vMerge` rozwiązanymi do prostokątów), kontrolka treści
     (`w:sdt`: tag, alias, typ, wartość), podział sekcji. W wierszu: tekst, wyróżnienia (pogrubienie, kursywa,
     przekreślenie, indeks górny i dolny, kod według stylu), odnośnik, zakładka, odwołanie do przypisu, obraz, pole
     (`w:fldSimple`, `w:fldChar`: wynik pola jako tekst, kod pola w modelu). Przypisy, przypisy końcowe, komentarze,
     nagłówki i stopki stron jako osobne kolekcje. Metadane z `docProps/core.xml` i `docProps/custom.xml`.
   - `mdwriter`: zapis modelu jako Markdown w postaci kanonicznej i lista strat.
3. **Style.** Rozwiązywanie dziedziczenia (`w:basedOn`, `w:docDefaults`, styl akapitu, styl znakowy, formatowanie
   bezpośrednie). Nagłówki rozpoznawane po poziomie konspektu (`w:outlineLvl`) i po wbudowanych identyfikatorach stylów
   niezależnie od języka nazwy („Heading 1”, „Nagłówek 1”, „Überschrift 1”).
4. **Numeracja.** `numbering.xml` (`w:abstractNum`, `w:num`, nadpisania poziomów, wznawianie): listy w modelu z poziomem
   i rodzajem; numeracja nagłówków („1.2.3”) jako tekst w modelu, w Markdown według opcji (pytanie 4).
5. **Zmiany śledzone i komentarze.** Domyślnie stan „wszystkie zmiany przyjęte”, ze stratą `tracked-changes-present`;
   komentarze nie trafiają do Markdown, w modelu są, strata `comments-present`.
6. **Postać kanoniczna Markdown**: nagłówki ATX, `-` i `1.`, wcięcie list 2 lub 3 znaki według rodzaju, bloki kodu
   ogrodzone, odnośniki w tekście, tabele GFM, `**` i `*`, `~~`, przypisy `[^n]` (jako opcja), żadnego surowego HTML,
   escapowanie znaków specjalnych w tekście, ostatni wiersz zakończony `\n`. Tabela niemożliwa do wyrażenia w GFM
   (scalenia, akapity wielokrotne lub listy w komórce) według opcji: spłaszczona ze stratą albo pominięta ze stratą
   i z modelem dostępnym dla wywołującego.
7. **Raport strat.** Każda strata: stały kod, część pakietu (`word/document.xml`), ścieżka w modelu, numer akapitu,
   początek tekstu w pobliżu. Katalog kodów w `docs/losses.md`.
8. **Bezpieczeństwo.** Limity rozmiaru po rozpakowaniu, liczby wpisów, stosunku kompresji, głębokości XML i liczby
   elementów, z bezpiecznymi wartościami domyślnymi. Relacje `TargetMode="External"` nigdy nie są pobierane. Makra
   (`vbaProject.bin`), obiekty OLE i osadzone pliki: nie są wykonywane ani rozpakowywane, tylko zgłaszane.
9. **Poza zakresem:** układ stron i wierne odwzorowanie wyglądu, format `.doc`, równania OMML (zgłaszane
   jako strata z tekstem liniowym, jeśli jest), wykresy i SmartArt (strata, z obrazem zastępczym, jeśli jest w pliku).

Zapis DOCX jest poza zakresem MVP, nie projektu: [ADR 0004](0004-read-first-write-later.md) (zmiana 2026-11-27).

## Kryteria gotowości

Wszystkie muszą być spełnione jednocześnie, zmierzone i zapisane z datą w `../testing.md`:

| # | Kryterium | Miara | ROADIE |
|---|---|---|---|
| K1 | inwentarz | każdy element z przestrzeni WordprocessingML, który może być potomkiem `w:body`, `w:footnote`, `w:comment`, `w:hdr`, `w:ftr` według schematu ECMA-376, ma w `requirements/` przypisaną obsługę albo kod straty; test na dokumentach syntetycznych zawierających każdy z nich | I |
| K2 | korpus | wszystkie dokumenty z `testdata/corpus/` dają wzorcowy Markdown i wzorcowy raport strat co do bajta | R |
| K3 | podobieństwo do pandoc | tekst akapitów po normalizacji identyczny dla ≥ 99% akapitów korpusu; struktura (poziomy nagłówków, zagnieżdżenie list, liczba wierszy i kolumn tabel) identyczna dla ≥ 95% bloków; **każda** różnica opisana w `../differences.md` | R |
| K4 | wymagania | każde wymaganie ma test; testy przechodzą | R |
| K5 | odporność | `FuzzRead` bez paniki co najmniej 24 h łącznie na kandydacie do wydania; zestaw złośliwych archiwów (bomba ZIP, ścieżki `../`, zapętlone relacje, XML zagnieżdżony na 10⁶ poziomów) odrzucony w < 1 s i < 64 MB | I |
| K6 | bezpieczeństwo | brak surowego HTML i niedozwolonych schematów; żadnego dostępu do sieci; Markdown z korpusu przechodzi `gomdgo` bez ostrzeżeń | I |
| K7 | wydajność | dokument 200 stron z 50 obrazami w < 1 s i < 100 MB pamięci na typowym laptopie | E |
| K8 | powtarzalność | 10 przebiegów → te same bajty; Markdown → `gomdgo` → HTML → bez zmian po drugim przejściu; zestaw próbny pierwszego odbiorcy bez zmian w kodzie (dla wersji 0.x zestaw dokumentów właściciela: [ADR 0008](0008-consumer-trial-before-1.0.md)) | D |
| K9 | dowód | pakiet dowodów do walidacji u odbiorcy: wymagania → testy → wynik ostatniego przebiegu | R |

Kolumna ROADIE (dopisana 2026-12-01) podaje literę zasady rodziny, której kryterium służy: R (powtarzalność), I
(niezależność od źródeł niesprawdzonych), D (determinizm), E (wydajność).

Zmiana 2026-12-15: próba u pierwszego odbiorcy (K8) jest warunkiem wydania 1.0, nie 0.1.0; dla wersji 0.x zastępuje ją
zestaw dokumentów właściciela ([ADR 0008](0008-consumer-trial-before-1.0.md)).

## Konsekwencje

+ odbiorca dostaje model do własnych importerów (formularze) i gotowy Markdown do treści;
+ raport strat zamienia przeniesienie dokumentu z „sprawdź wszystko” na „sprawdź te miejsca”;
− K1 wymaga inwentarza elementów ze schematu ECMA-376 (narzędzie w etapie 0 czyta XSD normy, np. przez `goxsdgo`
  w osobnym module);
− K3 wymaga pandoc lokalnie i w osobnym zadaniu CI.
