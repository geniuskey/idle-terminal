//go:build ignore

// Builds the website into dist/: go run web/build.go
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	base   = "https://pages.euiyun.com/idle-terminal/"
	module = "github.com/geniuskey/idle-terminal"
)

type Lang struct {
	Code, Name, OG, Path, Title, Desc, H1, Sub, Run, Install, Skip, Language string
	Pause, Play, Resize, LevelsLabel, Loading, Failed, Climb                 string
	Levels, Facts                                                            [][2]string
	FactsH, InstH, InstP, Copy, Copied, KeysH, KeysNote, Note, Source, Also  string
	Direct, Unsigned, WithGo                                                 string
	Keys                                                                     []string
}

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func write(name string, b []byte) {
	p := filepath.Join("dist", name)
	must(0, os.MkdirAll(filepath.Dir(p), 0o755))
	must(0, os.WriteFile(p, b, 0o644))
}

func main() {
	log.SetFlags(0)
	var all []Lang
	d := json.NewDecoder(bytes.NewReader(must(os.ReadFile("web/i18n.json"))))
	d.DisallowUnknownFields()
	must(0, d.Decode(&all))
	for _, l := range all {
		if len(l.Levels) != 5 || len(l.Facts) != 4 || len(l.Keys) != 8 || l.Failed == "" || l.Also == "" || strings.Count(l.Direct, "{}") != 1 || l.Unsigned == "" || l.WithGo == "" {
			log.Fatalf("i18n: %s is incomplete", l.Code)
		}
	}
	must(0, os.RemoveAll("dist"))
	sum := sha256.New()

	tmp := filepath.Join(must(os.MkdirTemp("", "idle")), "idle.wasm")
	defer os.RemoveAll(filepath.Dir(tmp))
	c := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", tmp, ".")
	c.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	c.Stderr = os.Stderr
	must(0, c.Run())
	var gz bytes.Buffer
	z := must(gzip.NewWriterLevel(&gz, gzip.BestCompression))
	wasm := must(os.ReadFile(tmp))
	must(z.Write(wasm))
	must(0, z.Close())
	sum.Write(wasm)
	write("idle.wasm.gz", gz.Bytes())

	goroot := strings.TrimSpace(string(must(exec.Command("go", "env", "GOROOT").Output())))
	write("wasm_exec.js", must(os.ReadFile(filepath.Join(goroot, "lib/wasm/wasm_exec.js"))))
	for _, f := range must(os.ReadDir("web/static")) {
		b := must(os.ReadFile(filepath.Join("web/static", f.Name())))
		sum.Write(b)
		write(f.Name(), b)
	}

	t := template.Must(template.New("template.html").Funcs(template.FuncMap{"inc": func(i int) int { return i + 1 }}).ParseFiles("web/template.html"))
	var sm strings.Builder
	sm.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\" xmlns:xhtml=\"http://www.w3.org/1999/xhtml\">\n")
	for _, l := range all {
		root := "./"
		if l.Path != "" {
			root = "../"
		}
		before, after, _ := strings.Cut(l.Direct, "{}")
		var b bytes.Buffer
		must(0, t.Execute(&b, map[string]any{
			"L": l, "All": all, "Base": base, "Root": root, "Module": module, "Repo": "https://" + module,
			"Direct": [2]string{before, after},
			"Cmds": [][2]string{
				{"macOS / Linux", "curl -fsSL " + base + "install.sh | sh"},
				{"Homebrew", "brew install geniuskey/tap/idle-terminal"},
				{"Windows PowerShell", "irm " + base + "install.ps1 | iex"},
			},
			"V":    fmt.Sprintf("%x", sum.Sum(nil))[:10],
			"Keys": [][]string{{"1", "2", "3", "4", "5"}, {"a"}, {"n"}, {"e"}, {"+", "-"}, {"space"}, {"l"}, {"q"}},
			"LD": map[string]any{
				"@context": "https://schema.org", "@type": "SoftwareApplication", "name": "idle-terminal", "url": base + l.Path,
				"description": l.Desc, "inLanguage": l.Code, "image": base + "og.png", "applicationCategory": "EntertainmentApplication",
				"operatingSystem": "macOS, Linux, Windows, Web", "offers": map[string]any{"@type": "Offer", "price": "0", "priceCurrency": "USD"},
			},
		}))
		write(l.Path+"index.html", b.Bytes())
		fmt.Fprintf(&sm, "  <url><loc>%s%s</loc>", base, l.Path)
		for _, a := range all {
			fmt.Fprintf(&sm, "<xhtml:link rel=\"alternate\" hreflang=\"%s\" href=\"%s%s\"/>", a.Code, base, a.Path)
		}
		fmt.Fprintf(&sm, "<xhtml:link rel=\"alternate\" hreflang=\"x-default\" href=\"%s\"/></url>\n", base)
	}
	sm.WriteString("</urlset>\n")
	write("sitemap.xml", []byte(sm.String()))
	fmt.Printf("dist: %d pages, wasm %d kB gzipped\n", len(all), gz.Len()>>10)
}
