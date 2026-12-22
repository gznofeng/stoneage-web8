package world

import (
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// 积分商城上架撕裂伤口3技能罐头（33001）：20 积分；只有金暴（斑尼迪克）、风暴、水暴（邦司凉朵）能学。
func TestMallTear3TyrannoCanned(t *testing.T) {
	w, db, g := setup(t)
	def := g.Items[33001]
	if def == nil || def.UseFunc != "ITEM_useSkillCanned" || def.Argument != "671" {
		t.Fatalf("33001 def = %+v", def)
	}
	if !strings.Contains(def.Memo, "金暴") || !strings.Contains(def.Memo, "风暴") || !strings.Contains(def.Memo, "水暴") {
		t.Fatalf("33001 memo 未写限定：%q", def.Memo)
	}
	if mg, ok := mallGoods[33001]; !ok || mg.Coin || mg.Price != 20 || mg.Pet != 0 {
		t.Fatalf("mallGoods[33001] = %+v ok=%v", mg, ok)
	}
	if sk := w.cannedSkill(def); sk == nil || sk.ID != 671 {
		t.Fatalf("33001 skill = %+v", sk)
	}
	w.Do(func() {
		for _, tp := range []int{812, 1602, 940, 18049, 814, 1604, 2021} { // 斑尼迪克系、风暴、邦司凉朵系
			if !w.cannedSkillPetAllowed(def, &Pet{TempNo: tp}) {
				t.Errorf("temp %d 应可学撕裂伤口3", tp)
			}
		}
		for _, tp := range []int{1, 302, 303, 304} { // 乌力、左迪洛斯、巴朵兰恩、帖拉所伊朵
			if w.cannedSkillPetAllowed(def, &Pet{TempNo: tp}) {
				t.Errorf("temp %d 不应学撕裂伤口3", tp)
			}
		}
		// 撕裂1/2 不受这个限制。
		for _, id := range []int{2240, 33000} {
			if !w.cannedSkillPetAllowed(g.Items[id], &Pet{TempNo: 304}) {
				t.Errorf("can %d 不应受撕裂3限制", id)
			}
		}
	})
	// 对非限定宠物使用：拒绝且不消耗。
	c, cl := petOwner(t, w, db, "tear3", 80, 60)
	id := int(c.ID)
	pet := givePet(t, w, id, petEnemy(t, g, 1), 5) // 乌力
	slot := bagSlot(w, id, def)
	cl.take()
	w.ItemUse(id, slot, pet+1)
	msgs := cl.take()
	if _, ok := find[*proto.NpcWindow](msgs); ok || !strings.Contains(fmtMsgs(msgs), "只有金暴、风暴、水暴") {
		t.Fatalf("non-listed pet should be refused: %q", fmtMsgs(msgs))
	}
	w.Do(func() {
		if it := w.players[id].inv[slot]; it == nil || it.ID != 33001 {
			t.Error("被拒绝的撕裂3罐头不应消耗")
		}
	})
	_ = db
}
