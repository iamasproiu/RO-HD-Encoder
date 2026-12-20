package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func checkUpdates() func() {
	var r struct {
		Tag string `json:"tag_name"`
	}
	err := fetchJSON("https://api.github.com/repos/"+repo+"/releases/latest", &r)
	if err != nil {
		gh := filepath.Join(os.Getenv("ProgramFiles"), "GitHub CLI", "gh.exe")
		if _, e := os.Stat(gh); e == nil && filepath.IsAbs(gh) {
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			cmd := commandContext(ctx, gh, "release", "view", "--repo", "github.com/"+repo, "--json", "tagName", "--jq", ".tagName")
			cmd.Stdin = nil
			if b, e := cmd.Output(); e == nil && len(b) > 0 {
				r.Tag = strings.TrimSpace(string(b))
				err = nil
			}
		}
	}
	return func() {
		question := "Nu am putut verifica automat. Deschizi GitHub Releases în browser? Pentru un proiect privat, conectează-te pe GitHub."
		if err == nil {
			if !newer(r.Tag, version) {
				alert("Versiunea " + version + " este la zi.")
				return
			}
			question = "Versiunea " + r.Tag + " este disponibilă. Deschizi pagina de descărcare?"
		}
		if w("MessageBoxW", win, ptr(str(question)), ptr(str("RO HD Encoder")), 0x24) == 6 {
			link := str("https://github.com/" + repo + "/releases")
			if call(sh, "ShellExecuteW", win, 0, ptr(link), 0, 0, 1) <= 32 {
				alert("Nu am putut deschide browserul.")
			}
			runtime.KeepAlive(link)
		}
	}
}
