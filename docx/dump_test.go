package docx

import (
	"fmt"
	"strings"
)

// dump zapisuje model dokumentu jako tekst, jeden węzeł w wierszu: postać wzorców korpusu (*.model.txt) i sposób
// porównywania dokumentów w testach.
// sections to sekcje dokumentu właśnie zrzucanego: akapit kończący sekcję podaje jej numer.
var sections []*Section

func dump(doc *Document) string {
	sections = doc.Sections
	var b strings.Builder
	fmt.Fprintf(&b, "document conformance=%s", doc.Conformance)
	if doc.MacroEnabled {
		b.WriteString(" macros")
	}
	if doc.Template {
		b.WriteString(" template")
	}
	b.WriteByte('\n')
	if doc.Metadata != (Metadata{}) {
		fmt.Fprintf(&b, "metadata %+v\n", doc.Metadata)
	}
	dumpBlocks(&b, doc.Body, "")
	for i, sec := range doc.Sections {
		fmt.Fprintf(&b, "section %d", i+1)
		if sec.Break != "" {
			fmt.Fprintf(&b, " break=%s", sec.Break)
		}
		if sec.TitlePage {
			b.WriteString(" title-page")
		}
		b.WriteByte('\n')
		for _, hf := range sec.Headers {
			fmt.Fprintf(&b, "  header %s %s\n", hf.Kind, hf.Part)
			dumpBlocks(&b, hf.Blocks, "    ")
		}
		for _, hf := range sec.Footers {
			fmt.Fprintf(&b, "  footer %s %s\n", hf.Kind, hf.Part)
			dumpBlocks(&b, hf.Blocks, "    ")
		}
	}
	for _, list := range [][]*Note{doc.Footnotes, doc.Endnotes} {
		for _, n := range list {
			fmt.Fprintf(&b, "%s id=%s\n", n.Kind, n.ID)
			dumpBlocks(&b, n.Blocks, "  ")
		}
	}
	for _, c := range doc.Comments {
		fmt.Fprintf(&b, "comment id=%s author=%q initials=%q date=%s\n", c.ID, c.Author, c.Initials, c.Date)
		dumpBlocks(&b, c.Blocks, "  ")
	}
	for _, r := range doc.Resources {
		fmt.Fprintf(&b, "resource %s type=%s size=%d\n", r.Part, r.ContentType, r.Size)
	}
	return b.String()
}

func dumpBlocks(b *strings.Builder, blocks []Block, indent string) {
	for _, block := range blocks {
		b.WriteString(indent)
		switch block := block.(type) {
		case *Paragraph:
			b.WriteString("p")
			if block.Style != "" {
				fmt.Fprintf(b, " style=%s name=%q", block.Style, block.StyleName)
			}
			if block.HeadingLevel > 0 {
				fmt.Fprintf(b, " heading=%d", block.HeadingLevel)
			}
			if block.Alignment != "" {
				fmt.Fprintf(b, " align=%s", block.Alignment)
			}
			if block.PageBreakBefore {
				b.WriteString(" page-break-before")
			}
			if block.DropCap {
				b.WriteString(" drop-cap")
			}
			if block.Indent != 0 {
				fmt.Fprintf(b, " left=%d", block.Indent)
			}
			if block.EndsSection != nil {
				for i, sec := range sections {
					if sec == block.EndsSection {
						fmt.Fprintf(b, " ends-section=%d", i+1)
					}
				}
			}
			if block.Mark != nil {
				fmt.Fprintf(b, " mark-%s%s", block.Mark.Kind, revisionText(block.Mark))
			}
			if n := block.Numbering; n != nil {
				fmt.Fprintf(b, " list=%d level=%d format=%s number=%d label=%q indent=%d", n.List, n.Level, n.Format, n.Number, n.Label, n.Indent)
			}
			fmt.Fprintf(b, " @%d:%d\n", block.Source.Line, block.Source.Column)
			dumpInlines(b, block.Inlines, indent+"  ")
		case *Table:
			fmt.Fprintf(b, "table cols=%d", block.Columns)
			if block.Style != "" {
				fmt.Fprintf(b, " style=%s name=%q", block.Style, block.StyleName)
			}
			if block.Title != "" {
				fmt.Fprintf(b, " title=%q", block.Title)
			}
			if block.Description != "" {
				fmt.Fprintf(b, " description=%q", block.Description)
			}
			fmt.Fprintf(b, " @%d:%d\n", block.Source.Line, block.Source.Column)
			for _, row := range block.Rows {
				b.WriteString(indent + "  row")
				if row.Header {
					b.WriteString(" header")
				}
				if row.Revision != nil {
					fmt.Fprintf(b, " %s%s", row.Revision.Kind, revisionText(row.Revision))
				}
				b.WriteString(controlsText(row.Controls))
				if row.GridBefore > 0 {
					fmt.Fprintf(b, " before=%d", row.GridBefore)
				}
				b.WriteByte('\n')
				for _, cell := range row.Cells {
					fmt.Fprintf(b, "%s    cell col=%d", indent, cell.Column)
					if cell.ColSpan != 1 {
						fmt.Fprintf(b, " colspan=%d", cell.ColSpan)
					}
					if cell.RowSpan != 1 {
						fmt.Fprintf(b, " rowspan=%d", cell.RowSpan)
					}
					if cell.Revision != nil {
						fmt.Fprintf(b, " %s%s", cell.Revision.Kind, revisionText(cell.Revision))
					}
					b.WriteString(controlsText(cell.Controls))
					if cell.MergedAbove {
						b.WriteString(" merged-above")
					}
					b.WriteByte('\n')
					dumpBlocks(b, cell.Blocks, indent+"      ")
				}
			}
		case *ControlBlock:
			fmt.Fprintf(b, "control%s\n", controlText(&block.ContentControl))
			dumpBlocks(b, block.Blocks, indent+"  ")
		default:
			fmt.Fprintf(b, "UNKNOWN %T\n", block)
		}
	}
}

