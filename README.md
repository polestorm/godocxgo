# godocxgo

Reads Word documents (DOCX, WordprocessingML from ECMA-376) in pure Go and converts them to Markdown in one
canonical form, with a report of everything that could not be carried over. No cgo; the only
dependencies outside the Go standard library are two modules of the same family, which have none themselves:
[goxmlgo](https://github.com/polestorm/goxmlgo) (XML) and [gozipgo](https://github.com/polestorm/gozipgo) (ZIP).

Status: in development. `docx.Read` gives the paragraphs and headings of the document body, with text that does not
depend on how the file splits it into runs, the formatting the model keeps, fields, links and bookmarks, and the
numbers and bullets of lists and numbered headings, counted the way Word shows them, and tables with merged cells
and tables inside cells, and tracked changes (both versions; the text of a paragraph is the accepted one); it
and content controls with their tags, kinds and values (checkboxes, lists, dates, repeating rows); it reports
everything else with its place in the file. Footnotes, endnotes and reviewers' comments are read too. Sections with
their page headers and footers are in the model as well, and so are images (their data is read from the file on
request), text boxes, form fields of the older kind and equations (their structure as a tree, and as LaTeX through
`Math.LaTeX`). Every element of the
WordprocessingML schema that can occur in content is now either read or reported. The Markdown writer
(`mdwriter.Write`, [plan](docs/roadmap.md)) gives paragraphs and headings with bold, italic and
struck-through text, links, line breaks, nested lists, tables, images, footnotes and equations (LaTeX in `$…$`,
`$$…$$` and `math` blocks), escaped so that a CommonMark
reader gives the same text back; whatever Markdown cannot hold (comments, page headers, merged cells) is reported. The output is compared with
pandoc on public document sets; the method is in [docs/testing.md](docs/testing.md), the differences in
[docs/differences.md](docs/differences.md) (both in Polish). The first release reads DOCX; writing (filling in and changing existing documents, then creating new ones) is
planned after it. Requires Go 1.26 or newer.

Planned API:

```go
import (
	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/mdwriter"
)

doc, losses, err := docx.Read(f, size, docx.Options{})       // document model; limits against zip bombs
md, more := mdwriter.Write(doc, mdwriter.Options{})          // canonical Markdown and what it could not express
for _, l := range append(losses, more...) {
	fmt.Println(l.Code, l.Part, l.Path, l.Detail) // e.g. unsupported-element /word/document.xml /w:document[1]/w:body[1]/w:tbl[3] w:tbl
}
```

Goals:

- **two layers**: a document model that callers can walk themselves (paragraph text independent of how Word split
  it into runs, tables with merged cells, content controls), and a Markdown writer on top of it;
- **one canonical Markdown**: ATX headings, `-` and `1.` lists, fenced code, inline links, GFM tables, no raw HTML;
  the same document always gives the same bytes;
- **no silent loss**: every element of the document body is either converted or reported with a stable code and
  its location;
- **safe by default**: limits on archive size, entry count, compression ratio, depth and the number of elements; external relationships
  (linked images, remote templates) are never fetched.

Error codes: [docs/errors.md](docs/errors.md). Loss codes: [docs/losses.md](docs/losses.md). The evidence package
(requirements, the tests that check them and the result of the last run) is built by `tools/evidence`:
[docs/evidence.md](docs/evidence.md) (in Polish).

Not in scope: rendering DOCX faithfully (layout, pages, fonts), the binary `.doc` format.

Licence: Apache 2.0.
