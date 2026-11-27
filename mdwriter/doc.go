// Package mdwriter zapisuje model dokumentu z pakietu docx jako Markdown w postaci kanonicznej
// (CommonMark + tabele GFM, bez surowego HTML) i zgłasza każdy element, którego nie da się wyrazić.
//
//	md, assets, losses := mdwriter.Write(doc, mdwriter.Options{})
package mdwriter
