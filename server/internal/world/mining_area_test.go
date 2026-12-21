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


// 矿区每只怪固定掉落池只有铜矿（20235），单只 40%；5 只一场理论约 92.2%，确认确实会掉。
func TestMiningAreaDropsCopperOre(t *testing.T) {
	w, _, g := setup(t)
	a := g.Battle.AreaAt(10601, 28, 49)
	if a == nil {
		t.Fatal("矿区 (10601,28,49) 不在遇敌区域")
	}
	const runs = 5000
	drops := 0
	for i := 0; i < runs; i++ {
		specs := battle.PickEnemies(g.Battle, a, w.rnd, battle.EncounterCharacter{})
		for _, s := range specs {
			f := battle.NewEnemy(s, battle.EnemySlot(0), g.Battle.Skills, w.rnd)
			for _, id := range f.Drops {
				if id != 20235 {
					t.Fatalf("矿区怪掉了铜矿以外的道具：%d", id)
				}
				drops++
			}
		}
	}
	if drops == 0 {
		t.Fatal("矿区 5000 场模拟一次铜矿都没掉")
	}
	// 期望 5000 场 × 5 只 × 40% = 10000 个铜矿，放宽到 9500~10500 防随机波动
	if drops < 9500 || drops > 10500 {
		t.Errorf("矿区铜矿掉落量异常：%d（期望约 10000 / 5000 场）", drops)
	}
	t.Logf("矿区 %d 场模拟掉落铜矿 %d 个（单场约 %.2f%%）", runs, drops, float64(drops)/runs*100)
}
