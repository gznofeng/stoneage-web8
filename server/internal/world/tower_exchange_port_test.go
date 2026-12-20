package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 从旧服同步回来的兑换 NPC（换礼商 / 兜恺兑换 / 套装兑换）和刷楼 NPC 数据/分发。
func TestTowerExchangePortData(t *testing.T) {
	w, db, g := setup(t)
	for _, id := range []int{32782, 32783, 32784, 33228} {
		if d := g.Items[id]; d == nil || d.UseFunc != "ITEM_useMaxRedSocksNew" {
			t.Fatalf("手环宝箱 %d 缺失或类型不对：%+v", id, d)
		}
	}
	for id := 33000; id <= 33009; id++ {
		if d := g.Items[id]; d == nil || d.UseFunc != "ITEM_useSkillCanned" {
			t.Fatalf("技能罐头 %d 缺失或类型不对：%+v", id, d)
		}
	}
	for id := 33200; id <= 33223; id++ {
		if g.Items[id] == nil {
			t.Fatalf("套装兑换成品 %d 缺失", id)
		}
	}
	for _, r := range towerRewards {
		if g.Items[r.item] == nil {
			t.Fatalf("刷楼奖励 %s（%d）缺失", r.name, r.item)
		}
	}
	for _, r := range upRules {
		if g.Items[r.box] == nil {
			t.Fatalf("换礼商宝箱 %d 缺失", r.box)
		}
	}
	found := map[string]*entity{}
	w.Do(func() {
		for _, e := range w.floors[2000] {
			if e.npc != nil && e.npc.Function != "" {
				found[e.npc.Function] = e
			}
		}
	})
	for fn, pos := range map[string][2]int{"UpgradeMan": {70, 71}, "HelmEx": {61, 69}, "SuitEx": {58, 69}, "TowerEntry": {70, 68}, "PointEx": {61, 67}} {
		n := found[fn]
		if n == nil || n.x != pos[0] || n.y != pos[1] {
			t.Fatalf("渔村 NPC %s 位置不对：%+v want %v", fn, n, pos)
		}
	}
	// 塔层守卫 / 奖励官
	var guards, reward *entity
	w.Do(func() {
		for _, e := range w.floors[40001] {
			if e.npc != nil && e.npc.Function == "NPCEnemy" {
				guards = e
			}
		}
		for _, e := range w.floors[40005] {
			if e.npc != nil && e.npc.Function == "NPCEnemy" {
				if v, _ := data.ArgField(e.npc.Arg, "towerclear"); v == "1" {
					guards = e
				}
			}
			if e.npc != nil && e.npc.Function == "TowerReward" {
				reward = e
			}
		}
	})
	if guards == nil || reward == nil {
		t.Fatalf("刷楼 NPC 缺失：guard=%v reward=%v", guards, reward)
	}
	if v, _ := data.ArgField(guards.npc.Arg, "towerclear"); v != "1" {
		t.Fatalf("最终守卫缺 towerclear: %q", guards.npc.Arg)
	}
	// 所有楼层守卫的 enemyno 都必须在当前战斗数据里找得到（否则 npcEnemyValid 失败，对话没反应）
	w.Do(func() {
		for _, fl := range []int{40001, 40002, 40003, 40004, 40005} {
			foundGuard := false
			for _, e := range w.floors[fl] {
				if e.npc != nil && e.npc.Function == "NPCEnemy" {
					foundGuard = true
					if !w.npcEnemyValid(e) {
						t.Fatalf("楼层 %d 守卫 enemyno 无效：%q", fl, e.npc.Arg)
					}
				}
			}
			if !foundGuard {
				t.Fatalf("楼层 %d 没有守卫 NPC", fl)
			}
		}
	})
	// 1F 守卫对话：站在旁边说话要弹出「要挑战第1层守卫吗？」窗口
	var g1 *entity
	w.Do(func() {
		for _, e := range w.floors[40001] {
			if e.npc != nil && e.npc.Function == "NPCEnemy" {
				g1 = e
			}
		}
	})
	c, cl := besideNPC(t, w, db, "towerga", g1)
	cl.take()
	w.Talk(int(c.ID), g1.id)
	if gwin, ok := find[*proto.NpcWindow](cl.take()); !ok || gwin == nil || !strings.Contains(gwin.Text, "要挑战第1层守卫吗") {
		t.Fatalf("守卫对话没有弹出确认窗：%+v", gwin)
	}
	// 对话窗口入口
	for _, tc := range []struct {
		fn, seq, wantText string
	}{
		{"UpgradeMan", "", "合成手环"},
		{"HelmEx", "", "铜兜"},
		{"SuitEx", "", "兜（最高"},
		{"TowerEntry", "", "要挑战楼层吗"},
	} {
		n := found[tc.fn]
		c, cl := besideNPC(t, w, db, "port"+tc.fn, n)
		id := int(c.ID)
		cl.take()
		w.Talk(id, n.id)
		win, ok := find[*proto.NpcWindow](cl.take())
		if !ok || win == nil || !strings.Contains(win.Text, tc.wantText) {
			t.Fatalf("%s 对话窗口不对：%+v", tc.fn, win)
		}
	}
}