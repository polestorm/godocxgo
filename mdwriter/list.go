package mdwriter

import (
	"strconv"
	"strings"

	"github.com/polestorm/godocxgo/docx"
)

// listLevel to otwarta lista na jednej głębokości: skąd pochodzi jej ostatnia pozycja i jak została zapisana.
type listLevel struct {
	list, level, indent int  // numeracja, poziom i wcięcie etykiety ostatniej pozycji
	kind                int  // bullet, ordered albo labelled
	delim               byte // '.' albo ')' po numerze
	next                int  // numer, którym lista byłaby kontynuowana
	width               int  // szerokość znacznika z odstępem: wcięcie treści i list zagnieżdżonych
}

const (
	// maxItemNumber to największy numer pozycji listy (CommonMark 5.2: najwyżej dziewięć cyfr).
	maxItemNumber = 999999999
	// minIndentStep to różnica wcięć etykiet (w dwudziestych częściach punktu), od której lista o tym samym
	// poziomie liczy się jako podrzędna albo nadrzędna (MD-013); mniejsze różnice to ten sam poziom.
	minIndentStep = 100
)

// Rodzaje akapitu z numeracją w zapisie.
const (
	noItem   = iota // zwykły akapit
	bullet          // pozycja listy punktowanej
	ordered         // pozycja listy numerowanej
	labelled        // akapit z etykietą zapisaną jako tekst, na głębokości wynikającej z numeracji
)

// itemKind mówi, jak zapisać akapit z numeracją (MD-012). Pozycją listy jest punktor oraz numer od 0 do 999999999,
// którego etykieta to sam numer z kropką albo nawiasem, czyli to, co pokaże lista Markdown; z simplify także
// każdy inny numer z tego zakresu, o ile poziom ma numer (format inny niż none). Pozostałe akapity z etykietą
// zachowują ją jako tekst.
func itemKind(n *docx.Numbering, simplify bool) int {
	if n == nil || n.Label == "" {
		return noItem
	}
	if n.Format == "bullet" {
		return bullet
	}
	if n.Format != "none" && n.Number >= 0 && n.Number <= maxItemNumber {
		if number := strconv.Itoa(n.Number); simplify || n.Label == number+"." || n.Label == number+")" {
			return ordered
		}
	}
	return labelled
}

// depth wyznacza głębokość pozycji wśród otwartych list (MD-013). Pozycja numeracji, która ma już otwartą listę,
// trafia do niej według poziomu. Pozycja innej numeracji jest porównywana z otwartymi listami od najgłębszej:
// najpierw poziomem, a przy równych poziomach wcięciem etykiety; inferred jest prawdziwe, gdy o zagnieżdżeniu
// zdecydowało wcięcie.
func (w *writer) depth(n *docx.Numbering) (depth int, inferred bool) {
	first, last := -1, -1
	for i, l := range w.lists {
		if l.list != n.List {
			continue
		}
		if first < 0 {
			first = i
		}
		if l.level <= n.Level {
			last = i
		}
	}
	switch {
	case last >= 0 && w.lists[last].level == n.Level:
		return last, false
	case last >= 0:
		return last + 1, false
	case first >= 0:
		return first, false // płytsza niż wszystkie otwarte pozycje tej numeracji
	}
	i := len(w.lists) - 1
	for i >= 0 && w.lists[i].level > n.Level {
		i--
	}
	for i >= 0 && w.lists[i].level == n.Level {
		switch l := w.lists[i]; {
		case n.Indent >= l.indent+minIndentStep:
			return i + 1, true
		case n.Indent > l.indent-minIndentStep:
			return i, false
		}
		i--
	}
	return i + 1, false
}

// item dopisuje pozycję listy. Kolejne pozycje jednej listy dzieli koniec wiersza (lista zwarta, 5.3), lista
// zagnieżdżona jest wcięta do treści pozycji nadrzędnej (5.2). Lista numerowana, która nie kontynuuje numerów
// poprzedniej na tej samej głębokości, dostaje inny znak po numerze, bo inaczej czytnik połączyłby obie (5.3).
// Akapit z etykietą w tekście (labelled) zajmuje głębokość tak jak pozycja, ale jest zapisany jako akapit
// w treści pozycji nadrzędnej, oddzielony pustymi wierszami; listy pod nim nie są wcięte głębiej niż on sam.
func (w *writer) item(n *docx.Numbering, kind int, line string) {
	depth, inferred := w.depth(n)
	if inferred {
		w.loss(LossListNestingInferred, strconv.Itoa(w.lists[depth-1].indent)+" < "+strconv.Itoa(n.Indent))
	}
	var old *listLevel
	if depth < len(w.lists) {
		l := w.lists[depth]
		old = &l
	}
	cur := listLevel{list: n.List, level: n.Level, indent: n.Indent, kind: kind}
	if old != nil && old.list != n.List && old.level == n.Level && n.Indent > old.indent-minIndentStep && n.Indent < old.indent+minIndentStep {
		cur.indent = old.indent // miarą zostaje wcięcie pierwszej listy, żeby małe różnice się nie sumowały
	}
	marker := "-"
	continued := old != nil && old.kind == kind && kind != labelled
	if kind == ordered {
		number := strconv.Itoa(n.Number)
		cur.delim, cur.next = '.', n.Number+1
		if n.Label == number+")" {
			cur.delim = ')'
		} else if n.Label != number+"." {
			if key := [2]int{n.List, n.Level}; !w.simplified[key] {
				if w.simplified == nil {
					w.simplified = map[[2]int]bool{}
				}
				w.simplified[key] = true
				w.loss(LossListFormatSimplified, n.Label)
			}
		}
		if old != nil && old.kind == ordered {
			switch {
			case old.next == n.Number:
				cur.delim = old.delim
			case old.delim == cur.delim:
				continued = false
				cur.delim = '.' + ')' - cur.delim
			default:
				continued = false
			}
		}
		marker = number + string(cur.delim)
	}
	cur.width = len(marker) + 1
	if kind == labelled {
		cur.width = 0
	}
	prefix := 0
	for _, l := range w.lists[:depth] {
		prefix += l.width
	}
	w.lists = append(w.lists[:depth], cur)
	switch {
	case w.out.Len() == 0:
	case kind == labelled || w.afterLabel || prefix == 0 && !continued:
		w.out.WriteString("\n\n")
	case old == nil && kind == ordered && n.Number != 1:
		// Lista numerowana przerywa akapit tylko wtedy, gdy zaczyna się od 1 (5.3), a tu stoi zaraz za tekstem
		// pozycji nadrzędnej: potrzebny pusty wiersz, przez który lista nadrzędna jest luźna.
		w.out.WriteString("\n\n")
	default:
		w.out.WriteByte('\n')
	}
	w.afterLabel = kind == labelled
	w.out.WriteString(strings.Repeat(" ", prefix))
	if kind != labelled {
		w.out.WriteString(marker)
		w.out.WriteByte(' ')
	}
	w.out.WriteString(strings.ReplaceAll(line, "\n", "\n"+strings.Repeat(" ", prefix+cur.width)))
}
