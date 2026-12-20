package main

import (
	"strings"
	"testing"
)

func TestRoCheck(t *testing.T) {
	in := "1\n00:00:01,000 --> 00:00:02,000\nAºa e, ºtii cã ţin la tine.\n\n2\n00:00:03,000 --> 00:00:04,000\nWhat are you doing with that?\n\n3\n00:00:05,000 --> 00:00:06,000\nNu știu ce să zic.\n"
	out, r := roCheck(in)
	if !strings.Contains(out, "Așa e, știi că țin la tine.") || r.Cedilla != 1 || r.Codepage != 3 || len(r.English) != 1 || r.English[0] != 2 {
		t.Fatal(out, r)
	}
	if !strings.Contains(r.String(), "4 litere corectate") || !strings.Contains(r.String(), "1 replică pare în engleză (nr. 2)") {
		t.Fatal(r.String())
	}
}
