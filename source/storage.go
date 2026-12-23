package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const title = "BPSRパッドコンフィグ修正ツール"
const filename = "localsave.bytes"

type pref struct {
	Folder string
	Style  int
}

func configPath() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "BPSRPadConfig", "settings.json")
}
func preferences() pref {
	var p pref
	b, _ := os.ReadFile(configPath())
	json.Unmarshal(b, &p)
	if p.Style < 0 || p.Style > 2 {
		p.Style = 0
	}
	return p
}
func remember(p pref) error {
	path := configPath()
	if !filepath.IsAbs(path) {
		return errors.New("LOCALAPPDATA を取得できません")
	}
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	data, _ := json.Marshal(p)
	return atomicWrite(path, data)
}
func atomicWrite(path string, data []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".bpsr-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	err := f.Close()
	if e != nil {
		return e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

type candidate struct {
	path, label string
	mtime       time.Time
}
type document struct {
	path string
	raw  []byte
	info Info
	rows []Row
}

func loadDoc(path string) (doc document, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("設定形式を読み取れません。ゲームの更新またはファイルの種類を確認してください。")
		}
	}()
	st, e := os.Stat(path)
	if e != nil {
		return doc, e
	}
	if !st.Mode().IsRegular() || st.Size() > 16<<20 {
		return doc, errors.New("設定ファイルのサイズまたは種類を確認してください。")
	}
	data, e := os.ReadFile(path)
	if e != nil {
		return doc, e
	}
	i := parse(unpack(data))
	if !i.Account {
		return doc, errors.New("旧設定です。キャラクターUIDの一つ上のフォルダーにある localsave.bytes を選択してください。")
	}
	return document{path, data, i, append([]Row(nil), i.Rows...)}, nil
}
func describe(path string) candidate {
	dir := filepath.Dir(path)
	name := filepath.Base(dir)
	parent := filepath.Dir(dir)
	if strings.EqualFold(filepath.Base(parent), "Env1") {
		name = filepath.Base(filepath.Dir(filepath.Dir(parent))) + "   /   " + name
	}
	var uid []string
	items, _ := os.ReadDir(dir)
	for _, v := range items {
		if v.IsDir() && strings.Trim(v.Name(), "0123456789") == "" {
			uid = append(uid, v.Name())
		}
	}
	if len(uid) > 0 {
		name += "     UID  " + strings.Join(uid, ", ")
	}
	var m time.Time
	if st, e := os.Stat(path); e == nil {
		m = st.ModTime()
		name += "     " + m.Format("2006/01/02 15:04")
	}
	return candidate{path, name, m}
}
func discover(root, previous string) []candidate {
	var list []candidate
	add := func(p string) {
		for _, v := range list {
			if strings.EqualFold(p, v.path) {
				return
			}
		}
		if _, e := loadDoc(p); e == nil {
			list = append(list, describe(p))
		}
	}
	if filepath.IsAbs(previous) {
		add(filepath.Join(previous, filename))
	}
	editions, _ := os.ReadDir(root)
	for _, edition := range editions {
		if !edition.IsDir() {
			continue
		}
		env := filepath.Join(root, edition.Name(), "localsave", "Env1")
		dirs, _ := os.ReadDir(env)
		for _, dir := range dirs {
			if dir.IsDir() {
				add(filepath.Join(env, dir.Name(), filename))
			}
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].mtime.After(list[j].mtime) })
	return list
}
func (d document) changes() []Change {
	var cs []Change
	for i, r := range d.rows {
		if r != d.info.Rows[i] {
			cs = append(cs, Change{r.At, r.Type, r.Key, r.Mod})
		}
	}
	return cs
}
func (d document) output() (result []byte, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("ボタンの組み合わせを確認してください。補助と主ボタンは別々に指定してください。")
		}
	}()
	result = patch(unpack(d.raw), d.info, d.changes())
	i := parse(unpack(result))
	for j, r := range i.Rows {
		check(r == d.rows[j])
	}
	return
}
func (d document) save() (string, error) {
	out, e := d.output()
	if e != nil {
		return "", e
	}
	same := func() bool { b, e := os.ReadFile(d.path); return e == nil && bytes.Equal(b, d.raw) }
	conflict := errors.New("元ファイルが変更されています。再スキャンで読み直してください。")
	if !same() {
		return "", conflict
	}
	bak := d.path + "." + time.Now().Format("20060102-150405.000000") + ".bak"
	f, e := os.OpenFile(bak, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	_, e = f.Write(d.raw)
	if e == nil {
		e = f.Sync()
	}
	ec := f.Close()
	if e != nil {
		return "", e
	}
	if ec != nil {
		return "", ec
	}
	v, e := os.ReadFile(bak)
	if e != nil || !bytes.Equal(v, d.raw) {
		return "", errors.New("バックアップの検証に失敗しました")
	}
	if !same() {
		return bak, conflict
	}
	if e = atomicWrite(d.path, out); e != nil {
		return bak, e
	}
	if v, e = os.ReadFile(d.path); e != nil || !bytes.Equal(v, out) {
		return bak, fmt.Errorf("保存結果を確認できません。バックアップ %s", bak)
	}
	return bak, nil
}
