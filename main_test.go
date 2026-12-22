package main

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// emu is a minimal terminal: enough to replay what Renderer emits.
type emu struct {
	w, h, x, y int
	c          []rune
}

func (e *emu) write(t *testing.T, b []byte) {
	for len(b) > 0 {
		if b[0] == 27 {
			i := 2
			for b[i] < '@' || b[i] > '~' {
				i++
			}
			arg := string(b[2:i])
			switch b[i] {
			case 'H':
				p := strings.Split(arg, ";")
				e.y, _ = strconv.Atoi(p[0])
				e.x, _ = strconv.Atoi(p[1])
				e.x--
				e.y--
			case 'J':
				for i := range e.c {
					e.c[i] = ' '
				}
			}
			b = b[i+1:]
			continue
		}
		r, n := utf8.DecodeRune(b)
		b = b[n:]
		if e.x+runeW(r) > e.w || e.y >= e.h {
			t.Fatalf("wrote %q outside the screen at %d,%d", r, e.x, e.y)
		}
		i := e.y*e.w + e.x
		if e.c[i] == 0 { // a real terminal erases both halves of a split wide character
			e.c[i-1] = ' '
		}
		last := i + runeW(r)
		if e.x+runeW(r) < e.w && e.c[last] == 0 {
			e.c[last] = ' '
		}
		e.c[i] = r
		if runeW(r) == 2 {
			e.c[i+1] = 0
		}
		e.x += runeW(r)
	}
}

// Replaying the diffs must reproduce every frame, across resizes and wide characters.
func TestRendererMatchesTerminal(t *testing.T) {
	for level := 1; level <= 5; level++ {
		t.Run(fmt.Sprint(level), func(t *testing.T) {
			t.Parallel()
			a := newApp(level, 0, 3)
			r := &Renderer{truecolor: true}
			var b *Buf
			var e *emu
			for i := range 500 {
				if i%50 == 0 {
					b = newBuf(ri(20, 220), ri(5, 60))
					e = &emu{w: b.W, h: b.H, c: make([]rune, b.W*b.H)}
				}
				if i%120 == 100 {
					a.Key('n')
				}
				if i%120 == 40 {
					a.Key('e')
				}
				a.Tick(.05)
				a.Draw(b)
				e.write(t, r.Frame(b))
				for j, c := range b.C {
					if e.c[j] != c.R {
						t.Fatalf("frame %d (%dx%d): cell %d,%d is %q, want %q", i, b.W, b.H, j%b.W, j/b.W, e.c[j], c.R)
					}
				}
			}
		})
	}
}

// Days of virtual time per level, with random terminal sizes, must not panic or grow.
func TestSoak(t *testing.T) {
	const days = 3
	for level := 0; level <= 5; level++ {
		t.Run(fmt.Sprint(level), func(t *testing.T) {
			t.Parallel()
			a := newApp(level, level%2, 1)
			for i := range days * 86400 * 5 {
				a.Tick(.2)
				if i%1500 == 0 {
					a.Draw(newBuf(ri(1, 260), ri(1, 80)))
				}
			}
			if a.W.Stats.Tasks == 0 || a.W.Stats.LOC == 0 {
				t.Fatal("nothing was developed")
			}
			t.Logf("%+v", a.W.Stats)
		})
	}
}

// Every kind of event must play through on every level and hand the agents back.
func TestEventsRunTheirCourse(t *testing.T) {
	for level := 1; level <= 5; level++ {
		for k := range evKinds {
			t.Run(fmt.Sprintf("%d-%d", level, k), func(t *testing.T) {
				t.Parallel()
				a := newApp(level, level%2, 1)
				a.evNext = k
				a.Key('e')
				e := a.W.Ev
				if e == nil || e.Kind != k {
					t.Fatalf("got event %+v, want kind %d", e, k)
				}
				seen := map[int]bool{}
				for i := 0; a.W.Ev == e; i++ {
					if i > 2000 {
						t.Fatalf("still in phase %d after %.0f s", e.Phase, e.T)
					}
					seen[e.Phase] = true
					if i == 150 { // the event follows into a new scene
						a.Key('n')
						if a.W.Ev != e {
							t.Fatal("a new scene ended the event")
						}
					}
					if i%7 == 0 {
						a.Draw(newBuf(ri(1, 260), ri(1, 80)))
					}
					a.Tick(.1)
				}
				if len(seen) != len(e.def().phases) {
					t.Errorf("saw %d of %d phases", len(seen), len(e.def().phases))
				}
				if a.W.Ev != nil {
					t.Fatal("another event started right away")
				}
				for range 200 {
					a.Tick(.1)
				}
				for _, x := range agentsOf(a.scene) {
					if x.ev != nil {
						t.Errorf("%s is still on duty", x.Task)
					}
				}
			})
		}
	}
}

