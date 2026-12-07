package docx

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kroje symboliczne (Symbol, Wingdings, Wingdings 2 i 3, Webdings) mają własne kodowanie: kod znaku od 0x20 do
// 0xFF, w pliku zapisany wprost albo przesunięty do obszaru prywatnego (U+F020 do U+F0FF). Tabele zamiany
// w symboltable.go powstają z publicznych danych w testdata/symbols (TestSymbolTables, docs/provenance.md).

// symbolTable zwraca tabelę kroju symbolicznego o tej nazwie albo nil.
func symbolTable(font string) *[224]rune {
	if font == "" {
		return nil
	}
	if t := symbolTables[font]; t != nil {
		return t
	}
	return symbolTables[strings.ToLower(font)]
}

// symChar zwraca znak Unicode dla w:sym: z tabeli kroju symbolicznego, a dla innego kroju sam kod, gdy jest
// zwykłym znakiem Unicode (Word zapisuje tak np. pole wyboru ☐, U+2610 w kroju MS Gothic); zero, gdy kod jest znakiem
// sterującym, z obszaru prywatnego albo nie jest znakiem.
func symChar(font string, code rune) rune {
	if t := symbolTable(font); t != nil {
		return symbolRune(t, code)
	}
	if code < 0x20 || code >= 0x7f && code < 0xa0 || !utf8.ValidRune(code) || unicode.Is(unicode.Co, code) ||
		code == 0xFFFD || code == 0xFEFF || code&0xFFFE == 0xFFFE {
		return 0
	}
	return code
}

// symbolRune zwraca znak Unicode, który w kroju symbolicznym stoi pod kodem code; zero, gdy krój nie jest
// znanym krojem symbolicznym albo znak nie ma odpowiednika.
func symbolRune(table *[224]rune, code rune) rune {
	if code >= 0xF000 && code <= 0xF0FF {
		code -= 0xF000
	}
	if table == nil || code < 0x20 || code > 0xFF {
		return 0
	}
	return table[code-0x20]
}

// runFonts to kroje przebiegu z w:rFonts, osobno dla znaków ASCII i pozostałych (ECMA-376 część 1, 17.3.2.26).
// Krój z motywu zapisujemy jako "+", bo zasłania krój podany nazwą, a symbolicznym nie jest.
type runFonts struct {
	ascii, hAnsi string
}

// fill uzupełnia nieustawione kroje tymi z from.
func (f *runFonts) fill(from runFonts) {
	if f.ascii == "" {
		f.ascii = from.ascii
	}
	if f.hAnsi == "" {
		f.hAnsi = from.hAnsi
	}
}

// symbols zamienia w tekście przebiegu znaki, które krój symboliczny pokazuje jako symbole: kody z obszaru
// prywatnego i, gdy krój znaku jest symboliczny, także znaki od U+0021 do U+00FF. Znak bez odpowiednika zostaje.
func (f runFonts) symbols(s string) string {
	ascii, hAnsi := symbolTable(f.ascii), symbolTable(f.hAnsi)
	if ascii == nil && hAnsi == nil {
		return s
	}
	private := ascii
	if private == nil {
		private = hAnsi
	}
	return strings.Map(func(r rune) rune {
		var to rune
		switch {
		case r >= 0xF020 && r <= 0xF0FF:
			to = symbolRune(private, r)
		case r > 0x20 && r < 0x7F:
			to = symbolRune(ascii, r)
		case r > 0xA0 && r <= 0xFF:
			to = symbolRune(hAnsi, r)
		}
		if to == 0 {
			return r
		}
		return to
	}, s)
}
