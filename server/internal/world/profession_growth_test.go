package world

import (
	"math/rand/v2"
	"testing"

	"sa/server/internal/data"
)

// 成长值应让熟练度更容易提升：同样熟练度下 Growth 30 的成功次数必须明显多于 Growth 0。
func TestProfessionGrowthHelpsProficiency(t *testing.T) {
	w, db, _ := setup(t)
	c, _ := petOwner(t, w, db, "growth-rate", 80, 60)
	id := int(c.ID)
	run := func(growth int) int {
		gains := 0
		w.Do(func() {
			p := w.players[id]
			p.char.Profession, p.char.ProfessionLevel = professionFighter, 99
			learned := []learnedProfessionSkill{{ID: 23, Proficiency: 9000}}
			skill := data.ProfessionSkill{ID: 23, Class: professionFighter, Name: "连环攻击", Growth: growth}
			w.rnd = rand.New(rand.NewPCG(42, 7))
			for i := 0; i < 2000; i++ {
				before := learned[0].Proficiency
				w.growProfessionSkill(p, learned, 0, skill)
				if learned[0].Proficiency > before {
					gains++
				}
			}
		})
		return gains
	}
	low, high := run(0), run(30)
	if low <= 0 || high <= low {
		t.Fatalf("Growth 30 should grow faster than Growth 0: low=%d high=%d", low, high)
	}
}