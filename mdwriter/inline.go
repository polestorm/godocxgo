package mdwriter

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/polestorm/godocxgo/docx"
)

// Treść akapitu zapisujemy w trzech krokach. flatten spłaszcza drzewo modelu do ciągu pozycji: znaków ze zbiorem
// wyróżnień, gotowych fragmentów Markdown (odnośnik) i podziałów wiersza. adjust poprawia zbiory tak, żeby każdy
// ogranicznik wyróżnienia spełniał reguły CommonMark (6.2): nie stoi przy odstępie od środka i nie rozdziela
// znaku interpunkcyjnego od litery. emit wypisuje pozycje ze stosem otwartych wyróżnień.

const (
	char = iota
	atom
	brk
)

// Wyróżnienia, które Markdown ma. star oznacza kursywę, którą trzeba zapisać gwiazdką, bo stoi w środku wyrazu.
const (
	strike uint8 = 1 << iota
	bold
	italic
	star
)

type item struct {
	kind  uint8
	r     rune   // char
	text  string // atom: gotowy Markdown
	marks uint8
}

// context to miejsce w drzewie akapitu.
type context struct {
	link  bool // w tekście odnośnika zapisanego jako odnośnik
	style bool // w tekście odnośnika, także zapisanego jako sam tekst: podkreślenie i kolor to jego wygląd
	field bool // w wyniku pola
}

func isSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\f' || r == '\r' || unicode.Is(unicode.Zs, r)
}

func isPunct(r rune) bool {
	return unicode.IsPunct(r) || unicode.IsSymbol(r)
}

// word: pozycja jest znakiem, który nie jest odstępem ani interpunkcją.
func (it item) word() bool {
	return it.kind == char && !isSpace(it.r) && !isPunct(it.r)
}

func (it item) space() bool {
	return it.kind == char && isSpace(it.r)
}

// plainColor sprowadza kolor do porównania: czarny tekst i białe tło to to samo co kolor automatyczny.
func plainColor(c, plain string) string {
	if c == plain {
		return ""
	}
	return c
}

