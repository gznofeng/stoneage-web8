package world

import (
	"testing"
	"time"
)

// 试验脚本全程：黑蛙骑套/骑黑蛙/另一只黑蛙出战/新手豆 → 反复 1级练到120级 → 渔村精灵王转生，
// 5 转 120 级不结束，继续练到 140 级再进入单数挂铜/双数水雷龙终局。
func TestAddAITrialLevelsTo120AndRebirths(t *testing.T) {
	w, _, _ := setup(t)
	w.Do(func() {
		w.addAITrialPlayers(nil, 1)
		w.Rules.ExpRate = 10
		w.Rules.BowDuckBonus = 0 // 线上 rules.bowDuckBonus=0；默认测试规则是原版 20
	})
	var p *aiActorProfile
	w.Do(func() {
		for _, x := range w.aiActors.profiles {
			if x.addai != nil {
				p = x
			}
		}
	})
	if p == nil || p.entity == nil {
		t.Fatal("没有在线模拟玩家")
	}
	e := p.entity
	w.Do(func() {
		for i := 0; i < 4; i++ {
			w.stepAIResident(e)
		}
	})
	now := time.Unix(saEra+10000, 0)
	clock := w.now
	w.now = func() time.Time { return now }
	defer func() { w.now = clock }()
	for i := 0; i < 100000 && (e.char.Trans < transMax || e.char.Level < transMinLevel); i++ {
		now = now.Add(2 * time.Second)
		e.stepTokens = StepBurst
		w.Do(func() {
			w.stepAIActors(now, true, true, false)
			w.tickConfiguredFieldRecovery()
			w.tickPlayerAssistTasks()
		})
	}
	if e.char.Trans != transMax || e.char.Level < transMinLevel {
		t.Fatalf("100000 tick 内未完成 5 转 120 级：finished=%v trans=%d level=%d floor=%d fight=%v", p.addai.finished, e.char.Trans, e.char.Level, e.floor, e.fight != nil)
	}
	if p.addai.finished {
		t.Fatalf("5 转 120 级不应结束试验：还要继续到 140 级")
	}
}
