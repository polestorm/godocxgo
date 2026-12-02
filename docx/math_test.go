package docx

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// mathOf czyta akapit z jednym wzorem i zwraca jego zapis LaTeX, uwagi zapisu i straty czytnika.
func mathOf(t *testing.T, body string) (*Math, string, string) {
	t.Helper()
	doc, losses, err := read(drawingDoc(body))
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range doc.Body[0].(*Paragraph).Inlines {
		if m, ok := in.(*Math); ok {
			tex, notes := m.LaTeX()
			if len(notes) > 0 {
				tex += " // " + strings.Join(notes, "; ")
			}
			return m, tex, lossCodesOf(losses)
		}
	}
	t.Fatal("akapit bez wzoru")
	return nil, "", ""
}

func mr(text string) string  { return `<m:r><m:t xml:space="preserve">` + text + `</m:t></m:r>` }
func me(inner string) string { return `<m:e>` + inner + `</m:e>` }
func mel(name, inner string) string {
	return `<m:` + name + `>` + inner + `</m:` + name + `>`
}
func mstyled(props, text string) string {
	return `<m:r><m:rPr>` + props + `</m:rPr><m:t xml:space="preserve">` + text + `</m:t></m:r>`
}

// TestMathStructure: każdy element budowy wzoru trafia do drzewa, a drzewo daje zapis LaTeX.
// REQ: OBJ-018 OBJ-022 OBJ-023
func TestMathStructure(t *testing.T) {
	nary := func(props, sub, sup, body string) string {
		return mel("nary", mel("naryPr", props)+mel("sub", sub)+mel("sup", sup)+me(body))
	}
	delim := func(props string, parts ...string) string {
		s := mel("dPr", props+`<m:ctrlPr><w:rPr><w:i/></w:rPr></m:ctrlPr>`)
		for _, p := range parts {
			s += me(p)
		}
		return mel("d", s)
	}
	matrix := mel("m", mel("mPr", mel("mcs", mel("mc", mel("mcPr", `<m:count m:val="2"/><m:mcJc m:val="center"/>`))))+
		mel("mr", me(mr("a"))+me(mr("b")))+mel("mr", me(mr("c"))+me(mr("d&amp;"))))
	for _, c := range []struct{ name, xml, want string }{
		{"ułamek", mel("f", mel("fPr", `<m:type m:val="bar"/>`)+mel("num", mr("a+b"))+mel("den", mr("c"))), `\frac{a+b}{c}`},
		{"ułamek bez kreski", mel("f", mel("fPr", `<m:type m:val="noBar"/>`)+mel("num", mr("a"))+mel("den", mr("b"))), `{{a}\atop{b}}`},
		{"ułamek w wierszu", mel("f", mel("fPr", `<m:type m:val="lin"/>`)+mel("num", mr("a"))+mel("den", mr("b"))), `{a}/{b}`},
		{"indeks dolny", mel("sSub", mel("sSubPr", "")+me(mr("x"))+mel("sub", mr("i"))), `x_{i}`},
		{"indeks górny", mel("sSup", me(mr("ab"))+mel("sup", mr("2"))), `{ab}^{2}`},
		{"oba indeksy", mel("sSubSup", me(mr("π"))+mel("sub", mr("1"))+mel("sup", mr("2"))), `\pi_{1}^{2}`},
		{"indeks na indeksie", mel("sSup", me(mel("sSup", me(mr("a"))+mel("sup", mr("b"))))+mel("sup", mr("c"))), `{a^{b}}^{c}`},
		{"indeksy przed", mel("sPre", mel("sub", mr("6"))+mel("sup", mr("14"))+me(mr("C"))), `{}_{6}^{14}C`},
		{"pierwiastek", mel("rad", mel("radPr", `<m:degHide m:val="1"/>`)+mel("deg", "")+me(mr("x+1"))), `\sqrt{x+1}`},
		{"pierwiastek stopnia", mel("rad", mel("deg", mr("3"))+me(mr("x"))), `\sqrt[3]{x}`},
		{"stopień z nawiasem", mel("rad", mel("deg", mr("a]"))+me(mr("x"))), `\sqrt[{a]}]{x}`},
		{"suma", nary(`<m:chr m:val="∑"/><m:limLoc m:val="undOvr"/>`, mr("i=1"), mr("n"), mr("i")), `\sum_{i=1}^{n}i`},
		{"suma z granicami z boku", nary(`<m:chr m:val="∑"/><m:limLoc m:val="subSup"/>`, mr("i"), mr("n"), mr("x")), `\sum\nolimits_{i}^{n}x`},
		{"całka", nary(`<m:limLoc m:val="subSup"/>`, mr("0"), mr("∞"), mr("f")), `\int_{0}^{\infty}f`},
		{"całka z granicami nad i pod", nary(`<m:chr m:val="∮"/><m:limLoc m:val="undOvr"/>`, mr("C"), "", mr("f")), `\oint\limits_{C}f`},
		{"operator bez zapisu położenia", nary(`<m:chr m:val="∏"/><m:supHide m:val="1"/>`, mr("k"), mr("n"), mr("a")), `\prod_{k}a`},
		{"operator bez polecenia", nary(`<m:chr m:val="⨃"/><m:limLoc m:val="undOvr"/>`, mr("k"), "", mr("a")), `\mathop{\text{⨃}}_{k}a`},
		{"nawiasy domyślne", delim("", mr("a"), mr("b")), `\left(a\middle\vert b\right)`},
		{"nawiasy z zapisu", delim(`<m:begChr m:val="["/><m:endChr m:val=""/><m:sepChr m:val=";"/>`, mr("a"), mr("b")), `\left[a;b\right.`},
		{"klamry i norma", delim(`<m:begChr m:val="{"/><m:endChr m:val="‖"/>`, mr("x")), `\left\{x\right\Vert`},
		{"ogranicznik bez polecenia", delim(`<m:begChr m:val="⟦"/><m:endChr m:val="⟧"/>`, mr("x")), `{\text{⟦}x\text{⟧}}`},
		{"macierz w nawiasach", delim("", matrix), `\begin{pmatrix} a & b \\ c & d\& \end{pmatrix}`},
		{"macierz", matrix, `\begin{matrix} a & b \\ c & d\& \end{matrix}`},
		{"symbol Newtona", delim("", mel("f", mel("fPr", `<m:type m:val="noBar"/>`)+mel("num", mr("n"))+mel("den", mr("k")))), `\binom{n}{k}`},
		{"funkcja", mel("func", mel("fName", mstyled(`<m:sty m:val="p"/>`, "sin"))+me(mr("x"))), `\sin x`},
		{"funkcja z potęgą", mel("func", mel("fName", mel("sSup", me(mstyled(`<m:sty m:val="p"/>`, "cos"))+mel("sup", mr("2"))))+me(mr("2x")+mr("y"))), `\cos^{2}{2xy}`},
		{"nawiasy grupujące zapisu liniowego", mel("func", mel("fName", mstyled(`<m:sty m:val="p"/>`, "cos"))+me(mstyled(`<m:sty m:val="p"/>`, "〖")+mr("1/2 (α+β)")+mstyled(`<m:sty m:val="p"/>`, "〗"))), `\cos{{1/2\ (\alpha+\beta)}}`},
		{"nawiasy grupujące w jednym przebiegu z krojem", mstyled(`<m:sty m:val="b"/>`, "〖ab〗c"), `{\mathbf{ab}}\mathbf{c}`},
		{"nawias grupujący bez pary", mr("〖a"), `\text{〖}a`},
		{"nawiasy grupujące w różnych argumentach", mel("f", mel("num", mr("〖a"))+mel("den", mr("b〗"))), `\frac{\text{〖}a}{b\text{〗}}`},
		{"funkcja bez polecenia", mel("func", mel("fName", mr("tg"))+me(delim("", mr("x")))), `\operatorname{tg}\left(x\right)`},
		{"granica", mel("func", mel("fName", mel("limLow", me(mr("lim"))+mel("lim", mr("x→0"))))+me(mr("f"))), `\lim_{x\rightarrow0}f`},
		{"granica funkcji bez polecenia", mel("limLow", me(mstyled(`<m:sty m:val="p"/>`, "argmax"))+mel("lim", mr("x"))), `\operatorname*{argmax}_{x}`},
		{"podpis pod wyrażeniem", mel("limLow", me(mr("a+b"))+mel("lim", mr("c"))), `\underset{c}{a+b}`},
		{"napis nad wyrażeniem", mel("limUpp", me(mr("="))+mel("lim", mr("def"))), `\overset{def}{=}`},
		{"akcent domyślny", mel("acc", me(mr("x"))), `\hat{x}`},
		{"akcent szeroki", mel("acc", mel("accPr", `<m:chr m:val="̃"/>`)+me(mr("ab"))), `\widetilde{ab}`},
		{"wektor", mel("acc", mel("accPr", `<m:chr m:val="⃗"/>`)+me(mr("v"))), `\vec{v}`},
		{"akcent bez polecenia", mel("acc", mel("accPr", `<m:chr m:val="⃰"/>`)+me(mr("v"))), `\overset{\text{⃰}}{v}`},
		{"kreska nad", mel("bar", mel("barPr", `<m:pos m:val="top"/>`)+me(mr("AB"))), `\overline{AB}`},
		{"kreska pod", mel("bar", me(mr("AB"))), `\underline{AB}`},
		{"klamra pod spodem", mel("groupChr", me(mr("a+b"))), `\underbrace{a+b}`},
		{"klamra z podpisem", mel("limLow", me(mel("groupChr", me(mr("a+b"))))+mel("lim", mr("c"))), `\underbrace{a+b}_{c}`},
		{"strzałka nad", mel("groupChr", mel("groupChrPr", `<m:chr m:val="→"/><m:pos m:val="top"/>`)+me(mr("AB"))), `\overrightarrow{AB}`},
		{"znak nad bez polecenia", mel("groupChr", mel("groupChrPr", `<m:chr m:val="⇒"/><m:pos m:val="top"/>`)+me(mr("AB"))), `\overset{\Rightarrow}{AB}`},
		{"układ równań wyrównany", mel("eqArr", mel("eqArrPr", "")+me(mr("x&amp;=1"))+me(mr("y&amp;=2 "))), `\begin{aligned} x&=1 \\ y&=2 \end{aligned}`},
		{"układ równań", delim(`<m:begChr m:val="{"/><m:endChr m:val=""/>`, mel("eqArr", me(mr("a"))+me(mr("b")))), `\left\{\begin{gathered} a \\ b \end{gathered}\right.`},
		{"pudełko", mel("box", mel("boxPr", `<m:opEmu m:val="1"/>`)+me(mr("=="))), `{==}`},
		{"ramka", mel("borderBox", me(mr("a"))), `\boxed{a}`},
		{"skreślenie", mel("borderBox", mel("borderBoxPr", `<m:hideTop/><m:hideBot/><m:hideLeft/><m:hideRight/><m:strikeBLTR/>`)+me(mr("a"))), `\cancel{a}`},
		{"ramka niepełna", mel("borderBox", mel("borderBoxPr", `<m:hideTop m:val="1"/><m:strikeH m:val="0"/>`)+me(mr("a"))), `\boxed{a} // borderBox hideTop`},
		{"miejsce bez znaku", mel("phant", mel("phantPr", `<m:show m:val="0"/>`)+me(mr("a"))), `\phantom{a}`},
		{"wysokość bez znaku", mel("phant", mel("phantPr", `<m:show m:val="0"/><m:zeroWid/>`)+me(mr("a"))), `\vphantom{a}`},
		{"szerokość bez znaku", mel("phant", mel("phantPr", `<m:show m:val="off"/><m:zeroAsc/><m:zeroDesc/>`)+me(mr("a"))), `\hphantom{a}`},
		{"znak bez wysokości", mel("phant", mel("phantPr", `<m:zeroAsc/>`)+me(mr("a"))), `{a}`},
	} {
		m, got, losses := mathOf(t, mel("oMath", c.xml))
		if got != c.want || m.Nodes == nil || strings.Contains(losses, "math") {
			t.Errorf("%s:\n jest  %s\n chcę  %s\n straty %s", c.name, got, c.want, losses)
		}
	}
}

