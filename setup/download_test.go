package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fake func(*http.Request) (*http.Response, error)

func (f fake) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestLatest(t *testing.T) {
	for _, mode := range []string{"current", "next", "invalid", "mismatch", "unavailable", "retry"} {
		t.Run(mode, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "ffmpeg.zip")
			checks := 0
			c := &http.Client{Transport: fake(func(r *http.Request) (*http.Response, error) {
				code := 200
				s := mode
				switch r.URL.String() {
				case latest + ".sha256":
					checks++
					s = fmt.Sprintf("%X  ffmpeg.zip", sha256.Sum256([]byte(mode)))
					if mode == "invalid" {
						s = "error"
					}
				case latest:
					if mode == "mismatch" || mode == "retry" && checks == 1 {
						s = "wrong"
					}
					if mode == "unavailable" {
						code = 503
					}
				default:
					t.Fatal(r.URL)
				}
				return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(s))}, nil
			})}
			e := downloadLatest(p, c)
			b, err := os.ReadFile(p)
			if mode == "current" || mode == "next" || mode == "retry" {
				if e != nil || string(b) != mode {
					t.Fatal(e, string(b))
				}
			} else if e == nil || !os.IsNotExist(err) {
				t.Fatal("accepted invalid download")
			}
		})
	}
}
