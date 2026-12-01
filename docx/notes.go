package docx

import (
	"github.com/polestorm/godocxgo/internal/opc"
	"github.com/polestorm/goxmlgo/xmlreader"
)

const (
	relFootnotes = relPrefix + "footnotes"
	relEndnotes  = relPrefix + "endnotes"
	relComments  = relPrefix + "comments"
)

// LossReferenceMissing: the text refers to a footnote, an endnote or a comment that the file does not have.
// Detail is the kind and the identifier.
const LossReferenceMissing = "reference-missing"

// content to to, co czytnik części treści dzieli z innymi częściami dokumentu: style, numeracja (liczniki biegną
// przez wszystkie części) oraz przypisy i komentarze, do których odsyła tekst.
type content struct {
	pkg       *opc.Package
	styles    *styleSheet
	numbering *numbering
	footnotes map[string]*Note
	endnotes  map[string]*Note
	comments  map[string]*Comment
	noteCount map[NoteKind]int
	doc       *Document
	headers   map[string][]Block // części nagłówków i stopek już przeczytane
	resources map[string]*Resource
	// straty z części nagłówków i stopek, w kolejności pierwszego wskazania
	headerLosses []Loss
	budget       *int // Options.MaxElements, wspólny dla wszystkich części
}

// open otwiera część treści i czyta do jej elementu głównego; zwraca czytnik z relacjami tej części i funkcję
// zamykającą.
func (c *content) open(part string, losses *[]Loss) (*parser, func(), error) {
	rels, err := c.pkg.Relationships(part)
	if err != nil {
		return nil, nil, convertError(err)
	}
	relByID := map[string]opc.Relationship{}
	for _, rel := range rels {
		relByID[rel.ID] = rel
	}
	rc, err := c.pkg.OpenPart(part)
	if err != nil {
		return nil, nil, convertError(err)
	}
	p := newParser(rc, part, losses, c.budget)
	p.styles, p.numbering, p.rels, p.content = c.styles, c.numbering, relByID, c
	if _, err := p.root(); err != nil {
		rc.Close()
		return nil, nil, err
	}
	return p, func() { rc.Close() }, nil
}

// items czyta część, której element główny zawiera elementy o nazwie local z treścią blokową (przypisy,
// komentarze). item dostaje znacznik elementu, zanim czytnik pójdzie dalej (atrybuty znacznika są ważne tylko do
// następnego kroku czytnika XML), i zwraca funkcję, która przyjmie bloki elementu.
func (c *content) items(part, local string, losses *[]Loss, item func(t xmlreader.Token) func(blocks []Block)) error {
	p, done, err := c.open(part, losses)
	if err != nil {
		return err
	}
	defer done()
	return p.each(func(t xmlreader.Token) error {
		if !isW(t.Name) || t.Name.Local != local {
			return p.unsupported(t)
		}
		finish := item(t)
		var blocks []Block
		err := p.each(func(t xmlreader.Token) error {
			return p.block(t, func(b Block) { blocks = append(blocks, b) })
		})
		p.fields, p.pending = nil, nil // pole i zakładka nie przechodzą między przypisami
		finish(blocks)
		return err
	})
}

// notes czyta część przypisów. Przypisy rodzaju innego niż zwykły (linia oddzielająca i jej warianty) opisują
// układ strony i są pomijane.
func (c *content) notes(part, local string, kind NoteKind, losses *[]Loss) ([]*Note, map[string]*Note, error) {
	var list []*Note
	byID := map[string]*Note{}
	err := c.items(part, local, losses, func(t xmlreader.Token) func([]Block) {
		n := &Note{Kind: kind}
		n.ID, _ = wattr(t, "id")
		typ, _ := wattr(t, "type")
		return func(blocks []Block) {
			if typ != "" && typ != "normal" {
				return
			}
			n.Blocks = blocks
			list = append(list, n)
			if _, dup := byID[n.ID]; !dup {
				byID[n.ID] = n
			}
		}
	})
	return list, byID, err
}

