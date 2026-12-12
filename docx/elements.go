package docx

// Tabele elementów WordprocessingML, którymi kieruje się czytnik. Test TestElementTables porównuje je
// z inwentarzem requirements/inventory.tsv: element z werdyktem "handled" musi być w jednej z tabel, a element
// z tabeli musi mieć werdykt "handled" z tym samym wymaganiem.

// runPresentation to właściwości przebiegu, których model nie przenosi i których pominięcie nie jest stratą
// (PAR-020): kroje, rozmiary, odstępy, język, układ pism. Element spoza tej listy i spoza właściwości
// przenoszonych jest zgłaszany.
var runPresentation = map[string]bool{
	"bCs": true, "bdr": true, "cs": true, "eastAsianLayout": true, "effect": true, "em": true,
	"emboss": true, "fitText": true, "iCs": true, "imprint": true, "kern": true, "lang": true, "noProof": true,
	"oMath": true, "outline": true, "position": true, "rtl": true, "shadow": true, "snapToGrid": true,
	"spacing": true, "specVanish": true, "sz": true, "szCs": true, "w": true, "webHidden": true,
}

// paraPresentation to właściwości akapitu, których model nie przenosi i których pominięcie nie jest stratą
// (PAR-021): odstępy, wcięcia, obramowania, tabulatory, sterowanie łamaniem wierszy i stron.
var paraPresentation = map[string]bool{
	"adjustRightInd": true, "autoSpaceDE": true, "autoSpaceDN": true, "bidi": true, "cnfStyle": true,
	"contextualSpacing": true, "divId": true, "keepLines": true, "keepNext": true,
	"kinsoku": true, "mirrorIndents": true, "overflowPunct": true, "pBdr": true, "shd": true, "snapToGrid": true,
	"spacing": true, "suppressAutoHyphens": true, "suppressLineNumbers": true, "suppressOverlap": true, "tabs": true,
	"textAlignment": true, "textDirection": true, "textboxTightWrap": true, "topLinePunct": true, "widowControl": true,
	"wordWrap": true,
}

