package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

// Widget is a self-running side pane.
type Widget interface {
	Title() string
	Update(dt float64)
	Draw(v View)
}

// ---------------------------------------------------------------- braille canvas

type Braille struct {
	W, H int // in cells
	bits []uint8
	col  []Color
}

func newBraille(w, h int) *Braille {
	return &Braille{w, h, make([]uint8, w*h), make([]Color, w*h)}
}

var brBit = [4][2]uint8{{1, 8}, {2, 16}, {4, 32}, {64, 128}}

func (b *Braille) Dot(x, y int, c Color) {
	if x < 0 || y < 0 || x >= b.W*2 || y >= b.H*4 {
		return
	}
	i := y/4*b.W + x/2
	b.bits[i] |= brBit[y%4][x%2]
	b.col[i] = c
}

func (b *Braille) Draw(v View) {
	for i, m := range b.bits {
		if m != 0 {
			v.Set(i%b.W, i/b.W, rune(0x2800+int(m)), fg(b.col[i]))
		}
	}
}

// plot draws data as a filled or line chart.
func plot(v View, data []float64, lo, hi float64, c1, c2 Color, filled bool) {
	if v.W < 2 || v.H < 1 || len(data) == 0 {
		return
	}
	b := newBraille(v.W, v.H)
	n, H := v.W*2, v.H*4
	prev := -1
	for x := range n {
		i := len(data) - n + x
		if len(data) < n {
			i = x
			if i >= len(data) {
				break
			}
		}
		if i < 0 {
			continue
		}
		y := H - 1 - int((data[i]-lo)/max(1e-9, hi-lo)*float64(H-1))
		y = clamp(y, 0, H-1)
		from, to := y, y
		if filled {
			to = H - 1
		} else if prev >= 0 {
			from, to = min(y, prev), max(y, prev)
		}
		for k := from; k <= to; k++ {
			b.Dot(x, k, mix(c1, c2, float64(k)/float64(H)))
		}
		prev = y
	}
	b.Draw(v)
}

// ---------------------------------------------------------------- scrolling logs

// LogPane runs a generator that returns the next lines and the pause before them.
type LogPane struct {
	name string
	next func() ([]Line, float64)
	buf  []Line
	wait float64
}

func (l *LogPane) Title() string { return l.name }
func (l *LogPane) Update(dt float64) {
	l.wait -= dt
	for range 8 {
		if l.wait > 0 {
			break
		}
		ls, d := l.next()
		l.buf = append(l.buf, ls...)
		l.wait += max(.01, d)
	}
	if len(l.buf) > 400 {
		l.buf = append([]Line(nil), l.buf[200:]...)
	}
}

func (l *LogPane) Draw(v View) {
	from := max(0, len(l.buf)-v.H)
	for i, x := range l.buf[from:] {
		v.Line(0, i, x)
	}
}

func stamp() string { return time.Now().Format("15:04:05") }

func newBuildLog(world *World) Widget {
	p := &projects[rand.IntN(len(projects))]
	i, total := 0, ri(180, 900)
	return &LogPane{name: "build · " + p.Name, next: func() ([]Line, float64) {
		v := newVocab(p, pick(p.Nouns))
		if i == 0 {
			i++
			return []Line{ln(sp("$ ", fg(cGreen).bold()), sp(p.info().Build, fg(cWhite)))}, .8
		}
		if e := world.Ev; chance(e.bad(EvMerge) * .3) {
			return []Line{ln(sp("error", fg(cRed).bold()), sp(": merge conflict marker", fg(cWhite))), ln(sp("  --> "+pick(e.jobs).file+":"+fmt.Sprint(ri(4, 900)), fg(cBlue)))}, .3
		} else if e.at(EvRelease, 0) && chance(.2) {
			return []Line{ln(sp("Packaging ", fg(cPurple).bold()), sp(e.P.Name+" "+e.ver+" ", fg(cWhite)), sp(pick([]string{"linux/amd64", "linux/arm64", "darwin/arm64", "windows/amd64"}), fg(cDim)))}, .2
		}
		i += ri(1, 3)
		if i >= total {
			i, total = 0, ri(180, 900)
			t := rfs(8, 90)
			p = &projects[rand.IntN(len(projects))]
			return []Line{ln(sp("✓ build finished", fg(cGreen).bold()), sp(" in "+t+"s · "+rfs(2, 48)+" MB", fg(cDim))), {}}, 3
		}
		if chance(.03) {
			f := p.file(v.noun)
			return []Line{ln(sp("warning", fg(cYellow).bold()), sp(": unused variable `"+v.fill("$v")+"`", fg(cWhite))), ln(sp("  --> "+f+":"+fmt.Sprint(ri(4, 900)), fg(cBlue)))}, .2
		}
		return []Line{ln(sp(fmt.Sprintf("[%*d/%d] ", len(fmt.Sprint(total)), i, total), fg(cDim)), sp(pick([]string{"Compiling ", "Compiling ", "Linking   ", "Codegen   ", "Optimizing"}), fg(cGreen).bold()), sp(" "+p.file(v.noun), fg(cWhite)))}, rf(.02, .22)
	}}
}

