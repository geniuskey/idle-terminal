package main

import (
	"fmt"
	"math/rand/v2"
)

// App owns the current scene and everything the keyboard can change.
type App struct {
	W      World
	Level  int
	Auto   bool // tour through all levels
	Speed  float64
	Paused bool
	Help   bool

	scene  Scene
	left   float64 // seconds until the scene changes
	evLeft float64 // seconds until something happens
	evNext EvKind
	toast  string
	toastT float64
	wipe   float64 // transition progress, 1 → 0
	old    *Buf
	last   *Buf
	hash   uint32
	title  string
}

func newApp(level, lang int, speed float64) *App {
	a := &App{Level: level, Auto: level == 0, Speed: speed}
	a.W.Lang = lang
	a.evLeft, a.evNext = rf(90, 180), EvKind(rand.IntN(int(evKinds)))
	if a.Auto {
		a.Level = 1
	}
	a.newScene()
	a.wipe = 0
	return a
}

func (a *App) newScene() {
	a.scene = newScene(&a.W, a.Level)
	a.left = rf(240, 420)
	if a.Auto {
		a.left = rf(100, 190)
	}
	if a.W.Ev != nil { // an event outlives the scene it started in
		a.scene.Rally()
	}
	a.old, a.wipe, a.hash = a.last, 1, rand.Uint32()|1
	a.title = "idle-terminal · " + levelNames[1][a.Level-1]
}

// startEvent replaces the current event, if any, with one of the next kind.
func (a *App) startEvent() {
	a.W.Ev = newEvent(a.evNext, a.scene.Project())
	a.evNext = (a.evNext + 1) % evKinds
	a.scene.Rally()
}

func (a *App) say(s string) { a.toast, a.toastT = s, 2.5 }

func (a *App) setLevel(l int) {
	a.Level = clamp(l, 1, 5)
	a.newScene()
	m := ""
	if a.Auto {
		m = a.W.tr("자동 투어 · ", "auto tour · ")
	}
	a.say(fmt.Sprintf("%sLEVEL %d  %s", m, a.Level, levelNames[a.W.Lang][a.Level-1]))
}

// Tick advances real time by dt seconds.
func (a *App) Tick(dt float64) {
	a.toastT -= dt
	a.wipe = max(0, a.wipe-dt*1.8)
	if a.Paused {
		return
	}
	a.W.Stats.Uptime += dt
	d := dt * a.Speed
	for d > 0 { // keep simulation steps small at high speeds
		if a.W.Ev != nil {
			if a.W.Ev.Update(min(d, .2)); a.W.Ev.Over {
				a.W.Ev, a.evLeft = nil, rf(180, 360)
			}
		}
		a.scene.Update(min(d, .2))
		d -= .2
	}
	if a.W.Ev != nil { // stay until it is over
		return
	}
	if a.evLeft -= dt; a.evLeft < 0 {
		a.startEvent()
		return
	}
	if a.left -= dt; a.left < 0 {
		if a.Auto {
			a.setLevel(a.Level%5 + 1)
			a.toastT = 0
		} else {
			a.newScene()
		}
	}
}

