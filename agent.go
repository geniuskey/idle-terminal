package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

type Kind int

const (
	KPrompt Kind = iota // the "user" types into the input box, then it becomes a message
	KUser
	KThink
	KSay
	KTool
	KEdit
	KTodo
	KTask
	KAsk
	KDone
	KRest
	KCompact
)

type Todo struct {
	T     string
	State int // 0 pending, 1 active, 2 done
}

type Sub struct {
	Name, Act string
	Uses      int
	Tok       float64
	End       float64 // fraction of the step at which it finishes
}

// Step is both a planned action and, once started, an entry in the transcript.
type Step struct {
	K           Kind
	Text        string
	Tool, Arg   string
	Out         []string
	Diff        []DiffLine
	Plus, Minus int
	Todos       []Todo
	Subs        []*Sub
	Advance     bool // completes the active todo
	Fail        bool
	Dur, T      float64
	Done        bool

	cache  []Line
	cacheW int
}

func (s *Step) p() float64 {
	if s.Done || s.Dur <= 0 {
		return 1
	}
	return min(1, s.T/s.Dur)
}

type Status int

const (
	Working Status = iota
	Blocked
	DoneSt
	Idle
)

type Stats struct {
	Tokens, Cost                         float64
	LOC, Del, Commits, PRs, Tests, Tasks int64
	Uptime                               float64
}

type World struct {
	Lang  int // 0 Korean, 1 English
	Stats Stats
	Ev    *Event // the incident in progress, nil most of the time
}

func (w *World) say(p phrases) string { return pick(p[w.Lang]) }
func (w *World) tr(ko, en string) string {
	if w.Lang == 0 {
		return ko
	}
	return en
}

type Agent struct {
	W       *World
	P       *Project
	Skin    int
	Model   string
	Branch  string
	Task    string
	Role    string
	Items   []*Step
	Q       []*Step
	Cur     *Step
	Todos   []Todo
	Status  Status
	Ctx     float64 // fraction of the context window in use
	Cost    float64
	Tok     float64
	TurnT   float64
	TurnTok float64
	Verb    string
	T       float64
	Launch  float64 // seconds left of the shell typing the launch command
	Left    int     // tasks before the session ends
	Worker  bool    // driven by an orchestrator: no shell, no session restarts
	Skins   []int

	ev      *Event // the event this agent works on
	evPhase int
	home    *Project // where it returns to afterwards
}

const (
	SkClaude = iota
	SkCodex
	SkOpen
	SkAgy
)

var skinCmd = []string{"claude", "codex", "opencode", "agy"}
var allSkins = []int{SkClaude, SkCodex, SkOpen, SkAgy}
var skinModels = [][]string{
	{"Opus 5.6", "Opus 5.6", "Fable 5.2", "Sonnet 5.6"},
	{"GPT-6.1-Sol high", "GPT-6.1-Sol xhigh", "GPT-6.1-Sol medium"},
	{"Claude Opus 5.6 Anthropic", "GPT-6.1-Sol OpenAI", "Gemini Helium Google"},
	{"Gemini Helium (High)", "Gemini Helium (Medium)"},
}

const launchDur = 2.6

func newAgent(w *World, skins ...int) *Agent {
	if len(skins) == 0 {
		skins = allSkins
	}
	a := &Agent{W: w, Skins: skins}
	a.Skin = pick(skins)
	a.restart()
	return a
}

// newWorker makes an agent that is already mid-task, for the crowded scenes.
func newWorker(w *World, p *Project, skins ...int) *Agent {
	a := newAgent(w, skins...)
	a.Worker = true
	if p != nil {
		a.P = p
	}
	a.warm(rf(8, 60))
	return a
}

// warm fast-forwards so that a scene never opens on an empty screen.
func (a *Agent) warm(sec float64) {
	saved := a.W.Stats
	a.Launch = 0
	for t := 0.0; t < sec; t += .25 {
		a.Update(.25)
	}
	a.W.Stats = saved
}