func (w *writer) flatten(items []item, inlines []docx.Inline, st *paraState, ctx context) []item {
	for _, in := range inlines {
		switch in := in.(type) {
		case *docx.Text:
			f := in.Format
			if f.Hidden {
				w.once(st, LossHiddenTextDropped, "")
				continue
			}
			var marks uint8
			if f.Strike {
				marks |= strike
			}
			if f.Bold && !st.heading { // nagłówek jest wyróżniony sam z siebie
				marks |= bold
			}
			if f.Italic {
				marks |= italic
			}
			text := in.Text
			if f.AllCaps {
				text = strings.ToUpper(text)
			}
			if strings.TrimSpace(text) != "" {
				for name, on := range map[string]bool{"underline": f.Underline && !ctx.style, "highlight": f.Highlight != "",
					"superscript": f.Superscript, "subscript": f.Subscript, "small-caps": f.SmallCaps} {
					if on {
						st.formatting[name] = true
					}
				}
				if !ctx.style {
					st.colors[plainColor(f.Color, "000000")] = true
					st.shadings[plainColor(f.Shading, "FFFFFF")] = true
				}
			}
			for _, r := range text {
				switch r {
				case '\t':
					w.once(st, LossTabReplaced, "")
					r = ' '
				case '\n', '\r', '\v', '\f', 0x7f:
					r = ' '
				}
				if unicode.Is(unicode.Co, r) { // znak prywatny zostaje, ale bez swojego kroju nic nie znaczy
					w.once(st, LossSymbolFont, "U+"+strings.ToUpper(strconv.FormatInt(int64(r), 16)))
				}
				items = append(items, item{kind: char, r: r, marks: marks})
			}
		case *docx.Tab:
			w.once(st, LossTabReplaced, "")
			items = append(items, item{kind: char, r: ' '})
		case *docx.Break:
			switch {
			case in.Kind != docx.LineBreak && st.cell != nil:
				w.once(st, LossBreakDropped, string(in.Kind))
				items = append(items, item{kind: char, r: ' '})
			case in.Kind != docx.LineBreak:
				w.once(st, LossBreakDropped, string(in.Kind))
				items = append(items, item{kind: brk})
			case st.cell != nil:
				st.cell["line break"] = true
				items = append(items, item{kind: char, r: ' '})
			case st.heading:
				w.once(st, LossBreakDropped, "line in heading")
				items = append(items, item{kind: char, r: ' '})
			default:
				items = append(items, item{kind: brk})
			}
		case *docx.Symbol:
			r := in.Unicode
			if r == 0 {
				w.loss(LossSymbolFont, in.Font+" U+"+strings.ToUpper(strconv.FormatInt(int64(in.Char), 16)))
				r = '�'
			}
			items = append(items, item{kind: char, r: r})
		case *docx.Link:
			items = w.link(items, in, st, ctx)
		case *docx.Field:
			inner := ctx
			inner.field = true
			if f := in.Form; f != nil {
				// Pole formularza starszego typu: to, co widać w dokumencie (MD-017).
				w.loss(LossContentControlFlattened, "form "+string(f.Kind))
				before := len(items)
				items = w.flatten(items, in.Result, st, inner)
				switch {
				case f.Kind == docx.FormCheckbox && f.Checked:
					items = append(items, item{kind: char, r: '☒'})
				case f.Kind == docx.FormCheckbox:
					items = append(items, item{kind: char, r: '☐'})
				case f.Kind == docx.FormDropDown && len(items) == before && f.Selected >= 0 && f.Selected < len(f.Items):
					for _, r := range f.Items[f.Selected] {
						items = append(items, item{kind: char, r: r})
					}
				}
				continue
			}
			if !ctx.field && !in.Continued {
				kind, _, _ := strings.Cut(in.Instruction, " ")
				w.loss(LossFieldResultUsed, strings.ToUpper(kind))
			}
			items = w.flatten(items, in.Result, st, inner)
		case *docx.Change:
			w.once(st, LossTrackedChangeResolved, "")
			if in.Kind == docx.Inserted || in.Kind == docx.MovedTo {
				items = w.flatten(items, in.Inlines, st, ctx)
			}
		case *docx.ControlInline:
			w.control(&in.ContentControl)
			items = w.flatten(items, in.Inlines, st, ctx)
		case *docx.Ruby:
			if len(in.Text) > 0 {
				w.once(st, LossRubyTextDropped, "")
			}
			items = w.flatten(items, in.Base, st, ctx)
		case *docx.Bookmark:
			// Markdown nie ma kotwic; odnośnik do zakładki zgłasza link().
		case *docx.CommentMark:
			if in.Kind == docx.CommentReference {
				w.loss(LossCommentDropped, "")
			}
		case *docx.NoteRef:
			if label := w.note(in); label != "" {
				items = append(items, item{kind: atom, text: "[^" + label + "]"})
			}
		case *docx.Image:
			items = w.image(items, in, ctx)
		case *docx.TextBox:
			w.loss(LossTextBoxFlattened, "")
			w.boxes = append(w.boxes, in)
		case *docx.Math:
			if in.Nodes == nil {
				// Budowy wzoru nie ma w modelu (czytnik zgłosił math-dropped); zostają jego znaki.
				for _, r := range in.Text {
					if r < ' ' || r == 0x7f {
						r = ' '
					}
					items = append(items, item{kind: char, r: r})
				}
				continue
			}
			tex, notes := in.LaTeX()
			for _, note := range notes {
				w.loss(LossMathSimplified, note)
			}
			// Dwa wzory tuż obok siebie zlałyby dolary w jedną serię ("$a$$b$" to dla czytnika wzór wystawiony):
			// wzory w wierszu łączymy w jeden, a przy wzorze wystawionym wstawiamy odstęp (MD-021).
			last := len(items) - 1
			after := last >= 0 && items[last].kind == atom && strings.HasPrefix(items[last].text, "$")
			switch {
			case tex == "":
			case after && !in.Display && formula(items[last].text):
				items[last].text = items[last].text[:len(items[last].text)-1] + " " + tex + "$"
			case in.Display:
				if after {
					items = append(items, item{kind: char, r: ' '})
				}
				items = append(items, item{kind: atom, text: "$$" + tex + "$$"})
			default:
				if after {
					items = append(items, item{kind: char, r: ' '})
				}
				items = append(items, item{kind: atom, text: "$" + tex + "$"})
			}
		}
	}
	return items
}

