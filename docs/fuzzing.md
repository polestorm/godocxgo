# Dziennik fuzzingu

Kryterium K5 (ADR 0001): fuzzery bez paniki i bez naruszenia niezmienników przez co najmniej 24 h łącznie na
kandydacie do wydania. Kampanię prowadzi `tools/fuzz` (przeniesione z `gozipgo` w etapie 0); każdy przebieg dopisuje
tu jeden wiersz.

## Gdzie wolno uruchamiać

1. **Synology „StormSyn”** (DS224+, x86_64, 4 rdzenie Celeron J4125): wybór domyślny. Na serwerze nie ma Go:
   binarki testów buduje się na Macu (`GOOS=linux GOARCH=amd64 go test -c`), kopiuje z `testdata/fuzz` i danymi
   startowymi do `~/fuzz/godocxgo/<commit>/` i zleca przez wspólną kolejkę `~/fuzz/queue.sh` (jedna kampania naraz
   dla wszystkich projektów, `-test.parallel` najwyżej 4).
2. **Mac tylko w nocy (00:00–07:00) i na zasilaniu sieciowym**, z `-fuzztime` dobranym tak, żeby skończyć przed 07:00.
3. W pozostałych przypadkach kampania czeka w kolejce.

Lokalnie zawsze wolno: `go test` z wejściami regresji (bez `-fuzz`) oraz krótki przebieg sprawdzający poprawkę
(≤ 2 min, `-parallel 2`, `-fuzzminimizetime 1s`).

## Narzędzie

```sh
go -C tools/fuzz run . -root ../.. -list                       # fuzzery znalezione w module
go -C tools/fuzz run . -root ../.. -pack ../../out/fuzzpack    # binarki linux/amd64, run.sh, out/fuzzpack.tar.gz
tar czf - -C out/fuzzpack . | ssh <serwer> 'mkdir -p ~/fuzz/godocxgo/<commit> && tar xzf - -C ~/fuzz/godocxgo/<commit>'
ssh <serwer> 'nohup setsid ~/fuzz/queue.sh ~/fuzz/godocxgo/<commit> >/dev/null 2>&1 &'
go -C tools/fuzz run . -root ../.. -import journal.tsv         # wiersze z serwera do tabeli „Przebiegi”
go -C tools/fuzz run . -root ../.. -only ZipPackage -duration 2m -parallel 2   # tylko krótkie sprawdzenie lokalne
```

Do K5 liczą się wiersze tabeli „Przebiegi” z wynikiem „ok”, z czystego drzewa, na commicie kandydata albo na
commicie o tym samym kodzie biblioteki.

## Fuzzery i niezmienniki

| Fuzzer | Pakiet | Niezmiennik | Od etapu |
|---|---|---|---|
| `FuzzZipPackage` | `internal/opc` | bez paniki; wynik to odczyt wszystkich wpisów albo błąd `zipreader` ze stałym kodem; archiwum czytane ściśle jest czytane także z opcjami warstwy OPC | 0 |
| `FuzzRead` | `docx` | bez paniki; błąd to `*docx.Error` albo `*zipreader.Error`; drugi odczyt tych samych bajtów daje ten sam dokument, te same straty i ten sam błąd | 1 |
| `FuzzWrite` | `mdwriter` | dowolna treść `w:body` i dowolne definicje numeracji: bez paniki; dwa zapisy dają te same bajty i straty; wynik w postaci kanonicznej (bloki, końce wiersza, bez znaków sterujących), każdy znak `<` z ukośnikiem albo jako początek adresu odnośnika (bez surowego HTML); kody strat z katalogu pisarza; wynik najwyżej 1024 razy większy niż treść i 64 KiB (MD-022, od części 7a) | 6b |

Wejścia startowe: dokumenty minimalne z `internal/docxtest` i korpus własny (`testdata/corpus`).

## Znaleziska

| Data | Fuzzer | Wejście | Co pokazało | Poprawka |
|---|---|---|---|---|
| 2026-11-30 | `FuzzWrite` | `mdwriter/testdata/fuzz/FuzzWrite/201b17c4bb915034` (akapit z samym znakiem U+007F) | znak sterujący U+007F, który XML dopuszcza w tekście, trafiał do wyniku bez zmiany | w tekście zapisywany jako odstęp (MD-003); wejście zostaje jako przypadek regresji |

## Przebiegi

Ta tabela musi być ostatnia w pliku: `tools/fuzz` dopisuje wiersze na jego końcu.

| Data | Commit | Host i sprzęt | Fuzzer | Czas zegarowy | Wykonania | Wynik |
|---|---|---|---|---|---|---|
| 2026-11-29 11:59 | `b5fc363` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzRead` (./docx) | 6m43s | 15158214 | ok |
| 2026-11-29 12:05 | `b5fc363` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzZipPackage` (./internal/opc) | 6m42s | 934838 | ok |
| 2026-11-29 12:12 | `b5fc363` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzWrite` (./mdwriter) | 6m42s | 1423236 | ok |
| 2026-11-29 14:12 | `68d504b` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzRead` (./docx) | 5m2s | 2452996 | ok |
| 2026-11-29 14:17 | `68d504b` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzZipPackage` (./internal/opc) | 5m2s | 937792 | ok |
| 2026-11-29 14:22 | `68d504b` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzWrite` (./mdwriter) | 5m2s | 321400 | ok |
| 2026-11-30 10:41 | `6df59a1` | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzRead` (./docx) | 9m3s | 7340876 | ok |
| 2026-11-30 10:50 | `6df59a1` | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzWrite` (./mdwriter) | 9m2s | 1609740 | ok |
