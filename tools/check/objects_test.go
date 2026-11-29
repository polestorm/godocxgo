package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/mdwriter"
	"github.com/polestorm/gomdgo/markdown"
)

// readObjects czyta Markdown przez gomdgo z włączonymi przypisami i zwraca obrazy (tekst alternatywny i adres),
// liczbę odesłań do przypisów oraz teksty definicji przypisów w kolejności dokumentu.
func readObjects(src []byte) (images, notes []string, refs int, problem string) {
	inNote, inImage := false, false
	markdown.New(markdown.Config{Enable: markdown.Footnotes}).Parse(src).Walk(func(n markdown.Node, entering bool) bool {
		switch n.Kind() {
		case markdown.KindDocument, markdown.KindParagraph, markdown.KindList, markdown.KindItem, markdown.KindStrong, markdown.KindEmphasis,
			markdown.KindStrike, markdown.KindLink, markdown.KindHardBreak:
		case markdown.KindFootnote:
			if inNote = entering; entering {
				notes = append(notes, "")
			}
		case markdown.KindFootnoteRef:
			if entering {
				refs++
			}
		case markdown.KindImage:
			if inImage = entering; entering {
				images = append(images, n.Destination()+" ")
			}
		case markdown.KindText:
			switch {
			case !entering:
			case inImage:
				images[len(images)-1] += n.Text()
			case inNote:
				notes[len(notes)-1] += n.Text() + " "
			}
		default:
			if problem == "" {
				problem = fmt.Sprintf("node kind %d", n.Kind())
			}
		}
		return true
	})
	return images, notes, refs, problem
}

// TestObjectRoundtrip sprawdza zapis obrazów i przypisów niezależnym czytnikiem: losowe dokumenty (stałe ziarno)
// z obrazami o tekście alternatywnym ze znaków składni i z przypisami o treści z akapitów i list. gomdgo ma
// odczytać te same obrazy (adres, tekst alternatywny), tyle odesłań, ile zapisano, i definicje z tym samym
// tekstem; wynik nie ma znalezisk kontroli K6.
// REQ: MD-015 MD-016
func TestObjectRoundtrip(t *testing.T) {
	n := 20000
	if testing.Short() {
		n = 2000
	}
	rng := rand.New(rand.NewPCG(7, 8))
	piece := func() string {
		s := roundtripTexts[rng.IntN(len(roundtripTexts))]
		if s == "\n" || strings.TrimSpace(s) == "" {
			return "x"
		}
		return s
	}
	failures, objects := 0, 0
	for i := 0; i < n; i++ {
		var blocks []docx.Block
		var wantImages, wantNotes []string
		wantRefs, footnotes := 0, 0
		for j, count := 0, 1+rng.IntN(4); j < count; j++ {
			inlines := []docx.Inline{&docx.Text{Text: piece()}}
			if rng.IntN(2) == 0 {
				part := []string{"/word/media/image1.png", "/word/media/a b(c).png", "/customXml/x|y.png"}[rng.IntN(3)]
				alt := piece() + piece()
				inlines = append(inlines, &docx.Image{Resource: &docx.Resource{Part: part, ContentType: "image/png"}, Description: alt})
				wantImages = append(wantImages, strings.TrimPrefix(strings.TrimPrefix(part, "/"), "word/")+" "+strings.Join(strings.Fields(alt), " "))
				objects++
			}
			if rng.IntN(2) == 0 {
				footnotes++
				note := &docx.Note{Kind: docx.Footnote}
				text := ""
				for k, parts := 0, 1+rng.IntN(3); k < parts; k++ {
					s := piece()
					p := &docx.Paragraph{Inlines: []docx.Inline{&docx.Text{Text: s}}}
					if rng.IntN(3) == 0 {
						p.Numbering = &docx.Numbering{List: 1, Format: "bullet", Label: "o"}
					}
					note.Blocks = append(note.Blocks, p)
					text += strings.TrimSpace(s) + " "
				}
				inlines = append(inlines, &docx.NoteRef{Kind: docx.Footnote, Number: footnotes, Note: note}, &docx.Text{Text: piece()})
				wantNotes = append(wantNotes, text)
				wantRefs++
				objects++
			}
			blocks = append(blocks, &docx.Paragraph{Inlines: inlines})
		}
		md, _ := mdwriter.Write(&docx.Document{Body: blocks}, mdwriter.Options{})
		images, notes, refs, problem := readObjects(md)
		switch {
		case problem != "":
		case fmt.Sprintf("%q", images) != fmt.Sprintf("%q", wantImages):
			problem = fmt.Sprintf("images %q, want %q", images, wantImages)
		case refs != wantRefs:
			problem = fmt.Sprintf("%d references, want %d", refs, wantRefs)
		case fmt.Sprintf("%q", notes) != fmt.Sprintf("%q", wantNotes):
			problem = fmt.Sprintf("notes %q, want %q", notes, wantNotes)
		default:
			if findings := check(md); len(findings) > 0 {
				problem = fmt.Sprint(findings[0])
			}
		}
		if problem != "" {
			if failures++; failures <= 10 {
				t.Errorf("%s\n%s", problem, md)
			}
		}
	}
	if failures > 0 {
		t.Errorf("%d of %d documents differ", failures, n)
	}
	t.Logf("%d documents, %d images and notes", n, objects)
}
