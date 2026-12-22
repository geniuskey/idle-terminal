//go:build !js

// idle-terminal: a terminal that looks like it is always busy building software with AI agents.
// Everything on screen is generated locally. It makes no network requests and touches no files.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"
)

func trueColor(mode string) bool {
	if mode != "auto" {
		return mode != "256"
	}
	ct := os.Getenv("COLORTERM")
	return ct == "truecolor" || ct == "24bit" || os.Getenv("WT_SESSION") != "" || runtime.GOOS == "windows"
}

// version is the release tag, or what Go derives from git for other builds.
func version() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
		return bi.Main.Version
	}
	return "(devel)"
}

// pickLang is ko on Korean systems and en everywhere else. The usual locale variables
// win over sys, the language of the operating system, unless they name no language.
func pickLang(env func(string) string, sys func() string) string {
	l := ""
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if l = env(k); l != "" {
			break
		}
	}
	l, _, _ = strings.Cut(l, ".")
	if l == "" || l == "C" || l == "POSIX" {
		l = sys()
	}
	l = strings.ReplaceAll(strings.ToLower(l), "-", "_")
	if l == "ko" || strings.HasPrefix(l, "ko_") {
		return "ko"
	}
	return "en"
}

func main() {
	level := flag.Int("level", 0, "1-5 stays on one level; 0 tours through all of them")
	lang := flag.String("lang", "auto", "language of prompts and replies: ko, en or auto (the system language)")
	speed := flag.Float64("speed", 1, "simulation speed, 0.2-8")
	fps := flag.Int("fps", 20, "frames per second, 2-60")
	color := flag.String("color", "auto", "auto, true or 256")
	awake := flag.Bool("awake", false, "keep the display from sleeping (macOS, uses caffeinate)")
	snap := flag.String("snapshot", "", "print one frame as WIDTHxHEIGHT and exit")
	ver := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *ver {
		fmt.Println("idle-terminal", version())
		return
	}
	if *lang == "auto" {
		*lang = pickLang(os.Getenv, sysLang)
	}
	if *level < 0 || *level > 5 || (*lang != "ko" && *lang != "en") || (*color != "auto" && *color != "true" && *color != "256") {
		fmt.Fprintln(os.Stderr, "idle-terminal: invalid -level, -lang or -color")
		flag.Usage()
		os.Exit(2)
	}
	li := 0
	if *lang == "en" {
		li = 1
	}
	app := newApp(*level, li, min(8, max(.2, *speed)))
	if *snap != "" {
		if err := snapshot(app, *snap); err != nil {
			fmt.Fprintln(os.Stderr, "idle-terminal:", err)
			os.Exit(2)
		}
		return
	}
	if err := run(app, time.Second/time.Duration(clamp(*fps, 2, 60)), trueColor(*color), *awake); err != nil {
		fmt.Fprintln(os.Stderr, "idle-terminal:", err)
		os.Exit(1)
	}
}

func snapshot(app *App, size string) error {
	ws, hs, _ := strings.Cut(size, "x")
	w, e1 := strconv.Atoi(ws)
	h, e2 := strconv.Atoi(hs)
	if e1 != nil || e2 != nil || w < 1 || h < 1 || w > 1000 || h > 1000 {
		return errors.New("-snapshot needs a size like 160x45")
	}
	for range 400 {
		app.scene.Update(.1)
	}
	b := newBuf(w, h)
	app.Draw(b)
	r := Renderer{truecolor: true}
	os.Stdout.Write(r.Frame(b))
	fmt.Printf("\x1b[%d;1H\n", h)
	return nil
}

func run(app *App, frame time.Duration, truecolor, awake bool) error {
	in, out := int(os.Stdin.Fd()), int(os.Stdout.Fd())
	if !term.IsTerminal(in) || !term.IsTerminal(out) {
		return errors.New("needs an interactive terminal (try -snapshot 160x45 for one frame)")
	}
	enableVT()
	st, err := term.MakeRaw(in)
	if err != nil {
		return err
	}
	// Restored on every exit path, panics included.
	defer func() {
		os.Stdout.WriteString("\x1b[?2026l\x1b[0m\x1b[?7h\x1b[?25h\x1b[?1049l\x1b[23;0t")
		_ = term.Restore(in, st)
	}()
	os.Stdout.WriteString("\x1b[22;0t\x1b[?1049h\x1b[?25l\x1b[?7l")

	if awake && runtime.GOOS == "darwin" {
		c := exec.Command("caffeinate", "-di", "-w", strconv.Itoa(os.Getpid()))
		if c.Start() == nil {
			go func() { _ = c.Wait() }()
		}
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	keys := make(chan []byte)
	go func() {
		for {
			b := make([]byte, 64)
			n, err := os.Stdin.Read(b)
			if err != nil {
				return
			}
			keys <- b[:n]
		}
	}()

	tick := time.NewTicker(frame)
	defer tick.Stop()
	app.say(app.W.tr("1-5 난이도 · a 자동 투어 · ? 도움말", "1-5 level · a auto tour · ? help"))
	rend := &Renderer{truecolor: truecolor}
	var buf *Buf
	title := ""
	last := time.Now()
	for {
		select {
		case <-sig:
			return nil
		case b := <-keys:
			if len(b) > 1 && b[0] == 27 { // arrow keys and other sequences
				continue
			}
			for _, k := range b {
				if app.Key(k) {
					return nil
				}
			}
		case now := <-tick.C:
			// Polling the size works the same on every OS and cannot miss a resize.
			w, h, err := term.GetSize(out)
			if err != nil || w < 1 || h < 1 {
				continue
			}
			if buf == nil || buf.W != w || buf.H != h {
				buf = newBuf(w, h)
			}
			app.Tick(min(.25, now.Sub(last).Seconds())) // clamp: the machine may have slept
			last = now
			app.Draw(buf)
			if app.title != title {
				title = app.title
				os.Stdout.WriteString("\x1b]0;" + title + "\x07")
			}
			if f := rend.Frame(buf); f != nil {
				if _, err := os.Stdout.Write(f); err != nil {
					return nil // the terminal is gone
				}
			}
		}
	}
}
