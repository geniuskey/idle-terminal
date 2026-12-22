package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

type Scene interface {
	Update(dt float64)
	Draw(v View)
	Project() *Project // where an event would strike
	Rally()            // puts agents on World.Ev
}

var levelNames = [2][5]string{
	{"솔로 에이전트", "멀티 에이전트", "HERDR 군단", "오케스트레이션", "특이점"},
	{"SOLO AGENT", "MULTI AGENT", "HERDR SWARM", "ORCHESTRATION", "SINGULARITY"},
}

func newScene(w *World, level int) Scene {
	switch level {
	case 1:
		a := newAgent(w)
		return &Solo{a}
	case 2:
		return newTmux(w)
	case 3:
		return newHerdr(w)
	case 4:
		return newOrch(w)
	}
	return newSing(w)
}

// ---------------------------------------------------------------- 1: solo

type Solo struct{ a *Agent }

func (s *Solo) Update(dt float64) { s.a.Update(dt) }
func (s *Solo) Draw(v View)       { s.a.Draw(v.Sub(1, 0, v.W-2, v.H)) }
func (s *Solo) Project() *Project { return s.a.P }
func (s *Solo) Rally()            { s.a.join(s.a.W.Ev) }

// ---------------------------------------------------------------- pane splitting

// Pane is an agent or a widget.
type Pane struct {
	A *Agent
	W Widget
}

func (p Pane) Update(dt float64) {
	if p.A != nil {
		p.A.Update(dt)
	} else {
		p.W.Update(dt)
	}
}
func (p Pane) Draw(v View) {
	if p.A != nil {
		p.A.Draw(v)
	} else {
		p.W.Draw(v)
	}
}
func (p Pane) Title() string {
	if p.A != nil {
		return skinCmd[p.A.Skin] + " · " + p.A.P.Name
	}
	return p.W.Title()
}

// split divides v into n rectangles, main pane first, adapting to its shape.
func split(v View, n int, variant int) []View {
	if n <= 1 {
		return []View{v}
	}
	if v.W < 90 { // too narrow for columns
		if v.H < 24 {
			return []View{v}
		}
		n = min(n, v.H/12)
		var o []View
		for i := range n {
			o = append(o, v.Sub(0, v.H*i/n, v.W, v.H*(i+1)/n-v.H*i/n))
		}
		return o
	}
	if variant == 1 && n >= 4 || n > 5 { // even grid
		cols := clamp(int(math.Ceil(math.Sqrt(float64(n)*float64(v.W)/float64(v.H)/2.6))), 1, max(1, v.W/44))
		rows := clamp((n+cols-1)/cols, 1, max(1, v.H/10))
		n = min(n, rows*cols)
		var o []View
		for i := range n {
			r, c := i/cols, i%cols
			k := cols
			if r == (n-1)/cols {
				k = n - r*cols
			}
			rr := (n + cols - 1) / cols
			o = append(o, v.Sub(v.W*c/k, v.H*r/rr, v.W*(c+1)/k-v.W*c/k, v.H*(r+1)/rr-v.H*r/rr))
		}
		return o
	}
	mw := v.W * 55 / 100
	o := []View{v.Sub(0, 0, mw, v.H)}
	rest := min(n-1, max(1, v.H/9))
	for i := range rest {
		o = append(o, v.Sub(mw, v.H*i/rest, v.W-mw, v.H*(i+1)/rest-v.H*i/rest))
	}
	return o
}

// ---------------------------------------------------------------- 2: tmux

type Tmux struct {
	w       *World
	panes   []Pane
	variant int
	focus   int
	t, fT   float64
}

func newTmux(w *World) Scene {
	s := &Tmux{w: w, variant: rand.IntN(2), fT: 9}
	sk := rand.Perm(4)
	n := ri(2, 3)
	for i := range n {
		a := newAgent(w, sk[i])
		a.warm(rf(5, 60))
		s.panes = append(s.panes, Pane{A: a})
	}
	for _, x := range widgets(w, ri(1, 3)) {
		s.panes = append(s.panes, Pane{W: x})
	}
	return s
}
func (s *Tmux) Update(dt float64) {
	s.t += dt
	for _, p := range s.panes {
		p.Update(dt)
	}
	if s.fT -= dt; s.fT < 0 {
		s.fT = rf(6, 16)
		s.focus = rand.IntN(len(s.panes))
	}
}
func (s *Tmux) Project() *Project { return s.panes[0].A.P }
func (s *Tmux) Rally() {
	for _, p := range s.panes {
		if p.A != nil {
			p.A.join(s.w.Ev)
		}
	}
}
func (s *Tmux) Draw(v View) {
	vs := split(v.Sub(0, 0, v.W, v.H-1), len(s.panes), s.variant)
	s.focus = min(s.focus, len(vs)-1)
	panes := s.panes
	if s.w.Ev != nil && len(vs) > 1 { // over the first widget
		i := slices.IndexFunc(panes, func(p Pane) bool { return p.A == nil })
		panes = slices.Clone(panes)
		panes[min(i, len(vs)-1)] = Pane{W: evPanel{s.w}}
	}
	for i, x := range vs {
		c, t := fg(cFaint), fg(cDim)
		if i == s.focus {
			c, t = fg(s.w.Ev.tint(cGreen)), fg(s.w.Ev.tint(cGreen)).bold()
		}
		panes[i].Draw(x.Box(panes[i].Title(), c, t, false))
	}
	b := v.Sub(0, v.H-1, v.W, 1)
	b.Fill(s.w.Ev.tint(hex(0x2f8f4e)))
	k := fg(hex(0x07140b))
	x := b.Text(0, 0, "[agents] ", k.bold())
	for i := range vs {
		p := panes[i]
		n := p.Title()
		if p.A != nil {
			n = skinCmd[p.A.Skin]
		}
		n = strings.Fields(n)[0]
		m := " "
		if i == s.focus {
			m = "*"
		}
		x = b.Text(x, 0, fmt.Sprintf("%d:%s%s ", i, n, m), k)
	}
	r := time.Now().Format(`"dev-01" 15:04 02-Jan-06 `)
	if x+len(r) < v.W {
		b.Right(0, r, k)
	}
}

