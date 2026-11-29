package mdwriter

import (
	"strconv"
	"strings"

	"github.com/polestorm/godocxgo/docx"
)

// headersAndFooters zgłasza raz na dokument, że ma on nagłówki albo stopki stron z treścią: Markdown nie ma stron,
// więc nie są zapisywane (MD-018).
func (w *writer) headersAndFooters(doc *docx.Document) {
	for _, s := range doc.Sections {
		for _, list := range [][]*docx.HeaderFooter{s.Headers, s.Footers} {
			for _, hf := range list {
				if len(hf.Blocks) > 0 {
					w.loss(LossHeaderFooterOmitted, "")
					return
				}
			}
		}
	}
}

// control zgłasza kontrolkę treści zapisaną jako jej zawartość, raz na kontrolkę.
func (w *writer) control(c *docx.ContentControl) {
	if !w.controls[c] {
		w.controls[c] = true
		w.loss(LossContentControlFlattened, string(c.Kind))
	}
}

// note zwraca etykietę odesłania do przypisu i przy pierwszym odesłaniu zapisuje jego definicję (MD-016):
// przypis dolny N to [^N], końcowy [^eN], przypis z własnym znakiem autora [^cK]. Odesłanie bez przypisu,
// do przypisu bez treści albo w treści przypisu nie daje nic.
func (w *writer) note(ref *docx.NoteRef) string {
	if ref.Note == nil || w.inNote {
		return ""
	}
	if label, ok := w.labels[ref.Note]; ok {
		return label
	}
	label := strconv.Itoa(ref.Number)
	switch {
	case ref.CustomMark || ref.Number <= 0:
		custom := 1
		for _, l := range w.labels {
			if strings.HasPrefix(l, "c") {
				custom++
			}
		}
		label = "c" + strconv.Itoa(custom)
	case ref.Kind == docx.Endnote:
		label = "e" + label
	}
	for taken := true; taken; { // etykieta zajęta, gdy plik numeruje niespójnie
		taken = false
		for _, l := range w.labels {
			if l == label {
				label, taken = label+"a", true
			}
		}
	}
	body := w.nested(ref.Note.Blocks, true)
	if body == "" {
		label = ""
	} else {
		// Treść definicji jest wcięta o cztery odstępy; pierwszy blok zaczyna się w wierszu etykiety.
		w.notes = append(w.notes, "[^"+label+"]: "+strings.ReplaceAll(strings.ReplaceAll(body, "\n", "\n    "), "\n    \n", "\n\n"))
	}
	w.labels[ref.Note] = label
	return label
}

// forget cofa definicje przypisów dopisane od stanu notes (tabela, której nie zapisano).
func (w *writer) forget(notes int) {
	if len(w.notes) == notes {
		return
	}
	kept := map[string]bool{}
	for _, def := range w.notes[:notes] {
		label, _, _ := strings.Cut(def, "]")
		kept[strings.TrimPrefix(label, "[^")] = true
	}
	for note, label := range w.labels {
		if label != "" && !kept[label] {
			delete(w.labels, note)
		}
	}
	w.notes = w.notes[:notes]
}

// nested zapisuje bloki jako osobny tekst Markdown, ze stratami w tym samym raporcie.
func (w *writer) nested(blocks []docx.Block, note bool) string {
	sub := &writer{shared: w.shared, inNote: note || w.inNote}
	sub.blocks(blocks)
	return sub.out.String()
}

// unsupportedImages to typy zawartości obrazów, których przeglądarki nie pokazują.
var unsupportedImages = map[string]bool{"image/x-emf": true, "image/emf": true, "image/x-wmf": true, "image/wmf": true,
	"image/tiff": true, "image/x-pict": true, "image/vnd.ms-photo": true}

// image zapisuje obraz jako ![tekst alternatywny](adres "tytuł") (MD-015). Obraz bez adresu daje sam tekst
// alternatywny ze zgłoszeniem.
func (w *writer) image(items []item, img *docx.Image, ctx context) []item {
	alt, tip := img.Description, img.Title
	if alt == "" {
		alt, tip = img.Title, ""
	}
	alt = strings.Join(strings.Fields(alt), " ")
	text := func(reason, detail string) []item {
		w.loss(reason, detail)
		for _, r := range alt {
			items = append(items, item{kind: char, r: r})
		}
		return items
	}
	var dest string
	switch {
	case img.Resource == nil && img.URL != "":
		return text(LossImageOmitted, "linked")
	case img.Resource == nil:
		return text(LossImageOmitted, "no data")
	case w.opts.ImageURL != nil:
		dest = w.opts.ImageURL(img)
	default:
		dest = strings.TrimPrefix(strings.TrimPrefix(img.Resource.Part, "/"), "word/")
	}
	if dest == "" {
		return text(LossImageOmitted, "no address")
	}
	if s := scheme(dest); s != "" && !w.schemes[s] {
		return text(LossLinkSchemeBlocked, dest)
	}
	if img.Floating {
		w.loss(LossImagePositionDropped, "")
	}
	if unsupportedImages[strings.ToLower(img.Resource.ContentType)] {
		w.loss(LossImageFormatUnsupported, img.Resource.ContentType)
	}
	md := "![" + escapeText(alt, "\\`*_[]<~|") + "](" + destination(dest)
	if tip != "" {
		md += ` "` + title(tip) + `"`
	}
	return append(items, item{kind: atom, text: md + ")"})
}
