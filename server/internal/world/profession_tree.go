package world

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 职业技能树（客户端右上角按钮）：看当前职业的全部技能、等级/熟练度，并在有职业技能点时加点学习。
// 学习规则与教官（professionShop）一致：1 点职业技能点 + 技能原价石币，要满足职业、前置技能与熟练度、
// 技能数量上限；技能树不要求站在教官面前，转生次数要求取能教它的教官里最低的。

// professionTotalProficiency 是已学技能的总熟练度；原版 63/64/65 按 5000 计（职业等级按 ×7000 判定）。
func professionTotalProficiency(learned []learnedProfessionSkill) int {
	total := 0
	for _, s := range learned {
		switch s.ID {
		case 63, 64, 65:
			total += 5000
		default:
			total += s.Proficiency
		}
	}
	return total
}

// ProfessionTree 响应客户端 ProfessionTreeReq：没就职时回 profession=0 和提示，否则一整棵技能树。
func (w *World) ProfessionTree(charID int) {
	w.Do(func() {
		e := w.players[charID]
		if e == nil {
			return
		}
		w.sendProfessionTree(e, "")
	})
}

// ProfessionLearn 响应技能树上的「加点」：学习一个技能。
func (w *World) ProfessionLearn(charID, skillID int) {
	w.Do(func() {
		e := w.players[charID]
		if e == nil {
			return
		}
		if msg := w.learnProfessionFromTree(e, skillID); msg != "" {
			w.sendProfessionTree(e, msg)
		}
	})
}

func (w *World) sendProfessionTree(e *entity, message string) {
	if e.client == nil {
		return
	}
	e.client.Send(w.professionTreeResponse(e, message))
}

func (w *World) professionSkillName(id int) string {
	if skill, ok := w.game.ProfessionSkills[id]; ok && skill.Name != "" {
		return skill.Name
	}
	return fmt.Sprintf("技能%d", id)
}

// professionPrerequisiteText 把前置条件写成一句话（独立技能 / 前置：…）。
func (w *World) professionPrerequisiteText(skill data.ProfessionSkill) string {
	var ands, ors []string
	anyBattle := false
	for _, req := range skill.Prerequisites {
		switch {
		case req.SkillID == 0:
		case req.SkillID == -1:
			anyBattle = true
		case req.Proficiency == 0:
			ors = append(ors, w.professionSkillName(req.SkillID))
		default:
			ands = append(ands, fmt.Sprintf("%s 熟练度≥%d", w.professionSkillName(req.SkillID), req.Proficiency))
		}
	}
	var parts []string
	if anyBattle {
		parts = append(parts, "先学会任一战斗技能")
	}
	if len(ands) > 0 {
		parts = append(parts, strings.Join(ands, "、"))
	}
	if len(ors) > 0 {
		parts = append(parts, "先学会 "+strings.Join(ors, "、")+" 之一")
	}
	if len(parts) == 0 {
		return "独立技能（无前置）"
	}
	return "前置：" + strings.Join(parts, "；")
}

// professionSkillTier 是技能在树里的层数：无前置为 0，前置技能的最大层数 +1（同职业的前置才计入）。
func (w *World) professionSkillTier(id, class int, memo map[int]int, visiting map[int]bool) int {
	if tier, ok := memo[id]; ok {
		return tier
	}
	if visiting[id] {
		return 0
	}
	visiting[id] = true
	defer delete(visiting, id)
	skill, ok := w.game.ProfessionSkills[id]
	if !ok {
		return 0
	}
	best := -1
	for _, req := range skill.Prerequisites {
		if req.SkillID <= 0 {
			continue
		}
		pre, ok := w.game.ProfessionSkills[req.SkillID]
		if !ok || pre.Class != class {
			continue
		}
		if d := w.professionSkillTier(req.SkillID, class, memo, visiting); d > best {
			best = d
		}
	}
	tier := 0
	if best >= 0 {
		tier = best + 1
	}
	memo[id] = tier
	return tier
}

// professionSkillTransNeed 是技能树学习该技能所需的转生次数：取所有能教它的教官（welfare NPC 的 trans）里最低的；
// 没有教官教的技能不要求转生。
func (w *World) professionSkillTransNeed(skillID int) int {
	need, seen := 0, false
	for _, npcs := range w.game.NPCs {
		for _, n := range npcs {
			if n.Function != "welfare" {
				continue
			}
			listed := false
			for _, id := range data.ProfessionShopSkillIDs(n) {
				if id == skillID {
					listed = true
					break
				}
			}
			if !listed {
				continue
			}
			trans := 0
			if v, ok := data.ArgField(n.Arg, "trans"); ok {
				trans = data.Atoi(v)
			}
			if !seen || trans < need {
				need, seen = trans, true
			}
		}
	}
	return need
}

