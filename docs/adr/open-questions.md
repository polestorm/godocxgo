# Pytania otwarte

1. ~~**Skąd korpus.**~~ Rozstrzygnięte 2026-11-27: korpus własny buduje generator `tools/corpus` przez automatyzację
   Worda (Windows i macOS), z treścią wymyśloną i kontrolą danych osobowych; pliki i przepis są w repozytorium
   (`testdata/README.md`). Zestawy publiczne: pytanie 7.
2. ~~`encoding/xml` czy `goxsdgo/xmlreader`.~~ Rozstrzygnięte 2026-11-26: `xmlreader` z modułu `goxmlgo`
   ([ADR 0002](0002-xml-reader.md)).
3. **Odbiorca formularzy.** Czy rozpoznawanie znaczników pól (`[[Etykieta | typ | atrybuty]]`) robi odbiorca na modelu
   (rekomendacja: tak, składnia znaczników należy do odbiorcy), czy `godocxgo` oferuje ogólne „wyszukaj znaczniki
   według wyrażenia z mapą pozycji w tabelach”?

   *Rozpisane 2026-12-18.* **Co zależy od odpowiedzi:** czy przed 1.0 przybywa publicznego API (a po 1.0 API
   wolno już tylko rozszerzać), czy powstaje nowe wymaganie z testami i czy zmienia się kod biblioteki, co zeruje
   godziny fuzzingu liczone do K5 (nowa kampania ok. 50 h rdzenia przed wydaniem).

   **Co model daje dziś** (wystarcza do samodzielnego wyszukiwania przez odbiorcę): `Paragraph.Text()` (tekst po
   przyjęciu zmian, niezależny od podziału na przebiegi, pola jako wynik, wzór jako U+FFFC), `docx.Paragraphs`
   (wszystkie akapity w kolejności dokumentu, także w komórkach, kontrolkach i polach tekstowych),
   `Paragraph.Source` (część pakietu, wiersz i kolumna XML), tabele z siatką (`Cell.Column`, `ColSpan`, `RowSpan`,
   `MergedAbove`), wiersze powtarzane jako kontrolka wokół wierszy (`Row.Controls`) oraz kontrolki treści
   z `Tag`, `Title`, rodzajem, listą wyboru i datą.

   **Czego brakuje odbiorcy:** (1) `Paragraphs` nie mówi, w której tabeli, wierszu i kolumnie leży akapit, więc
   odbiorca musi sam przejść drzewo `Table → Row → Cell`; (2) nie ma przejścia od miejsca w `Text()` do wycinka
   `Inlines` (np. żeby wiedzieć, że znacznik był pogrubiony albo przecina pole); (3) nagłówki, stopki, przypisy
   i komentarze leżą w osobnych polach `Document` i trzeba je przejść osobno.

   **Warianty:**
   (a) nic w bibliotece; przykład `Example…` w dokumentacji pokazuje, jak odbiorca przechodzi tabele i szuka
   znaczników wyrażeniem regularnym. Bez zmiany kodu biblioteki, bez kampanii fuzzingu; ok. 1 h.
   (b) ogólna funkcja przejścia: `docx.Walk(doc, func(p *Paragraph, at Location) …)`, gdzie `Location` podaje
   miejsce (treść główna, nagłówek, stopka, przypis, komentarz, pole tekstowe) i ścieżkę w tabelach (tabela,
   wiersz, kolumna siatki, także zagnieżdżone). Bez składni znaczników. Nowe API, wymaganie i testy, zmiana
   biblioteki, czyli nowa kampania fuzzingu; ok. 3–4 h bez kampanii.
   (c) jak (b), a do tego wyszukiwanie: `docx.Find(doc, *regexp.Regexp)` z wynikami (tekst, `Location`, wycinek
   `Inlines`). Wymaga odwzorowania przesunięć w `Text()` na elementy wiersza, co jest najtrudniejszą częścią
   (pola, zmiany śledzone, ukryty tekst). Ok. 6–8 h bez kampanii.

   **Rekomendacja:** (a) teraz, (b) dopiero wtedy, gdy odbiorca albo właściciel napisze pierwszy program, który
   z tego korzysta, i pokaże, że przejście drzewa jest uciążliwe. (c) nie: składnia i semantyka znaczników należą
   do odbiorcy, a odwzorowanie przesunięć to dużo kodu bez znanego użytkownika.

   **Pytanie do właściciela:** czy jest już program (po stronie odbiorcy albo właściciela), który ma szukać
   znaczników w dokumentach Worda, a jeśli tak, czy ma on dostać od biblioteki miejsce w tabeli (b), czy wystarczy
   mu przykład (a)?