func (a *Agent) restart() {
	old := a.P
	for a.P == nil || a.P == old {
		a.P = &projects[rand.IntN(len(projects))]
	}
	if len(a.Skins) > 1 {
		s := a.Skin
		for a.Skin == s {
			a.Skin = pick(a.Skins)
		}
	}
	a.Model = pick(skinModels[a.Skin])
	a.Items, a.Q, a.Cur, a.Todos = nil, nil, nil, nil
	a.Ctx, a.Cost, a.Tok = .04, 0, 0
	a.Launch = launchDur
	a.Left = ri(5, 9)
	a.Status = Idle
	a.Branch = "main"
}

var spinVerbs = strings.Fields("Cogitating Percolating Synthesizing Architecting Pondering Noodling Orchestrating Crunching Conjuring Simmering Ruminating Forging Computing Marinating Tinkering Transmuting Vibing Hatching Brewing Musing Wrangling Schlepping Combobulating Unfurling")

func (a *Agent) push(s ...*Step) { a.Q = append(a.Q, s...) }

func (a *Agent) sayStep(v *Vocab, p phrases) *Step {
	t := v.fill(a.W.say(p))
	return &Step{K: KSay, Text: t, Dur: .6 + float64(strW(t))/55}
}

func tool(name, arg string, dur float64, out ...string) *Step {
	return &Step{K: KTool, Tool: name, Arg: arg, Out: out, Dur: dur}
}

func (a *Agent) plan() {
	w, p := a.W, a.P
	noun := pick(p.Nouns)
	v := newVocab(p, noun)
	li := p.info()
	a.Task = v.fill(pick(commitT))
	a.Branch = pick([]string{"feat/", "fix/", "perf/", "refactor/"}) + strings.ReplaceAll(noun, " ", "-")

	prompt := v.fill(w.say(prompts))
	a.push(&Step{K: KPrompt, Text: prompt, Dur: 1 + float64(strW(prompt))/16})
	a.push(&Step{K: KThink, Text: v.fill(w.say(thoughts)), Dur: rf(2, 5)})
	a.push(a.sayStep(v, sayExplore))
	for range ri(2, 4) {
		a.push(a.explore(v))
	}
	if chance(.3) {
		a.push(a.subagents(v))
	}
	a.push(&Step{K: KThink, Text: v.fill(w.say(thoughts)), Dur: rf(2, 6)}, a.sayStep(v, sayFound))

	n := ri(3, 6)
	var todos []Todo
	seen := map[string]bool{}
	for len(todos) < n {
		t := v.fill(w.say(todoT))
		if !seen[t] {
			seen[t] = true
			todos = append(todos, Todo{T: t})
		}
	}
	todos[0].State = 1
	a.push(&Step{K: KTodo, Todos: todos, Dur: .5})

	for i := range n {
		if chance(.6) {
			a.push(a.sayStep(v, sayImpl))
		}
		for range ri(1, 3) {
			if chance(.3) {
				a.push(a.explore(v))
			}
			create := chance(.25)
			f := p.file(pick(v.nouns))
			d, pl, mi := genDiff(v, create)
			name := "Update"
			if create {
				name = "Write"
			}
			a.push(&Step{K: KEdit, Tool: name, Arg: f, Diff: d, Plus: pl, Minus: mi, Dur: .8 + float64(len(d))*.16})
		}
		if chance(.35) {
			a.push(tool("Bash", li.Lint, rf(1, 2.5), pick([]string{"All checks passed.", "0 warnings, 0 errors", "ok (" + rfs(.4, 6) + "s)"})))
		}
		if chance(.35) {
			a.push(a.test(v, true), &Step{K: KThink, Text: v.fill(w.say(thoughts)), Dur: rf(1.5, 4)}, a.sayStep(v, sayFail))
			d, pl, mi := genDiff(v, false)
			a.push(&Step{K: KEdit, Tool: "Update", Arg: p.file(noun), Diff: d, Plus: pl, Minus: mi, Dur: .8 + float64(len(d))*.16})
		}
		t := a.test(v, false)
		t.Advance = true
		if chance(.2) && i > 0 {
			a.push(&Step{K: KAsk, Text: t.Arg, Dur: rf(2.2, 4.5)})
		}
		a.push(t)
	}
	if chance(.6) {
		a.push(tool("Bash", li.Bench, rf(3, 6), benchOut(v)...))
	}
	msg := v.fill(pick(commitT))
	a.push(tool("Bash", `git add -A && git commit -m "`+msg+`"`, 1.2,
		fmt.Sprintf("[%s %s] %s", a.Branch, hexs(7), msg), fmt.Sprintf(" %d files changed, %d insertions(+), %d deletions(-)", ri(3, 24), ri(80, 1900), ri(20, 700))))
	if chance(.6) {
		a.push(tool("Bash", "git push -u origin HEAD && gh pr create --fill", 2.4, fmt.Sprintf("https://github.com/acme/%s/pull/%d", p.Name, ri(200, 9800))),
			tool("Bash", "gh pr checks --watch", rf(3, 7), "✓ build        "+rfs(1, 4)+"m", "✓ unit-tests   "+rfs(1, 6)+"m", "✓ e2e          "+rfs(3, 9)+"m", "✓ security     "+rfs(.3, 2)+"m"))
	}
	a.push(a.sayStep(v, sayDone), &Step{K: KDone}, &Step{K: KRest, Dur: rf(3, 7)})
}

