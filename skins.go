package main

import (
	"fmt"
	"strings"
)

var (
	cDim    = hex(0x7a7f8a)
	cFaint  = hex(0x4a4e58)
	cWhite  = hex(0xe6e8ee)
	cOrange = hex(0xd77757)
	cGreen  = hex(0x4eba65)
	cRed    = hex(0xff6b80)
	cYellow = hex(0xf5c869)
	cBlue   = hex(0x63a8f8)
	cPurple = hex(0xb1a0ff)
	cCyan   = hex(0x5fd7d7)

	addBg = hex(0x16331f)
	delBg = hex(0x421a22)
	addFg = hex(0x5fd38a)
	delFg = hex(0xf0788c)
)

func head(s string, n int) string { // first n runes
	r := []rune(s)
	return string(r[:clamp(n, 0, len(r))])
}

func outStyle(s string) Style {
	switch {
	case strings.Contains(s, "FAIL") || strings.Contains(s, "Failed") || strings.Contains(s, "ERROR") || strings.HasPrefix(s, "✗") || strings.Contains(s, "assertion") || strings.Contains(s, "1 failed") || strings.HasPrefix(s, "CONFLICT") || strings.Contains(s, "CrashLoop"):
		return fg(cRed)
	case strings.HasPrefix(s, "PASS") || strings.HasPrefix(s, "ok") || strings.HasPrefix(s, "✓") || strings.Contains(s, " 0 failed") || strings.Contains(s, "faster") || strings.HasSuffix(s, "passed."):
		return fg(hex(0x8fc79a))
	}
	return fg(cDim)
}

// prose styles `code` spans.
func prose(s string, base Style) []Span {
	var o []Span
	for i, t := range strings.Split(s, "`") {
		st := base
		if i%2 == 1 {
			st.Fg = cPurple
		}
		if t != "" {
			o = append(o, Span{t, st})
		}
	}
	return o
}

func one(s string) []Span { return []Span{{s, fg(cWhite)}} }

func diffLines(d []DiffLine, n int, ind string, w int) []Line {
	var o []Line
	for i := range min(n, len(d)) {
		x := d[i]
		l := Line{BgFrom: len(ind)}
		numS := fg(cDim)
		switch x.Op {
		case '+':
			l.Bg, numS = addBg, fg(addFg)
		case '-':
			l.Bg, numS = delBg, fg(delFg)
		}
		l.S = append(l.S, Span{ind, Style{}}, Span{fmt.Sprintf("%4d %c ", x.No, x.Op), numS})
		l.S = append(l.S, highlight(x.T)...)
		o = append(o, l)
	}
	return o
}

func (a *Agent) lines(s *Step, w int) []Line {
	if s.Done && s.cache != nil && s.cacheW == w {
		return s.cache
	}
	var o []Line
	switch a.Skin {
	case SkClaude:
		o = a.claudeLines(s, w)
	case SkCodex:
		o = a.codexLines(s, w)
	case SkOpen:
		o = a.openLines(s, w)
	default:
		o = a.agyLines(s, w)
	}
	o = append(o, Line{})
	if s.Done {
		s.cache, s.cacheW = o, w
	}
	return o
}

func shown(s *Step) int { // tool output lines visible so far
	p := s.p()
	if p < .35 {
		return 0
	}
	return int(float64(len(s.Out))*(p-.35)/.65 + .001)
}

func reveal(s *Step) string {
	if s.Done {
		return s.Text
	}
	return head(s.Text, int(float64(len([]rune(s.Text)))*s.p()*1.1))
}

func blink(a *Agent) bool { return int(a.T*2.2)%2 == 0 }

func (a *Agent) dot(s *Step) Span {
	st := fg(cGreen)
	if s.Fail {
		st = fg(cRed)
	}
	if !s.Done {
		st = fg(cDim)
		if !blink(a) {
			return sp("  ", st)
		}
	}
	return sp("⏺ ", st)
}

