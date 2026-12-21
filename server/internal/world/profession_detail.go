package world

import (
	"fmt"
	"strings"

	"sa/server/internal/battle"
	"sa/server/internal/data"
)

// professionSkillDetail 为职业技能树生成分类说明：原文 + 类型/消耗/目标/成长 + 当前等级效果。
func (w *World) professionSkillDetail(skill data.ProfessionSkill, record learnedProfessionSkill, learned bool) string {
	lines := make([]string, 0, 6)
	if d := strings.TrimSpace(skill.Description); d != "" {
		lines = append(lines, d)
	}
	proficiency := 1000
	if learned {
		proficiency = record.Proficiency
	}
	use, active := battle.ProfessionUse(skill, proficiency)
	kind := "被动/辅助技能"
	if skill.Use == 0 {
		kind = "地图技能"
	} else if active {
		kind = "主动技能"
	}
	if active {
		lines = append(lines, fmt.Sprintf("类型：%s　MP消耗：%d　目标：%s", kind, use.MP, professionTargetText(skill, use)))
	} else if skill.Use == 0 {
		lines = append(lines, fmt.Sprintf("类型：%s　MP消耗：%d　使用：野外地图", kind, skill.MP))
	} else {
		lines = append(lines, fmt.Sprintf("类型：%s　MP消耗：无", kind))
	}
	if skill.Growth >= 0 {
		note := ""
		if skill.Growth > 0 {
			note = "（数值越高越容易提升）"
		}
		lines = append(lines, fmt.Sprintf("熟练度成长：Growth %d%s", skill.Growth, note))
	} else {
		lines = append(lines, "熟练度：固定 5000（不可提升）")
	}
	if !learned {
		lines = append(lines, "学习后从 Lv.1（熟练度 1000）开始，最高 Lv.10（熟练度 10000）。")
		return strings.Join(lines, "\n")
	}
	level := record.Proficiency / 1000
	switch skill.ID {
	case 18, 19, 20:
		rank := battle.ProfessionMagicRank(record.Proficiency)
		power := rank * 2
		if rank > 5 {
			power = 10 + (rank-5)*3
		}
		lines = append(lines, fmt.Sprintf("当前效果：Lv.%d/10，属性魔法熟练度加成 %d", level, power))
	case 25:
		rank := battle.ProfessionAttackRank(record.Proficiency)
		dodge := rank * 2
		if rank > 5 {
			dodge = (rank - 5) * 3
		}
		lines = append(lines, fmt.Sprintf("当前效果：Lv.%d/10，物理回避修正 +%d%%", level, dodge))
	case 26, 27, 28, 29, 30, 31, 32:
		rank := battle.ProfessionAttackRank(record.Proficiency)
		bonus := rank * 2
		if rank > 5 {
			bonus = 10 + (rank-5)*3
		}
		lines = append(lines, fmt.Sprintf("当前效果：Lv.%d/10，对应武器伤害 +%d%%（当前武器：%s）", level, bonus, skill.Options))
	case 33:
		rank := battle.ProfessionMagicRank(record.Proficiency)
		lines = append(lines, fmt.Sprintf("当前效果：Lv.%d/10，异常状态时每回合回复 %d%% 最大 HP", level, min(10, rank)*2))
	case 44, 45:
		lines = append(lines, fmt.Sprintf("当前效果：Lv.%d/10，遇敌率修正 ±%d%%", level, level*5))
	case 43:
		lines = append(lines, fmt.Sprintf("当前效果：Lv.%d/10，可双手装备武器（左手武器精灵失效）", level))
	case 63, 64, 65:
		lines = append(lines, "当前效果：固定 5000 熟练度，不随战斗成长。")
	default:
		if active {
			lines = append(lines, fmt.Sprintf("当前效果：Lv.%d/10（熟练度 %d/10000），伤害与成功率随熟练度提升。", level, record.Proficiency))
		} else {
			lines = append(lines, fmt.Sprintf("当前效果：Lv.%d/10（熟练度 %d/10000），效果随熟练度提升。", level, record.Proficiency))
		}
	}
	return strings.Join(lines, "\n")
}

func professionTargetText(skill data.ProfessionSkill, use battle.ProfessionSkillUse) string {
	if use.Self {
		return "自身"
	}
	switch use.TargetMode {
	case data.MagicTargetAllMySide:
		return "我方全体"
	case data.MagicTargetAllOtherSide:
		return "敌方全体"
	case data.MagicTargetOther:
		return "单体目标"
	case data.MagicTargetOneRow:
		return "敌方一排"
	case battle.ProfessionTargetBattlePet:
		return "对方宠物"
	default:
		if skill.ID == 49 {
			return "敌方尸体"
		}
		return "敌方单体"
	}
}