// readContent czyta treść dokumentu: style i numerację, komentarze, przypisy i część główną, a z niej nagłówki
// i stopki sekcji. Straty są w kolejności: część główna, nagłówki i stopki, przypisy dolne, przypisy końcowe,
// komentarze.
func readContent(pkg *opc.Package, main string, doc *Document, losses *[]Loss, budget *int) error {
	rels, err := pkg.Relationships(main)
	if err != nil {
		return convertError(err)
	}
	c := &content{budget: budget, pkg: pkg, styles: newStyleSheet(), numbering: newNumbering(), noteCount: map[NoteKind]int{},
		doc: doc, headers: map[string][]Block{}, resources: map[string]*Resource{}}
	parts := map[string]string{}
	for _, rel := range rels {
		if rel.External {
			continue
		}
		if _, ok := pkg.Part(rel.TargetPart); !ok {
			continue
		}
		if _, dup := parts[rel.Type]; !dup {
			parts[rel.Type] = rel.TargetPart
		}
	}
	if part, ok := parts[relNumbering]; ok {
		if err := readNumbering(pkg, part, c.numbering, budget); err != nil {
			return err
		}
	}
	if part, ok := parts[relStyles]; ok {
		if err := readStyles(pkg, part, c.styles, budget); err != nil {
			return err
		}
	}
	var commentLosses, footnoteLosses, endnoteLosses []Loss
	if part, ok := parts[relComments]; ok {
		c.comments = map[string]*Comment{}
		err := c.items(part, "comment", &commentLosses, func(t xmlreader.Token) func([]Block) {
			cm := &Comment{}
			cm.ID, _ = wattr(t, "id")
			cm.Author, _ = wattr(t, "author")
			cm.Initials, _ = wattr(t, "initials")
			cm.Date, _ = wattr(t, "date")
			return func(blocks []Block) {
				cm.Blocks = blocks
				doc.Comments = append(doc.Comments, cm)
				if _, dup := c.comments[cm.ID]; !dup {
					c.comments[cm.ID] = cm
				}
			}
		})
		if err != nil {
			return err
		}
	}
	if part, ok := parts[relFootnotes]; ok {
		if doc.Footnotes, c.footnotes, err = c.notes(part, "footnote", Footnote, &footnoteLosses); err != nil {
			return err
		}
	}
	if part, ok := parts[relEndnotes]; ok {
		if doc.Endnotes, c.endnotes, err = c.notes(part, "endnote", Endnote, &endnoteLosses); err != nil {
			return err
		}
	}
	p, done, err := c.open(main, losses)
	if err != nil {
		return err
	}
	defer done()
	err = p.each(func(t xmlreader.Token) error {
		switch {
		case isW(t.Name) && t.Name.Local == "background":
			return p.skip() // tło strony: wygląd (OBJ-011)
		case !isW(t.Name) || t.Name.Local != "body":
			return p.unsupported(t)
		}
		return p.each(func(t xmlreader.Token) error {
			if isW(t.Name) && t.Name.Local == "sectPr" {
				_, err := p.section()
				return err
			}
			return p.block(t, func(b Block) { doc.Body = append(doc.Body, b) })
		})
	})
	*losses = append(append(append(append(*losses, c.headerLosses...), footnoteLosses...), endnoteLosses...), commentLosses...)
	return err
}

// noteRef czyta w:footnoteReference albo w:endnoteReference: odsyłacz dostaje numer kolejny wśród odsyłaczy
// swojego rodzaju, o ile nie ma własnego znaku.
func (p *parser) noteRef(t xmlreader.Token, kind NoteKind) {
	ref := &NoteRef{Kind: kind}
	ref.ID, _ = wattr(t, "id")
	if v, ok := wattr(t, "customMarkFollows"); ok && v != "0" && v != "false" && v != "off" {
		ref.CustomMark = true
	}
	notes := p.content.footnotes
	if kind == Endnote {
		notes = p.content.endnotes
	}
	if ref.Note = notes[ref.ID]; ref.Note == nil {
		p.loss(LossReferenceMissing, t.Line, t.Column, string(kind)+" "+ref.ID)
	}
	if !ref.CustomMark {
		p.content.noteCount[kind]++
		ref.Number = p.content.noteCount[kind]
	}
	p.add(ref)
}

// commentMark czyta znacznik komentarza: początek i koniec zakresu albo odsyłacz. Zwraca nil dla komentarza,
// którego nie ma (zgłoszonego).
func (p *parser) commentMark(t xmlreader.Token) Inline {
	kinds := map[string]CommentMarkKind{"commentRangeStart": CommentStart, "commentRangeEnd": CommentEnd, "commentReference": CommentReference}
	id, _ := wattr(t, "id")
	cm := p.content.comments[id]
	if cm == nil {
		p.loss(LossReferenceMissing, t.Line, t.Column, "comment "+id)
		return nil
	}
	return &CommentMark{Kind: kinds[t.Name.Local], Comment: cm}
}
