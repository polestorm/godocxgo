# Provenance

`godocxgo` is written from scratch, from specifications. This file says what the code may be written from and what
it may not.

## Sources the code is written from

- ECMA-376 Office Open XML File Formats, 5th edition: part 1 (WordprocessingML, DrawingML, the XSD schemas), part 2
  (Open Packaging Conventions), part 4 (Transitional); the text of the ECMA standard is available free of charge;
- the open specifications of Microsoft: `[MS-DOCX]` (Word extensions), `[MS-OI29500]` (how Office implements ISO/IEC
  29500), `[MS-OE376]`;
- CommonMark 0.31.2 and GFM 0.29-gfm for the output side;
- ZIP and XML are read by the family modules `gozipgo` and `goxmlgo` (ADR 0002, 0003), written under their own
  provenance rules from the specifications (APPNOTE.TXT, RFC 1951, the W3C recommendations); this module does not
  apply those specifications directly;
- the character tables of symbol fonts (PAR-023) come from data published by Unicode, copied into
  `docx/testdata/symbols` with the note of their source: `adobe-symbol.txt` is the table "Adobe Symbol Encoding to
  Unicode" (`https://www.unicode.org/Public/MAPPINGS/VENDORS/ADOBE/symbol.txt`, unchanged, with its copyright
  notice); `wingdings.txt` is section 7 of the UTC document L2/12-368 (WG2 N4384, "Status of encoding of Wingdings
  and Webdings Symbols", 2012), one entry per line; `symbol-supplement.txt` is our supplement: the pieces of tall
  brackets and the arrow extenders, which the Adobe table of 2011 maps to the private use area and Unicode 3.2 and
  4.0 have as characters (U+239B to U+23AE, U+23AF, U+23D0), named by their character names; we compared the result
  with Apple's "Mac OS Symbol" table from the same `MAPPINGS` directory, which we do not copy. Conversion tables of
  other programs are not used;
- the table of LaTeX commands for the characters of equations (`docx/mathsymbols.go`, OBJ-023) is taken from the
  closed list of commands of the family module `gomathgo` (its `requirements/commands.md`, without the Wikipedia
  shortcuts); the command names come from the documentation of LaTeX and amsmath, the characters from the Unicode
  tables. The structure of an equation is read from ECMA-376 part 1, section 22.1 (Office Math), and the LaTeX is
  composed by us: we have not read the code of programs that convert Office Math to LaTeX; pandoc is used only as a
  black box in the comparison.

ISO/IEC 29500 is equivalent to ECMA-376; we use the ECMA edition (free of charge). Texts of paid standards are not
loaded into the context of an AI assistant nor into the repository.

## What we do not do

We do not read, copy or port the code of DOCX converters or readers: pandoc, mammoth (JS, Python), docx4j, Apache
POI, python-docx, docx2python, LibreOffice, OnlyOffice, unioffice (gooxml), nguyenthenguyen/docx, fumiama/go-docx,
lukasjarosch/go-docx and their ports.

## What we may do

- run pandoc and LibreOffice (`soffice --convert-to`) as black boxes and compare their output (`tools/compare`);
- open the documents of the corpus in Word and LibreOffice to learn the intended meaning;
- read public user documentation (descriptions of pandoc options, Word help).
