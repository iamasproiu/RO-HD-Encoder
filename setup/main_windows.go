package main

import (
	"archive/zip"

	"embed"
	"fmt"

	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed encoder.exe rohdlogo_liquid.svg
var files embed.FS

// registerOpenWith adds "Deschide cu RO HD Encoder" to the Explorer context
// menu of video files, for the current user only.
func registerOpenWith(app string) {
	for _, ext := range []string{".mkv", ".mp4", ".avi", ".mov", ".m4v", ".ts", ".webm"} {
		key := `HKCU\Software\Classes\SystemFileAssociations\` + ext + `\shell\ROHDEncoder`
		for _, args := range [][]string{
			{"add", key, "/ve", "/d", "Deschide cu RO HD Encoder", "/f"},
			{"add", key, "/v", "Icon", "/d", app, "/f"},
			{"add", key, "/v", "MultiSelectModel", "/d", "Player", "/f"},
			{"add", key + `\command`, "/ve", "/d", `"` + app + `" "%1"`, "/f"},
		} {
			c := exec.Command("reg.exe", args...)
			if c.Run() != nil {
				fmt.Println("Meniul Deschide cu nu a putut fi adăugat pentru", ext)
				return
			}
		}
	}
	fmt.Println("Am adăugat Deschide cu RO HD Encoder în meniul de clic dreapta.")
}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func main() {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println("Eroare:", e, "\nApasă Enter pentru a închide.")
			fmt.Scanln()
			os.Exit(1)
		}
	}()
	fmt.Println("RO HD Encoder | Instalare Windows x64\nÎnchide aplicația înainte de actualizare.")
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		panic("Lipsește LOCALAPPDATA")
	}
	root := filepath.Join(base, "Programs", "RO HD Encoder")
	must(os.MkdirAll(root, 0755))
	dir, e := os.MkdirTemp(root, "install-")
	must(e)
	defer os.RemoveAll(dir)
	archive := filepath.Join(dir, "ffmpeg.zip")
	fmt.Println("Se descarcă ultima versiune stabilă de FFmpeg și FFprobe de la gyan.dev ...")
	must(downloadLatest(archive, releaseClient()))
	fmt.Println("Se verifică executabilele ...")
	z, e := zip.OpenReader(archive)
	must(e)
	defer z.Close()
	for _, f := range z.File {
		n := filepath.Base(f.Name)
		if n == "ffmpeg.exe" || n == "ffprobe.exe" || strings.EqualFold(n, "LICENSE") {
			r, e := f.Open()
			must(e)
			_, err := save(filepath.Join(dir, n), r)
			must(err)
			r.Close()
		}
	}
	for _, n := range []string{"ffmpeg.exe", "ffprobe.exe"} {
		out, err := exec.Command(filepath.Join(dir, n), "-version").Output()
		must(err)
		fmt.Println(strings.Split(string(out), "\n")[0])
	}
	app := "RO HD Encoder.exe"
	b, e := files.ReadFile("encoder.exe")
	must(e)
	must(os.WriteFile(filepath.Join(dir, app), b, 0755))
	svg, err := files.ReadFile("rohdlogo_liquid.svg")
	must(err)
	must(os.WriteFile(filepath.Join(dir, "rohdlogo_liquid.svg"), svg, 0644))
	target := filepath.Join(root, "current")
	old := filepath.Join(root, "previous-"+filepath.Base(dir))
	z.Close()
	must(os.Remove(archive))
	_, e = os.Stat(target)
	exists := e == nil
	if exists {
		must(os.Rename(target, old))
	}
	if e = os.Rename(dir, target); e != nil {
		if exists {
			must(os.Rename(old, target))
		}
		panic(e)
	}
	if exists {
		for _, name := range []string{"TMDB.rohd", "Fonts/Netflix Sans Medium.otf"} {
			src := filepath.Join(old, name)
			if data, readErr := os.ReadFile(src); readErr == nil {
				dst := filepath.Join(target, name)
				must(os.MkdirAll(filepath.Dir(dst), 0755))
				must(os.WriteFile(dst, data, 0600))
				os.Remove(src)
			}
		}
		for _, name := range []string{app, "rohdlogo_liquid.svg", "ffmpeg.exe", "ffprobe.exe", "LICENSE"} {
			os.Remove(filepath.Join(old, name))
		}
		os.Remove(filepath.Join(old, "Fonts"))
		os.Remove(old)
	}
	path := filepath.Join(target, app)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop'; $w=New-Object -ComObject WScript.Shell; foreach($p in 'Programs','DesktopDirectory'){ $s=$w.CreateShortcut((Join-Path ([Environment]::GetFolderPath($p)) 'RO HD Encoder.lnk')); $s.TargetPath=$env:ROHD_APP; $s.Save() }`)
	cmd.Env = append(os.Environ(), "ROHD_APP="+path)
	must(cmd.Run())
	registerOpenWith(path)
	must(exec.Command(path).Start())
}
