# godocxgo

Reads Word documents (DOCX, WordprocessingML from ECMA-376) in pure Go and converts them to Markdown in one
canonical form, with a report of everything that could not be carried over. No cgo; the only
dependencies outside the Go standard library are two modules of the same family, which have none themselves:
[goxmlgo](https://github.com/polestorm/goxmlgo) (XML) and [gozipgo](https://github.com/polestorm/gozipgo) (ZIP).

Status: in development; the groundwork (corpus, element inventory, loss codes, tools) is done and the reader is
next. The first release reads DOCX; writing (filling in and changing existing documents, then creating new ones) is
planned after it.

Planned API:

```go
import (
	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/mdwriter"
)

doc, losses, err := docx.Read(f, size, docx.Options{})       // document model; limits against zip bombs
md, assets, more := mdwriter.Write(doc, mdwriter.Options{   // canonical Markdown, images as assets
	ImageTarget: func(a docx.Asset) string { return "asset:" + a.SHA256 },
})
for _, l := range append(losses, more...) {
	fmt.Println(l.Code, l.Part, l.Path, l.Text) // e.g. table-merged-cells word/document.xml /body/tbl[3] "…"
}
```

Goals:

- **two layers**: a document model that callers can walk themselves (paragraph text independent of how Word split
  it into runs, tables with merged cells, content controls), and a Markdown writer on top of it;
- **one canonical Markdown**: ATX headings, `-` and `1.` lists, fenced code, inline links, GFM tables, no raw HTML;
  the same document always gives the same bytes;
- **no silent loss**: every element of the document body is either converted or reported with a stable code and
  its location;
- **safe by default**: limits on archive size, entry count, compression ratio and depth; external relationships
  (linked images, remote templates) are never fetched.

Not in scope: rendering DOCX faithfully (layout, pages, fonts), the binary `.doc` format.

Licence: Apache 2.0.
