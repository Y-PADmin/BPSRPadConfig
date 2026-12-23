package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"strings"
	"syscall"
	"time"
	"unsafe"
)

type U = uintptr

func dll(name string) *syscall.LazyDLL {
	return syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", name+".dll"))
}

var user = dll("user32")
var gdi = dll("gdi32")
var setBG = gdi.NewProc("SetBkColor")
var setFG = gdi.NewProc("SetTextColor")
var kernel = dll("kernel32")
var procs = map[string]*syscall.LazyProc{}

func call(n string, a ...U) U {
	p := procs[n]
	if p == nil {
		p = user.NewProc(n)
		procs[n] = p
	}
	v, _, _ := p.Call(a...)
	return v
}

// Keep UTF-16 and Win32 structures stable across synchronous callbacks.
var pins runtime.Pinner

func ptr[T any](v *T) U   { pins.Pin(v); return U(unsafe.Pointer(v)) }
func ws(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func txt(s string) U      { return ptr(ws(s)) }

type wc struct {
	Style                                  uint32
	Proc                                   U
	ClassExtra, WinExtra                   int32
	Instance, Icon, Cursor, BG, Menu, Name U
}
type rect struct{ L, T, R, B int32 }
type msg struct {
	H    U
	M    uint32
	W, L U
	Time uint32
	X, Y int32
	P    uint32
}
type ofn struct {
	Size                                uint32
	Owner, Instance, Filter, Custom     U
	MaxCustom, Index                    uint32
	File                                U
	MaxFile                             uint32
	FileTitle                           U
	MaxTitle                            uint32
	Initial, Title                      U
	Flags                               uint32
	Offset, Ext                         uint16
	Def, Data, Hook, Template, Reserved U
	Res, FlagsEx                        uint32
}

var inst, window, font, bold, hero, compact U
var controls = map[int]U{}
var scale = 1.0

func px(x int) U { return U(int(float64(x)*scale + 0.5)) }
func makeFont(size int, weight U) U {
	v, _, _ := gdi.NewProc("CreateFontW").Call(0-px(size), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, txt("Yu Gothic UI"))
	return v
}
func send(id int, m, w, l U) U { return call("SendMessageW", controls[id], m, w, l) }
func text(id int, s string)    { call("SetWindowTextW", controls[id], txt(s)) }
func enable(id int, y bool) {
	var n U
	if y {
		n = 1
	}
	call("EnableWindow", controls[id], n)
}
func set(id, v int)  { send(id, 0x14e, U(v), 0) }
func get(id int) int { return int(int32(send(id, 0x147, 0, 0))) }
func items(id int, list []string, v int) {
	send(id, 0x14b, 0, 0)
	for _, s := range list {
		send(id, 0x143, 0, txt(s))
	}
	set(id, v)
}
func ctrl(id int, class, s string, st U, x, y, w, h int) U {
	if y >= 42 {
		y += 26
	}
	if class != "STATIC" {
		st |= 0x10000
	}
	c := call("CreateWindowExW", 0, txt(class), txt(s), 0x50000000|st, px(x), px(y), px(w), px(h), window, U(id), inst, 0)
	controls[id] = c
	send(id, 0x30, font, 1)
	return c
}
func label(id int, s string, x, y, w int) { ctrl(id, "STATIC", s, 0x4000|0x80|0x200, x, y, w, 25) }
func btn(id int, s string, x, y, w int)   { ctrl(id, "BUTTON", s, 0, x, y, w, 29) }
func combo(id, x, y, w int)               { ctrl(id, "COMBOBOX", "", 0x200003, x, y, w, 380) }
func box(s string, flags U) U {
	waiting = -1
	return call("MessageBoxW", window, txt(s), txt(title), flags)
}
func yes(s string) bool { return box(s, 0x124) == 6 }
func warn(e error)      { box(e.Error(), 48) }
func choose(save bool) string {
	waiting = -1
	var buf [32768]uint16
	filter := syscall.StringToUTF16("設定ファイル (*.bytes;*.bak)|*.bytes;*.bak|すべてのファイル|*.*||")
	for i, v := range filter {
		if v == '|' {
			filter[i] = 0
		}
	}
	arg := ofn{Owner: window, File: ptr(&buf[0]), MaxFile: uint32(len(buf)), Filter: ptr(&filter[0]), Index: 1, Flags: 0x180c, Title: txt("アカウントフォルダー内の localsave.bytes を選択")}
	proc := "GetOpenFileNameW"
	if save {
		proc = "GetSaveFileNameW"
		arg.Flags = 0x80e
		arg.Title = txt("編集したコピーを保存")
		copy(buf[:], syscall.StringToUTF16("localsave-edited.bytes"))
	}
	arg.Size = uint32(unsafe.Sizeof(arg))
	ok, _, _ := dll("comdlg32").NewProc(proc).Call(ptr(&arg))
	runtime.KeepAlive(filter)
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:])
}

