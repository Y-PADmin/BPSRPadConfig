package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanSave(t *testing.T) {
	b, e := os.ReadFile("../upload/localsave(4).bytes")
	if e != nil {
		t.Skip("account fixture missing")
	}
	tmp := t.TempDir()
	root := filepath.Join(tmp, "bokura")
	t.Setenv("LOCALAPPDATA", filepath.Join(tmp, "ローカル"))
	for _, v := range []string{"StarASIA", "StarASIA_STEAM"} {
		dir := filepath.Join(root, v, "localsave", "Env1", "5_123")
		for _, u := range []string{"100", "104"} {
			if e = os.MkdirAll(filepath.Join(dir, u), 0700); e != nil {
				t.Fatal(e)
			}
			os.WriteFile(filepath.Join(dir, u, filename), b, 0600)
		}
		if e = os.WriteFile(filepath.Join(dir, filename), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	old, _ := os.ReadFile("../upload/localsave(1).bytes")
	dir := filepath.Join(root, "StarASIA", "localsave", "Env1", "legacy")
	os.MkdirAll(dir, 0700)
	os.WriteFile(filepath.Join(dir, filename), old, 0600)
	items := discover(root, "")
	if len(items) != 2 || !strings.Contains(items[0].label, "100, 104") {
		t.Fatal(items)
	}
	p := pref{filepath.Dir(items[1].path), 2}
	if e = remember(p); e != nil || p != preferences() {
		t.Fatal(e)
	}
	if len(discover(root, preferences().Folder)) != 2 {
		t.Fatal("duplicate")
	}
	d, e := loadDoc(items[0].path)
	if e != nil {
		t.Fatal(e)
	}
	for i, r := range d.rows {
		if r.Section == "Play" && r.Name == "Resonance1" {
			d.rows[i].Key = 17
			d.rows[i].Mod = 1
		}
	}
	if len(d.changes()) != 1 {
		t.Fatal("edit")
	}
	bak, e := d.save()
	if e != nil {
		t.Fatal(e)
	}
	orig, e := os.ReadFile(bak)
	if e != nil || !bytes.Equal(orig, b) {
		t.Fatal("backup")
	}
	if _, e = d.save(); e == nil {
		t.Fatal("stale file was overwritten")
	}
	v, e := loadDoc(d.path)
	if e != nil {
		t.Fatal(e)
	}
	for i, r := range v.rows {
		if r != d.rows[i] {
			t.Fatal("round trip")
		}
	}
	if x, _ := os.ReadFile(items[1].path); !bytes.Equal(x, b) {
		t.Fatal("other account")
	}
}
