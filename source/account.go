package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

var account = []byte("BKRAccountInputConfigData")
var shoulder = []int{17, 18, 5, 6}

func (c *Cursor) length() int {
	v := c.take(1)[0]
	if v == 132 {
		return int(binary.LittleEndian.Uint16(c.take(2)))
	}
	check(v < 128)
	return int(v)
}
func (c *Cursor) label() string {
	n := c.num()
	size := c.count(96)
	check(n == -1-size)
	s := string(c.take(size))
	check(names.MatchString(s))
	return s
}
func parseAccount(b []byte, start int) (out Info) {
	check(bytes.Count(b, account) == 1)
	c := Cursor{b, start + len(account)}
	check(c.num() == 1 && c.num() == 2)
	c.tag(0)
	size := c.num()
	check(size > 0 && c.p+size <= len(b))
	c.b = b[:c.p+size]
	c.tag(7)
	c.tag(4)
	lens := [6]int{}
	for j := range lens {
		lens[j] = c.length()
	}
	c.num()
	limit := c.p + lens[0]
	ns := c.count(64)
	seen := map[string]bool{}
	for range ns {
		c.tag(3)
		nm := c.length()
		c.tag(4)
		size := c.length()
		p := c.p
		sec := c.label()
		check(c.p-p == nm && !seen[sec])
		seen[sec] = true
		c.num()
		secEnd := c.p + size
		n := c.count(4096)
		for range n {
			c.tag(3)
			c.tag(4)
			sz := c.length()
			c.tag(4)
			id := c.num()
			end := c.p + sz
			for range c.count(128) {
				c.tag(2)
				sz := c.length()
				c.tag(1)
				groupEnd := c.p + sz
				for range c.count(128) {
					c.tag(5)
					for range 5 {
						c.tag(4)
					}
					c.num()
					t := c.num()
					at := c.p
					k := c.num()
					c.num()
					v := c.num()
					if t == 3 {
						m := -1
						if v != 0 {
							m = -2
							for j, x := range shoulder {
								if x == v {
									m = j
								}
							}
							check(m >= 0)
						}
						out.Rows = append(out.Rows, Row{sec, "", id, t, k, m, at})
					}
				}
				check(c.p == groupEnd)
				c.take(1)
			}
			check(c.p == end)
			c.num()
		}
		check(c.p == secEnd)
	}
	check(c.p == limit && seen["Play"])
	c.take(lens[1])
	end := c.p + lens[2]
	dict := map[int]string{}
	for range c.count(4096) {
		c.tag(6)
		c.tag(4)
		lenName := c.length()
		c.tag(4)
		c.tag(4)
		c.tag(1)
		c.tag(1)
		id := c.num()
		p := c.p
		name := c.label()
		check(c.p-p == lenName && dict[id] == "")
		dict[id] = name
		c.take(10)
	}
	check(c.p == end)
	for i, r := range out.Rows {
		name := dict[r.ID]
		check(name != "")
		out.Rows[i].Name = name
	}
	check(dict[3] == "Jump" && dict[4] == "Dash" && dict[23] == "Interact" && dict[5] == "Resonance1")
	out.Account = true
	out.Helpers = []int{1, 2, 4, 8}
	out.Msg = fmt.Sprintf("現行アカウント設定 ・ %d モード ・ PAD %d 件", ns, len(out.Rows))
	return
}