// TestMathText: znaki wzoru dostają polecenia, kroje i odstępy; zwykły tekst idzie do \text; zapis nie ma znaku
// "|" ani "<" przed literą.
// REQ: OBJ-022 OBJ-023
func TestMathText(t *testing.T) {
	for _, c := range []struct{ name, xml, want string }{
		{"litery greckie i relacje", mr("α≤β→γ"), `\alpha\leq\beta\rightarrow\gamma`},
		{"polecenie przed literą", mr("πr") + mr("x"), `\pi rx`},
		{"znaki ze znaczeniem", mr(`a_b{c}$%#&amp;\~^`), "a\\_b\\{c\\}\\$\\%\\#\\&\\backslash\\sim\\text{^}"},
		{"kreska pionowa i mniejszość", mr("a|b&lt;c>d"), `a\vert b< c>d`},
		{"odstępy", mr("a b\u00A0c\u2009d\u2003e"), `a\ b~c\,d\quad e`},
		{"odstępy na brzegach", mr(" a ") + mr(" "), `a`},
		{"znaki niewidoczne", mr("f\u2061(x)\u200B"), `f(x)`},
		{"minus, kropka, primy, stopień", mr("a−b·c′″30°"), `a-b\cdot c'''30{}^{\circ}`},
		{"litery i znaki bez polecenia", mr("ąж½€"), `ąж\text{½}\text{€}`},
		{"prosty", mstyled(`<m:sty m:val="p"/>`, "mol") + mstyled(`<m:sty m:val="p"/>`, "+1"), `\mathrm{mol}+1`},
		{"pogrubiony", mstyled(`<m:sty m:val="b"/>`, "A") + mstyled(`<m:sty m:val="bi"/>`, "x"), `\mathbf{A}\boldsymbol{x}`},
		{"alfabety", mstyled(`<m:scr m:val="double-struck"/><m:sty m:val="p"/>`, "R") + mstyled(`<m:scr m:val="script"/>`, "L") +
			mstyled(`<m:scr m:val="fraktur"/>`, "g") + mstyled(`<m:scr m:val="sans-serif"/>`, "s") + mstyled(`<m:scr m:val="monospace"/>`, "m") +
			mstyled(`<m:scr m:val="roman"/>`, "r"), `\mathbb{R}\mathcal{L}\mathfrak{g}\mathsf{s}\mathtt{m}r`},
		{"zwykły tekst", mstyled(`<m:nor/>`, "dla x_1 &amp; {y} &lt;b> a|b \\ ~") + mr("x"), `\text{dla x\_1 \& \{y\} }< \text{b> a}\vert\text{b }\backslash\text{ }\sim x`},
		{"tekst pogrubiony", mstyled(`<m:nor/><m:sty m:val="b"/>`, "A"), `\textbf{A}`},
		{"przebieg zwykły we wzorze", `<w:r><w:t>gdzie</w:t></w:r>` + mr("x") + `<m:r><w:rPr><w:b/></w:rPr><w:sym w:font="Symbol" w:char="F070"/></m:r>`, `\text{gdzie}x\pi`},
		{"zmiany śledzone", mr("a") + `<w:del w:id="1" w:author="x">` + mr("b") + `</w:del><w:ins w:id="2" w:author="x">` + mr("c") + `</w:ins>` +
			`<m:r><w:rPr><w:del w:id="3" w:author="x"/></w:rPr><m:t>d</m:t></m:r><w:bookmarkStart w:id="4" w:name="z"/><w:bookmarkEnd w:id="4"/>`, `ac`},
		{"wzór we wzorze", mel("oMath", mr("a")) + mr("b"), `ab`},
	} {
		m, got, losses := mathOf(t, mel("oMath", c.xml))
		if got != c.want || m.Nodes == nil && c.want != "" || strings.Contains(losses, "math") {
			t.Errorf("%s:\n jest  %s\n chcę  %s\n straty %s", c.name, got, c.want, losses)
		}
		if strings.Contains(got, "|") || regexp.MustCompile(`<[A-Za-z/!?]`).MatchString(got) {
			t.Errorf("%s: zapis ma znak, który psuje Markdown: %s", c.name, got)
		}
	}
}

