package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const latest = "https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip"

func releaseClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 8 {
			return fmt.Errorf("redirecționare nesigură")
		}
		return nil
	}}
}
func save(p string, r io.Reader) (string, error) {
	f, e := os.Create(p)
	if e != nil {
		return "", e
	}
	h := sha256.New()
	_, e = io.Copy(io.MultiWriter(f, h), r)
	ce := f.Close()
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", h.Sum(nil)), ce
}
func fetch(c *http.Client, link string) (io.ReadCloser, error) {
	req, e := http.NewRequest("GET", link, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, e := c.Do(req)
	if e != nil {
		return nil, e
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil, fmt.Errorf("Gyan FFmpeg: HTTP %d", resp.StatusCode)
	}
	return resp.Body, nil
}
func attempt(p string, c *http.Client) error {
	sum, e := fetch(c, latest+".sha256")
	if e != nil {
		return e
	}
	b, e := io.ReadAll(io.LimitReader(sum, 4097))
	sum.Close()
	if e != nil {
		return e
	}
	fields := strings.Fields(string(b))
	if len(b) > 4096 || len(fields) == 0 || len(fields[0]) != 64 {
		return fmt.Errorf("sumă SHA-256 absentă sau invalidă")
	}
	if _, e = hex.DecodeString(fields[0]); e != nil {
		return e
	}
	archive, e := fetch(c, latest)
	if e != nil {
		return e
	}
	defer archive.Close()
	digest, e := save(p, io.LimitReader(archive, 1<<30))
	if e != nil {
		return e
	}
	if !strings.EqualFold(fields[0], digest) {
		return fmt.Errorf("arhiva FFmpeg nu corespunde sumei SHA-256")
	}
	return nil
}
func downloadLatest(p string, c *http.Client) error {
	e := attempt(p, c)
	if e == nil {
		return nil
	}
	os.Remove(p)
	fmt.Println("Reîncerc descărcarea FFmpeg…")
	if e = attempt(p, c); e != nil {
		os.Remove(p)
	}
	return e
}
