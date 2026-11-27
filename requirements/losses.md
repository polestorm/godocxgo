# Wymagania: raport strat

Status: przyjęte

Przyjęte w etapie 1 (2026-11-27) w zakresie strat pakietu.

| Id | Wymaganie |
|---|---|
| LOSS-001 | Każdy kod straty, który zgłasza biblioteka, jest w katalogu `docs/losses.md`. |

Status: szkic

Zapisane w etapie 0 (2026-11-27) razem z katalogiem `docs/losses.md`.

| Id | Wymaganie |
|---|---|
| LOSS-002 | Każdy wpis podaje miejsce: nazwę części pakietu, ścieżkę bloku w modelu oraz wiersz i kolumnę w XML części. |
| LOSS-003 | Element spoza inwentarza daje `unknown-element` z nazwą i przestrzenią nazw; nigdy nie jest pomijany po cichu, a jego tekst nie trafia do wyniku bez zgłoszenia. |
| LOSS-004 | Raport jest kompletny i powtarzalny: ten sam plik daje te same wpisy w tej samej kolejności (kolejność dokumentu). |
| LOSS-005 | Wpisy tego samego kodu w jednym bloku nie są sklejane; ograniczenie liczby wpisów jest jawną opcją i samo jest zgłaszane. |
| LOSS-006 | Każdy kod z katalogu jest zgłaszany przez bibliotekę albo oznaczony w katalogu jako planowany (do przyjęcia przed 1.0). |