// TestMathLines: akapit wzorów z kilkoma wzorami daje wiersze; wzór dodany zmianą śledzoną zostaje, usunięty znika.
// REQ: OBJ-022
func TestMathLines(t *testing.T) {
	m, got, losses := mathOf(t, mel("oMathPara", mel("oMathParaPr", `<m:jc m:val="left"/>`)+mel("oMath", mr("a=1"))+`<w:r><w:br/></w:r>`+
		`<w:ins w:id="1" w:author="x">`+mel("oMath", mr("b=2"))+`</w:ins><w:del w:id="2" w:author="x">`+mel("oMath", mr("c=3"))+`</w:del>`))
	if want := `\begin{gathered} a=1 \\ b=2 \end{gathered}`; got != want || !m.Display || strings.Contains(losses, "math") {
		t.Errorf("jest %s, chcę %s; straty %s", got, want, losses)
	}
	if m.Text != "a=1b=2" {
		t.Errorf("znaki wzoru: %q", m.Text)
	}
}

// TestMathUnknown: element, którego czytnik nie zna, odbiera wzorowi drzewo i jest zgłaszany z nazwą; znaki zostają.
// REQ: OBJ-018
func TestMathUnknown(t *testing.T) {
	for _, c := range []struct{ xml, detail string }{
		{mr("a") + `<m:nowy><m:e>` + mr("b") + `</m:e></m:nowy>`, "m:oMath: m:nowy"},
		{mel("f", mel("num", mr("a"))+mel("licznik", mr("b"))), "m:oMath: m:licznik"},
		{`<m:r><m:t>a</m:t><w:footnoteReference w:id="1"/></m:r>`, "m:oMath: w:footnoteReference"},
		{mr("a") + `<w:drawing/>`, "m:oMath: w:drawing"},
		{mr("a") + mel("sub", mr("b")), "m:oMath: m:sub"},
	} {
		m, tex, losses := mathOf(t, mel("oMath", c.xml))
		if m.Nodes != nil || tex != "" || !strings.Contains(losses, "math-dropped "+c.detail) || !strings.HasPrefix(m.Text, "a") {
			t.Errorf("%s: drzewo %v, zapis %q, znaki %q, straty %s", c.detail, m.Nodes, tex, m.Text, losses)
		}
	}
}

