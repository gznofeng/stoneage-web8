package data

import "testing"

// 8.0 的 26000~26045 骑乘书里，精工装备宠走的 RIDE_PET19..25 在原版 Lua petlist 里
// 是空格（19..24）或被里昂蛙占了（25）；这里补成证书骑乘：19..24 沿用书里的位，
// 霍尔克用空位 26。骑乘形象用 EquipageRideNoList 对应的精工列。
func TestEquipmentPetRideLicences(t *testing.T) {
	r := LoadRide("../../../gamedata")
	for _, x := range []struct {
		pet, bit, first, last int
	}{
		{100307, 19, 104100, 104111}, // 格尔顿
		{100348, 20, 104112, 104123}, // 姆伊
		{100360, 21, 104137, 104148}, // 洛卡伦恩
		{104104, 22, 104125, 104136}, // 拉鲁拉哥（蓝狗）
		{100904, 23, 100444, 100444}, // 瑞里西尔
		{100370, 24, 100425, 100425}, // 奇宝
		{100369, 26, 100424, 100424}, // 霍尔克
	} {
		if !r.Rideable(x.pet) {
			t.Errorf("%d not rideable", x.pet)
		}
		if got := r.LicenceIndex(x.pet); got != x.bit {
			t.Errorf("%d licence index %d, want %d", x.pet, got, x.bit)
		}
		for _, base := range []int{100000, 100020, 100040, 100060, 100080, 100100, 100120, 100140, 100160, 100180, 100200, 100220, 100400} {
			var lic [3]uint32
			lic[x.bit/32] = 1 << (x.bit % 32)
			if s := r.Sprite(base, 0, x.pet, lic); s < x.first || s > x.last {
				t.Errorf("%d base %d sprite %d, want %d..%d", x.pet, base, s, x.first, x.last)
			}
		}
	}
	if got := r.LicenceIndex(100886); got != 25 {
		t.Fatalf("里昂蛙 licence index %d, want 25", got)
	}
	var horlic [3]uint32
	horlic[0] = 1 << 26
	if s := r.Sprite(100000, 0, 100886, horlic); s != 0 {
		t.Error("霍尔克的骑乘书位解锁了里昂蛙")
	}
	// 精工装备的骑法仍在（蓝狗旧 Lua 的 104124 对齐到数据里的拉鲁拉哥 104104）。
	if code, image := r.EquipmentRide(100000, 104104); code != "Cd" || image != 104125 {
		t.Errorf("蓝狗精工骑法：%q %d", code, image)
	}
	if code, image := r.EquipmentRide(100000, 104124); code != "" || image != 0 {
		t.Errorf("旧蓝狗图号 104124 不应还在表里：%q %d", code, image)
	}
}
