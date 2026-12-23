package main

import (
	"sync"
	"time"
)

type reading struct {
	Connected bool
	Mask      uint32
	Last      uint32
	Seq       uint64
	Chord     uint32
	PressedAt time.Time
}
type devices struct {
	Pads      [4]reading
	Available bool
}

var pads devices
var mx sync.Mutex
var active time.Time

func sample(r *reading, connected bool, m uint32, seq *uint64) {
	if !connected {
		*r = reading{}
		return
	}
	r.Connected = true
	edge := m &^ r.Mask
	if edge != 0 {
		*seq++
		r.Seq = *seq
		r.Last = edge
		r.Chord = m
		r.PressedAt = time.Now()
	}
	r.Mask = m
}
func padLoop() {
	var seq uint64
	var next [4]time.Time
	for {
		mx.Lock()
		sleep := time.Millisecond * 6
		if time.Since(active) < time.Second*2 && pads.Available {
			for j := range pads.Pads {
				if time.Now().Before(next[j]) {
					continue
				}
				ok, m := readPad(j)
				sample(&pads.Pads[j], ok, m, &seq)
				if !ok {
					next[j] = time.Now().Add(750 * time.Millisecond)
				}
			}
		} else {
			sleep = 100 * time.Millisecond
		}
		mx.Unlock()
		time.Sleep(sleep)
	}
}

var codes = []uint32{4096, 8192, 16384, 32768, 256, 512, 65536, 131072, 64, 128, 32, 16, 1, 2, 4, 8}
var grid = []int{2, 3, 5, 6, 0, 1, 7, 4, 8, 9, 10, 11, 12, 13, 14, 15}
