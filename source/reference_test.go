package main

import "testing"

func TestReferenceRows(t *testing.T) {
	dst := []Row{{Section: "Play", Name: "Jump", ID: 1, Type: 3, Key: 7, Mod: -1, At: 10}, {Section: "UI", Name: "Jump", ID: 1, Type: 3, Key: 7, Mod: -1, At: 20}, {Section: "Play", Name: "Jump", ID: 1, Type: 1, Key: 42, At: 30}}
	src := []Row{{Section: "Play", Name: "Jump", ID: 1, Type: 3, Key: 8, Mod: 0, At: 100}, {Section: "UI", Name: "Jump", ID: 1, Type: 3, Key: 10, Mod: -1, At: 200}}
	out, n := referenceRows(dst, src)
	if n != 2 || out[0].Key != 8 || out[0].Mod != 0 || out[0].At != 10 || out[1].Key != 10 || out[2] != dst[2] || dst[0].Key != 7 {
		t.Fatal(out, n)
	}
}
