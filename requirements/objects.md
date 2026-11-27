# Wymagania: zmiany śledzone, kontrolki treści, przypisy, komentarze, sekcje, obrazy

Status: przyjęte

OBJ-001 do OBJ-004 przyjęte w części 5a (2026-11-27). Podstawa: ECMA-376 część 1, rozdział 17.13.5 (zmiany śledzone).
Kolejne części etapu 5 dopisują swoje wymagania (`../docs/roadmap.md`).

| Id | Wymaganie |
|---|---|
| OBJ-001 | Treść wstawiona (`w:ins`) i usunięta (`w:del`) w akapicie daje `Change` z rodzajem zmiany, autorem i datą tak, jak je zapisano, oraz z zawartością; tekst usunięty (`w:delText`) i instrukcja pola usuniętego (`w:delInstrText`) są czytane jak zwykłe. Model niesie obie wersje dokumentu; `Paragraph.Text` zwraca tekst po przyjęciu zmian: z treścią wstawioną, bez usuniętej. Zmiana w zmianie (tekst wstawiony, potem usunięty) zagnieżdża się. Zmiana bez treści nie daje węzła. |
| OBJ-002 | Przeniesienie daje `Change` rodzaju „przeniesione stąd” (`w:moveFrom`, znika po przyjęciu zmian) i „przeniesione tutaj” (`w:moveTo`). Znaczniki zakresów przeniesienia (`w:moveFromRangeStart`, `w:moveToRangeStart` i ich końce) oraz zakresów zmian wokół elementów `customXml` (`w:customXmlInsRangeStart` i pokrewne) nie niosą treści i są pomijane bez zgłoszenia. |
| OBJ-003 | Zmiana śledzona struktury jest w modelu: znak akapitu wstawiony albo usunięty (`w:ins`, `w:del`, `w:moveFrom`, `w:moveTo` w `w:rPr` znaku akapitu) jako `Paragraph.Mark`, wiersz tabeli wstawiony albo usunięty (`w:ins`, `w:del` w `w:trPr`) jako `Row.Revision`, komórka (`w:cellIns`, `w:cellDel`) jako `Cell.Revision`. Treść takiego akapitu, wiersza i komórki zostaje w modelu. |
| OBJ-004 | Zmiana śledzona właściwości (`w:rPrChange`, `w:pPrChange`, `w:numberingChange` i `w:ins` w `w:numPr`, `w:tblPrChange`, `w:tblGridChange`, `w:tblPrExChange`, `w:trPrChange`, `w:tcPrChange`, `w:cellMerge`) niesie właściwości sprzed zmiany: model bierze właściwości bieżące, a zapis poprzednich jest zgłaszany jako `property-change-dropped` z nazwą elementu i miejscem. |
