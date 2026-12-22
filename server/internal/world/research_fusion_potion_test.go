package world

import (
	"testing"
)

// 融合宠研究中心四位提炼师的五级配方：材料不变（双星果/藻/芽/蕨），兑换最高级 A 级药露（+250）。
func TestFusionResearchCenterLevel5GivesAPotion(t *testing.T) {
	w, db, _ := setup(t)
	for _, tc := range []struct {
		name          string
		material, out int
		oldLevelFive  int
	}{
		{"药粉提炼师", 1582, 20936, 1562}, // 生命 -> 滋长的蓝药露
		{"药丸提炼师", 1583, 20942, 1563}, // 强化 -> 能量的绿药露
		{"药汤提炼师", 1584, 20939, 1564}, // 力量 -> 强壮的红药露
		{"药丹提炼师", 1585, 20945, 1565}, // 精力 -> 敏锐的黄药露
	} {
		t.Run(tc.name, func(t *testing.T) {
			var refiner *entity
			w.Do(func() {
				for _, e := range w.floors[1997] {
					if e.npc != nil && e.npc.Name == tc.name {
						refiner = e
					}
				}
			})
			if refiner == nil {
				t.Fatalf("no %s on 1997", tc.name)
			}
			c, cl := besideNPC(t, w, db, "alchemy5-"+tc.name, refiner)
			id := int(c.ID)
			exChar(w, id, func(e *entity) { e.char.Level, e.char.Gold = 30, 1000 })
			giveItem(w, id, tc.material)
			itemChange(t, w, cl, id, refiner, 5)
			if tc.out == 0 {
				t.Fatal("missing output")
			}
			wantItems(t, w, id, "level 5 potion", map[int]int{tc.material: 0, tc.out: 1, tc.oldLevelFive: 0})
		})
	}
}