func newTestLog(world *World) Widget {
	p := &projects[rand.IntN(len(projects))]
	first := true
	n, pass := 0, 0
	return &LogPane{name: "tests --watch", next: func() ([]Line, float64) {
		v := newVocab(p, pick(p.Nouns))
		if first {
			first = false
			n, pass = ri(20, 60), 0
			return []Line{ln(sp(" RERUN ", fg(hex(0x101010)).bg(cBlue).bold()), sp(" "+p.file(v.noun), fg(cWhite))), {}}, .6
		}
		if pass++; pass > n {
			first = true
			p = &projects[rand.IntN(len(projects))]
			return []Line{{}, ln(sp(" PASS ", fg(hex(0x101010)).bg(cGreen).bold()), sp(fmt.Sprintf(" %d passed", n*7), fg(cGreen)), sp(" in "+rfs(1, 14)+"s, watching for changes…", fg(cDim))), {}}, rf(3, 6)
		}
		if e := world.Ev; chance(e.bad(EvMerge) * .3) {
			return []Line{ln(sp(" ✗ ", fg(cRed)), sp(v.fill("$m keeps $O order"), fg(cRed)), sp(fmt.Sprintf("  broken by #%d", pick(e.jobs).pr), fg(cDim)))}, .3
		}
		if chance(.02) {
			return []Line{ln(sp(" ✗ ", fg(cRed)), sp(v.fill("$m handles empty $O"), fg(cRed))), ln(sp("   ↻ retry 1 ", fg(cYellow)), sp("passed", fg(cGreen)))}, .5
		}
		return []Line{ln(sp(" ✓ ", fg(cGreen)), sp(v.fill(pick([]string{"$m keeps $O order", "$N survives crash at step $n", "rejects malformed $O", "$m is idempotent", "handles $b concurrent $w ops", "round-trips $O"})), fg(cWhite)), sp(fmt.Sprintf(" %dms", ri(1, 240)), fg(cDim)))}, rf(.04, .35)
	}}
}

