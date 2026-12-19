package world

import (
	"time"

	"sa/server/internal/proto"
)

const stayEncounterInterval = 2500 * time.Millisecond

func (w *World) startStayEncounter(e *entity) {
	if e.stay {
		return
	}
	e.stay = true
	if e.aiActor == nil {
		e.stayAt = w.now().Add(stayEncounterInterval)
		e.client.Send(&proto.StayEncounterState{Active: true})
	}
}

func (w *World) clearStayEncounter(e *entity) {
	wasActive := e.stay
	e.stay = false
	e.stayAt = time.Time{}
	if wasActive && e.aiActor == nil {
		e.client.Send(&proto.StayEncounterState{})
	}
}

// StopStayEncounter cancels future encounters without changing the current battle.
func (w *World) StopStayEncounter(charID int) {
	w.Do(func() {
		if e := w.players[charID]; e != nil {
			w.clearStayEncounter(e)
		}
	})
}

// SetStayEncount 是客户端原地遇敌开关（右下角恶魔宝石 / 战斗设定自动遇敌）：与恶魔宝石道具同一个 stay 标记，
// 站着不动每短间隔按当前格子的遇敌表触发战斗；走一步、换地图由世界层自动 clearStayEncounter。
func (w *World) SetStayEncount(charID int, on bool) {
	w.Do(func() {
		e := w.players[charID]
		if e == nil {
			return
		}
		if on {
			w.startStayEncounter(e)
		} else {
			w.clearStayEncounter(e)
		}
	})
}

func (w *World) tickHumanStayEncounters() {
	now := w.now()
	for _, e := range w.players {
		if e.isLeader() && e.party.delegator != nil {
			w.tickResidentLeader(e, now)
			continue
		}
		if e.aiActor != nil || !e.stay || now.Before(e.stayAt) || w.battleScreenOpen(e) {
			continue
		}
		e.stayAt = now.Add(stayEncounterInterval)
		w.tryHumanStayEncounter(e)
	}
}

// CHAR_BattleStayLoop enters through lssproto_EN_recv. It uses the current
// tile's ordinary encounter table and does not use walking encounter odds.
func (w *World) tryHumanStayEncounter(e *entity) {
	if w.game.Battle == nil || e.fight != nil || e.watch != nil || e.stall != nil || e.isFollower() {
		return
	}
	if area := w.game.Battle.AreaAt(e.floor, e.x, e.y); area != nil {
		w.startWildBattle(e, area, wildEncounterGem)
	}
}