func rfs(lo, hi float64) string { return fmt.Sprintf("%.1f", rf(lo, hi)) }

func (a *Agent) explore(v *Vocab) *Step {
	switch ri(0, 6) {
	case 0, 1:
		return tool("Read", v.fill("$F"), rf(.5, 1.2), fmt.Sprintf("Read %d lines", ri(60, 900)))
	case 2:
		n := ri(3, 6)
		var o []string
		for range n {
			o = append(o, v.fill("$F:")+fmt.Sprint(ri(10, 900))+": "+strings.TrimSpace(strings.Split(v.fill(pick(codeTs[v.p.Lang].stmts)), "\n")[0]))
		}
		return tool("Grep", v.fill(pick([]string{"$T", "$m", "TODO.*$w", "$v"})), rf(.5, 1.2), o...)
	case 3:
		var o []string
		for range ri(3, 5) {
			o = append(o, hexs(7)+" "+v.fill(pick(commitT)))
		}
		return tool("Bash", v.fill("git log --oneline -8 -- $F"), .8, o...)
	case 4:
		return tool("WebSearch", v.fill(pick([]string{"$N lock-free algorithm paper", "$N best practices", "$T memory layout benchmark", "$N numerical stability"})), rf(1.5, 3), fmt.Sprintf("Found %d results", ri(6, 18)))
	case 5:
		return tool("Bash", v.fill(pick([]string{"perf record -g ./target/bench $w && perf report --stdio", "samply record ./bench --filter $v", "hyperfine './run $w' --warmup 3"})), rf(1.5, 3),
			fmt.Sprintf("%5.2f%%  %s", rf(31, 58), v.fill("$m")), fmt.Sprintf("%5.2f%%  %s", rf(12, 28), v.fill("$m")), fmt.Sprintf("%5.2f%%  memcpy", rf(3, 9)), fmt.Sprintf("%5.2f%%  %s", rf(1, 3), v.fill("$m")))
	}
	return tool("Read", v.fill("$F"), rf(.4, .9), fmt.Sprintf("Read %d lines", ri(60, 900)))
}

var subNames = phrases{{
	"$N 호출부 전수 조사", "$O 테스트 공백 찾기", "$O 동시성 검토", "$N 벤치마크 설계", "선행 연구 조사", "$O 보안 점검", "마이그레이션 영향 분석",
}, {
	"Audit $N call sites", "Find $O test gaps", "Review $O concurrency", "Design $N benchmark", "Survey prior art", "Security pass on $O", "Assess migration impact",
}}