func newServerLog(world *World) Widget {
	p := &projects[rand.IntN(len(projects))]
	return &LogPane{name: "logs · prod/" + p.Name, next: func() ([]Line, float64) {
		v := newVocab(p, pick(p.Nouns))
		lat := ri(1, 90)
		code, c := 200, cGreen
		if chance(.12) {
			code, c = pick([]int{201, 204, 304}), cCyan
		} else if chance(.03) {
			code, c = pick([]int{429, 404, 503}), cYellow
		}
		bad := world.Ev.bad(EvOutage)
		if chance(bad * .75) {
			code, c, lat = pick([]int{500, 502, 503, 503, 504}), cRed, ri(900, 5000)
			if chance(.4) {
				return []Line{ln(sp(stamp(), fg(cFaint)), sp(" ERROR ", fg(cRed).bold()), sp(world.Ev.fill(pick([]string{"{fn}: pool exhausted (512/512)", "upstream {proj}: deadline exceeded after 5000ms", "{proj}: connection reset by peer", "circuit breaker open for {proj}", "retry budget spent calling {fn}"})), fg(hex(0xffb3bd))))}, rf(.02, .12)
			}
		} else if world.Ev.at(EvOutage, 3) && chance(.15) {
			return []Line{ln(sp(stamp(), fg(cFaint)), sp(" INFO ", fg(cGreen)), sp(world.Ev.fill(pick([]string{"{proj} {ver} ready, accepting traffic", "circuit breaker closed for {proj}", "replayed $b dropped requests"})), fg(cWhite)))}, .1
		}
		if chance(.12) {
			return []Line{ln(sp(stamp(), fg(cFaint)), sp(" INFO ", fg(cBlue)), sp(v.fill("$m flushed $b $w in $n ms"), fg(cDim)))}, .1
		}
		lc := cDim
		if lat > 70 {
			lc = cYellow
		}
		return []Line{ln(sp(stamp()+" ", fg(cFaint)), sp(pad(pick([]string{"GET", "GET", "POST", "PUT", "PATCH"}), 6), fg(cPurple)), sp(fmt.Sprint(code), fg(c)), sp(fmt.Sprintf(" %3dms ", lat), fg(lc)), sp(v.fill("/v2/$v/")+hexs(6), fg(cWhite)))}, rf(.02, .4) * (1 - bad*.7)
	}}
}

func newGitGraph(world *World) Widget {
	p := &projects[rand.IntN(len(projects))]
	cols := []Color{cRed, cGreen, cBlue, cYellow, cPurple, cCyan}
	open := []int{0}
	return &LogPane{name: "git log --graph", next: func() ([]Line, float64) {
		var o []Line
		at := rand.IntN(len(open))
		row := func(mark int, r string) (s []Span) {
			for i, c := range open {
				g := "│ "
				if i == mark {
					g = r
				}
				s = append(s, sp(g, fg(cols[c%len(cols)])))
			}
			return
		}
		v := newVocab(p, pick(p.Nouns))
		l := row(at, "● ")
		if e := world.Ev; e.at(EvMerge, 0) && chance(.7) {
			j := pick(e.jobs)
			if e.Phase < 2 {
				return []Line{{S: append(l, sp("CONFLICT ", fg(cRed).bold()), sp(fmt.Sprintf("#%d %s", j.pr, j.file), fg(cWhite)))}}, rf(.2, .7)
			}
			return []Line{{S: append(l, sp(hexs(7)+" ", fg(cYellow)), sp(fmt.Sprintf("Merge #%d ", j.pr), fg(cGreen).bold()), sp(j.name, fg(cWhite)))}}, rf(.15, .6)
		}
		l = append(l, sp(hexs(7)+" ", fg(cYellow)))
		if chance(.12) {
			l = append(l, sp("("+v.fill(pick([]string{"HEAD → main", "origin/main", "release/$n.0", "feat/$w", "fix/$w"}))+") ", fg(cGreen).bold()))
		}
		o = append(o, Line{S: append(l, sp(v.fill(pick(commitT)), fg(cWhite)))})
		if len(open) < 5 && chance(.35) {
			o = append(o, Line{S: append(row(-1, ""), sp("╲", fg(cDim)))})
			open = append(open, ri(0, 5))
		} else if len(open) > 1 && chance(.35) {
			o = append(o, Line{S: row(len(open)-1, "╱ ")})
			open = open[:len(open)-1]
		}
		return o, rf(.25, 1.3)
	}}
}

func newHexDump() Widget {
	addr := rand.IntN(1<<30) &^ 15
	return &LogPane{name: "firmware trace", next: func() ([]Line, float64) {
		l := []Span{sp(fmt.Sprintf("%08x  ", addr), fg(cBlue))}
		asc := ""
		for i := range 16 {
			b := rand.IntN(256)
			if chance(.3) {
				b = 0
			}
			c := cWhite
			if b == 0 {
				c = cFaint
			} else if b > 0x7f {
				c = cPurple
			}
			l = append(l, sp(fmt.Sprintf("%02x ", b), fg(c)))
			if i == 7 {
				l = append(l, sp(" ", Style{}))
			}
			if b > 32 && b < 127 {
				asc += string(rune(b))
			} else {
				asc += "·"
			}
		}
		addr += 16
		return []Line{{S: append(l, sp(" "+asc, fg(cGreen)))}}, rf(.05, .16)
	}}
}

