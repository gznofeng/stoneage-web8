package world

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// professionTreeTestGame 复制一份游戏数据并加载职业教官与技能目录（data.Load 本身不带职业数据）。
func professionTreeTestGame(t *testing.T, base *data.Game) *data.Game {
	t.Helper()
	game := *base
	game.NPCs = make(map[int][]data.NPC, len(base.NPCs))
	for floor, npcs := range base.NPCs {
		game.NPCs[floor] = append([]data.NPC(nil), npcs...)
	}
	game.ProfessionSkills = nil
	dir := os.Getenv("STONEAGE_TEST_DATA")
	if dir == "" {
		dir = "../../../gamedata"
	}
	pack := filepath.Join(filepath.Dir(filepath.Clean(dir)), "profession-data")
	added, err := game.RestoreProfessionTeachers(pack)
	if err != nil || added == 0 || len(game.ProfessionSkills) != 72 {
		t.Fatalf("profession teachers: added=%d skills=%d err=%v", added, len(game.ProfessionSkills), err)
	}
	return &game
}

// 职业技能树：技能列表/前置/层数、等级与熟练度、加点学习、未就职提示、转生要求。
func TestProfessionTree(t *testing.T) {
	w, db, _ := setupWithGame(t, professionTreeTestGame(t, testWorldGame(t)))
	c := newChar(t, db, "proftree", 1000, 47, 82)
	id := int(c.ID)
	cl := &fakeClient{}
	w.Enter(c, cl)

	// 未就职：只回提示，不给技能。
	w.Do(func() {
		p := w.players[id]
		res := w.professionTreeResponse(p, "")
		if res.Profession != 0 || res.Message == "" || len(res.Skills) != 0 {
			t.Errorf("unemployed tree = %+v", res)
		}
	})
	w.ProfessionTree(id)
	if m, ok := find[*proto.ProfessionTree](cl.take()); !ok || m.Profession != 0 || !strings.Contains(m.Message, "未就职") {
		t.Fatalf("unemployed message = %+v", m)
	}

	// 白狼勇士（class 1）：20 个技能；22 暴击是独立技能，24 双重攻击要 23 连环攻击 熟练度 70。
	w.Do(func() {
		p := w.players[id]
		p.char.Profession, p.char.ProfessionLevel, p.char.ProfessionPoints = professionFighter, 1, 2
		p.char.Gold = 1000000
		res := w.professionTreeResponse(p, "")
		if res.Profession != 1 || res.ProfessionName != professionNames[1] || res.Level != 1 || res.Points != 2 || res.Total != 0 || res.NextNeed != 7000 || res.MaxSkills != maxProfessionSkills || res.Learned != 0 {
			t.Errorf("tree summary = %+v", res)
		}
		if len(res.Skills) != 20 {
			t.Errorf("fighter skills = %d, want 20", len(res.Skills))
		}
		byID := map[int]proto.ProfessionTreeSkill{}
		for _, s := range res.Skills {
			byID[s.ID] = s
		}
		root := byID[22]
		if !root.CanLearn || root.Tier != 0 || root.Reason != "" || !strings.Contains(root.Prereq, "独立技能") {
			t.Errorf("暴击 = %+v", root)
		}
		adv := byID[24]
		if adv.CanLearn || adv.Tier == 0 || !strings.Contains(adv.Prereq, "连环攻击") || adv.Reason != "尚未学会连环攻击！" {
			t.Errorf("双重攻击 = %+v", adv)
		}
		if byID[26].Tier != 1 || !strings.Contains(byID[26].Prereq, "专注战斗") {
			t.Errorf("枪熟练度 tier/pre = %+v", byID[26])
		}
	})

	// 加点学习：1 点职业技能点 + 原价石币。
	w.ProfessionLearn(id, 22)
	if m, ok := find[*proto.ProfessionTree](cl.take()); !ok || m.Points != 1 || m.Learned != 1 || m.Total != 1000 {
		t.Errorf("learn message = %+v", m)
	}
	w.Do(func() {
		p := w.players[id]
		var learned []learnedProfessionSkill
		if err := json.Unmarshal([]byte(p.char.ProfessionSkills), &learned); err != nil || len(learned) != 1 || learned[0].ID != 22 || learned[0].Proficiency != 1000 {
			t.Errorf("learned = %+v err %v", learned, err)
		}
		if p.char.ProfessionPoints != 1 || p.char.Gold != 1000000-1000 {
			t.Errorf("after learn points=%d gold=%d", p.char.ProfessionPoints, p.char.Gold)
		}
		res := w.professionTreeResponse(p, "")
		for _, s := range res.Skills {
			if s.ID == 22 && (!s.Learned || s.Level != 1 || s.Proficiency != 1000 || s.CanLearn) {
				t.Errorf("learned row = %+v", s)
			}
		}
	})

	// 前置熟练度不够 → 拒绝；熟练度够但没转生（教官 warsk2 要求 trans>=1）→ 拒绝；转生后可以学。
	w.Do(func() {
		p := w.players[id]
		p.char.ProfessionSkills = `[{"ID":23,"Proficiency":6999}]`
		p.char.ProfessionPoints, p.char.Gold = 2, 1000000
		if msg := w.learnProfessionFromTree(p, 24); !strings.Contains(msg, "熟练度不足 70") {
			t.Errorf("24 with low proficiency: %q", msg)
		}
		p.char.ProfessionSkills = `[{"ID":23,"Proficiency":7000}]`
		p.char.Trans = 0
		if msg := w.learnProfessionFromTree(p, 24); !strings.Contains(msg, "转生次数不足") {
			t.Errorf("24 without rebirth: %q", msg)
		}
		p.char.Trans = 1
		if msg := w.learnProfessionFromTree(p, 24); msg != "" {
			t.Errorf("learn 24 with 转生 1: %s", msg)
		}
		if p.char.ProfessionPoints != 1 || p.char.Gold != 1000000-100000 {
			t.Errorf("after learn 24 points=%d gold=%d", p.char.ProfessionPoints, p.char.Gold)
		}
	})

	// 总熟练度：63/64/65 按 5000 计。
	w.Do(func() {
		p := w.players[id]
		p.char.ProfessionSkills = `[{"ID":23,"Proficiency":2500},{"ID":63,"Proficiency":5000}]`
		if res := w.professionTreeResponse(p, ""); res.Total != 7500 || res.Learned != 2 {
			t.Errorf("total = %d learned = %d, want 7500/2", res.Total, res.Learned)
		}
	})

	// 其他职业也各有自己的技能树（法师 21 个、追猎者 28 个）。
	for class, want := range map[int]int{professionWizard: 21, professionHunter: 28} {
		w.Do(func() {
			p := w.players[id]
			p.char.Profession, p.char.ProfessionPoints = class, 5
			p.char.ProfessionSkills = ""
			p.char.Trans = 5
			if res := w.professionTreeResponse(p, ""); len(res.Skills) != want {
				t.Errorf("class %d skills = %d, want %d", class, len(res.Skills), want)
			}
		})
	}
}
