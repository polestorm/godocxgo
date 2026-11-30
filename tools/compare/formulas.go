package main

import "strings"

// formulaMark stoi w tekście bloku za każdy wzór. Zapisu LaTeX nie porównujemy znak po znaku w tekście bloku: ten
// sam wzór da się zapisać na wiele sposobów (odstępy, klamry, polecenia równoważne), więc tekst bloku jest ten sam,
// gdy oba programy mają wzór w tym samym miejscu. Ile wzorów ma identyczny zapis, liczy się osobno.
const formulaMark = "⟦wzór⟧"

// formulas zastępuje wzory w Markdown znakiem formulaMark i zwraca ich zapisy bez białych znaków. Wzór to
// $…$ (za otwarciem i przed zamknięciem nie stoi biały znak, za zamknięciem nie stoi cyfra), $$…$$, $`…`$ i blok
// kodu math: reguły z dokumentacji pandoc (tex_math_dollars) i GitHuba, te same co w gomdgo (ADR 0019); pandoc
// w formacie gfm pisze wzór w wierszu jako $`…`$, a wystawiony jako blok math. Kod w wierszu
// i pozostałe bloki kodu zostają bez zmiany; \$ to znak dolara.
func formulas(src []byte) ([]byte, []string) {
	var out strings.Builder
	var found []string
	note := func(tex string) {
		found = append(found, strings.Join(strings.Fields(tex), ""))
		out.WriteString(formulaMark)
	}
	lines := strings.SplitAfter(string(src), "\n")
	var chunk strings.Builder
	flush := func() {
		s := chunk.String()
		chunk.Reset()
		for i := 0; i < len(s); {
			switch c := s[i]; {
			case c == '\\' && i+1 < len(s):
				out.WriteString(s[i : i+2])
				i += 2
			case c == '$' && i+1 < len(s) && s[i+1] == '`':
				// Zapis $`…`$ (GitHub; tak pisze wzór w wierszu pandoc w formacie gfm).
				n := 0
				for i+1+n < len(s) && s[i+1+n] == '`' {
					n++
				}
				run := strings.Repeat("`", n)
				end := strings.Index(s[i+1+n:], run+"$")
				if end < 0 || strings.Contains(s[i+1+n:i+1+n+end], "`") {
					out.WriteByte(c)
					i++
					break
				}
				note(s[i+1+n : i+1+n+end])
				i += 1 + n + end + n + 1
			case c == '`':
				n := 1
				for i+n < len(s) && s[i+n] == '`' {
					n++
				}
				end := -1
				for j := i + n; j < len(s); j++ {
					if s[j] != '`' {
						continue
					}
					m := 1
					for j+m < len(s) && s[j+m] == '`' {
						m++
					}
					if m == n {
						end = j + m
						break
					}
					j += m - 1
				}
				if end < 0 {
					end = i + n
				}
				out.WriteString(s[i:end])
				i = end
			case c == '$':
				n := 1
				for i+n < len(s) && s[i+n] == '$' {
					n++
				}
				end := -1
				if n <= 2 && i+n < len(s) && (n == 2 || !strings.ContainsRune(" \t\n", rune(s[i+n]))) {
					for j := i + n; j < len(s); j++ {
						if s[j] == '\\' {
							j++
							continue
						}
						if s[j] != '$' {
							continue
						}
						m := 1
						for j+m < len(s) && s[j+m] == '$' {
							m++
						}
						digit := j+1 < len(s) && s[j+1] >= '0' && s[j+1] <= '9'
						if n == 2 && m == 2 && strings.TrimSpace(s[i+2:j]) != "" ||
							n == 1 && m == 1 && !strings.ContainsRune(" \t\n", rune(s[j-1])) && !digit {
							end = j
							break
						}
						j += m - 1
					}
				}
				if end < 0 {
					out.WriteString(s[i : i+n])
					i += n
					break
				}
				note(s[i+n : end])
				i = end + n
			default:
				out.WriteByte(c)
				i++
			}
		}
	}
	// Blok kodu math zostaje blokiem kodu: znak wzoru zastępuje tylko jego treść, żeby podział dokumentu na bloki
	// był taki sam jak przed zamianą.
	fence, math := "", false
	var body strings.Builder
	closeMath := func() {
		if fence != "" && math {
			note(body.String())
			out.WriteString("\n")
		}
	}
	indentOf := func(line string) string { return line[:len(line)-len(strings.TrimLeft(line, " \t"))] }
	// closes: dalej jest wiersz zamykający blok z tym samym wcięciem. Bez niego wiersz zaczynający się od ```
	// nie jest początkiem bloku (wcięty wiersz w rozsypanej tabeli pandoc to zwykły tekst).
	closes := func(from int, mark, indent string) bool {
		for _, l := range lines[from:] {
			if t := strings.TrimSpace(l); strings.HasPrefix(t, mark) && strings.Trim(t, mark[:1]) == "" {
				return indentOf(l) == indent
			}
		}
		return false
	}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
				closeMath()
				out.WriteString(line)
				fence = ""
			} else if math {
				body.WriteString(line)
			} else {
				out.WriteString(line)
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			info := strings.TrimLeft(trimmed, trimmed[:1])
			mark := trimmed[:len(trimmed)-len(info)]
			// Z odwróconym apostrofem dalej w wierszu to kod w wierszu, nie blok.
			if (trimmed[0] == '~' || !strings.Contains(info, "`")) && closes(i+1, mark, indentOf(line)) {
				flush()
				fence = trimmed[:len(trimmed)-len(info)]
				math = strings.EqualFold(strings.TrimSpace(info), "math")
				body.Reset()
				out.WriteString(line)
				continue
			}
		}
		if trimmed == "" {
			flush()
			out.WriteString(line)
			continue
		}
		chunk.WriteString(line)
	}
	closeMath()
	flush()
	return []byte(out.String()), found
}

// sameFormulas liczy wzory o identycznym zapisie w obu listach (każdy zapis tyle razy, ile występuje w obu).
func sameFormulas(a, b []string) int {
	left := map[string]int{}
	for _, f := range a {
		left[f]++
	}
	n := 0
	for _, f := range b {
		if left[f] > 0 {
			left[f]--
			n++
		}
	}
	return n
}