// ---------------------------------------------------------------- 3: herdr

type Herdr struct {
	w      *World
	spaces []*hspace
	cur    int
	next   float64
	t      float64
}
type hspace struct {
	p     *Project
	panes []Pane
	tabs  []string
	tab   int
	vari  int
}

func newHerdr(w *World) Scene {
	s := &Herdr{w: w, next: rf(14, 26)}
	for _, i := range rand.Perm(len(projects))[:ri(6, 8)] {
		h := &hspace{p: &projects[i], tabs: []string{"1", "2", "3"}[:ri(1, 3)], vari: rand.IntN(2)}
		for range ri(1, 3) {
			h.panes = append(h.panes, Pane{A: newWorker(w, h.p)})
		}
		for _, x := range widgets(w, ri(0, 2)) {
			h.panes = append(h.panes, Pane{W: x})
		}
		s.spaces = append(s.spaces, h)
	}
	return s
}
func (s *Herdr) Project() *Project { // the busiest space
	best, most := s.spaces[0], 0
	for _, h := range s.spaces {
		n := 0
		for _, p := range h.panes {
			n += b2i(p.A != nil)
		}
		if n > most {
			best, most = h, n
		}
	}
	return best.p
}
func (s *Herdr) Rally() {
	e := s.w.Ev
	i := slices.IndexFunc(s.spaces, func(h *hspace) bool { return h.p == e.P })
	if i < 0 { // the event started in another scene
		i = 0
		s.spaces[0].p = e.P
		for _, p := range s.spaces[0].panes {
			if p.A != nil {
				p.A.P = e.P
			}
		}
	}
	s.cur, s.spaces[i].tab = i, 0
	for _, p := range s.spaces[i].panes {
		if p.A != nil {
			p.A.join(e)
		}
	}
}
func (s *Herdr) Update(dt float64) {
	s.t += dt
	for _, h := range s.spaces {
		for _, p := range h.panes {
			p.Update(dt)
		}
	}
	if s.w.Ev != nil {
		return // nobody looks away now
	}
	if s.next -= dt; s.next < 0 {
		s.next = rf(12, 30)
		// like a real operator, jump to whoever needs attention first
		n := (s.cur + ri(1, len(s.spaces)-1)) % len(s.spaces)
		for i, h := range s.spaces {
			for _, p := range h.panes {
				if i != s.cur && p.A != nil && p.A.Status == Blocked {
					n = i
				}
			}
		}
		s.cur = n
		s.spaces[n].tab = rand.IntN(len(s.spaces[n].tabs))
	}
}

var (
	hDim  = hex(0x6c7086)
	hText = hex(0xcdd6f4)
	hBlue = hex(0x89b4fa)
	hSel  = hex(0x1e1e2e)
)

func hGlyph(st Status, t float64) (string, Color) {
	switch st {
	case Working:
		return string(brSpin[int(t*10)%len(brSpin)]), hex(0xf9e2af)
	case Blocked:
		return "●", hex(0xf38ba8)
	case DoneSt:
		return "●", hex(0xa6e3a1)
	}
	return "○", hex(0xa6e3a1)
}

func (h *hspace) status() Status {
	best := Idle
	for _, p := range h.panes {
		if p.A == nil {
			continue
		}
		switch {
		case p.A.Status == Blocked:
			return Blocked
		case p.A.Status == Working:
			best = Working
		case p.A.Status == DoneSt && best == Idle:
			best = DoneSt
		}
	}
	return best
}