// ---------------------------------------------------------------- htop

type Htop struct {
	cores []float64
	procs []proc
	t     float64
	mem   float64
	world *World
}
type proc struct {
	pid      int
	cpu, mem float64
	cmd      string
}

func newHtop(world *World) Widget {
	h := &Htop{mem: .6, world: world}
	for range 32 {
		h.cores = append(h.cores, rf(.2, .9))
	}
	for range 40 {
		p := &projects[rand.IntN(len(projects))]
		h.procs = append(h.procs, proc{ri(300, 99000), rf(0, 100), rf(.1, 9), pick([]string{"rustc --crate-name ", "clang++ -O3 ", "node vitest ", "claude --worktree ", "codex exec ", "python train.py ", "opencode run ", "verilator ", "agy "}) + p.Name})
	}
	return h
}
func (h *Htop) Title() string { return "htop" }
func (h *Htop) Update(dt float64) {
	h.t -= dt
	if h.t > 0 {
		return
	}
	h.t = .7
	push := h.world.Ev.bad(EvOutage) * .15
	if push == 0 && h.world.Ev.at(EvOutage, 3) {
		push = -.12
	}
	for i := range h.cores {
		h.cores[i] = min(1, max(.03, h.cores[i]+rf(-.22, .23)+push))
	}
	h.mem = min(.93, max(.4, h.mem+rf(-.02, .02)+push*.2))
	for i := range h.procs {
		h.procs[i].cpu = min(799, max(0, h.procs[i].cpu*rf(.8, 1.25)+rf(-3, 4)))
	}
	for i := 1; i < len(h.procs); i++ {
		for j := i; j > 0 && h.procs[j].cpu > h.procs[j-1].cpu; j-- {
			h.procs[j], h.procs[j-1] = h.procs[j-1], h.procs[j]
		}
	}
}
func meter(v View, x, y, w int, label string, p float64, val string) {
	x = v.Text(x, y, label+"[", fg(cCyan))
	n := w - len(label) - 2
	for i := range max(0, n) {
		r, c := ' ', cFaint
		if float64(i) < p*float64(n) {
			r, c = '|', mix(cGreen, cRed, float64(i)/float64(n)*1.2-.2)
		}
		if k := i - (n - len(val)); k >= 0 && k < len(val) {
			r, c = rune(val[k]), cDim
		}
		v.Set(x+i, y, r, fg(c))
	}
	v.Text(x+n, y, "]", fg(cCyan))
}
func (h *Htop) Draw(v View) {
	cols := clamp(v.W/24, 1, 4)
	rows := min(len(h.cores)/cols, max(1, v.H/2-1))
	cw := v.W / cols
	for i := range rows * cols {
		meter(v, i/rows*cw, i%rows, cw-1, fmt.Sprintf("%2d", i), h.cores[i], fmt.Sprintf("%.0f%%", h.cores[i]*100))
	}
	meter(v, 0, rows, v.W-1, "Mem", h.mem, fmt.Sprintf("%.0fG/512G", h.mem*512))
	hd := v.Sub(0, rows+1, v.W, 1)
	hd.Fill(hex(0x2f6f3e))
	hd.Text(0, 0, "  PID   CPU%  MEM%  COMMAND", fg(hex(0x0d0d0d)).bold())
	for i, p := range h.procs {
		if rows+2+i >= v.H {
			break
		}
		x := v.Text(0, rows+2+i, fmt.Sprintf("%5d  %5.1f  %4.1f  ", p.pid, p.cpu, p.mem), fg(cDim))
		v.Text(x, rows+2+i, p.cmd, fg(cWhite))
	}
}

// ---------------------------------------------------------------- training run

type Train struct {
	loss, acc []float64
	step      int
	k, t      float64
	name      string
	run       int
}

