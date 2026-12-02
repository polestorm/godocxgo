# 0007 Najniższa wersja Go: 1.26

Status: przyjęta · 2026-11-27 (decyzja właściciela dla całej rodziny go*go); zapisana jako ADR 2026-12-02

## Kontekst

Rodzina go*go miała dotąd moduły z najniższą wersją Go 1.22. godocxgo od pierwszego commita deklaruje `go 1.26`
(zapis w `.claude/CLAUDE.md`), ale decyzja nie miała własnego rekordu. Projekt nie ma jeszcze wydania, więc nie ma
wersji dla starszego Go, którą trzeba by utrzymywać.

## Decyzja

- Każdy `go.mod` (moduł główny i moduły w `tools/`) ma `go 1.26` albo `go 1.26.x`.
- CI (`.github/workflows/test.yml`) testuje macierz Go `["1.26", "stable"]` na Linuksie i macOS.
- README podaje „Requires Go 1.26 or newer”. Pierwsze wydanie, v0.1.0, wymaga już Go 1.26; tagów nie przesuwamy.

## Skutki

Kod może używać biblioteki standardowej i języka z Go 1.26 bez warunków kompilacji. Podniesienie najniższej wersji
w przyszłości to nowy ADR, który ten zastępuje.
