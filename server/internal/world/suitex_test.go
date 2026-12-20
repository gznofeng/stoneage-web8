package world

import (
	"fmt"
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 套装兑换 NPC：入口（四系 3 阶兜/铠 ×3）→ 部位选单 → 目标选单 → 确认窗。
func suitTalk(t *testing.T, w *World, cl *fakeClient, id int, n *entity) *proto.NpcWindow {
	t.Helper()
	w.Talk(id, n.id)
	win, _ := find[*proto.NpcWindow](cl.take())
	if win == nil || win.Seq != sxMain {
		t.Fatalf("应发部位选单：%+v", win)
	}
	return win
}

// suitPick 部位选单点第 pi 行（1 起），回目标选单。
func suitPick(t *testing.T, w *World, cl *fakeClient, id int, n *entity, pi int) *proto.NpcWindow {
	t.Helper()
	win := suitTalk(t, w, cl, id, n)
	w.NpcWindowReply(id, n.id, win.Seq, 0, fmt.Sprint(pi))
	next, _ := find[*proto.NpcWindow](cl.take())
	if next == nil || next.Seq != sxTarget {
		t.Fatalf("应发目标选单：%+v", next)
	}
	return next
}

// suitTargets 是目标选单的全部行
func suitTargets(win *proto.NpcWindow) []string {
	lines := strings.Split(win.Text, "\n")
	if len(lines) > 0 && len(lines[0]) == 1 && lines[0][0] >= '0' && lines[0][0] <= '7' {
		return lines[1:]
	}
	return lines
}

// findSuitEx 找套装兑换 NPC（add80/custom，没有参数档，findNPC 的 key 匹配不上，按 Function 找）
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

// TestSuitExEntryGlove1：手套部位目标选单第 1 页第 1..4 行是手套 LV1（四套），材料说明应为四系 3 阶兜/铠；
// 第 2 页能翻到 LV4/LV5（客户端 select 一屏 10 行，LV5 靠下一页）。
// 点「褐那手套LV1」行回确认窗，文案也应是入口材料（不是「手套LV4类」）。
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

	// 手套 = sxParts 下标 4 → 部位选单第 5 行
	win := suitPick(t, w, cl, id, n, 5)
	rows := suitTargets(win)
	if len(rows) != sxPerPage {
		t.Fatalf("目标选单第 1 页应只列 %d 行：%d", sxPerPage, len(rows))
	}
	for i := 0; i < 4; i++ {
		if !strings.Contains(rows[i], "3阶兜铠×3") {
			t.Errorf("手套LV1 行材料说明应是 3阶兜铠×3：%s", rows[i])
		}
	}
	if !strings.Contains(rows[0], "褐那手套LV1") {
		t.Errorf("第 1 行应是褐那手套LV1：%s", rows[0])
	}
	if win.Buttons&BtnNext == 0 {
		t.Errorf("20 行应有下一页按钮：%d", win.Buttons)
	}
	// 下一页 → LV4 / LV5 行
	w.NpcWindowReply(id, n.id, win.Seq, BtnNext, "")
	page2, _ := find[*proto.NpcWindow](cl.take())
	if page2 == nil || page2.Seq != sxTarget {
		t.Fatalf("下一页应还发目标选单：%+v", page2)
	}
	rows2 := suitTargets(page2)
	if page2.Buttons&BtnNext != 0 || page2.Buttons&BtnPrev == 0 {
		t.Errorf("第 2 页（最后一页）不应有下一页、应有上一页：%d", page2.Buttons)
	}
	if len(rows2) != 10 || !strings.Contains(rows2[2], "手套LV4") || !strings.Contains(rows2[6], "手套LV5") {
		t.Errorf("第 2 页应是 LV3 后半 + LV4（4 行）+ LV5（4 行）：%q", rows2)
	}
	// 回第 1 页点第 1 行 → 确认窗
	w.NpcWindowReply(id, n.id, page2.Seq, BtnPrev, "")
	page1, _ := find[*proto.NpcWindow](cl.take())
	if page1 == nil || page1.Seq != sxTarget || !strings.Contains(suitTargets(page1)[0], "褐那手套LV1") {
		t.Fatalf("上一页应回到第 1 页：%+v", page1)
	}
	w.NpcWindowReply(id, n.id, page1.Seq, 0, "1")
	verify, _ := find[*proto.NpcWindow](cl.take())
	if verify == nil || verify.Seq != sxVerify {
		t.Fatalf("应发确认窗：%+v", verify)
	}
	if !strings.Contains(verify.Text, "3阶兜/铠×3") {
		t.Errorf("确认窗材料应是四系3阶兜/铠：%s", verify.Text)
	}
	if strings.Contains(verify.Text, "手套LV4") {
		t.Errorf("确认窗不应出现手套LV4 的升阶材料说明：%s", verify.Text)
	}
	// 确定 → 兑换成功，收走 3 件、给出手套1
	w.NpcWindowReply(id, n.id, verify.Seq, BtnOK, "")
	msgs := cl.take()
	if exCount(w, id, 1944) != 0 || exCount(w, id, 1945) != 0 || exCount(w, id, 1949) != 0 {
		t.Errorf("应收走 3 件材料：%d/%d/%d", exCount(w, id, 1944), exCount(w, id, 1945), exCount(w, id, 1949))
	}
	if exCount(w, id, 26257) != 1 {
		t.Errorf("应获得褐那手套LV1：%+v", msgs)
	}
}

// TestSuitExWornNotMaterial：穿着中的 3 阶兜/铠不算材料（背包 1 件不够，兑换被拦；穿着的原地不动）。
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
	// 穿 2 件（兜位 0、铠位 1），背包只给 1 件湛蓝铠3（共 3 件但背包只有 1，不够换）
	w.Do(func() {
		e := w.players[id]
		e.inv[0] = w.newItem(w.game.Items[1944])
		e.inv[1] = w.newItem(w.game.Items[1945])
	})
	giveItem(w, id, 1950) // 湛蓝之铠3

	win := suitPick(t, w, cl, id, n, 5) // 手套
	if got := suitTargets(win)[0]; !strings.Contains(got, "有1") {
		t.Errorf("穿着的不算：目标选单应显示有1（只有背包的）：%s", got)
	}
	w.NpcWindowReply(id, n.id, win.Seq, 0, "1")
	verify, _ := find[*proto.NpcWindow](cl.take())
	if verify == nil || verify.Seq != sxVerify {
		t.Fatalf("应发确认窗：%+v", verify)
	}
	w.NpcWindowReply(id, n.id, verify.Seq, BtnOK, "")
	msgs := cl.take()
	if exCount(w, id, 26257) != 0 {
		t.Errorf("背包材料不够（穿着的不算）不应换到手套1：%+v", msgs)
	}
	// 穿着的 2 件应原地不动
	w.Do(func() {
		e := w.players[id]
		if e.inv[0] == nil || e.inv[0].ID != 1944 || e.inv[1] == nil || e.inv[1].ID != 1945 {
			t.Errorf("穿着的材料不应被卸下或收走：inv0=%v inv1=%v", e.inv[0], e.inv[1])
		}
		if exCountIn(w, e, 1950) != 1 {
			t.Errorf("背包里唯一的材料件不应被收走")
		}
	})
}

// exCountIn 是角色道具栏（含装备位）里某道具的件数
func exCountIn(w *World, e *entity, id int) (n int) {
	for i := 0; i < data.ItemSlots; i++ {
		if it := e.inv[i]; it != nil && it.ID == id {
			n += it.count()
		}
	}
	return
}