func newTrain() Widget {
	t := &Train{run: ri(100, 900)}
	t.reset()
	for range ri(60, 260) {
		t.tick()
	}
	return t
}
func (t *Train) reset() {
	t.run++
	t.loss, t.acc, t.step, t.k = nil, nil, 0, rf(.006, .014)
	t.name = pick([]string{"moe-47b", "edge-3b", "vision-xl", "reward-v7", "fold-2", "storm-1.3b", "draft-400m"})
}
func (t *Train) Title() string { return fmt.Sprintf("train · %s · run %d", t.name, t.run) }
func (t *Train) tick() {
	t.step++
	x := float64(t.step)
	t.loss = append(t.loss, 1.6+8.6*math.Exp(-x*t.k)+rf(-.18, .18)*(1+3*math.Exp(-x*t.k))+b2f(chance(.012))*rf(.5, 1.5))
	t.acc = append(t.acc, .91-.8*math.Exp(-x*t.k*.8)+rf(-.012, .012))
	if t.step > 900 {
		t.reset()
	}
}
func b2f(b bool) float64 { return float64(b2i(b)) }
func (t *Train) Update(dt float64) {
	t.t += dt
	for t.t > .16 {
		t.t -= .16
		t.tick()
	}
}
func (t *Train) Draw(v View) {
	if len(t.loss) == 0 {
		return
	}
	l, a := t.loss[len(t.loss)-1], t.acc[len(t.acc)-1]
	x := v.Text(0, 0, fmt.Sprintf("step %s ", comma(int64(t.step*50))), fg(cWhite).bold())
	x = v.Text(x, 0, fmt.Sprintf(" loss %.4f ", l), fg(cOrange))
	x = v.Text(x, 0, fmt.Sprintf(" eval %.1f%% ", a*100), fg(cGreen))
	v.Text(x, 0, fmt.Sprintf(" lr %.2e  %sk tok/s", 3e-4*math.Exp(-float64(t.step)*.002), rfs(910, 940)), fg(cDim))
	h := max(1, (v.H-3)*3/5)
	plot(v.Sub(0, 1, v.W, h), t.loss, 1, 11, hex(0xff8f5a), hex(0x8a4bff), false)
	plot(v.Sub(0, 1+h, v.W, v.H-h-2), t.acc, 0, 1, hex(0x4be09a), hex(0x164a5a), true)
	f, e := bar(float64(t.step)/900, max(4, v.W-14))
	x = v.Text(0, v.H-1, f, fg(cPurple))
	x = v.Text(x, v.H-1, e, fg(cFaint))
	v.Text(x+1, v.H-1, fmt.Sprintf("%.1f%%", float64(t.step)/9), fg(cDim))
}

// ---------------------------------------------------------------- editor

type Editor struct {
	p       *Project
	file    string
	lines   []string
	row     int
	col     int
	t, wait float64
}

