# Loss codes

Whatever the library cannot carry into the document model or into Markdown without a change of meaning goes into the
loss report as an entry with a **stable code** from this list, a place (the part of the package and the path of the
block) and a detail (the name of an element or a value). A code never changes its meaning once accepted; the English
message is only a description, and a caller translates by the code. Requirements: [`../requirements/losses.md`](../requirements/losses.md)
(in Polish).

New codes can be added before 1.0; an existing code keeps its meaning. The inventory of elements
(`../requirements/inventory.tsv`) may refer only to codes from this list (`TestElementInventory`), and tests check
that every code the reader and the writer report is here.

Weight: **loss** (content or meaning did not get through), **simplification** (the content got through, its look or
structure did not), **note** (nothing was lost, but the author should know).

## Package

| Code | Weight | When |
|---|---|---|
| `zip-relaxed` | note | the archive was read thanks to a relaxing option of `gozipgo` (ADR 0003, point 6); detail: the option and the entry |
| `part-without-content-type` | note | an archive entry without a content type in `[Content_Types].xml` (a leftover of an editor, an image without a `Default` entry) |
| `macros-dropped` | loss | the package has a VBA project (`vbaProject.bin`); macros are not carried over |
| `embedded-object-dropped` | loss | an OLE object or an embedded package (a spreadsheet, another document); at most its replacement image gets through |
| `external-relationship` | note | a relationship with an external target (image, template, data); it is never fetched |
| `part-not-read` | note | a part of a content type the library does not know (a digital signature, an extension of a program); known parts that are not read (theme, settings, fonts, custom XML data and the others listed in PKG-012) give no entry; detail: the content type |

## Content in general

| Code | Weight | When |
|---|---|---|
| `unknown-element` | loss | an element outside the inventory (a vendor extension, a newer version of the format); detail: the name with its namespace |
| `unsupported-element` | loss | an element of the inventory whose content is not carried over; detail: the name; also a value out of range that the reader skips: a span of more than 1024 grid columns (TBL-007), a complex field nested deeper than 64 fields, whose markers are skipped while its content stays (SAFE-005) |
| `reference-missing` | loss | the text refers to a footnote or a comment the file does not have; detail: the kind and the identifier |
| `relationship-missing` | loss | an element points to a relationship the part does not have (a link, an image); detail: the relationship identifier |
| `alternate-content-fallback` | note | the fallback branch of `mc:AlternateContent` was taken (outside drawings; a branch with a Word 2010 shape, group or canvas is read directly) |

## Paragraphs and text

| Code | Weight | When |
|---|---|---|
| `formatting-dropped` | simplification | character formatting without a Markdown counterpart, once per paragraph; detail: a list of `underline`, `highlight`, `superscript`, `subscript`, `small-caps`, `color` and `shading` (text or background colour only when part of the paragraph has it, MD-007), and `bold`, `italic`, `strikethrough` when the delimiter rules do not allow the emphasis inside a word (MD-006). Fonts, sizes, alignment and indents are looks, dropped without an entry (PAR-020, PAR-021) |
| `heading-number-dropped` | simplification | the automatic number of a heading dropped on request (`Options.DropHeadingNumbers`; by default the number is written as text); detail: the number |
| `heading-level-limited` | simplification | a heading of level 7 to 9 written at level 6, the deepest in Markdown; detail: the level |
| `field-result-used` | note | a field (table of contents, cross-reference, page number, date) written as the result stored in the file, not recalculated; once per field, at its start, not for fields inside the result of another field; detail: the kind of field (`TOC`, `REF`, `PAGE`) |
| `field-without-result` | loss | a value the program calculates, without a stored result: an element for the current date or page number (`w:dayLong`, `w:pgNum` and similar); detail: the element name |
| `tab-replaced` | simplification | a tab replaced with a space; once per paragraph |
| `break-dropped` | simplification | a page or column break written as a line break (dropped at the end of a paragraph), a line break in a heading written as a space; once per paragraph and kind; detail: `page`, `column`, `line in heading` |
| `hidden-text-dropped` | loss | text marked hidden was not written to Markdown (it is in the model); once per paragraph |
| `symbol-font` | loss | a character of a symbol font without a known Unicode counterpart (a character of a symbol font from PAR-023 without a counterpart, or a code in a private use area of another font): `w:sym` written as U+FFFD, detail: the font and the character code; a private use character in text written unchanged, detail: the code point, once per paragraph and character |
| `link-scheme-blocked` | loss | a link with a scheme outside the allowed list; only the text stays; detail: the address |
| `link-too-long` | loss | a link with an address longer than 8192 bytes; only the text stays; detail: the length of the address (MD-022) |
| `link-anchor-dropped` | simplification | a link to a bookmark in the document written as plain text, because Markdown has no anchors; links in a field result (table of contents, cross-reference) give no entry; detail: the bookmark name |
| `property-change-dropped` | note | a tracked change of formatting or layout: the properties before the change are not carried over, the current ones apply; detail: the element name (`w:rPrChange`, `w:pPrChange`, `w:tblPrChange` and similar) |
| `tracked-change-resolved` | note | a paragraph with tracked changes written as it reads after all changes are accepted (insertions stay, deletions go, a paragraph with a deleted paragraph mark joins the next one); once per paragraph, and once per table with a row under a change |
| `comment-dropped` | loss | a reviewer's comment was not written to Markdown (it is in the model); once per comment, where it is anchored |