// formula: gotowy fragment jest wzorem w wierszu ($…$), nie wzorem wystawionym.
func formula(text string) bool {
	return len(text) > 2 && text[0] == '$' && text[1] != '$' && text[len(text)-1] == '$'
}

// link dopisuje odnośnik jako jedną pozycję albo, gdy Markdown go nie odda, sam jego tekst.
// maxLinkAddress to największa długość adresu odnośnika w bajtach; dłuższych adresów nie przyjmują przeglądarki.
const maxLinkAddress = 8192

func (w *writer) link(items []item, l *docx.Link, st *paraState, ctx context) []item {
	plain := ctx // tekst odnośnika zapisany jako zwykły tekst
	plain.style = true
	inner := plain
	inner.link = true
	switch {
	case ctx.link: // odnośnik w odnośniku: Markdown ich nie zagnieżdża
		return w.flatten(items, l.Inlines, st, plain)
	case l.URL == "":
		if l.Anchor != "" && !ctx.field {
			w.loss(LossLinkAnchorDropped, l.Anchor)
		}
		return w.flatten(items, l.Inlines, st, plain)
	}
	dest := l.URL
	if l.Anchor != "" {
		dest += "#" + l.Anchor
	}
	if len(dest) > maxLinkAddress {
		// Adres jest w pliku zapisany raz (w relacji), a w wyniku stałby przy każdym odnośniku, który go wskazuje.
		w.loss(LossLinkTooLong, strconv.Itoa(len(dest))+" bytes")
		return w.flatten(items, l.Inlines, st, plain)
	}
	if s := scheme(dest); s != "" && !w.schemes[s] {
		w.loss(LossLinkSchemeBlocked, dest)
		return w.flatten(items, l.Inlines, st, plain)
	}
	text := w.render(w.flatten(nil, l.Inlines, st, inner), st, false)
	if text == "" {
		return items
	}
	md := "[" + text + "](" + destination(dest)
	if l.Tooltip != "" {
		md += ` "` + title(l.Tooltip) + `"`
	}
	return append(items, item{kind: atom, text: md + ")"})
}