func (s *Herdr) Draw(v View) {
	sw := 26
	if v.W < 80 {
		sw = 0
	}
	h := s.spaces[s.cur]
	if sw > 0 {
		b := v.Sub(0, 0, sw, v.H)
		b.Sub(sw-1, 0, 1, v.H).VLine(0, '│', fg(hSel))
		b = b.Sub(0, 0, sw-1, v.H)
		b.Text(1, 0, "spaces", fg(hDim).bold())
		mid := min(v.H/2, len(s.spaces)*2+3)
		y := 2
		for i, x := range s.spaces {
			if y+1 >= mid-1 {
				break
			}
			if i == s.cur {
				b.Sub(0, y, b.W, 2).Fill(hSel)
			}
			g, c := hGlyph(x.status(), s.t+float64(i)*.3)
			b.Text(1, y, g, fg(c))
			nc := hText
			if s.w.Ev != nil && s.w.Ev.P == x.p {
				nc = s.w.Ev.phase().col
			}
			b.Text(3, y, cut(x.p.Name, b.W-4), fg(nc).bold())
			br := "main"
			if a := x.panes[0].A; a != nil {
				br = a.Branch
			}
			b.Text(3, y+1, cut(br, b.W-4), fg(hDim))
			y += 2
		}
		b.Text(1, mid-1, "new", fg(hDim))
		b.Right(mid-1, "menu", fg(hDim))
		b.Sub(0, mid, b.W, 1).HLine(0, '─', fg(hSel))
		b.Text(1, mid+1, "agents", fg(hDim).bold())
		b.Right(mid+1, "grouped", fg(hDim).bold())
		y = mid + 3
		for i, x := range s.spaces {
			for _, p := range x.panes {
				if p.A == nil || y+1 >= v.H-1 {
					continue
				}
				if i == s.cur {
					b.Sub(0, y, b.W, 2).Fill(hSel)
				}
				g, c := hGlyph(p.A.Status, s.t+float64(y)*.17)
				b.Text(1, y, g, fg(c))
				b.Text(3, y, cut(x.p.Name, b.W-4), fg(hex(0xa6adc8)).bold())
				b.Text(3, y+1, cut(skinCmd[p.A.Skin]+" · "+[]string{"working", "blocked", "done", "idle"}[p.A.Status], b.W-4), fg(hDim))
				y += 2
			}
		}
		b.Right(v.H-1, "«", fg(hDim))
	}
	m := v.Sub(sw, 0, v.W-sw, v.H)
	top := m.Sub(0, 0, m.W, 1)
	top.Fill(hex(0x181825))
	x := 0
	for i, t := range h.tabs {
		st := fg(hDim)
		if i == h.tab {
			st = fg(hex(0x181825)).bg(hBlue).bold()
		}
		x = top.Text(x, 0, "   "+t+"    ", st)
	}
	top.Text(x+1, 0, "+", fg(hDim))
	panes := h.panes
	if s.w.Ev != nil && s.w.Ev.P == h.p {
		panes = slices.Insert(slices.Clone(panes), 1, Pane{W: evPanel{s.w}})
	}
	vs := split(m.Sub(0, 1, m.W, m.H-1), len(panes), h.vari)
	for i, x := range vs {
		c := hDim
		if i == 0 {
			c = s.w.Ev.tint(hBlue)
		}
		panes[(i+h.tab)%len(panes)].Draw(x.Box("", fg(c), fg(c), false))
	}
}

// ---------------------------------------------------------------- mission DAG

type Node struct {
	name  string
	p     float64
	speed float64
	agent string
}
type Dag struct {
	waves [][]*Node
	p     *Project
	rest  float64
	n     int
	t     float64
}

