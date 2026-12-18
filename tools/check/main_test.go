package main

import (
	"strings"
	"testing"
)

// TestCheck sprawdza każdy kod znaleziska na najmniejszym przykładzie oraz to, że zwykły dokument (nagłówek, lista,
// tabela GFM, obraz względny, odnośnik https) nie daje znalezisk.
func TestCheck(t *testing.T) {
	cases := []struct {
		name, src string
		want      []string
	}{
		{"clean", "# Procedura\n\nTekst z [odnośnikiem](https://example.org) i ![rysunkiem](assets/a.png).\n\n" +
			"1. raz\n2. dwa\n\n| a | b |\n|---|---|\n| 1 | 2 |\n", nil},
		{"html block", "<div>x</div>\n", []string{"1:1: raw-html"}},
		{"html inline", "tekst <b>gruby</b>\n", []string{"1:7: raw-html", "1:15: raw-html"}},
		{"script scheme", "[x](javascript:alert(1))\n", []string{"1:1: scheme-not-allowed"}},
		{"file scheme in image", "![x](file:///etc/passwd)\n", []string{"1:1: scheme-not-allowed"}},
		{"escaped html is text", "\\<div\\>\n", nil},
		{"math", "Wzór $\\frac{a}{b}$ i $$x^{2}$$.\n\n```math\n\\begin{aligned} a &= 1 \\\\\nb &= 2 \\end{aligned}\n```\n", nil},
		{"math rejected", "<i>x</i> i $\\R$ oraz\n\n```math\n\\frac{a}\n```\n", []string{"1:1: raw-html", "1:5: raw-html", "1:12: math-rejected", "3:1: math-rejected"}},
		{"dollars are not math", "Cena \\$5 i \\$10, kod `$x$`, kwota $5 i $10.\n", nil},
	}
	for _, c := range cases {
		got := check([]byte(c.src))
		if len(got) != len(c.want) {
			t.Errorf("%s: %d znalezisk zamiast %d: %v", c.name, len(got), len(c.want), got)
			continue
		}
		for i, f := range got {
			if !strings.HasPrefix(f.String(), c.want[i]) {
				t.Errorf("%s: %q, oczekiwane %q…", c.name, f, c.want[i])
			}
		}
	}
}

func TestScheme(t *testing.T) {
	for dest, want := range map[string]string{
		"https://example.org": "https", "MAILTO:a@example.org": "mailto", "assets/a.png": "", "#kotwica": "",
		"a/b:c": "", ":x": "", "1a:x": "", "x+y.z-1:rest": "x+y.z-1",
	} {
		if got := scheme(dest); got != want {
			t.Errorf("scheme(%q) = %q, oczekiwane %q", dest, got, want)
		}
	}
}