// mathElementKinds przypisuje każdemu elementowi schematu Office Math jego rolę: "structure" to element budowy
// wzoru, "argument" to miejsce na treść wewnątrz elementu budowy, "property" to opis wyglądu albo wartość
// czytana z elementu właściwości, "settings" to ustawienia dokumentu poza treścią.
var mathElementKinds = map[string]string{
	"oMath": "structure", "oMathPara": "structure", "r": "structure", "acc": "structure", "bar": "structure",
	"borderBox": "structure", "box": "structure", "d": "structure", "eqArr": "structure", "f": "structure",
	"func": "structure", "groupChr": "structure", "limLow": "structure", "limUpp": "structure", "m": "structure",
	"nary": "structure", "phant": "structure", "rad": "structure", "sPre": "structure", "sSub": "structure",
	"sSubSup": "structure", "sSup": "structure",
	"e": "argument", "num": "argument", "den": "argument", "sub": "argument", "sup": "argument", "deg": "argument",
	"lim": "argument", "fName": "argument", "mr": "argument", "t": "argument",
	"accPr": "property", "aln": "property", "alnScr": "property", "argPr": "property", "argSz": "property",
	"barPr": "property", "baseJc": "property", "begChr": "property", "borderBoxPr": "property", "boxPr": "property",
	"brk": "property", "cGp": "property", "cGpRule": "property", "chr": "property", "count": "property",
	"cSp": "property", "ctrlPr": "property", "dPr": "property", "degHide": "property", "diff": "property",
	"endChr": "property", "eqArrPr": "property", "fPr": "property", "funcPr": "property", "groupChrPr": "property",
	"grow": "property", "hideBot": "property", "hideLeft": "property", "hideRight": "property", "hideTop": "property",
	"jc": "property", "limLoc": "property", "limLowPr": "property", "limUppPr": "property", "lit": "property",
	"maxDist": "property", "mc": "property", "mcJc": "property", "mcPr": "property", "mcs": "property",
	"mPr": "property", "naryPr": "property", "noBreak": "property", "nor": "property", "objDist": "property",
	"oMathParaPr": "property", "opEmu": "property", "phantPr": "property", "plcHide": "property", "pos": "property",
	"radPr": "property", "rPr": "property", "rSp": "property", "rSpRule": "property", "scr": "property",
	"sepChr": "property", "show": "property", "shp": "property", "sPrePr": "property", "sSubPr": "property",
	"sSubSupPr": "property", "sSupPr": "property", "strikeBLTR": "property", "strikeH": "property",
	"strikeTLBR": "property", "strikeV": "property", "sty": "property", "subHide": "property", "supHide": "property",
	"transp": "property", "type": "property", "vertJc": "property", "zeroAsc": "property", "zeroDesc": "property",
	"zeroWid": "property",
	"mathPr":  "settings", "mathFont": "settings", "brkBin": "settings", "brkBinSub": "settings", "defJc": "settings",
	"dispDef": "settings", "interSp": "settings", "intLim": "settings", "intraSp": "settings", "lMargin": "settings",
	"naryLim": "settings", "postSp": "settings", "preSp": "settings", "rMargin": "settings", "smallFrac": "settings",
	"wrapIndent": "settings", "wrapRight": "settings",
}

