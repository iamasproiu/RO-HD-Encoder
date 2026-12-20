package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/sha256"
	"net/http"
	"regexp"
	"strings"
)

var v3 = regexp.MustCompile("^[a-fA-F0-9]{32}$")

// builtinKey is set at build time from the TMDB_API_KEY repository secret
// (-X main.builtinKey=...), so the installed app needs no key from the user.
var builtinKey string

// tmdbKey prefers the user's own saved key, then the key built into the app.
func tmdbKey(saved string) string {
	if strings.TrimSpace(saved) != "" {
		return saved
	}
	return strings.TrimSpace(builtinKey)
}

func authTMDB(r *http.Request, key string) {
	key = strings.TrimSpace(key)
	if v3.MatchString(key) {
		q := r.URL.Query()
		q.Set("api_key", key)
		r.URL.RawQuery = q.Encode()
	} else {
		r.Header.Set("Authorization", "Bearer "+key)
	}
}
func unlock(b []byte, code string) string {
	if len(b) < 44 {
		return ""
	}
	k, e := pbkdf2.Key(sha256.New, strings.TrimSpace(code), b[:16], 600000, 32)
	if e != nil {
		return ""
	}
	block, e := aes.NewCipher(k)
	if e != nil {
		return ""
	}
	a, e := cipher.NewGCM(block)
	if e != nil {
		return ""
	}
	p, e := a.Open(nil, b[16:28], b[28:], nil)
	if e != nil || !v3.Match(p) {
		return ""
	}
	return string(p)
}
