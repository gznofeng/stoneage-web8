package world

import (
	"testing"

	"sa/server/internal/battle"
)

func TestMiningAreaFixedEncounter(t *testing.T) {
	w, _, g := setup(t)
	a := g.Battle.AreaAt(10601, 28, 49)
	if a == nil {
		t.Fatal("矿区 (10601,28,49) 应在遇敌区域 1300 内")
	}
	specs := battle.PickEnemies(g.Battle, a, w.rnd, battle.EncounterCharacter{})
	if len(specs) != 5 {
		t.Fatalf("矿区固定队伍应出 5 只，实际 %d: %+v", len(specs), specs)
	}
	counts := map[int]int{}
	for _, s := range specs {
		counts[s.Enemy.ID]++
		wantLevel := 130
		if s.Enemy.ID == 2758 {
			wantLevel = 120
		}
		if s.Level != wantLevel {
			t.Errorf("矿区怪等级 %s 应 %d，实际 %d", s.Enemy.Name, wantLevel, s.Level)
		}
		if s.FixDropItem != 20235 || s.FixDropProb != 400 || s.StatScale != 0.6 {
			t.Errorf("矿区固定掉落/缩放不对：%+v", s)
		}
		f := battle.NewEnemy(s, battle.EnemySlot(0), g.Battle.Skills, w.rnd)
		for _, id := range f.Drops {
			if id != 20235 {
				t.Errorf("矿区怪不应掉铜矿以外的道具：%d", id)
			}
		}
	}
	if counts[1933] != 3 || counts[2758] != 2 {
		t.Errorf("矿区固定队伍应为 3 只 140骷髅龙(1933)+2 只狂怒的海盗(2758)，实际 %v", counts)
	}
}
