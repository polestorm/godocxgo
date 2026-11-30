package main

// result to wynik porównania jednego dokumentu: nasze bloki i bloki pandoc, ile bloków tekstu ma ten sam tekst
// i ile z nich oraz ile tabel ma tę samą strukturę (kryterium K3, ADR 0001).
type result struct {
	oursText, theirsText     int // bloki z tekstem (akapity, nagłówki, bloki kodu)
	sameText                 int // dopasowane w kolejności dokumentu, z identycznym tekstem po normalizacji
	sameStructure            int // z dopasowanych: ten sam rodzaj, poziom nagłówka, głębokość i rodzaj listy
	oursTables, theirsTables int
	sameTables               int // tabele w tej samej kolejności i o tym samym kształcie
	textOf, structureOf      int // mianowniki udziałów; w sumie wielu dokumentów to suma mianowników dokumentów
	differences              []difference
}

// add dolicza wynik jednego dokumentu do sumy.
func (r *result) add(d result) {
	r.oursText += d.oursText
	r.theirsText += d.theirsText
	r.sameText += d.sameText
	r.sameStructure += d.sameStructure
	r.oursTables += d.oursTables
	r.theirsTables += d.theirsTables
	r.sameTables += d.sameTables
	r.textOf += d.textOf
	r.structureOf += d.structureOf
}

// difference to jedna różnica do opisania w docs/differences.md.
type difference struct {
	kind         string // "only-ours", "only-pandoc", "structure", "table"
	ours, theirs string
}

// textShare to udział bloków z identycznym tekstem; mianownik to większa z dwóch liczb bloków, więc liczy się
// zarówno blok zgubiony, jak i dodany. Bez bloków po obu stronach wynik to 1.
func (r result) textShare() float64 {
	return share(r.sameText, r.textOf)
}

// structureShare to udział bloków o tej samej strukturze wśród bloków dopasowanych tekstem i tabel.
func (r result) structureShare() float64 {
	return share(r.sameStructure+r.sameTables, r.structureOf)
}

func share(n, of int) float64 {
	if of == 0 {
		return 1
	}
	return float64(n) / float64(of)
}

// compare dopasowuje bloki tekstu obu dokumentów najdłuższym wspólnym podciągiem (kolejność dokumentu, tekst
// identyczny po normalizacji), a tabele tak samo według kształtu.
func compare(ours, theirs []block) result {
	var a, b, ta, tb []block
	for _, x := range ours {
		switch x.kind {
		case "table":
			ta = append(ta, x)
		case "html":
		default:
			a = append(a, x)
		}
	}
	for _, x := range theirs {
		switch x.kind {
		case "table":
			tb = append(tb, x)
		case "html":
		default:
			b = append(b, x)
		}
	}
	r := result{oursText: len(a), theirsText: len(b), oursTables: len(ta), theirsTables: len(tb)}

	// Wspólny początek i koniec dopasowujemy wprost, środek najdłuższym wspólnym podciągiem.
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre].text == b[pre].text {
		pre++
	}
	suf := 0
	for suf < len(a)-pre && suf < len(b)-pre && a[len(a)-1-suf].text == b[len(b)-1-suf].text {
		suf++
	}
	pair := func(x, y block) {
		r.sameText++
		if x.structure() == y.structure() {
			r.sameStructure++
		} else {
			r.differences = append(r.differences, difference{"structure", x.structure() + ": " + x.text, y.structure()})
		}
	}
	for i := 0; i < pre; i++ {
		pair(a[i], b[i])
	}
	align(a[pre:len(a)-suf], b[pre:len(b)-suf], pair, func(x block, ours bool) {
		if ours {
			r.differences = append(r.differences, difference{"only-ours", x.text, ""})
		} else {
			r.differences = append(r.differences, difference{"only-pandoc", "", x.text})
		}
	})
	for i := suf; i > 0; i-- {
		pair(a[len(a)-i], b[len(b)-i])
	}

	// Tabele: najdłuższy wspólny podciąg kształtów, żeby jedna tabela zgubiona po którejś stronie nie przesuwała
	// wszystkich następnych.
	shapes := func(ts []block) []block {
		out := make([]block, len(ts))
		for i, t := range ts {
			out[i] = block{kind: "table", text: t.structure()}
		}
		return out
	}
	align(shapes(ta), shapes(tb), func(x, y block) { r.sameTables++ }, func(x block, ours bool) {
		if ours {
			r.differences = append(r.differences, difference{"table", x.text, ""})
		} else {
			r.differences = append(r.differences, difference{"table", "", x.text})
		}
	})
	r.textOf = max(r.oursText, r.theirsText)
	r.structureOf = r.sameText + max(r.oursTables, r.theirsTables)
	return r
}

