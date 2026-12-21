package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
)

// 找某个宠物形象对应的模板编号（优先有可捕获敌人的，找不到就用任意模板）。
func tempForSprite(t *testing.T, g *data.Game, sprite int) int {
	t.Helper()
	best := 0
	for no, temp := range g.Battle.Temps {
		if temp == nil || temp.Image != sprite {
			continue
		}
		if best == 0 || no < best {
			best = no
		}
	}
	if best == 0 {
		t.Skipf("没有形象 %d 的宠物模板", sprite)
	}
	return best
}

// 8.0 的骑乘书：精工装备宠（格尔顿/姆伊/洛卡伦恩/蓝狗/瑞里西尔/奇宝/霍尔克）学完要能骑，
// 霍尔克书不能误开里昂蛙；旧书按宠物名纠位，精工装备骑法照旧可用。
func TestRideBooksForEquipmentPets(t *testing.T) {
	w, db, g := setup(t)
	for _, x := range []struct {
		name                        string
		book, pet, bit, first, last int
	}{
		{"格尔顿", 26011, 100307, 19, 104100, 104111},
		{"姆伊", 26010, 100348, 20, 104112, 104123},
		{"洛卡伦恩", 26012, 100360, 21, 104137, 104148},
		{"拉鲁拉哥", 26023, 104104, 22, 104125, 104136},
		{"瑞里西尔", 26015, 100904, 23, 100444, 100444},
		{"奇宝", 26013, 100370, 24, 100425, 100425},
		{"霍尔克", 26014, 100369, 26, 100424, 100424},
	} {
		c, cl := petOwner(t, w, db, "book"+x.name, 100, 100)
		id := int(c.ID)
		slot := givePet(t, w, id, enemyOfTemp(t, g, tempForSprite(t, g, x.pet)), 1)
		w.Do(func() {
			e := w.players[id]
			e.pets.Pets[slot].VariableAI = 10000
			w.petsChanged(e)
		})
		w.Do(func() {
			e := w.players[id]
			if got := w.rideInfo(e, e.pets.Pets[slot]); got == "ok" || !strings.Contains(got, "骑乘书") {
				t.Errorf("%s 未学书前的提示：%q", x.name, got)
			}
		})
		w.ItemUse(id, bagSlot(w, id, g.Items[x.book]), 0)
		w.Do(func() {
			e := w.players[id]
			p := e.pets.Pets[slot]
			if w.rideInfo(e, p) != "ok" {
				t.Errorf("%s 学了 %d 号骑乘书还不能骑：%q", x.name, x.book, w.rideInfo(e, p))
			}
			if e.pets.Licence[x.bit/32]&(1<<(x.bit%32)) == 0 {
				t.Errorf("%s 应打开证书位 %d", x.name, x.bit)
			}
			if w.countItem(e, x.book) != 0 {
				t.Errorf("%s 骑乘书没被收走", x.name)
			}
		})
		w.PetRide(id, slot)
		w.Do(func() {
			e := w.players[id]
			if e.pets.Ride != slot || e.sprite < x.first || e.sprite > x.last {
				t.Errorf("%s 骑乘后：slot=%d sprite=%d want %d..%d", x.name, e.pets.Ride, e.sprite, x.first, x.last)
			}
		})
		<-w.Leave(id, cl)
	}

	// 霍尔克骑乘书不能顺带开里昂蛙；里昂蛙自己的骑宠证仍走 25 位。
	c, _ := petOwner(t, w, db, "hallfrog", 100, 100)
	id := int(c.ID)
	frog := givePet(t, w, id, enemyOfTemp(t, g, tempForSprite(t, g, 100886)), 1)
	w.Do(func() {
		e := w.players[id]
		e.pets.Pets[frog].VariableAI = 10000
		w.petsChanged(e)
	})
	w.ItemUse(id, bagSlot(w, id, g.Items[26014]), 0)
	w.Do(func() {
		e := w.players[id]
		if e.pets.Licence[0]&(1<<25) != 0 {
			t.Error("霍尔克骑乘书打开了里昂蛙的 25 位")
		}
		if w.rideInfo(e, e.pets.Pets[frog]) == "ok" {
			t.Error("霍尔克骑乘书让里昂蛙可骑了")
		}
	})
	w.ItemUse(id, bagSlot(w, id, g.Items[32806]), 0)
	w.Do(func() {
		e := w.players[id]
		if w.rideInfo(e, e.pets.Pets[frog]) != "ok" {
			t.Error("里昂蛙骑宠证没开 25 位")
		}
	})

	// 旧书（奇宝骑乘证 20813 原本写 RIDE_PET12）按宠物名纠正到奇宝的 24 位，不再开佩露夏。
	c2, _ := petOwner(t, w, db, "oldbook", 100, 100)
	id2 := int(c2.ID)
	w.ItemUse(id2, bagSlot(w, id2, g.Items[20813]), 0)
	w.Do(func() {
		e := w.players[id2]
		if e.pets.Licence[0]&(1<<24) == 0 || e.pets.Licence[0]&(1<<12) != 0 {
			t.Errorf("旧奇宝骑乘证证书位不对：%b", e.pets.Licence[0]&((1<<12)|(1<<24)))
		}
	})
}
