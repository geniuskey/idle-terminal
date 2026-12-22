package main

import (
	"bytes"
	"strconv"
	"unicode/utf8"
)

// Color: 0 means "terminal default" (or "inherit" for backgrounds); otherwise bit 24 is set.
type Color uint32

func rgb(r, g, b int) Color {
	return Color(1<<24 | clamp(r, 0, 255)<<16 | clamp(g, 0, 255)<<8 | clamp(b, 0, 255))
}
func hex(v uint32) Color { return Color(1<<24 | v) }
func (c Color) parts() (int, int, int) {
	return int(c >> 16 & 255), int(c >> 8 & 255), int(c & 255)
}

func mix(a, b Color, t float64) Color {
	t = min(1, max(0, t))
	r1, g1, b1 := a.parts()
	r2, g2, b2 := b.parts()
	f := func(x, y int) int { return x + int(float64(y-x)*t) }
	return rgb(f(r1, r2), f(g1, g2), f(b1, b2))
}

const (
	Bold uint8 = 1 << iota
	Dim
	Italic
	Under
	Rev
)

type Style struct {
	Fg, Bg Color
	At     uint8
}

func fg(c Color) Style           { return Style{Fg: c} }
func (s Style) bold() Style      { s.At |= Bold; return s }
func (s Style) dim() Style       { s.At |= Dim; return s }
func (s Style) italic() Style    { s.At |= Italic; return s }
func (s Style) bg(c Color) Style { s.Bg = c; return s }

// Cell with R == 0 is the right half of a wide character.
type Cell struct {
	R rune
	S Style
}

type Buf struct {
	W, H int
	C    []Cell
}

func newBuf(w, h int) *Buf {
	b := &Buf{W: w, H: h, C: make([]Cell, w*h)}
	b.clear()
	return b
}

func (b *Buf) clear() {
	for i := range b.C {
		b.C[i] = Cell{R: ' '}
	}
}

func (b *Buf) view() View { return View{b, 0, 0, b.W, b.H} }

// View is a clipped rectangle of a Buf.
type View struct {
	b          *Buf
	X, Y, W, H int
}

func (v View) Sub(x, y, w, h int) View {
	x, y = max(0, x), max(0, y)
	w, h = min(w, v.W-x), min(h, v.H-y)
	return View{v.b, v.X + x, v.Y + y, max(0, w), max(0, h)}
}

func (v View) Set(x, y int, r rune, s Style) int {
	w := runeW(r)
	if x < 0 || y < 0 || y >= v.H || x+w > v.W || w == 0 {
		return w
	}
	row := v.b.C[(v.Y+y)*v.b.W : (v.Y+y+1)*v.b.W]
	i := v.X + x
	put := func(i int, r rune) {
		if row[i].R == 0 && i > 0 && r != 0 { // overwriting a right half
			row[i-1].R = ' '
		}
		if runeW(row[i].R) == 2 && i+1 < len(row) && row[i+1].R == 0 {
			row[i+1].R = ' '
		}
		st := s
		if st.Bg == 0 {
			st.Bg = row[i].S.Bg
		}
		row[i] = Cell{r, st}
	}
	put(i, r)
	if w == 2 {
		if row[i+1].R != 0 && runeW(row[i+1].R) == 2 && i+2 < len(row) {
			row[i+2].R = ' '
		}
		bg := row[i].S
		row[i+1] = Cell{0, bg}
	}
	return w
}

// Text draws s and returns the x after it.
func (v View) Text(x, y int, s string, st Style) int {
	for _, r := range s {
		if x >= v.W {
			break
		}
		x += v.Set(x, y, r, st)
	}
	return x
}

func (v View) Right(y int, s string, st Style) { v.Text(v.W-strW(s), y, s, st) }
func (v View) Center(y int, s string, st Style) {
	v.Text(max(0, (v.W-strW(s))/2), y, s, st)
}

func (v View) Fill(c Color) {
	for y := 0; y < v.H; y++ {
		for x := 0; x < v.W; x++ {
			v.Set(x, y, ' ', Style{Bg: c})
		}
	}
}

func (v View) HLine(y int, r rune, st Style) {
	for x := 0; x < v.W; x++ {
		v.Set(x, y, r, st)
	}
}

func (v View) VLine(x int, r rune, st Style) {
	for y := 0; y < v.H; y++ {
		v.Set(x, y, r, st)
	}
}

func (v View) Line(x, y int, l Line) {
	if l.Bg != 0 && y >= 0 && y < v.H {
		for i := max(0, x+l.BgFrom); i < v.W; i++ {
			v.Set(i, y, ' ', Style{Bg: l.Bg})
		}
	}
	for _, s := range l.S {
		x = v.Text(x, y, s.T, s.S)
	}
}

