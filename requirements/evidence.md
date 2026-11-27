# Wymagania: dowody

Status: przyjęte

Przyjęte w etapie 0 (2026-11-27).

| Id | Wymaganie |
|---|---|
| EVD-001 | Każde przyjęte wymaganie z `requirements/` ma co najmniej jeden test, który je wskazuje wierszem `REQ:`; każde odwołanie `REQ:` wskazuje wymaganie istniejące (K4). |
| EVD-002 | Każdy element, który według schematów ECMA-376 (część 4, Transitional) może wystąpić w dokumencie, przypisach, komentarzach, nagłówkach i stopkach, ma w `inventory.tsv` jeden werdykt: obsłużony (z wymaganiem), strata (z kodem z `docs/losses.md`) albo jeszcze bez werdyktu; lista elementów zgadza się ze schematem, gdy schematy są pobrane (K1). Przed 1.0 liczba elementów bez werdyktu wynosi zero. |

Status: szkic

| Id | Wymaganie |
|---|---|
| EVD-003 | Pakiet dowodów (`tools/evidence`) zestawia wymagania, testy i wynik ostatniego przebiegu w jednym dokumencie, bez danych spoza repozytorium (K9). |
