package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

type blob struct {
	N    uint32
	Data *byte
}

var vault string
var seed []byte
var savedKey string

func protect(data []byte, dec bool) []byte {
	if len(data) == 0 {
		return nil
	}
	name := "CryptProtectData"
	if dec {
		name = "CryptUnprotectData"
	}
	src := blob{uint32(len(data)), &data[0]}
	var dst blob
	ok := call(syscall.NewLazyDLL("crypt32.dll"), name, ptr(&src), 0, 0, 0, 0, 1, ptr(&dst))
	runtime.KeepAlive(data)
	runtime.KeepAlive(src)
	if ok == 0 || dst.Data == nil {
		return nil
	}
	defer call(syscall.NewLazyDLL("kernel32.dll"), "LocalFree", ptr(dst.Data))
	return append([]byte(nil), unsafe.Slice(dst.Data, int(dst.N))...)
}
func loadKey() {
	base := os.Getenv("LOCALAPPDATA")
	if base != "" {
		vault = filepath.Join(base, "RO HD Encoder", "tmdb.dpapi")
		b, _ := os.ReadFile(vault)
		savedKey = string(protect(b, true))
	}
	exe, _ := os.Executable()
	seed, _ = os.ReadFile(filepath.Join(filepath.Dir(exe), "TMDB.rohd"))
	if savedKey != "" {
		put(ui[20], savedKey)

	}
}
func applyKey() bool {
	k := get(ui[20])
	if k == savedKey {
		return true
	}
	if k == "" {
		if e := os.Remove(vault); e != nil && !os.IsNotExist(e) {
			alert("Cheia nu a putut fi ștearsă.")
			return false
		}
		savedKey = ""
		return true
	}
	if !v3.MatchString(k) && !strings.HasPrefix(k, "eyJ") {
		k = unlock(seed, k)
		if k == "" {
			alert("Verifică acest cod și prezența fișierului TMDB.rohd lângă aplicație.")
			return false
		}
	}
	b := protect([]byte(k), false)
	if vault == "" || len(b) == 0 || os.MkdirAll(filepath.Dir(vault), 0700) != nil || os.WriteFile(vault, b, 0600) != nil {
		alert("Windows nu a putut salva cheia pentru acest utilizator.")
		return false
	}
	savedKey = k
	put(ui[20], k)
	return true
}
