# Wymagania: pakiet

Status: przyjęte

Przyjęte w etapie 0 (2026-11-27), z pomiarem na korpusie (`docs/testing.md`).

| Id | Wymaganie |
|---|---|
| PKG-001 | Archiwum czyta `gozipgo/zipreader` z opcjami `AllowVersionHostByte` i `AllowUnusedZip64` (ADR 0003, pkt 6) i żadnymi innymi poluzowaniami. Każdy dokument korpusu własnego jest czytany także w trybie ścisłym; dokumenty zestawów publicznych, których któryś tryb nie czyta, są wymienione z kodem błędu w `docs/results/zip-corpus.tsv`. |

Status: szkic

Do przeglądu w etapie 1, z ECMA-376 część 2 (OPC) w ręku.

| Id | Wymaganie |
|---|---|
| PKG-002 | Limity archiwum są ciaśniejsze niż domyślne `gozipgo` i mają wartości podane w dokumentacji `Options`; przekroczenie daje błąd `gozipgo` bez zmiany kodu. |
| PKG-003 | `[Content_Types].xml` i relacje wyznaczają część główną; nazwy części są porównywane bez względu na wielkość liter ASCII, a dwie części o nazwach równoważnych to błąd. |
| PKG-004 | Dokument w odmianie Strict i w odmianie Transitional daje ten sam model. |
| PKG-005 | Użycie opcji poluzowania archiwum trafia do raportu z kodem `zip-relaxed`. |
| PKG-006 | Makra, obiekty osadzone i relacje zewnętrzne są zgłaszane (`macros-dropped`, `embedded-object-dropped`, `external-relationship`); cel zewnętrzny nigdy nie jest pobierany. |
| PKG-007 | Plik zaszyfrowany hasłem (kontener OLE zamiast ZIP) daje osobny, stały kod błędu. |
