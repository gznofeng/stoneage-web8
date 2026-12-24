package world

import (
	"fmt"
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 兜/铠的 2~4 阶每套是连续的 6 个道具（兜2/3/4、铠2/3/4），旧表按 +8 取号会把铠塞进兜页、把兜塞进铠页，
// 并让褐那/碧华/温特的铠 1→2 收错材料而失败。这里核对每个 TAB 的道具类型/套名/阶位，并真实走一遍兑换。
func TestSuitExTabsMatchPartsAndUpgradeAllSuits(t *testing.T) {
	w, db, g := setup(t)
	n := findSuitEx(t, w)
	// 先核对面板内容。
	c, cl := besideNPC(t, w, db, "suitcheck", n)
	id := int(c.ID)
	_, panel := suitPanel(t, w, cl, id, n)
	parts := []struct {
		name  string
		typ   int
		count int
	}{
		{"兜", 6, 24}, {"铠", 7, 24}, {"腰带", 24, 20}, {"靴", 26, 20}, {"手套", 27, 20},
	}
	for pi, pp := range parts {
		items := suitTabItems(panel, pp.name)
		if len(items) != pp.count {
			t.Fatalf("%s TAB 条目数=%d，应为 %d", pp.name, len(items), pp.count)
		}
		for _, it := range items {
			def := g.Items[it.ID]
			if def == nil || def.Type != pp.typ || data.EquipSlot(def.Type) != data.EquipSlot(pp.typ) {
				t.Errorf("%s TAB 混入了不同部位：%d %s type=%d", pp.name, it.ID, it.Name, func() int {
					if def == nil {
						return -1
					}
					return def.Type
				}())
			}
			if !strings.Contains(def.Name, pp.name) {
				t.Errorf("%s TAB 的名字不含部位名：%d %s", pp.name, it.ID, def.Name)
			}
			if got, _ := sxLocate(it.ID); got != pi {
				t.Errorf("%s TAB 的 %d %s 被 sxLocate 归到部位 %d", pp.name, it.ID, def.Name, got)
			}
		}
	}
	// 铠 TAB 必须包含褐那/温特的铠2，兜 TAB 必须包含洛炎/温特的兜2；铠/兜互不串页。
	mustIn := func(part string, ids []int) {
		if suitTabItems(panel, part) == nil {
			t.Fatalf("缺 TAB %s", part)
		}
		exists := map[int]bool{}
		for _, it := range suitTabItems(panel, part) {
			exists[it.ID] = true
		}
		for _, id := range ids {
			if !exists[id] {
				t.Errorf("%s TAB 缺 %d %s", part, id, g.Items[id].Name)
			}
		}
	}
	mustIn("铠", []int{33203, 33209, 33215, 33221})
	mustIn("兜", []int{33200, 33206, 33212, 33218})
	for _, it := range suitTabItems(panel, "兜") {
		if g.Items[it.ID].Type != 6 {
			t.Errorf("兜 TAB 出现铠：%d %s", it.ID, it.Name)
		}
	}
	for _, it := range suitTabItems(panel, "铠") {
		if g.Items[it.ID].Type != 7 {
			t.Errorf("铠 TAB 出现兜：%d %s", it.ID, it.Name)
		}
	}

	// 真实兑换：四套铠1各 ×3 → 对应铠2；洛炎兜2（33212）用兜1×3 兑换。
	doPick := func(t *testing.T, w *World, cl *fakeClient, id int, n *entity, target int) {
		t.Helper()
		win, _ := suitPanel(t, w, cl, id, n)
		w.NpcWindowReply(id, n.id, win.Seq, 0, fmt.Sprintf("pick:%d", target))
		verify, ok := find[*proto.NpcWindow](cl.take())
		if !ok || verify == nil || verify.Seq != sxVerify {
			t.Fatalf("兑 %d 应发确认窗：%+v", target, verify)
		}
		w.NpcWindowReply(id, n.id, verify.Seq, BtnOK, "")
		cl.take()
		if exCount(w, id, target) != 1 {
			t.Fatalf("兑 %d 后应有 1 件 %s，背包=%v", target, g.Items[target].Name, bagIDs(w, id))
		}
	}
	for _, tc := range []struct{ armor1, armor2, mat int }{
		{20881, 33203, 20881}, // 褐那
		{20886, 33209, 20886}, // 碧华
		{20891, 33215, 20891}, // 洛炎
		{20896, 33221, 20896}, // 温特
	} {
		t.Run(fmt.Sprintf("铠1-%d-to-%d", tc.armor1, tc.armor2), func(t *testing.T) {
			w, db, _ := setup(t)
			n := findSuitEx(t, w)
			c, cl := besideNPC(t, w, db, fmt.Sprintf("k.%d", tc.armor1), n)
			for i := 0; i < 3; i++ {
				giveItem(w, int(c.ID), tc.mat)
			}
			doPick(t, w, cl, int(c.ID), n, tc.armor2)
		})
	}
	t.Run("洛炎兜2", func(t *testing.T) {
		w, db, _ := setup(t)
		n := findSuitEx(t, w)
		c, cl := besideNPC(t, w, db, "lo.helmet2", n)
		for i := 0; i < 3; i++ {
			giveItem(w, int(c.ID), 20890)
		} // 洛炎之兜1
		doPick(t, w, cl, int(c.ID), n, 33212)
	})
}

// bagIDs 只用于测试失败时的信息输出。
func bagIDs(w *World, id int) []int {
	var out []int
	w.Do(func() {
		for i := data.EquipSlots; i < data.ItemSlots; i++ {
			if it := w.players[id].inv[i]; it != nil {
				out = append(out, it.ID)
			}
		}
	})
	return out
}
