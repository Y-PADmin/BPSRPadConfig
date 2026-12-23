package main

import (
	"strings"
	"testing"
)

func TestJapaneseRows(t *testing.T) {
	d, e := loadDoc("../upload/localsave(4).bytes")
	if e != nil {
		t.Skip(e)
	}
	seen := map[string]bool{}
	for i, r := range d.rows {
		if labels[r.Name] == "" || modeNames[r.Section] == "" {
			t.Fatal(r)
		}
		seen[r.Name] = true
		if strings.Contains(displayName(d.rows, i), "操作番号") {
			t.Fatal(r)
		}
	}
	t.Log(len(d.rows), len(seen))
	for _, m := range []string{"TakePhotoCommon", "Expression", "Fishing"} {
		a := priorityFor(m)
		for i, r := range d.rows {
			if r.Section == m && a[r.Name] > 0 {
				t.Log(a[r.Name], displayName(d.rows, i))
			}
		}
	}
}