var prefs pref
var doc document
var found []candidate
var modes []string
var visible []int
var offset, lines int
var waiting = -1
var busy bool
var lastInfo string
var current = -1
var keys = []int{-1, 7, 8, 10, 11, 17, 18, 5, 6, 19, 20, 23, 24, 25, 26, 13, 14, 15, 21, 22}
var styleNames = []string{"Xbox", "PlayStation", "Nintendo"}
var padNames = [][]string{
	{"A", "B", "X", "Y", "LB", "RB", "LT", "RT", "LS 押込", "RS 押込"},
	{"×", "○", "□", "△", "L1", "R1", "L2", "R2", "L3", "R3"},
	{"B", "A", "Y", "X", "L", "R", "ZL", "ZR", "L 押込", "R 押込"}}
var buttons []string

func idx(k int) int {
	for i, v := range keys {
		if k == v {
			return i
		}
	}
	return -1
}
func keyName(k int) string {
	if i := idx(k); i >= 0 {
		return buttons[i]
	}
	return fmt.Sprintf("#%d", k)
}
func desc(r Row) string {
	s := keyName(r.Key)
	if r.Mod >= 0 {
		s = keyName(shoulder[r.Mod]) + " + " + s
	}
	return s
}
func style() {
	buttons = append([]string{"未設定"}, padNames[prefs.Style]...)
	buttons = append(buttons, "十字 ↑", "十字 ↓", "十字 ←", "十字 →", "View / −", "Menu / ＋", "Guide", "左スティック", "右スティック")
	for i := 0; i < lines; i++ {
		n := 100 + i*5
		items(n+1, append([]string{"単独"}, buttons[5:9]...), 0)
		items(n+2, buttons, 0)
	}
	for i, k := range grid {
		text(40+i, monitorName(k))
	}
	lastInfo = ""
}
func build() {
	label(1, "運営さんへ", 18, 10, 420)
	send(1, 0x30, hero, 1)
	label(35, "このツールを否定するならゲーム内で設定出来るようにしてください(切実)", 18, 35, 766)
	send(35, 0x30, bold, 1)
	label(2, "BPSR    /    PAD CONFIG     v1.0", 546, 10, 238)
	label(3, "設定ファイル", 18, 44, 102)
	send(3, 0x30, bold, 1)
	ctrl(4, "EDIT", "", 0x800000|0x880, 127, 44, 534, 26)
	btn(5, "手動選択", 670, 42, 114)
	label(6, "通常の保存場所　%USERPROFILE%\\AppData\\LocalLow\\bokura\\{StarASIA または StarASIA_STEAM}\\", 18, 74, 766)
	label(7, "localsave\\Env1\\{アカウントフォルダー}\\localsave.bytes　（キャラクター UID フォルダーの一つ上）", 18, 96, 766)
	label(8, "検出一覧・編集先", 18, 127, 109)
	send(8, 0x30, compact, 1)
	combo(9, 127, 127, 534)
	btn(10, "再スキャン", 670, 125, 114)
	label(11, "ボタン表記", 18, 165, 102)
	combo(12, 127, 165, 152)
	items(12, styleNames, prefs.Style)
	combo(13, 290, 165, 122)
	items(13, []string{"PAD 自動", "PAD 1", "PAD 2", "PAD 3", "PAD 4"}, 0)
	label(14, "XInput　接続確認中", 18, 198, 413)
	label(31, "直近　—", 18, 225, 414)
	label(32, "個別", 18, 257, 44)
	combo(15, 65, 257, 149)
	ctrl(33, "BUTTON", "共通を表示", 3, 221, 257, 107, 25)
	ctrl(34, "BUTTON", "拡張設定", 3, 18, 290, 94, 25)
	send(34, 0xf1, 0, 0)
	ctrl(17, "BUTTON", "変更のみ", 3, 332, 257, 103, 25)
	send(33, 0xf1, 1, 0)
	offBrush, _, _ = gdi.NewProc("CreateSolidBrush").Call(0xe7e1db)
	onBrush, _, _ = gdi.NewProc("CreateSolidBrush").Call(0x776900)
	for i := range grid {
		ctrl(40+i, "STATIC", "", 0x201, 442+(i%4)*87, 162+(i/4)*31, 81, 27)
		send(40+i, 0x30, bold, 1)
	}
	label(20, "※通常は使用しません", 113, 290, 154)
	send(20, 0x30, compact, 1)
	label(21, "変更前", 271, 290, 122)
	label(22, "補助ボタン", 401, 290, 116)
	label(23, "主ボタン", 530, 290, 125)
	for i := 0; i < lines; i++ {
		y := 319 + i*33
		n := 100 + 5*i
		ctrl(n, "STATIC", "", 0x80, 18, y, 249, 32)
		label(n+4, "", 271, y, 126)
		combo(n+1, 401, y, 117)
		combo(n+2, 530, y, 144)
		btn(n+3, "検出", 682, y-1, 70)
	}
	y := 319 + lines*33
	ctrl(24, "SCROLLBAR", "", 1, 764, 319, 20, lines*33-4)
	label(25, "", 18, y, 766)
	label(36, "参照元", 18, y+29, 70)
	combo(37, 90, y+29, 490)
	btn(29, "別キャラの設定を参照", 590, y+27, 194)
	label(26, "", 18, y+65, 390)
	btn(28, "元に戻す", 490, y+63, 108)
	btn(30, "バックアップして保存", 604, y+63, 180)
	style()
	refresh()
	call("SetTimer", window, 1, 25, 0)
}
func config() {
	if e := remember(prefs); e != nil {
		warn(e)
	}
}
func canLose() bool {
	return len(doc.changes()) == 0 || yes("未保存の変更を破棄しますか？")
}
func populate() {
	var l []string
	for _, f := range found {
		l = append(l, f.label)
	}
	items(9, l, current)
	populateReference()
}
func open(i int) {
	d, e := loadDoc(found[i].path)
	if e != nil {
		warn(e)
		set(9, current)
		return
	}
	doc = d
	current = i
	set(9, i)
	populateReference()
	text(4, d.path)
	send(4, 0xb1, U(len(syscall.StringToUTF16(d.path))-1), U(len(syscall.StringToUTF16(d.path))-1))
	send(4, 0xb7, 0, 0)
	prefs.Folder = filepath.Dir(d.path)
	config()
	send(33, 0xf1, 1, 0)
	updateModes("")
	send(17, 0xf1, 0, 0)
	refresh()
}
func scan() {
	busy = true
	defer func() { busy = false }()
	text(25, "Steam 版とランチャー版を検索中…")
	found = discover(filepath.Join(os.Getenv("USERPROFILE"), "AppData", "LocalLow", "bokura"), prefs.Folder)
	current = -1
	doc = document{}
	modes = nil
	text(4, "")
	items(15, nil, -1)
	populate()
	for i, f := range found {
		if strings.EqualFold(filepath.Dir(f.path), prefs.Folder) {
			open(i)
			return
		}
	}
	if len(found) == 1 && prefs.Folder == "" {
		open(0)
		return
	}
	refresh()
}
func checked(id int) bool { return send(id, 0xf0, 0, 0) == 1 }
func selectedMode() string {
	if m := get(15); m >= 0 && m < len(modes) {
		return modes[m]
	}
	return ""
}
func updateModes(previous string) {
	modes = regularModes(doc.rows, checked(34))
	var opts []string
	sel := 0
	for i, k := range modes {
		s := modeNames[k]
		if k == "" {
			s = "全モード"
		} else if s == "" {
			s = k
		}
		if previous != "" && previous == k {
			sel = i
		}
		opts = append(opts, s)
	}
	items(15, opts, sel)
}
func refresh() {
	offset = 0
	enable(33, !checked(34) && !checked(17))
	enable(15, !checked(17))
	visible = listRows(doc, selectedMode(), checked(34), checked(33), checked(17))
	draw()
}
func draw() {
	waiting = -1
	offset = max(0, min(offset, len(visible)-lines))
	call("SetScrollRange", controls[24], 2, 0, U(max(0, len(visible)-lines)), 1)
	call("SetScrollPos", controls[24], 2, U(offset), 1)
	for i := 0; i < lines; i++ {
		n := 100 + i*5
		show := offset+i < len(visible)
		for j := 0; j < 5; j++ {
			if show {
				call("ShowWindow", controls[n+j], 5)
			} else {
				call("ShowWindow", controls[n+j], 0)
			}
		}
		if !show {
			continue
		}
		k := visible[offset+i]
		r := doc.rows[k]
		s := displayName(doc.rows, k)
		if checked(17) || selectedMode() == "" {
			s = modeNames[r.Section] + " / " + s
		} else if !checked(34) && sharedRow(r) {
			s = "共通 ｜ " + s
		}
		if r != doc.info.Rows[k] {
			s = "● " + s
		}
		if len([]rune(s)) > 16 {
			send(n, 0x30, compact, 0)
		} else {
			send(n, 0x30, font, 0)
		}
		text(n, s)
		text(n+4, desc(doc.info.Rows[k]))
		set(n+1, r.Mod+1)
		set(n+2, idx(r.Key))
		text(n+3, "検出")
		for f := 1; f <= 3; f++ {
			enable(n+f, doc.editable(k, checked(34)))
		}
	}
	c := len(doc.changes())
	valid := doc.path != ""
	enable(37, valid && len(referenceIndices) > 0)
	enable(29, valid && get(37) >= 0 && get(37) < len(referenceIndices))
	enable(28, c > 0)
	enable(30, c > 0)
	text(26, fmt.Sprintf("検出 %d 件　表示 %d 件　変更 %d 件", len(found), len(visible), c))
	hint := "基本の変更は UI・タワー防衛の同じ操作にも反映します。個別に変更するには「拡張設定」をオンにします。"
	if checked(34) {
		hint = "拡張設定では保存ファイル内のモードごとに表示します。各モードの同名の操作は別々に編集できます。"
	}
	if !valid {
		hint = "検出一覧から設定ファイルを選択してください。見つからない場合は「手動選択」を使ってください。"
	}
	text(25, hint)
}
func poll() {
	mx.Lock()
	active = time.Now()
	v := pads
	mx.Unlock()
	slot := get(13) - 1
	if slot < 0 {
		for j, r := range v.Pads {
			if r.Connected && (slot < 0 || r.Seq > v.Pads[slot].Seq) {
				slot = j
			}
		}
	}
	s, prev := "XInput　未接続", "直近　—"
	var lit uint32
	if slot >= 0 && slot < 4 && v.Pads[slot].Connected {
		r := v.Pads[slot]
		lit = r.Mask
		if time.Since(r.PressedAt) < 90*time.Millisecond {
			lit |= r.Last
		}
		s = fmt.Sprintf("XInput　PAD %d　接続中", slot+1)
		var ns []string
		var hits []int
		for i, b := range codes {
			if r.Chord&b != 0 {
				ns = append(ns, monitorName(i))
			}
			if r.Last&b != 0 {
				hits = append(hits, keys[i+1])
			}
		}
		if len(ns) > 0 {
			prev = "直近　" + strings.Join(ns, " + ")
		}
		if waiting >= 0 && r.Seq > since && len(hits) == 1 && call("GetForegroundWindow") == window {
			doc.bind(waiting, hits[0], doc.rows[waiting].Mod, checked(34))
			draw()
		}
	}
	if !v.Available {
		s = "XInput を取得できません"
	}
	if lastInfo != s+prev {
		text(14, s)
		text(31, prev)
		lastInfo = s + prev
	}
	changed := lights ^ lit
	lights = lit
	for i, k := range grid {
		if changed&codes[k] != 0 {
			call("InvalidateRect", controls[40+i], 0, 1)
		}
	}
}