func newDag() *Dag    { d := &Dag{n: ri(40, 400)}; d.reset(); return d }
func (d *Dag) reset() { d.start(&projects[rand.IntN(len(projects))]) }
func (d *Dag) start(p *Project) {
	d.n++
	d.p = p
	d.waves, d.rest = nil, 5
	acts := []string{"plan", "design", "impl", "impl", "refactor", "test", "bench", "fuzz", "review", "docs"}
	ids := 1
	add := func(names ...string) {
		var w []*Node
		for _, n := range names {
			w = append(w, &Node{name: n, speed: rf(.035, .11), agent: fmt.Sprintf("%s-%02d", pick(skinCmd), ids)})
			ids++
		}
		d.waves = append(d.waves, w)
	}
	noun := func() string { return strings.ReplaceAll(pick(d.p.Nouns), " ", "-") }
	add("spec:" + noun())
	for range ri(2, 3) {
		var ns []string
		for want := ri(3, 5); len(ns) < want; {
			if n := pick(acts[2:]) + ":" + noun(); !slices.Contains(ns, n) {
				ns = append(ns, n)
			}
		}
		add(ns...)
	}
	add("integrate", "e2e")
	add("ship v" + fmt.Sprintf("%d.%d.%d", ri(1, 9), ri(0, 40), ri(0, 20)))
}
func (d *Dag) Update(dt float64) (shipped bool) {
	d.t += dt
	for _, w := range d.waves {
		busy := false
		for _, n := range w {
			if n.p < 1 {
				n.p = min(1, n.p+n.speed*dt*rf(.2, 1.4))
				busy = true
			}
		}
		if busy {
			return false
		}
	}
	if d.rest -= dt; d.rest < 0 {
		d.reset()
		return true
	}
	return false
}
func (d *Dag) progress() float64 {
	s, n := 0.0, 0.0
	for _, w := range d.waves {
		for _, x := range w {
			s += x.p
			n++
		}
	}
	return s / n
}
func (d *Dag) Draw(v View) {
	k := len(d.waves)
	// drop finished waves on the left when there is no room
	from := 0
	fit := max(1, v.W/24)
	for k-from > fit && from < k-1 {
		done := true
		for _, n := range d.waves[from] {
			done = done && n.p >= 1
		}
		if !done && k-from <= fit+1 {
			break
		}
		if !done {
			break
		}
		from++
	}
	show := d.waves[from:]
	if len(show) > fit {
		show = show[:fit]
	}
	cw := v.W / len(show)
	mid := v.H / 2
	ys := func(w []*Node) []int {
		gap := clamp(v.H/len(w), 2, 4)
		o := make([]int, len(w))
		for i := range w {
			o[i] = mid - gap*(len(w)-1)/2 + i*gap - 1
		}
		return o
	}
	active := true
	for i, w := range show {
		x := i * cw
		pos := ys(w)
		all := true
		for j, n := range w {
			g, c := "○", cFaint
			if n.p >= 1 {
				g, c = "✔", cGreen
			} else if active {
				g, c = string(brSpin[int(d.t*10+float64(j)*3)%len(brSpin)]), cYellow
			}
			all = all && n.p >= 1
			nw := cw - 5
			v.Text(x+1, pos[j], g+" ", fg(c))
			tc := cWhite
			if c == cFaint {
				tc = cDim
			}
			v.Text(x+3, pos[j], cut(n.name, nw-2), fg(tc))
			f, e := bar(n.p, clamp(nw-7, 3, 24))
			xx := v.Text(x+3, pos[j]+1, f, fg(c))
			xx = v.Text(xx, pos[j]+1, e, fg(hex(0x2a2e38)))
			if c == cYellow {
				v.Text(xx+1, pos[j]+1, fmt.Sprintf("%2d%%", int(n.p*100)), fg(cDim))
			}
		}
		if i+1 < len(show) {
			nx := ys(show[i+1])
			tx := x + cw - 2
			st := fg(cFaint)
			if all {
				st = fg(cGreen)
			}
			lo, hi := min(pos[0], nx[0]), max(pos[len(pos)-1], nx[len(nx)-1])
			for y := lo; y <= hi; y++ {
				l, r := slices.Contains(pos, y), slices.Contains(nx, y)
				up, dn := y > lo, y < hi
				m := b2i(up) | b2i(dn)<<1 | b2i(l)<<2 | b2i(r)<<3
				v.Set(tx, y, []rune("─│││─┘┐┤─└┌├─┴┬┼")[m], st)
				if l {
					v.Set(tx-1, y, '─', st)
				}
				if r {
					v.Set(tx+1, y, '▸', st)
				}
			}
			if all && lo < hi { // a pulse travels along the finished edge
				v.Set(tx, lo+int(d.t*8)%(hi-lo+1), '●', fg(hex(0xb8ffce)))
			}
		}
		active = active && all
	}
}

// ---------------------------------------------------------------- 4: orchestration

type Orch struct {
	w       *World
	lead    *Agent
	workers []*Agent
	dag     *Dag
	bus     Widget
	t       float64
	page    int
	pageT   float64
}

func busWidget(w *World, names func() (string, string)) Widget {
	return &LogPane{name: "message bus", next: func() ([]Line, float64) {
		p := &projects[rand.IntN(len(projects))]
		v := newVocab(p, pick(p.Nouns))
		a, b := names()
		ko := []string{"$O 계약 확정, 구현 시작해도 됨", "$T 리뷰 완료. 수정 요청 2건", "$m 시그니처 변경 공유", "$n번 워크트리 병합 가능", "$O 막힘, 컨텍스트 요청", "벤치마크 $y배 개선 확인", "테스트 $n개 추가, 전부 통과", "$O 결과 전달, 다음 웨이브 준비"}
		en := []string{"$O contract is final, go ahead", "reviewed $T, 2 changes requested", "$m signature changed, heads up", "worktree $n is ready to merge", "blocked on $O, need context", "benchmark confirms $y x", "added $n tests, all green", "handing off $O for the next wave"}
		m := ko
		if w.Lang == 1 {
			m = en
		}
		t, c := v.fill(pick(m)), cWhite
		if s := w.busLine(); s != "" {
			t, c = s, mix(w.Ev.phase().col, cWhite, .45)
		}
		return []Line{ln(sp(stamp()+" ", fg(cFaint)), sp(a, fg(cCyan)), sp(" → ", fg(cDim)), sp(b, fg(cPurple))), ln(sp("  "+t, fg(c)))}, rf(.3, 1.6)
	}}
}

