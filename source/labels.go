package main

import "fmt"

var labels = map[string]string{
	"Jump":                     "ジャンプ",
	"Interact":                 "アクション / インタラクト",
	"Resonance1":               "環境共鳴能力1",
	"Resonance2":               "環境共鳴能力2",
	"ComAttack":                "通常攻撃",
	"Dash":                     "ダッシュ / 回避",
	"SpecialSkill":             "特殊攻撃",
	"Move":                     "移動",
	"Rotation":                 "視点の回転",
	"Zoom":                     "ズームアウト/ズームイン",
	"Mounts":                   "乗り物召喚 / 解除",
	"UltimateSkill":            "究極スキル",
	"QuickUse1":                "アイテム使用",
	"LockTarget":               "ロックオン/切替",
	"CancelMulAct":             "インタラクト解除",
	"UseQuestItem":             "クエストアイテム",
	"HideUI":                   "UI非表示",
	"TrackQuest":               "クエスト目標を追跡/長押しでナビ開始",
	"EnableMap":                "マップON/OFF",
	"Quest":                    "クエスト",
	"Chat":                     "ソーシャルモード",
	"Role":                     "キャラクター",
	"Photograph":               "撮影",
	"Backpack":                 "所持品/一時所持品",
	"Team":                     "パーティ",
	"Season":                   "シーズンセンター",
	"ExitDungeon":              "ダンジョンから退出/チャンネル選択",
	"ExitUI":                   "メニュー",
	"MouseVisible":             "カーソル表示",
	"QuickItemUsage":           "アイテムを使用",
	"ExtraSkillSlot":           "エクストラスキル",
	"TipsAgree":                "招待承認",
	"TipsRefuse":               "招待拒否",
	"AutoBattle":               "オートバトル",
	"HelpView":                 "イラストガイド",
	"ExpressionFast":           "クイックホイール",
	"ShortcutMenu":             "クイック操作",
	"TrackUITurnLeft":          "クエスト切り替え（左）",
	"TrackUITurnRight":         "クエスト切り替え（右）",
	"TakeMedicineLeft":         "左でアイテム切り替え",
	"TakeMedicineRight":        "右でアイテム切り替え",
	"OpenExpandSkill":          "スキルパレット",
	"HomeBluePrint":            "ホーム設計図",
	"SceneLine":                "チャンネル選択",
	"ExpressionSetting":        "クイックホイールを編集する",
	"FishingClick":             "クリックで釣り/収杆する",
	"FishingBait":              "釣り餌追加",
	"FishingRod":               "釣り竿追加",
	"Confirm":                  "決定",
	"Cancel":                   "キャンセル",
	"Skill1":                   "マスタリースキル 1",
	"ProfessionSkill1":         "ロールスキル 1",
	"SupportSkill1":            "バトルイマジン 1",
	"Skill2":                   "マスタリースキル 2",
	"ProfessionSkill2":         "ロールスキル 2",
	"SupportSkill2":            "バトルイマジン 2",
	"Skill3":                   "マスタリースキル 3",
	"ProfessionSkill3":         "ロールスキル 3",
	"SupportSkill3":            "バトルイマジン 3",
	"Skill4":                   "マスタリースキル 4",
	"ProfessionSkill4":         "ロールスキル 4",
	"SupportSkill4":            "バトルイマジン 4",
	"NavigateInteraction":      "インタラクト対象の切り替え",
	"TalentView":               "アビリティ",
	"CutsceneQTE":              "ムービー中のボタン入力",
	"RecommendEvent":           "おすすめイベント",
	"UnionView":                "ギルド",
	"SkillView":                "スキル",
	"EquipView":                "装備",
	"PathFinding":              "ナビ開始",
	"PetWheel":                 "アテンドイマジンを召喚する",
	"TempBag":                  "一時所持品",
	"ExitUINew":                "メニューを開く／閉じる",
	"MouseShowJoystick":        "カーソルの表示/非表示",
	"MouseLeftButton":          "左クリック",
	"MouseWheelYAxis":          "ホイールの上下操作",
	"MouseAxis":                "カーソル移動",
	"TakePhoto":                "撮影",
	"PhotoViewShowHide":        "画面を非表示にする",
	"CameraMove":               "カメラパン",
	"CameraLensMove":           "カメラ移動",
	"TakePhotoZoom":            "カメラのズームイン/アウト",
	"PhotoPcLeftViewShow":      "左ポップアップウィンドウを非表示にする",
	"PhotoPcRightViewShow":     "右ポップアップウィンドウを非表示にする",
	"PhotoGamepadPointVisible": "カーソルの表示/非表示",
	"ExpressionPageSwitch":     "クイックホイールを切り替える",
	"FishingLevel":             "釣りレベルを見る",
	"FishingStudy":             "釣り研究",
	"FishingGuide":             "釣りガイド",
	"FishingSetting":           "釣り設定",
}
var modeNames = map[string]string{"Play": "基本", "UI": "UI", "TakePhotoCommon": "撮影", "Fishing": "釣り", "Expression": "クイックホイール", "Default": "共通", "BandPerformance": "演奏", "TowerDefense": "タワー防衛"}

func name(r Row) string {
	if s := labels[r.Name]; s != "" {
		return s
	}
	return fmt.Sprintf("操作番号 %d", r.ID)
}

func displayName(rows []Row, i int) string {
	r := rows[i]
	v := name(r)
	if r.Name == "ExpressionPageSwitch" || r.Name == "NavigateInteraction" {
		second := false
		for _, x := range rows[:i] {
			if x.Name == r.Name && x.Section == r.Section {
				second = true
				break
			}
		}
		if r.Name == "ExpressionPageSwitch" {
			if second {
				return v + "-前"
			}
			return v + "-後"
		}
		if second {
			return v + " ②"
		}
		return v + " ①"
	}
	if r.Section == "TakePhotoCommon" && r.Name == "Photograph" {
		return "撮影モードを開く"
	}
	return v
}
func priorityFor(mode string) map[string]int {
	order := []string{"Jump", "Dash", "Interact", "Resonance1", "Resonance2", "ComAttack", "SpecialSkill"}
	switch mode {
	case "TakePhotoCommon":
		order = []string{"CameraLensMove", "TakePhotoZoom", "CameraMove", "PhotoViewShowHide", "TakePhoto", "PhotoGamepadPointVisible", "PhotoPcLeftViewShow", "PhotoPcRightViewShow"}
	case "Expression":
		order = []string{"ExpressionSetting", "ExpressionPageSwitch"}
	case "Fishing":
		order = []string{"FishingLevel", "FishingStudy", "FishingBait", "FishingRod", "FishingClick", "FishingGuide", "FishingSetting"}
	}
	a := map[string]int{}
	for i, k := range order {
		a[k] = i + 1
	}
	return a
}
