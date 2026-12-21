package world

import (
	"testing"

	"sa/server/internal/battle"
)

// 五十年前的波拉岛：不用涛之圣石也能遇敌；140 水雷龙（布林帖斯 1512）的队伍权重要和旧私服一样（90）。
func TestPolaThunderDragonFreeAndRate(t *testing.T) {
	w, _, g := setup(t)
	grp := g.Battle.Groups[780]
	if grp == nil {
		t.Fatal("缺少波拉岛雷龙队伍 780")
	}
	if grp.AppearItem != -1 {
		t.Fatalf("队伍 780 不应要求道具（免石头），AppearItem=%d", grp.AppearItem)
	}
	a := g.Battle.AreaAt(500, 213, 333)
	if a == nil || a.Index != 659 {
		t.Fatalf("波拉岛落点应在区域 659：%+v", a)
	}
	probs := map[int]int{}
	for i, gid := range a.Groups {
		probs[gid] = a.GroupProbs[i]
	}
	if probs[779] != 5 || probs[780] != 90 || probs[781] != 5 {
		t.Fatalf("区域 659 队伍权重应为 5/90/5，实际 %v", probs)
	}
	// 一点道具都不带（HasItem 恒 false）也抽得到固定 5 只 140 雷龙
	none := battle.EncounterCharacter{HasItem: func(int) bool { return false }}
	saw := false
	for i := 0; i < 40 && !saw; i++ {
		specs := battle.PickEnemies(g.Battle, a, w.rnd, none)
		if len(specs) != 5 {
			continue
		}
		ok := true
		for _, s := range specs {
			if s.Enemy.ID != 1512 || s.Level != 140 || s.AtkScale != 0.5 {
				ok = false
				break
			}
		}
		if ok {
			saw = true
		}
	}
	if !saw {
		t.Fatal("不带石头时 40 次抽样都没有抽到固定 5 只 140 水雷龙")
	}
}