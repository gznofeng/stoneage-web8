package world

import (
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// 冰天雪地（白虎限定）技能罐头：只有白虎系宠物能使用并学会 E冰天雪地(312)，其他宠物拒绝且不消耗。
func TestWhiteTigerCannedSkill(t *testing.T) {
	w, db, g := setup(t)
	def := g.Items[33227]
	if def == nil || def.Name != "冰天雪地（白虎限定）" || def.UseFunc != "ITEM_useSkillCanned" || def.Argument != "312" {
		t.Fatalf("新罐头定义不对：%+v", def)
	}
	if sk := w.cannedSkill(def); sk == nil || sk.ID != 312 || sk.Name != "E冰天雪地" {
		t.Fatalf("冰天雪地 skill 312 解析不对：%+v", sk)
	}
	if gd, ok := mallGoods[33227]; !ok || gd.Coin || gd.Price != 20 {
		t.Fatalf("积分商城条目不对：%+v ok=%v", gd, ok)
	}
	c, cl := petOwner(t, w, db, "tigercan", 80, 100)
	id := int(c.ID)
	frog := givePet(t, w, id, petEnemy(t, g, 1), 5)
	tiger := givePet(t, w, id, petEnemy(t, g, 777), 5)
	slot := bagSlot(w, id, def)
	cl.take()
	w.ItemUse(id, slot, frog+1)
	msgs := cl.take()
	if _, ok := find[*proto.NpcWindow](msgs); ok || !strings.Contains(fmtMsgs(msgs), "只有白虎") {
		t.Fatalf("非白虎应被拒绝且不开窗：%q", fmtMsgs(msgs))
	}
	w.Do(func() {
		if it := w.players[id].inv[slot]; it == nil || it.ID != 33227 {
			t.Error("非白虎拒绝后道具不应消耗")
		}
	})
	cl.take()
	w.ItemUse(id, slot, tiger+1)
	win, ok := find[*proto.NpcWindow](cl.take())
	if !ok || win.Kind != "petskillslot" {
		t.Fatalf("白虎应打开选技能栏窗口：%+v", win)
	}
	w.NpcWindowReply(id, 0, win.Seq, 0, "2")
	if got := fmtMsgs(cl.take()); !strings.Contains(got, "学习E冰天雪地") {
		t.Fatalf("应提示学会 E冰天雪地：%q", got)
	}
	w.Do(func() {
		e := w.players[id]
		if e.pets.Pets[tiger].Skills[2] != 312 || e.inv[slot] != nil {
			t.Errorf("白虎应学会第3栏 312 且罐头消失：%v item=%v", e.pets.Pets[tiger].Skills, e.inv[slot])
		}
		if e.pets.Pets[frog].Skills[2] == 312 {
			t.Error("非白虎不应学会冰天雪地")
		}
	})
}
