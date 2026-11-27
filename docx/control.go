package docx

import (
	"github.com/polestorm/goxmlgo/xmlreader"
)

const (
	nsW14 = "http://schemas.microsoft.com/office/word/2010/wordml"
	nsW15 = "http://schemas.microsoft.com/office/word/2012/wordml"
)

// understood to elementy z przestrzeni nazw rozszerzeń Worda, które czytnik rozumie, choć plik oznacza te
// przestrzenie jako pomijalne: rodzaje kontrolek treści, których ECMA-376 nie ma (pole wyboru, sekcja powtarzana).
// Zgodnie z częścią 3 normy pomijalność dotyczy tylko tego, czego program nie rozumie.
var understood = map[xmlreader.Name]bool{
	{Space: nsW14, Local: "checkbox"}: true, {Space: nsW14, Local: "checked"}: true,
	{Space: nsW15, Local: "repeatingSection"}: true, {Space: nsW15, Local: "repeatingSectionItem"}: true,
}

// controlKinds to elementy w:sdtPr, które mówią o rodzaju kontrolki.
var controlKinds = map[string]ControlKind{
	"text": ControlText, "richText": ControlRichText, "date": ControlDate, "dropDownList": ControlDropDown,
	"comboBox": ControlComboBox, "picture": ControlPicture, "docPartObj": ControlDocPart, "docPartList": ControlDocPart,
	"group": ControlGroup, "equation": ControlEquation, "citation": ControlCitation, "bibliography": ControlBibliography,
}

// sdt czyta w:sdt: właściwości do c, potem content dla każdego elementu w:sdtContent.
func (p *parser) sdt(c *ContentControl, content func(t xmlreader.Token) error) error {
	c.Kind = ControlRichText
	return p.each(func(t xmlreader.Token) error {
		if !isW(t.Name) {
			return p.unsupported(t)
		}
		switch t.Name.Local {
		case "sdtPr":
			return p.each(func(t xmlreader.Token) error { return p.controlProp(c, t) })
		case "sdtEndPr":
			return p.skip()
		case "sdtContent":
			return p.each(content)
		}
		return p.unsupported(t)
	})
}

// controlProp czyta jeden element w:sdtPr.
func (p *parser) controlProp(c *ContentControl, t xmlreader.Token) error {
	switch {
	case t.Name.Space == nsW14 && t.Name.Local == "checkbox":
		c.Kind = ControlCheckbox
		return p.each(func(t xmlreader.Token) error {
			if t.Name.Space == nsW14 && t.Name.Local == "checked" {
				for _, a := range t.Attrs {
					if a.Name.Space == nsW14 && a.Name.Local == "val" {
						c.Checked = a.Value == "1" || a.Value == "true" || a.Value == "on"
					}
				}
			}
			return p.skip()
		})
	case t.Name.Space == nsW15 && t.Name.Local == "repeatingSection":
		c.Kind = ControlRepeatingSection
		return p.skip()
	case t.Name.Space == nsW15 && t.Name.Local == "repeatingSectionItem":
		c.Kind = ControlRepeatingItem
		return p.skip()
	case !isW(t.Name):
		return p.unsupported(t)
	}
	if kind, ok := controlKinds[t.Name.Local]; ok {
		c.Kind = kind
	}
	switch t.Name.Local {
	case "alias":
		c.Title = wval(t)
	case "tag":
		c.Tag = wval(t)
	case "lock":
		c.Lock = wval(t)
	case "showingPlcHdr":
		c.Placeholder = onOff(t) == on
	case "dataBinding":
		c.Binding, _ = wattr(t, "xpath")
	case "date":
		c.Date, _ = wattr(t, "fullDate")
		return p.each(func(t xmlreader.Token) error {
			if isW(t.Name) && t.Name.Local == "dateFormat" {
				c.DateFormat = wval(t)
			}
			return p.skip() // język, kalendarz i sposób zapisu daty w danych powiązanych
		})
	case "dropDownList", "comboBox":
		return p.each(func(t xmlreader.Token) error {
			if isW(t.Name) && t.Name.Local == "listItem" {
				item := ControlItem{}
				item.Display, _ = wattr(t, "displayText")
				item.Value, _ = wattr(t, "value")
				if item.Display == "" {
					item.Display = item.Value
				}
				c.Items = append(c.Items, item)
				return p.skip()
			}
			return p.unsupported(t)
		})
	case "docPartObj", "docPartList":
		return p.each(func(t xmlreader.Token) error {
			if isW(t.Name) && t.Name.Local == "docPartGallery" {
				c.Gallery = wval(t)
			}
			return p.skip()
		})
	default:
		if controlKinds[t.Name.Local] == "" && !controlPresentation[t.Name.Local] {
			return p.unsupported(t)
		}
	}
	return p.skip()
}

// transparent czyta element, który tylko opakowuje treść (w:customXml, w:bdo, w:dir): jego właściwości są
// pomijane, a treść trafia do content.
func (p *parser) transparent(content func(t xmlreader.Token) error) error {
	return p.each(func(t xmlreader.Token) error {
		if isW(t.Name) && t.Name.Local == "customXmlPr" {
			return p.skip()
		}
		return content(t)
	})
}
