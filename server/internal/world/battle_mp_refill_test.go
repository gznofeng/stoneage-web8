package world

import (
	"testing"

	"sa/server/internal/battle"
)

func TestBattleStartRefillsHumanMP(t *testing.T) {
	w, db, g := setup(t)
	n := findNPC(t, w, "PoolItemShop", "pis_1009_14_13")
	c, _ := besideNPC(t, w, db, "战前补气", n)
	id := int(c.ID)
	enemyID := 0
	for k, e := range g.Battle.Enemies {
		if e != nil && e.LvMin > 0 {
			enemyID = k
			break
		}
	}
	if enemyID == 0 {
		t.Skip("no enemy data")
	}
	w.Do(func() {
		p := w.players[id]
		_, maxMP := w.maxHPMP(p)
		if maxMP <= 1 {
			t.Fatalf("maxMP too small: %d", maxMP)
		}
		p.char.MP = 1
		area := g.Battle.AreaAt(p.floor, p.x, p.y)
		w.startBattleEncounter(p, []*battle.Fighter{enemyFighter(w, g.Battle.Enemies[enemyID], 1, battle.EnemySlot(0))}, nil, nil, area)
	})
	w.Do(func() {
		p := w.players[id]
		_, maxMP := w.maxHPMP(p)
		if p.char.MP != maxMP {
			t.Errorf("character MP before battle = %d, want %d", p.char.MP, maxMP)
		}
		if f := p.fight; f == nil || f.b.F[f.slot].MP != maxMP {
			t.Errorf("battle fighter MP = %+v, want %d", p.fight, maxMP)
		}
	})
}