func (a *Agent) claudeLines(s *Step, w int) (o []Line) {
	nb := sp("  ", Style{})
	hdr := func(name, arg string) {
		o = append(o, wrap(a.dot(s), nb, []Span{{name, fg(cWhite).bold()}, {"(" + arg + ")", fg(cWhite)}}, w)...)
	}
	switch s.K {
	case KUser:
		for _, l := range wrap(sp("❯ ", fg(cDim)), nb, one(s.Text), w) {
			o = append(o, l.with(hex(0x33363d), 0))
		}
	case KSay:
		o = wrap(sp("⏺ ", fg(cWhite)), nb, prose(reveal(s), fg(cWhite)), w)
	case KTool:
		name := s.Tool
		if name == "Grep" {
			name = "Search"
		} else if name == "WebSearch" {
			name = "Web Search"
		}
		hdr(name, s.Arg)
		n := shown(s)
		if !s.Done && n == 0 {
			o = append(o, ln(sp("  ⎿  Running…", fg(cDim))))
		}
		for i, t := range s.Out[:n] {
			p := "     "
			if i == 0 {
				p = "  ⎿  "
			}
			o = append(o, ln(sp(p, fg(cDim)), sp(cut(t, w-5), outStyle(t))))
		}
	case KEdit:
		hdr(s.Tool, s.Arg)
		n := int(float64(len(s.Diff)) * s.p())
		t := "Added " + plural(s.Plus)
		if s.Minus > 0 {
			t += ", removed " + plural(s.Minus)
		}
		if s.Tool == "Write" {
			t = fmt.Sprintf("Wrote %d lines to %s", s.Plus, s.Arg)
		}
		o = append(o, ln(sp("  ⎿  ", fg(cDim)), sp(cut(t, w-5), fg(cWhite))))
		o = append(o, diffLines(s.Diff, n, "     ", w)...)
	case KTask:
		word := "Running"
		if s.Done {
			word = "Finished"
		}
		o = append(o, ln(a.dot(s), sp(fmt.Sprintf("%s %d agents…", word, len(s.Subs)), fg(cWhite).bold()), sp(" (ctrl+o to expand)", fg(cDim))))
		o = append(o, subLines(s, w, "   ")...)
	case KDone:
		o = append(o, ln(sp("✻ Worked for "+s.Text, fg(cDim))))
	case KCompact:
		if s.Done {
			o = append(o, ln(sp("✻ Conversation compacted (ctrl+o for history)", fg(cDim))))
		} else {
			f, e := bar(s.p(), min(30, max(4, w-30)))
			o = append(o, ln(sp("✻ Compacting conversation… ", fg(cOrange)), sp(f, fg(cOrange)), sp(e, fg(cFaint))))
		}
	}
	return
}

