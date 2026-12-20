package main

import "testing"

func TestVersions(t *testing.T) {
	for tag, want := range map[string]bool{"v0.7.0": false, "v0.6.9": false, "v0.7.1": true, "v0.10.0": true, "v1.0.0": true, "bad": false} {
		if newer(tag, "0.7.0") != want {
			t.Fatal(tag)
		}
	}
}

func TestRuntimeAndKey(t *testing.T) {
	if runtimeLabel(10143) != "2 h 49 min" || runtimeLabel(2950) != "49 min" || runtimeLabel(0) != "" {
		t.Fatal(runtimeLabel(10143), runtimeLabel(2950))
	}
	builtinKey = "abc"
	if tmdbKey("") != "abc" || tmdbKey("mine") != "mine" {
		t.Fatal("key")
	}
	builtinKey = ""
}