// maxCells ogranicza tablicę najdłuższego wspólnego podciągu (4 bajty na pole); większe dokumenty align dzieli
// na części.
const maxCells = 64 << 20

// align dopasowuje bloki a i b w kolejności: pair dostaje parę o tym samym tekście, only blok bez pary. Zwykle
// jest to najdłuższy wspólny podciąg. Gdy tablica byłaby za duża, dokument jest dzielony w kotwicach: blokach,
// których tekst występuje dokładnie raz po obu stronach, wybranych tak, żeby szły w tej samej kolejności
// (najdłuższy podciąg rosnący); części między kotwicami są dopasowywane osobno. Część bez kotwic, wciąż za duża,
// zostaje bez par, więc wynik dużego dokumentu może być zaniżony, nigdy zawyżony.
func align(a, b []block, pair func(x, y block), only func(x block, ours bool)) {
	if len(a)*len(b) > maxCells {
		anchors := anchorsOf(a, b)
		i, j := 0, 0
		for _, at := range anchors {
			align(a[i:at[0]], b[j:at[1]], pair, only)
			pair(a[at[0]], b[at[1]])
			i, j = at[0]+1, at[1]+1
		}
		if len(anchors) > 0 {
			align(a[i:], b[j:], pair, only)
			return
		}
		for _, x := range a {
			only(x, true)
		}
		for _, y := range b {
			only(y, false)
		}
		return
	}
	// lcs[i][j]: długość najdłuższego wspólnego podciągu a[i:] i b[j:]
	lcs := make([][]int32, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int32, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i].text == b[j].text {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i].text == b[j].text:
			pair(a[i], b[j])
			i, j = i+1, j+1
		case lcs[i+1][j] >= lcs[i][j+1]:
			only(a[i], true)
			i++
		default:
			only(b[j], false)
			j++
		}
	}
	for ; i < len(a); i++ {
		only(a[i], true)
	}
	for ; j < len(b); j++ {
		only(b[j], false)
	}
}

// anchorsOf zwraca pary pozycji bloków o tekście jedynym po obu stronach, rosnące w obu ciągach.
func anchorsOf(a, b []block) [][2]int {
	type seen struct{ n, at int }
	inA, inB := map[string]seen{}, map[string]seen{}
	for i, x := range a {
		inA[x.text] = seen{inA[x.text].n + 1, i}
	}
	for j, y := range b {
		inB[y.text] = seen{inB[y.text].n + 1, j}
	}
	var pairs [][2]int // rosnąco według pozycji w a
	for i, x := range a {
		if inA[x.text].n == 1 && inB[x.text].n == 1 {
			pairs = append(pairs, [2]int{i, inB[x.text].at})
		}
	}
	// Najdłuższy podciąg rosnący według pozycji w b: tails[k] to indeks pary kończącej podciąg długości k+1.
	var tails []int
	prev := make([]int, len(pairs))
	for k, p := range pairs {
		lo, hi := 0, len(tails)
		for lo < hi {
			if mid := (lo + hi) / 2; pairs[tails[mid]][1] < p[1] {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		prev[k] = -1
		if lo > 0 {
			prev[k] = tails[lo-1]
		}
		if lo == len(tails) {
			tails = append(tails, k)
		} else {
			tails[lo] = k
		}
	}
	if len(tails) == 0 {
		return nil
	}
	out := make([][2]int, len(tails))
	for k, n := tails[len(tails)-1], len(tails)-1; k >= 0; k, n = prev[k], n-1 {
		out[n] = pairs[k]
	}
	return out
}
