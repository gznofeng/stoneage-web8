package world

import "fmt"

// 5 转 140 后，AI 玩家进入固定终局：
//
//	单数位（1-based，resident.index%2 == 0）→ 北吉鲁矿区挂铜（区域239）
//	双数位（1-based，resident.index%2 == 1）→ 五十年前波拉岛 140 水雷龙点
//
// 传送后用同一个 scatter 目标避开同格，并保留原有的避 warp 行走路径；
// 到达目标遇敌区后每 tick 自动开战，不再被其他居民脚本/任务带走。
func (w *World) residentEndgameTarget(e *entity) (floor, x, y int, ok bool) {
	if e == nil || e.aiActor == nil || e.aiActor.resident == nil {
		return 0, 0, 0, false
	}
	if e.aiActor.resident.index%2 == 0 {
		return mineSite.Floor, mineSite.At[0], mineSite.At[1], true
	}
	spot, found := warpSpots["lv.bola"]
	if !found {
		return 0, 0, 0, false
	}
	return spot.floor, spot.x, spot.y, true
}

func (w *World) residentEndgameRestore(e *entity) {
	maxHP, maxMP := w.maxHPMP(e)
	if e.char.HP < maxHP {
		e.char.HP = maxHP
	}
	if e.char.MP < maxMP {
		e.char.MP = maxMP
	}
	for _, pet := range e.pets.Pets {
		if pet == nil || pet.Egg != nil {
			continue
		}
		if mh := w.petMaxHP(pet); pet.HP < mh {
			pet.HP = mh
		}
	}
}

func (w *World) stepResidentEndgame(e *entity) bool {
	if e == nil || e.aiActor == nil || e.aiActor.resident == nil || e.char.Trans < transMax || e.char.Level < MaxLevel {
		return false
	}
	if e.aiActor.owner != nil || e.isFollower() || e.fight != nil || e.busy() {
		return false
	}
	if e.party != nil {
		for _, m := range e.party.slots[1:] {
			if m != nil && m.fight != nil {
				return false // 队友还在战斗时不要带队长传送散开，避免拆散队伍
			}
		}
	}
	if e.aiActor.addai != nil {
		e.aiActor.addai.finished = true
	}
	floor, x, y, ok := w.residentEndgameTarget(e)
	if !ok || w.game.Battle == nil {
		return false
	}
	area := w.game.Battle.AreaAt(floor, x, y)
	if area == nil || area.ProbMax <= 0 {
		return false
	}
	here := w.game.Battle.AreaAt(e.floor, e.x, e.y)
	if e.floor != floor || here == nil || here.Index != area.Index {
		w.placeOnFloor(e, floor, x, y, 0)
		w.startResidentTrainingScatter(e, trainingTransportStop{floor: floor, x: x, y: y, encounter: area.Index})
		w.recordAIProfile(e.aiActor, "终局", fmt.Sprintf("Lv.%d 前往%s挂机", e.char.Level, w.residentEndgameName(e)))
		return true
	}
	w.residentEndgameRestore(e)
	w.startWildBattle(e, area, wildEncounterGem)
	if e.fight == nil {
		w.startBattle(e, area)
	}
	return true
}

func (w *World) residentEndgameName(e *entity) string {
	if e != nil && e.aiActor != nil && e.aiActor.resident != nil && e.aiActor.resident.index%2 == 0 {
		return "矿区挂铜"
	}
	return "五十年前波拉岛挂水雷龙"
}
