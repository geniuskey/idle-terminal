//go:build js

package main

import (
	"encoding/binary"
	"syscall/js"
)

// settle skips the launch of a solo session, which would look like an empty demo.
func settle(a *App) {
	if a.Level == 1 {
		for range 150 {
			a.scene.Update(.2)
		}
	}
}

// The browser build exposes globalThis.idle; web/term.js draws the cells on a canvas.
//
//	idle.create(level, lang) → id
//	idle.frame(id, cols, rows, dt, Uint8Array) → current level; fills 12 bytes per cell
//	idle.level(id, n), idle.key(id, code) → true when the key asks to quit
func main() {
	var apps []*App
	var bufs []*Buf
	var raw []byte
	fn := func(f func(a []js.Value) any) js.Func {
		return js.FuncOf(func(_ js.Value, a []js.Value) any { return f(a) })
	}
	js.Global().Set("idle", map[string]any{
		"create": fn(func(a []js.Value) any {
			apps = append(apps, newApp(clamp(a[0].Int(), 0, 5), clamp(a[1].Int(), 0, 1), 1))
			bufs = append(bufs, nil)
			settle(apps[len(apps)-1])
			return len(apps) - 1
		}),
		"frame": fn(func(a []js.Value) any {
			i, w, h := a[0].Int(), clamp(a[1].Int(), 1, 600), clamp(a[2].Int(), 1, 300)
			if bufs[i] == nil || bufs[i].W != w || bufs[i].H != h {
				bufs[i] = newBuf(w, h)
			}
			app, b := apps[i], bufs[i]
			app.Tick(min(.25, a[3].Float()))
			app.Draw(b)
			if n := w * h * 12; len(raw) < n {
				raw = make([]byte, n)
			}
			for j, c := range b.C {
				binary.LittleEndian.PutUint32(raw[j*12:], uint32(c.R))
				// colors use bits 0-24, attributes sit above them
				binary.LittleEndian.PutUint32(raw[j*12+4:], uint32(c.S.Fg)|uint32(c.S.At)<<25)
				binary.LittleEndian.PutUint32(raw[j*12+8:], uint32(c.S.Bg))
			}
			js.CopyBytesToJS(a[4], raw[:w*h*12])
			return app.Level
		}),
		"level": fn(func(a []js.Value) any {
			app := apps[a[0].Int()]
			app.Auto = false
			app.setLevel(a[1].Int())
			settle(app)
			app.toastT = 0 // the page already names the level
			return nil
		}),
		"key": fn(func(a []js.Value) any { return apps[a[0].Int()].Key(byte(a[1].Int())) }),
	})
	if ready := js.Global().Get("idleReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
	select {}
}