func newOrch(w *World) Scene {
	s := &Orch{w: w, dag: newDag(), pageT: 20}
	s.lead = newWorker(w, s.dag.p, SkClaude)
	s.lead.Role = "orchestrator"
	roles := []string{"architect", "builder", "builder", "tester", "reviewer", "perf", "security", "docs", "builder", "fuzzer", "migrator", "release"}
	for _, r := range roles {
		a := newWorker(w, s.dag.p)
		a.Role = r
		s.workers = append(s.workers, a)
	}
	s.bus = busWidget(w, func() (string, string) {
		i := rand.IntN(len(s.workers))
		to := "orchestrator"
		if chance(.4) {
			to = s.workers[(i+1)%len(s.workers)].Role
		}
		return fmt.Sprintf("%s-%02d", s.workers[i].Role, i+1), to
	})
	for range 40 {
		s.bus.Update(.5)
	}
	return s
}
func (s *Orch) Project() *Project { return s.dag.p }
func (s *Orch) Rally() {
	if s.dag.p != s.w.Ev.P { // the event started in another scene
		s.dag.start(s.w.Ev.P)
	}
	for _, a := range append(s.workers, s.lead) {
		a.P = s.dag.p
		a.join(s.w.Ev)
	}
}
func (s *Orch) Update(dt float64) {
	s.t += dt
	s.lead.Update(dt)
	for _, a := range s.workers {
		a.Update(dt)
	}
	s.bus.Update(dt)
	if s.w.Ev == nil && s.dag.Update(dt) { // the mission waits during an event
		for _, a := range append(s.workers, s.lead) {
			a.P = s.dag.p
		}
	}
	if s.pageT -= dt; s.pageT < 0 {
		s.pageT = 20
		s.page++
	}
}
func (s *Orch) Draw(v View) {
	st := s.w.Stats
	h := v.Sub(0, 0, v.W, 1)
	h.Fill(hex(0x1d2030))
	x := h.Text(1, 0, "◆ ORCHESTRATOR ", fg(cOrange).bold())
	x = h.Text(x, 0, fmt.Sprintf(" mission #%d  %s ", s.dag.n, s.dag.p.Name), fg(cWhite).bold())
	f, e := bar(s.dag.progress(), 20)
	x = h.Text(x, 0, f, fg(cGreen))
	x = h.Text(x, 0, e, fg(cFaint))
	x = h.Text(x, 0, fmt.Sprintf(" %d%% ", int(s.dag.progress()*100)), fg(cWhite))
	r := fmt.Sprintf("%d agents · %s tok · +%s LOC · %d PRs · $%.2f ", len(s.workers)+1, human(st.Tokens), comma(st.LOC), st.PRs, st.Cost)
	if x+strW(r) < v.W {
		h.Right(0, r, fg(cDim))
	}
	b := v.Sub(0, 1, v.W, v.H-1)
	fl := fg(cFaint)
	ti := fg(cDim).bold()
	if v.W < 100 || v.H < 28 { // compact: DAG over orchestrator
		dh := clamp(b.H*2/5, 0, 14)
		if b.H < 16 {
			dh = 0
		} else {
			s.plan(b.Sub(0, 0, b.W, dh), fl, ti)
		}
		s.lead.Draw(b.Sub(0, dh, b.W, b.H-dh).Box("orchestrator", fg(cOrange), fg(cOrange).bold(), true))
		return
	}
	lw := clamp(v.W*36/100, 50, 90)
	dh := clamp(b.H*32/100, 12, 20)
	bh := clamp(b.H/6, 5, 12)
	s.lead.Draw(b.Sub(0, 0, lw, b.H-bh).Box("orchestrator · "+s.dag.p.Name, fg(cOrange), fg(cOrange).bold(), true))
	s.bus.Draw(b.Sub(0, b.H-bh, lw, bh).Box("message bus", fl, ti, true))
	rv := b.Sub(lw, 0, b.W-lw, b.H)
	s.plan(rv.Sub(0, 0, rv.W, dh), fl, ti)
	g := rv.Sub(0, dh, rv.W, rv.H-dh)
	cols := clamp(g.W/42, 1, 4)
	rows := clamp(g.H/10, 1, 4)
	n := min(cols*rows, len(s.workers))
	for i := range n {
		r, c := i/cols, i%cols
		a := s.workers[(i+s.page*n)%len(s.workers)]
		cv := g.Sub(g.W*c/cols, g.H*r/rows, g.W*(c+1)/cols-g.W*c/cols, g.H*(r+1)/rows-g.H*r/rows)
		drawCard(cv, a, (i+s.page*n)%len(s.workers)+1, s.t)
	}
}

// plan draws the task graph, or the event while there is one.
func (s *Orch) plan(v View, fl, ti Style) {
	if s.w.Ev != nil {
		c := s.w.Ev.phase().col
		p := evPanel{s.w}
		p.Draw(v.Box(p.Title(), fg(c), fg(c).bold(), true))
		return
	}
	s.dag.Draw(v.Box("task graph", fl, ti, true))
}

