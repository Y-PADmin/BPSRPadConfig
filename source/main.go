package main

import (
	"bytes"

	"encoding/binary"

	"fmt"
	"github.com/andybalholm/brotli"
	"io"

	"regexp"
)

type Row struct {
	Section, Name          string
	ID, Type, Key, Mod, At int
}
type Info struct {
	Account bool
	Rows    []Row
	Helpers []int
	Msg     string
}
type Cursor struct {
	b []byte
	p int
}

func check(ok bool) {
	if !ok {
		panic("形式が一致しません")
	}
}
func (c *Cursor) take(n int) []byte {
	check(n >= 0 && n <= len(c.b)-c.p)
	c.p += n
	return c.b[c.p-n : c.p]
}
func (c *Cursor) num() int          { return int(int32(binary.LittleEndian.Uint32(c.take(4)))) }
func (c *Cursor) count(max int) int { n := c.num(); check(n >= 0 && n <= max); return n }
func (c *Cursor) tag(n byte)        { check(c.take(1)[0] == n) }
func num(b []byte, p int) int       { return (&Cursor{b, p}).num() }

var names = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]{0,95}$")

func parse(b []byte) (out Info) {
	if a := bytes.Index(b, account); a >= 0 {
		return parseAccount(b, a)
	}
	anchor := []byte("BKRInputConfigData")
	a := bytes.Index(b, anchor)
	check(a >= 0 && bytes.Count(b, anchor) == 1)
	play := bytes.Index(b[a:], []byte("Play"))
	check(play >= 9 && play < 4096)
	dict := map[int]string{}
	for i := a + play; i+13 < len(b); i++ {
		if b[i] != 6 {
			continue
		}
		n := num(b, i+9)
		if n <= 0 || n > 96 || i+13+n > len(b) || num(b, i+5) != -1-n {
			continue
		}
		name := string(b[i+13 : i+13+n])
		if names.MatchString(name) {
			id := num(b, i+1)
			check(dict[id] == "" || dict[id] == name)
			dict[id] = name
		}
	}
	check(len(dict) >= 3)
	c := Cursor{b, a + play - 9}
	seen := map[string]bool{}
	for len(seen) < 64 && c.p < len(b) && b[c.p] == 3 {
		c.tag(3)
		inv := c.num()
		n := c.count(96)
		check(inv == -n-1)
		sec := string(c.take(n))
		check(names.MatchString(sec) && !seen[sec])
		seen[sec] = true
		c.num()
		na := c.count(4096)
		for range na {
			c.tag(2)
			id := c.num()
			ng := c.count(64)
			for range ng {
				c.tag(1)
				nb := c.count(128)
				for range nb {
					c.tag(5)
					c.num()
					t := c.num()
					at := c.p
					k := c.num()
					m := c.num()
					c.num()
					if t >= 1 && t <= 3 && dict[id] != "" {
						out.Rows = append(out.Rows, Row{sec, dict[id], id, t, k, m, at})
					}
				}
			}
		}
	}
	check(seen["Play"] && len(out.Rows) > 0)
	if len(b) >= 13 && b[len(b)-13] == 1 {
		n := num(b, len(b)-12)
		if n >= 2 && n <= 4 && b[len(b)-5-4*n] == 1 && num(b, len(b)-4-4*n) == n {
			for j := n; j > 0; j-- {
				x := num(b, len(b)-4*j)
				if x != 1 && x != 2 && x != 4 && x != 8 {
					out.Helpers = nil
					break
				}
				out.Helpers = append(out.Helpers, x)
			}
		}
	}
	out.Msg = fmt.Sprintf("旧設定 ・ %d モード ・ %d 件", len(seen), len(out.Rows))
	return
}
func unpack(raw []byte) []byte {
	b, e := io.ReadAll(io.LimitReader(brotli.NewReader(bytes.NewReader(raw)), 32<<20))
	check(e == nil && len(b) < 32<<20)
	return b
}

type Change struct{ At, Type, Key, Mod int }

func patch(b []byte, info Info, changes []Change) []byte {
	by := map[int]Row{}
	for _, r := range info.Rows {
		by[r.At] = r
	}
	put := func(at, v int) { binary.LittleEndian.PutUint32(b[at:], uint32(v)) }
	for _, x := range changes {
		if x.Type == 0 {
			check(!info.Account)
			check(x.At < 0 && -x.At <= len(info.Helpers) && (x.Key == 1 || x.Key == 2 || x.Key == 4 || x.Key == 8))
			put(len(b)+4*x.At, x.Key)
			continue
		}
		r, ok := by[x.At]
		check(ok)
		delete(by, x.At)
		if r.Type == 3 {
			check(x.Type == 3 && r.Mod >= -1 && r.Mod <= 3 && x.Mod >= -1 && (x.Mod == r.Mod || x.Mod < len(info.Helpers)))
			if info.Account {
				check(x.Key == r.Key || x.Key == -1 || x.Key == 5 || x.Key == 6 || x.Key == 7 || x.Key == 8 || x.Key == 10 || x.Key == 11 || x.Key == 13 || x.Key == 14 || x.Key == 15 || x.Key >= 17 && x.Key <= 26)
				v := 0
				if x.Mod >= 0 {
					v = shoulder[x.Mod]
					check(x.Key != v && x.Key != -1)
				}
				put(x.At+8, v)
			} else if r.Key >= 1 && r.Key <= 4 {
				check(x.Key >= 1 && x.Key <= 4 && x.Mod == r.Mod)
			} else {
				check(x.Key == r.Key || bytes.Contains([]byte{5, 6, 7, 8, 10, 11, 13, 14, 15, 17, 18, 19, 20, 23, 24, 25, 26}, []byte{byte(x.Key)}) && x.Key >= 5 && x.Key <= 26)
			}
			if !info.Account {
				put(x.At+4, x.Mod)
			}
		} else {
			check(x.Mod == r.Mod && ((x.Type == 1 && x.Key > 0 && x.Key <= 330) || (x.Type == 2 && x.Key >= 0 && x.Key <= 7)))
			put(x.At-4, x.Type)
		}
		put(x.At, x.Key)
	}
	var buf bytes.Buffer
	w := brotli.NewWriterLevel(&buf, 3)
	_, e := w.Write(b)
	check(e == nil && w.Close() == nil)
	d := unpack(buf.Bytes())
	check(bytes.Equal(d, b) && len(parse(d).Rows) == len(info.Rows))
	return buf.Bytes()
}
