package world

import (
	"encoding/json"
	"math/rand/v2"
	"testing"

	"sa/server/internal/battle"
	"sa/server/internal/data"
)

// 职业熟练度饰品lv2（32800）：装备在人物装饰品位置（饰品1/2），战斗结束时结算的职业技能熟练度 ×2。
func TestProfessionProficiencyRing(t *testing.T) {
	w, db, g := setup(t)
	def := g.Items[32800]
	if def == nil || def.Name != "职业熟练度饰品lv2" || def.AttachFunc != "ITEM_ProfSkillX2" || def.Type != data.ItemRing || data.EquipSlot(def.Type) != data.SlotDeco1 {
		t.Fatalf("32800 item = %+v", def)
	}
	if mg, ok := mallGoods[32800]; !ok || mg.Price != 20 || mg.Coin { // 积分商城第一页：20 积分
		t.Fatalf("mallGoods[32800] = %+v", mg)
	}
	skill := data.ProfessionSkill{ID: 23, Class: professionFighter, Use: 1, MP: 7, Name: "连环攻击"}
	run := func(equip bool) (prof, gain, level, points int) {
		w2 := w
		_ = w2
		name := "ring-no"
		if equip {
			name = "ring-yes"
		}
		c, _ := petOwner(t, w, db, name, 80, 60)
		id := int(c.ID)
		w.Do(func() {
			game := *w.game
			game.ProfessionSkills = map[int]data.ProfessionSkill{23: skill}
			w.game = &game
			p := w.players[id]
			p.char.Profession, p.char.ProfessionLevel, p.char.MP = professionFighter, 1, 50
			p.char.ProfessionSkills = `[{"ID":23,"Proficiency":6999}]`
			p.char.Points = 0
			if equip {
				it := w.newItem(def)
				if err := w.canEquip(p, it, data.SlotDeco1); err != nil {
					t.Fatalf("ring cannot be equipped: %v", err)
				}
				p.inv[data.SlotDeco1] = it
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
			level, points = p.char.ProfessionLevel, p.char.ProfessionPoints
		})
		return
	}
	if prof, gain, level, points := run(false); prof != 7000 || gain != 1 || level != 2 || points != 1 {
		t.Errorf("without ring: prof=%d gain=%d lv=%d pts=%d", prof, gain, level, points)
	}
	if prof, gain, level, points := run(true); prof != 7001 || gain != 2 || level != 2 || points != 1 {
		t.Errorf("with ring: prof=%d gain=%d lv=%d pts=%d", prof, gain, level, points)
	}
}
