# Wymagania: raport strat

Status: przyjęte

LOSS-001 przyjęte w etapie 1, LOSS-002 do 004 w etapie 2 (2026-11-27).

| Id | Wymaganie |
|---|---|
| LOSS-001 | Każdy kod straty, który zgłasza biblioteka, jest w katalogu `docs/losses.md`. |
| LOSS-002 | Wpis o treści podaje miejsce: nazwę części pakietu, ścieżkę elementu w XML części (nazwy elementów z numerem wśród rodzeństwa o tej samej nazwie) oraz wiersz i kolumnę. Wpis o pakiecie podaje część. |
| LOSS-003 | Element, którego czytnik nie przenosi, nigdy nie jest pomijany po cichu: element z inwentarza (`requirements/inventory.tsv`) daje `unsupported-element` z nazwą, a element spoza inwentarza (z przestrzeni WordprocessingML, ale nieznany schematowi, albo z przestrzeni nieznanej i nieoznaczonej jako pomijalna) `unknown-element` z nazwą i przestrzenią nazw; jego treść nie trafia do modelu. Wyjątki są wymienione w wymaganiach (PAR-010, PAR-020, PAR-021, PAR-015). |
| LOSS-004 | Raport jest powtarzalny: ten sam plik daje te same wpisy w tej samej kolejności (straty pakietu, potem treść w kolejności dokumentu). |

Status: szkic

| Id | Wymaganie |
|---|---|
| LOSS-005 | Wpisy tego samego kodu w jednym bloku nie są sklejane; ograniczenie liczby wpisów jest jawną opcją i samo jest zgłaszane. |
| LOSS-006 | Każdy kod z katalogu jest zgłaszany przez bibliotekę albo oznaczony w katalogu jako planowany (do przyjęcia przed 1.0). |
