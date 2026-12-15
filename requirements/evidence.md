# Wymagania: dowody

Status: przyjęte

Przyjęte w etapie 0 (2026-11-27).

| Id | Wymaganie |
|---|---|
| EVD-001 | Każde przyjęte wymaganie z `requirements/` ma co najmniej jeden test, który je wskazuje wierszem `REQ:`; każde odwołanie `REQ:` wskazuje wymaganie istniejące (K4). |
| EVD-002 | Każdy element, który według schematów ECMA-376 (część 4, Transitional) może wystąpić w dokumencie, przypisach, komentarzach, nagłówkach i stopkach, ma w `inventory.tsv` jeden werdykt: obsłużony (z wymaganiem), strata (z kodem z `docs/losses.md`) albo jeszcze bez werdyktu; lista elementów zgadza się ze schematem, gdy schematy są pobrane (K1). Przed 1.0 liczba elementów bez werdyktu wynosi zero. |
| EVD-003 | Pakiet dowodów (`tools/evidence`, opis w `docs/evidence.md`) powstaje jednym poleceniem z repozytorium: uruchamia testy wszystkich modułów i zestawia macierz śledzenia (każde wymaganie, testy, które je wskazują, wynik każdego w tym przebiegu), tabelę K1–K9 ze stanem wyliczonym z wyników i plików repozytorium, dziennik fuzzingu z godzinami liczonymi do K5, zależności biblioteki z sumami, listę decyzji i pytań otwartych oraz surowe wyniki przebiegów. Kryterium, którego test nie przeszedł albo nie biegł, nie jest spełnione; to, czego pakiet nie może zmierzyć (godziny fuzzingu do zebrania), jest pokazane jako otwarte; zestaw dokumentów właściciela, który w wersjach 0.x zastępuje próbę u odbiorcy (K8, ADR 0008), jest mierzony poza pakietem, a pakiet odsyła do tego pomiaru. Pakiet nie zawiera danych spoza repozytorium: zmienne `GODOCXGO_*` nie przechodzą do przebiegów, więc korpus prywatny nie jest czytany; narzędzie nie sięga do sieci, nie uruchamia fuzzingu ani pandoc (K9). |