func newEditor() Widget {
	e := &Editor{}
	e.open()
	for range ri(5, 25) {
		e.row++
		e.feed()
	}
	return e
}
func (e *Editor) open() {
	e.p = &projects[rand.IntN(len(projects))]
	e.file = e.p.file(pick(e.p.Nouns))
	e.lines, e.row, e.col = nil, 0, 0
	e.feed()
}
func (e *Editor) feed() {
	for len(e.lines) <= e.row {
		e.lines = append(e.lines, genFunc(newVocab(e.p, pick(e.p.Nouns)), ri(3, 7))...)
		e.lines = append(e.lines, "")
	}
}
func (e *Editor) Title() string { return "nvim " + e.file }
func (e *Editor) Update(dt float64) {
	e.t += dt
	if e.wait -= dt; e.wait > 0 {
		return
	}
	e.wait = 0
	e.col += 1 + int(dt*70*rand.Float64())
	if e.col >= len(e.lines[e.row]) {
		e.row++
		e.feed()
		l := e.lines[e.row]
		e.col = len(l) - len(strings.TrimLeft(l, " "))
		e.wait = rf(.03, .3)
		if chance(.05) {
			e.wait = rf(.8, 2)
		}
		if e.row > 400 {
			e.open()
		}
	}
}
func (e *Editor) Draw(v View) {
	h := v.H - 1
	top := max(0, e.row-h*3/4)
	for y := range h {
		i := top + y
		if i > e.row || i >= len(e.lines) {
			v.Text(0, y, "~", fg(cFaint))
			continue
		}
		s := e.lines[i]
		if i == e.row {
			v.Sub(0, y, v.W, 1).Fill(hex(0x24272f))
			s = s[:min(len(s), e.col)]
		}
		v.Text(0, y, fmt.Sprintf("%4d ", i+1), fg(map[bool]Color{true: cYellow, false: cFaint}[i == e.row]))
		v.Line(5, y, Line{S: highlight(s)})
		if i == e.row {
			x := 5 + strW(s)
			v.Set(x, y, ' ', Style{Bg: cWhite})
			if e.col > 6 && e.wait == 0 {
				v.Text(x+1, y, cut(e.lines[i][min(len(e.lines[i]), e.col):], 40), fg(cFaint).italic())
			}
		}
	}
	b := v.Sub(0, h, v.W, 1)
	b.Fill(hex(0x2c313c))
	x := b.Text(0, 0, " INSERT ", fg(hex(0x101418)).bg(cGreen).bold())
	pos := fmt.Sprintf(" %s  %d:%d ", e.p.info().Name, e.row+1, e.col)
	b.Text(x+1, 0, cut(e.file, v.W-x-1-len(pos)), fg(cWhite))
	b.Right(0, pos, fg(cDim))
}

// ---------------------------------------------------------------- wafer map

type Wafer struct {
	seed uint64
	n    float64
	lot  string
	bad  float64
}

func newWafer() Widget { w := &Wafer{}; w.next(); w.n = rf(0, .5); return w }
func (w *Wafer) next() {
	w.seed, w.n, w.lot, w.bad = rand.Uint64(), 0, fmt.Sprintf("LOT %s-W%02d", strings.ToUpper(hexs(5)), ri(1, 25)), rf(.02, .13)
}
func (w *Wafer) Title() string { return "wafer probe · " + w.lot }
func (w *Wafer) Update(dt float64) {
	if w.n += dt / 24; w.n > 1.15 {
		w.next()
	}
}
func (w *Wafer) Draw(v View) {
	h := v.H - 1
	d := min(h*2, v.W) // each die is two columns wide
	if d < 8 {
		return
	}
	rows, cols := d/2, d/2
	r := rand.New(rand.NewPCG(w.seed, 7))
	cx, cy, ring := r.Float64()*1.2-.6, r.Float64()*1.2-.6, r.Float64() < .4
	x0 := (v.W - cols*2) / 2
	total, done, good := 0, 0, 0
	lim := int(w.n * float64(rows*cols))
	for y := range rows {
		for x := range cols {
			fx, fy := (float64(x)+.5)/float64(cols)*2-1, (float64(y)+.5)/float64(rows)*2-1
			q := r.Float64()
			b := r.IntN(4)
			rr := fx*fx + fy*fy
			if rr > 1 {
				continue
			}
			total++
			if y*cols+x > lim {
				v.Text(x0+x*2, y, "▪", fg(hex(0x2b3240)))
				continue
			}
			done++
			p := w.bad + .75*math.Exp(-((fx-cx)*(fx-cx)+(fy-cy)*(fy-cy))*22)
			if ring && rr > .82 {
				p += .4
			}
			c := mix(hex(0x1f9d63), hex(0x5be38f), q)
			if q < p {
				c = []Color{hex(0xff4d5e), hex(0xff9f43), hex(0xfeca57), hex(0xa55eea)}[b]
			} else {
				good++
			}
			v.Text(x0+x*2, y, "■", fg(c))
		}
	}
	v.Center(h, fmt.Sprintf("probed %d/%d  yield %.1f%%", done, total, 100*float64(good)/float64(max(1, done))), fg(cWhite))
}

// ---------------------------------------------------------------- 3D

type Solid struct{ t, off float64 }

