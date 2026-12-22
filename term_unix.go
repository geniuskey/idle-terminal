//go:build !windows && !js

package main

import (
	"os/exec"
	"runtime"
	"strings"
)

func enableVT() {}

// sysLang returns the first language chosen in macOS, such as ko-KR. Terminals there
// often leave the locale variables unset. Elsewhere those variables are all there is.
func sysLang() string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	out, _ := exec.Command("defaults", "read", "-g", "AppleLanguages").Output()
	for _, l := range strings.Split(string(out), "\n") { // ( "ko-KR", "en-KR" ), one per line
		if l = strings.Trim(l, " \t\r(),\""); l != "" {
			return l
		}
	}
	return ""
}
