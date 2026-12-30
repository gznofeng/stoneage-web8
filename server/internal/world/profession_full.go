package world

import (
	"context"
	"encoding/json"
	"sort"

	"sa/server/internal/battle"
	"sa/server/internal/data"
	"sa/server/internal/store"
)

const professionFullProficiency = 10000

// fullProfessionSkillRecords 返回该职业全部技能（含职业公共的 63/64/65）按 ID 排序、熟练度 10000 的记录。
func fullProfessionSkillRecords(game *data.Game, class int) []learnedProfessionSkill {
	if game == nil || class <= 0 || class > professionHunter {
		return nil
	}
	ids := make([]int, 0, 32)
	for id, skill := range game.ProfessionSkills {
		if skill.Class == class || skill.Class == 4 {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	records := make([]learnedProfessionSkill, 0, len(ids))
	for _, id := range ids {
		records = append(records, learnedProfessionSkill{ID: id, Proficiency: professionFullProficiency})
	}
	return records
}

func (w *World) fillProfessionSkillsMax(dst *string, class int) bool {
	records := fullProfessionSkillRecords(w.game, class)
	if len(records) == 0 {
		return false
	}
	raw, _ := json.Marshal(records)
	value := string(raw)
	if *dst == value {
		return false
	}
	*dst = value
	return true
}

// FillAllProfessionSkills 启动时给所有已就职角色（含离线、含 AI）补满全部职业技能并设满熟练度。
// 返回实际修改的角色数；只在启动关服迁移阶段调用，不覆盖在线世界状态。
func FillAllProfessionSkills(ctx context.Context, db store.Store, game *data.Game) (int, error) {
	chars, err := db.AllCharacters(ctx)
	if err != nil {
		return 0, err
	}
	changed := 0
	for _, c := range chars {
		if c.Profession < professionFighter || c.Profession > professionHunter {
			continue
		}
		records := fullProfessionSkillRecords(game, c.Profession)
		if len(records) == 0 {
			continue
		}
		raw, _ := json.Marshal(records)
		value := string(raw)
		if c.ProfessionSkills == value && c.ProfessionPoints == 0 {
			continue
		}
		c.ProfessionSkills = value
		c.ProfessionPoints = 0
		if err := db.SaveProgress(ctx, c); err != nil {
			return changed, err
		}
		changed++
	}
	return changed, nil
}

// maxMagicProficiencyAndResist 把地水火风魔法熟练度与魔抗都设为 100；保留材料与其他经验栏。
func maxMagicProficiencyAndResist(m *battle.MagicSkill) bool {
	if m == nil {
		return false
	}
	changed := false
	for i := 0; i < 4; i++ {
		if m.Lv[i] != 100 {
			m.Lv[i] = 100
			changed = true
		}
		if m.Res[i] != 100 {
			m.Res[i] = 100
			changed = true
		}
	}
	return changed
}

// FillAllMaxMagic 启动时给全部已存在角色（离线/在线存档）把魔法熟练度与魔抗补满到 100。
func FillAllMaxMagic(ctx context.Context, db store.Store) (int, error) {
	chars, err := db.AllCharacters(ctx)
	if err != nil {
		return 0, err
	}
	changed := 0
	for _, c := range chars {
		m := parseMagic(c.Magic)
		if !maxMagicProficiencyAndResist(m) {
			continue
		}
		c.Magic = magicString(m)
		if err := db.SaveProgress(ctx, c); err != nil {
			return changed, err
		}
		changed++
	}
	return changed, nil
}
