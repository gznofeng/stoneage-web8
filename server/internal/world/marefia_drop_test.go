package world

import (
	"math/rand/v2"
	"testing"

	"sa/server/internal/battle"
)

// 私服：四灵兽（group 830..833）不必带任务项链也会出现（appearFree），
// 只掉落极品灵项链（19629..19632，基础 6‰；乘 rules.dropRate=5 后实际 3%），不再掉四灵石（灵石另有出处）。
func TestMarefiaStoneDrops(t *testing.T) {
	for color, tc := range []struct {
		name              string
		floor, x, y, area int
	}{
		{"earth", 21001, 23, 10, 435},
		{"water", 21201, 23, 22, 573},
		{"fire", 30001, 10, 10, 480},
		{"wind", 11201, 10, 10, 504},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, db, g := setup(t)
			grandma := findNPC(t, w, "ExChangeMan", "king/event69_7")
			c, cl := besideNPC(t, w, db, "stone"+tc.name, grandma)
			id := int(c.ID)
			stone, pure, enemy := 19625+color, 19629+color, 1661+color
			area := g.Battle.AreaAt(tc.floor, tc.x, tc.y)
			if area == nil || area.Index != tc.area || !g.Tiles.Walkable(g.Floors[tc.floor], tc.x, tc.y) {
				t.Fatal("missing encounter tile")
			}
			group := g.Battle.Groups[830+color]
			if group == nil || group.AppearItem != 19624 || group.Enemies[0] != enemy {
				t.Fatal("missing necklace gate")
			}
			d := g.Battle.Enemies[enemy]
			if d == nil || d.Items[0] != pure || d.ItemProbs[0] != 6 {
				t.Fatal("unexpected live drop table")
			}
			found := false
			w.Do(func() {
				p := w.players[id]
				p.char.Level, p.char.Str, p.char.Dex, p.char.HP = 140, 500, 160, -1
				p.char.Vital, p.char.Tgh = 300, 300
				for _, flag := range []int{4, 69, 70} {
					p.setEventDone(flag)
				}
				for seed := uint64(1); seed <= 400 && !found; seed++ {
					for _, s := range battle.PickEnemies(g.Battle, area, rand.New(rand.NewPCG(816, seed)), w.encounterCharacter(p)) {
						if s.Enemy.ID == enemy {
							found = true
						}
					}
				}
			})
			if !found {
				t.Error("encounter still requires the necklace")
			}
			drops := 0
			for seed := uint64(1); seed <= 5000; seed++ {
				f := battle.NewEnemy(battle.EnemySpec{Enemy: d, Temp: g.Battle.Temps[d.TempNo], Level: d.LvMin, DropRate: 5}, battle.EnemySlot(0), g.Battle.Skills, rand.New(rand.NewPCG(816, seed)))
				for _, it := range f.Drops {
					switch it {
					case pure:
						drops++
					case stone:
						t.Fatalf("stone carrier no longer drops the stone, got %d", it)
					default:
						t.Fatalf("unexpected drop %d", it)
					}
				}
			}
			// 基础 6‰ × rules.dropRate 5 = 30‰：5000 次应约 150 次（3%）。
			if drops < 100 || drops > 200 {
				t.Errorf("actual drop rate %d/5000 is not about 3%%", drops)
			}
			talkThrough(w, cl, id, grandma)
			wantItems(t, w, id, "replacement necklace", map[int]int{19624: 1, stone: 0, pure: 0})
			w.Do(func() {
				p := w.players[id]
				if w.addItem(p.inv, w.newItem(g.Items[stone])) < 0 {
					t.Fatal("no bag slot")
				}
			})
			talkThrough(w, cl, id, grandma)
			w.Do(func() {
				p := w.players[id]
				count := w.countItem(p, pure)
				for i := range 4 {
					count += w.countItem(p, 19672+4*color+i)
				}
				if count != 1 {
					t.Errorf("socketed necklaces = %d, want 1", count)
				}
			})
		})
	}
}
