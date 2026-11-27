// Package docx czyta plik DOCX do modelu dokumentu: bloki (akapity, nagłówki, listy, tabele z komórkami scalonymi,
// kontrolki treści), treść w wierszu, obrazy, przypisy, metadane. Plan API do potwierdzenia testami w etapie 0:
//
//	doc, losses, err := docx.Read(r, size, docx.Options{})
package docx
