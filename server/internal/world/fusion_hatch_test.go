package world

import (
	"testing"
)

// 融合蛋孵化：满营养 + 高成长蛋应接近总成长上限 145，并保留蛋的档次（不再被产物模板档次覆盖）。
func TestFusionHatchKeepsRankAndHighGrowth(t *testing.T) {
	w, db, g := setup(t)
	c, _ := petOwner(t, w, db, "fusion-probe", 140, 60)
	id := int(c.ID)
	w.Do(func() {
		p := w.players[id]
		egg := w.petFromEnemy(g.Battle.Enemies[2055])
		egg.Alloc = [4]int{36, 37, 36, 37}
		egg.Rank = 1
		egg.Egg = &PetEgg{Target: 1010, Feeds: 1, Last: w.now().Unix(), Nutrient: [4]int{6000, 6000, 6000, 6000}}
		p.pets.Pets[0] = egg
		w.hatchEgg(p, 0)
		out := p.pets.Pets[0]
		sum := 0
		for _, a := range out.Alloc {
			sum += a
		}
		if out.Rank != 1 {
			t.Errorf("hatched rank = %d, want egg rank 1", out.Rank)
		}
		if sum < 140 || sum > 145 {
			t.Errorf("high-growth full-nutrient hatch alloc = %v (sum %d), want near 145", out.Alloc, sum)
		}
	})
}
