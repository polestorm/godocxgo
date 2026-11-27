# Generator korpusu

Dokumenty w `testdata/corpus/` powstają z przepisu, nie z ręki: każdy może je odtworzyć u siebie, mając Worda.
Treść jest wymyślona (fikcyjna wytwórnia, fikcyjne osoby). Pliki wynikowe są w repozytorium, więc do uruchomienia
testów Word nie jest potrzebny; generator służy do dodawania i zmieniania dokumentów.

| Plik | Co robi | Wymaga |
|---|---|---|
| `build.ps1` | buduje dokumenty w Wordzie dla Windows przez automatyzację COM → `testdata/corpus/word-win/` | Windows, Word 365 |
| `resave-mac.sh`, `resave-mac.applescript` | otwiera te dokumenty w Wordzie dla macOS i zapisuje ponownie → `testdata/corpus/word-mac/` | macOS, Word |
| `resave-libreoffice.sh` | zapisuje dokumenty `.docx` ponownie przez LibreOffice bez okna, z pustym profilem → `testdata/corpus/libreoffice/` | LibreOffice (`soffice`) |
| `check-privacy.sh` | sprawdza, czy pliki nie niosą nazwy ani identyfikatora konta autora i ścieżek z jego komputera | `unzip` |

Kolejność: `build.ps1` (na Windows), `resave-mac.sh`, `resave-libreoffice.sh`, `check-privacy.sh`, potem
`(cd testdata/corpus && shasum -a 256 */*.doc[xm] > SHA256SUMS)`.

```
powershell -NoProfile -ExecutionPolicy Bypass -File tools\corpus\build.ps1            # wszystkie
powershell -NoProfile -ExecutionPolicy Bypass -File tools\corpus\build.ps1 -Only 03   # jeden
GODOCXGO_FORBIDDEN='Nazwisko|login' sh tools/corpus/check-privacy.sh
```

## Co trzeba wiedzieć

- **Wynik nie jest powtarzalny co do bajta.** Word wpisuje do pliku datę, identyfikatory zapisu (`w:rsid`)
  i identyfikatory akapitów. Powtarzalna jest treść i struktura; wzorce testów (`TestCorpus`) dotyczą plików
  z repozytorium, których sumy trzyma `testdata/corpus/SHA256SUMS`. Po przebudowie wzorce trzeba przejrzeć.
- **Dane osobowe.** Word zalogowany na konto Microsoft podpisuje plik i zmiany śledzone nazwą konta oraz zapisuje
  identyfikator konta w `word/people.xml`. `build.ps1` na czas budowy włącza „zawsze używaj tych wartości”
  (`Options.UseLocalUserInfo`) i ustawia fikcyjnego użytkownika, a po pracy przywraca ustawienia (oryginał trzyma
  w `%TEMP%\godocxgo-corpus\user.txt` do czasu udanego przywrócenia, bo Word zapisuje zmianę od razu). Word dla
  macOS nie daje tego ustawienia skryptowi, więc wariant macOS jest zapisywany z opcją „usuń informacje osobiste”:
  autorzy zmian i komentarzy stają się tam anonimowi („Autor”). To celowa różnica między wariantami.
  `check-privacy.sh` uruchamiamy przed każdym commitem korpusu.
- **Czego automatyzacja nie zrobiła** (Word 16.0.20625, 2026-11-27): osadzony arkusz Excela
  (`InlineShapes.AddOLEObject` kończy proces Worda) i makro w `07-hard-macro.docm` (dostęp do projektu VBA jest
  domyślnie zablokowany; plik ma typ dokumentu z makrami, ale bez modułu). Oba do dodania ręcznie, gdy będą
  potrzebne. Znaczniki `w:proofErr` nie powstają przy automatyzacji; dają je dokumenty pisane ręcznie i zestawy
  publiczne.
- **Nowy dokument** to nowa funkcja `Build-NN` i wpis w tabeli `$builders`. Stałe wyliczeń Worda są liczbami
  z dokumentacji modelu obiektowego; plik musi zostać w UTF-8 z BOM.
