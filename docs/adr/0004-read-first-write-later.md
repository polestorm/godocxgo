# 0004 MVP czyta, zapis DOCX zostaje otwarty

Status: przyjęta · 2026-11-27 (decyzja właściciela)

## Kontekst

ADR 0001 (pkt 9) wymienia zapis DOCX wśród rzeczy poza zakresem. Nazwa modułu (`godocxgo`) nie mówi „czytnik”
i odbiorcy będą oczekiwać także zapisu: wypełnienia formularza w szablonie Worda, wydruku treści do DOCX. Rodzina
dostaje w tym samym czasie potrzebne części: pisarz archiwum w `gozipgo` (jego etap 4) oraz `xmlwriter` i `xmltree`
z wiernym zapisem w `goxmlgo`.

## Decyzja

1. **MVP (wersja 1.0, etapy 0–7) tylko czyta**: DOCX → model → Markdown z raportem strat. Kryteria K1–K9 bez zmian.
2. **Zapis nie jest poza zakresem projektu, tylko poza zakresem MVP.** Przewidywane poziomy, w kolejności
   przydatności dla odbiorców:
   - **edycja istniejącego dokumentu z zachowaniem reszty**: zmiana wartości kontrolek treści, podmiana tekstu
     we wskazanych miejscach, zapis pakietu z powrotem; części niezmieniane wracają bez zmian;
   - **nowy dokument z modelu** (np. Markdown → DOCX): własne style domyślne, bez wierności wyglądu źródła.
   Każdy poziom to osobna decyzja (ADR) z własnymi kryteriami, po 1.0.
3. **Czego pilnujemy już w MVP, żeby zapisu nie zamknąć:**
   - **odesłanie do źródła**: każdy element modelu zna część pakietu i miejsce w niej (potrzebne i tak do raportu
     strat); edycja znajdzie po nim miejsce do zmiany;
   - **model nie udaje pełnego dokumentu**: to, czego model nie przenosi (wygląd, elementy zgłaszane jako strata),
     zostaje w pakiecie źródłowym. Edycja będzie pracować na częściach XML pakietu (`goxmlgo/xmltree`), nie
     odtwarzać dokumentu z modelu;
   - **`internal/opc` bez założenia „tylko odczyt”**: typy części, relacji i typów treści nadają się do zbudowania
     pakietu, nie tylko do jego przejścia; kolejność części i relacji jest zachowana w modelu pakietu;
   - **nazwy w API bez słowa „reader”** w miejscach wspólnych: pakiet `docx` ma `Read`; `Write` albo `Edit`
     dojdą obok, bez przemianowań. Typy modelu nie są „tylko do odczytu” z nazwy;
   - **nic w wymaganiach nie zakłada, że dokument źródłowy przepada po przeczytaniu**: wywołujący może trzymać
     pakiet i model jednocześnie.
4. **Czego nie robimy na zapas:** żadnego kodu pisarza, żadnych pól modelu „dla zapisu”, żadnego zachowywania
   nieznanych elementów w modelu. Otwartość kosztuje w MVP tylko dyscyplinę z pkt 3.

## Konsekwencje

+ README i opis projektu mówią „MVP czyta; zapis planowany”, a nie „zapis poza zakresem”;
+ korpus z kontrolkami treści i szablonami formularzy posłuży później do testów edycji;
− `internal/opc` jest odrobinę ogólniejszy, niż wymaga sam odczyt;
− zapis zależy od `gozipgo/zipwriter` i `goxmlgo` 1.0 (pisarz i drzewo), więc nie zacznie się przed nimi.
