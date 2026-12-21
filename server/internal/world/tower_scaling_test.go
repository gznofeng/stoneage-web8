package world

import (
	"testing"

	"sa/server/internal/battle"
)

// 刷楼守卫脚本里的 enemylev / statrate 要生效：每层强制等级、属性按 38% 缩放；普通 NPC 不受影响。
func TestTowerGuardEnemyScaling(t *testing.T) {
	w, _, _ := setup(t)
	for fl, wantLevel := range map[int]int{40001: 120, 40002: 128, 40003: 135, 40004: 140, 40005: 145} {
		var guard *entity
		w.Do(func() {
			for _, e := range w.floors[fl] {
				if e.npc != nil && e.npc.Function == "NPCEnemy" {
					guard = e
				}
			}
		})
		if guard == nil {
			t.Fatalf("第 %d 层没有守卫 NPC", fl)
		}
		var fs []*battle.Fighter
		w.Do(func() { fs = w.npcEnemies(guard.npc.Arg) })
		if len(fs) != 8 {
			t.Fatalf("第 %d 层应出 8 只敌人：%d", fl, len(fs))
		}
		for _, f := range fs {
			if f.Level != wantLevel {
				t.Errorf("第 %d 层 %s 等级 %d，预期 %d", fl, f.Name, f.Level, wantLevel)
			}
		}
	}
	// 5485 邪兽朱雀：120 级 + 38% 缩放，防备 511..580、敏 133..199（成长档随机区间）
	var scaled *battle.Fighter
	w.Do(func() {
		if fs := w.npcEnemies("enemylev:120|statrate:38|enemyno:5485"); len(fs) == 1 {
			scaled = fs[0]
		}
	})
	if scaled == nil || scaled.Level != 120 || scaled.Def < 511 || scaled.Def > 580 || scaled.Quick < 133 || scaled.Quick > 199 {
		t.Errorf("邪兽朱雀 120 级 38%% 缩放异常：%+v", scaled)
	}
	var full *battle.Fighter
	w.Do(func() {
		if fs := w.npcEnemies("enemylev:120|enemyno:5485"); len(fs) == 1 {
			full = fs[0]
		}
	})
	if full == nil || full.Level != 120 || full.Def < 1300 || full.Def > 1600 || full.Quick < 340 || full.Quick > 540 {
		t.Errorf("邪兽朱雀 120 级不缩放异常：%+v", full)
	}
	var plain *battle.Fighter
	w.Do(func() {
		if fs := w.npcEnemies("enemyno:2962"); len(fs) == 1 {
			plain = fs[0]
		}
	})
	if plain == nil || plain.Level != 140 || plain.Def < 450 || plain.Quick < 400 {
		t.Errorf("普通 NPC 敌人不应受 enemylev/statrate 影响：%+v", plain)
	}
}
