# godocxgo

Reads Word documents (DOCX, WordprocessingML from ECMA-376) in pure Go into a document model, and writes that model
as Markdown in one canonical form, with a report of everything that could not be carried over. Written from the
specifications. No cgo; the only dependencies outside the Go standard library are two modules of the same family,
which have none themselves: [goxmlgo](https://github.com/polestorm/goxmlgo) (XML) and
[gozipgo](https://github.com/polestorm/gozipgo) (ZIP).

Compared with [pandoc](https://pandoc.org), the converter most people use to turn Word documents into
Markdown[^ref], on 3013 public Word documents (corpus and method are linked under the table):

| | godocxgo | pandoc 3.14 (`-t gfm`) |
|---|:---:|:---:|
| Documents read, of 3013[^read] | 2979 | 2982 🥇 |
| Documents with raw HTML in the Markdown, of the 2979 both read[^html] | 0 🥇 | 679 |
| Tables written as Markdown tables, of 9172[^tables] | 9172 🥇 | 6263 |
| Equations written as LaTeX[^math] | 992 🥇 | 526 |
| Paragraph text the same in both, of 187,082 blocks[^agree] | 99.07% | 99.07% |
| Headings, lists and tables of the same structure in both, of 194,522[^agree] | 99.27% | 99.27% |
| What was not carried over | reported: a stable code and the place for each element ([list](docs/losses.md)) | not measured |
| Model for programs | Go types: paragraph text independent of runs, tables with merged cells, content controls, tracked changes | pandoc's document tree (Haskell, or JSON from the program) |
| Hostile files (zip bombs, `../` names, relationship loops, nesting 10⁶ deep)[^hostile] | 34 of 34 within 1 s and 64 MB | not measured |
| The same bytes for the same file | tested, 10 runs | not measured |
| Form | Go library | program |
| Dependencies outside the standard library | 2, of the same family, no cgo | Haskell program |
| License | Apache 2.0 | GPL 2.0 or later |
| GitHub popularity[^pop] | new | 47,165 stars |

Where the documents come from: [The test corpus](#the-test-corpus). How each number was measured and how to repeat
it: [How the comparison was measured](#how-the-comparison-was-measured), in full in
[docs/methodology.md](docs/methodology.md); raw results: [docs/results](docs/results/).

[^ref]: pandoc is only run, as a program; godocxgo is written from the specifications, not from the source code of
    other converters ([docs/provenance.md](docs/provenance.md)). 🥇 marks the better value in a row where the two
    differ and the row can be measured for both.
[^read]: godocxgo refuses 34 documents with a stable error code ([docs/errors.md](docs/errors.md)): encrypted files,
    truncated or damaged archives, malformed XML, a DOCTYPE, inputs found by fuzzers of other projects. pandoc reads
    three of them: a table nested deeper than the depth limit of godocxgo, an archive entry whose Unicode path
    field gives another name than its header, and XML with an attribute repeated in one tag, which is not well-formed. godocxgo
    refuses all three on purpose: it reads a file in one way only or not at all
    ([docs/differences.md](docs/differences.md), in Polish).
[^html]: HTML blocks and inline HTML elements a CommonMark reader finds in the output, comments not counted. pandoc
    writes HTML for tables GFM cannot hold (2909 tables), for underlining and highlighting and for some images
    (12,802 inline elements in total); godocxgo writes Markdown only and reports what it simplified.
[^tables]: pandoc writes 2909 of the tables as HTML, which keeps merged cells and several paragraphs in a cell;
    godocxgo writes every table as a Markdown table and reports merged cells, nested tables and block content as
    simplifications (`table-merged-cells`, `table-nested`, `table-block-content`); with
    `mdwriter.Options.OmitComplexTables` it leaves such tables out for a caller that takes them from the model.
[^math]: Equations (Office Math) written as `$…$`, `$$…$$` or `math` blocks; pandoc writes an equation inside a table
    it writes as HTML as MathML. godocxgo checks its LaTeX with a strict reader of the family (`gomathgo`).
[^agree]: The share of blocks that are the same in both outputs, so it is one number for both, not a contest. It
    measures agreement, not correctness: where the two differ, [docs/differences.md](docs/differences.md) (in Polish)
    gives the cause and which side keeps the document's content (pandoc, for example, leaves headings deeper than
    level 6 as text with `#` characters). godocxgo is measured with the two options that write numbering the way
    pandoc does (`DropHeadingNumbers`, `SimplifyListLabels`); by default it keeps heading numbers and list labels as
    text.
[^hostile]: Archives and documents built by a test of the repository: zip bombs, names that climb out of the
    package, relationships that loop, XML nested a million levels deep, and documents whose output would grow far
    beyond their size. Not run with pandoc.
[^pop]: Stars on 2026-12-01.

## Why godocxgo

- **Nothing is lost silently.** Every element of the WordprocessingML schema that can occur in content is either
  carried over or reported with a stable code, the part of the package and the path or line. A document moved from
  Word to Markdown is a new edition; the report tells its author what to check.
- **A model, not only Markdown.** Programs that look for markers in forms or for repeated rows in tables get the text
  of a paragraph independent of how Word split it into runs, tables with their merges, content controls with their
  tags and values, tracked changes in both versions, footnotes, comments, sections with headers and footers.
- **Canonical Markdown.** ATX headings, `-` and `1.` lists, GFM tables, inline links with an allowed list of
  schemes, no raw HTML; the same document gives the same bytes on every run and system. Every output of the corpus
  is read back by an independent CommonMark reader (`gomdgo`) without warnings.
- **Safe by default.** Limits on archive size, entries, compression ratio, nesting depth and the number of XML
  elements; external relationships (linked images, remote templates) are reported and never fetched; macros and
  embedded objects are reported, never run. The library does not import `os`, `net` or `archive/zip`.
- **Small and readable.** Two packages and two dependencies of the same family, requirements with a test each, and an
  evidence package that ties every requirement to the test and to the result of the last run.

Where it is weaker: it reads three damaged or unusual documents that pandoc reads (above); it writes only Markdown
(CommonMark with GFM tables, footnotes and equations), while pandoc writes dozens of formats; it does not write DOCX
yet (planned after the first release, [ADR 0004](docs/adr/0004-read-first-write-later.md), in Polish); merged cells
and paragraphs inside table cells become simplified Markdown tables, which pandoc keeps as HTML; it has not been
compared with converters other than pandoc, nor for speed.

## Contents

| Package | What it does |
|---|---|
| [`docx`](docx/) | `Read`: the DOCX file into a `Document` and a list of losses |
| [`mdwriter`](mdwriter/) | `Write`: the `Document` as canonical Markdown and the losses of the conversion |
| `internal/opc` | the package layer: archive, content types, relationships, limits |

## Usage

```go
import (
	"github.com/polestorm/godocxgo/docx"
	"github.com/polestorm/godocxgo/mdwriter"
)

f, err := os.Open("procedure.docx")
if err != nil {
	return err
}
defer f.Close()
info, err := f.Stat()
if err != nil {
	return err
}
doc, losses, err := docx.Read(f, info.Size(), docx.Options{}) // limits against hostile files are on by default
if err != nil {
	return err // *docx.Error or *zipreader.Error with a stable Code
}
md, more := mdwriter.Write(doc, mdwriter.Options{})
for _, l := range append(losses, more...) {
	fmt.Println(l.Code, l.Part, l.Line, l.Detail) // e.g. comment-dropped /word/document.xml 12 ...
}
```

The model can be walked without Markdown:

```go
for _, b := range doc.Body {
	switch b := b.(type) {
	case *docx.Paragraph:
		fmt.Println(b.HeadingLevel, b.Text()) // text independent of runs, tracked changes accepted
	case *docx.Table:
		for _, row := range b.Rows {
			for _, cell := range row.Cells {
				_ = cell.ColSpan // merges, nested blocks, content controls
			}
		}
	}
}
```

Images are in `doc.Resources`; each is read on request with `Open`. By default the Markdown points at the name of
the part (`media/image1.png`); `mdwriter.Options.ImageURL` chooses another address. Error codes:
[docs/errors.md](docs/errors.md); loss codes: [docs/losses.md](docs/losses.md). Requires Go 1.26 or newer.

## Status

v0.1.0, released on 2026-12-15 ([docs/CHANGELOG.md](docs/CHANGELOG.md)); the API may change before 1.0. The
acceptance criteria of the first release
([ADR 0001](docs/adr/0001-scope-and-acceptance.md), in Polish) and where they stand:

- Element inventory: each of the 322 elements of the schema that can occur in content is read or reported.
- Corpus: 23 synthetic documents give their recorded model, Markdown and loss reports byte for byte.
- Agreement with pandoc on the public sets: text 99.07% (threshold 99%), structure 99.27% (threshold 95%).
- Requirements: 108 accepted requirements, each with a passing test.
- Hostile input: 34 hostile files, each refused or read in under a second and 64 MB.
- A document of 200 pages with 50 images: read and written in 76 ms with 15 MB of memory (threshold 1 s, 100 MB).
- The same bytes in ten runs; the Markdown is read back by `gomdgo` without warnings.
- Fuzzing: 49.5 core hours on the release candidate without failures (2026-12-12: three fuzzers on two stations,
  16.5 core hours each; the longest wall-clock run 2 h 45 min), and the same again on linux/arm64 and linux/amd64
  (2026-12-14, about 50 core hours on each, the same library code). An earlier campaign found a control character in
  list labels, fixed before the later ones; campaigns and their results: [docs/test-log.md](docs/test-log.md).
- All acceptance criteria are met for the first release. There is no consumer yet, so the owner's own 238 documents
  stand in for a consumer's trial set: read and written on 2026-12-15 without a change to the library (numbers only,
  in [docs/testing.md](docs/testing.md), in Polish). A trial by a first consumer is a condition of 1.0
  ([ADR 0008](docs/adr/0008-consumer-trial-before-1.0.md), in Polish).

## The test corpus

- **Own corpus** (23 documents, in [`testdata/corpus`](testdata/corpus/)): procedures, work instructions and forms
  with invented content, built by a script in [`tools/corpus`](tools/corpus/) through Word 365 for Windows, and saved
  again by Word for macOS and by LibreOffice. Each document has its recorded model, Markdown and loss reports next to
  it. No real customer document is in the repository.
- **Public sets** (3013 documents from ten sources: test files of Open XML SDK, Open XML PowerTools, Apache POI,
  Apache Tika, LibreOffice and python-docx, the ECMA-376 standard itself, public documents of the Polish Sejm and
  government and of FedRAMP): not copied into the repository. [`tools/fetch`](tools/fetch/) downloads them from
  pinned commits or addresses and checks each SHA-256 against [`testdata/sources.json`](testdata/sources.json),
  which names the licence of each set.
- **Hostile files**: not stored; tests build them in memory, the same bytes on every system.

Details and sources: [`testdata/README.md`](testdata/README.md) (in Polish).

## How the comparison was measured

One tool of the repository, a separate module so that the library has no further dependencies:

```sh
go -C tools/fetch run . -root ../..                     # the public sets, checked against the manifest
go -C tools/compare run . -root ../.. -set fetched -jobs 6 -out ../../docs/results/compare-pandoc-fetched.tsv
go -C tools/compare run . -root ../.. -set fetched -diff all     # every difference, document by document
```

In short: pandoc 3.14 from Homebrew runs as `pandoc -f docx -t gfm --wrap=none` with a template that keeps the
paragraphs it would move to metadata; godocxgo writes each document with the two numbering options and with its
defaults. All outputs are parsed by the same CommonMark reader and split into blocks; text is compared after
normalising white space, structure by block kind, heading level, list depth and table shape. Both programs are
deterministic, so one run gives the result. Versions, settings, definitions and what the numbers do not show are in
[docs/methodology.md](docs/methodology.md); the dated measurements in `docs/testing.md` (in Polish).

## Documentation

- [docs/errors.md](docs/errors.md): every error code of `docx.Read`.
- [docs/losses.md](docs/losses.md): every loss code, its weight and when it is reported.
- [docs/methodology.md](docs/methodology.md): how the comparison was made.
- [docs/provenance.md](docs/provenance.md): the specifications the code is written from and the clean-room rules.
- [docs/CHANGELOG.md](docs/CHANGELOG.md): releases; tags are signed.
- [docs/test-log.md](docs/test-log.md): releases, fuzzing campaigns and corpus runs.
- In Polish: [docs/differences.md](docs/differences.md) (every difference from pandoc and Word, and why),
  [docs/testing.md](docs/testing.md) (tests and dated measurements), [docs/fuzzing.md](docs/fuzzing.md),
  [docs/evidence.md](docs/evidence.md) (the evidence package: requirements, tests, results),
  [requirements/](requirements/) (numbered requirements), [docs/adr/](docs/adr/) (decisions),
  [docs/roadmap.md](docs/roadmap.md).

## License

Apache 2.0.
