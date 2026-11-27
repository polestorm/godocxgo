# Wymagania

Każde wymaganie ma identyfikator `PREFIKS-nnn`. Testy i pliki korpusu odwołują się do nich przez `REQ: PREFIKS-nnn`;
test `TestRequirementsCovered` sprawdza pokrycie w obie strony.

| Prefiks | Plik | Zakres |
|---|---|---|
| `PKG` | `package.md` | ZIP, typy treści, relacje, Strict i Transitional, metadane, makra, OLE, relacje zewnętrzne |
| `PAR` | `paragraphs.md` | akapity, przebiegi, style i dziedziczenie, nagłówki, pola, zakładki, odnośniki, znaki specjalne |
| `LST` | `lists.md` | numeracja, poziomy, wznawianie, numerowane nagłówki |
| `TBL` | `tables.md` | siatka, scalenia, zagnieżdżenia, zapis GFM, straty |
| `OBJ` | `objects.md` | obrazy, przypisy, komentarze, zmiany śledzone, kontrolki treści, nagłówki i stopki, pola tekstowe |
| `MD` | `markdown.md` | postać kanoniczna, escapowanie, opcje, zasoby |
| `LOSS` | `losses.md` | kody strat, miejsce, kompletność raportu |
| `SAFE` | `safety.md` | limity, brak sieci, złośliwe archiwa |
| `DET` | `determinism.md` | powtarzalność, idempotencja, wydajność |
| `EVD` | `evidence.md` | pokrycie wymagań, inwentarz elementów, pakiet dowodów (K1, K4, K9) |

Wymaganie wskazuje rozdział ECMA-376 (np. „17.3.1.22 pStyle”). Pliki powstają razem z etapami w `../docs/roadmap.md`.

Werdykt dla każdego elementu ze schematów ECMA-376 trzyma `inventory.tsv` (K1, `TestElementInventory`).

## Szkic a wymaganie przyjęte

Plik ma wiersz `Status: szkic` albo `Status: przyjęte` (dokładnie te słowa, nic więcej w wierszu); wiersz dotyczy tabel
pod nim, do następnego takiego wiersza, więc jeden plik może mieć tabelę przyjętą i tabelę szkiców. Etap zaczyna się od
przeglądu swoich szkiców z tekstem ECMA-376 w ręku i zmiany statusu. `TestRequirementsCovered` wymaga testu tylko dla
wymagań przyjętych, ale odwołanie `REQ:` do nieistniejącego identyfikatora jest błędem zawsze. Identyfikator raz
przyjęty nie zmienia znaczenia; wymaganie wycofane zostaje w pliku z dopiskiem.
