package main

// result to wynik porównania jednego dokumentu: nasze bloki i bloki pandoc, ile bloków tekstu ma ten sam tekst
// i ile z nich oraz ile tabel ma tę samą strukturę (kryterium K3, ADR 0001).
type result struct {
	oursText, theirsText     int // bloki z tekstem (akapity, nagłówki, bloki kodu)
	sameText                 int // dopasowane w kolejności dokumentu, z identycznym tekstem po normalizacji
	sameStructure            int // z dopasowanych: ten sam rodzaj, poziom nagłówka, głębokość i rodzaj listy
	oursTables, theirsTables int
	sameTables               int // tabele w tej samej kolejności i o tym samym kształcie
	differences              []difference
}

// difference to jedna różnica do opisania w docs/differences.md.
type difference struct {
	kind         string // "only-ours", "only-pandoc", "structure", "table"
	ours, theirs string
}

// textShare to udział bloków z identycznym tekstem; mianownik to większa z dwóch liczb bloków, więc liczy się
// zarówno blok zgubiony, jak i dodany. Bez bloków po obu stronach wynik to 1.
func (r result) textShare() float64 {
	return share(r.sameText, max(r.oursText, r.theirsText))
}

// structureShare to udział bloków o tej samej strukturze wśród bloków dopasowanych tekstem i tabel.
func (r result) structureShare() float64 {
	return share(r.sameStructure+r.sameTables, r.sameText+max(r.oursTables, r.theirsTables))
}

func share(n, of int) float64 {
	if of == 0 {
		return 1
	}
	return float64(n) / float64(of)
}

// compare dopasowuje bloki tekstu obu dokumentów najdłuższym wspólnym podciągiem (kolejność dokumentu, tekst
// identyczny po normalizacji), a tabele parami w kolejności wystąpienia.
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
			r.sameText++
			if a[i].structure() == b[j].structure() {
				r.sameStructure++
			} else {
				r.differences = append(r.differences, difference{"structure", a[i].structure() + ": " + a[i].text, b[j].structure()})
			}
			i, j = i+1, j+1
		case lcs[i+1][j] >= lcs[i][j+1]:
			r.differences = append(r.differences, difference{"only-ours", a[i].text, ""})
			i++
		default:
			r.differences = append(r.differences, difference{"only-pandoc", "", b[j].text})
			j++
		}
	}
	for ; i < len(a); i++ {
		r.differences = append(r.differences, difference{"only-ours", a[i].text, ""})
	}
	for ; j < len(b); j++ {
		r.differences = append(r.differences, difference{"only-pandoc", "", b[j].text})
	}

	for k := 0; k < max(len(ta), len(tb)); k++ {
		switch {
		case k >= len(ta):
			r.differences = append(r.differences, difference{"table", "", tb[k].structure()})
		case k >= len(tb):
			r.differences = append(r.differences, difference{"table", ta[k].structure(), ""})
		case ta[k].structure() == tb[k].structure():
			r.sameTables++
		default:
			r.differences = append(r.differences, difference{"table", ta[k].structure(), tb[k].structure()})
		}
	}
	return r
}
