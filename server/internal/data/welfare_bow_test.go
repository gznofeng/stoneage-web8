package data

import (
	"os"
	"path/filepath"
	"testing"
)

// 福利lv5弓（24151）：第一套滋润Lv5（栏 56/57）、第二套恩惠Lv5（私服扩展栏 107/108）、
// 栏 62 是 8.0 的 HitBonus（不能再放第二套咒术）、栏 106 是 30 天限时。
func TestWelfareBowSecondMagicColumns(t *testing.T) {
	items, err := LoadItems(filepath.Join("..", "..", "..", "gamedata"))
	if err != nil {
		t.Fatal(err)
	}
	d := items[24151]
	if d == nil {
		t.Fatal("缺道具 24151 福利lv5弓")
	}
	if d.Name != "福利lv5弓" || d.MagicID != 14 {
		t.Errorf("24151 第一套应是滋润Lv5：%+v", d)
	}
	if d.MagicID2 != 24 {
		t.Errorf("24151 第二套应是恩惠Lv5（栏 107）：id=%d", d.MagicID2)
	}
	if d.HitBonus != 0 {
		t.Errorf("24151 栏 62 是 HitBonus，应是 0：%d", d.HitBonus)
	}
	if d.ExpDays != 30 {
		t.Errorf("24151 应是 30 天限时：%d", d.ExpDays)
	}
	// 没有扩展栏的普通道具：MagicID2 是 -1
	if other := items[24140]; other != nil && other.MagicID2 != -1 {
		t.Errorf("24140 不该有第二套咒术：%d", other.MagicID2)
	}
}

// 参考资料里的原版道具不受扩展栏影响（HitBonus 仍是原版第 62 栏）。
func TestReferenceHitBonusUnaffectedByMagic2(t *testing.T) {
	pack := os.Getenv("STONEAGE_FISHING_AREA_TEST_DATA")
	if pack == "" {
		t.Skip("reference data path is required")
	}
	items, err := loadItemTable(filepath.Join(pack, "itemset6.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int]int{2060: 5000, 3757: 40, 3759: 40} {
		if item := items[id]; item == nil || item.HitBonus != want || item.MagicID2 != -1 {
			t.Errorf("item %d: want hit %d and no magic2, got %+v", id, want, item)
		}
	}
}
