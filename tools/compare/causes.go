package main

import (
	"regexp"
	"strings"
	"unicode"
)

// Przyczyny różnic tekstu, które da się rozpoznać po samych tekstach. Podział jest przybliżony: służy do opisu
// różnic w docs/differences.md, nie do liczenia udziałów.
const (
	causeSymbol     = "znak z czcionki symbolowej"
	causeCase       = "wielkość liter (wersaliki z atrybutu)"
	causeMath       = "wzór albo zapis LaTeX tylko po jednej stronie"
	causeHeading    = "pandoc: nagłówek głębszy niż 6 zostaje tekstem ze znakami #"
	causeEmphasis   = "pandoc: znaczniki wyróżnienia zostają tekstem"
	causeOther      = "inne znaki niż litery i cyfry (odstępy, interpunkcja, pola wyboru)"
	causeOnlyOurs   = "blok tylko w godocxgo"
	causeOnlyPandoc = "blok tylko w pandoc"
)

var causeOrder = []string{causeSymbol, causeCase, causeMath, causeHeading, causeEmphasis, causeOther, causeOnlyOurs, causeOnlyPandoc}

var (
	texMarkup   = regexp.MustCompile(`\\[a-zA-Z]+|\^\{|_\{|\$|` + formulaMark)
	deepHeading = regexp.MustCompile(`^#{7,}( |$)`)
)

// letters zostawia litery i cyfry, małymi literami.
func letters(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// hasSymbol: tekst ma znak z obszaru prywatnego (tekst w czcionce symbolowej) albo znak zastępczy (w:sym).
func hasSymbol(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return r >= 0xE000 && r <= 0xF8FF || r == 0xFFFD })
}

// causes dzieli różnice tekstu jednego dokumentu według przyczyn. Bloki bez pary między dwoma dopasowaniami
// łączy w pary, gdy mają te same litery i cyfry; para liczy się raz.
func causes(ds []difference, into map[string]int) {
	var ours, theirs []string
	flush := func() {
		used := make([]bool, len(theirs))
		for _, o := range ours {
			paired := false
			for k, t := range theirs {
				if used[k] || letters(o) != letters(t) {
					continue
				}
				used[k], paired = true, true
				switch {
				case hasSymbol(o):
					into[causeSymbol]++
				case deepHeading.MatchString(t):
					into[causeHeading]++
				case texMarkup.MatchString(t):
					into[causeMath]++
				case strings.EqualFold(o, t):
					into[causeCase]++
				case strings.Contains(t, "*") && !strings.Contains(o, "*"):
					into[causeEmphasis]++
				default:
					into[causeOther]++
				}
				break
			}
			switch {
			case paired:
			case hasSymbol(o):
				into[causeSymbol]++
			default:
				into[causeOnlyOurs]++
			}
		}
		for k, t := range theirs {
			switch {
			case used[k]:
			case texMarkup.MatchString(t):
				into[causeMath]++
			default:
				into[causeOnlyPandoc]++
			}
		}
		ours, theirs = nil, nil
	}
	for _, d := range ds {
		switch d.kind {
		case "only-ours":
			ours = append(ours, d.ours)
		case "only-pandoc":
			theirs = append(theirs, d.theirs)
		case "structure":
			flush() // dopasowana para zamyka grupę bloków bez pary
		}
	}
	flush()
}