func drawCard(cv View, a *Agent, id int, t float64) {
	gl, gc := hGlyph(a.Status, t+float64(id))
	bc := cFaint
	if a.Status == Blocked {
		bc = cRed
	} else if a.Status == DoneSt {
		bc = cGreen
	}
	in := cv.Box("", fg(bc), fg(cDim), true)
	x := cv.Text(2, 0, " "+gl+" ", fg(gc))
	x = cv.Text(x, 0, fmt.Sprintf("%s-%02d ", a.Role, id), fg(cWhite).bold())
	if x+8 < cv.W {
		cv.Text(x, 0, skinCmd[a.Skin]+" ", fg(cDim))
	}
	if cv.W > 30 {
		cv.Text(2, cv.H-1, " "+cut(a.Branch, cv.W-20)+" ", fg(cPurple))
		s := fmt.Sprintf(" %s tok ", human(a.Tok))
		cv.Text(cv.W-2-strW(s), cv.H-1, s, fg(cDim))
	}
	a.DrawLog(in)
}

// ---------------------------------------------------------------- 5: singularity

type Sing struct {
	w      *World
	mode   int
	t      float64
	agents []*Agent
	cells  []float64
	heat   []uint8
	tps    []float64
	tT     float64
	wid    []Widget
	ed     []Widget
	bus    Widget
	dag    *Dag
	fleet  float64
	modeT  float64
	merges []mergeJob
}
type mergeJob struct {
	pr   int
	name string
	p    float64
	v    float64 // progress per second
}

func newSing(w *World) Scene {
	s := &Sing{w: w, mode: rand.IntN(3), modeT: 45, fleet: rf(4096, 9000), dag: newDag()}
	for range 24 {
		a := newWorker(w, nil)
		a.Role = pick([]string{"arch", "build", "test", "review", "perf", "sec", "fuzz", "infra", "data", "ml"})
		s.agents = append(s.agents, a)
	}
	for range 4096 {
		s.cells = append(s.cells, rand.Float64())
		s.heat = append(s.heat, uint8(rand.IntN(4)))
	}
	for range 400 {
		s.tpsTick()
	}
	s.wid = append(widgets(w, 4), newSolid(), newWafer(), newTrain())
	for range 8 {
		s.ed = append(s.ed, newEditor())
	}
	s.bus = busWidget(w, func() (string, string) {
		return fmt.Sprintf("agent-%04d", ri(1, 9999)), pick([]string{"overmind", "swarm-a", "swarm-b", "merge-train", "reviewer-pool"})
	})
	for range 40 {
		s.bus.Update(.5)
	}
	for range 14 {
		s.merges = append(s.merges, newMerge())
	}
	return s
}
func newMerge() mergeJob {
	p := &projects[rand.IntN(len(projects))]
	return mergeJob{ri(1000, 99999), newVocab(p, pick(p.Nouns)).fill(pick(commitT)), 0, rf(.06, .5)}
}
func (s *Sing) tpsTick() {
	x := float64(len(s.tps))
	if n := len(s.tps); n > 0 {
		x = s.tps[n-1]
	} else {
		x = .5
	}
	// throughput sinks during an outage and jumps once a release rolls out
	bad := s.w.Ev.bad(EvOutage)
	mid := .6 - bad*.5 + .32*b2f(s.w.Ev.at(EvRelease, 2))
	s.tps = append(s.tps, min(.98, max(.15-bad*.12, x+rf(-.07, .07)+(mid-x)*(.05+bad*.05))))
	if len(s.tps) > 1200 {
		s.tps = append([]float64(nil), s.tps[600:]...)
	}
}
func (s *Sing) Project() *Project { return s.dag.p }
func (s *Sing) Rally() {
	for _, a := range s.agents {
		a.join(s.w.Ev)
	}
}

// jammed: nothing gets merged while the conflicts are being sorted out.
func (s *Sing) jammed() bool { return s.w.Ev.at(EvMerge, 0) && s.w.Ev.Phase < 2 }

func (s *Sing) Update(dt float64) {
	s.t += dt
	for _, a := range s.agents {
		a.Update(dt)
	}
	for _, x := range s.wid {
		x.Update(dt)
	}
	for _, x := range s.ed {
		x.Update(dt)
	}
	s.bus.Update(dt)
	s.dag.Update(dt * 1.6)
	// the visible agents stand for a much larger fleet
	st := &s.w.Stats
	st.Tokens += dt * s.fleet * 210
	st.Cost += dt * s.fleet * .00021
	st.LOC += int64(dt * s.fleet * rf(.02, .1))
	if chance(dt * 3) {
		st.Commits += int64(ri(1, 4))
		st.Tests += int64(ri(100, 3000))
	}
	s.fleet = min(9999, max(2048, s.fleet+rf(-40, 42)*dt*4))
	if s.tT += dt; s.tT > .12 {
		s.tT = 0
		s.tpsTick()
	}
	ev := s.w.Ev
	hurt := max(ev.bad(EvOutage), ev.bad(EvMerge))
	calm := ev != nil && ev.last()
	for range int(dt*600) + 1 {
		i := rand.IntN(len(s.cells))
		s.cells[i] = 1
		s.heat[i] = uint8([]int{0, 0, 0, 0, 0, 1, 1, 2, 3}[rand.IntN(9)])
		if chance(hurt * .85) {
			s.heat[i] = 3
		} else if calm {
			s.heat[i] = 0
		}
	}
	k := math.Exp(-dt * .35)
	for i := range s.cells {
		s.cells[i] *= k
	}
	for i := range s.merges {
		if i < 4 {
			v := s.merges[i].v
			if s.jammed() {
				v = 0
			} else if ev.at(EvMerge, 2) {
				v *= 5
			}
			s.merges[i].p += dt * v
		}
	}
	if s.merges[0].p >= 1.2 {
		s.merges = append(s.merges[1:len(s.merges):len(s.merges)], newMerge())
		st.PRs++
	}
	if ev != nil { // mission control, with a look at everyone fixing it
		s.mode = b2i(ev.Kind != EvRelease && ev.Phase == 2)
		return
	}
	if s.modeT -= dt; s.modeT < 0 {
		s.modeT = rf(35, 60)
		s.mode = (s.mode + 1) % 3
		s.wid[rand.IntN(4)] = widgets(s.w, 1)[0]
	}
}

