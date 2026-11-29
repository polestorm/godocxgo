# 0006 Dlaczego Markdown, a nie DOCX: treść, wersje i wygląd osobno

Status: przyjęta · 2026-11-29 (decyzja właściciela)

## Kontekst

Odbiorcy przenoszą dokumentację z Worda do systemu, w którym treść jest w Markdown (pierwszy odbiorca: system
jakości z procedurami i instrukcjami). Przy rozstrzyganiu, jak przechowywać obrazy (pytanie otwarte 17), padło
zasadne pytanie: skoro obok pliku Markdown stoi folder z obrazami, a całość bywa pakowana i wersjonowana, to czy
nie wracamy do tego, od czego odchodzimy, czyli do kontenera z tekstem i mediami, jakim jest DOCX. Ten dokument
zapisuje, po co jest przejście, żeby późniejsze decyzje (opcje pisarza, uproszczenia, nowe elementy) dało się
z nim porównać.

## Decyzja

Zysk nie leży w kontenerze, tylko w tym, co jest w środku i co zostaje poza plikiem. Trzy postulaty są kluczowe:

1. **Wersjonowanie poza plikiem.** Wydania, uprawnienia, recenzja i historia należą do systemu odbiorcy, nie do
   dokumentu. DOCX trzyma zmiany śledzone, komentarze i wygląd w jednym pliku; u nas plik niesie tylko treść
   jednego wydania.
2. **Porównywanie wydań co do znaku.** Treść to tekst w postaci kanonicznej (jeden akapit w jednym wierszu, ten sam
   model daje te same bajty), więc różnica między wydaniami to zwykłe porównanie tekstu, zawsze takie samo.
   Porównanie dwóch plików DOCX jest heurystyką i pokazuje zmiany także tam, gdzie zmieniło się tylko formatowanie.
3. **Oddzielenie struktury od prezentacji.** Znaczniki mówią, czym element jest (nagłówek, pozycja listy, tabela,
   przypis), a nie jak wygląda. Wygląd nadaje jeden arkusz stylów odbiorcy; może być stały i zdefiniowany, ale
   nie jest zapisany w dokumencie.

Z nich wynikają dalsze korzyści: powtarzalny wynik (ten sam Markdown daje ten sam HTML i PDF), mały łańcuch
narzędzi, który da się przeczytać i zwalidować, brak makr, obiektów osadzonych i odwołań zewnętrznych, łatwe
przetwarzanie maszynowe (wyszukiwanie, odsyłacze, reguły budowy dokumentu) oraz czytelność pliku bez żadnego
programu.

Żeby nie odtworzyć DOCX innymi środkami, pilnujemy tego, co jest w środku i co zostaje poza plikiem, a nie tego,
ile plików leży na dysku:

- **treść**: tekst Markdown, sam w sobie kompletny dla dokumentu bez obrazów;
- **wersje, uprawnienia, recenzja**: w systemie odbiorcy, nie w dokumencie;
- **wygląd**: w arkuszu stylów odbiorcy, nie w dokumencie.

Fizyczne połączenie treści z obrazami w jeden plik (archiwum ZIP przez `gozipgo` albo inne) tych postulatów nie
narusza i droga do niego zostaje otwarta: oszczędza miejsce i daje jeden plik na wydanie, kosztem tego, że tekstu
nie da się przeszukać ani porównać bez rozpakowania. Nie jest to część MVP; dziś pisarz daje konwencję, z której
taką paczkę da się złożyć bez zmian: tekst Markdown i obrazy pod adresami względnymi (`media/image1.png`, MD-015).
Czy i jak ją zdefiniować: pytanie otwarte 18.

## Skutki

- **Zasada dla pisarza** (już stosowana: pytania otwarte 4 i 13): wierność treści jest ważniejsza niż zwięzły
  zapis. Składnię Markdown stosujemy tam, gdzie oddaje dokument bez zmiany treści; to, do czego treść może odsyłać
  (numery, etykiety), zostaje tekstem; uproszczenie jest opcją ze zgłoszeniem.
- **Wyglądu nie przenosimy i nie zgłaszamy**, o ile nie niesie znaczenia (kroje, rozmiary, wcięcia, obramowania);
  to, co znaczenie może nieść (kolor części tekstu, podkreślenie), jest zgłaszane w raporcie strat.
- **Biblioteka w MVP nie definiuje paczki** i nie decyduje, gdzie odbiorca trzyma treść i obrazy (baza, magazyn
  plików, dysk, jeden plik): daje model, Markdown, raport strat i listę zasobów, a adresy obrazów ustawia odbiorca.
- **Koszty, które przejście ma i których biblioteka nie usuwa**: autor traci edytor, który zna; recenzja przenosi
  się do systemu odbiorcy; tabele ze scaleniami albo kilkoma akapitami w komórce i precyzyjny układ strony nie
  mają odpowiednika (raport strat mówi, gdzie); postać wyniku (GFM, przypisy, forma kanoniczna) jest profilem
  Markdown, który trzeba mieć spisany: robi to `requirements/markdown.md`.
