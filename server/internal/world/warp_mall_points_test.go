package world

import (
	"context"
	"testing"

	"sa/server/internal/proto"
)

// 商城购买福利lv5弓（24151，10 积分）：扣账号积分、发到道具栏、到期时间按 30 天算，并推送最新积分（PointInfo）。
func TestMallBuyWelfareBow(t *testing.T) {
	w, db, _ := setup(t)
	c, cl := petOwner(t, w, db, "bowbuy", 30, 60)
	id := int(c.ID)
	ctx := context.Background()
	if _, err := db.AddPoints(ctx, c.AccountID, 100); err != nil {
		t.Fatal(err)
	}
	cl.take()
	w.MallBuy(id, 24151, 1)
	got := 0
	w.Do(func() {
		e := w.players[id]
		found := false
		for _, it := range e.inv {
			if it != nil && it.ID == 24151 {
				found = true
				if it.Due <= 0 {
					t.Error("福利lv5弓应有到期时间（30 天）")
				}
			}
		}
		if !found {
			t.Error("道具栏里应有福利lv5弓")
		}
		n, err := db.GetPoints(ctx, c.AccountID)
		if err != nil {
			t.Error(err)
		}
		got = n
	})
	if got != 90 {
		t.Errorf("积分应剩 90：%d", got)
	}
	if v, ok := find[*proto.PointInfo](cl.take()); !ok || v.Points != 90 {
		t.Errorf("应收到 PointInfo 90：%+v", v)
	}
}

// 积分商城不存在白金格萨贝鲁（新服没有这只宠物）：33225 不应在商城白名单里。
func TestMallExcludesUnknownPet(t *testing.T) {
	if _, ok := mallGoods[33225]; ok {
		t.Error("白金格萨贝鲁骑乘证明 33225 不应在商城出售")
	}
	if _, ok := mallGoods[24151]; !ok {
		t.Error("福利lv5弓 24151 应在积分商城")
	}
	if _, ok := mallGoods[33226]; !ok {
		t.Error("福利lv5枪 33226 应在积分商城")
	}
}

// 积分不够时拒绝购买，不发货也不扣成负数。
func TestMallBuyInsufficientPoints(t *testing.T) {
	w, db, _ := setup(t)
	c, _ := petOwner(t, w, db, "poorbuy", 30, 60)
	id := int(c.ID)
	w.MallBuy(id, 24151, 1)
	w.Do(func() {
		if n, err := db.GetPoints(context.Background(), c.AccountID); err != nil || n != 0 {
			t.Errorf("积分应保持 0：%d %v", n, err)
		}
		for _, it := range w.players[id].inv {
			if it != nil && it.ID == 24151 {
				t.Error("没扣到积分不应发货")
			}
		}
	})
}

// 羽毛传送：白名单里的目的地正常传送；不在白名单里的 key 不传送。
func TestWarpPanelWhitelist(t *testing.T) {
	w, db, _ := setup(t)
	c, cl := petOwner(t, w, db, "warpman", 30, 60)
	id := int(c.ID)
	cl.take()
	w.WarpPanel(id, "town.yu")
	w.Do(func() {
		e := w.players[id]
		if e.floor == 1000 && e.x == 47 && e.y == 82 {
			t.Error("town.yu 应传送离开原地")
		}
	})
	before := [3]int{}
	w.Do(func() { e := w.players[id]; before = [3]int{e.floor, e.x, e.y} })
	w.WarpPanel(id, "no.such.place")
	w.Do(func() {
		e := w.players[id]
		if e.floor != before[0] || e.x != before[1] || e.y != before[2] {
			t.Error("不在白名单的 key 不该传送")
		}
	})
}

// 积分兑换 NPC：PointEx 的对话窗口（渔村 61,67 用的窗口编号 421..424）能正常打开。
func TestPointExTalkWindow(t *testing.T) {
	w, db, _ := setup(t)
	c, cl := petOwner(t, w, db, "pointex", 30, 60)
	id := int(c.ID)
	var npc *entity
	w.Do(func() {
		for _, es := range w.floors {
			for _, e := range es {
				if e.npc != nil && e.npc.Function == "PointEx" && e.floor == 2000 && e.name == "积分兑换" {
					npc = e
					return
				}
			}
		}
	})
	if npc == nil {
		t.Skip("没有渔村积分兑换 NPC")
	}
	cl.take()
	w.Do(func() {
		e := w.players[id]
		w.placeOnFloor(e, 2000, npc.x, npc.y+1, 0)
		w.pointExTalk(e, npc)
	})
	if _, ok := find[*proto.NpcWindow](cl.take()); !ok {
		t.Fatal("积分兑换应弹对话窗口")
	}
}