// handledElements to elementy, które czytnik obsługuje, z wymaganiem, które to opisuje.
var handledElements = map[string]string{
	"document": "PAR-001", "body": "PAR-001", "p": "PAR-001", "pPr": "PAR-002", "r": "PAR-003", "rPr": "PAR-004",
	"color": "PAR-004", "shd": "PAR-004",
	"t": "PAR-003", "tab": "PAR-008",
	"pStyle": "PAR-005", "outlineLvl": "PAR-006", "jc": "PAR-002", "pageBreakBefore": "PAR-002",
	"b": "PAR-004", "i": "PAR-004", "strike": "PAR-004", "dstrike": "PAR-004", "caps": "PAR-004", "smallCaps": "PAR-004",
	"vanish": "PAR-004", "u": "PAR-004", "vertAlign": "PAR-004", "highlight": "PAR-004", "rStyle": "PAR-004",
	"br": "PAR-008", "cr": "PAR-008", "ptab": "PAR-008", "noBreakHyphen": "PAR-008", "softHyphen": "PAR-008",
	"sym": "PAR-009", "lastRenderedPageBreak": "PAR-010", "proofErr": "PAR-010",
	"fldSimple": "PAR-011", "fldChar": "PAR-011", "instrText": "PAR-011",
	"hyperlink": "PAR-012", "bookmarkStart": "PAR-013", "bookmarkEnd": "PAR-013",
	"smartTag": "PAR-014", "smartTagPr": "PAR-014",
	"numPr": "LST-001", "ilvl": "LST-001", "numId": "LST-001", "ind": "LST-010", "framePr": "PAR-022", "rFonts": "PAR-023",
	"tbl": "TBL-001", "tr": "TBL-001", "tc": "TBL-001", "tblPr": "TBL-002", "trPr": "TBL-004", "tcPr": "TBL-003",
	"tblStyle": "TBL-002", "tblCaption": "TBL-002", "tblDescription": "TBL-002", "tblGrid": "TBL-002", "gridCol": "TBL-002",
	"gridSpan": "TBL-003", "vMerge": "TBL-003", "tblHeader": "TBL-004", "gridBefore": "TBL-004", "gridAfter": "TBL-004",
	"tblPrEx":           "TBL-005",
	"footnoteReference": "OBJ-008", "endnoteReference": "OBJ-008", "footnoteRef": "OBJ-008", "endnoteRef": "OBJ-008",
	"separator": "OBJ-008", "continuationSeparator": "OBJ-008", "footnote": "OBJ-008", "endnote": "OBJ-008",
	"commentRangeStart": "OBJ-009", "commentRangeEnd": "OBJ-009", "commentReference": "OBJ-009", "annotationRef": "OBJ-009",
	"comment": "OBJ-009",
	"sectPr":  "OBJ-010", "headerReference": "OBJ-010", "footerReference": "OBJ-010", "type": "OBJ-010", "titlePg": "OBJ-010",
	"background": "OBJ-011",
	"drawing":    "OBJ-012", "txbxContent": "OBJ-013", "pict": "OBJ-015", "object": "OBJ-016", "control": "OBJ-016",
	"objectEmbed": "OBJ-016", "objectLink": "OBJ-016",
	"sdt": "OBJ-005", "sdtContent": "OBJ-005", "sdtPr": "OBJ-006", "sdtEndPr": "OBJ-006", "alias": "OBJ-006", "tag": "OBJ-006",
	"showingPlcHdr": "OBJ-006", "text": "OBJ-006", "richText": "OBJ-006", "date": "OBJ-006", "dateFormat": "OBJ-006",
	"comboBox": "OBJ-006", "dropDownList": "OBJ-006", "listItem": "OBJ-006", "lock": "OBJ-006", "dataBinding": "OBJ-006",
	"docPartGallery": "OBJ-006", "docPartList": "OBJ-006", "docPartObj": "OBJ-006", "group": "OBJ-006", "equation": "OBJ-006",
	"citation": "OBJ-006", "bibliography": "OBJ-006", "picture": "OBJ-006",
	"customXml": "OBJ-007", "customXmlPr": "OBJ-007", "bdo": "OBJ-007", "dir": "OBJ-007",
	"footnotes": "OBJ-008", "endnotes": "OBJ-008", "comments": "OBJ-009", "hdr": "OBJ-010", "ftr": "OBJ-010",
	"ffData": "OBJ-019", "name": "OBJ-019", "enabled": "OBJ-019", "helpText": "OBJ-019", "statusText": "OBJ-019",
	"textInput": "OBJ-019", "default": "OBJ-019", "maxLength": "OBJ-019", "format": "OBJ-019", "checkBox": "OBJ-019",
	"checked": "OBJ-019", "ddList": "OBJ-019", "listEntry": "OBJ-019", "result": "OBJ-019", "fldData": "PAR-011",
	"ruby": "OBJ-020", "rubyBase": "OBJ-020", "rt": "OBJ-020", "rubyPr": "OBJ-020",
	"permStart": "OBJ-021", "permEnd": "OBJ-021",
	"ins": "OBJ-001", "del": "OBJ-001", "moveFrom": "OBJ-002", "moveTo": "OBJ-002", "delText": "OBJ-001",
	"delInstrText": "OBJ-001", "cellIns": "OBJ-003", "cellDel": "OBJ-003",
	"moveFromRangeStart": "OBJ-002", "moveFromRangeEnd": "OBJ-002", "moveToRangeStart": "OBJ-002", "moveToRangeEnd": "OBJ-002",
	"customXmlInsRangeStart": "OBJ-002", "customXmlInsRangeEnd": "OBJ-002", "customXmlDelRangeStart": "OBJ-002",
	"customXmlDelRangeEnd": "OBJ-002", "customXmlMoveFromRangeStart": "OBJ-002", "customXmlMoveFromRangeEnd": "OBJ-002",
	"customXmlMoveToRangeStart": "OBJ-002", "customXmlMoveToRangeEnd": "OBJ-002",
}

