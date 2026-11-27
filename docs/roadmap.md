# Plan

Szacunki z 2026-11-26, w godzinach pracy z asystentem. Kryteria zakończenia całości: ADR 0001, kryteria K1–K9.

| Etap | Zakres | Szacunek | Stan |
|---|---|---|---|
| 0 | infrastruktura: korpus i jego opis (pytanie 1), generator minimalnych dokumentów, inwentarz elementów ze schematów ECMA-376, katalog kodów strat (`docs/losses.md`), test pokrycia wymagań, szkielet fuzzingu, `tools/compare` (pandoc), `tools/check` (`gomdgo`) | 5–8 h | zrobione 2026-11-27; zostały warianty korpusu z Google Docs i WPS oraz trzy elementy korpusu robione ręcznie (`testdata/README.md`) |
| 1 | (po `goxmlgo` v0.2.0 i `gozipgo` v0.1.0; ADR 0002, 0003) pakiet OPC (`internal/opc`): archiwum przez `gozipgo` z limitami, `[Content_Types].xml`, relacje, część główna, tryby Strict i Transitional, metadane `docProps`, wykrywanie makr, OLE i relacji zewnętrznych | 4–6 h | zrobione 2026-11-27: 3096 z 3098 pakietów korpusu otwartych w całości (`docs/testing.md`) |
| 2 | akapity i przebiegi: style z dziedziczeniem, formatowanie bezpośrednie, łączenie przebiegów, tekst akapitu, nagłówki (konspekt, wbudowane style), podziały, tabulatory, znaki specjalne, `w:sym`, pola, zakładki, odnośniki | 8–12 h | zrobione 2026-11-27: 203 776 akapitów z 3092 dokumentów korpusu, 77 z 322 elementów z werdyktem (`docs/testing.md`) |
| 3 | numeracja i listy: `numbering.xml`, poziomy, wznawianie, listy wielopoziomowe, numerowane nagłówki | 6–9 h | zrobione 2026-11-27: 83 459 akapitów korpusu z numeracją, etykiety dokumentów próbnych zgodne z Wordem (`docs/testing.md`) |
| 4 | tabele: siatka, `gridSpan`, `vMerge`, tabele zagnieżdżone, komórki z wieloma akapitami; zapis GFM albo strata według opcji | 6–9 h | czytanie zrobione 2026-11-27: 9698 tabel i 113 342 komórki korpusu w modelu (`docs/testing.md`); zapis GFM i jego straty razem z etapem 6 |
| 5 | reszta treści: obrazy (DrawingML inline i zakotwiczone, VML w starszych plikach), przypisy, przypisy końcowe, komentarze, zmiany śledzone, kontrolki treści, nagłówki i stopki, pola tekstowe | 8–12 h | — |
| 6 | `mdwriter`: postać kanoniczna, escapowanie, opcje (przypisy, numeracja nagłówków, tabele), obrazy jako zasoby z SHA-256, raport strat | 5–8 h | — |
| 7 | utwardzanie i odbiór: złośliwe archiwa, fuzzing, wydajność, porównanie z pandoc, `differences.md`, pakiet dowodów, próba u odbiorcy | 5–8 h | — |
| | **razem** | **47–72 h** | |

Po 1.0: zapis DOCX (edycja istniejącego dokumentu, potem nowy dokument z modelu), osobnymi decyzjami: ADR 0004.

Rozmiar docelowy: 5–7 tys. linii kodu bez testów.

Kolejność: etap 2 potrzebuje pakietu z etapu 1; etapy 3, 4 i 5 można prowadzić w dowolnej kolejności po etapie 2; etap 6
zaczyna się z akapitem i nagłówkiem i rośnie razem z 3–5.