// professionTreeLearnReason 是技能树加点的拒绝原因；空串表示可以学。
func (w *World) professionTreeLearnReason(e *entity, skill data.ProfessionSkill, learned []learnedProfessionSkill) string {
	if reason := w.professionSkillRefusal(e, skill, learned, skill.Price); reason != "" {
		return reason
	}
	if need := w.professionSkillTransNeed(skill.ID); e.char.Trans < need {
		return fmt.Sprintf("转生次数不足，需要 %d 转以上。", need)
	}
	return ""
}

func (w *World) learnProfessionFromTree(e *entity, id int) string {
	if e.fight != nil {
		return "战斗中不能学习技能。"
	}
	skill, ok := w.game.ProfessionSkills[id]
	if !ok {
		return "没有这个技能。"
	}
	var learned []learnedProfessionSkill
	if e.char.ProfessionSkills != "" {
		if err := json.Unmarshal([]byte(e.char.ProfessionSkills), &learned); err != nil {
			return "无法读取已学技能。"
		}
	}
	if reason := w.professionTreeLearnReason(e, skill, learned); reason != "" {
		return reason
	}
	proficiency := 1000
	if id == 63 || id == 64 || id == 65 {
		proficiency = 5000
	}
	record, _ := json.Marshal(append(learned, learnedProfessionSkill{ID: id, Proficiency: proficiency}))
	e.char.ProfessionSkills = string(record)
	e.char.ProfessionPoints--
	e.noteResidentGold("学习职业技能 " + skill.Name)
	e.char.Gold -= skill.Price
	w.sysMsg(e, fmt.Sprintf("您学习了 %s，剩余学习点数 %d。", skill.Name, e.char.ProfessionPoints), colorYellow)
	w.sendInventory(e)
	w.sendStatus(e)
	w.saveProgress(e)
	w.sendProfessionTree(e, "")
	return ""
}

func (w *World) professionTreeResponse(e *entity, message string) *proto.ProfessionTree {
	c := &e.char
	out := &proto.ProfessionTree{
		Profession: c.Profession, Level: c.ProfessionLevel, Points: c.ProfessionPoints,
		MaxSkills: maxProfessionSkills, Message: message, NextNeed: c.ProfessionLevel * 7000,
	}
	if c.Profession <= professionNone || c.Profession > professionHunter {
		out.Profession = professionNone
		if out.Message == "" {
			out.Message = "你尚未就职，无法查看职业技能树。"
		}
		return out
	}
	out.ProfessionName = professionNames[c.Profession]
	learned := learnedProfessionSkills(e)
	out.Learned = len(learned)
	out.Total = professionTotalProficiency(learned)
	byID := make(map[int]learnedProfessionSkill, len(learned))
	for _, s := range learned {
		byID[s.ID] = s
	}
	memo := map[int]int{}
	skills := make([]proto.ProfessionTreeSkill, 0, len(w.game.ProfessionSkills))
	for _, s := range w.game.ProfessionSkills {
		if s.Class != c.Profession {
			continue
		}
		row := proto.ProfessionTreeSkill{
			ID: s.ID, Name: s.Name, Desc: s.Description, Price: s.Price,
			Tier:   w.professionSkillTier(s.ID, c.Profession, memo, map[int]bool{}),
			Prereq: w.professionPrerequisiteText(s),
		}
		var rec learnedProfessionSkill
		hasRecord := false
		if r, ok := byID[s.ID]; ok {
			rec = r
			hasRecord = true
			row.Learned = true
			row.Proficiency = r.Proficiency
			row.Level = professionSkillLevel(r.Proficiency)
		} else if reason := w.professionTreeLearnReason(e, s, learned); reason != "" {
			row.Reason = reason
		} else {
			row.CanLearn = true
		}
		row.Desc = w.professionSkillDetail(s, rec, hasRecord)
		skills = append(skills, row)
	}
	sort.Slice(skills, func(i, j int) bool {
		if skills[i].Tier != skills[j].Tier {
			return skills[i].Tier < skills[j].Tier
		}
		return skills[i].ID < skills[j].ID
	})
	out.Skills = skills
	return out
}
