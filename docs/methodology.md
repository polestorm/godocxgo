# How the comparison was measured

This file describes how every number in the comparison table of the README was produced and how to repeat it. The
numbers are dated and name the commit; when the code, the data or a candidate changes, the measurement is repeated
with the same tool, never edited by hand.

## Candidates

| Candidate | Version | Installed with | Run as |
|---|---|---|---|
| godocxgo | the commit named with each measurement | the repository itself | `docx.Read` with `docx.Options{MaxElements: -1}`, then `mdwriter.Write` (below) |
| pandoc | 3.14 | Homebrew (`brew install pandoc`) | `pandoc -f docx -t gfm --wrap=none --template tools/compare/metadata.gfm <file>` |

pandoc is only run, as a program; its code is not read ([provenance.md](provenance.md)). The template
`tools/compare/metadata.gfm` puts in front of the body what pandoc moves from the body to metadata (paragraphs in the
styles Title, Subtitle, Author, Date and Abstract); without it those paragraphs would be missing from its output. A
document pandoc does not finish within two minutes counts as not read by pandoc; none came near the limit.

godocxgo writes each document twice:

- with `mdwriter.Options{DropHeadingNumbers: true, SimplifyListLabels: true}`: heading numbers and list labels the
  way pandoc writes them (pandoc drops the numbers of numbered headings and writes every numbered item as `1.`);
  the text and structure shares use this output;
- with the default options, which keep heading numbers and list labels as text (the library prefers keeping
  content to brevity); the raw HTML row uses this output, the one a caller gets without options.

The element limit is lifted (`MaxElements: -1`) so that the result does not depend on the default limit; with the
default limit of one million elements one of the 3013 public documents (2.05 million elements) would be refused.

## Machine

Apple MacBook with an M4 chip, macOS 27, Go 1.26.6. The comparison counts blocks and characters, not time, so the
machine does not change the numbers; a run over the public sets takes about 40 seconds with six documents at once.

## Data

- **Own corpus** (`testdata/corpus`, 23 documents in the repository): synthetic procedures, work instructions and
  forms with invented content, made in Word 365 for Windows and saved again by Word for macOS and by LibreOffice;
  details in [`testdata/README.md`](../testdata/README.md) (in Polish). It is small and made of hard cases on
  purpose.
- **Public sets** (3013 Word documents from ten sources): test files of Open XML SDK, Open XML PowerTools, Apache POI,
  Apache Tika, LibreOffice and python-docx, the examples of ECMA-376 part 1, and public documents of the Polish Sejm,
  of Polish government offices and of FedRAMP. They are not copied into the repository: `tools/fetch` downloads each
  file from a pinned commit or address and checks its SHA-256 against the manifest
  [`testdata/sources.json`](../testdata/sources.json), which also names the licence of each set.

```sh
go -C tools/fetch run . -root ../..     # public sets into testdata/fetched/
```

## Commands

```sh
go -C tools/compare run . -root ../.. -out ../../docs/results/compare-pandoc.tsv
go -C tools/compare run . -root ../.. -set fetched -jobs 6 -out ../../docs/results/compare-pandoc-fetched.tsv
go -C tools/compare run . -root ../.. -set fetched -diff all     # every difference, document by document
```

The tool is a separate module, so that the library itself depends on nothing but `goxmlgo` and `gozipgo`. The raw
results are [`results/compare-pandoc.tsv`](results/compare-pandoc.tsv) and
[`results/compare-pandoc-fetched.tsv`](results/compare-pandoc-fetched.tsv): one row per document and summary lines
starting with `#` at the end (their wording is Polish; the meaning of each is given below).

## What is counted

All outputs are parsed by the CommonMark reader of the family, `gomdgo` v0.2.0, with footnotes and equations on, and split into
blocks: a heading with its level, a paragraph with its list depth and list kind, a code block, a table with its
shape. Text is normalised: runs of white space and the no-break space become one space; inline markup, inline raw
HTML, the alternative text of images and footnote markers are not part of the text; an internal link left as
characters (`[text](#anchor)`) leaves its text. Tables that pandoc writes as HTML get their shape from `<tr>` and
`<td>`/`<th>`; an empty first row (pandoc's header of a table without a header) is not a row. Every equation in both
outputs (`$…$`, `$$…$$` and `math` code blocks, as `gomdgo` reads them; pandoc's ``$`…`$`` is first rewritten as
`$$…$$`, since `gomdgo` does not read that GitHub form) counts as one mark in the text of its block, so a block
with an equation in the same place counts as the same text; LaTeX is not compared character by character, because
one equation has many correct spellings.

- **Documents read** (summary line `razem:`): documents for which the program gives Markdown without an error.
  godocxgo refuses a document with a stable error code ([errors.md](errors.md)); for every document godocxgo refuses,
  pandoc is run as well and the row says whether it gave output (`pandoc daje wynik`) or not (`pandoc też nie`).
- **Same paragraph text** (`ten sam tekst`): text blocks matched by the longest common subsequence in document order,
  text identical after normalisation, divided by the larger of the two block counts of the document; for a set, the
  sums over its documents. A document whose matching table would exceed 64 million cells is split at blocks whose
  text occurs once on each side, which can lower the share, never raise it.
- **Same structure** (`ta sama struktura`): among the text blocks matched by text, those with the same kind, heading
  level, list depth and list kind, plus tables of the same shape (longest common subsequence of shapes), divided by
  the matched blocks plus the larger table count.
- **Raw HTML** (summary line `surowy HTML`): HTML blocks and inline HTML elements that `gomdgo` finds in the output,
  HTML comments not counted; tables written as HTML are counted separately. A document counts once if it has any.
- **Equations written as LaTeX** (`wzory`): equations found in each output; pandoc writes an equation inside a table
  it writes as HTML as MathML, which is not counted as LaTeX.

The acceptance thresholds of the project (ADR 0001, criterion K3) are 99% for text and 95% for structure, on the
public sets. Every kind of difference is described in [differences.md](differences.md) (in Polish), with which side
is right.

## Statistics and noise

Both programs are deterministic for a given version, so one run gives the result; a second run gives the same file.
The shares depend on the version of pandoc and of `gomdgo`; after a change of either, the measurement is repeated.
The split of text differences by cause in the last summary line is approximate: it looks at the two texts only.

What the numbers do not show: the shares measure agreement with pandoc, not correctness; where the two differ,
[differences.md](differences.md) says which one keeps the document's content (for example pandoc leaves heading
levels deeper than 6 as text with `#` characters, and drops the capitals a style gives to text). Speed and memory
were not compared: pandoc is a program that starts a process per document, godocxgo a library.

## Own measurements quoted in the README

Not comparisons, but quoted in the status of the README; each is a test of the repository, with the numbers recorded
in `docs/testing.md` (in Polish):

- hostile documents: `go test ./docx -run TestHostileArchives -v` and `go test ./mdwriter -run TestHostileDocuments -v`
  (each document under one second and 64 MB, measured with `internal/docxtest.Measure`);
- a document of 200 pages with 50 images: `go test ./mdwriter -run TestLargeDocument -v`;
- the same bytes in ten runs: `go test ./mdwriter -run TestDeterministic`.