func controlText(c *ContentControl) string {
	s := " kind=" + string(c.Kind)
	if c.Tag != "" {
		s += fmt.Sprintf(" tag=%q", c.Tag)
	}
	if c.Title != "" {
		s += fmt.Sprintf(" title=%q", c.Title)
	}
	if c.Placeholder {
		s += " placeholder"
	}
	if c.Kind == ControlCheckbox {
		s += fmt.Sprintf(" checked=%v", c.Checked)
	}
	if len(c.Items) > 0 {
		s += fmt.Sprintf(" items=%q", c.Items)
	}
	if c.Date != "" || c.DateFormat != "" {
		s += fmt.Sprintf(" date=%s format=%q", c.Date, c.DateFormat)
	}
	if c.Gallery != "" {
		s += fmt.Sprintf(" gallery=%q", c.Gallery)
	}
	if c.Lock != "" {
		s += " lock=" + c.Lock
	}
	if c.Binding != "" {
		s += fmt.Sprintf(" binding=%q", c.Binding)
	}
	return s
}

func drawingText(name, title, description string, floating bool) string {
	s := ""
	if name != "" {
		s += fmt.Sprintf(" name=%q", name)
	}
	if title != "" {
		s += fmt.Sprintf(" title=%q", title)
	}
	if description != "" {
		s += fmt.Sprintf(" descr=%q", description)
	}
	if floating {
		s += " floating"
	}
	return s
}

func controlsText(controls []*ContentControl) string {
	s := ""
	for _, c := range controls {
		s += " control[" + strings.TrimSpace(controlText(c)) + "]"
	}
	return s
}

func revisionText(r *Revision) string {
	return fmt.Sprintf(" author=%q date=%s", r.Author, r.Date)
}

func formatFlags(f Format) string {
	var flags []string
	for _, x := range []struct {
		on   bool
		name string
	}{{f.Bold, "b"}, {f.Italic, "i"}, {f.Underline, "u"}, {f.Strike, "strike"}, {f.Superscript, "sup"}, {f.Subscript, "sub"},
		{f.SmallCaps, "smallcaps"}, {f.AllCaps, "caps"}, {f.Hidden, "hidden"}} {
		if x.on {
			flags = append(flags, x.name)
		}
	}
	if f.Highlight != "" {
		flags = append(flags, "highlight="+f.Highlight)
	}
	if f.Color != "" {
		flags = append(flags, "color="+f.Color)
	}
	if f.Shading != "" {
		flags = append(flags, "shading="+f.Shading)
	}
	if f.Style != "" {
		flags = append(flags, "style="+f.Style)
	}
	if len(flags) == 0 {
		return ""
	}
	return " [" + strings.Join(flags, " ") + "]"
}

