package world

import (
	"fmt"
	"testing"
)

func TestMallKaneAndRebirthEddieCans(t *testing.T) {
	w, db, g := setup(t)
	for _, tc := range []struct {
		id, arg, price int
		name           string
	}{
		{33237, 324, 20, "南极飓风技能罐头（凯恩限定）"},
		{33238, 542, 10, "疾速攻击罐头（Rebirth艾迪希洛限定）"},
	} {
		def := g.Items[tc.id]
		if def == nil || def.Name != tc.name || def.UseFunc != "ITEM_useSkillCanned" || def.Argument != fmt.Sprint(tc.arg) {
			t.Fatalf("can %d def = %+v", tc.id, def)
		}
		mg, ok := mallGoods[tc.id]
		if !ok || mg.Coin || mg.Price != tc.price {
			t.Fatalf("mallGoods[%d] = %+v ok=%v", tc.id, mg, ok)
		}
	}
	if sk := w.cannedSkill(g.Items[33237]); sk == nil || sk.ID != 324 {
		t.Fatalf("Kane skill = %+v", sk)
	}
	if sk := w.cannedSkill(g.Items[33238]); sk == nil || sk.ID != 542 {
		t.Fatalf("Speedy skill = %+v", sk)
	}
	if mg, ok := mallGoods[1845]; !ok || mg.Coin || mg.Price != 50 || mg.Pet != 1845 || mg.Lv != 1 {
		t.Fatalf("mallGoods[1845] = %+v ok=%v", mg, ok)
	}
	w.Do(func() {
		kane := &Pet{TempNo: 918}
		otherKane := &Pet{TempNo: 10003}
		normal := &Pet{TempNo: 1}
		eddie := &Pet{TempNo: 20025}
		eddieOld := &Pet{TempNo: 968}
		if !w.cannedSkillPetAllowed(g.Items[33237], kane) || !w.cannedSkillPetAllowed(g.Items[33237], otherKane) || w.cannedSkillPetAllowed(g.Items[33237], normal) || w.cannedSkillPetAllowed(g.Items[33237], eddie) {
			t.Error("E南极飓风 should be Kane-only")
		}
		if !w.cannedSkillPetAllowed(g.Items[33238], eddie) || w.cannedSkillPetAllowed(g.Items[33238], eddieOld) || w.cannedSkillPetAllowed(g.Items[33238], kane) {
			t.Error("疾速攻击 should be Rebirth艾迪希洛-only")
		}
		if p := w.mallPet(1845, 1); p == nil || p.Name != "凯恩" || p.Level != 1 || p.Alloc != w.game.Battle.Temps[918].Base {
			t.Fatalf("mall pet 1845 = %+v", p)
		}
	})
	_ = db
}
