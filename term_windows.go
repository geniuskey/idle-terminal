//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// enableVT turns on ANSI escape processing for the classic Windows console.
func enableVT() {
	h := windows.Handle(os.Stdout.Fd())
	var m uint32
	if windows.GetConsoleMode(h, &m) == nil {
		_ = windows.SetConsoleMode(h, m|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING|windows.ENABLE_PROCESSED_OUTPUT)
	}
	_ = windows.SetConsoleOutputCP(65001)
}
