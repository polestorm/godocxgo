# 0008 Próba u odbiorcy przed 1.0, nie przed 0.1.0

Status: przyjęta · 2026-12-15 (decyzja właściciela)

## Kontekst

K8 w [ADR 0001](0001-scope-and-acceptance.md) wymaga, żeby zestaw próbny pierwszego odbiorcy przeszedł bez zmian
w kodzie. Projekt nie ma na razie odbiorców, więc tej części K8 nie da się sprawdzić, a pozostałe kryteria są
spełnione: K5 na kodzie biblioteki z `d42f49f` (49,5 h rdzenia, powtórzone na linux/arm64 i linux/amd64 2026-12-14),
K1–K4, K6, K7 i K9 w pakiecie dowodów. Czekanie na odbiorcę wstrzymałoby wydanie bez końca, a wersja 0.x i tak nie
obiecuje stabilnego API.

Jest zestaw, który najlepiej przybliża próbę u odbiorcy: 238 dokumentów właściciela (dokumentacje programów,
instrukcje użytkownika, wnioski, umowy), mierzonych lokalnie tym samym narzędziem co zestawy publiczne
(`docs/testing.md`, „Dokumenty prywatne”). Pierwszy pomiar (2026-12-07) znalazł błąd (`w:sym` w zwykłym kroju),
poprawiony przed kampanią fuzzingu.

## Decyzja

1. Dla wersji 0.x trzecią część K8 („zestaw próbny pierwszego odbiorcy bez zmian w kodzie”) zastępuje **zestaw
   dokumentów właściciela bez zmian w kodzie**: pomiar `tools/compare -list` na kodzie biblioteki kandydata nie
   znajduje błędu, który wymagałby poprawki biblioteki (panika, dokument odrzucony, choć pandoc go czyta, zła treść
   jak U+FFFD w miejscu znaku, surowy HTML). Różnice opisane w `docs/differences.md` błędami nie są.
2. Wynik jest niepowtarzalny z zewnątrz (dane prywatne), więc do repozytorium trafiają tylko liczby i kody strat,
   jak dotąd; publicznym odpowiednikiem są zestawy pobierane (`testdata/sources.json`).
3. Próba u pierwszego odbiorcy zostaje warunkiem wydania **1.0**, w brzmieniu z ADR 0001.
4. Pakiet dowodów podaje K8 jako spełnione, gdy przechodzą `TestDeterministic` i `TestWrittenCorpus`, z odesłaniem
   do tego ADR i do datowanego pomiaru zestawu właściciela; pakiet nie czyta danych prywatnych, więc tej części nie
   sprawdza sam.

## Konsekwencje

+ v0.1.0 może wyjść teraz; kolejne wersje 0.x przed każdym wydaniem powtarzają pomiar zestawu właściciela;
− zestaw właściciela nie zawiera procedur i formularzy odbiorców (pierwotny cel projektu), więc znakowanie pól
  formularzy i wiersze powtarzane w tabelach sprawdzi dopiero odbiorca;
− K8 w pakiecie dowodów opiera się na pomiarze, którego czytelnik z zewnątrz nie powtórzy.
