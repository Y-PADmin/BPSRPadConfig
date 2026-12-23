package main

import (
	"bytes"
	"os"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	raw, e := os.ReadFile("../default.bytes")
	if e != nil {
		t.Skip("provide ../default.bytes")
	}
	b := unpack(raw)
	i := parse(b)
	t.Log(i.Msg, i.Helpers)
	var j, a Row
	for _, r := range i.Rows {
		if r.Section == "Play" && r.Type == 3 {
			if r.Name == "Jump" {
				j = r
			}
			if r.Name == "Interact" {
				a = r
			}
		}
	}
	if j.Key != 8 || a.Key != 8 || len(i.Helpers) != 2 {
		t.Fatal(j, a)
	}
	out := unpack(patch(bytes.Clone(b), i, []Change{{a.At, 3, 18, -1}}))
	b[a.At] = 18
	if !bytes.Equal(b, out) {
		t.Fatal("unexpected changes")
	}
}
func TestLocalFiles(t *testing.T) {
	for _, n := range []string{"1", "2", "3"} {
		raw, e := os.ReadFile("../upload/localsave(" + n + ").bytes")
		if e != nil {
			t.Skip("local fixtures absent")
		}
		b := unpack(raw)
		i := parse(b)
		t.Log(n, i.Msg, i.Helpers)
		var changes []Change
		for _, r := range i.Rows {
			if r.Type != 3 {
				continue
			}
			if r.Section == "Play" && r.Name == "Jump" && r.Key == 8 {
				changes = append(changes, Change{r.At, 3, 7, -1})
			}
			if r.Section == "UI" && r.Name == "Interact" && r.Key == 8 {
				changes = append(changes, Change{r.At, 3, 10, -1})
			}
		}
		if len(changes) != 2 {
			t.Fatal(changes)
		}
		out := unpack(patch(bytes.Clone(b), i, changes))
		for _, c := range changes {
			b[c.At] = byte(c.Key)
		}
		if !bytes.Equal(b, out) {
			t.Fatal("unexpected changes")
		}
	}
}
func TestAccount(t *testing.T) {
	raw, e := os.ReadFile("../upload/localsave(4).bytes")
	if e != nil {
		t.Skip("fixture absent")
	}
	b := unpack(raw)
	i := parse(b)
	t.Log(i.Msg)
	if !i.Account {
		t.Fatal("old")
	}
	var changes []Change
	for _, r := range i.Rows {
		switch r.Name {
		case "Jump":
			changes = append(changes, Change{r.At, 3, 8, -1})
		case "Dash":
			changes = append(changes, Change{r.At, 3, 7, -1})
		case "Interact":
			changes = append(changes, Change{r.At, 3, 10, -1})
		case "Resonance1":
			changes = append(changes, Change{r.At, 3, 17, 1})
		}
	}
	if len(changes) != 19 {
		t.Fatal(len(changes))
	}
	out := unpack(patch(bytes.Clone(b), i, changes))
	for _, x := range changes {
		for j := 0; j < 4; j++ {
			b[x.At+j] = byte(x.Key >> (8 * j))
		}
		if x.Mod == 1 {
			b[x.At+8] = 18
		}
	}
	if !bytes.Equal(out, b) {
		t.Fatal("unexpected change")
	}
}
