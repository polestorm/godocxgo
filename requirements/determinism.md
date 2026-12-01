# Wymagania: powtarzalność i wydajność

Status: przyjęte

Przyjęte w etapie 7 (2026-11-30).

| Id | Wymaganie |
|---|---|
| DET-001 | Ten sam plik daje te same bajty: dziesięć przebiegów odczytu i zapisu na każdym dokumencie korpusu własnego i na dokumencie z DET-003 daje ten sam Markdown, te same straty czytnika i pisarza (kod, część, ścieżka, miejsce, szczegół, w tej samej kolejności) i te same obrazy co do bajta (K8, `TestDeterministic`). Wynik nie zależy od kolejności map ani od czasu. |
| DET-002 | Markdown korpusu własnego i zestawów publicznych przeczytany przez `gomdgo` daje HTML, który po drugim przejściu jest taki sam (K8; `tools/check`, `TestWrittenCorpus`). |
| DET-003 | Dokument 200 stron z 50 obrazami (treść syntetyczna: na stronie nagłówek, sześć akapitów z wyróżnieniami i odnośnikiem, lista, przypis; co czwarta strona tabela 8 × 5 i obraz 64 KiB) jest czytany, zapisywany jako Markdown i oddaje wszystkie obrazy w czasie poniżej sekundy i z przyrostem pamięci poniżej 100 MB (K7, `TestLargeDocument`; liczby mierzy `BenchmarkCorpus`). |
