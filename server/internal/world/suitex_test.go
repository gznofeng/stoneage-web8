package world

import (
	"encoding/json"
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

func findSuitEx(t *testing.T, w *World) *entity {
	t.Helper()
	var found *entity
	w.Do(func() {
		for _, es := range w.floors {
			for _, e := range es {
				if e.npc != nil && e.npc.Function == "SuitEx" {
					found = e
					return
				}
			}
		}
	})
	if found == nil {
		t.Skip("数据里没有 SuitEx NPC")
	}
	return found
}

func suitPanel(t *testing.T, w *World, cl *fakeClient, id int, n *entity) (*proto.NpcWindow, sxPanelData) {
	t.Helper()
	w.Talk(id, n.id)
	win, _ := find[*proto.NpcWindow](cl.take())
	if win == nil || win.Kind != "suitex" || win.Seq != sxMain {
		t.Fatalf("应发多TAB面板：%+v", win)
	}
	var panel sxPanelData
	if err := json.Unmarshal([]byte(win.Text), &panel); err != nil {
		t.Fatalf("面板 JSON 解析失败：%v %q", err, win.Text)
	}
	return win, panel
}

func suitTabItems(panel sxPanelData, tab string) []sxPanelItem {
	for _, t := range panel.Tabs {
		if t.Name == tab {
			return t.Items
		}
	}
	return nil
}

func TestSuitExEntryGlove1(t *testing.T) {
	w, db, g := setup(t)
	n := findSuitEx(t, w)
	for _, i := range []int{1944, 1945, 1949, 1950} {
		if g.Items[i] == nil {
			t.Skipf("缺道具 %d", i)
		}
	}
	c, cl := besideNPC(t, w, db, "suitester", n)
	id := int(c.ID)
	giveItem(w, id, 1944)
	giveItem(w, id, 1945)
	giveItem(w, id, 1949)

	_, panel := suitPanel(t, w, cl, id, n)
	if len(panel.Tabs) != 5 {
		t.Fatalf("应有5个部位TAB：%+v", panel.Tabs)
	}
	names := []string{"兜", "铠", "腰带", "靴", "手套"}
	for i, tl := range panel.Tabs {
		want := 20
		if i < 2 {
			want = 24 // 兜/铠 的 1 级有两组重复数据（20880 组 + 20901 组）
		}
		if tl.Name != names[i] || len(tl.Items) != want {
			t.Errorf("TAB %d = %s items=%d want=%d", i, tl.Name, len(tl.Items), want)
		}
	}
	items := suitTabItems(panel, "手套")
	if len(items) != 20 || items[0].ID != 26257 || items[0].Name != "褐那手套LV1" {
		t.Fatalf("手套 TAB 顺序不对：%+v", items[:1])
	}
	for i := 0; i < 4; i++ {
		if !strings.Contains(items[i].Need, "苍绿") || !strings.Contains(items[i].Need, "湛蓝") ||
			!strings.Contains(items[i].Need, "焰红") || !strings.Contains(items[i].Need, "岚黄") || !strings.Contains(items[i].Need, "3级") {
			t.Errorf("手套LV1材料说明应列出四色3级装备：%+v", items[i])
		}
		if items[i].Have != 3 {
			t.Errorf("材料计数应=3：%+v", items[i])
		}
	}
	win, _ := suitPanel(t, w, cl, id, n)
	w.NpcWindowReply(id, n.id, win.Seq, 0, "pick:26257")
	verify, _ := find[*proto.NpcWindow](cl.take())
	if verify == nil || verify.Seq != sxVerify {
		t.Fatalf("应发确认窗：%+v", verify)
	}
	if !strings.Contains(verify.Text, "苍绿/湛蓝/焰红/岚黄 3级兜/铠×3") {
		t.Errorf("确认窗材料应是四色3级兜/铠×3：%s", verify.Text)
	}
	w.NpcWindowReply(id, n.id, verify.Seq, BtnOK, "")
	cl.take()
	if exCount(w, id, 1944) != 0 || exCount(w, id, 1945) != 0 || exCount(w, id, 1949) != 0 {
		t.Errorf("应收走3件3级材料")
	}
	if exCount(w, id, 26257) != 1 {
		t.Errorf("应获得褐那手套LV1")
	}
}

func TestSuitExWornNotMaterial(t *testing.T) {
	w, db, g := setup(t)
	n := findSuitEx(t, w)
	for _, i := range []int{1944, 1945} {
		if g.Items[i] == nil {
			t.Skipf("缺道具 %d", i)
		}
	}
	c, cl := besideNPC(t, w, db, "suitwearer", n)
	id := int(c.ID)
	w.Do(func() {
		e := w.players[id]
		e.inv[0] = w.newItem(w.game.Items[1944])
		e.inv[1] = w.newItem(w.game.Items[1945])
	})
	giveItem(w, id, 1950)
	_, panel := suitPanel(t, w, cl, id, n)
	items := suitTabItems(panel, "手套")
	if items[0].Have != 1 {
		t.Errorf("穿着的不算，面板应显示有1件：%+v", items[0])
	}
	win, _ := suitPanel(t, w, cl, id, n)
	w.NpcWindowReply(id, n.id, win.Seq, 0, "pick:26257")
	verify, _ := find[*proto.NpcWindow](cl.take())
	if verify == nil || verify.Seq != sxVerify {
		t.Fatalf("应发确认窗：%+v", verify)
	}
	w.NpcWindowReply(id, n.id, verify.Seq, BtnOK, "")
	cl.take()
	if exCount(w, id, 26257) != 0 {
		t.Errorf("背包材料不够（穿着的不算）不应换到手套1")
	}
	w.Do(func() {
		e := w.players[id]
		if e.inv[0] == nil || e.inv[0].ID != 1944 || e.inv[1] == nil || e.inv[1].ID != 1945 {
			t.Errorf("穿着的材料不应被卸下或收走")
		}
		if exCountIn(w, e, 1950) != 1 {
			t.Errorf("背包里唯一的材料件不应被收走")
		}
	})
}

func exCountIn(w *World, e *entity, id int) (n int) {
	for i := 0; i < data.ItemSlots; i++ {
		if it := e.inv[i]; it != nil && it.ID == id {
			n += it.count()
		}
	}
	return
}
