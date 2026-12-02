package docx

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Zamiana drzewa wzoru na LaTeX. Wynik używa tylko poleceń z zamkniętej listy gomathgo (podzbiór LaTeX-a
// i amsmath); zgodność sprawdza tools/check. Zapis nie zawiera znaku | (w tabeli Markdown dzieliłby komórki)
// ani znaku < bezpośrednio przed literą (w czytniku bez wzorów wyglądałby na znacznik HTML).

// mathIntegrals to operatory, których granice stoją domyślnie z boku.
var mathIntegrals = map[string]bool{"∫": true, "∬": true, "∭": true, "⨌": true, "∮": true, "∯": true, "∰": true}

// mathSums to pozostałe operatory n-arne, które mają własne polecenie; ich granice stoją nad i pod znakiem.
var mathSums = map[string]bool{"∑": true, "∏": true, "∐": true, "⋃": true, "⋂": true, "⋁": true, "⋀": true, "⨁": true,
	"⨂": true, "⨀": true, "⨄": true, "⨆": true}

// mathFunctions to nazwy funkcji, które mają własne polecenie; true oznacza, że granica staje pod nazwą.
var mathFunctions = map[string]bool{"Pr": true, "arccos": false, "arcsin": false, "arctan": false, "arg": false,
	"cos": false, "cosh": false, "cot": false, "coth": false, "csc": false, "deg": false, "det": true, "dim": false,
	"exp": false, "gcd": true, "hom": false, "inf": true, "ker": false, "lg": false, "lim": true, "liminf": true,
	"limsup": true, "ln": false, "log": false, "max": true, "min": true, "sec": false, "sin": false, "sinh": false,
	"sup": true, "tan": false, "tanh": false}

// mathChars to znaki zapisywane inaczej, niż wynika z tabeli poleceń.
var mathChars = map[rune]string{
	'\\': `\backslash`, '{': `\{`, '}': `\}`, '$': `\$`, '%': `\%`, '#': `\#`, '_': `\_`, '~': `\sim`, '|': `\vert`,
	'<': "< ", 0x2212: "-", 0x00B7: `\cdot`, 0x2032: "'", 0x2033: "''", 0x2034: "'''", 0x2206: `\Delta`, 0x2236: ":",
	0x3008: `\langle`, 0x2329: `\langle`, 0x3009: `\rangle`, 0x232A: `\rangle`, 0x00B0: `{}^{\circ}`,
	0x00A0: "~", 0x2009: `\,`, 0x200A: `\,`, 0x202F: `\,`, 0x2005: `\:`, 0x2004: `\;`, 0x205F: `\:`, 0x2003: `\quad`,
	0x2002: `\enspace`,
}

// mathDelimiters to ograniczniki, które wolno postawić za \left, \middle i \right.
var mathDelimiters = map[string]string{"": ".", "(": "(", ")": ")", "[": "[", "]": "]", "/": "/", "{": `\{`, "}": `\}`,
	"|": `\vert`, "‖": `\Vert`, "∥": `\Vert`, "⟨": `\langle`, "\u3008": `\langle`, "\u2329": `\langle`, "<": `\langle`,
	"⟩": `\rangle`, "\u3009": `\rangle`, "\u232A": `\rangle`, ">": `\rangle`, "⌊": `\lfloor`, "⌋": `\rfloor`, "⌈": `\lceil`,
	"⌉": `\rceil`, `\`: `\backslash`, "↑": `\uparrow`, "↓": `\downarrow`, "↕": `\updownarrow`, "⇑": `\Uparrow`,
	"⇓": `\Downarrow`, "⇕": `\Updownarrow`}

// mathAccents: akcent i jego odmiana szeroka (dla podstawy dłuższej niż jeden znak).
var mathAccents = map[rune][2]string{
	0x0302: {`\hat`, `\widehat`}, '^': {`\hat`, `\widehat`}, 0x02C6: {`\hat`, `\widehat`},
	0x0303: {`\tilde`, `\widetilde`}, '~': {`\tilde`, `\widetilde`}, 0x02DC: {`\tilde`, `\widetilde`},
	0x0304: {`\bar`, `\overline`}, 0x00AF: {`\bar`, `\overline`}, 0x203E: {`\bar`, `\overline`}, 0x0305: {`\overline`, `\overline`},
	0x0307: {`\dot`, `\dot`}, 0x02D9: {`\dot`, `\dot`}, 0x0308: {`\ddot`, `\ddot`}, 0x00A8: {`\ddot`, `\ddot`},
	0x20DB: {`\dddot`, `\dddot`}, 0x030C: {`\check`, `\check`}, 0x02C7: {`\check`, `\check`},
	0x0306: {`\breve`, `\breve`}, 0x02D8: {`\breve`, `\breve`}, 0x0301: {`\acute`, `\acute`}, 0x00B4: {`\acute`, `\acute`},
	0x0300: {`\grave`, `\grave`}, '`': {`\grave`, `\grave`}, 0x030A: {`\mathring`, `\mathring`}, 0x02DA: {`\mathring`, `\mathring`},
	0x20D7: {`\vec`, `\overrightarrow`}, 0x2192: {`\vec`, `\overrightarrow`}, 0x20D6: {`\overleftarrow`, `\overleftarrow`},
	0x2190: {`\overleftarrow`, `\overleftarrow`}, 0x20E1: {`\overleftrightarrow`, `\overleftrightarrow`},
	0x2194: {`\overleftrightarrow`, `\overleftrightarrow`}, 0x23DE: {`\overbrace`, `\overbrace`},
}

// mathGroupChars: znak rozciągany nad wyrażeniem i pod nim.
var mathGroupChars = map[rune][2]string{0x23DE: {`\overbrace`, ""}, 0x23DF: {"", `\underbrace`},
	0x2190: {`\overleftarrow`, `\underleftarrow`}, 0x2192: {`\overrightarrow`, `\underrightarrow`},
	0x2194: {`\overleftrightarrow`, ""}, 0x00AF: {`\overline`, `\underline`}, 0x203E: {`\overline`, `\underline`},
	'_': {`\overline`, `\underline`}}

var mathMatrices = map[[2]string]string{{"(", ")"}: "pmatrix", {"[", "]"}: "bmatrix", {"{", "}"}: "Bmatrix",
	{"|", "|"}: "vmatrix", {"‖", "‖"}: "Vmatrix"}

// LaTeX returns the equation in LaTeX notation, without delimiters and on one line. It uses a fixed subset of
// LaTeX and amsmath commands. The second result lists what the notation does not carry (a frame drawn on some
// sides only, for example). An equation without structure (Nodes is nil) gives an empty string.
func (m *Math) LaTeX() (string, []string) {
	w := &texWriter{}
	w.seq(m.Nodes, false)
	return trimTeX(w.b.String()), w.notes
}

// trimTeX usuwa odstępy z brzegów zapisu, także zapisane jako polecenie odstępu.
func trimTeX(s string) string {
	for {
		t := strings.TrimSpace(s)
		t = strings.TrimPrefix(t, `\ `)
		if strings.HasSuffix(t, `\`) && !strings.HasSuffix(t, `\\`) { // po "\ " został sam ukośnik
			t = t[:len(t)-1]
		}
		if t == s {
			return s
		}
		s = t
	}
}

// texWriter składa zapis; word pamięta, że zapis kończy się poleceniem z liter, po którym litera wymaga odstępu.
type texWriter struct {
	b     strings.Builder
	word  bool
	fn    bool // w nazwie funkcji: wyraz z liter to nazwa funkcji
	notes []string
	// pairs: bieżący ciąg węzłów ma zrównoważone nawiasy grupujące 〖…〗 zapisu liniowego Worda, zapisywane jako {…}
	pairs bool
}

func asciiLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func (w *texWriter) put(s string) {
	if s == "" {
		return
	}
	if w.word && asciiLetter(s[0]) {
		w.b.WriteByte(' ')
	}
	w.b.WriteString(s)
	i := len(s)
	for i > 0 && asciiLetter(s[i-1]) {
		i--
	}
	w.word = i < len(s) && i > 0 && s[i-1] == '\\'
}

// render zwraca zapis złożony przez fn jako osobny napis.
func (w *texWriter) render(fn func(w *texWriter)) string {
	sub := &texWriter{}
	fn(sub)
	w.notes = append(w.notes, sub.notes...)
	return trimTeX(sub.b.String())
}

func (w *texWriter) seq(nodes []MathNode, align bool) {
	pairs := w.pairs
	w.pairs = groupingPaired(nodes)
	for i := range nodes {
		w.node(&nodes[i], align)
	}
	w.pairs = pairs
}

// Nawiasy grupujące zapisu liniowego Worda (U+3016, U+3017): Word nie rysuje ich we wzorze złożonym, tylko grupuje
// nimi wyrażenie, np. argument funkcji „cos〖½(α+β)〗”. Zostają w m:t, gdy wzór wpisano zapisem liniowym.
const (
	groupOpen  = '\u3016'
	groupClose = '\u3017'
)

// groupingPaired: w ciągu węzłów nawiasy grupujące tworzą pary (licząc tylko znaki wzoru, nie zwykły tekst), więc
// można je zapisać klamrami LaTeX-a bez naruszenia równowagi klamer.
func groupingPaired(nodes []MathNode) bool {
	depth, seen := 0, false
	for i := range nodes {
		if nodes[i].Kind != MathText || nodes[i].Normal {
			continue
		}
		for _, r := range nodes[i].Text {
			switch r {
			case groupOpen:
				depth++
				seen = true
			case groupClose:
				if depth--; depth < 0 {
					return false
				}
			}
		}
	}
	return seen && depth == 0
}

// group zapisuje argument w klamrach.
func (w *texWriter) group(nodes []MathNode) {
	fn := w.fn
	w.fn = false
	w.put("{")
	w.seq(nodes, false)
	w.put("}")
	w.fn = fn
}

// simple: węzły są jednym znakiem bez kroju, który jako podstawa indeksu nie wymaga klamer.
func simple(nodes []MathNode) bool {
	if len(nodes) != 1 || nodes[0].Kind != MathText || nodes[0].Normal || nodes[0].Script != "" || nodes[0].Style != "" {
		return false
	}
	r, size := utf8.DecodeRuneInString(nodes[0].Text)
	return size == len(nodes[0].Text) && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

// atom zapisuje podstawę: jeden znak wprost, wszystko inne w klamrach.
func (w *texWriter) atom(nodes []MathNode) {
	if simple(nodes) || w.fn && w.name(nodes) != "" {
		w.seq(nodes, false)
		return
	}
	w.group(nodes)
}

// name zwraca nazwę funkcji, gdy węzły są jednym wyrazem z liter łacińskich.
func (w *texWriter) name(nodes []MathNode) string {
	if len(nodes) != 1 || nodes[0].Kind != MathText || nodes[0].Script != "" {
		return ""
	}
	s := strings.TrimSpace(nodes[0].Text)
	for i := 0; i < len(s); i++ {
		if !asciiLetter(s[i]) {
			return ""
		}
	}
	return s
}

func (w *texWriter) node(n *MathNode, align bool) {
	arg := func(i int) []MathNode {
		if i < len(n.Args) {
			return n.Args[i]
		}
		return nil
	}
	switch n.Kind {
	case MathText:
		w.text(n, align)
	case MathFraction:
		switch n.Variant {
		case "noBar":
			w.put("{")
			w.group(arg(0))
			w.put(`\atop`)
			w.group(arg(1))
			w.put("}")
		case "skewed", "linear":
			w.group(arg(0))
			w.put("/")
			w.group(arg(1))
		default:
			w.put(`\frac`)
			w.group(arg(0))
			w.group(arg(1))
		}
	case MathScript, MathPreScript:
		if n.Kind == MathPreScript {
			w.put("{}")
		} else if len(arg(0)) == 0 {
			w.put("{}")
		} else {
			w.atom(arg(0))
		}
		if len(arg(1)) > 0 {
			w.put("_")
			w.group(arg(1))
		}
		if len(arg(2)) > 0 {
			w.put("^")
			w.group(arg(2))
		}
		if n.Kind == MathPreScript {
			w.atom(arg(0))
		}
	case MathRadical:
		w.put(`\sqrt`)
		if len(arg(1)) > 0 {
			deg := w.render(func(w *texWriter) { w.seq(arg(1), false) })
			if strings.ContainsAny(deg, "[]") {
				deg = "{" + deg + "}"
			}
			w.put("[" + deg + "]")
		}
		w.group(arg(0))
	case MathNary:
		r, _ := utf8.DecodeRuneInString(n.Char)
		if cmd := mathCommands[r]; mathIntegrals[n.Char] || mathSums[n.Char] {
			w.put(cmd)
		} else {
			w.put(`\mathop{`)
			w.chars(n.Char, false)
			w.put("}")
		}
		switch integral := mathIntegrals[n.Char]; {
		case n.Above && integral:
			w.put(`\limits`)
		case !n.Above && !integral:
			w.put(`\nolimits`)
		}
		if len(arg(0)) > 0 {
			w.put("_")
			w.group(arg(0))
		}
		if len(arg(1)) > 0 {
			w.put("^")
			w.group(arg(1))
		}
		w.seq(arg(2), false)
	case MathDelimiters:
		w.delimiters(n)
	case MathFunction:
		fn := w.fn
		w.fn = true
		w.seq(arg(0), false)
		w.fn = fn
		if len(arg(1)) == 1 {
			w.seq(arg(1), false)
		} else {
			w.group(arg(1))
		}
	case MathAccent:
		r, _ := utf8.DecodeRuneInString(n.Char)
		cmds, ok := mathAccents[r]
		switch {
		case !ok || utf8.RuneCountInString(n.Char) != 1:
			w.put(`\overset{`)
			w.chars(n.Char, false)
			w.put("}")
		case simple(arg(0)):
			w.put(cmds[0])
		default:
			w.put(cmds[1])
		}
		w.group(arg(0))
	case MathBar:
		if n.Above {
			w.put(`\overline`)
		} else {
			w.put(`\underline`)
		}
		w.group(arg(0))
	case MathGroupChar:
		w.groupChar(n)
		w.group(arg(0))
	case MathLimit:
		w.limit(n)
	case MathMatrix:
		w.rows("matrix", n.Rows, false)
	case MathArray:
		env := "gathered"
		for _, row := range n.Rows {
			for _, cell := range row {
				for _, c := range cell {
					if c.Kind == MathText && !c.Normal && strings.Contains(c.Text, "&") {
						env = "aligned"
					}
				}
			}
		}
		w.rows(env, n.Rows, env == "aligned")
	case MathBox:
		w.group(arg(0))
	case MathBorderBox:
		has := map[string]bool{}
		for _, o := range n.Options {
			has[o] = true
		}
		hidden := has["hideTop"] && has["hideBottom"] && has["hideLeft"] && has["hideRight"]
		strikes := has["strikeH"] || has["strikeV"] || has["strikeTLBR"]
		switch {
		case len(n.Options) == 0:
			w.put(`\boxed`)
		case hidden && has["strikeBLTR"] && !strikes:
			w.put(`\cancel`)
		case hidden && !strikes:
		default:
			w.notes = append(w.notes, "borderBox "+strings.Join(n.Options, " "))
			w.put(`\boxed`)
		}
		w.group(arg(0))
	case MathPhantom:
		has := map[string]bool{}
		for _, o := range n.Options {
			has[o] = true
		}
		switch {
		case !has["hidden"]:
		case has["zeroWidth"] && !has["zeroAscent"] && !has["zeroDescent"]:
			w.put(`\vphantom`)
		case !has["zeroWidth"] && has["zeroAscent"] && has["zeroDescent"]:
			w.put(`\hphantom`)
		default:
			w.put(`\phantom`)
		}
		w.group(arg(0))
	}
}

// rows zapisuje środowisko z wierszami i komórkami.
func (w *texWriter) rows(env string, rows [][][]MathNode, align bool) {
	fn := w.fn
	w.fn = false
	w.put(`\begin{` + env + "} ")
	for i, row := range rows {
		if i > 0 {
			w.put(` \\ `)
		}
		for j, cell := range row {
			if j > 0 {
				w.put(" & ")
			}
			w.put(w.render(func(w *texWriter) { w.seq(cell, align) }))
		}
	}
	w.put(` \end{` + env + "}")
	w.fn = fn
}

func (w *texWriter) delimiters(n *MathNode) {
	if len(n.Args) == 1 && len(n.Args[0]) == 1 && n.Args[0][0].Kind == MathMatrix {
		if env, ok := mathMatrices[[2]string{n.Begin, n.End}]; ok {
			w.rows(env, n.Args[0][0].Rows, false)
			return
		}
	}
	// Symbol Newtona: ułamek bez kreski w nawiasach okrągłych.
	if len(n.Args) == 1 && len(n.Args[0]) == 1 && n.Begin == "(" && n.End == ")" {
		if f := n.Args[0][0]; f.Kind == MathFraction && f.Variant == "noBar" && len(f.Args) == 2 {
			w.put(`\binom`)
			w.group(f.Args[0])
			w.group(f.Args[1])
			return
		}
	}
	begin, okBegin := mathDelimiters[n.Begin]
	end, okEnd := mathDelimiters[n.End]
	sep, okSep := mathDelimiters[n.Separator]
	stretch := okBegin && okEnd
	fn := w.fn
	w.fn = false
	if stretch {
		w.put(`\left` + begin)
	} else {
		w.put("{")
		w.chars(n.Begin, false)
	}
	for i, arg := range n.Args {
		if i > 0 {
			if stretch && okSep && n.Separator != "" {
				w.put(`\middle` + sep)
			} else {
				w.chars(n.Separator, false)
			}
		}
		w.seq(arg, false)
	}
	if stretch {
		w.put(`\right` + end)
	} else {
		w.chars(n.End, false)
		w.put("}")
	}
	w.fn = fn
}

func (w *texWriter) groupChar(n *MathNode) {
	r, _ := utf8.DecodeRuneInString(n.Char)
	cmds := mathGroupChars[r]
	cmd := cmds[1]
	if n.Above {
		cmd = cmds[0]
	}
	if cmd != "" && utf8.RuneCountInString(n.Char) == 1 {
		w.put(cmd)
		return
	}
	if n.Above {
		w.put(`\overset{`)
	} else {
		w.put(`\underset{`)
	}
	w.chars(n.Char, false)
	w.put("}")
}

// limit zapisuje wyrażenie z granicą pod spodem albo nad nim.
func (w *texWriter) limit(n *MathNode) {
	var base, lim []MathNode
	if len(n.Args) > 0 {
		base = n.Args[0]
	}
	if len(n.Args) > 1 {
		lim = n.Args[1]
	}
	script := "_"
	if n.Above {
		script = "^"
	}
	limit := func() {
		fn := w.fn
		w.fn = false
		w.put(script)
		w.group(lim)
		w.fn = fn
	}
	// Klamra z podpisem: \underbrace{a}_{b}.
	if len(base) == 1 && base[0].Kind == MathGroupChar && base[0].Above == n.Above {
		if r, _ := utf8.DecodeRuneInString(base[0].Char); r == 0x23DE || r == 0x23DF {
			w.seq(base, false)
			limit()
			return
		}
	}
	if name := w.name(base); name != "" && !n.Above && (w.fn || base[0].Style == "p" || base[0].Normal) {
		if under, known := mathFunctions[name]; known && under {
			w.put(`\` + name)
		} else {
			w.put(`\operatorname*{` + name + "}")
		}
		limit()
		return
	}
	if n.Above {
		w.put(`\overset`)
	} else {
		w.put(`\underset`)
	}
	fn := w.fn
	w.fn = false
	w.group(lim)
	w.fn = fn
	w.group(base)
}

// text zapisuje przebieg znaków: zwykły tekst w \text, znaki wzoru z krojem.
func (w *texWriter) text(n *MathNode, align bool) {
	if w.fn {
		if name := w.name([]MathNode{*n}); name != "" {
			if _, known := mathFunctions[name]; known {
				w.put(`\` + name)
			} else {
				w.put(`\operatorname{` + name + "}")
			}
			return
		}
	}
	if n.Normal {
		cmd := `\text{`
		switch n.Style {
		case "b":
			cmd = `\textbf{`
		case "i":
			cmd = `\textit{`
		}
		open := false
		for _, r := range n.Text {
			switch {
			case r == '\\' || r == '~' || r == '<' || r == '|':
				if open {
					w.put("}")
					open = false
				}
				w.put(mathChars[r])
				continue
			case unicode.IsControl(r):
				r = ' '
			}
			if !open {
				w.put(cmd)
				open = true
			}
			if strings.ContainsRune(`{}$%&#_`, r) {
				w.b.WriteByte('\\')
			}
			w.b.WriteRune(r)
			w.word = false
		}
		if open {
			w.put("}")
		}
		return
	}
	if w.pairs && strings.ContainsAny(n.Text, string([]rune{groupOpen, groupClose})) {
		// nawias grupujący poza klamrami kroju: każdy kawałek między nawiasami osobno, z tym samym krojem
		rest := *n
		for s := n.Text; s != ""; {
			i := strings.IndexAny(s, string([]rune{groupOpen, groupClose}))
			if i < 0 {
				i = len(s)
			}
			if i > 0 {
				rest.Text = s[:i]
				w.text(&rest, align)
			}
			if i == len(s) {
				break
			}
			r, size := utf8.DecodeRuneInString(s[i:])
			if r == groupOpen {
				w.put("{")
			} else {
				w.put("}")
			}
			s = s[i+size:]
		}
		return
	}
	cmd := map[string]string{"double-struck": `\mathbb`, "script": `\mathcal`, "fraktur": `\mathfrak`,
		"sans-serif": `\mathsf`, "monospace": `\mathtt`}[n.Script]
	if cmd == "" {
		switch {
		case n.Style == "b":
			cmd = `\mathbf`
		case n.Style == "bi":
			cmd = `\boldsymbol`
		case n.Style == "p" && strings.ContainsFunc(n.Text, func(r rune) bool { return r < 0x80 && asciiLetter(byte(r)) }):
			cmd = `\mathrm`
		}
	}
	if cmd != "" {
		w.put(cmd + "{")
	}
	w.chars(n.Text, align && cmd == "") // w klamrach kroju znak & nie może być punktem wyrównania
	if cmd != "" {
		w.put("}")
	}
}

// chars zapisuje znaki wzoru. align: znak & jest punktem wyrównania, nie znakiem.
func (w *texWriter) chars(s string, align bool) {
	for _, r := range s {
		cmd, special := mathChars[r]
		switch {
		case r == '&' && align:
			w.put("&")
		case r == '&':
			w.put(`\&`)
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			w.put(`\ `)
		case r == '^' || r == '"' || r == '`':
			w.put(`\text{` + string(r) + "}")
		case special:
			// Prim tuż za indeksem górnym byłby w LaTeX-u drugim indeksem górnym tej samej podstawy.
			if out := w.b.String(); cmd[0] == '\'' && strings.HasSuffix(out, "}") {
				w.put("{}")
			}
			w.put(cmd)
		case unicode.IsControl(r) || r == 0x200B || r >= 0x2061 && r <= 0x2064 || r == 0xFEFF || r == 0x200C || r == 0x200D || r == 0x00AD:
		case r < 0x80:
			w.put(string(r))
		case mathCommands[r] != "":
			w.put(mathCommands[r])
		case unicode.IsLetter(r):
			w.put(string(r))
		case unicode.Is(unicode.Zs, r):
			w.put(`\ `)
		default:
			w.put(`\text{` + string(r) + "}")
		}
	}
}