// Box draws a border with a title and returns the inside.
func (v View) Box(title string, border, ts Style, round bool) View {
	if v.W < 2 || v.H < 2 {
		return v.Sub(0, 0, 0, 0)
	}
	c := []rune("┌┐└┘")
	if round {
		c = []rune("╭╮╰╯")
	}
	for x := 1; x < v.W-1; x++ {
		v.Set(x, 0, '─', border)
		v.Set(x, v.H-1, '─', border)
	}
	for y := 1; y < v.H-1; y++ {
		v.Set(0, y, '│', border)
		v.Set(v.W-1, y, '│', border)
	}
	v.Set(0, 0, c[0], border)
	v.Set(v.W-1, 0, c[1], border)
	v.Set(0, v.H-1, c[2], border)
	v.Set(v.W-1, v.H-1, c[3], border)
	if title != "" && v.W > 8 {
		v.Text(2, 0, " "+cut(title, v.W-6)+" ", ts)
	}
	return v.Sub(1, 1, v.W-2, v.H-2)
}

// ---------------------------------------------------------------- diff renderer

type Renderer struct {
	prev      *Buf
	out       bytes.Buffer
	truecolor bool
}

func (r *Renderer) color(c Color, base int) {
	R, G, B := c.parts()
	r.out.WriteByte(';')
	r.out.WriteString(strconv.Itoa(base + 8))
	if r.truecolor {
		r.out.WriteString(";2;")
		r.out.WriteString(strconv.Itoa(R))
		r.out.WriteByte(';')
		r.out.WriteString(strconv.Itoa(G))
		r.out.WriteByte(';')
		r.out.WriteString(strconv.Itoa(B))
		return
	}
	r.out.WriteString(";5;")
	r.out.WriteString(strconv.Itoa(to256(R, G, B)))
}

func to256(r, g, b int) int {
	hi, lo := max(r, g, b), min(r, g, b)
	if hi-lo < 14 {
		if hi < 4 {
			return 16
		}
		if hi > 243 {
			return 231
		}
		return clamp(232+((r+g+b)/3-3)/10, 232, 255)
	}
	q := func(v int) int {
		if v < 48 {
			return 0
		}
		if v < 115 {
			return 1
		}
		return (v - 35) / 40
	}
	return 16 + 36*q(r) + 6*q(g) + q(b)
}

func (r *Renderer) style(s Style) {
	r.out.WriteString("\x1b[0")
	for i, code := range []string{";1", ";2", ";3", ";4", ";7"} {
		if s.At&(1<<i) != 0 {
			r.out.WriteString(code)
		}
	}
	if s.Fg != 0 {
		r.color(s.Fg, 30)
	}
	if s.Bg != 0 {
		r.color(s.Bg, 40)
	}
	r.out.WriteByte('m')
}

// Frame returns the bytes that turn the previous frame into b (nil if nothing changed).
func (r *Renderer) Frame(b *Buf) []byte {
	r.out.Reset()
	r.out.WriteString("\x1b[?2026h")
	head := r.out.Len()
	full := r.prev == nil || r.prev.W != b.W || r.prev.H != b.H
	if full {
		r.out.WriteString("\x1b[0m\x1b[2J")
		r.prev = newBuf(b.W, b.H)
	}
	var cur Style
	styled := false
	for y := 0; y < b.H; y++ {
		cx := -1 // cursor column when known
		for x := 0; x < b.W; x++ {
			i := y*b.W + x
			c := b.C[i]
			if c.R == 0 {
				continue
			}
			wide := x+1 < b.W && b.C[i+1].R == 0
			if c == r.prev.C[i] && (!wide || r.prev.C[i+1].R == 0) {
				continue
			}
			if cx != x {
				r.out.WriteString("\x1b[")
				r.out.WriteString(strconv.Itoa(y + 1))
				r.out.WriteByte(';')
				r.out.WriteString(strconv.Itoa(x + 1))
				r.out.WriteByte('H')
			}
			if !styled || c.S != cur {
				r.style(c.S)
				cur, styled = c.S, true
			}
			var tmp [4]byte
			r.out.Write(tmp[:utf8.EncodeRune(tmp[:], c.R)])
			cx = x + 1
			// Terminals disagree about symbol widths, so re-anchor after them.
			if wide || (c.R >= 0x2190 && (c.R < 0x2500 || c.R > 0x259f) && (c.R < 0x2800 || c.R > 0x28ff)) {
				cx = -1
			}
		}
	}
	copy(r.prev.C, b.C)
	if r.out.Len() == head {
		return nil
	}
	r.out.WriteString("\x1b[0m\x1b[?2026l")
	return r.out.Bytes()
}
