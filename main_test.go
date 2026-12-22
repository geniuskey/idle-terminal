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
