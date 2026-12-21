package world

import (
	"encoding/json"
	"math/rand/v2"
	"testing"

	"sa/server/internal/battle"
	"sa/server/internal/data"
)

// 职业熟练度饰品lv5（32801）：积分商城 50 积分，装备后战斗结算职业技能熟练度 ×5。
func TestProfessionProficiencyRingLv5(t *testing.T) {
	w, db, g := setup(t)
	def := g.Items[32801]
	if def == nil || def.Name != "职业熟练度饰品lv5" || def.AttachFunc != "ITEM_ProfSkillX5" || def.Type != data.ItemRing || data.EquipSlot(def.Type) != data.SlotDeco1 || def.CanPile {
		t.Fatalf("32801 item = %+v", def)
	}
	if mg, ok := mallGoods[32801]; !ok || mg.Price != 50 || mg.Coin {
		t.Fatalf("mallGoods[32801] = %+v", mg)
	}
	skill := data.ProfessionSkill{ID: 23, Class: professionFighter, Use: 1, MP: 7, Name: "连环攻击"}
	c, _ := petOwner(t, w, db, "ring5-yes", 80, 60)
	id := int(c.ID)
	var prof, gain int
	w.Do(func() {
		game := *w.game
		game.ProfessionSkills = map[int]data.ProfessionSkill{23: skill}
		w.game = &game
		p := w.players[id]
		p.char.Profession, p.char.ProfessionLevel, p.char.MP = professionFighter, 1, 50
		p.char.ProfessionSkills = `[{"ID":23,"Proficiency":6999}]`
		p.char.Points = 0
		it := w.newItem(def)
		if err := w.canEquip(p, it, data.SlotDeco1); err != nil {
			t.Fatalf("ring5 cannot be equipped: %v", err)
		}
		p.inv[data.SlotDeco1] = it
		if n := w.professionSkillBonus(p); n != 5 {
			t.Fatalf("professionSkillBonus = %d, want 5", n)
		}
		target := &battle.Fighter{Slot: 10, HP: 5000, MaxHP: 5000, Tactics: "gu:1"}
		w.startBattleWith(p, []*battle.Fighter{target}, nil, nil)
		for seed := uint64(1); ; seed++ {
			rng := rand.New(rand.NewPCG(seed, 9))
			if rng.IntN(10001) > 6999 {
				w.rnd = rand.New(rand.NewPCG(seed, 9))
				break
			}
		}
		learned := learnedProfessionSkills(p)
		w.growProfessionSkill(p, learned, 0, skill)
		var got []learnedProfessionSkill
		if err := json.Unmarshal([]byte(p.char.ProfessionSkills), &got); err == nil && len(got) == 1 {
			prof = got[0].Proficiency
		}
		if st := p.professionBattle[23]; st != nil {
			gain = st.Gain
		}
	})
	if prof != 7004 || gain != 5 {
		t.Fatalf("with lv5 ring: prof=%d gain=%d, want 7004/5", prof, gain)
	}
}