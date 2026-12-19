package world

import (
	"strings"
	"testing"
)

// 福利商店加卖 MM 宝箱 32804（开极品成长 1 级玛蕾菲雅 2547/401），跟原私服一样。
func TestWelfareShopMMBox(t *testing.T) {
	w, db, g := setup(t)
	def := g.Items[32804]
	if def == nil || def.Name != "MM宝箱" || def.UseFunc != "ITEM_usePetBox" || def.Argument != "2547" {
		t.Fatalf("32804 item = %+v", def)
	}
	var n *entity
	w.Do(func() {
		for _, es := range w.floors {
			for _, e := range es {
				if e.npc != nil && strings.Contains(e.npc.Arg, "ItemList:32813,32815,32807,32804") {
					n = e
				}
			}
		}
	})
	if n == nil {
		t.Fatal("no welfare shop sells 32804")
	}
	if n.name != "福利商店" {
		t.Fatalf("shop = %s", n.name)
	}
	c := newChar(t, db, "mmbox", 2000, 61, 70)
	id := int(c.ID)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {
		p := w.players[id]
		if w.addItem(p.inv, w.newItem(def)) < 0 {
			t.Fatal("no bag slot")
		}
	})
	w.ItemUse(id, 9, 0)
	w.Do(func() {
		p := w.players[id]
		var got *Pet
		for _, pet := range p.pets.Pets {
			if pet != nil && pet.TempNo == transPetRebl2 {
				got = pet
			}
		}
		if got == nil || got.Level != 1 || got.Owner != p.char.ID || got.Rank != 5 || got.EnemyID != 2547 || got.LimitLevel != 79 {
			t.Fatalf("pet = %+v", got)
		}
		for _, v := range got.Alloc {
			if v > 50 {
				t.Fatalf("alloc %v out of range", got.Alloc)
			}
		}
		if w.countItem(p, 32804) != 0 {
			t.Fatal("box not consumed")
		}
	})
}

// 旧服 H5：读档时把玛蕾菲雅（718 / 401）的等级上限强制提到 79，老存档不用带去看风景。
func TestMarefiaCapOnLoad(t *testing.T) {
	w, db, _ := setup(t)
	c := newChar(t, db, "legacy-mm", 140, 2000, 61)
	id := int(c.ID)
	cl := &fakeClient{}
	w.Enter(c, cl)
	var bag string
	w.Do(func() {
		p := w.players[id]
		pet := w.petFromEnemy(w.game.Battle.Enemies[1479]) // 718 模板（一代玛蕾菲雅）
		pet.Level, pet.Owner = 1, p.char.ID
		pet.LimitLevel = 10
		w.addPet(p, pet)
		bag = p.pets.String()
	})
	parsed := parsePets(bag)
	if parsed.Pets[0] == nil || parsed.Pets[0].LimitLevel != 79 {
		t.Fatalf("MM limit on load = %+v", parsed.Pets[0])
	}
}
