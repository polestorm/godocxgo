# 0003 Archiwum ZIP: `gozipgo`

Status: przyjęta · 2026-11-26 (decyzja właściciela)

## Kontekst

DOCX to pakiet OPC w archiwum ZIP, a dokumenty przychodzą z zewnątrz. Plan zakładał `archive/zip` z biblioteki
standardowej i własne limity (ADR 0001, pkt 8; etap 1). Sprawdzenie źródeł `archive/zip` (Go 1.26) pokazało, że
nakładka nie wystarczy: brak limitu liczby wpisów i łącznego rozmiaru, ścieżki `../` i powtórzone nazwy
przechodzą domyślnie, katalog centralny nie jest porównywany z nagłówkami lokalnymi, wpisy nachodzące na siebie
i dane bez wpisu nie są wykrywane, błędy nie mają stałych kodów, a zachowanie zmienia się z wersją Go.
Tego samego będzie potrzebował czytnik XLSX.

## Decyzja

1. Archiwum czytamy wyłącznie przez `github.com/polestorm/gozipgo/zipreader` (`../../../gozipgo`, ADR 0001 tamże):
   własna implementacja kontenera, tryb ścisły („jedna interpretacja albo odrzucenie”), limity domyślnie włączone,
   stałe kody błędów. `archive/zip` nie jest używany w bibliotece.
2. Reguła zależności: **zero cgo; zależności poza biblioteką standardową to wyłącznie moduły rodziny
   `goxmlgo` i `gozipgo`** (oba bez dalszych zależności). CI sprawdza listę modułów.
3. `godocxgo` jest pierwszym konsumentem `gozipgo`: etap 1 rusza po `gozipgo` v0.1.0 i `goxmlgo` v0.2.0. Braki
   zgłaszamy i naprawiamy w `gozipgo`, nie obchodzimy ich lokalnie.
4. Warstwa pakietu OPC (typy treści, relacje, nazwy części, równoważność nazw bez względu na wielkość liter)
   powstaje w `godocxgo` jako pakiet wewnętrzny `internal/opc`, bez zależności od modelu Worda, do wydzielenia do
   wspólnego modułu, gdy ruszy czytnik XLSX. Limity `gozipgo` ustawiamy tam ciaśniej niż domyślne (wartości
   w wymaganiach `PKG` i `SAFE` w etapie 1).
5. Kody błędów `gozipgo` przechodzą do wywołującego bez zmiany; raport strat ich nie dotyczy, bo archiwum
   odrzucone to błąd `Read`, a nie strata.

## Konsekwencje

+ zachowanie wobec złośliwych archiwów (K5, K6) jest opisane wymaganiami i testami `gozipgo`, a nie wersją Go;
+ `TestHostileArchives` w `godocxgo` sprawdza już tylko warstwę OPC i XML oraz to, że kody `gozipgo` docierają
  do wywołującego;
− dwie zależności zamiast jednej; odbiorca widzi `goxmlgo` i `gozipgo` w `go.sum` (oba z własnym pakietem dowodów);
− etap 1 czeka na dwa wydania; etap 0 (korpus, katalog strat, narzędzia) od nich nie zależy;
− czytnik ścisły może odrzucić dokument, który Word otwiera (np. z danymi przed archiwum): taki przypadek z korpusu
  opisujemy w `../differences.md` i decydujemy, czy włączyć nazwaną opcję poluzowania.

## Uzupełnienie 2026-11-27: opcje poluzowania w warstwie OPC

Pomiar na 3126 dokumentach (`TestZipCorpus`, `../testing.md`) pokazał cztery prawdziwe dokumenty LibreOffice, które
tryb ścisły odrzuca, a Word i `archive/zip` otwierają. Decyzja:

6. `internal/opc` otwiera archiwum z `AllowVersionHostByte` i `AllowUnusedZip64`. Obie opcje dotyczą pól, które nie
   zmieniają tego, które bajty są treścią wpisu (starszy bajt „wersji wymaganej” i pole ZIP64 z samymi zerami obok
   zwykłych rozmiarów), więc nie otwierają drogi do dwóch odczytań tego samego pliku. Każde użycie (`Reader.Relaxed`)
   trafia do raportu jako uwaga o pakiecie ze stałym kodem (katalog kodów w etapie 0/1), nigdy po cichu.
7. Pozostałych poluzowań nie włączamy: `AllowPrefix` i `UnflaggedNames` zostają ścisłe, a dokument z polem ścieżki
   Unicode niezgodnym z nazwą (`name-unicode-path`) jest odrzucany, bo to właśnie przypadek dwóch nazw jednego wpisu.
   Pliki zaszyfrowane (kontener OLE, nie ZIP) dają błąd `zip-no-directory-end`; rozpoznanie ich i osobny kod to
   sprawa warstwy OPC w etapie 1.
8. Lista dokumentów odrzucanych i ich kody: `../differences.md`, „Archiwum ZIP”; surowy wynik
   `../results/zip-corpus.tsv`.