## Lists

| Code | Weight | When |
|---|---|---|
| `numbering-undefined` | loss | a paragraph points to a numbering or level the file does not define; the paragraph stays without a number; detail: the numbering identifier and the level |
| `number-format-approximated` | simplification | a number format the reader does not produce (words, ordinals, scripts other than Latin); the label is written with Arabic digits; once per level of a definition; detail: the format name; also a level text longer than 255 bytes, cut to that length (LST-011) |
| `list-format-simplified` | simplification | a list label Markdown cannot show (letters, Roman numerals, a multi-level number "2.1", text around the number), written on request (`Options.SimplifyListLabels`) as an item of a numbered list with the number only; by default the label stays text and there is no entry; once per numbering and level; detail: the label of the first such item (MD-012) |
| `list-nesting-inferred` | note | a list written as nested under the previous item because it is indented deeper, although the file gives both the same level (styles "List Number 2", "List Bullet 3"); once per nested list; detail: both label indents in twentieths of a point (MD-013) |
| `list-continuation-inferred` | note | a paragraph without a number written as a continuation of a list item, because it is indented like the item text and the list goes on after it; the file does not say where the paragraph belongs; detail: the paragraph indent and the item text indent in twentieths of a point (MD-020) |
| `math-simplified` | loss | a part of an equation has no LaTeX counterpart and is written in the nearest form (a partial box or a box with a strike written as a full box); detail: the part and its properties |

## Tables

| Code | Weight | When |
|---|---|---|
| `table-merged-cells` | simplification | a table with merged cells written in a GFM grid: the content is in the first cell of the merge, the other cells it covers are empty; once per table (MD-014) |
| `table-block-content` | simplification | a cell with content a GFM cell cannot hold, written on one line with spaces; once per table; detail: a list of `heading`, `line break`, `list` (labels as text, bullet as "•"), `paragraphs` |
| `table-nested` | simplification | a table inside a table cell written as the text of its cells in that cell; once per outer table |
| `table-omitted` | loss | a table that would need the simplifications above, omitted on request (`Options.OmitComplexTables`; it is in the model); detail: reasons from `block content`, `merged cells`, `nested table`; a table wider than 256 columns is always omitted, detail: `more than 256 columns` (MD-022) |

## Objects

| Code | Weight | When |
|---|---|---|
| `image-position-dropped` | simplification | an anchored image (with text wrapping) written where its anchor is in the text (MD-015) |
| `image-omitted` | loss | an image omitted: only linked to a file (`linked`; the address is neither fetched nor written as an image), without data (`no data`) or without an address from `Options.ImageURL` (`no address`); its alternative text stands in its place |
| `image-format-unsupported` | loss | an image in a format browsers do not show (EMF, WMF, TIFF); it is written with an address and the resource is handed over unchanged; detail: the content type |
| `image-missing` | loss | an image points to no data, or to a part the package does not have; the image stays in the model without a resource; detail: the part name (empty when the image points to none) |
| `drawing-dropped` | loss | a drawing that is neither an image nor a text box: a shape without text, a SmartArt diagram, a chart, ink, WordArt; detail: the kind (`shape`, `chart`, `diagram`, `ink`) or the element name (`v:rect`) |
| `text-box-flattened` | simplification | the content of a text box written as ordinary blocks after the paragraph the box is anchored in (MD-017) |
| `math-dropped` | loss | an equation (Office Math) has an element the reader does not know: the structure of the equation is not carried over, the model keeps its characters only (`Math.Text`); detail: the name of the equation element and of the unknown element |
| `content-control-flattened` | simplification | a content control or an older form field written as what it shows (the control is in the model); once per control; detail: the kind (`text`, `checkbox`, `form checkbox`) |
| `ruby-text-dropped` | loss | a pronunciation guide over the text (`w:ruby`) dropped, the base text written; once per paragraph |
| `header-footer-omitted` | note | the document has page headers or footers with content; they are not written to Markdown (they are in the model); once per document, without a place |
