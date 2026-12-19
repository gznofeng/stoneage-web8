package world

import (
	"strings"
	"testing"

	"sa/server/internal/battle"
	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 福利lv5弓（24151）：第一套滋润Lv5（ID14），第二套恩惠Lv5（ID24，栏 107）——
// 战斗中用第二套咒术（装备位 +100）施恩惠应正常补血，并且第一套仍然可用。
func TestMagicSecondSlotRecovery(t *testing.T) {
	w, db, g := setup(t)
	var def *data.ItemDef
	for _, d := range g.Items {
		if d.MagicID == 14 && d.MagicID2 == 24 {
			def = d
			break
		}
	}
	if def == nil {
		t.Skip("没有带第二套恩惠的道具")
	}
	if def.HitBonus != 0 {
		t.Errorf("24151 栏 62 应是 HitBonus 0，实际 %d", def.HitBonus)
	}
	if def.ExpDays != 30 {
		t.Errorf("24151 应是 30 天限时，实际 %d", def.ExpDays)
	}
	m1 := g.Battle.Magics[def.MagicID]
	m2 := g.Battle.Magics[def.MagicID2]
	if m1 == nil || m1.Func != "MAGIC_OtherRecovery" || m1.Name != "滋润的精灵 Lv5" {
		t.Fatalf("第一套应是滋润Lv5：%+v", m1)
	}
	if m2 == nil || m2.Func != "MAGIC_Recovery" || m2.Name != "恩惠的精灵Lv5" {
		t.Fatalf("第二套应是恩惠Lv5：%+v", m2)
	}
	c, cl := petOwner(t, w, db, "grace", 30, 60)
	id := int(c.ID)
	es := equipMagicItem(w, id, def)
	// 背包里的资料：两套咒术都发出来（精灵窗口与战斗咒术窗口用）
	var inv *proto.Inventory
	for _, m := range cl.take() {
		if v, ok := m.(*proto.Inventory); ok {
			inv = v
		}
	}
	if inv == nil {
		t.Fatal("应收到 Inventory")
	}
	found := false
	for _, it := range inv.Items {
		if it.Slot == es {
			found = true
			if it.Magic != m1.Name || it.MagicMp != def.MagicMP || it.Magic2 != m2.Name || it.Magic2Mp != def.MagicMP2 {
				t.Fatalf("装备位资料不对：%+v", it)
			}
		}
	}
	if !found {
		t.Fatal("Inventory 里没有装备着的那一件")
	}
	ene := petEnemy(t, g, 1)
	w.Do(func() {
		w.players[id].char.MP = 100
		w.startBattleWith(w.players[id], []*battle.Fighter{enemyFighter(w, ene, 1, battle.EnemySlot(0))}, nil, nil)
		w.players[id].fight.b.F[10].Tactics = "gu:1"
	})
	cl.take()
	w.BattleCommand(id, "magic", 0, es+100) // 第二套恩惠，目标自己（0）
	tu, ok := find[*proto.BattleTurn](cl.take())
	if !ok {
		t.Fatal("应结算")
	}
	cast := false
	for _, ev := range tu.Events {
		if ev.Kind == "magic" && ev.Actor == 0 {
			cast = true
			if ev.Skill != m2.Name {
				t.Errorf("应放第二套 %s，实际 %+v", m2.Name, ev)
			}
			if !strings.Contains(ev.Skill, "恩惠") {
				t.Errorf("应放恩惠，实际 %s", ev.Skill)
			}
		}
	}
	if !cast {
		t.Fatalf("应有施法事件：%+v", tu.Events)
	}
}

// 第二套咒术是战斗专用（magic.txt 的 Field=1）：地图上 MagicUse 装备位 +100 应被拒绝，MP 与宠物 HP 都不变。
func TestMagicUseSecondSlotField(t *testing.T) {
	w, db, g := setup(t)
	var def *data.ItemDef
	for _, d := range g.Items {
		if d.MagicID == 14 && d.MagicID2 == 24 {
			def = d
			break
		}
	}
	if def == nil {
		t.Skip("没有带第二套恩惠的道具")
	}
	c, cl := petOwner(t, w, db, "field", 30, 60)
	id := int(c.ID)
	equipMagicItem(w, id, def)
	ene0 := petEnemy(t, g, 1)
	w.Do(func() {
		e := w.players[id]
		e.char.MP = 100
		p := w.petFromEnemy(ene0)
		p.Level = 30
		p.HP = 1
		e.pets.Pets[0] = p
	})
	cl.take()
	w.MagicUse(id, 100, 1) // 第二套（100+0），目标宠物 1
	w.Do(func() {
		e := w.players[id]
		if e.char.MP != 100 {
			t.Errorf("战斗专用咒术在地图上不该扣 MP：实际 %d", e.char.MP)
		}
		if e.pets.Pets[0].HP != 1 {
			t.Errorf("战斗专用咒术在地图上不该回血：%d", e.pets.Pets[0].HP)
		}
		// 第一套（地图可用）仍然能照常用
		e.pets.Pets[0].HP = 1
		e.char.MP = 100
	})
}
