package world

import (
	"fmt"
	"strings"
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 所有 T 技能罐头（机暴限定）在积分商城 10 积分；T 技能只能机暴学，其他宠物拒绝且不消耗。
func TestMechaOnlyTCannedSkills(t *testing.T) {
	w, db, g := setup(t)
	newCans := []int{33229, 33230, 33231, 33232, 33233, 33234, 33235, 33236}
	skillIDs := []int{12, 13, 41, 52, 151, 152, 712, 789}
	for i, id := range newCans {
		def := g.Items[id]
		if def == nil || def.UseFunc != "ITEM_useSkillCanned" || def.Argument != fmt.Sprint(skillIDs[i]) || !strings.Contains(def.Memo, "机暴限定") {
			t.Fatalf("can %d def = %+v", id, def)
		}
		if mg, ok := mallGoods[id]; !ok || mg.Coin || mg.Price != 10 {
			t.Fatalf("mallGoods[%d] = %+v ok=%v", id, mg, ok)
		}
	}
	c, cl := petOwner(t, w, db, "tcan", 80, 60)
	id := int(c.ID)
	frog := givePet(t, w, id, petEnemy(t, g, 1), 5)
	slot := bagSlot(w, id, g.Items[33229])
	cl.take()
	w.ItemUse(id, slot, frog+1) // 非机暴
	msgs := cl.take()
	if _, ok := find[*proto.NpcWindow](msgs); ok || !strings.Contains(fmtMsgs(msgs), "只有机暴") {
		t.Fatalf("non-mecha should be refused: %q", fmtMsgs(msgs))
	}
	w.Do(func() {
		e := w.players[id]
		if it := e.inv[slot]; it == nil || it.ID != 33229 {
			t.Error("refused T can should not be consumed")
		}
		mecha := &Pet{TempNo: 304}
		other := &Pet{TempNo: 1}
		for _, def := range []*data.ItemDef{g.Items[33229], g.Items[33003], g.Items[26043]} {
			if def == nil || !w.cannedSkillPetAllowed(def, mecha) || w.cannedSkillPetAllowed(def, other) {
				t.Errorf("T skill can %v should be mecha-only", def)
			}
		}
		if g.Items[33227] == nil || !w.cannedSkillPetAllowed(g.Items[33227], &Pet{TempNo: 777}) {
			t.Error("white tiger can should stay white-tiger-only")
		}
	})
}