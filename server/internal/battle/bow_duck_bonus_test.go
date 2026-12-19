package battle

import (
	"testing"

	"sa/server/internal/data"
)

// 攻方用弓时，守方闪避率按 Battle.BowDuckBonus 加（rules.bowDuckBonus；原版 20，可配 0/10）。
func TestBowDuckBonusAddsToDodgeRate(t *testing.T) {
	for seed := uint64(1); seed <= 2000; seed++ {
		duck := func(bonus float64) bool {
			b := New(rnd(seed))
			b.BowDuckBonus = bonus
			a, d := player(0), player(10)
			a.Weapon = data.ItemBow
			a.Quick, d.Quick = 1000, 1000 // 同敏捷时基础闪避来自 d.Luck=1（1%），只看弓加成
			return b.duck(a, d, 0)
		}
		if !duck(0) && duck(10) {
			return // 该种子：无加成不闪、+10 会闪 → 说明 BowDuckBonus 生效
		}
	}
	t.Fatal("no seed showed the bow dodge bonus")
}

// 默认把 Battle.BowDuckBonus 留在 0（由世界层按 rules.bowDuckBonus 设），不是写死 20。
func TestBowDuckBonusDefaultsToZero(t *testing.T) {
	b := New(rnd(1))
	if b.BowDuckBonus != 0 {
		t.Fatalf("new battle BowDuckBonus = %v, want 0", b.BowDuckBonus)
	}
}
