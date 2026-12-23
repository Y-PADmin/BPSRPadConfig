package main

import "testing"

func TestThumb(t *testing.T) {
	var a, b reading
	var seq uint64
	sample(&a, true, 0x1000, &seq)
	sample(&b, true, 0x40, &seq)
	sample(&b, true, 0x40, &seq)
	sample(&b, true, 0, &seq)
	if b.Last != 64 || b.Chord != 64 || b.Seq <= a.Seq || b.Mask != 0 {
		t.Fatal(b)
	}
	sample(&a, true, 0x1040, &seq)
	if a.Last != 64 || a.Chord != 0x1040 {
		t.Fatal(a)
	}
	sample(&a, true, 0x80, &seq)
	if a.Last != 128 || a.Chord != 128 {
		t.Fatal(a)
	}
	sample(&b, false, 0, &seq)
	if b.Connected || b.Chord != 0 {
		t.Fatal(b)
	}
}

func TestPanel(t *testing.T) {
	var r reading
	var seq uint64
	for i, b := range []uint32{0x4000, 0x8000, 512, 65536, 4096, 8192, 131072, 256, 64, 128, 32, 16, 1, 2, 4, 8} {
		if codes[grid[i]] != b {
			t.Fatal(i)
		}
		sample(&r, true, b, &seq)
		if r.Mask != b || r.Chord != b {
			t.Fatal(i)
		}
		sample(&r, true, 0, &seq)
		if r.Mask != 0 || r.Chord != b {
			t.Fatal(i)
		}
	}
	sample(&r, true, 65536, &seq)
	sample(&r, true, 65536|8192|32768, &seq)
	sample(&r, true, 8192, &seq)
	if r.Chord != 65536|8192|32768 || r.Mask != 8192 {
		t.Fatal(r)
	}
}