func plural(n int) string {
	if n == 1 {
		return "1 line"
	}
	return fmt.Sprintf("%d lines", n)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func subLines(s *Step, w int, ind string) (o []Line) {
	for i, x := range s.Subs {
		t, c := "├─ ", "│  "
		if i == len(s.Subs)-1 {
			t, c = "└─ ", "   "
		}
		o = append(o, ln(sp(ind+t, fg(cDim)), sp(cut(x.Name, max(6, w-34)), fg(cWhite)), sp(fmt.Sprintf(" · %d tool uses · %s tokens", x.Uses, human(x.Tok)), fg(cDim))))
		act := x.Act
		if s.p() >= x.End {
			act = "Done"
		}
		o = append(o, ln(sp(ind+c+"⎿  "+cut(act, w-len(ind)-6), fg(cDim))))
	}
	return
}

func (a *Agent) codexLines(s *Step, w int) (o []Line) {
	nb := sp("  ", Style{})
	bul := sp("• ", fg(cDim))
	tree := func(out []string) {
		for i, t := range out {
			p := "    "
			if i == 0 {
				p = "  └ "
			}
			o = append(o, ln(sp(p, fg(cDim)), sp(cut(t, w-4), outStyle(t))))
		}
	}
	switch s.K {
	case KUser:
		bg := hex(0x2b2d33)
		o = append(o, Line{}.with(bg, 0))
		for _, l := range wrap(sp("› ", fg(cWhite).bold()), nb, one(s.Text), w) {
			o = append(o, l.with(bg, 0))
		}
		o = append(o, Line{}.with(bg, 0))
	case KSay:
		o = wrap(bul, nb, prose(reveal(s), fg(cWhite)), w)
	case KTool:
		if s.Tool == "Read" || s.Tool == "Grep" {
			t := "Exploring"
			if s.Done {
				t = "Explored"
			}
			verb := map[string]string{"Read": "Read ", "Grep": "Search "}[s.Tool]
			o = append(o, ln(bul, sp(t, fg(cWhite).bold())), ln(sp("  └ ", fg(cDim)), sp(verb, fg(cCyan)), sp(cut(s.Arg, w-12), fg(cWhite))))
			return
		}
		t := "Running "
		b := sp("• ", fg(cDim))
		if s.Done {
			t, b = "Ran ", sp("• ", fg(cGreen))
			if s.Fail {
				b = sp("• ", fg(cRed))
			}
		}
		if s.Tool == "WebSearch" {
			t = "Searched "
		}
		o = wrap(b, sp("  │ ", fg(cDim)), append([]Span{{t, fg(cWhite).bold()}}, highlight(s.Arg)...), w)
		tree(s.Out[:shown(s)])
	case KEdit:
		t := "Edited "
		if s.Tool == "Write" {
			t = "Added "
		}
		o = append(o, ln(bul, sp(t, fg(cWhite).bold()), sp(cut(s.Arg, w-20), fg(cWhite)), sp(" (", fg(cDim)), sp(fmt.Sprintf("+%d", s.Plus), fg(addFg)), sp(fmt.Sprintf(" -%d", s.Minus), fg(delFg)), sp(")", fg(cDim))))
		o = append(o, diffLines(s.Diff, int(float64(len(s.Diff))*s.p()), "    ", w)...)
	case KTodo:
		o = append(o, ln(bul, sp("Updated Plan", fg(cWhite).bold())))
		for i, t := range s.Todos {
			p := "    "
			if i == 0 {
				p = "  └ "
			}
			g, st := "□ ", fg(cDim)
			if t.State == 1 {
				st = fg(cCyan).bold()
			} else if t.State == 2 {
				g = "✔ "
			}
			o = append(o, ln(sp(p, fg(cDim)), sp(g+cut(strings.ReplaceAll(t.T, "`", ""), w-6), st)))
		}
	case KTask:
		o = append(o, ln(bul, sp(fmt.Sprintf("Spawned %d agents", len(s.Subs)), fg(cWhite).bold())))
		o = append(o, subLines(s, w, "  ")...)
	case KDone:
		t := "─ Worked for " + s.Text + " "
		o = append(o, ln(sp(t+strings.Repeat("─", max(0, w-strW(t))), fg(cFaint))))
	case KCompact:
		o = append(o, ln(bul, sp("Context compacted", fg(cDim))))
	}
	return
}

var (
	ocBg    = hex(0x0a0a0a)
	ocPanel = hex(0x1e1e1e)
	ocBlue  = hex(0x5c9cf5)
	ocDim   = hex(0x808080)
	ocText  = hex(0xeeeeee)
)

func (a *Agent) openLines(s *Step, w int) (o []Line) {
	block := func(c Color, ls []Line) {
		bar := func(l Line) Line {
			l.S = append([]Span{{"┃ ", fg(c)}}, l.S...)
			if l.Bg == 0 {
				l.Bg, l.BgFrom = ocPanel, 1
			}
			return l
		}
		o = append(o, bar(Line{}))
		for _, l := range ls {
			o = append(o, bar(l))
		}
		o = append(o, bar(Line{}))
	}
	ind := sp("   ", Style{})
	switch s.K {
	case KUser:
		block(ocBlue, wrap(sp(" ", Style{}), sp(" ", Style{}), []Span{{s.Text, fg(ocText)}}, w-2))
	case KThink:
		o = wrap(ind, ind, append([]Span{{"Thinking: ", fg(hex(0xf5a742)).italic()}}, sp(reveal(s), fg(ocDim).italic())), w-1)
	case KSay:
		o = wrap(ind, ind, prose(reveal(s), fg(ocText)), w-1)
	case KTool:
		if s.Tool != "Bash" {
			g := map[string]string{"Read": "→ Read ", "Grep": "✱ Grep ", "WebSearch": "◈ Web Search "}[s.Tool]
			suf := ""
			if s.Tool == "Grep" && s.Done {
				suf = fmt.Sprintf(" (%d matches)", len(s.Out))
			}
			o = append(o, ln(ind, sp(cut(g+s.Arg+suf, w-4), fg(ocDim))))
			return
		}
		ls := []Line{ln(sp(" $ ", fg(ocDim)), sp(cut(s.Arg, w-6), fg(ocText))), {}}
		for _, t := range s.Out[:shown(s)] {
			ls = append(ls, ln(sp(" "+cut(t, w-5), outStyle(t))))
		}
		block(ocPanel, ls)
	case KEdit:
		ls := []Line{ln(sp(cut(" ← "+map[bool]string{true: "Write ", false: "Edit "}[s.Tool == "Write"]+s.Arg, w-4), fg(ocDim))), {}}
		ls = append(ls, diffLines(s.Diff, int(float64(len(s.Diff))*s.p()), " ", w-2)...)
		block(ocPanel, ls)
	case KTodo:
		ls := []Line{ln(sp(" # Todos", fg(ocDim))), {}}
		for _, t := range s.Todos {
			g, c := "[ ] ", ocDim
			if t.State == 1 {
				g, c = "[•] ", hex(0xf5a742)
			} else if t.State == 2 {
				g = "[✓] "
			}
			ls = append(ls, ln(sp(" "+cut(g+strings.ReplaceAll(t.T, "`", ""), w-5), fg(c))))
		}
		block(ocPanel, ls)
	case KTask:
		o = append(o, ln(ind, sp(fmt.Sprintf("│ %d subagents", len(s.Subs)), fg(ocText))))
		o = append(o, subLines(s, w, "   ")...)
	case KDone:
		o = append(o, ln(ind, sp("▣ ", fg(ocBlue)), sp("Build", fg(ocText)), sp(" · "+a.Model+" · "+s.Text, fg(ocDim))))
	case KCompact:
		o = append(o, ln(sp(strings.Repeat("─", max(0, w/2-6))+" Compaction "+strings.Repeat("─", max(0, w/2-6)), fg(ocDim))))
	}
	return
}

func (a *Agent) agyLines(s *Step, w int) (o []Line) {
	nb := sp("  ", Style{})
	d := a.dot(s)
	if s.Done {
		d.T = "● "
	}
	switch s.K {
	case KUser:
		for _, l := range wrap(sp("> ", fg(cBlue)), nb, one(s.Text), w) {
			o = append(o, l.with(hex(0x23262e), 0))
		}
	case KThink:
		t := "Thinking…"
		if s.Done {
			t = fmt.Sprintf("Thought for %.0fs, %d tokens", s.Dur, int(s.Dur*190))
		}
		o = append(o, ln(sp("▸ "+t, fg(cDim))))
		if !s.Done {
			o = append(o, wrap(nb, nb, []Span{{reveal(s), fg(cFaint).italic()}}, w)...)
		}
	case KSay:
		o = wrap(nb, nb, prose(reveal(s), fg(cWhite)), w)
	case KTool:
		o = append(o, ln(d, sp(s.Tool, fg(cWhite).bold()), sp(cut("("+s.Arg+")", max(4, w-26)), fg(cWhite)), sp(" (ctrl+o to expand)", fg(cFaint))))
		if s.Tool == "Bash" {
			for _, t := range s.Out[:shown(s)] {
				o = append(o, ln(sp("  "+cut(t, w-3), outStyle(t))))
			}
		}
	case KEdit:
		o = append(o, ln(d, sp(map[bool]string{true: "Create", false: "Edit"}[s.Tool == "Write"], fg(cWhite).bold()), sp("("+cut(s.Arg, w-20)+")", fg(cWhite)), sp(fmt.Sprintf(" +%d", s.Plus), fg(addFg)), sp(fmt.Sprintf(" -%d", s.Minus), fg(delFg))))
		o = append(o, diffLines(s.Diff, int(float64(len(s.Diff))*s.p()), "  ", w)...)
	case KTodo:
		o = append(o, ln(sp("● ", fg(cBlue)), sp("Implementation Plan", fg(cWhite).bold())))
		for i, t := range s.Todos {
			o = append(o, ln(sp(cut(fmt.Sprintf("  %d. %s", i+1, strings.ReplaceAll(t.T, "`", "")), w), fg(cDim))))
		}
	case KTask:
		o = append(o, ln(d, sp(fmt.Sprintf("%d subagents running in background", len(s.Subs)), fg(cWhite).bold())))
		o = append(o, subLines(s, w, "  ")...)
	case KDone:
		o = append(o, ln(sp("  ✓ Completed in "+s.Text, fg(cDim))))
	case KCompact:
		o = append(o, ln(sp("▸ Context summarized", fg(cDim))))
	}
	return
}

// ---------------------------------------------------------------- drawing

func (a *Agent) banner(w int) []Line {
	path := "~/dev/" + a.P.Name
	switch a.Skin {
	case SkClaude:
		return []Line{
			ln(sp(" ▐▛███▜▌ ", fg(cOrange)), sp("  Claude Code", fg(cWhite).bold()), sp(" v2.1.355", fg(cDim))),
			ln(sp("▝▜█████▛▘", fg(cOrange)), sp("  "+a.Model+" · Claude Max", fg(cDim))),
			ln(sp("  ▘▘ ▝▝  ", fg(cOrange)), sp("  "+path, fg(cDim))), {},
		}
	case SkCodex:
		return []Line{{},
			ln(sp("  >_ ", fg(cBlue)), sp("OpenAI Codex", fg(cWhite).bold()), sp(" (v0.178.0)", fg(cDim))),
			ln(sp("     "+path, fg(cDim))), {},
		}
	case SkOpen:
		var o []Line
		if w > 44 {
			ind := strings.Repeat(" ", (w-39)/2)
			o = append(o, Line{})
			for _, t := range []string{"                                 ▄     ", "█▀▀█ █▀▀█ █▀▀█ █▀▀▄ █▀▀▀ █▀▀█ █▀▀█ █▀▀█", "█  █ █  █ █▀▀▀ █  █ █    █  █ █  █ █▀▀▀", "▀▀▀▀ █▀▀▀ ▀▀▀▀ ▀▀▀▀ ▀▀▀▀ ▀▀▀▀ ▀▀▀▀ ▀▀▀▀"} {
				o = append(o, ln(sp(ind+head(t, 20), fg(ocDim)), sp(string([]rune(t)[20:]), fg(ocText).bold())))
			}
		}
		return append(o, Line{})
	}
	g := func(i int) Color { return mix(hex(0x4285f4), hex(0xea4aaa), float64(i)/4) }
	return []Line{
		ln(sp("    ▄▀▀▄     ", fg(g(0))), sp("Antigravity CLI", fg(cWhite).bold())),
		ln(sp("   ▀▀▀▀▀▀    ", fg(g(1))), sp(a.Model, fg(cDim))),
		ln(sp("  ▀▀▀▀▀▀▀▀   ", fg(g(2))), sp(path, fg(cDim))),
		ln(sp(" ▄▀▀    ▀▀▄  ", fg(g(3)))), {},
	}
}

// DrawLog draws only the transcript, newest at the bottom, and returns the rows it used.
func (a *Agent) DrawLog(v View) int {
	if v.W < 8 || v.H < 1 {
		return 0
	}
	var acc [][]Line
	n := 0
	for i := len(a.Items) - 1; i >= 0 && n < v.H; i-- {
		l := a.lines(a.Items[i], v.W)
		acc = append(acc, l)
		n += len(l)
	}
	if n < v.H && len(a.Items) < maxItems/2 {
		b := a.banner(v.W)
		acc = append(acc, b)
		n += len(b)
	}
	y := min(0, v.H-n)
	for i := len(acc) - 1; i >= 0; i-- {
		for _, l := range acc[i] {
			if y >= 0 {
				v.Line(0, y, l)
			}
			y++
		}
	}
	return min(n, v.H)
}

func (a *Agent) shell(v View) {
	cmd := skinCmd[a.Skin]
	p := 1 - a.Launch/launchDur
	x := v.Text(0, 0, "~/dev/"+a.P.Name, fg(cCyan).bold())
	x = v.Text(x+1, 0, "on", fg(cDim))
	x = v.Text(x+1, 0, a.Branch, fg(cPurple).bold())
	v.Text(x+1, 0, "via "+a.P.info().Name, fg(cYellow))
	x = v.Text(0, 1, "❯ ", fg(cGreen).bold())
	x = v.Text(x, 1, head(cmd, int((p-.25)/.45*float64(len(cmd)+1))), fg(cWhite))
	cursor(v, x, 1, a.T)
}

func cursor(v View, x, y int, t float64) {
	if int(t*2)%2 == 0 {
		r := ' '
		if x >= 0 && y >= 0 && x < v.W && y < v.H {
			if c := v.b.C[(v.Y+y)*v.b.W+v.X+x].R; runeW(c) == 1 {
				r = c // the block cursor shows the character under it
			}
		}
		v.Set(x, y, r, Style{Fg: hex(0x14161b), Bg: hex(0xc8ccd4)})
	}
}

func (a *Agent) typed() string {
	if a.Cur != nil && a.Cur.K == KPrompt {
		return head(a.Cur.Text, int(a.Cur.p()*1.12*float64(len([]rune(a.Cur.Text)))))
	}
	return ""
}

// tail returns the end of s that fits in w columns, so long typed prompts scroll.
func tail(s string, w int) string {
	for strW(s) > max(1, w) {
		_, n := firstRune(s)
		s = s[n:]
	}
	return s
}

func firstRune(s string) (rune, int) {
	for i, r := range s {
		if i > 0 {
			return r, i
		}
	}
	return 0, len(s)
}

var clSpin = []rune("·✢✳✶✻✽✻✶✳✢")
var brSpin = []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")

// Draw renders the whole agent TUI into v.
func (a *Agent) Draw(v View) {
	if a.Launch > 0 {
		a.shell(v)
		return
	}
	if v.W < 24 || v.H < 9 {
		a.DrawLog(v)
		return
	}
	switch a.Skin {
	case SkClaude:
		a.drawClaude(v)
	case SkCodex:
		a.drawCodex(v)
	case SkOpen:
		a.drawOpen(v)
	default:
		a.drawAgy(v)
	}
}

// shimmer sweeps a highlight across the text.
func shimmer(v View, x, y int, s string, base, hi Color, t float64) int {
	pos := int(t*14) % (strW(s) + 14)
	for i, r := range []rune(s) {
		c := base
		if d := i - pos + 4; d >= -2 && d <= 2 {
			c = mix(hi, base, float64(max(d, -d))/3)
		}
		x += v.Set(x, y, r, fg(c))
	}
	return x
}

func (a *Agent) drawClaude(v View) {
	if a.Status == Blocked && v.H > 16 {
		h := 9
		d := v.Sub(0, a.DrawLog(v.Sub(0, 0, v.W, v.H-h)), v.W, h)
		c := fg(cPurple)
		d.HLine(0, '─', c)
		d.Text(1, 0, " Bash command ", c.bold())
		d.Text(3, 2, cut(a.Cur.Text, v.W-4), fg(cWhite))
		d.Text(1, 4, "Do you want to proceed?", fg(cWhite))
		opts := []string{"1. Yes", "2. Yes, and don't ask again for this command", "3. No, and tell Claude what to do differently (esc)"}
		sel := 0
		if p := a.Cur.p(); p > .45 {
			sel = 1
		}
		for i, o := range opts {
			st, m := fg(cWhite), "  "
			if i == sel {
				st, m = c, "❯ "
			}
			d.Text(1, 5+i, cut(m+o, v.W-2), st)
		}
		return
	}
	todo := 0
	if a.Status == Working {
		todo = min(len(a.Todos), max(0, v.H-14))
	}
	h := 4 + 2*b2i(a.Status == Working) + todo
	b := v.Sub(0, a.DrawLog(v.Sub(0, 0, v.W, v.H-h)), v.W, h)
	y := 0
	if a.Status == Working {
		x := b.Text(0, 0, string(clSpin[int(a.T*8)%len(clSpin)])+" ", fg(cOrange))
		x = shimmer(b, x, 0, a.Verb+"…", cOrange, hex(0xffd2bd), a.T)
		b.Text(x+1, 0, cut(fmt.Sprintf("(%s · ↓ %s tokens · esc to interrupt)", dur(a.TurnT), human(a.TurnTok)), v.W-x-1), fg(cDim))
		y++
		for i := range todo {
			t := a.Todos[i]
			p := "     "
			if i == 0 {
				p = "  ⎿  "
			}
			x := b.Text(0, y, p, fg(cDim))
			txt := cut(strings.ReplaceAll(t.T, "`", ""), v.W-8)
			switch t.State {
			case 2:
				b.Text(x, y, "✔ ", fg(cGreen))
				b.Text(x+2, y, txt, fg(cFaint))
			case 1:
				b.Text(x, y, "◼ "+txt, fg(cOrange).bold())
			default:
				b.Text(x, y, "◻ "+txt, fg(cDim))
			}
			y++
		}
		y++
	}
	b.HLine(y, '─', fg(cFaint))
	t := tail(a.typed(), v.W-4)
	x := b.Text(0, y+1, "❯ ", fg(cWhite))
	x = b.Text(x, y+1, t, fg(cWhite))
	cursor(b, x, y+1, a.T)
	b.HLine(y+2, '─', fg(cFaint))
	x = b.Text(2, y+3, "⏵⏵ auto mode on", fg(cYellow))
	if v.W > 62 {
		b.Text(x, y+3, " (shift+tab to cycle)", fg(cDim))
	}
	c := cDim
	if a.Ctx > .75 {
		c = cRed
	}
	b.Right(y+3, fmt.Sprintf("%s  ctx %d%% ", a.Model, int(a.Ctx*100)), fg(c))
}

func (a *Agent) drawCodex(v View) {
	work := a.Status == Working || a.Status == Blocked
	h := 5 + 2*b2i(work)
	b := v.Sub(0, a.DrawLog(v.Sub(0, 0, v.W, v.H-h)), v.W, h)
	y := 0
	if work {
		x := b.Text(0, 0, map[bool]string{true: "• ", false: "◦ "}[blink(a)], fg(cWhite))
		w := "Working"
		if a.Status == Blocked {
			w = "Waiting for approval"
		}
		x = shimmer(b, x, 0, w, cDim, hex(0xffffff), a.T)
		b.Text(x+1, 0, fmt.Sprintf("(%s • esc to interrupt)", dur(a.TurnT)), fg(cDim))
		y = 2
	}
	b.HLine(y, '─', fg(cFaint))
	x := b.Text(0, y+1, "› ", fg(cWhite).bold())
	if t := a.typed(); t != "" {
		x = b.Text(x, y+1, tail(t, v.W-4), fg(cWhite))
	} else {
		b.Text(x, y+1, "Ask Codex to do anything", fg(cDim))
	}
	cursor(b, x, y+1, a.T)
	b.HLine(y+2, '─', fg(cFaint))
	x = b.Text(2, y+3, a.Model, fg(cCyan))
	b.Text(x, y+3, cut(" · ~/dev/"+a.P.Name+" · "+a.Branch, v.W-x), fg(cDim))
	b.Text(2, y+4, "← for agents · ? for shortcuts", fg(cDim))
	if v.W > 60 {
		b.Right(y+4, fmt.Sprintf("%d%% context left ", 100-int(a.Ctx*100)), fg(cDim))
	}
}

func (a *Agent) drawOpen(v View) {
	v.Fill(ocBg)
	if v.W > 118 {
		s := v.Sub(v.W-38, 0, 38, v.H)
		s.Fill(hex(0x141414))
		v = v.Sub(0, 0, v.W-38, v.H)
		y := 1
		for _, l := range wrap(sp("", Style{}), sp("", Style{}), []Span{{a.Task, fg(ocText).bold()}}, 34) {
			s.Line(2, y, l)
			y++
		}
		y++
		s.Text(2, y, "Context", fg(ocText).bold())
		s.Text(2, y+1, comma(int64(a.Ctx*200000))+" tokens", fg(ocDim))
		s.Text(2, y+2, fmt.Sprintf("%d%% used", int(a.Ctx*100)), fg(ocDim))
		s.Text(2, y+3, fmt.Sprintf("$%.2f spent", a.Cost), fg(ocDim))
		s.Text(2, y+5, "LSP", fg(ocText).bold())
		s.Text(2, y+6, "● ", fg(cGreen))
		s.Text(4, y+6, a.P.info().Name+" language server", fg(ocDim))
		y += 8
		if len(a.Todos) > 0 {
			s.Text(2, y, "Todo", fg(ocText).bold())
			for _, t := range a.Todos {
				y++
				g, c := "[ ] ", ocDim
				if t.State == 1 {
					g, c = "[•] ", hex(0xf5a742)
				} else if t.State == 2 {
					g = "[✓] "
				}
				s.Text(2, y, cut(g+strings.ReplaceAll(t.T, "`", ""), 35), fg(c))
			}
			y += 2
		}
		s.Text(2, y, "Modified Files", fg(ocText).bold())
		seen := map[string]bool{}
		for i := len(a.Items) - 1; i >= 0 && y < s.H-4; i-- {
			it := a.Items[i]
			if it.K != KEdit || seen[it.Arg] {
				continue
			}
			seen[it.Arg] = true
			y++
			pm := fmt.Sprintf("+%d -%d", it.Plus, it.Minus)
			s.Text(2, y, cut(it.Arg, 33-len(pm)), fg(ocDim))
			s.Text(36-len(pm), y, fmt.Sprintf("+%d", it.Plus), fg(addFg))
			s.Text(36-len(fmt.Sprintf("-%d", it.Minus)), y, fmt.Sprintf("-%d", it.Minus), fg(delFg))
		}
		s.Text(2, s.H-2, "~/dev/"+a.P.Name, fg(ocDim))
	}
	h := 6
	a.DrawLog(v.Sub(1, 0, v.W-2, v.H-h))
	b := v.Sub(1, v.H-h, v.W-2, h)
	b.Sub(1, 0, b.W-1, 4).Fill(ocPanel)
	for y := range 4 {
		b.Set(0, y, '┃', fg(ocBlue))
	}
	x := 3
	if t := a.typed(); t != "" {
		x = b.Text(x, 1, tail(t, b.W-6), fg(ocText))
		cursor(b, x, 1, a.T)
	} else {
		cursor(b, x, 1, a.T)
	}
	x = b.Text(3, 3, "Build", fg(ocBlue))
	b.Text(x, 3, cut(" · "+a.Model, b.W-x-1), fg(ocDim))
	b.Set(0, 4, '╹', fg(ocBlue))
	for x := 1; x < b.W; x++ {
		b.Set(x, 4, '▀', fg(ocPanel))
	}
	if a.Status == Working {
		for i := range 8 {
			pos := int(a.T*12) % 14
			if pos > 7 {
				pos = 14 - pos
			}
			d := max(i-pos, pos-i)
			b.Set(1+i, 5, map[bool]rune{true: '■', false: '⬝'}[d < 3], fg(mix(ocBlue, ocPanel, float64(d)/4)))
		}
		b.Text(11, 5, "esc", fg(ocText))
		b.Text(15, 5, "interrupt", fg(ocDim))
	}
	if b.W > 60 {
		b.Right(5, "shift+tab agents  ctrl+p commands", fg(ocDim))
	}
}

func (a *Agent) drawAgy(v View) {
	work := a.Status == Working || a.Status == Blocked
	h := 4 + 2*b2i(work)
	b := v.Sub(0, a.DrawLog(v.Sub(0, 0, v.W, v.H-h)), v.W, h)
	y := 0
	if work {
		x := b.Text(0, 0, string(brSpin[int(a.T*12)%len(brSpin)])+" ", fg(cBlue))
		w := "Generating…"
		if a.Status == Blocked {
			w = "Waiting for permission…"
		}
		shimmer(b, x, 0, w, cBlue, hex(0xf0a8ff), a.T)
		b.Right(0, "esc to cancel ", fg(cDim))
		y = 2
	}
	b.HLine(y, '─', fg(cFaint))
	x := b.Text(0, y+1, "> ", fg(cBlue))
	x = b.Text(x, y+1, tail(a.typed(), v.W-4), fg(cWhite))
	cursor(b, x, y+1, a.T)
	b.HLine(y+2, '─', fg(cFaint))
	b.Text(0, y+3, "? for shortcuts", fg(cDim))
	if v.W > 45 {
		b.Right(y+3, a.Model+" ", fg(cDim))
	}
}
