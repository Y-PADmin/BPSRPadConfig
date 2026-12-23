package main

import (
	"os"
	"strings"
	"testing"
)

func TestModes(t *testing.T) {
	if _, e := os.Stat("../upload/localsave(4).bytes"); os.IsNotExist(e) {
		t.Skip("account fixture missing")
	}
	d, e := loadDoc("../upload/localsave(4).bytes")
	if e != nil {
		t.Fatal(e)
	}
	opts := regularModes(d.rows, false)
	var got []string
	for _, m := range opts {
		got = append(got, modeNames[m])
	}
	if strings.Join(got, "/") != "基本/撮影/クイックホイール/釣り" {
		t.Fatal(got)
	}
	for j, m := range opts {
		ids := listRows(d, m, false, false, false)
		t.Log(m, len(ids))
		if len(ids) != []int{len(basic), 8, 3, 7}[j] {
			t.Error(m, len(ids))
		}
		all := listRows(d, m, false, true, false)
		if len(all) != len(shared)+len(ids) || d.rows[all[1]].Name != "Jump" {
			t.Fatal(m)
		}
	}
	seen := map[int]bool{}
	for _, m := range regularModes(d.rows, true) {
		if m == "" {
			continue
		}
		for _, i := range listRows(d, m, true, false, false) {
			seen[i] = true
		}
	}
	if len(seen) != len(d.rows) {
		t.Fatal("hidden rows")
	}
	if len(d.changes()) != 0 {
		t.Fatal("mode change modified data")
	}
}
