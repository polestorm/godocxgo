# Pytania otwarte

1. ~~**Skąd korpus.**~~ Rozstrzygnięte 2026-11-27: korpus własny buduje generator `tools/corpus` przez automatyzację
   Worda (Windows i macOS), z treścią wymyśloną i kontrolą danych osobowych; pliki i przepis są w repozytorium
   (`testdata/README.md`). Zestawy publiczne: pytanie 7.
2. ~~`encoding/xml` czy `goxsdgo/xmlreader`.~~ Rozstrzygnięte 2026-11-26: `xmlreader` z modułu `goxmlgo`
   ([ADR 0002](0002-xml-reader.md)).
3. **Odbiorca formularzy.** Czy rozpoznawanie znaczników pól (`[[Etykieta | typ | atrybuty]]`) robi odbiorca na modelu
   (rekomendacja: tak, składnia znaczników należy do odbiorcy), czy `godocxgo` oferuje ogólne „wyszukaj znaczniki
   według wyrażenia z mapą pozycji w tabelach”?
4. ~~**Numeracja nagłówków w Markdown.**~~ Rozstrzygnięte 2026-11-28 (decyzja właściciela): numer zostaje jako tekst
   („## 1.2 Zakres”), bo odsyłacze w treści („patrz pkt 4.2”) wskazują numer, a zgubiony numer to błąd merytoryczny,
   podczas gdy podwójny numer w szablonie z własną numeracją widać od razu. Opcja `DropHeadingNumbers` pomija numer
   i zgłasza `heading-number-dropped` (MD-002).
5. **ODT.** Czy czytnik OpenDocument Text (LibreOffice) wchodzi do zakresu jako druga warstwa wejścia do tego samego
   modelu? Rekomendacja: po 1.0, jeśli pojawi się odbiorca.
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
    w `tools/check` (przypięta do commita do czasu pierwszego wydania): każdy wzór korpusu i zestawów publicznych
    oraz 20 000 wzorów losowych przechodzi przez `gomathgo` w trybie ścisłym. Zostaje do zrobienia po wydaniu
    `gomdgo` v0.2.0: `tools/check` czyta wynik z `Config.Math` (dziś czyta go `gomdgo` v0.1.1, dla którego wzór
    jest zwykłym tekstem), a `tools/compare` bierze wzory z drzewa `gomdgo` zamiast z własnego rozpoznania
    dolarów. Kto składa wzór do PDF, rozstrzyga `gopdfgo` i `gomathgo` (etap SVG), nie ten projekt.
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
15. **Wiersz nagłówka tabeli.** Tabela GFM musi mieć wiersz nagłówka, a plik nie mówi wiarygodnie, czy pierwszy
    wiersz nim jest (`w:tblHeader` oznacza tylko powtarzanie na stronach, a wyróżnienie pierwszego wiersza w stylu
    tabeli jest włączone prawie zawsze). Część 6c zapisuje pierwszy wiersz jako nagłówek bez zgłoszenia (MD-014):
    treść zostaje, zmienia się wyróżnienie; w tabeli bez nagłówka (etykieta i wartość) pierwszy wiersz wyjdzie
    wyróżniony. Możliwość druga: pusty wiersz nagłówka nad tabelą (tak pisze pandoc dla części tabel), co daje
    pusty wiersz w HTML. Ocena z części 6e: porównanie z pandoc niczego tu nie rozstrzyga, bo w obu zapisach treść
    komórek jest ta sama (porównanie nie liczy pustego wiersza nagłówka). Rekomendacja: zostawić pierwszy wiersz
    jako nagłówek; wrócić, gdy odbiorca pokaże tabele, w których wyróżnienie pierwszego wiersza wprowadza w błąd.
16. **Kilka akapitów w komórce tabeli.** Komórka GFM to jeden wiersz, a podział wiersza w komórce wymagałby
    surowego HTML (`<br>`), którego wynik nie może zawierać (K6). Część 6c łączy akapity komórki odstępem
    i zgłasza `table-block-content` raz na tabelę (w korpusie 2640 tabel); granice akapitów w komórce giną.
    Możliwości: (a) jak dziś; (b) widoczny znak rozdziału zamiast odstępu; (c) podział wiersza w komórce jako
    rozszerzenie `gomdgo` (bez surowego HTML), wtedy zapis bez straty. Ocena z części 6e: pandoc zapisuje takie
    tabele jako surowy HTML, czego nam nie wolno, więc nie daje wzoru do naśladowania. Rekomendacja: (a) teraz,
    (c) rozważyć razem z `gomdgo`, jeśli odbiorca zgłosi tabele, w których granice akapitów mają znaczenie.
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
    z każdą z tych dróg.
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
21. **Element `w:` spoza inwentarza: `unsupported-element` czy `unknown-element`.** Pomiar na dokumentach prywatnych
    (2026-12-07, `docs/testing.md`, „Dokumenty prywatne”) dał jedną stratę bez wyjaśnienia w katalogu: dokument
    z generatora (nie z Worda) ma pięć razy `w:highlightCs w:val="yellow"` obok takiego samego `w:highlight`. Treść
    nie ginie (tekst i wyróżnienie przechodzą), pominięty jest tylko duplikat dla pisma złożonego. Elementu nie ma
    w inwentarzu (`requirements/inventory.tsv`, 322 elementy ze schematu), a czytnik zgłasza go jako
    `unsupported-element`, bo `parser.unsupported` (`docx/body.go`) rozróżnia kody tylko po przestrzeni nazw.
    Katalog (`docs/losses.md`) mówi co innego: `unsupported-element` to element inwentarza, `unknown-element`
    element spoza niego; komentarz stałej `LossUnknownElement` mówi o nieznanej przestrzeni nazw. Kody są stałe od
    wydania, więc rozbieżność trzeba usunąć przed v0.1.0. Warianty: (a) element `w:` spoza inwentarza dostaje
    `unknown-element` (czytnik sprawdza nazwę w tabelach elementów), komentarze stałych zgodne z katalogiem;
    (b) zostawić kod jak jest i poprawić katalog i komentarze (`unsupported-element` dla każdego elementu `w:`);
    (c) dodatkowo czytać `w:highlightCs` jako znany element bez straty, gdy ma tę samą wartość co `w:highlight`.
    Rekomendacja: (a), bo wywołujący odróżni wtedy rzecz znaną, ale nieprzeniesioną, od rozszerzenia albo nowszej
    wersji formatu; (c) dopiero, gdy taki element pojawi się w dokumentach z Worda. Zmiana dotyka kodu biblioteki,
    więc zrobić ją razem z innymi zmianami części 7d i puścić jedną kampanię fuzzingu przed wydaniem.
