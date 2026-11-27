# Wymagania: bezpieczeństwo

Status: przyjęte

Przyjęte w etapie 1 (2026-11-27).

| Id | Wymaganie |
|---|---|
| SAFE-001 | Pakiety biblioteki (`docx`, `mdwriter`, `internal/opc`) nie importują `os`, `net`, `net/http`, `os/exec`, `syscall`, `unsafe`, `plugin`, `archive/zip`, `compress/flate`, `encoding/xml` ani `fmt` (wciąga `os`); test sprawdza importy plików biblioteki bez testów. Jedyne wejście to `io.ReaderAt` podany przez wywołującego. |
| SAFE-002 | Żadna funkcja publiczna nie panikuje dla żadnego wejścia; błąd o pliku to `*docx.Error` albo `*zipreader.Error` ze stałym kodem; ten sam plik daje ten sam wynik. Sprawdza to fuzzer `FuzzRead` (kampanie: `docs/fuzzing.md`) na wejściach startowych przy każdym `go test`. |

Status: szkic

| Id | Wymaganie |
|---|---|
| SAFE-003 | Limity XML części treści (głębokość, rozmiary, encje) mają wartości z dokumentacji `Options`; dokument złośliwy jest odrzucany w ograniczonym czasie i pamięci (`TestHostileArchives`, etap 7). |
| SAFE-004 | Markdown nie zawiera surowego HTML, a adresy mają schemat z listy dozwolonych (etap 6, `tools/check`). |
