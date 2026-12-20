//go:build !windows

package main

import (
	"os"
	"path/filepath"
)

func systemFontFiles() []string {
	home, _ := os.UserHomeDir()
	var out []string
	for _, d := range []string{filepath.Join(home, "Library", "Fonts"), "/Library/Fonts", filepath.Join(home, ".local", "share", "fonts"), "/usr/share/fonts"} {
		out = append(out, listFonts(d, true)...)
	}
	return out
}