var bigDigits = map[rune][5]string{
	'0': {"███", "█ █", "█ █", "█ █", "███"}, '1': {" ██", "  █", "  █", "  █", "  █"}, '2': {"███", "  █", "███", "█  ", "███"},
	'3': {"███", "  █", "███", "  █", "███"}, '4': {"█ █", "█ █", "███", "  █", "  █"}, '5': {"███", "█  ", "███", "  █", "███"},
	'6': {"███", "█  ", "███", "█ █", "███"}, '7': {"███", "  █", "  █", "  █", "  █"}, '8': {"███", "█ █", "███", "█ █", "███"},
	'9': {"███", "█ █", "███", "  █", "███"}, ',': {" ", " ", " ", "▄", "▀"},
}

func big(v View, x, y int, s string, c1, c2 Color) int {
	n := 0
	k := 2 // pixels are two columns wide when there is room
	if x+len(s)*8 > v.W-34 {
		k = 1
	}
	for _, r := range s {
		g, ok := bigDigits[r]
		if !ok {
			continue
		}
		for i, row := range g {
			var w strings.Builder
			for _, px := range row {
				w.WriteString(strings.Repeat(string(px), k))
			}
			v.Text(x, y+i, w.String(), fg(mix(c1, c2, float64(n)/float64(len(s))+float64(i)*.06)))
		}
		x += strW(g[0])*k + k
		n++
	}
	return x
}

func (s *Sing) Draw(v View) {
	st := s.w.Stats
	if v.H < 20 || v.W < 60 {
		v.Center(0, "∞ SINGULARITY ∞", fg(cPurple).bold())
		v.Center(1, human(st.Tokens)+" tokens · "+comma(int64(s.fleet))+" agents", fg(cDim))
		s.matrix(v.Sub(0, 2, v.W, v.H/3))
		s.bus.Draw(v.Sub(0, 3+v.H/3, v.W, v.H))
		return
	}
	// header
	hh := 7
	num := comma(int64(st.Tokens))
	h := v.Sub(0, 0, v.W, hh)
	end := big(h, 2, 1, num, hex(0x7c5cff), hex(0xff6ac1))
	h.Text(2, 6, s.w.tr("누적 처리 토큰", "TOKENS PROCESSED"), fg(cDim))
	h.Text(20, 6, "+"+human(s.tps[len(s.tps)-1]*s.fleet*420)+"/s", fg(cGreen).bold())
	kv := [][2]string{
		{s.w.tr("활성 에이전트", "agents"), comma(int64(s.fleet))}, {s.w.tr("작성한 코드", "lines"), comma(st.LOC)}, {s.w.tr("커밋", "commits"), comma(st.Commits)},
		{s.w.tr("병합된 PR", "PRs merged"), comma(st.PRs)}, {s.w.tr("통과한 테스트", "tests"), comma(st.Tests)}, {s.w.tr("가동 시간", "uptime"), dur(st.Uptime)},
	}
	x := max(end+3, v.W-60)
	if v.W-x < 26 {
		x = max(end+3, v.W-30)
	}
	for i, p := range kv {
		xx := x + i%2*30
		if xx+26 > v.W && i%2 == 1 {
			continue
		}
		h.Text(xx, 1+i/2*2, p[0], fg(cDim))
		h.Text(xx+15, 1+i/2*2, p[1], fg(cWhite).bold())
	}
	b := v.Sub(0, hh, v.W, v.H-hh-1)
	switch s.mode {
	case 0:
		s.control(b)
	case 1:
		s.wall(b)
	default:
		s.waterfall(b)
	}
	// ticker
	f := v.Sub(0, v.H-1, v.W, 1)
	f.Fill(hex(0x231a3a))
	x = f.Text(0, 0, " ∞ SINGULARITY ", fg(hex(0x120a20)).bg(hex(0xb18cff)).bold())
	var sb strings.Builder
	for _, m := range s.merges {
		fmt.Fprintf(&sb, "  #%d %s  ◆", m.pr, m.name)
	}
	f.Text(x+1, 0, sb.String(), fg(hex(0xcbb8ff)))
}

var heatCol = []Color{hex(0x39d98a), hex(0x4da3ff), hex(0xffb020), hex(0xff4d6d)}