var lights uint32
var offBrush, onBrush U

func monitorName(k int) string {
	if k >= 12 {
		return []string{"↑", "↓", "←", "→"}[k-12]
	}
	if k == 10 || k == 11 {
		return [][]string{{"View", "Menu"}, {"Share", "Options"}, {"−", "＋"}}[prefs.Style][k-10]
	}
	if prefs.Style == 0 && (k == 8 || k == 9) {
		return []string{"LS / L3", "RS / R3"}[k-8]
	}
	return buttons[k+1]
}

var since uint64

var referenceIndices []int

func populateReference() {
	referenceIndices = nil
	var labels []string
	for i, f := range found {
		if i != current && !strings.EqualFold(f.path, doc.path) {
			referenceIndices = append(referenceIndices, i)
			labels = append(labels, f.label)
		}
	}
	items(37, labels, -1)
}
func reference() {
	j := get(37)
	if j < 0 || j >= len(referenceIndices) || doc.path == "" {
		return
	}
	src, e := loadDoc(found[referenceIndices[j]].path)
	if e != nil {
		warn(e)
		return
	}
	if strings.EqualFold(src.path, doc.path) {
		return
	}
	next, n := referenceRows(doc.rows, src.rows)
	if n == 0 {
		box("共通するPAD割り当てに変更はありません。", 64)
		return
	}
	if !yes(fmt.Sprintf("参照元：%s\n編集先：%s\n\n%d 件の割り当てを取り込みますか？", src.path, doc.path, n)) {
		return
	}
	trial := doc
	trial.rows = next
	if _, e := trial.output(); e != nil {
		warn(e)
		return
	}
	doc.rows = next
	refresh()
	box("取り込みました。変更内容を確認して保存してください。", 64)
}
func saveDoc() {
	warning := ""
	ui, td := doc.changeCounts()
	if ui+td > 0 {
		warning = fmt.Sprintf("\nうち UI %d 件・タワー防衛 %d 件", ui, td)
	}
	for i, r := range doc.rows {
		if r.Mod >= 0 && (r.Key == -1 || shoulder[r.Mod] == r.Key) {
			box(modeNames[r.Section]+" / "+name(r)+" の補助と主ボタンを確認してください。", 48)
			return
		}
		if r != doc.info.Rows[i] && r.Key != -1 && r.Section == "Play" {
			for j, o := range doc.rows {
				if i != j && o.Section == r.Section && o.Key == r.Key && o.Mod == r.Mod {
					warning += "\n重複　" + name(r) + " / " + name(o) + "  (" + desc(r) + ")"
					break
				}
			}
		}
	}
	if !yes(fmt.Sprintf("ゲームの終了を確認してください。\n%s\n\n%d 件の変更をバックアップ付きで保存しますか？", doc.path, len(doc.changes())) + warning) {
		return
	}
	bak, e := doc.save()
	if e != nil {
		warn(e)
		return
	}
	found[current] = describe(doc.path)
	populate()
	open(current)
	box("保存と読み戻しが完了しました。\n\nバックアップ\n"+bak, 64)
}
func action(id, code int) {
	if busy {
		return
	}
	if id >= 100 {
		line := (id - 100) / 5
		field := (id - 100) % 5
		if line+offset >= len(visible) {
			return
		}
		j := visible[line+offset]
		if !doc.editable(j, checked(34)) {
			return
		}
		r := &doc.rows[j]
		switch field {
		case 1:
			if code == 1 {
				doc.bind(j, r.Key, get(id)-1, checked(34))
				draw()
			}
		case 2:
			if code == 1 && get(id) >= 0 {
				key, mod := keys[get(id)], r.Mod
				if key == -1 {
					mod = -1
				}
				doc.bind(j, key, mod, checked(34))
				draw()
			}
		case 3:
			if code == 0 {
				old := waiting
				draw()
				if old == j {
					return
				}
				waiting = j
				since = 0
				mx.Lock()
				for _, p := range pads.Pads {
					since = max(since, p.Seq)
				}
				mx.Unlock()
				text(id, "取消")
				text(25, "割り当てるPADのボタンを1つ押してください。")
			}
		}
		return
	}
	if id == 9 || id == 12 || id == 13 || id == 15 || id == 37 {
		if code != 1 {
			return
		}
	} else if code != 0 {
		return
	}
	switch id {
	case 5:
		p := choose(false)
		if p == "" || !canLose() {
			return
		}
		if !strings.EqualFold(filepath.Base(p), filename) {
			box("編集対象の localsave.bytes を選んでください。", 48)
			return
		}
		if _, e := loadDoc(p); e != nil {
			warn(e)
			return
		}
		for j, f := range found {
			if strings.EqualFold(f.path, p) {
				open(j)
				return
			}
		}
		found = append(found, describe(p))
		populate()
		open(len(found) - 1)
	case 9:
		j := get(9)
		if j < 0 || j == current {
			return
		}
		if !canLose() {
			set(9, current)
			return
		}
		open(j)
	case 10:
		if canLose() {
			scan()
		}
	case 12:
		if j := get(12); j >= 0 {
			prefs.Style = j
			style()
			draw()
			config()
		}
	case 13:
		draw()
	case 34:
		updateModes(selectedMode())
		refresh()
	case 15:
		send(33, 0xf1, 0, 0)
		if selectedMode() == "Play" {
			send(33, 0xf1, 1, 0)
		}
		refresh()
	case 17, 33:
		refresh()
	case 37:
		draw()
	case 28:
		if canLose() {
			copy(doc.rows, doc.info.Rows)
			send(17, 0xf1, 0, 0)
			refresh()
		}
	case 29:
		reference()
	case 30:
		saveDoc()
	}
}
func wnd(h, m, w, l U) (ret U) {
	defer func() {
		if recover() != nil {
			waiting = -1
			box("処理を中止しました。再スキャンして設定をご確認ください。", 48)
		}
	}()
	switch m {
	case 0x138:
		for i, k := range grid {
			if l != 0 && controls[40+i] == l {
				bg, fg, brush := U(0xe7e1db), U(0x45331b), offBrush
				if lights&codes[k] != 0 {
					bg, fg, brush = 0x776900, 0xffffff, onBrush
				}
				setBG.Call(w, bg)
				setFG.Call(w, fg)
				return brush
			}
		}
	case 0x111:
		action(int(w&65535), int(w>>16)&65535)
		return 0
	case 0x113:
		poll()
		return 0
	case 0x115:
		if l == controls[24] {
			switch w & 65535 {
			case 0:
				offset--
			case 1:
				offset++
			case 2:
				offset -= lines
			case 3:
				offset += lines
			case 4, 5:
				offset = int(w>>16) & 65535
			case 6:
				offset = 0
			case 7:
				offset = len(visible)
			}
			draw()
		}
		return 0
	case 0x20a:
		offset -= int(int16(w>>16)) * 3 / 120
		draw()
		return 0
	case 0x10:
		if canLose() {
			call("DestroyWindow", h)
		}
		return 0
	case 2:
		gdi.NewProc("DeleteObject").Call(offBrush)
		gdi.NewProc("DeleteObject").Call(onBrush)
		call("PostQuitMessage", 0)
		return 0
	case 0x8001:
		scan()
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
}
func main() {
	runtime.LockOSThread()
	defer pins.Unpin()
	inst, _, _ = kernel.NewProc("GetModuleHandleW").Call(0)
	prefs = preferences()
	var work rect
	call("SystemParametersInfoW", 48, 0, ptr(&work), 0)
	width, height := int(work.R-work.L), int(work.B-work.T)
	if width < 1 || height < 1 {
		width = 1024
		height = 768
	}
	scale = min(1.0, float64(width-16)/802, float64(height-58)/644)
	lines = max(6, min(18, (int(float64(height-58)/scale)-446)/33))
	font = makeFont(15, 400)
	compact = makeFont(13, 400)
	bold = makeFont(15, 700)
	hero = makeFont(21, 700)
	cname := ws("BpsrPadConfig10")
	class := wc{Proc: syscall.NewCallback(wnd), Instance: inst, Icon: call("LoadIconW", 0, 32512), Cursor: call("LoadCursorW", 0, 32512), BG: 16, Name: ptr(cname)}
	if call("RegisterClassW", ptr(&class)) == 0 {
		box("ウィンドウを登録できません。", 16)
		return
	}
	st := U(0xca0000)
	r := rect{R: int32(px(802)), B: int32(px(446 + lines*33))}
	call("AdjustWindowRect", ptr(&r), st, 0)
	ww, hh := int(r.R-r.L), int(r.B-r.T)
	window = call("CreateWindowExW", 0, ptr(cname), txt(title), st, U(int(work.L)+(width-ww)/2), U(int(work.T)+(height-hh)/2), U(ww), U(hh), 0, 0, inst, 0)
	runtime.KeepAlive(cname)
	if window == 0 {
		box("ウィンドウを開けません。", 16)
		return
	}
	busy = true
	build()
	busy = false
	go padLoop()
	call("ShowWindow", window, 5)
	call("UpdateWindow", window)
	call("PostMessageW", window, 0x8001, 0, 0)
	var msg msg
	for {
		pins.Unpin()
		if int32(call("GetMessageW", ptr(&msg), 0, 0, 0)) <= 0 {
			break
		}
		if msg.M == 0x20a && call("SendMessageW", msg.H, 0x157, 0, 0) == 0 {
			wnd(window, 0x20a, msg.W, msg.L)
			continue
		}
		if call("IsDialogMessageW", window, ptr(&msg)) == 0 {
			call("TranslateMessage", ptr(&msg))
			call("DispatchMessageW", ptr(&msg))
		}
	}
}