4. ~~**Numeracja nagłówków w Markdown.**~~ Rozstrzygnięte 2026-11-28 (decyzja właściciela): numer zostaje jako tekst
   („## 1.2 Zakres”), bo odsyłacze w treści („patrz pkt 4.2”) wskazują numer, a zgubiony numer to błąd merytoryczny,
   podczas gdy podwójny numer w szablonie z własną numeracją widać od razu. Opcja `DropHeadingNumbers` pomija numer
   i zgłasza `heading-number-dropped` (MD-002).
5. **ODT.** Czy czytnik OpenDocument Text (LibreOffice) wchodzi do zakresu jako druga warstwa wejścia do tego samego
   modelu? Rekomendacja: po 1.0, jeśli pojawi się odbiorca. *Stan 2026-12-18:* od odpowiedzi nie zależy teraz żadna
   praca; model nie zakłada formatu źródłowego poza polem `Source` (część pakietu, wiersz, kolumna), które dla ODT
   miałoby ten sam kształt.
6. ~~**Nagłówki i stopki jako metadane.**~~ Rozstrzygnięte 2026-11-27 w części 5d według rekomendacji: model wystawia
   treść nagłówków i stopek jako surowe bloki (tabele, akapity, pola) w `Document.Sections`; wyciąganie par
   „etykieta: wartość” z tabeli metryczki należy do odbiorcy (OBJ-010). Do zmiany, gdyby kilku odbiorców pisało tę
   samą heurystykę.
7. ~~**Zestawy publiczne.**~~ Rozstrzygnięte 2026-11-27 (decyzja właściciela): pobieramy według manifestu
   (`testdata/sources.json`, `tools/fetch`); do repozytorium trafiają tylko zbiory, których licencja pozwala na
   publikację i których rozmiar oraz metadane tego nie wykluczają, na dziś żaden (`testdata/README.md`). Pliki testowe
   z repozytoriów innych czytników DOCX to dane, nie kod: wolno ich używać.
8. ~~**Części, których nie czytamy.**~~ Rozstrzygnięte 2026-11-28 w części 5f według rekomendacji: lista znanych
   typów zawartości pomijanych bez wpisu (motyw, ustawienia, kroje, dane własne XML, galeria bloków, dane wykresów
   i diagramów i inne: `docx/parts.go`, PKG-012), a `part-not-read` tylko dla typu spoza listy. W korpusie daje to
   13 wpisów w 8 dokumentach z 3092 (podpisy cyfrowe, rozszerzenia sieciowe, typy błędne).
9. ~~**Kolor i cieniowanie tekstu.**~~ Rozstrzygnięte 2026-11-28 (decyzja właściciela): model niesie kolor tekstu
   i kolor tła z cieniowania znaków (`Format.Color`, `Format.Shading`, PAR-004), a pisarz Markdown zgłasza
   `formatting-dropped` raz na akapit tylko wtedy, gdy kolor ma część tekstu akapitu (MD-007). Pomiar na korpusie
   (3002 dokumenty, 310 870 niepustych akapitów): kolor inny niż automatyczny ma 92 239 akapitów, z tego w całości
   jeden kolor 91 893 (wygląd stylu, bez wpisu), a kolor na części tekstu 340 akapitów w 88 dokumentach (wpis).
   Czy wpisy trafiają w miejsca, gdzie kolor niesie znaczenie, sprawdzi próba u pierwszego odbiorcy (K8).
   Obramowanie znaków zostaje wyglądem pomijanym bez wpisu. Treść pytania przed decyzją: etap 2 pomija kolor (`w:color`), cieniowanie (`w:shd`) i obramowanie znaków bez
   zgłoszenia, jako wygląd (PAR-020); wyróżnienie tłem (`w:highlight`) jest w modelu. Jeśli u odbiorców kolor niesie
   znaczenie (np. czerwony tekst jako uwaga), zamiast tego model powinien go przenosić albo zgłaszać
   `formatting-dropped` raz na akapit. Rekomendacja: zostawić, sprawdzić na próbie u pierwszego odbiorcy (K8).
10. **Drugi pisarz: model → HTML (`htmlwriter`).** Markdown gubi to, czego nie wyraża (scalone komórki, wyrównanie,
    kolor, sekcje, nagłówki i stopki strony). Pisarz HTML nad tym samym modelem przeniósłby to wprost, a razem
    z `gopdfgo` dałby DOCX → PDF bez przejścia przez Markdown: przypisy jako `float: footnote`, nagłówki i stopki
    w polach marginesów `@page`, pola `PAGE` i `NUMPAGES` jako liczniki, spis treści przez `target-counter()`. Wynik ma
    treść i strukturę dokumentu, wygląd z arkusza stylów odbiorcy; wierność wyglądowi Worda (łamanie wierszy i stron,
    tabulatory, opływanie, metryki krojów) nie jest celem i byłaby osobnym projektem liczonym w miesiącach.
    Rekomendacja: po MVP jako osobny etap z własnym ADR i wymaganiami (zakres wykracza poza ADR 0001), jeśli odbiorcy
    chcą PDF-a prosto z dokumentu Worda; zależność od `gopdfgo` tylko w osobnym module narzędzia, nie w bibliotece.
    Wpływa na pytanie 9: pisarz HTML umiałby przenieść kolor i cieniowanie, więc model powinien je wtedy nieść.

    *Rozpisane 2026-12-18.* **Co zależy od odpowiedzi:** czy następnym dużym etapem jest pisarz HTML (wielkością
    zbliżony do etapu 6, czyli kilkanaście godzin plus zmiany modelu), czy praca idzie w stronę 1.0 z obecnym
    zakresem. Odpowiedź nie blokuje 1.0: dodanie pól do struktur modelu i nowego pakietu jest w Go zgodne wstecz,
    więc pisarz HTML może przyjść w 1.x.

    **Czego model dziś nie niesie, a pisarz HTML by potrzebował:** szerokości kolumn i komórek, wyrównania
    i cieniowania komórek, obramowań tabel, rozmiaru i marginesów strony sekcji, wcięcia tabeli, wymiarów obrazu
    (do sprawdzenia przy projekcie), odstępów akapitu. Kolor i cieniowanie tekstu już niesie (pytanie 9). Każde
    z tych pól to zmiana kodu biblioteki, czyli nowa kampania fuzzingu przed wydaniem.

    **Pytania do właściciela:**
    1. Czy jest potrzeba DOCX → PDF (albo DOCX → HTML) bez przejścia przez Markdown, i kto jej potrzebuje: odbiorca,
       właściciel, czy to cel rodziny (pokazanie łańcucha `godocxgo` → `gopdfgo`)?
    2. Gdzie ma leżeć pisarz: pakiet `htmlwriter` w tym module (jak `mdwriter`, bez nowych zależności) czy osobne
       repozytorium rodziny? Rekomendacja: pakiet w tym module, bo zależy tylko od modelu; złożenie do PDF przez
       `gopdfgo` w osobnym module narzędzia.
    3. Kolejność: przed 1.0 (wtedy 1.0 obejmuje oba pisarze i dłużej czeka) czy po 1.0 (rekomendacja)?
    4. Czy wynik ma być bezpieczny tak jak Markdown (bez skryptów, adresy z listy schematów, K6), czy wolno w nim
       styli wbudowanych? Rekomendacja: klasy CSS i arkusz odbiorcy, bez atrybutów `style`.
11. ~~**Zagnieżdżenie list widoczne tylko po wcięciu.**~~ Rozstrzygnięte 2026-11-29 w części 6b (decyzja
    właściciela z 2026-11-28, według rekomendacji): `Numbering.Indent` (LST-010), głębokość z poziomu, a przy
    równych poziomach sąsiednich list z wcięcia, ze zgłoszeniem `list-nesting-inferred` (MD-013); w korpusie 117
    takich list. Porównanie z pandoc w części 6e. Opis sprzed decyzji: Wbudowane style Worda „List Number 2”, „List Bullet 3” to osobne
    numeracje na poziomie 0; to, że lista jest podrzędna, wynika wyłącznie z wcięcia (`w:ind` poziomu albo akapitu),
    które model pomija jako wygląd (PAR-021). Pisarz Markdown nie odróżni wtedy listy podrzędnej od nowej listy.
    Rekomendacja: w etapie 6 dodać do `Numbering` wcięcie etykiety (z poziomu definicji, stylu i akapitu) i wyznaczać
    zagnieżdżenie w Markdown z poziomu, a gdy poziomy są równe, z wcięcia; sprawdzić na porównaniu z pandoc (K3).
12. ~~**Wzory: Office Math → zapis wzorów w Markdown.**~~ Rozstrzygnięte 2026-11-30 (decyzje właściciela), zrobione
    w części 6h. Zapis: podzbiór LaTeX-a z zamkniętej listy `../gomathgo` (LaTeX → MathML Core). Składnia w Markdown
    należy do `gomdgo` (jego ADR 0019, `Config.Math`): `$…$` w wierszu, `$$…$$` i blok kodu `math` dla wzoru
    wystawionego, z regułami dolara jak w pandoc i na GitHubie; u odbiorców wzory są domyślnie włączone. Dlatego
    pisarz zapisuje wzory domyślnie (MD-021), a każdy dolar w zwykłym tekście poprzedza ukośnikiem (MD-005). Zapisu
    bez ukośnika przy dolarze (``$`…`$``, czytany przez GitHub i GitLab) na razie nie używamy, bo `gomdgo` go nie
    czyta, a `\$` jest zwykłą ucieczką CommonMark. Pomiar z 2026-11-30 pokazał jednak, że pandoc 3.14 w formacie
    `gfm` pisze wzór w wierszu właśnie jako ``$`…`$``, a wystawiony zawsze jako blok kodu `math` (także w pozycji
    listy i w środku akapitu). Właściciel potwierdził 2026-11-30, już z tym pomiarem: zostajemy przy `$…$`, bo
    czyta go `gomdgo` i niemal każde narzędzie ze wzorami, a ``$`…`$`` czytają głównie GitHub, GitLab i pandoc
    w formacie `gfm`; wzór wystawiony w środku akapitu zostaje w akapicie jako `$$…$$`. Zapis z grawisem może
    wrócić jako opcja pisarza, gdy `gomdgo` zacznie go czytać (zmiana w jednym miejscu pisarza). Model niesie drzewo wzoru (`Math.Nodes`, OBJ-022), zamiana
    na LaTeX to `Math.LaTeX` w pakiecie `docx` (OBJ-023), żeby korzystał z niej także odbiorca modelu; pisarz HTML
    (pytanie 10) może z tego samego drzewa wydać MathML. Wzór z elementem, którego czytnik nie zna, zostaje znakami
    ze stratą `math-dropped`; zapis przybliżony zgłasza `math-simplified`. Zależność od `gomathgo` jest tylko
    w `tools/check`: każdy wzór korpusu i zestawów publicznych oraz 20 000 wzorów losowych przechodzi przez
    `gomathgo` w trybie ścisłym. Od 2026-12-18 (`gomdgo` v0.2.0, `gomathgo` v0.1.0) `tools/check` czyta wynik
    z `Config.Math` (`TestMathRoundtrip`: te same wzory co w modelu), a `tools/compare` bierze wzory z drzewa
    `gomdgo` zamiast z własnego rozpoznania dolarów. Kto składa wzór do PDF, rozstrzyga `gopdfgo` i `gomathgo` (etap SVG), nie ten projekt.
13. ~~**Etykiety list, których Markdown nie pokaże.**~~ Rozstrzygnięte 2026-11-29 (decyzja właściciela): tak jak
    przy numerach nagłówków (pytanie 4) wierność treści jest ważniejsza niż zwięzły zapis w składni Markdown.
    Zasada dla całego pisarza: składnię Markdown stosujemy tam, gdzie oddaje dokument bez zmiany treści; to, do
    czego treść może odsyłać (numery, etykiety), zostaje tekstem, a uproszczenie jest opcją ze zgłoszeniem.
    Pierwszy odbiorca przenosi procedury i instrukcje, w których punkty są adresami („pkt 5.2 lit. b”). Skutek
    (MD-012): „3.”, „3)” i punktor to listy; „b)”, „IV.”, „2.1” to akapity z etykietą w tekście, z zachowaną
    głębokością; `Options.SimplifyListLabels` daje listę z samym numerem i `list-format-simplified` (w korpusie
    271 wpisów przy włączonej opcji).