// TestMathElements: każdy element schematu Office Math ma rolę, a czytnik zachowuje się zgodnie z nią: element
// budowy jest przyjmowany jako treść wzoru, a argument postawiony poza swoim elementem odbiera wzorowi drzewo.
// Gdy schematy są pobrane (tools/fetch), lista elementów jest porównana ze schematem.
// REQ: OBJ-022 EVD-002
func TestMathElements(t *testing.T) {
	if b, err := os.ReadFile("../testdata/fetched/ecma-376-4-xsd/shared-math.xsd"); err == nil {
		inSchema := map[string]bool{}
		for _, m := range regexp.MustCompile(`<xsd:element name="([A-Za-z]+)"`).FindAllStringSubmatch(string(b), -1) {
			inSchema[m[1]] = true
			if mathElementKinds[m[1]] == "" {
				t.Errorf("element m:%s jest w schemacie, a nie ma roli", m[1])
			}
		}
		for name := range mathElementKinds {
			if !inSchema[name] {
				t.Errorf("element m:%s ma rolę, a nie ma go w schemacie", name)
			}
		}
	} else {
		t.Log("brak pobranych schematów: lista elementów nie jest porównana ze schematem")
	}
	names := make([]string, 0, len(mathElementKinds))
	for name := range mathElementKinds {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		kind := mathElementKinds[name]
		if kind == "settings" || name == "oMathPara" {
			continue
		}
		m, _, _ := mathOf(t, mel("oMath", mr("a")+`<m:`+name+`/>`))
		accepted := m.Nodes != nil
		if want := kind == "structure" || mathProps[name]; accepted != want {
			t.Errorf("m:%s (%s) jako treść wzoru: przyjęty %v, oczekiwane %v", name, kind, accepted, want)
		}
	}
}
