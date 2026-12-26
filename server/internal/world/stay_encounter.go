package world

import (
	"context"
	"fmt"
	"time"

	"sa/server/internal/proto"
)

const (
	stayEncounterInterval = 2500 * time.Millisecond
	// 每个真实在线玩家的“原地遇敌”开关状态每 5 分钟落一次库；开关变化和下线时也会立即落库。
	stayPersistInterval = 5 * time.Minute
)

func stayEncounterKey(charID int) string {
	return fmt.Sprintf("player-stay-encounter:%d", charID)
}

func isRealPlayer(e *entity) bool {
	return e != nil && e.kind == "player" && e.aiActor == nil
}

// saveStayEncounterState 立即把真实玩家的原地遇敌状态写入 kv（AI 玩家不写）。
func (w *World) saveStayEncounterState(e *entity) {
	if !isRealPlayer(e) {
		return
	}
	value := "0"
	if e.stay {
		value = "1"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := w.db.PutKV(ctx, stayEncounterKey(e.id), value); err != nil {
		w.log.Warn("保存原地遇敌状态失败", "char", e.name, "err", err)
	}
}

// restoreStayEncounter 在角色上线时恢复重启前的原地遇敌开关。
func (w *World) restoreStayEncounter(e *entity) {
	if !isRealPlayer(e) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	value, err := w.db.GetKV(ctx, stayEncounterKey(e.id))
	if err != nil || value != "1" {
		return
	}
	w.startStayEncounter(e)
}

// persistStayEncounters 每 5 分钟记录一次所有真实在线玩家的原地遇敌状态。
func (w *World) persistStayEncounters() {
	for _, e := range w.players {
		if isRealPlayer(e) {
			w.saveStayEncounterState(e)
		}
	}
}

func (w *World) startStayEncounter(e *entity) {
	if e.stay {
		return
	}
	e.stay = true
	if e.aiActor == nil {
		e.stayAt = w.now().Add(stayEncounterInterval)
		e.client.Send(&proto.StayEncounterState{Active: true})
		w.saveStayEncounterState(e)
	}
}

func (w *World) clearStayEncounter(e *entity) {
	wasActive := e.stay
	e.stay = false
	e.stayAt = time.Time{}
	if wasActive && e.aiActor == nil {
		e.client.Send(&proto.StayEncounterState{})
	}
	if wasActive {
		w.saveStayEncounterState(e)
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