14. ~~**Akapit bez numeru między pozycjami listy.**~~ Rozstrzygnięte 2026-11-29 (decyzja właściciela, według
    rekomendacji; część 6g): akapit bez numeru jest zapisany w pozycji listy, gdy jest wcięty co najmniej jak jej
    tekst, a ta sama lista idzie po nim dalej (MD-020); model niesie wcięcie każdego akapitu (`Paragraph.Indent`,
    PAR-024), a zapis jest zgłaszany jako `list-continuation-inferred`, bo plik przynależności nie podaje. Akapit
    po ostatniej pozycji zostaje poza listą. Pomiar: na zestawach publicznych 417 takich akapitów; z 332 różnic
    względem pandoc zostało 76 (akapity po ostatniej pozycji), a doszło 189 w drugą stronę (pandoc wciąga tylko
    przy identycznym wcięciu); `docs/differences.md`. Nierozstrzygnięte: tabela między pozycjami nadal kończy
    listę, bo model nie niesie wcięcia tabeli; do podjęcia, gdy odbiorca tego potrzebuje.
15. ~~**Wiersz nagłówka tabeli.**~~ Rozstrzygnięte 2026-12-12 (decyzja właściciela, według rekomendacji): pierwszy
    wiersz tabeli zostaje wierszem nagłówka GFM bez zgłoszenia (MD-014). Tło: tabela GFM musi mieć wiersz nagłówka,
    a plik nie mówi wiarygodnie, czy pierwszy wiersz nim jest (`w:tblHeader` oznacza tylko powtarzanie na stronach,
    a wyróżnienie pierwszego wiersza w stylu tabeli jest włączone prawie zawsze); treść zostaje, zmienia się
    wyróżnienie. Odrzucona możliwość: pusty wiersz nagłówka nad tabelą (tak pisze pandoc dla części tabel), co daje
    pusty wiersz w HTML. Wrócić, gdy odbiorca pokaże tabele, w których wyróżnienie pierwszego wiersza wprowadza
    w błąd.
