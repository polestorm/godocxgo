# Wymagania: pakiet

Status: przyjęte

PKG-001 przyjęte w etapie 0, pozostałe w etapie 1 (2026-11-27), z pomiarem na korpusie (`docs/testing.md`). Podstawa:
ECMA-376 część 2 (Open Packaging Conventions): nazwy części 9.1.1, typy zawartości 10.1.2, relacje 9.3, właściwości
podstawowe 11; część 1, rozdział 2 (odmiany Strict i Transitional) i 22.2 (właściwości rozszerzone).

| Id | Wymaganie |
|---|---|
| PKG-001 | Archiwum czyta `gozipgo/zipreader` z opcjami `AllowVersionHostByte` i `AllowUnusedZip64` (ADR 0003, pkt 6) i żadnymi innymi poluzowaniami. Każdy dokument korpusu własnego jest czytany także w trybie ścisłym; dokumenty zestawów publicznych, których któryś tryb nie czyta, są wymienione z kodem błędu w `docs/results/zip-corpus.tsv`. |
| PKG-002 | Limity pakietu są ciaśniejsze niż domyślne `gozipgo`: 10 000 wpisów, 256 MiB treści jednej części, 1 GiB treści wydanej łącznie, 100 000 relacji jednego źródła; wartości można zmienić w `Options` (zero: domyślna, ujemna: bez limitu). Przekroczenie limitu archiwum daje błąd `gozipgo` bez zmiany kodu, limitu relacji błąd `opc-too-many-relationships`. |
| PKG-003 | Typ zawartości części wyznacza `[Content_Types].xml`: najpierw `Override` według nazwy części, potem `Default` według rozszerzenia; nazwy części i rozszerzenia są porównywane bez względu na wielkość liter ASCII, parametry typu są odcinane. Dwa wpisy archiwum o nazwach równoważnych to błąd `opc-part-name-duplicate`; segment nazwy pusty, równy „.” albo „..” albo zakończony kropką to `opc-part-name-invalid`; brak `[Content_Types].xml`, element spoza schematu, brak atrybutu albo dwa różne typy tego samego rozszerzenia lub części to `opc-no-content-types` i `opc-content-types-invalid`. |
| PKG-004 | Odmiana dokumentu (`Document.Conformance`) wynika z przestrzeni nazw elementu głównego części głównej. Typy relacji z odmiany Strict (`http://purl.oclc.org/ooxml/officeDocument/relationships/…`) są sprowadzane do odpowiedników Transitional, więc reszta biblioteki zna jedną postać. |
| PKG-005 | Uwagi warstwy pakietu trafiają do raportu: użycie opcji poluzowania archiwum jako `zip-relaxed` (z nazwą opcji i wpisem), wpis bez typu zawartości jako `part-without-content-type`; taki wpis zostaje dostępny jako część z pustym typem. |
| PKG-006 | Relacje: cel wewnętrzny jest rozwiązywany względem źródła do nazwy części (bez fragmentu, z usuniętymi segmentami „.” i „..”); cel ze schematem, wychodzący ponad katalog główny albo pusty nie daje nazwy części i nie jest błędem pakietu. Cel zewnętrzny (`TargetMode="External"`) nigdy nie jest pobierany; relacja zewnętrzna inna niż odnośnik jest zgłaszana jako `external-relationship`, projekt VBA jako `macros-dropped`, relacje `oleObject`, `package` i `control` jako `embedded-object-dropped`. |
| PKG-007 | Plik, który jest kontenerem OLE (dokument zaszyfrowany hasłem albo format `.doc`), daje błąd `opc-compound-file`. |
| PKG-008 | Każdy dokument Worda z `testdata/`, który `zipreader` czyta z opcjami warstwy pakietu, jest otwierany w całości (typy zawartości, relacje pakietu i każdej części, treść każdej części, część główna) i czytany przez `Read`; odstępstwa i straty pakietu są wymienione w `docs/results/opc-corpus.tsv` i `docs/results/read-corpus.tsv`. Dokumenty korpusu własnego czyta się bez błędu. |
| PKG-009 | Błąd pakietu ma stały kod (`docs/errors.md`), nazwę części oraz wiersz i kolumnę, gdy dotyczy XML; błąd czytnika XML zachowuje kod `goxmlgo`, błąd archiwum przechodzi jako `*zipreader.Error` bez zmiany. Deklaracja DOCTYPE w części typów zawartości, relacji albo właściwości to błąd `opc-doctype`. Część relacji z elementem spoza schematu, bez wymaganego atrybutu albo z powtórzonym `Id` to `opc-relationships-invalid`. |
| PKG-010 | Część główną wskazuje relacja pakietu typu `officeDocument`; jej brak albo brak części docelowej to `docx-no-main-part`. Typ zawartości części głównej musi być jednym z czterech typów WordprocessingML (dokument, szablon, każdy z makrami albo bez), inaczej `docx-not-wordprocessing`; z typu wynikają `MacroEnabled` i `Template`. Element główny inny niż `w:document` to `docx-main-part-invalid`. Właściwości podstawowe i rozszerzone trafiają do `Metadata` bez zmiany brzmienia; daty nie są parsowane. |
| PKG-012 | Część pakietu o typie zawartości, którego czytnik nie zna, daje `part-not-read` z nazwą części i typem (przyjęte w części 5f, 2026-11-28; pytanie otwarte 8). Bez wpisu zostają: części, które czytnik czyta; części o typach z listy znanych (`knownPartTypes` w `docx/parts.go`: motyw, ustawienia, tabela krojów i kroje osadzone, style z efektami, właściwości własne, dane własne XML, galeria bloków szablonu, rozszerzenia komentarzy i lista osób, dane wykresów, diagramów i formantów, dane korespondencji seryjnej, ustawienia drukarki, dane makr); obrazy (`image/…`); część bez typu (ma własną uwagę `part-without-content-type`); części wskazane jako obiekt osadzony (`embedded-object-dropped`) albo treść dołączona `w:altChunk` (zgłaszana w treści). |

Status: szkic

| Id | Wymaganie |
|---|---|
| PKG-011 | Dokument w odmianie Strict i ten sam dokument w odmianie Transitional dają ten sam model (do przyjęcia z etapem 2). |