// nestedPresentation to elementy, które występują tylko wewnątrz pomijanych właściwości wyglądu i są pomijane razem
// z nimi (PAR-021).
var nestedPresentation = map[string]bool{"between": true, "bar": true, "tabs": true}

// tablePresentation to właściwości tabeli, wiersza i komórki, których model nie przenosi i których pominięcie nie
// jest stratą (TBL-005): szerokości, obramowania, cieniowanie, marginesy, położenie, formatowanie warunkowe.
// Elementy zagnieżdżone w nich (krawędzie w w:tblBorders, marginesy w w:tcMar) są pomijane razem z nimi.
var tablePresentation = map[string]bool{
	"bidiVisual": true, "cantSplit": true, "cnfStyle": true, "divId": true, "headers": true, "hidden": true,
	"hideMark": true, "jc": true, "noWrap": true, "shd": true, "tblBorders": true, "tblCellMar": true,
	"tblCellSpacing": true, "tblInd": true, "tblLayout": true, "tblLook": true, "tblOverlap": true,
	"tblStyleColBandSize": true, "tblStyleRowBandSize": true, "tblW": true, "tblpPr": true, "tcBorders": true,
	"tcFitText": true, "tcMar": true, "tcW": true, "textDirection": true, "trHeight": true, "vAlign": true,
	"wAfter": true, "wBefore": true,
}

// tableNested to elementy, które występują tylko wewnątrz pomijanych właściwości tabeli (TBL-005).
var tableNested = map[string]bool{
	"header": true, "top": true, "left": true, "start": true, "bottom": true, "right": true, "end": true, "insideH": true,
	"insideV": true, "tl2br": true, "tr2bl": true,
}

// rangeMarkers to znaczniki zakresów zmian śledzonych: granice przeniesienia i zmian wokół elementów customXml.
// Nie niosą treści; zmianę opisują elementy w:ins, w:del, w:moveFrom i w:moveTo, więc znaczniki są pomijane (OBJ-002).
var rangeMarkers = map[string]bool{
	"moveFromRangeStart": true, "moveFromRangeEnd": true, "moveToRangeStart": true, "moveToRangeEnd": true,
	"customXmlInsRangeStart": true, "customXmlInsRangeEnd": true, "customXmlDelRangeStart": true,
	"customXmlDelRangeEnd": true, "customXmlMoveFromRangeStart": true, "customXmlMoveFromRangeEnd": true,
	"customXmlMoveToRangeStart": true, "customXmlMoveToRangeEnd": true,
}

// propertyChanges to zapisy właściwości sprzed zmiany śledzonej: zgłaszane jako property-change-dropped (OBJ-004).
// Czytnik zna je w miejscach, które czyta.
var propertyChanges = map[string]bool{
	"rPrChange": true, "pPrChange": true, "sectPrChange": true, "numberingChange": true, "tblPrChange": true, "tblGridChange": true,
	"tblPrExChange": true, "trPrChange": true, "tcPrChange": true, "cellMerge": true,
}

// controlPresentation to właściwości kontrolki treści, których model nie przenosi i których pominięcie nie jest
// stratą (OBJ-006): identyfikator, tekst zastępczy z szablonu, kolejność klawisza Tab, formatowanie, kontrolka
// tymczasowa. Elementy zagnieżdżone (w:docPart, język i kalendarz daty, kategoria bloku) są pomijane razem z nimi.
var controlPresentation = map[string]bool{
	"id": true, "placeholder": true, "temporary": true, "label": true, "tabIndex": true, "rPr": true,
}