func dumpInlines(b *strings.Builder, inlines []Inline, indent string) {
	for _, in := range inlines {
		b.WriteString(indent)
		switch in := in.(type) {
		case *Text:
			fmt.Fprintf(b, "text %q%s\n", in.Text, formatFlags(in.Format))
		case *Tab:
			b.WriteString("tab\n")
		case *Break:
			fmt.Fprintf(b, "break %s\n", in.Kind)
		case *Symbol:
			unicode := ""
			if in.Unicode != 0 {
				unicode = fmt.Sprintf(" unicode=%04X", in.Unicode)
			}
			fmt.Fprintf(b, "sym font=%q char=%04X%s%s\n", in.Font, in.Char, unicode, formatFlags(in.Format))
		case *Bookmark:
			fmt.Fprintf(b, "bookmark %q\n", in.Name)
		case *Link:
			b.WriteString("link")
			if in.URL != "" {
				fmt.Fprintf(b, " url=%q", in.URL)
			}
			if in.Anchor != "" {
				fmt.Fprintf(b, " anchor=%q", in.Anchor)
			}
			if in.Tooltip != "" {
				fmt.Fprintf(b, " tooltip=%q", in.Tooltip)
			}
			b.WriteByte('\n')
			dumpInlines(b, in.Inlines, indent+"  ")
		case *NoteRef:
			fmt.Fprintf(b, "%s-ref id=%s number=%d", in.Kind, in.ID, in.Number)
			if in.CustomMark {
				b.WriteString(" custom-mark")
			}
			if in.Note == nil {
				b.WriteString(" missing")
			}
			b.WriteByte('\n')
		case *CommentMark:
			fmt.Fprintf(b, "comment-%s id=%s\n", in.Kind, in.Comment.ID)
		case *ControlInline:
			fmt.Fprintf(b, "control%s\n", controlText(&in.ContentControl))
			dumpInlines(b, in.Inlines, indent+"  ")
		case *Change:
			fmt.Fprintf(b, "%s%s\n", in.Kind, revisionText(&in.Revision))
			dumpInlines(b, in.Inlines, indent+"  ")
		case *Image:
			b.WriteString("image")
			if in.Resource != nil {
				fmt.Fprintf(b, " part=%s type=%s", in.Resource.Part, in.Resource.ContentType)
			}
			if in.URL != "" {
				fmt.Fprintf(b, " url=%q", in.URL)
			}
			b.WriteString(drawingText(in.Name, in.Title, in.Description, in.Floating))
			if in.Object {
				b.WriteString(" object")
			}
			b.WriteByte('\n')
		case *TextBox:
			fmt.Fprintf(b, "textbox%s\n", drawingText(in.Name, in.Title, in.Description, in.Floating))
			dumpBlocks(b, in.Blocks, indent+"  ")
		case *Math:
			fmt.Fprintf(b, "math %q", in.Text)
			if tex, notes := in.LaTeX(); in.Nodes != nil {
				fmt.Fprintf(b, " latex %q", tex)
				for _, n := range notes {
					fmt.Fprintf(b, " note %q", n)
				}
			}
			if in.Display {
				b.WriteString(" display")
			}
			b.WriteByte('\n')
		case *Field:
			fmt.Fprintf(b, "field %q", in.Instruction)
			if in.Continued {
				b.WriteString(" continued")
			}
			if in.Continues {
				b.WriteString(" continues")
			}
			if f := in.Form; f != nil {
				fmt.Fprintf(b, " form=%s name=%q", f.Kind, f.Name)
				if f.Disabled {
					b.WriteString(" disabled")
				}
				if f.Help != "" || f.Status != "" {
					fmt.Fprintf(b, " help=%q status=%q", f.Help, f.Status)
				}
				switch f.Kind {
				case FormText:
					fmt.Fprintf(b, " type=%s default=%q format=%q max=%d", f.TextType, f.Default, f.Format, f.MaxLength)
				case FormCheckbox:
					fmt.Fprintf(b, " checked=%v", f.Checked)
				case FormDropDown:
					fmt.Fprintf(b, " items=%q selected=%d", f.Items, f.Selected)
				}
			}
			b.WriteByte('\n')
			dumpInlines(b, in.Result, indent+"  ")
		case *Ruby:
			b.WriteString("ruby\n")
			dumpInlines(b, in.Base, indent+"  ")
			fmt.Fprintf(b, "%s  guide\n", indent)
			dumpInlines(b, in.Text, indent+"    ")
		default:
			fmt.Fprintf(b, "UNKNOWN %T\n", in)
		}
	}
}

// dumpLosses zapisuje raport strat, jeden wpis w wierszu.
func dumpLosses(losses []Loss) string {
	var b strings.Builder
	for _, l := range losses {
		fmt.Fprintf(&b, "%s\t%s\t%s\t%d:%d\t%s\n", l.Code, l.Part, l.Path, l.Line, l.Column, l.Detail)
	}
	return b.String()
}
