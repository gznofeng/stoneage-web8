package world

import (
	"testing"
	"time"
)

// 试验脚本全程：黑蛙骑套/骑黑蛙/另一只黑蛙出战/新手豆 → 1级练到120级 → 精灵王转生。
func TestAddAITrialLevelsTo120AndRebirths(t *testing.T) {
	w, _, _ := setup(t)
	w.Do(func() {
		w.addAITrialPlayers(nil, 1)
		w.Rules.ExpRate = 10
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
	for i := 0; i < 20000 && e.char.Trans == 0; i++ {
		now = now.Add(2 * time.Second)
		e.stepTokens = StepBurst
		w.Do(func() {
			w.stepAIActors(now, true, true, false)
			w.tickConfiguredFieldRecovery()
			w.tickPlayerAssistTasks()
		})
	}
	if e.char.Trans != 1 {
		t.Fatalf("20000 tick 内未完成 120 级转生：trans=%d level=%d floor=%d fight=%v", e.char.Trans, e.char.Level, e.floor, e.fight != nil)
	}
	if !p.addai.transDone {
		t.Error("脚本未记录转生完成")
	}
}
