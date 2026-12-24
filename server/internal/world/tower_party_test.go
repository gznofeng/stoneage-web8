package world

import (
	"testing"
)

// 刷楼守卫打赢后，组队应保持一起传到下一层（不再逐人 leaveParty 解散）。
func TestTowerGuardWinKeepsParty(t *testing.T) {
	for _, initiator := range []string{"leader", "member"} {
		t.Run(initiator, func(t *testing.T) {
			w, db, _ := setup(t)
			var guard *entity
			w.Do(func() {
				for _, e := range w.floors[40001] {
					if e.npc != nil && e.npc.Function == "NPCEnemy" {
						guard = e
					}
				}
			})
			if guard == nil {
				t.Fatal("第 1 层没有守卫")
			}
			c1, cl1 := besideNPC(t, w, db, "tower-leader", guard)
			c2, cl2 := besideNPC(t, w, db, "tower-member", guard)
			_ = cl1
			_ = cl2
			id1, id2 := int(c1.ID), int(c2.ID)
			w.Do(func() {
				e1, e2 := w.players[id1], w.players[id2]
				e1.party = &party{}
				e1.party.slots[0], e1.party.slots[1] = e1, e2
				e2.party = e1.party
				e1.floor, e1.fight = guard.floor, nil
				e2.floor, e2.fight = guard.floor, nil
				p := e1
				if initiator == "member" {
					p = e2
				}
				w.warpLegacyWinners(p, guard, []*entity{e1, e2}, 40002, 5, 7)
				if e1.floor != 40002 || e2.floor != 40002 {
					t.Errorf("两人都应传到下一层：leader=%d member=%d", e1.floor, e2.floor)
				}
				if e1.party == nil || e2.party == nil || e1.party != e2.party {
					t.Errorf("打赢刷楼守卫后队伍不应解散：leader.party=%v member.party=%v", e1.party, e2.party)
				}
				if !e1.isLeader() {
					t.Errorf("队长应是 leader：%v", e1.isLeader())
				}
			})
		})
	}
}
