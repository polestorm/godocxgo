# Error codes

`docx.Read` returns three kinds of errors about the file, each with a stable code:

- `*docx.Error` with one of the codes below, the name of the package part and, for errors in XML, the line and column;
- `*docx.Error` with a code of the XML reader (for example `wfc-element-type-match` or `limit-depth`; see the error
  list of [goxmlgo](https://github.com/polestorm/goxmlgo)) when a part is not well-formed XML or exceeds a limit of
  the XML reader;
- `*zipreader.Error` of [gozipgo](https://github.com/polestorm/gozipgo), unchanged, when the file is not a ZIP archive
  that can be read in one way only (`zip-…`, `name-…`, `limit-…` and the other codes of its error list).

Errors of the `io.ReaderAt` the caller supplied are returned as they are.

`limit-elements` is also the code of `docx.Options.MaxElements`: the parts the document is built from have, counted
together, more XML elements than the limit (1 000 000 by default). The memory a document takes grows with the number
of elements, not with the size of the file.

| Code | Meaning |
|---|---|
| `opc-compound-file` | the file is an OLE compound file: a document encrypted with a password, or a binary `.doc` file |
| `opc-no-content-types` | the archive has no `[Content_Types].xml` (it is a ZIP archive, but not an Office document) |
| `opc-content-types-invalid` | `[Content_Types].xml` has an element outside its schema, lacks a required attribute, or gives two content types for one extension or part |
| `opc-part-name-invalid` | an entry of the archive has a name that cannot be a part name: an empty segment, a `.` or `..` segment, a segment ending with a dot |
| `opc-part-name-duplicate` | two entries have names that differ only in the case of ASCII letters |
| `opc-relationships-invalid` | a relationships part has an element outside its schema, a relationship without `Id`, `Type` or `Target`, or an `Id` used twice |
| `opc-too-many-relationships` | one source has more relationships than the limit |
| `opc-doctype` | a part has a DOCTYPE declaration (content types, relationships, properties, styles, the document) |
| `opc-no-part` | a part that was asked for is not in the package |
| `docx-no-main-part` | the package has no office document relationship, or its target is not in the package |
| `docx-not-wordprocessing` | the main part is not a WordprocessingML document (for example a spreadsheet) |
| `docx-main-part-invalid` | the root element of the main part is not `w:document` |

What was read but not carried over is not an error: it is a `docx.Loss` (codes in [losses.md](losses.md)).
