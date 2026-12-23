package main

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var getState = syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", "xinput1_4.dll")).NewProc("XInputGetState")

func init() { pads.Available = getState.Find() == nil }
func readPad(j int) (bool, uint32) {
	var p struct {
		Packet  uint32
		Buttons uint16
		LT, RT  byte
		Thumb   [4]int16
	}
	res, _, _ := getState.Call(uintptr(j), uintptr(unsafe.Pointer(&p)))
	runtime.KeepAlive(&p)
	if res != 0 {
		return false, 0
	}
	m := uint32(p.Buttons) & 0xf3ff
	if p.LT > 30 {
		m |= 65536
	}
	if p.RT > 30 {
		m |= 131072
	}
	return true, m
}