// scheme zwraca schemat adresu małymi literami albo "" dla adresu względnego (RFC 3986, 3.1).
func scheme(dest string) string {
	for i := 0; i < len(dest); i++ {
		c := dest[i]
		switch {
		case c == ':':
			return strings.ToLower(dest[:i])
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case i > 0 && (c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.'):
		default:
			return ""
		}
	}
	return ""
}

// render zamienia pozycje jednego kontenera (akapitu, tekstu odnośnika) na Markdown. lineStart: tekst zaczyna
// wiersz, więc znaki, które na początku wiersza otwierają blok, wymagają ukośnika.
func (w *writer) render(items []item, st *paraState, lineStart bool) string {
	items = trim(items)
	adjust(items, st)
	return emit(items, lineStart, st.heading)
}

// trim usuwa odstępy i podziały wiersza z końców oraz odstępy przy podziałach: odstęp na początku wiersza byłby
// wcięciem, a dwa na końcu podziałem wiersza.
func trim(items []item) []item {
	out := items[:0]
	for _, it := range items {
		blank := it.kind == char && it.r == ' '
		if (blank || it.kind == brk) && len(out) == 0 {
			continue
		}
		if blank && out[len(out)-1].kind == brk {
			continue
		}
		if it.kind == brk {
			for len(out) > 0 && out[len(out)-1].kind == char && out[len(out)-1].r == ' ' {
				out = out[:len(out)-1]
			}
			if len(out) == 0 {
				continue
			}
		}
		out = append(out, it)
	}
	for len(out) > 0 && (out[len(out)-1].kind == brk || out[len(out)-1].kind == char && out[len(out)-1].r == ' ') {
		out = out[:len(out)-1]
	}
	return out
}

// adjust poprawia zbiory wyróżnień pozycji (reguły ograniczników, CommonMark 6.2).
func adjust(items []item, st *paraState) {
	// Znak interpunkcyjny obok litery: ogranicznik między nimi nie zamknąłby ani nie otworzył wyróżnienia, więc
	// znak bierze tylko te wyróżnienia, które ma też litera.
	for i := range items {
		if it := &items[i]; it.kind == char && isPunct(it.r) {
			if i > 0 && items[i-1].word() {
				it.marks &= items[i-1].marks
			}
			if i+1 < len(items) && items[i+1].word() {
				it.marks &= items[i+1].marks
			}
		}
	}
	// Odstęp ma te wyróżnienia, które mają oba sąsiednie znaki, więc ogranicznik nigdy nie stoi przy nim od środka.
	for i := 0; i < len(items); {
		if !items[i].space() {
			i++
			continue
		}
		j := i
		for j < len(items) && items[j].space() {
			j++
		}
		var marks uint8
		if i > 0 && j < len(items) {
			marks = items[i-1].marks & items[j].marks
		}
		for ; i < j; i++ {
			items[i].marks = marks
		}
	}
	// Kursywa: podkreślnik, chyba że fragment styka się z literą (podkreślnik nie działa w środku wyrazu); wtedy
	// gwiazdka. Gwiazdka kursywy obok gwiazdek pogrubienia zlewa się z nimi w jeden ciąg, którego podział nie
	// jest pewny, więc w takim miejscu kursywę pomijamy i zgłaszamy.
	for i := 0; i < len(items); {
		if items[i].marks&italic == 0 {
			i++
			continue
		}
		j := i
		for j < len(items) && items[j].marks&italic != 0 {
			j++
		}
		inWord := i > 0 && items[i-1].word() || j < len(items) && items[j].word()
		if inWord {
			withBold := i > 0 && items[i-1].marks&bold != 0 || j < len(items) && items[j].marks&bold != 0
			for k := i; k < j; k++ {
				withBold = withBold || items[k].marks&bold != 0
			}
			for k := i; k < j; k++ {
				if withBold {
					items[k].marks &^= italic
				} else {
					items[k].marks |= star
				}
			}
			if withBold {
				st.formatting["italic"] = true
			}
		}
		i = j
	}
	// Granica w środku wyrazu: ogranicznik, który ma po jednej stronie literę, a po drugiej inny ogranicznik, nie
	// działa. Dwa wyróżnienia nie mogą więc zacząć się ani skończyć razem w środku wyrazu, jeśli w tym miejscu
	// nic nie biegnie w drugą stronę. Zostaje najważniejsze (przekreślenie, potem pogrubienie), reszta jest
	// zgłaszana. Usunięcie zmienia inne granice, stąd powtarzanie do skutku.
	for changed := true; changed; {
		changed = false
		for i := 1; i < len(items); i++ {
			if !items[i-1].word() || !items[i].word() {
				continue
			}
			xm, ym := items[i-1].marks&^star, items[i].marks&^star
			opening, closing := ym&^xm, xm&^ym
			drop := func(set uint8, from, step int) {
				kept := false
				for _, m := range order {
					if set&m == 0 {
						continue
					}
					if !kept {
						kept = true
						continue
					}
					for k := from; k >= 0 && k < len(items) && items[k].marks&m != 0; k += step {
						items[k].marks &^= m
					}
					st.formatting[markNames[m]] = true
					changed = true
				}
			}
			if closing == 0 && opening&(opening-1) != 0 {
				drop(opening, i, 1)
			}
			if opening == 0 && closing&(closing-1) != 0 {
				drop(closing, i-1, -1)
			}
		}
	}
}

var order = [...]uint8{strike, bold, italic}

var markNames = map[uint8]string{strike: "strikethrough", bold: "bold", italic: "italic"}

func delimiter(mark uint8, marks uint8) string {
	switch mark {
	case strike:
		return "~~"
	case bold:
		return "**"
	}
	if marks&star != 0 {
		return "*"
	}
	return "_"
}

// emit wypisuje pozycje. Otwarte wyróżnienia tworzą stos; to, które kończy się później, otwieramy wcześniej, żeby
// wyróżnienia zagnieżdżały się bez zamykania i ponownego otwierania.
func emit(items []item, lineStart, heading bool) string {
	var b strings.Builder
	type open struct {
		mark  uint8
		delim string
	}
	var stack []open
	esc := escaper{lineStart: lineStart, heading: heading, digits: -1}
	afterMath := false
	closeTo := func(n int) {
		for len(stack) > n {
			b.WriteString(stack[len(stack)-1].delim)
			stack = stack[:len(stack)-1]
		}
	}
	end := func(i int, mark uint8) int {
		for i < len(items) && items[i].marks&mark != 0 {
			i++
		}
		return i
	}
	for i, it := range items {
		var have uint8
		for n, o := range stack {
			if it.marks&o.mark == 0 {
				closeTo(n)
				break
			}
			have |= o.mark
		}
		// Przy odstępie niczego nie otwieramy: wyróżnienie zamknięte tylko po to, żeby zamknąć inne pod nim,
		// wraca przy następnym znaku, bo ogranicznik otwierający nie może stać przed odstępem.
		var todo []uint8
		for _, m := range order {
			if it.marks&m != 0 && have&m == 0 && !it.space() {
				todo = append(todo, m)
			}
		}
		// Sortowanie przez wstawianie według końca, malejąco; przy równych końcach zostaje kolejność z order.
		for x := 1; x < len(todo); x++ {
			for y := x; y > 0 && end(i, todo[y]) > end(i, todo[y-1]); y-- {
				todo[y], todo[y-1] = todo[y-1], todo[y]
			}
		}
		for _, m := range todo {
			d := delimiter(m, it.marks)
			b.WriteString(d)
			stack = append(stack, open{m, d})
			esc.other()
		}
		switch it.kind {
		case char:
			var next rune
			if i+1 < len(items) && items[i+1].kind == char {
				next = items[i+1].r
			}
			if afterMath {
				afterMath = false
				b.WriteString("&#" + strconv.Itoa(int(it.r)) + ";")
				esc.other()
				break
			}
			esc.write(&b, it.r, next)
		case atom:
			// Wykrzyknik tuż przed "[" zrobiłby z odnośnika albo odesłania do przypisu obraz (6.4).
			if out := b.String(); strings.HasPrefix(it.text, "[") && strings.HasSuffix(out, "!") && !strings.HasSuffix(out, `\!`) {
				b.Reset()
				b.WriteString(out[:len(out)-1] + `\!`)
			}
			b.WriteString(it.text)
			esc.other()
			// Cyfra tuż za wzorem w wierszu odebrałaby dolarowi rolę zamknięcia (MD-021): zapisujemy ją
			// odwołaniem znakowym.
			if formula(it.text) && i+1 < len(items) && items[i+1].kind == char && items[i+1].r >= '0' && items[i+1].r <= '9' {
				afterMath = true
			}
		case brk:
			b.WriteString("\\\n")
			// Wiersz po podziale zaczyna się jak akapit, także w tekście odnośnika: budowa bloków ma pierwszeństwo.
			esc = escaper{lineStart: true, heading: heading}
		}
	}
	closeTo(0)
	return b.String()
}
