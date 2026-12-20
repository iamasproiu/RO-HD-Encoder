package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var advapi = syscall.NewLazyDLL("advapi32.dll")

// systemFontFiles finds Netflix fonts installed for all users
// (C:\Windows\Fonts) or only for this user (LocalAppData\Microsoft\Windows\Fonts),
// by file name and by the font names Windows keeps in the registry.
func systemFontFiles() []string {
	windir := os.Getenv("WINDIR")
	if windir == "" {
		windir = `C:\Windows`
	}
	sysFonts := filepath.Join(windir, "Fonts")
	userFonts := filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts")
	var out []string
	for _, root := range []H{0x80000001, 0x80000002} { // HKCU, HKLM
		for name, file := range registryFonts(root) {
			if !strings.Contains(strings.ToLower(strings.ReplaceAll(name+file, " ", "")), "netflix") {
				continue
			}
			if !filepath.IsAbs(file) {
				file = filepath.Join(sysFonts, file)
			}
			out = append(out, file)
		}
	}
	out = append(out, listFonts(userFonts, true)...)
	return append(out, listFonts(sysFonts, true)...)
}
func registryFonts(root H) map[string]string {
	fonts := map[string]string{}
	path, _ := syscall.UTF16PtrFromString(`SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`)
	var key H
	if r, _, _ := advapi.NewProc("RegOpenKeyExW").Call(root, H(unsafe.Pointer(path)), 0, 0x20019, H(unsafe.Pointer(&key))); r != 0 {
		return fonts
	}
	defer advapi.NewProc("RegCloseKey").Call(key)
	name := make([]uint16, 512)
	data := make([]uint16, 1024)
	for i := H(0); i < 4096; i++ {
		nameLen, dataLen, typ := uint32(len(name)), uint32(len(data)*2), uint32(0)
		r, _, _ := advapi.NewProc("RegEnumValueW").Call(key, i, H(unsafe.Pointer(&name[0])), H(unsafe.Pointer(&nameLen)), 0, H(unsafe.Pointer(&typ)), H(unsafe.Pointer(&data[0])), H(unsafe.Pointer(&dataLen)))
		if r == 259 { // ERROR_NO_MORE_ITEMS
			break
		}
		if r != 0 || (typ != 1 && typ != 2) {
			continue
		}
		fonts[syscall.UTF16ToString(name[:nameLen])] = expandWin(syscall.UTF16ToString(data[:dataLen/2]))
	}
	return fonts
}

// expandWin expands %NAME% the way REG_EXPAND_SZ values are written.
func expandWin(s string) string {
	for {
		a := strings.Index(s, "%")
		if a < 0 {
			return s
		}
		b := strings.Index(s[a+1:], "%")
		if b < 0 {
			return s
		}
		s = s[:a] + os.Getenv(s[a+1:a+1+b]) + s[a+2+b:]
	}
}