// controlNested to elementy występujące tylko wewnątrz właściwości kontrolki, pomijane razem z nimi (OBJ-006).
var controlNested = map[string]bool{
	"docPart": true, "lid": true, "calendar": true, "storeMappedDataAs": true, "docPartCategory": true,
	"docPartUnique": true, "attr": true,
}

// sectionPresentation to właściwości sekcji, które opisują układ strony i których pominięcie nie jest stratą
// (OBJ-011): rozmiar i marginesy, kolumny, obramowanie strony, numeracja wierszy, stron i przypisów, siatka.
var sectionPresentation = map[string]bool{
	"pgSz": true, "pgMar": true, "paperSrc": true, "pgBorders": true, "lnNumType": true, "pgNumType": true, "cols": true,
	"formProt": true, "vAlign": true, "noEndnote": true, "textDirection": true, "bidi": true, "rtlGutter": true,
	"docGrid": true, "printerSettings": true, "footnotePr": true, "endnotePr": true,
}

// sectionNested to elementy występujące tylko wewnątrz pomijanych właściwości sekcji (OBJ-011).
var sectionNested = map[string]bool{
	"col": true, "pos": true, "numFmt": true, "numStart": true, "numRestart": true, "top": true, "left": true,
	"bottom": true, "right": true,
}

// formPresentation to właściwości pola formularza starszego typu, których model nie przenosi i których pominięcie
// nie jest stratą (OBJ-019): przeliczanie przy wyjściu, makra wejścia i wyjścia, etykieta i kolejność klawisza Tab.
var formPresentation = map[string]bool{
	"calcOnExit": true, "entryMacro": true, "exitMacro": true, "label": true, "tabIndex": true,
}

// formNested to elementy występujące tylko wewnątrz obsłużonych elementów pola formularza (OBJ-019): rozmiar pola
// wyboru.
var formNested = map[string]bool{"size": true, "sizeAuto": true}

// rubyNested to układ zapisu wymowy w w:rubyPr, pomijany razem z nim (OBJ-020).
var rubyNested = map[string]bool{"rubyAlign": true, "hps": true, "hpsRaise": true, "hpsBaseText": true, "dirty": true}

// reportedElements to elementy inwentarza z werdyktem „strata”, których nie ma w tabelach wyżej, z kodem straty
// z inwentarza. Czytnik zna je z nazwy, więc zgłasza je kodem elementu inwentarza, nie unknown-element (LOSS-003).
var reportedElements = map[string]string{
	"altChunk": LossUnsupportedElement, "altChunkPr": LossUnsupportedElement, "hMerge": LossUnsupportedElement,
	"matchSrc": LossUnsupportedElement, "movie": LossUnsupportedElement, "subDoc": LossUnsupportedElement,
	"contentPart": LossDrawingDropped,
	"dayLong":     LossFieldWithoutResult, "dayShort": LossFieldWithoutResult, "monthLong": LossFieldWithoutResult,
	"monthShort": LossFieldWithoutResult, "yearLong": LossFieldWithoutResult, "yearShort": LossFieldWithoutResult,
	"pgNum": LossFieldWithoutResult,
}

// inventory to nazwy lokalne wszystkich elementów WordprocessingML z inwentarza (requirements/inventory.tsv):
// suma tabel wyżej. Test TestInventoryNames sprawdza, że jest równa inwentarzowi.
var inventory = func() map[string]bool {
	set := map[string]bool{}
	for name := range handledElements {
		set[name] = true
	}
	for name := range reportedElements {
		set[name] = true
	}
	for _, m := range []map[string]bool{runPresentation, paraPresentation, nestedPresentation, tablePresentation,
		tableNested, rangeMarkers, propertyChanges, controlPresentation, controlNested, sectionPresentation,
		sectionNested, formPresentation, formNested, rubyNested} {
		for name := range m {
			set[name] = true
		}
	}
	return set
}()
