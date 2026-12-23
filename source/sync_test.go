package main

import (
	"os"
	"reflect"
	"testing"
)

func TestLinked(t *testing.T) {
	if _, e := os.Stat("../upload/localsave(4).bytes"); os.IsNotExist(e) {
		t.Skip("account fixture missing")
	}
	d, e := loadDoc("../upload/localsave(4).bytes")
	if e != nil {
		t.Fatal(e)
	}
	for i, r := range d.rows {
		if r.Section != "Play" {
			continue
		}
		copy(d.rows, d.info.Rows)
		d.bind(i, 8, 1, false)
		if r.Key == 8 && r.Mod == 1 {
			d.bind(i, 7, 1, false)
		}
		for j, x := range d.info.Rows {
			expected := j == i || (x.Section == "UI" || x.Section == "TowerDefense") && x.ID == r.ID && displayName(d.rows, j) == displayName(d.rows, i)
			if expected != (x != d.rows[j]) {
				t.Fatal(i, j, r.Name)
			}
		}
	}
	copy(d.rows, d.info.Rows)
	find := func(s string) int {
		for i, r := range d.rows {
			if r.Section == s && r.Name == "Jump" {
				return i
			}
		}
		panic(s)
	}
	p, u, td := find("Play"), find("UI"), find("TowerDefense")
	d.bind(p, 8, 1, false)
	if len(d.changes()) != 3 || len(listRows(d, "Play", false, true, true)) != 3 {
		t.Fatal(d.changes())
	}
	d.bind(u, 10, -1, false)
	if d.rows[u].Key != 8 {
		t.Fatal("read only")
	}
	d.bind(u, 10, -1, true)
	d.bind(td, 11, 2, true)
	d.bind(p, 19, 3, true)
	for _, b := range []bool{false, true, false} {
		regularModes(d.rows, b)
		listRows(d, "Play", b, true, false)
	}
	if d.rows[u].Key != 10 || d.rows[td].Key != 11 || d.rows[p].Key != 19 {
		t.Fatal("independent")
	}
	out, e := d.output()
	if e != nil || !reflect.DeepEqual(parse(unpack(out)).Rows, d.rows) {
		t.Fatal("round trip", e)
	}
	d.bind(p, -1, -1, false)
	for _, i := range []int{u, p, td} {
		if d.rows[i].Mod != -1 || d.rows[i].Key != -1 {
			t.Fatal(i)
		}
	}
	copy(d.rows, d.info.Rows)
	if len(d.changes()) != 0 {
		t.Fatal("reset")
	}
}
