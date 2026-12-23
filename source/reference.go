package main

// Match PAD bindings by mode, action identity and occurrence, preserving destination offsets.
func referenceRows(dst, src []Row) ([]Row, int) {
	type identity struct {
		section, name string
		id, kind      int
	}
	key := func(r Row) identity { return identity{r.Section, r.Name, r.ID, r.Type} }
	queues := map[identity][]Row{}
	for _, r := range src {
		if r.Type == 3 {
			k := key(r)
			queues[k] = append(queues[k], r)
		}
	}
	out := append([]Row(nil), dst...)
	n := 0
	for i, r := range dst {
		if r.Type != 3 {
			continue
		}
		k := key(r)
		q := queues[k]
		if len(q) == 0 {
			continue
		}
		v := q[0]
		queues[k] = q[1:]
		if r.Key != v.Key || r.Mod != v.Mod {
			out[i].Key = v.Key
			out[i].Mod = v.Mod
			n++
		}
	}
	return out, n
}