func (a *Agent) subagents(v *Vocab) *Step {
	s := &Step{K: KTask, Dur: rf(8, 16)}
	names := subNames[a.W.Lang]
	for _, i := range rand.Perm(len(names))[:ri(3, 5)] {
		s.Subs = append(s.Subs, &Sub{Name: v.fill(names[i]), End: rf(.55, .97), Act: v.fill("Read($F)")})
	}
	return s
}

func (a *Agent) test(v *Vocab, fail bool) *Step {
	s := tool("Bash", v.p.info().Test, rf(2, 4.5), testOut(v, fail)...)
	s.Fail = fail
	return s
}

func testOut(v *Vocab, fail bool) (o []string) {
	total := ri(48, 900)
	n := ri(4, 7)
	add := func(f string, x ...any) { o = append(o, fmt.Sprintf(f, x...)) }
	bad := -1
	if fail {
		bad = ri(1, n-1)
	}
	for i := range n {
		id := v.fill("$m_$w")
		switch v.p.Lang {
		case "rust", "wgsl":
			st := "PASS"
			if i == bad {
				st = "FAIL"
			}
			add("%s [%6.3fs] %s %s::%s", st, rf(.002, .9), v.p.Name, v.fill("$v"), id)
		case "go":
			st := "ok  "
			if i == bad {
				st = "FAIL"
			}
			add("%s %s/%s  %.3fs", st, v.p.Name, v.p.file(pick(v.nouns)), rf(.1, 4))
		case "ts":
			st := "✓"
			if i == bad {
				st = "✗"
			}
			add("%s %s (%d tests) %dms", st, strings.Replace(v.p.file(pick(v.nouns)), ".ts", ".test.ts", 1), ri(4, 40), ri(8, 640))
		case "py":
			dots := strings.Repeat(".", ri(14, 34))
			if i == bad {
				dots += "F" + strings.Repeat(".", 6)
			}
			add("tests/test_%s.py %s [%3d%%]", v.fill("$v"), dots, (i+1)*100/n)
		case "sv":
			st := "UVM_INFO"
			if i == bad {
				st = "UVM_ERROR"
			}
			add("%s @ %dns: uvm_test_top.env.sb [%s] %s", st, ri(1000, 99999), v.fill("$K"), v.fill("$b txns compared"))
		default:
			st := "Passed"
			if i == bad {
				st = "***Failed"
			}
			add("%3d/%d %s %s  %.2f sec", i*total/n+1, total, pad(id, 28), st, rf(.01, 1.4))
		}
	}
	if fail {
		add("assertion failed: left == right")
		add("  left: %s", v.fill("$b"))
		add(" right: %s", v.fill("$b"))
		add("%d passed, 1 failed in %.2fs", total-1, rf(1, 12))
	} else {
		add("%d passed, 0 failed in %.2fs", total, rf(1, 12))
	}
	return
}

func benchOut(v *Vocab) []string {
	var o []string
	for range ri(3, 4) {
		before := rf(80, 900)
		x := rf(1.6, 9)
		o = append(o, fmt.Sprintf("%s %7.1f ns → %6.1f ns   %.1fx faster", pad(v.fill("$m/$k"), 28), before, before/x, x))
	}
	return o
}

const maxItems = 120

func (a *Agent) add(s *Step) {
	a.Items = append(a.Items, s)
	if len(a.Items) > maxItems {
		a.Items = append([]*Step(nil), a.Items[len(a.Items)-maxItems*2/3:]...)
	}
}