func newSolid() Widget { return &Solid{off: rf(0, 100)} }
func (s *Solid) Title() string {
	return "viewport · " + []string{"torus knot", "helix", "sphere field", "torus"}[s.kind()]
}
func (s *Solid) kind() int         { return int((s.t+s.off)/25) % 4 }
func (s *Solid) Update(dt float64) { s.t += dt }
func (s *Solid) Draw(v View) {
	if v.W < 4 || v.H < 3 {
		return
	}
	b := newBraille(v.W, v.H)
	z := make([]float64, v.W*2*v.H*4)
	sc := float64(min(v.W*2, v.H*4)) * .62
	sa, ca := math.Sincos(s.t * .5)
	sb, cb := math.Sincos(s.t * .31)
	dot := func(x, y, zz, hue float64) {
		x, zz = x*ca-zz*sa, x*sa+zz*ca
		y, zz = y*cb-zz*sb, y*sb+zz*cb
		d := 1 / (zz + 3.2)
		px, py := int(float64(v.W)+x*sc*d*2), int(float64(v.H*2)+y*sc*d*2)
		if px < 0 || py < 0 || px >= v.W*2 || py >= v.H*4 || z[py*v.W*2+px] > d {
			return
		}
		z[py*v.W*2+px] = d
		c := mix(hex(0x5b6cff), hex(0xff5fa2), .5+.5*math.Sin(hue+s.t))
		b.Dot(px, py, mix(hex(0x14161f), c, (1.5-zz)/2.2))
	}
	const N = 1500
	switch s.kind() {
	case 0:
		for i := range N * 2 {
			a := float64(i) / N * math.Pi * 2
			q := float64(i%9) / 9 * 2 * math.Pi
			r := .75 + .3*math.Cos(3*a) + .09*math.Cos(q)
			dot(r*math.Cos(2*a), r*math.Sin(2*a), .4*math.Sin(3*a)+.09*math.Sin(q), a*2)
		}
	case 1:
		for i := range N {
			y := float64(i)/N*2.6 - 1.3
			for k := range 2 {
				q := y*5 + float64(k)*math.Pi
				dot(.55*math.Cos(q), y, .55*math.Sin(q), float64(k)*2.5)
			}
			if i%60 < 2 {
				for j := -10; j <= 10; j++ {
					f := float64(j) / 10 * .55
					dot(f*math.Cos(y*5), y, f*math.Sin(y*5), 1.2)
				}
			}
		}
	case 2:
		for i := range N {
			y := 1 - 2*(float64(i)+.5)/N
			r := math.Sqrt(1 - y*y)
			q := float64(i) * 2.399963
			k := 1 + .12*math.Sin(6*y+s.t*2)*math.Cos(q*3)
			dot(r*math.Cos(q)*k, y*k, r*math.Sin(q)*k, y*3)
		}
	default:
		for i := range 60 {
			for j := range 26 {
				p, q := float64(i)/60*2*math.Pi, float64(j)/26*2*math.Pi
				r := .8 + .33*math.Cos(q)
				dot(r*math.Cos(p), r*math.Sin(p), .33*math.Sin(q), p)
			}
		}
	}
	b.Draw(v)
}

// ---------------------------------------------------------------- kubernetes rollout

type Pods struct {
	rows  []pod
	t     float64
	world *World
}
type pod struct {
	name string
	st   int
	age  float64
	re   int
}

var podSt = []string{"Pending", "ContainerCreating", "Running", "Running", "Terminating", "CrashLoopBackOff", "Error"}

