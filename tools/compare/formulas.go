package main

import "strings"

// formulaMark stoi w tekście bloku za każdy wzór. Zapisu LaTeX nie porównujemy znak po znaku w tekście bloku: ten
// sam wzór da się zapisać na wiele sposobów (odstępy, klamry, polecenia równoważne), więc tekst bloku jest ten sam,
// gdy oba programy mają wzór w tym samym miejscu. Ile wzorów ma identyczny zapis, liczy się osobno.
const formulaMark = "⟦wzór⟧"

// Wzory w obu zapisach czyta gomdgo (Config.Math, ADR 0019 gomdgo): $…$, $$…$$ i blok kodu math, a znak wzoru
// wstawia blocks. Wyjątkiem jest zapis $`…`$ z GitHuba, którym pandoc w formacie gfm pisze wzór w wierszu, a którego
// gomdgo nie zna: githubMath zamienia go wcześniej na $$…$$. Wzór wystawiony czy w wierszu, dla porównania jest
// obojętne, a $$…$$ nie ma reguł o odstępach i cyfrze za zamknięciem, które mogłyby nie przepuścić wzoru.

// githubMath zamienia $`…`$ na $$…$$ poza kodem w wierszu i poza blokami kodu ogrodzonymi; \$ to znak dolara.
func githubMath(src []byte) []byte {
	if !strings.Contains(string(src), "$`") {
		return src
	}
	var out strings.Builder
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
				n := 0
				for i+1+n < len(s) && s[i+1+n] == '`' {
					n++
				}
				run := strings.Repeat("`", n)
				end := strings.Index(s[i+1+n:], run+"$")
				if end < 0 || strings.Contains(s[i+1+n:i+1+n+end], "`") || strings.TrimSpace(s[i+1+n:i+1+n+end]) == "" {
					out.WriteByte(c)
					i++
					break
				}
				body := s[i+1+n : i+1+n+end]
				if strings.HasSuffix(body, `\`) {
					body += " " // pandoc kończy wzór ukośnikiem (odstęp "\ " bez spacji); bez odstępu \$ to znak dolara
				}
				if strings.HasSuffix(out.String(), "$") {
					out.WriteByte(' ') // wzory tuż obok siebie: seria $$$$ nie byłaby dwoma wzorami
				}
				out.WriteString("$$" + body + "$$")
				i += 1 + n + end + n + 1
			case c == '`':
				// Kod w wierszu zostaje bez zmiany, razem z dolarami w środku.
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
			default:
				out.WriteByte(c)
				i++
			}
		}
	}
	fence := ""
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
				fence = ""
			}
			out.WriteString(line)
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			info := strings.TrimLeft(trimmed, trimmed[:1])
			mark := trimmed[:len(trimmed)-len(info)]
			// Z odwróconym apostrofem dalej w wierszu to kod w wierszu, nie blok.
			if (trimmed[0] == '~' || !strings.Contains(info, "`")) && closes(i+1, mark, indentOf(line)) {
				flush()
				fence = mark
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
	flush()
	return []byte(out.String())
}

// texKey to zapis wzoru do porównania: bez białych znaków.
func texKey(tex string) string {
	return strings.Join(strings.Fields(tex), "")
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
