# Changelog

Versions follow semantic versioning. In 0.x the API may grow; an incompatible change needs a decision record in
`docs/adr/`. Release tags are signed from the first release on.

## Unreleased

Everything below is on the main branch and goes into the first release, v0.1.0. The fuzzing campaign of the acceptance criteria
passed on 2026-12-08 (24.5 hours on `f33228d`, [test-log.md](test-log.md)); the library changed after it, so the
release waits for a new campaign and for a trial by a first consumer. It requires released versions only: `goxmlgo` v0.4.0 and `gozipgo` v0.2.0.

Reading (`docx.Read`):

- the package: archive through `gozipgo` with limits on by default, content types, relationships, the main part in
  Transitional and Strict form, document properties; macros, embedded objects and external relationships are
  reported, never run or fetched;
- paragraphs and runs: styles with inheritance, direct formatting, paragraph text independent of how the file
  splits it into runs, headings, fields with their stored results, links, bookmarks, breaks, tabs and symbol
  characters (mapped to Unicode from public tables);
- numbering: list items and numbered headings with the labels Word shows, compared with Word on probe documents;
- tables: grid, horizontal and vertical merges, nested tables, header rows;
- tracked changes (both versions in the model; paragraph text is the accepted one), content controls, footnotes,
  endnotes, comments, sections with page headers and footers, images (data read on request), text boxes, older form
  fields, and equations as an Office Math tree with LaTeX (`Math.LaTeX`);
- every element of the WordprocessingML schema that can occur in content is read or reported with a stable code and
  its place: [losses.md](losses.md); an element outside the inventory, even in the WordprocessingML namespace, is
  reported as `unknown-element`;
- limits against hostile input: archive size, entries, compression ratio, depth, and the number of XML elements
  (`Options.MaxElements`, one million by default; error `limit-elements`).

Writing (`mdwriter.Write`): canonical Markdown with ATX headings, emphasis, links with an allowed list of schemes,
nested lists, GFM tables, images with addresses chosen by the caller, footnotes, equations as LaTeX in `$…$`,
`$$…$$` and `math` blocks; no raw HTML; the same document always gives the same bytes; whatever Markdown cannot hold
is reported.
