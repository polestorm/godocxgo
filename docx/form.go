package docx

import (
	"strconv"

	"github.com/polestorm/goxmlgo/xmlreader"
)

// LossFieldWithoutResult: an element that stands for a value the program computes (the current date, a page
// number) and for which the file stores no result. Detail is the name of the element.
const LossFieldWithoutResult = "field-without-result"

// formField czyta w:ffData: opis pola formularza starszego typu (pole tekstowe, pole wyboru, lista rozwijana).
func (p *parser) formField() (*FormField, error) {
	f := &FormField{}
	checked, result := unset, -1
	err := p.each(func(t xmlreader.Token) error {
		if !isW(t.Name) {
			return p.unsupported(t)
		}
		switch t.Name.Local {
		case "name":
			f.Name = wval(t)
		case "enabled":
			f.Disabled = onOff(t) == off
		case "helpText":
			f.Help = wval(t)
		case "statusText":
			f.Status = wval(t)
		case "textInput":
			f.Kind = FormText
			return p.each(func(t xmlreader.Token) error {
				if !isW(t.Name) {
					return p.unsupported(t)
				}
				switch t.Name.Local {
				case "type":
					f.TextType = wval(t)
				case "default":
					f.Default = wval(t)
				case "format":
					f.Format = wval(t)
				case "maxLength":
					if n, err := strconv.Atoi(wval(t)); err == nil && n > 0 {
						f.MaxLength = n
					}
				default:
					return p.unsupported(t)
				}
				return p.skip()
			})
		case "checkBox":
			f.Kind = FormCheckbox
			return p.each(func(t xmlreader.Token) error {
				if !isW(t.Name) {
					return p.unsupported(t)
				}
				switch t.Name.Local {
				case "checked":
					checked = onOff(t)
				case "default":
					if checked == unset {
						checked = onOff(t)
					}
				case "size", "sizeAuto":
				default:
					return p.unsupported(t)
				}
				return p.skip()
			})
		case "ddList":
			f.Kind = FormDropDown
			return p.each(func(t xmlreader.Token) error {
				if !isW(t.Name) {
					return p.unsupported(t)
				}
				switch t.Name.Local {
				case "listEntry":
					f.Items = append(f.Items, wval(t))
				case "result":
					if n, err := strconv.Atoi(wval(t)); err == nil {
						result = n
					}
				case "default":
					if n, err := strconv.Atoi(wval(t)); err == nil && result < 0 {
						result = n
					}
				default:
					return p.unsupported(t)
				}
				return p.skip()
			})
		default:
			if !formPresentation[t.Name.Local] {
				return p.unsupported(t)
			}
		}
		return p.skip()
	})
	f.Checked = checked == on
	if result >= 0 && result < len(f.Items) {
		f.Selected = result
	}
	return f, err
}

// collect czyta treść w wierszu elementu do osobnej listy, obok bieżącego kontenera.
func (p *parser) collect() ([]Inline, error) {
	c := &container{}
	p.stack = append(p.stack, c)
	err := p.each(p.inline)
	if p.onStack(c) {
		p.closeTo(c, false)
	}
	c.flush()
	return c.inlines, err
}

// ruby czyta w:ruby: tekst podstawowy z zapisem wymowy nad nim (pisma wschodnioazjatyckie).
func (p *parser) ruby() error {
	ruby := &Ruby{}
	err := p.each(func(t xmlreader.Token) (err error) {
		if !isW(t.Name) {
			return p.unsupported(t)
		}
		switch t.Name.Local {
		case "rubyPr":
			return p.skip()
		case "rubyBase":
			ruby.Base, err = p.collect()
		case "rt":
			ruby.Text, err = p.collect()
		default:
			return p.unsupported(t)
		}
		return err
	})
	p.reopen()
	p.add(ruby)
	return err
}
