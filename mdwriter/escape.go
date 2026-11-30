package mdwriter

import "strings"

// escaper poprzedza ukośnikiem znaki, które Markdown czytałby jako składnię. Zawsze: \ ` * _ [ ] < ~ | $ (dolar otwierałby wzór) oraz &,
// gdy zaczyna odwołanie znakowe. Na początku wiersza akapitu także znaki otwierające blok: # > - + = oraz kropkę
// albo nawias po liczbie (lista numerowana). W nagłówku każdy #, bo końcowe # zamykają nagłówek.
type escaper struct {
	lineStart bool // w tym wierszu nie wypisano jeszcze nic
	heading   bool
	digits    int // liczba cyfr od początku wiersza; -1, gdy wiersz nie zaczyna się samą liczbą
}

// other odnotowuje, że w wierszu wypisano coś, co nie jest znakiem tekstu (ogranicznik, odnośnik).
func (e *escaper) other() {
	e.lineStart, e.digits = false, -1
}

// write wypisuje znak; next to następny znak tekstu w wierszu albo 0, gdy go nie ma.
func (e *escaper) write(b *strings.Builder, r, next rune) {
	if e.lineStart {
		e.digits = 0
	}
	escape := false
	switch r {
	case '\\', '`', '*', '_', '[', ']', '<', '~', '|', '$':
		escape = true
	case '&':
		escape = entityStart(next)
	case '#':
		escape = e.lineStart || e.heading
	case '>', '-', '+', '=':
		escape = e.lineStart
	case '.', ')':
		// Lista numerowana: do dziewięciu cyfr, znak, a po nim odstęp albo koniec wiersza (CommonMark 5.2).
		escape = e.digits > 0 && e.digits <= 9 && (next == ' ' || next == 0)
	}
	if r >= '0' && r <= '9' && e.digits >= 0 {
		e.digits++
	} else {
		e.digits = -1
	}
	e.lineStart = false
	if escape {
		b.WriteByte('\\')
	}
	b.WriteRune(r)
}

func entityStart(r rune) bool {
	return r == '#' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

// escapeText poprzedza ukośnikiem & tam, gdzie zaczyna odwołanie znakowe, oraz każdy ze znaków chars.
func escapeText(s, chars string) string {
	var b strings.Builder
	for i, r := range s {
		switch {
		case r < ' ' || r == 0x7f:
			if chars == `"\` { // tytuł: znak sterujący jako odstęp
				b.WriteByte(' ')
			} else {
				b.WriteString("%" + string("0123456789ABCDEF"[r>>4]) + string("0123456789ABCDEF"[r&15]))
			}
			continue
		case strings.ContainsRune(chars, r):
			b.WriteByte('\\')
		case r == '&' && i+1 < len(s) && entityStart(rune(s[i+1])):
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// destination zapisuje adres odnośnika: wprost, a gdy ma odstęp, w nawiasach ostrych (CommonMark 6.3).
func destination(url string) string {
	if strings.ContainsRune(url, ' ') || url == "" {
		return "<" + escapeText(url, `\<>`) + ">"
	}
	return escapeText(url, `\()<>`)
}

// title zapisuje podpowiedź odnośnika jako tytuł w cudzysłowie.
func title(s string) string {
	return escapeText(s, `"\`)
}