16. **Kilka akapitów w komórce tabeli.** Komórka GFM to jeden wiersz, a podział wiersza w komórce wymagałby
    surowego HTML (`<br>`), którego wynik nie może zawierać (K6). Część 6c łączy akapity komórki odstępem
    i zgłasza `table-block-content` raz na tabelę (w korpusie 2640 tabel); granice akapitów w komórce giną.
    Możliwości: (a) jak dziś; (b) widoczny znak rozdziału zamiast odstępu; (c) podział wiersza w komórce jako
    rozszerzenie `gomdgo` (bez surowego HTML), wtedy zapis bez straty. Ocena z części 6e: pandoc zapisuje takie
    tabele jako surowy HTML, czego nam nie wolno, więc nie daje wzoru do naśladowania. Rekomendacja: (a) teraz,
    (c) rozważyć razem z `gomdgo`, jeśli odbiorca zgłosi tabele, w których granice akapitów mają znaczenie.

    *Rozpisane 2026-12-18.* **Co zależy od odpowiedzi:** wygląd wyniku Markdown dla co czwartej tabeli korpusu, wzorce
    `*.md` korpusu, pomiar K3 (zgodność tekstu z pandoc) i, przy (b) albo (c), zmiana kodu biblioteki z nową kampanią
    fuzzingu. Po 1.0 zmiana zapisu będzie zmianą zachowania, więc decyzję lepiej podjąć przed 1.0.

    **Co ginie przy (a):** komórka „Krok 1. Otwórz wniosek. Krok 2. Podpisz.” zapisana z dwóch akapitów wygląda jak
    jedno zdanie; lista w komórce staje się tekstem z etykietami („1. e • f”), a nagłówek w komórce zwykłym tekstem.
    Treść zostaje, giną granice. Opcja `OmitComplexTables` pozwala odbiorcy wziąć takie tabele z modelu.

    **Warianty szczegółowo:**
    (b) znak rozdziału zamiast odstępu, np. ` ¶ ` albo ` / `. Granica jest widoczna i odwracalna dla człowieka, ale
    znak wchodzi do treści (wyszukiwanie, porównanie z pandoc, który pisze tu surowy HTML, więc K3 dla tych bloków
    i tak nie porównuje tekstu jeden do jednego). Zmiana w `mdwriter` w jednym miejscu, wzorce korpusu do
    przepisania, nowe wymaganie; ok. 1–2 h bez kampanii.
    (c) podział wiersza w komórce jako rozszerzenie `gomdgo` (np. `\` na końcu linii wewnątrz komórki): zapis bez
    straty w łańcuchu rodziny, ale inne czytniki (GitHub, pandoc) pokażą znak dosłownie. Wymaga ADR i wydania
    `gomdgo`, potem zmiany pisarza; kilka godzin w dwóch repozytoriach.
    (d) wariant (a) z opcją pisarza dla (b) (`Options.CellParagraphSeparator`), domyślnie odstęp: nic się nie
    zmienia dla obecnych wywołań, odbiorca wybiera.

    **Rekomendacja:** (a) jak dziś do pierwszej skargi; jeśli przed 1.0 ma zapaść zmiana, to (d), bo nie zmienia
    domyślnego wyniku.

    **Pytanie do właściciela:** czy w dokumentach właściciela (zestaw 238 dokumentów) albo odbiorców granice akapitów
    w komórkach niosą znaczenie (kroki procedury w jednej komórce, listy w komórkach)? Jeśli tak: (b) domyślnie,
    (c) czy (d)?
17. ~~**Nazwy plików obrazów.**~~ Rozstrzygnięte 2026-11-29 (decyzja właściciela): obrazy są przechowywane razem
    z dokumentem (folder albo rekord wydania), nie we wspólnym katalogu, więc domyślny adres z nazwy części pakietu
    (`media/image1.png`, MD-015) zostaje, a `Write` nie czyta danych obrazów. Powody: wydanie dokumentu jest
    zamkniętą całością (kopiowanie, archiwizacja i usuwanie bez parsowania i bez liczenia odwołań), uprawnienia
    idą za dokumentem, a współdzielenie obrazów między dokumentami jest rzadkie. Odbiorca pilnuje, żeby adres
    zawierał wydanie (pamięć podręczna przeglądarki). Nazwy ze skrótu SHA-256 treści (plan etapu 6) nie wchodzą
    do biblioteki ([ADR 0006](0006-why-markdown.md)); funkcja pomocnicza najwcześniej w etapie 7 i tylko na prośbę odbiorcy, który trzyma obrazy
    wielu dokumentów razem; własne adresy daje `Options.ImageURL`.
18. **Jeden plik na wydanie: treść z obrazami w archiwum.** Właściciel nie chce zamykać drogi do trzymania pliku
    Markdown razem z obrazami w jednym pliku fizycznym (ZIP przez `gozipgo` albo inny kontener): nie zmienia to
    postulatów z ADR 0006 (wersje poza plikiem, porównywanie tekstu, wygląd osobno), oszczędza miejsce i daje
    jeden plik na wydanie, kosztem wyszukiwania i porównywania tekstu bez rozpakowania. Poza MVP: właściciel
    potwierdził 2026-11-29, że wersja zero nie łączy dokumentu i obrazów w jeden plik. Do rozstrzygnięcia,
    gdy temat wróci: czy to konwencja odbiorcy, czy pakiet w rodzinie (zapis i odczyt, nazwy wpisów, manifest
    z listą zasobów i raportem strat), czy przyjąć format zastany o tej budowie zamiast własnego, i czy wpis
    z tekstem zostaje nieskompresowany, żeby dało się go czytać bez rozpakowania. Rekomendacja: wrócić po 1.0
    z potrzebą konkretnego odbiorcy; do tego czasu wynik pisarza (tekst i adresy względne) pozostaje zgodny
    z każdą z tych dróg. *Stan 2026-12-18:* od odpowiedzi nie zależy teraz żadna praca; `Document.Resources`
    i `Options.ImageURL` pozwalają odbiorcy złożyć taki plik bez zmian w bibliotece.
19. ~~**Znaki z czcionek symbolowych.**~~ Rozstrzygnięte 2026-11-29 (decyzja właściciela, według rekomendacji):
    znaki krojów Symbol, Wingdings, Wingdings 2 i 3 oraz Webdings są w modelu znakami Unicode (PAR-023, część 6f):
    `w:sym` (`Symbol.Unicode`), tekst w kroju symbolicznym i punktory list. Tabele zamiany powstają z publicznych
    danych Unicode (`docx/testdata/symbols`, `docs/provenance.md`); znak bez odpowiednika i krój spoza tabel są
    zgłaszane jak dotąd (`symbol-font`). Pomiar: zgodność tekstu z pandoc na zestawach publicznych 98,67% → 98,84%,
    przyczyna „znak z czcionki symbolowej” 343 → 1 blok; w kilkunastu blokach pandoc pisze inny znak Unicode dla tego
    samego symbolu (`docs/differences.md`).

20. ~~**Domyślny limit liczby elementów (`Options.MaxElements`).**~~ Rozstrzygnięte 2026-12-01 (decyzja właściciela,
    według rekomendacji): wariant (b), 1 000 000 elementów. Pomiar po zmianie: zalew 10 mln pustych akapitów jest
    odrzucany po 0,3 s i 205 MB. Testy i narzędzia mierzące zestawy publiczne czytają bez limitu (`MaxElements: -1`).
    Tło decyzji: Pamięć modelu rośnie z liczbą elementów XML, nie
    z rozmiarem pliku: pusty akapit to 6 bajtów XML (po kompresji ułamek bajta) i około 200 bajtów modelu, więc plik
    100 KB może kazać zbudować model na gigabajty. Limit rozmiaru części (256 MiB) tego nie zatrzymuje. Część 7a
    wprowadziła limit elementów ze wszystkich części razem; do rozstrzygnięcia jest wartość domyślna. Pomiar
    (`docs/testing.md`): w 3100 dokumentach zestawów publicznych i korpusu własnego mediana to 862 elementy, pięć
    plików ma ponad 100 tys., jeden ponad 500 tys. (2,05 mln). Warianty: (a) 5 000 000, jak w pierwszej wersji części 7a: czyta wszystko, co
    mamy, ale dokument złośliwy jest odrzucany dopiero po około 1,7 s i 1,1 GB; (b) 1 000 000: 3099 z 3100, odrzucenie
    po około 0,4 s i 200 MB, największy plik wymaga podniesienia limitu przez wywołującego; (c) 250 000: 3097 z 3100,
    odrzucenie w granicach K5 (poniżej 1 s i 64 MB) także dla zalewu elementami. Kryterium K5 wymienia bomby ZIP,
    ścieżki, pętle i zagnieżdżenie; te przypadki mieszczą się w granicach przy każdym wariancie. Rekomendacja:
    (b) dla biblioteki, której typowe wejście to procedury i formularze, z jawnym podniesieniem limitu w narzędziach
    pomiarowych; do decyzji właściciela, bo zmienia to, które pliki czytamy bez ustawiania opcji.
21. ~~**Element `w:` spoza inwentarza: `unsupported-element` czy `unknown-element`.**~~ Rozstrzygnięte 2026-12-12
    (decyzja właściciela, według rekomendacji): wariant (a). Element z przestrzeni WordprocessingML, którego nie ma
    w inwentarzu, dostaje `unknown-element` z nazwą i przestrzenią nazw; `unsupported-element` zostaje dla elementów
    inwentarza (LOSS-003, zbiór `inventory` w `docx/elements.go` sprawdzany z inwentarzem przez
    `TestInventoryNames`). Tło: pomiar na dokumentach prywatnych (2026-12-07, `docs/testing.md`, „Dokumenty
    prywatne”) dał pięć razy `w:highlightCs` obok takiego samego `w:highlight` w dokumencie z generatora; czytnik
    zgłaszał go jako `unsupported-element`, bo rozróżniał kody tylko po przestrzeni nazw, a katalog
    (`docs/losses.md`) wiąże `unsupported-element` z inwentarzem. Kody są stałe od wydania, więc rozbieżność
    usunięta przed v0.1.0. Odrzucone: (b) zmiana katalogu zamiast kodu, bo wywołujący nie odróżniłby rzeczy znanej
    od rozszerzenia albo nowszej wersji formatu. Odłożone: (c) czytanie `w:highlightCs` bez straty, gdy taki
    element pojawi się w dokumentach z Worda.
22. **Droga do 1.0 bez odbiorcy.** (Dodane 2026-12-18.) [ADR 0008](0008-consumer-trial-before-1.0.md) zostawił
    próbę u pierwszego odbiorcy jako warunek 1.0, a odbiorców nadal nie ma. Bez decyzji projekt zostaje w 0.x bez
    określonego końca, a pytania 3 i 16 nie mają kogo zapytać.

    **Co zależy od odpowiedzi:** czy jest plan wydania 1.0 i co ono oznacza (od 1.0 API i kody strat są stałe:
    zmiana niezgodna wstecz to dopiero 2.0), czy pytania 3, 10 i 16 rozstrzygamy przed 1.0, oraz co robić teraz,
    gdy etapy 0–7 są zamknięte.

    **Warianty:**
    (a) czekać na odbiorcę, jak w ADR 0008. W tym czasie projekt utrzymuje się w 0.x (poprawki, zestawy publiczne,
    zależności rodziny), a nowych etapów nie zaczyna. Koszt: nic, ale nie wiadomo, jak długo.
    (b) właściciel jako pierwszy odbiorca: wybiera z zestawu własnego kilkanaście dokumentów typu procedura,
    instrukcja albo formularz, przenosi je do systemu z treścią w Markdown (albo do docelowego łańcucha `gomdgo`
    → HTML → `gopdfgo`) i zapisuje, co musiał poprawić ręcznie i co zgłosił raport strat. Warunek z ADR 0001
    („bez poprawek w kodzie”) sprawdza się wtedy na prawdziwym użyciu, a nie tylko na pomiarze `tools/compare`.
    Wymaga czasu właściciela (rzędu kilku godzin) i nowego ADR, które zastępuje 0008.
    (c) 1.0 po okresie publicznym: wydanie 1.0, gdy repozytorium jest publiczne od N tygodni (np. 8) bez zgłoszenia,
    które wymagałoby zmiany API albo kodów strat. Sprawdza stabilność API, nie przydatność dla odbiorców.
    (d) 1.0 bez dodatkowego warunku: K1–K9 w wersji z ADR 0008 wystarczają. Najszybsze, ale API zamraża się bez
    żadnego użytkownika, który by go użył.

    **Rekomendacja:** (b), bo jako jedyne sprawdza pierwotny cel projektu (przeniesienie procedur do Markdown
    z raportem strat), a przy okazji daje odpowiedzi na pytania 3 i 16. Jeśli właściciel nie ma na to czasu: (a).

    **Pytania do właściciela:**
    1. Który wariant (a)–(d)?
    2. Przy (b): czy w zestawie właściciela są dokumenty typu formularz (znaczniki pól, wiersze powtarzane), czy
       tylko procedury i instrukcje? Od tego zależy, czy próba obejmie też drugie użycie (formularze, pytanie 3).
    3. Czy przed 1.0 są potrzebne zmiany zakresu, które po 1.0 byłyby niezgodne wstecz (zmiana nazw w API, zmiana
       domyślnego zapisu: pytanie 16, domyślny limit elementów: pytanie 20)?