func newPod() pod {
	return pod{name: projects[rand.IntN(len(projects))].Name + "-" + hexs(8) + "-" + hexs(5), re: rand.IntN(20) / 17}
}
func newPods(world *World) Widget {
	p := &Pods{world: world}
	for range 40 {
		x := newPod()
		x.st, x.age = 2, rf(20, 90000)
		p.rows = append(p.rows, x)
	}
	return p
}
func (p *Pods) Title() string { return "kubectl get pods -w" }
func (p *Pods) Update(dt float64) {
	for i := range p.rows {
		p.rows[i].age += dt
	}
	if p.t -= dt; p.t > 0 {
		return
	}
	p.t = rf(.15, .8)
	i := rand.IntN(len(p.rows))
	bad := p.world.Ev.bad(EvOutage)
	if sick := slices.IndexFunc(p.rows, func(r pod) bool { return r.st > 4 }); sick >= 0 && bad < .5 {
		i = sick // replace the crashed pods first
		p.t *= .3
	} else if chance(bad * .85) {
		p.rows[i].st = pick([]int{5, 5, 6})
		p.t *= .3
		return
	} else if p.world.Ev.at(EvRelease, 2) {
		p.t *= .2 // everything restarts on the new version
	}
	if r := &p.rows[i]; r.st >= 4 {
		*r = newPod()
	} else {
		r.st++
	}
}
func (p *Pods) Draw(v View) {
	w := clamp(v.W-34, 12, 44)
	v.Text(0, 0, pad("NAME", w)+" READY  STATUS             AGE", fg(cDim).bold())
	for i, r := range p.rows {
		c, rd := cGreen, "1/1"
		if r.st < 2 {
			c, rd = cYellow, "0/1"
		} else if r.st >= 4 {
			c = cRed
			if r.st > 4 {
				rd = "0/1"
			}
		}
		x := v.Text(0, i+1, pad(r.name, w), fg(cWhite))
		x = v.Text(x+1, i+1, rd+"    ", fg(cDim))
		x = v.Text(x, i+1, pad(podSt[r.st], 19), fg(c))
		v.Text(x, i+1, dur(r.age), fg(cDim))
	}
}

// ---------------------------------------------------------------- fuzzer

type Fuzz struct {
	cov             []float64
	execs, t, up    float64
	corpus, crashes int
	target          string
}

func newFuzz() Widget {
	p := &projects[rand.IntN(len(projects))]
	return &Fuzz{cov: []float64{.12}, target: newVocab(p, pick(p.Nouns)).fill("fuzz_$m"), corpus: ri(80, 900)}
}
func (f *Fuzz) Title() string { return "fuzz · " + f.target }
func (f *Fuzz) Update(dt float64) {
	f.up += dt
	f.execs += dt * rf(180000, 260000)
	if f.t += dt; f.t > .2 {
		f.t = 0
		c := f.cov[len(f.cov)-1]
		f.cov = append(f.cov, c+(.97-c)*rand.Float64()*.012)
		f.corpus += rand.IntN(3)
		if len(f.cov) > 900 {
			*f = *(newFuzz().(*Fuzz))
		}
	}
}
func (f *Fuzz) Draw(v View) {
	c := f.cov[len(f.cov)-1]
	rows := [][2]string{{"run time", dur(f.up)}, {"execs", human(f.execs) + "  (" + rfs(212, 219) + "k/s)"}, {"corpus", comma(int64(f.corpus))}, {"coverage", fmt.Sprintf("%.2f%%", c*100)}, {"unique crashes", "0"}}
	for i, r := range rows {
		v.Text(1, i, fmt.Sprintf("%15s : ", r[0]), fg(cDim))
		v.Text(19, i, r[1], fg(cWhite).bold())
	}
	plot(v.Sub(0, 6, v.W, v.H-6), f.cov, 0, 1, hex(0x5fe0ff), hex(0x2a2f7a), true)
}

// alone wraps widgets that do not care what happens around them.
func alone(f func() Widget) func(*World) Widget { return func(*World) Widget { return f() } }

var widgetNew = []func(*World) Widget{newBuildLog, newTestLog, newServerLog, newGitGraph, alone(newHexDump), newHtop, alone(newTrain), alone(newEditor), alone(newWafer), alone(newSolid), newPods, alone(newFuzz), alone(newEditor)}

// widgets returns n different panes.
func widgets(world *World, n int) []Widget {
	var o []Widget
	for i, k := range rand.Perm(len(widgetNew)) {
		if i >= n {
			break
		}
		w := widgetNew[k](world)
		for range 60 {
			w.Update(.25)
		}
		o = append(o, w)
	}
	return o
}
