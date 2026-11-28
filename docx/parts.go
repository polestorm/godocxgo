package docx

import "strings"

// LossPartNotRead: the package holds a part of a kind the reader does not know; its content is not read. Detail
// is the content type of the part.
const LossPartNotRead = "part-not-read"

const typePrefix = "application/vnd.openxmlformats-officedocument."

// knownPartTypes to typy zawartości części, które czytnik czyta albo o których wie, że nie niosą treści dokumentu:
// wygląd (motyw, kroje, style z efektami), ustawienia programu, dane obiektów zgłaszanych w miejscu użycia
// (wykres, diagram, formant), dane własne XML, galeria bloków konstrukcyjnych szablonu, rozszerzenia komentarzy.
// Część o typie spoza listy jest zgłaszana jako part-not-read (PKG-012). Obrazy (image/…) są znane wszystkie.
var knownPartTypes = map[string]bool{
	"application/vnd.openxmlformats-package.relationships+xml":   true,
	"application/vnd.openxmlformats-package.core-properties+xml": true,
	"application/xml":                                          true,
	typePrefix + "extended-properties+xml":                     true,
	typePrefix + "custom-properties+xml":                       true,
	typePrefix + "customxmlproperties+xml":                     true,
	typePrefix + "theme+xml":                                   true,
	typePrefix + "themeoverride+xml":                           true,
	typePrefix + "obfuscatedfont":                              true,
	typePrefix + "oleobject":                                   true,
	typePrefix + "wordprocessingml.styles+xml":                 true,
	typePrefix + "wordprocessingml.numbering+xml":              true,
	typePrefix + "wordprocessingml.settings+xml":               true,
	typePrefix + "wordprocessingml.websettings+xml":            true,
	typePrefix + "wordprocessingml.fonttable+xml":              true,
	typePrefix + "wordprocessingml.footnotes+xml":              true,
	typePrefix + "wordprocessingml.endnotes+xml":               true,
	typePrefix + "wordprocessingml.comments+xml":               true,
	typePrefix + "wordprocessingml.commentsextended+xml":       true,
	typePrefix + "wordprocessingml.commentsids+xml":            true,
	typePrefix + "wordprocessingml.commentsextensible+xml":     true,
	typePrefix + "wordprocessingml.people+xml":                 true,
	typePrefix + "wordprocessingml.header+xml":                 true,
	typePrefix + "wordprocessingml.footer+xml":                 true,
	typePrefix + "wordprocessingml.document.glossary+xml":      true,
	typePrefix + "wordprocessingml.printersettings":            true,
	typePrefix + "wordprocessingml.styleswitheffects+xml":      true,
	typePrefix + "wordprocessingml.mailmergerecipientdata+xml": true,
	typePrefix + "drawingml.chart+xml":                         true,
	typePrefix + "drawingml.chartshapes+xml":                   true,
	typePrefix + "drawingml.diagramdata+xml":                   true,
	typePrefix + "drawingml.diagramlayout+xml":                 true,
	typePrefix + "drawingml.diagramstyle+xml":                  true,
	typePrefix + "drawingml.diagramcolors+xml":                 true,
	"application/vnd.ms-office.drawingml.diagramdrawing+xml":   true,
	"application/vnd.ms-office.chartex+xml":                    true,
	"application/vnd.ms-office.chartstyle+xml":                 true,
	"application/vnd.ms-office.chartcolorstyle+xml":            true,
	"application/vnd.ms-office.activex":                        true,
	"application/vnd.ms-office.activex+xml":                    true,
	"application/vnd.ms-office.vbaproject":                     true,
	"application/vnd.ms-word.vbadata+xml":                      true,
	"application/vnd.ms-word.styleswitheffects+xml":            true,
	"application/vnd.ms-word.keymapcustomizations+xml":         true,
	"application/vnd.ms-word.attachedtoolbars":                 true,
	"application/vnd.ms-word.mailmergerecipientdata+xml":       true,
}

// knownPart mówi, czy część o tym typie zawartości jest czytana albo świadomie pomijana. Część bez typu ma już
// własne zgłoszenie (part-without-content-type).
func knownPart(contentType string) bool {
	if _, main := mainTypes[contentType]; main {
		return true
	}
	return contentType == "" || strings.HasPrefix(contentType, "image/") || knownPartTypes[contentType]
}
