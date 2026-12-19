package world

import "fmt"

// professionBattleStat 是单场战斗里一个职业技能的使用次数与实际熟练度增量。
type professionBattleStat struct {
	Uses int
	Gain int
}

// noteProfessionBattleUse 记录本场战斗成功释放了一次职业技能（即使熟练度已满也记）。
func (w *World) noteProfessionBattleUse(e *entity, id int) {
	if e == nil || e.fight == nil {
		return
	}
	if e.professionBattle == nil {
		e.professionBattle = make(map[int]*professionBattleStat)
	}
	st := e.professionBattle[id]
	if st == nil {
		st = &professionBattleStat{}
		e.professionBattle[id] = st
	}
	st.Uses++
}

// noteProfessionBattleGain 记录本场战斗该职业技能实际涨了多少点熟练度。
func (w *World) noteProfessionBattleGain(e *entity, id int) {
	if e == nil || e.fight == nil {
		return
	}
	if e.professionBattle == nil {
		e.professionBattle = make(map[int]*professionBattleStat)
	}
	st := e.professionBattle[id]
	if st == nil {
		st = &professionBattleStat{}
		e.professionBattle[id] = st
	}
	st.Gain++
}

// reportProfessionBattle 在战斗结算后，把本场用过的职业技能熟练度增量与升级差额发给玩家。
// professionSkillLevel 把内部熟练度换成玩家看到的 1～10 级：刚学会 1000 = 1 级，满 10000 = 10 级。
func professionSkillLevel(proficiency int) int {
	if proficiency <= 1000 {
		return 1
	}
	level := (proficiency-1000)/1000 + 1
	if level > 10 {
		return 10
	}
	return level
}

func (w *World) reportProfessionBattle(e *entity) {
	stats := e.professionBattle
	e.professionBattle = nil
	if len(stats) == 0 {
		return
	}
	learned := learnedProfessionSkills(e)
	if len(learned) == 0 {
		return
	}
	total := 0
	for _, s := range learned {
		switch s.ID {
		case 63, 64, 65:
			total += 5000
		default:
			total += s.Proficiency
		}
	}
	rows := 0
	for _, s := range learned {
		st := stats[s.ID]
		if st == nil || st.Uses == 0 {
			continue
		}
		skill, ok := w.game.ProfessionSkills[s.ID]
		if !ok {
			continue
		}
		rows++
		if s.Proficiency >= 10000 {
			w.sysMsg(e, fmt.Sprintf("【职业技能】%s 熟练度 +%d（已满级）", skill.Name, st.Gain), colorYellow)
			continue
		}
		level := professionSkillLevel(s.Proficiency)
		remain := level*1000 + 1000 - s.Proficiency
		w.sysMsg(e, fmt.Sprintf("【职业技能】%s 熟练度 +%d（当前 %d 级，距 %d 级还差 %d 点）", skill.Name, st.Gain, level, level+1, remain), colorYellow)
	}
	if rows == 0 {
		return
	}
	level := e.char.ProfessionLevel
	need := level * 7000
	remain := need - total
	if remain <= 0 {
		w.sysMsg(e, fmt.Sprintf("【职业等级】%d 级（总熟练度 %d，已满足升到 %d 级的条件；下次熟练度升到整百时升级）", level, total, level+1), colorYellow)
	} else {
		w.sysMsg(e, fmt.Sprintf("【职业等级】%d 级（总熟练度 %d，距 %d 级还差 %d 点）", level, total, level+1, remain), colorYellow)
	}
}
