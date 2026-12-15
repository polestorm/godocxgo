# Dziennik fuzzingu

Kryterium K5 (ADR 0001): fuzzery bez paniki i bez naruszenia niezmienników przez co najmniej 24 h łącznie na
kandydacie do wydania. Kampanię prowadzi `tools/fuzz` (przeniesione z `gozipgo` w etapie 0); każdy przebieg dopisuje
tu jeden wiersz.

## Gdzie wolno uruchamiać

Kolejność maszyn, wspólną kolejkę `~/fuzz/queue.sh` i limity workerów podają reguły wspólne rodziny (stacje do
fuzzingu darwin/arm64, potem serwer linux/amd64, Mac właściciela tylko w nocy na zasilaniu sieciowym). Kampania
trafia na tę stację, na której skończy się wcześniej.

Lokalnie zawsze wolno: `go test` z wejściami regresji (bez `-fuzz`) oraz krótki przebieg sprawdzający poprawkę
(≤ 2 min, `-parallel 2`, `-fuzzminimizetime 1s`).

## Jak liczymy czas

Do K5 liczą się godziny rdzenia (reguła rodziny z 2026-12-01): czas zegarowy przebiegu × liczba jego procesów
roboczych × współczynnik stacji (1 na M5 Pro i M6; na PGX liczy się 10 szybkich rdzeni z 20). Ta sama praca podzielona
między rdzenie albo stacje liczy się tak samo jak na jednym rdzeniu, bo każdy proces ma rdzeń dla siebie. Godziny
różnych fuzzerów się sumują. Do 2026-12-08 projekt liczył czas zegarowo, bez mnożenia przez procesy; od 2026-12-12
tabela niżej ma kolumny „Procesy” i „Godziny rdzenia” (wcześniejsze kampanie na stacjach: 2 procesy na fuzzer,
przebiegi lokalne bez zapisanej liczby procesów nie liczą się do K5).

Kampania kandydata wykonuje tę samą pracę co kampanie z 2026-12-03 do 2026-12-08 (trzy fuzzery po 8 h 10 min
z dwoma procesami, około 49 godzin rdzenia), ale rozłożoną na więcej rdzeni i na obie stacje, żeby skończyła się
w kilka godzin: na M5 Pro trzy fuzzery po 4 procesy, na M6 trzy fuzzery po 2 procesy, każdy przez 2 h 45 min.

## Narzędzie

Na stacji z Go (kampania kandydata): kod commita i katalog `vendor` trafiają do `src/`, a `tools/fuzz/run.sh` buduje
tam binarki z `-fuzz=Fuzz` (instrumentacja pokrycia) i uruchamia fuzzery. Stacja nie ma poświadczeń do repozytoriów.

```sh
mkdir -p job/src && git archive <commit> | tar xf - -C job/src && (cd job/src && go mod vendor) && cp tools/fuzz/run.sh job/
tar czf - -C job . | ssh <stacja> 'mkdir -p ~/fuzz/godocxgo/<commit> && tar xzf - -C ~/fuzz/godocxgo/<commit>'
ssh <stacja> 'nohup ~/fuzz/queue.sh ~/fuzz/godocxgo/<commit> >/dev/null 2>&1 &'
go -C tools/fuzz run . -root ../.. -import journal.tsv -host "<host i sprzęt>"   # wiersze work/journal.tsv do tabeli „Przebiegi”
```

Kampanię rozłożoną na stacje i rdzenie składa rodzinny `mkjob.sh` z `fuzzboard` (osobne zadanie na każdą stację,
z liczbą procesów na fuzzer i minutami); jego `run.sh` po pauzie dokańcza tylko brakujący czas. Import czyta oba
układy dziennika: `tools/fuzz/run.sh` (7 kolumn, procesy z `-procs`, domyślnie 2) i `mkjob.sh` (10 kolumn,
z procesami, współczynnikiem godzin rdzenia i stacją); odcinek przerwany pauzą jest przebiegiem bez błędu.

Pozostałe tryby narzędzia:

