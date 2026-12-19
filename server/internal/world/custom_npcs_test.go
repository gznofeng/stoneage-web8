package world

import (
	"testing"
	"time"

	"sa/server/internal/proto"
)

// 8.0 服渔村新增的两个 NPC（gamedata/npc/add80/custom.create）：
// 黑暗精灵王在 (70,73)，对话直接开打 120 级敌人 1690；精灵王在 (70,66)，对话走转生窗口。
func TestCustomProfessionVillageNPCs(t *testing.T) {
	w, db, _ := setup(t)
	var dark *entity
	w.Do(func() {
		for _, e := range w.floors[2000] {
			if e.npc != nil && e.npc.Name == "黑暗精灵王" {
				dark = e
			}
		}
	})
	if dark == nil || dark.npc.Function != "NPCEnemy" || dark.x != 70 || dark.y != 73 || dark.sprite != 100444 {
		t.Fatalf("渔村黑暗精灵王不对：%+v", dark)
	}
	c, cl := besideNPC(t, w, db, "抗性 tester", dark)
	id := int(c.ID)
	w.Talk(id, dark.id)
	st, ok := find[*proto.BattleStart](cl.take())
	if !ok {
		t.Fatal("说话应直接开打（没写 askbattlemsg1）")
	}
	found := false
	for _, f := range st.Fighters {
		if f.Slot >= 10 && f.Name == "黑暗精灵王" && f.Level == 120 {
			found = true
		}
	}
	if !found {
		t.Fatalf("战斗里应有 120 级黑暗精灵王：%+v", st.Fighters)
	}
	npcEnemyWin(t, w, id, cl)
	if !dark.hidden() {
		t.Fatal("打赢后黑暗精灵王应暂时消失（dieact:0 默认 time 120 秒）")
	}
	// 到时间后回来，再说话还能再开一场
	start := time.Now()
	w.Do(func() {
		w.now = func() time.Time { return start.Add(121 * time.Second) }
		w.npcEnemyLoop(dark)
	})
	if dark.hidden() {
		t.Fatal("121 秒后应重新出现")
	}
	w.Talk(id, dark.id)
	if _, ok := find[*proto.BattleStart](cl.take()); !ok {
		t.Fatal("回来后再说话应能再开一场")
	}
	w.Do(func() { w.now = time.Now })

	var custom *entity
	w.Do(func() {
		for _, e := range w.floors[2000] {
			if e.npc != nil && e.npc.Name == "精灵王" && e.x == 70 && e.y == 66 {
				custom = e
			}
		}
	})
	if custom == nil {
		t.Fatal("渔村 (70,66) 没有精灵王")
	}
	if custom.npc.Function != "Transmigration" || custom.npc.Sprite != 100444 {
		t.Fatalf("精灵王不对：%+v", custom.npc)
	}
	c2, cl2 := besideNPC(t, w, db, "转生 tester", custom)
	w.Talk(int(c2.ID), custom.id)
	if win, ok := find[*proto.NpcWindow](cl2.take()); !ok || win.Seq != seqTransStart {
		t.Fatalf("1 级人物找精灵王应回转生条件窗口：%+v", win)
	}
}