func (a *Agent) Update(dt float64) {
	a.T += dt
	if a.Launch > 0 {
		a.Launch -= dt
		return
	}
	if a.Cur == nil {
		if a.ev != nil && a.ev != a.W.Ev {
			a.leave()
		}
		if a.ev != nil && a.evPhase >= 0 && a.evPhase != a.ev.Phase {
			a.Q = nil // events move on without waiting
		}
		if len(a.Q) == 0 && a.ev != nil {
			a.duty()
		} else if len(a.Q) == 0 {
			if a.Left <= 0 && !a.Worker {
				a.restart()
				return
			}
			a.Left--
			if a.Ctx > .82 {
				a.push(&Step{K: KCompact, Dur: 3})
			}
			a.plan()
		}
		a.Cur, a.Q = a.Q[0], a.Q[1:]
		a.begin(a.Cur)
	}
	c := a.Cur
	c.T += dt
	st := &a.W.Stats
	if a.Status == Working {
		a.TurnT += dt
		tk := rf(20, 260) * dt
		a.Tok += tk
		a.TurnTok += tk
		a.Ctx = min(.97, a.Ctx+tk/190000)
		usd := tk * 0.000038
		a.Cost += usd
		st.Tokens += tk * 14 // input and cache reads included
		st.Cost += usd
	}
	for _, s := range c.Subs {
		if c.p() < s.End && chance(dt*2.2) {
			s.Uses++
			v := newVocab(a.P, pick(a.P.Nouns))
			s.Act = v.fill(pick([]string{"Read($F)", "Grep($m)", "Bash(rg -n $T)", "Read($F)", "Update($F)"}))
		}
		if c.p() < s.End {
			s.Tok += rf(300, 2600) * dt
		}
	}
	if c.T >= c.Dur {
		a.finish(c)
		a.Cur = nil
	}
}

func (a *Agent) begin(s *Step) {
	a.Status = Working
	switch s.K {
	case KPrompt:
		a.Status = Idle
		a.Todos = nil
	case KThink:
		a.Verb = pick(spinVerbs)
		if a.Skin == SkOpen || a.Skin == SkAgy {
			a.add(s)
		}
	case KAsk:
		a.Status = Blocked
	case KRest:
		a.Status = DoneSt
	case KTodo:
		a.Todos = append([]Todo(nil), s.Todos...)
		if a.Skin != SkClaude {
			a.add(s)
		}
	case KDone:
		s.Text = dur(a.TurnT)
		a.add(s)
	default:
		a.add(s)
	}
}

func (a *Agent) finish(s *Step) {
	s.Done, s.cache = true, nil
	st := &a.W.Stats
	switch s.K {
	case KAsk: // Cur is nil until the next update, so do not leave the dialog open
		a.Status = Working
	case KPrompt:
		a.add(&Step{K: KUser, Text: s.Text, Done: true})
		a.TurnT, a.TurnTok = 0, 0
	case KEdit:
		st.LOC += int64(s.Plus)
		st.Del += int64(s.Minus)
	case KDone:
		st.Tasks++
		a.Todos = nil
	case KCompact:
		a.Ctx = .12
	case KTool:
		if strings.HasPrefix(s.Arg, "git add") {
			st.Commits++
		}
		if strings.HasPrefix(s.Arg, "git push") {
			st.PRs++
		}
		if s.Arg == a.P.info().Test {
			st.Tests += int64(ri(40, 900))
		}
	}
	if s.Advance {
		for i := range a.Todos {
			if a.Todos[i].State == 1 {
				a.Todos[i].State = 2
				if i+1 < len(a.Todos) {
					a.Todos[i+1].State = 1
				}
				break
			}
		}
		if a.Skin == SkCodex && len(a.Todos) > 0 {
			a.add(&Step{K: KTodo, Todos: append([]Todo(nil), a.Todos...), Done: true})
		}
	}
}

// Last describes the current action in one line, for dashboards.
func (a *Agent) Last() string {
	if a.Launch > 0 {
		return "$ " + skinCmd[a.Skin]
	}
	c := a.Cur
	if c == nil {
		return "…"
	}
	switch c.K {
	case KTool, KEdit:
		return c.Tool + "(" + c.Arg + ")"
	case KSay, KUser, KPrompt:
		return c.Text
	case KTask:
		return fmt.Sprintf("%d subagents", len(c.Subs))
	case KAsk:
		return "awaiting approval"
	case KRest, KDone:
		return "✓ " + a.Task
	case KCompact:
		return "compacting context"
	}
	return a.Verb + "…"
}