```sh
go -C tools/fuzz run . -root ../.. -list                       # fuzzery znalezione w module
go -C tools/fuzz run . -root ../.. -pack ../../out/fuzzpack    # paczka z binarkami dla serwera bez Go (linux/amd64)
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
| 2026-12-03 | `FuzzWrite` | `mdwriter/testdata/fuzz/FuzzWrite/244a9ecf9a1d4db8` (numeracja z `w:lvlText w:val="\x7f"`) | ten sam znak w etykiecie numeracji zapisanej jako tekst trafiał do wyniku bez zmiany (kampania na `09ec6de`, stacja M6, po 1 h 35 min) | w etykiecie też zapisywany jako odstęp (MD-003); wejście zostaje jako przypadek regresji |

## Przebiegi

Ta tabela musi być ostatnia w pliku: `tools/fuzz` dopisuje wiersze na jego końcu.

| Data | Commit | Host i sprzęt | Fuzzer | Czas zegarowy | Procesy | Godziny rdzenia | Wykonania | Wynik |
|---|---|---|---|---|---|---|---|---|
| 2026-11-29 11:59 | `b5fc363` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzRead` (./docx) | 6m43s | — | — | 15158214 | ok |
| 2026-11-29 12:05 | `b5fc363` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzZipPackage` (./internal/opc) | 6m42s | — | — | 934838 | ok |
| 2026-11-29 12:12 | `b5fc363` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzWrite` (./mdwriter) | 6m42s | — | — | 1423236 | ok |
| 2026-11-29 14:12 | `68d504b` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzRead` (./docx) | 5m2s | — | — | 2452996 | ok |
| 2026-11-29 14:17 | `68d504b` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzZipPackage` (./internal/opc) | 5m2s | — | — | 937792 | ok |
| 2026-11-29 14:22 | `68d504b` (zmiany) | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzWrite` (./mdwriter) | 5m2s | — | — | 321400 | ok |
| 2026-11-30 10:41 | `6df59a1` | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzRead` (./docx) | 9m3s | — | — | 7340876 | ok |
| 2026-11-30 10:50 | `6df59a1` | lokalnie (darwin/arm64, 10 rdzeni) | `FuzzWrite` (./mdwriter) | 9m2s | — | — | 1609740 | ok |
| 2026-12-03 13:11 | `09ec6de` | stacja M6 (Apple M6, 12 rdzeni, darwin/arm64) | `FuzzWrite` (./mdwriter) | 1h35m8s | 2 | 3h10m16s | 14795987 | **błąd**: FAIL rc=1 input=mdwriter/testdata/fuzz/FuzzWrite/244a9ecf9a1d4db8 |
| 2026-12-03 13:11 | `09ec6de` | stacja M6 (Apple M6, 12 rdzeni, darwin/arm64) | `FuzzRead` (./docx) | 8h10m1s | 2 | 16h20m2s | 305060889 | ok |
| 2026-12-03 13:11 | `09ec6de` | stacja M6 (Apple M6, 12 rdzeni, darwin/arm64) | `FuzzZipPackage` (./internal/opc) | 8h10m1s | 2 | 16h20m2s | 1482791001 | ok |
| 2026-12-05 13:42 | `8619229` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64) | `FuzzRead` (./docx) | 8h10m0s | 2 | 16h20m0s | 277747855 | ok |
| 2026-12-05 13:42 | `8619229` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64) | `FuzzZipPackage` (./internal/opc) | 8h10m0s | 2 | 16h20m0s | 1108594425 | ok |
| 2026-12-05 13:42 | `8619229` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64) | `FuzzWrite` (./mdwriter) | 8h10m1s | 2 | 16h20m2s | 127468968 | ok |
| 2026-12-08 03:17 | `f33228d` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64) | `FuzzWrite` (./mdwriter) | 8h10m1s | 2 | 16h20m2s | 125343629 | ok |
| 2026-12-08 03:17 | `f33228d` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64) | `FuzzZipPackage` (./internal/opc) | 8h10m2s | 2 | 16h20m4s | 1122027636 | ok |
| 2026-12-08 03:17 | `f33228d` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64) | `FuzzRead` (./docx) | 8h10m2s | 2 | 16h20m4s | 293881330 | ok |
| 2026-12-12 11:34 | `d42f49f` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64) | `FuzzWrite` (./mdwriter) | 2h45m1s | 4 | 11h0m4s | 70145107 | ok |
| 2026-12-12 11:34 | `d42f49f` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64) | `FuzzZipPackage` (./internal/opc) | 2h45m2s | 4 | 11h0m8s | 463561261 | ok |
| 2026-12-12 11:34 | `d42f49f` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64) | `FuzzRead` (./docx) | 2h45m2s | 4 | 11h0m8s | 140238716 | ok |
| 2026-12-12 11:34 | `d42f49f` | stacja M6 (Apple M6, 12 rdzeni, darwin/arm64) | `FuzzZipPackage` (./internal/opc) | 2h45m1s | 2 | 5h30m2s | 359205389 | ok |
| 2026-12-12 11:34 | `d42f49f` | stacja M6 (Apple M6, 12 rdzeni, darwin/arm64) | `FuzzWrite` (./mdwriter) | 2h45m1s | 2 | 5h30m2s | 34293788 | ok |
| 2026-12-12 11:34 | `d42f49f` | stacja M6 (Apple M6, 12 rdzeni, darwin/arm64) | `FuzzRead` (./docx) | 2h45m2s | 2 | 5h30m4s | 35765199 | ok |
| 2026-12-13 20:53 | `0812b58` | pgx1 (linux/arm64, GB10) | `FuzzZipPackage` (./internal/opc) | 4h57m0s | 6 | 16h30m0s | 1222204706 | ok |
| 2026-12-13 20:53 | `0812b58` | pgx1 (linux/arm64, GB10) | `FuzzRead` (./docx) | 4h57m0s | 6 | 16h30m0s | 486375956 | ok |
| 2026-12-13 20:53 | `0812b58` | pgx1 (linux/arm64, GB10) | `FuzzWrite` (./mdwriter) | 4h57m0s | 6 | 16h30m0s | 99237657 | ok |
| 2026-12-13 22:33 | `0812b58` | E16 (linux/amd64, Core Ultra 7 155H, WSL2) | `FuzzZipPackage` (./internal/opc) | 12s | 3 | 20s | 1006 | ok |
| 2026-12-13 22:33 | `0812b58` | E16 (linux/amd64, Core Ultra 7 155H, WSL2) | `FuzzRead` (./docx) | 12s | 3 | 20s | 106266 | ok |
| 2026-12-13 22:33 | `0812b58` | E16 (linux/amd64, Core Ultra 7 155H, WSL2) | `FuzzWrite` (./mdwriter) | 12s | 3 | 20s | 869 | ok |
| 2026-12-14 08:20 | `0812b58` | E16 (linux/amd64, Core Ultra 7 155H, WSL2) | `FuzzZipPackage` (./internal/opc) | 3m42s | 3 | 6m10s | 3496794 | ok |
| 2026-12-14 08:20 | `0812b58` | E16 (linux/amd64, Core Ultra 7 155H, WSL2) | `FuzzWrite` (./mdwriter) | 3m42s | 3 | 6m10s | 271566 | ok |
| 2026-12-14 08:20 | `0812b58` | E16 (linux/amd64, Core Ultra 7 155H, WSL2) | `FuzzRead` (./docx) | 3m43s | 3 | 6m12s | 1229535 | ok |
| 2026-12-14 08:24 | `0812b58` | P16 (linux/amd64, i9-13980HX) | `FuzzWrite` (./mdwriter) | 6h10m34s | 3 | 16h28m11s | 50638155 | ok |
| 2026-12-14 08:24 | `0812b58` | P16 (linux/amd64, i9-13980HX) | `FuzzZipPackage` (./internal/opc) | 6h10m34s | 3 | 16h28m11s | 623047605 | ok |
| 2026-12-14 08:24 | `0812b58` | P16 (linux/amd64, i9-13980HX) | `FuzzRead` (./docx) | 6h10m36s | 3 | 16h28m16s | 256762158 | ok |
