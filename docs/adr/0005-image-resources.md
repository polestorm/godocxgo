# 0005 Zasoby obrazów: opis w modelu, dane czytane na żądanie

Status: przyjęta · 2026-11-28 (część 5e; do potwierdzenia przez właściciela przy etapie 6)

## Kontekst

Obraz w dokumencie to dwie rzeczy: miejsce w tekście (z tekstem alternatywnym) i plik w pakiecie
(`/word/media/image1.png`), na który wskazuje relacja. Model musi wskazać plik, a odbiorca musi umieć dostać jego
bajty, żeby zapisać je u siebie jako załącznik. Kryterium K7 ogranicza pamięć (200 stron z 50 obrazami poniżej
100 MB), a jeden obraz bywa wskazany z wielu miejsc (logo w nagłówku każdej sekcji).

Rozważone:

1. **bajty w modelu** (`Image.Data []byte`): najprostsze dla odbiorcy, ale `Read` czyta wtedy każdy obraz, także
   gdy odbiorca chce tylko tekstu; pamięć rośnie z rozmiarem załączników;
2. **opis w modelu, dane na żądanie**: model niesie nazwę części, typ i rozmiar, a bajty daje metoda czytająca
   z archiwum;
3. **funkcja zwrotna w opcjach `Read`** (odbiorca dostaje każdy obraz w trakcie czytania): odbiorca musi znać
   obrazy, zanim zobaczy dokument.

## Decyzja

Wariant 2.

1. `Document.Resources` wymienia zasoby, na które wskazuje treść: każda część pakietu raz, w kolejności pierwszego
   użycia. `Resource` podaje nazwę części, typ zawartości z pakietu i rozmiar.
2. `Image.Resource` wskazuje zasób; obrazy z tej samej części dzielą wskaźnik. Obraz tylko połączony ma `URL`
   i nie ma zasobu; adres nie jest nigdy pobierany (ADR 0001, K6).
3. `Resource.Open` daje treść części bez zmiany: bez przekodowania, bez rozpoznawania formatu. Czytanie przechodzi
   przez `gozipgo` z tymi samymi limitami co `Read` (bajty liczą się do `Options.MaxTotalSize`), ze sprawdzeniem
   CRC-32.
4. Dokument z obrazami trzyma więc pakiet i `io.ReaderAt` podany do `Read`: źródło musi pozostać czytelne, dopóki
   odbiorca czyta zasoby. To ten sam układ co `archive/zip` w bibliotece standardowej.
5. Model nie liczy skrótu treści i nie zgaduje formatu z bajtów; pisarz Markdown (etap 6) dostaje zasób i sam
   decyduje o adresie obrazu w wyniku.

## Skutki

- `Read` nie czyta obrazów: czas i pamięć nie zależą od rozmiaru załączników.
- Odbiorca, który zamyka plik zaraz po `Read`, nie przeczyta zasobów; opis metody mówi o tym wprost.
- Zapis DOCX (ADR 0004) może użyć tego samego opisu: zasób niezmieniony wraca do pakietu bez dekodowania.