func agentsOf(s Scene) (o []*Agent) {
	add := func(ps []Pane) {
		for _, p := range ps {
			if p.A != nil {
				o = append(o, p.A)
			}
		}
	}
	switch s := s.(type) {
	case *Solo:
		o = append(o, s.a)
	case *Tmux:
		add(s.panes)
	case *Herdr:
		for _, h := range s.spaces {
			add(h.panes)
		}
	case *Orch:
		o = append(append(o, s.workers...), s.lead)
	case *Sing:
		o = append(o, s.agents...)
	}
	return
}

// Events also start on their own, and the tour goes on afterwards.
func TestEventsStartOnTheirOwn(t *testing.T) {
	a := newApp(0, 0, 1)
	kinds, levels := map[EvKind]bool{}, map[int]bool{}
	for range 3600 * 5 {
		a.Tick(.2)
		levels[a.Level] = true
		if a.W.Ev != nil {
			kinds[a.W.Ev.Kind] = true
		}
	}
	if len(kinds) != int(evKinds) || len(levels) != 5 {
		t.Fatalf("one hour showed events %v on levels %v", kinds, levels)
	}
}

func TestMemoryIsBounded(t *testing.T) {
	a := newApp(5, 0, 1)
	heap := func(sec int) uint64 {
		for range sec * 5 {
			a.Tick(.2)
		}
		a.Draw(newBuf(200, 60))
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	h1, h2 := heap(4000), heap(20000)
	t.Logf("heap after 1h: %d kB, after 6.7h: %d kB", h1>>10, h2>>10)
	if h2 > h1*2+4<<20 {
		t.Fatalf("heap grew from %d to %d", h1, h2)
	}
}

func TestTemplatesAreFilled(t *testing.T) {
	slot := regexp.MustCompile(`\$[A-Za-z]`)
	allowed := regexp.MustCompile(`\$clog2|\$bits|\$\{|\$0`)
	var all []string
	for _, p := range []phrases{prompts, sayExplore, sayFound, sayImpl, sayFail, sayDone, todoT, thoughts, subNames} {
		all = append(append(all, p[0]...), p[1]...)
	}
	all = append(append(all, commitT...), codeComments...)
	for i := range projects {
		p := &projects[i]
		c, ok := codeTs[p.Lang]
		if _, ok2 := langs[p.Lang]; !ok || !ok2 {
			t.Fatalf("%s: unknown language %q", p.Name, p.Lang)
		}
		for k := range evKinds {
			e := newEvent(k, p)
			for l := range 2 {
				var ev []string
				ev = append(ev, e.def().prompt[l]...)
				for _, ph := range e.def().phases {
					if len(ph.say[l]) == 0 || len(ph.bus[l]) == 0 || ph.name[l] == "" {
						t.Fatalf("event %d: a phase has no text", k)
					}
					ev = append(append(ev, ph.say[l]...), ph.bus[l]...)
				}
				for _, s := range ev {
					if g := e.fill(s); slot.MatchString(g) || strings.ContainsAny(g, "{}") {
						t.Errorf("event %d: unfilled slot in %q", k, g)
					}
				}
			}
		}
		for _, s := range append(append(append(append([]string{}, all...), c.heads...), c.stmts...), c.tails...) {
			if g := newVocab(p, pick(p.Nouns)).fill(s); slot.MatchString(allowed.ReplaceAllString(g, "")) {
				t.Errorf("%s: unfilled slot in %q", p.Name, g)
			}
		}
	}
}

func TestWrapFits(t *testing.T) {
	for range 3000 {
		w := ri(6, 80)
		s := newVocab(&projects[rand.IntN(len(projects))], "page table").fill(pick(prompts[rand.IntN(2)]))
		for _, l := range wrap(sp("❯ ", Style{}), sp("  ", Style{}), one(s), w) {
			n := 0
			for _, x := range l.S {
				n += strW(x.T)
			}
			if n > w {
				t.Fatalf("line of %d columns in width %d: %+v", n, w, l)
			}
		}
	}
}

func TestPickLang(t *testing.T) {
	for _, c := range []struct{ all, msg, lang, sys, want string }{
		{"", "", "ko_KR.UTF-8", "", "ko"},
		{"", "", "ko", "", "ko"},
		{"", "", "en_US.UTF-8", "ko-KR", "en"},
		{"C", "", "ko_KR.UTF-8", "", "en"},
		{"", "", "C.UTF-8", "ko-KR", "ko"},
		{"", "", "POSIX", "en-KR", "en"},
		{"", "ko_KR", "en_US.UTF-8", "", "ko"},
		{"", "", "", "ko-KR", "ko"},
		{"", "", "", "de-DE", "en"},
		{"", "", "kok_IN", "", "en"}, // Konkani
		{"", "", "", "", "en"},
	} {
		env := map[string]string{"LC_ALL": c.all, "LC_MESSAGES": c.msg, "LANG": c.lang}
		if got := pickLang(func(k string) string { return env[k] }, func() string { return c.sys }); got != c.want {
			t.Errorf("%+v: got %s", c, got)
		}
	}
}
