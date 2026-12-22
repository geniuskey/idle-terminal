package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

func runeW(r rune) int {
	switch {
	case r == 0 || r == 0x200d || (r >= 0xfe00 && r <= 0xfe0f):
		return 0
	case r < 0x1100:
		return 1
	case r <= 0x115f, r >= 0x2e80 && r <= 0xa4cf, r >= 0xac00 && r <= 0xd7a3,
		r >= 0xf900 && r <= 0xfaff, r >= 0xfe30 && r <= 0xfe6f, r >= 0xff00 && r <= 0xff60,
		r >= 0xffe0 && r <= 0xffe6, r >= 0x1f300 && r <= 0x1faff:
		return 2
	}
	return 1
}

func strW(s string) int {
	n := 0
	for _, r := range s {
		n += runeW(r)
	}
	return n
}

// cut shortens s to at most w columns.
func cut(s string, w int) string {
	if strW(s) <= w {
		return s
	}
	if w <= 0 {
		return ""
	}
	n := 0
	for i, r := range s {
		if n+runeW(r) > w-1 {
			return s[:i] + "…"
		}
		n += runeW(r)
	}
	return s
}

func pad(s string, w int) string {
	s = cut(s, w)
	return s + strings.Repeat(" ", max(0, w-strW(s)))
}

type Span struct {
	T string
	S Style
}

type Line struct {
	S      []Span
	Bg     Color
	BgFrom int
}

func ln(s ...Span) Line                     { return Line{S: s} }
func sp(t string, s Style) Span             { return Span{t, s} }
func (l Line) with(bg Color, from int) Line { l.Bg, l.BgFrom = bg, from; return l }

// wrap breaks spans into lines of width w; the first line starts with p1, the others with p2.
func wrap(p1, p2 Span, body []Span, w int) []Line {
	avail := max(4, w-strW(p1.T))
	type ch struct {
		r rune
		s Style
	}
	var all []ch
	for _, s := range body {
		for _, r := range s.T {
			all = append(all, ch{r, s.S})
		}
	}
	var out []Line
	emit := func(cs []ch) {
		p := p2
		if len(out) == 0 {
			p = p1
		}
		l := Line{S: []Span{p}}
		var sb strings.Builder
		for i, c := range cs {
			sb.WriteRune(c.r)
			if i+1 == len(cs) || cs[i+1].s != c.s {
				l.S = append(l.S, Span{sb.String(), c.s})
				sb.Reset()
			}
		}
		out = append(out, l)
	}
	for start := 0; start < len(all); {
		n, brk, i := 0, -1, start
		for ; i < len(all); i++ {
			if all[i].r == '\n' {
				break
			}
			if n+runeW(all[i].r) > avail {
				break
			}
			if all[i].r == ' ' {
				brk = i
			}
			n += runeW(all[i].r)
		}
		switch {
		case i == len(all):
			emit(all[start:])
			start = i
		case all[i].r == '\n' || all[i].r == ' ':
			emit(all[start:i])
			start = i + 1
		case brk > start:
			emit(all[start:brk])
			start = brk + 1
		default:
			i = max(i, start+1)
			emit(all[start:i])
			start = i
		}
	}
	if len(out) == 0 {
		emit(nil)
	}
	return out
}

// ---------------------------------------------------------------- random helpers

func pick[T any](a []T) T       { return a[rand.IntN(len(a))] }
func ri(lo, hi int) int         { return lo + rand.IntN(max(1, hi-lo+1)) }
func rf(lo, hi float64) float64 { return lo + rand.Float64()*(hi-lo) }
func chance(p float64) bool     { return rand.Float64() < p }

func hexs(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = "0123456789abcdef"[rand.IntN(16)]
	}
	return string(b)
}

func human(v float64) string {
	for _, u := range []struct {
		d float64
		s string
	}{{1e15, "P"}, {1e12, "T"}, {1e9, "B"}, {1e6, "M"}, {1e3, "k"}} {
		if v >= u.d {
			return fmt.Sprintf("%.1f%s", v/u.d, u.s)
		}
	}
	return fmt.Sprintf("%.0f", v)
}

func comma(v int64) string {
	s := fmt.Sprint(v)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func dur(sec float64) string {
	s := int(sec)
	switch {
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm %02ds", s/60, s%60)
	case s < 86400:
		return fmt.Sprintf("%dh %02dm", s/3600, s/60%60)
	}
	return fmt.Sprintf("%dd %02dh", s/86400, s/3600%24)
}

func bar(p float64, w int) (string, string) {
	n := clamp(int(p*float64(w)+.5), 0, w)
	return strings.Repeat("█", n), strings.Repeat("░", w-n)
}
