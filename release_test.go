package main

import "testing"

func TestVersions(t *testing.T) {
	for tag, want := range map[string]bool{"v0.7.0": false, "v0.6.9": false, "v0.7.1": true, "v0.10.0": true, "v1.0.0": true, "bad": false} {
		if newer(tag, "0.7.0") != want {
			t.Fatal(tag)
		}
	}
}
