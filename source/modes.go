package main

import "sort"

var normal = []string{"Play", "TakePhotoCommon", "Expression", "Fishing"}
var shared = []string{"Move", "Jump", "Dash", "ComAttack", "SpecialSkill", "Skill1", "Skill2", "Skill3", "Skill4", "UltimateSkill", "Interact", "EnableMap", "Photograph", "Mounts", "TipsAgree", "TipsRefuse", "AutoBattle", "LockTarget", "Zoom", "Rotation"}
var basic = []string{"Resonance1", "Resonance2", "SupportSkill1", "SupportSkill2", "ProfessionSkill1", "ProfessionSkill2", "ProfessionSkill3", "ProfessionSkill4", "ExtraSkillSlot", "Season", "RecommendEvent", "UnionView", "Backpack", "Role", "SkillView", "TalentView", "EquipView", "Quest", "TrackQuest", "TrackUITurnLeft", "TrackUITurnRight", "Chat", "TakeMedicineLeft", "QuickUse1", "TakeMedicineRight", "QuickItemUsage", "Team", "ExpressionFast", "ShortcutMenu", "ExitDungeon", "PetWheel", "HelpView", "CancelMulAct", "HideUI", "MouseShowJoystick"}

func regularModes(rows []Row, extra bool) []string {
	var out []string
	has := map[string]bool{}
	for _, r := range rows {
		has[r.Section] = true
	}
	for _, m := range normal {
		if has[m] {
			out = append(out, m)
			delete(has, m)
		}
	}
	if extra {
		for _, r := range rows {
			if has[r.Section] {
				out = append(out, r.Section)
				delete(has, r.Section)
			}
		}
		out = append(out, "")
	}
	return out
}
func sharedRow(r Row) bool {
	if r.Section != "Play" {
		return false
	}
	for _, k := range shared {
		if r.Name == k {
			return true
		}
	}
	return false
}
func listRows(d document, m string, extra, common, only bool) []int {
	var ids []int
	rank := priorityFor(m)
	if m == "Play" {
		rank = map[string]int{}
		for j, k := range basic {
			rank[k] = j + 1
		}
	}
	sr := map[string]int{}
	for i, k := range shared {
		sr[k] = i + 1
	}
	value := func(r Row) int {
		if sharedRow(r) && (m == "Play" || !extra) {
			return sr[r.Name]
		}
		if rank[r.Name] > 0 {
			return 100 + rank[r.Name]
		}
		return 999
	}
	for i, r := range d.rows {
		if only {
			if r != d.info.Rows[i] {
				ids = append(ids, i)
			}
			continue
		}
		if extra {
			if m == "" || r.Section == m {
				ids = append(ids, i)
			}
			continue
		}
		if sharedRow(r) {
			if common {
				ids = append(ids, i)
			}
			continue
		}
		if m == r.Section && rank[r.Name] > 0 {
			ids = append(ids, i)
		}
	}
	if !only && m != "" {
		sort.SliceStable(ids, func(i, j int) bool { return value(d.rows[ids[i]]) < value(d.rows[ids[j]]) })
	}
	return ids
}