func (a *App) Draw(b *Buf) {
	b.clear()
	v := b.view()
	if v.W < 20 || v.H < 5 {
		v.Text(0, 0, "idle-terminal", fg(cDim))
		return
	}
	if e := a.W.Ev; e != nil && v.H >= 8 {
		a.scene.Draw(v.Sub(0, 1, v.W, v.H-1))
		e.strip(v.Sub(0, 0, v.W, 1), &a.W)
	} else {
		a.scene.Draw(v)
	}
	if a.wipe > 0 && a.old != nil && a.old.W == b.W && a.old.H == b.H {
		// dissolve: keep each old cell until its random threshold passes
		for y := range b.H {
			for x := 0; x+1 < b.W; x += 2 {
				i := y*b.W + x
				h := (uint32(i)*2654435761 ^ a.hash) * 2246822519 >> 16
				if float64(h)/65536 < a.wipe {
					for k := range 2 {
						if r := a.old.C[i+k].R; r != 0 && runeW(r) == 1 {
							v.Set(x+k, y, r, a.old.C[i+k].S)
						}
					}
				}
			}
		}
	}
	if a.W.Ev != nil {
		a.W.Ev.ring(b)
		a.W.Ev.launch(v)
	}
	if a.Help {
		a.help(v)
	} else if a.toastT > 0 {
		w := strW(a.toast) + 6
		t := v.Sub(max(0, (v.W-w)/2), v.H/2-1, w, 3)
		t.Fill(hex(0x1a1430))
		t.Box("", fg(cPurple), fg(cPurple), true)
		t.Text(3, 1, a.toast, fg(hex(0xffffff)).bold())
	}
	if a.last == nil || len(a.last.C) != len(b.C) || a.last.W != b.W {
		a.last = newBuf(b.W, b.H)
	}
	copy(a.last.C, b.C)
}

func (a *App) help(v View) {
	rows := [][2]string{
		{"1", levelNames[a.W.Lang][0]}, {"2", levelNames[a.W.Lang][1]}, {"3", levelNames[a.W.Lang][2]}, {"4", levelNames[a.W.Lang][3]}, {"5", levelNames[a.W.Lang][4]},
		{"a", a.W.tr("자동 투어 (전 단계 순환)", "auto tour through all levels")},
		{"n", a.W.tr("다음 장면", "next scene")},
		{"e", a.W.tr("돌발 이벤트 (누를 때마다 다른 사건)", "start an event, another kind each time")},
		{"+ / -", a.W.tr(fmt.Sprintf("속도 (%.2gx)", a.Speed), fmt.Sprintf("speed (%.2gx)", a.Speed))},
		{"space", a.W.tr("일시 정지", "pause")},
		{"l", a.W.tr("한국어 / English", "English / 한국어")},
		{"q", a.W.tr("종료", "quit")},
	}
	w, h := min(48, v.W), min(len(rows)+4, v.H)
	p := v.Sub((v.W-w)/2, (v.H-h)/2, w, h)
	p.Fill(hex(0x14121f))
	in := p.Box("idle-terminal", fg(cPurple), fg(hex(0xffffff)).bold(), true)
	for i, r := range rows {
		in.Text(3, i+1, r[0], fg(cYellow).bold())
		in.Text(12, i+1, r[1], fg(cWhite))
	}
}

// Key handles one key press and reports whether to quit.
func (a *App) Key(k byte) bool {
	switch k {
	case 'q', 'Q', 3, 4:
		return true
	case '1', '2', '3', '4', '5':
		a.Auto = false
		a.setLevel(int(k - '0'))
	case 'a', 'A', '0':
		a.Auto = !a.Auto
		a.left = min(a.left, 120)
		a.say(map[bool]string{true: a.W.tr("자동 투어 켜짐", "auto tour on"), false: a.W.tr("현재 단계 고정", "staying on this level")}[a.Auto])
	case 'n', 'N', '\t', '\r':
		if a.Auto {
			a.setLevel(a.Level%5 + 1)
		} else {
			a.newScene()
		}
	case 'e', 'E':
		a.startEvent()
	case '+', '=':
		a.Speed = min(8, a.Speed*1.25)
		a.say(fmt.Sprintf("%.2gx", a.Speed))
	case '-', '_':
		a.Speed = max(.2, a.Speed/1.25)
		a.say(fmt.Sprintf("%.2gx", a.Speed))
	case ' ':
		a.Paused = !a.Paused
		a.say(map[bool]string{true: a.W.tr("일시 정지", "paused"), false: a.W.tr("재개", "resumed")}[a.Paused])
	case 'l', 'L':
		a.W.Lang = 1 - a.W.Lang
		a.say([]string{"한국어", "English"}[a.W.Lang])
	case '?', 'h', 'H':
		a.Help = !a.Help
	case 27:
		a.Help = false
	}
	return false
}
