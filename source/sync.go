package main

// Rows are per-section. Match duplicate actions by their slot within that section.
func (d document) editable(i int, advanced bool) bool {
	sec := d.rows[i].Section
	return advanced || sec != "UI" && sec != "TowerDefense"
}
func (d document) bind(i, key, mod int, advanced bool) {
	if !d.editable(i, advanced) {
		return
	}
	src := d.rows[i]
	if src.Key == key && src.Mod == mod {
		return
	}
	d.rows[i].Key, d.rows[i].Mod = key, mod
	if advanced || src.Section != "Play" {
		return
	}
	match := func(r Row) bool { return r.ID == src.ID && r.Name == src.Name && r.Type == src.Type }
	slot := 0
	for _, r := range d.rows[:i] {
		if r.Section == "Play" && match(r) {
			slot++
		}
	}
	for _, sec := range []string{"UI", "TowerDefense"} {
		n := 0
		for j, r := range d.rows {
			if r.Section != sec || !match(r) {
				continue
			}
			if n == slot {
				d.rows[j].Key, d.rows[j].Mod = key, mod
				break
			}
			n++
		}
	}
}
func (d document) changeCounts() (ui, tower int) {
	for i, r := range d.rows {
		if r == d.info.Rows[i] {
			continue
		}
		switch r.Section {
		case "UI":
			ui++
		case "TowerDefense":
			tower++
		}
	}
	return
}