func (s *Sing) matrix(v View) {
	for y := range v.H {
		for x := range v.W / 2 {
			i := (y*(v.W/2) + x) % len(s.cells)
			v.Set(x*2, y, '■', fg(mix(hex(0x1c2230), heatCol[s.heat[i]], s.cells[i])))
		}
	}
}

func (s *Sing) mergeQ(v View) {
	for i, m := range s.merges {
		p := min(1, m.p)
		g, c := "○", cFaint
		if p >= 1 {
			g, c = "✔", cGreen
		} else if p > 0 {
			g, c = "◐", cYellow
		}
		if p < 1 && s.jammed() && i < s.w.Ev.conflicts() {
			g, c = "✗", cRed
		}
		v.Text(0, i, g, fg(c))
		x := v.Text(2, i, fmt.Sprintf("#%-6d", m.pr), fg(cBlue))
		f, e := bar(p, 8)
		x = v.Text(x, i, f, fg(c))
		x = v.Text(x, i, e, fg(hex(0x2a2e38)))
		v.Text(x+1, i, cut(m.name, v.W-x-1), fg(cWhite))
	}
}

// center picks the widget for the middle of mission control.
func (s *Sing) center(k int) Widget {
	if s.w.Ev != nil {
		return evPanel{s.w}
	}
	return s.wid[k]
}

func (s *Sing) control(b View) {
	fl, ti := fg(s.w.Ev.tint(hex(0x3b3560))), fg(s.w.Ev.tint(hex(0xb8a8ff))).bold()
	if b.W < 110 {
		t := b.H / 3
		s.matrix(b.Sub(0, 0, b.W, t).Box("agent fleet", fl, ti, true))
		x := s.center(4)
		x.Draw(b.Sub(0, t, b.W/2, t).Box(x.Title(), fl, ti, true))
		s.mergeQ(b.Sub(b.W/2, t, b.W-b.W/2, t).Box("merge train", fl, ti, true))
		s.bus.Draw(b.Sub(0, 2*t, b.W, b.H-2*t).Box("message bus", fl, ti, true))
		return
	}
	l, r := b.W*28/100, b.W*30/100
	c := b.W - l - r
	h1 := b.H * 45 / 100
	h2 := b.H * 30 / 100
	s.matrix(b.Sub(0, 0, l, h1).Box("agent fleet · "+comma(int64(s.fleet)), fl, ti, true))
	s.bus.Draw(b.Sub(0, h1, l, b.H-h1).Box("message bus", fl, ti, true))
	x := s.center(4 + int(s.t/18)%3)
	x.Draw(b.Sub(l, 0, c, h1).Box(x.Title(), fl, ti, true))
	s.dag.Draw(b.Sub(l, h1, c, h2).Box("strategic plan · "+s.dag.p.Desc, fl, ti, true))
	cc := b.Sub(l, h1+h2, c, b.H-h1-h2)
	s.ed[0].Draw(cc.Box(s.ed[0].Title(), fl, ti, true))
	plot(b.Sub(l+c, 0, r, h1/2).Box("inference throughput", fl, ti, true), s.tps, 0, 1, hex(0xff6ac1), hex(0x3a2a9a), true)
	s.mergeQ(b.Sub(l+c, h1/2, r, h1-h1/2).Box("merge train", fl, ti, true))
	rh := b.H - h1
	s.wid[0].Draw(b.Sub(l+c, h1, r, rh/2).Box(s.wid[0].Title(), fl, ti, true))
	s.wid[1].Draw(b.Sub(l+c, h1+rh/2, r, rh-rh/2).Box(s.wid[1].Title(), fl, ti, true))
}

func (s *Sing) wall(b View) {
	cols := clamp(b.W/38, 1, 6)
	rows := clamp(b.H/9, 1, 4)
	for i := range min(cols*rows, len(s.agents)) {
		r, c := i/cols, i%cols
		drawCard(b.Sub(b.W*c/cols, b.H*r/rows, b.W*(c+1)/cols-b.W*c/cols, b.H*(r+1)/rows-b.H*r/rows), s.agents[i], i*137%9999+1, s.t)
	}
}

func (s *Sing) waterfall(b View) {
	fl, ti := fg(hex(0x3b3560)), fg(hex(0xb8a8ff)).bold()
	mh := clamp(b.H/5, 3, 9)
	mw := b.W / 2
	s.matrix(b.Sub(0, 0, mw, mh).Box("agent fleet", fl, ti, true))
	plot(b.Sub(mw, 0, b.W-mw, mh).Box("inference throughput", fl, ti, true), s.tps, 0, 1, hex(0xff6ac1), hex(0x3a2a9a), true)
	g := b.Sub(0, mh, b.W, b.H-mh)
	cols := clamp(g.W/52, 1, 4)
	rows := clamp(g.H/12, 1, 2)
	for i := range cols * rows {
		r, c := i/cols, i%cols
		s.ed[i].Draw(g.Sub(g.W*c/cols, g.H*r/rows, g.W*(c+1)/cols-g.W*c/cols, g.H*(r+1)/rows-g.H*r/rows).Box(s.ed[i].Title(), fl, ti, true))
	}
}
