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

Czas liczymy zegarowo, osobno dla każdego fuzzera; czasy różnych fuzzerów się sumują, także gdy biegną obok siebie
na osobnych rdzeniach. Czasu jednego fuzzera nie mnożymy przez liczbę jego workerów. Kampania kandydata to trzy
fuzzery po 8 h 10 min jednocześnie, po dwa workery każdy.

## Narzędzie

Na stacji z Go (kampania kandydata): kod commita i katalog `vendor` trafiają do `src/`, a `tools/fuzz/run.sh` buduje
tam binarki z `-fuzz=Fuzz` (instrumentacja pokrycia) i uruchamia fuzzery. Stacja nie ma poświadczeń do repozytoriów.

```sh
mkdir -p job/src && git archive <commit> | tar xf - -C job/src && (cd job/src && go mod vendor) && cp tools/fuzz/run.sh job/
tar czf - -C job . | ssh <stacja> 'mkdir -p ~/fuzz/godocxgo/<commit> && tar xzf - -C ~/fuzz/godocxgo/<commit>'
ssh <stacja> 'nohup ~/fuzz/queue.sh ~/fuzz/godocxgo/<commit> >/dev/null 2>&1 &'
go -C tools/fuzz run . -root ../.. -import journal.tsv -host "<host i sprzęt>"   # wiersze work/journal.tsv do tabeli „Przebiegi”
```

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
| 2026-12-03 13:11 | `09ec6de` | stacja M6 (Apple M6, 12 rdzeni, darwin/arm64), 2 workery na fuzzer | `FuzzWrite` (./mdwriter) | 1h35m8s | 14795987 | **błąd**: FAIL rc=1 input=mdwriter/testdata/fuzz/FuzzWrite/244a9ecf9a1d4db8 |
| 2026-12-03 13:11 | `09ec6de` | stacja M6 (Apple M6, 12 rdzeni, darwin/arm64), 2 workery na fuzzer | `FuzzRead` (./docx) | 8h10m1s | 305060889 | ok |
| 2026-12-03 13:11 | `09ec6de` | stacja M6 (Apple M6, 12 rdzeni, darwin/arm64), 2 workery na fuzzer | `FuzzZipPackage` (./internal/opc) | 8h10m1s | 1482791001 | ok |
| 2026-12-05 13:42 | `8619229` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64), 2 workery na fuzzer | `FuzzRead` (./docx) | 8h10m0s | 277747855 | ok |
| 2026-12-05 13:42 | `8619229` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64), 2 workery na fuzzer | `FuzzZipPackage` (./internal/opc) | 8h10m0s | 1108594425 | ok |
| 2026-12-05 13:42 | `8619229` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64), 2 workery na fuzzer | `FuzzWrite` (./mdwriter) | 8h10m1s | 127468968 | ok |
| 2026-12-08 03:17 | `f33228d` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64), 2 workery na fuzzer | `FuzzWrite` (./mdwriter) | 8h10m1s | 125343629 | ok |
| 2026-12-08 03:17 | `f33228d` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64), 2 workery na fuzzer | `FuzzZipPackage` (./internal/opc) | 8h10m2s | 1122027636 | ok |
| 2026-12-08 03:17 | `f33228d` | stacja M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64), 2 workery na fuzzer | `FuzzRead` (./docx) | 8h10m2s | 293881330 | ok |
