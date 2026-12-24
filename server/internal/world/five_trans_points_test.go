package world

import (
	"testing"

	"sa/server/internal/store"
)

// 5转1级默认 185 点；5转140补满到605；升级/加点不得超过605。
func TestFiveTransStatPoints(t *testing.T) {
	w, db, _ := setup(t)
	cl := &fakeClient{}
	c := newChar(t, db, "five-trans-reset", 2000, 69, 67)
	w.Enter(c, cl)
	w.Do(func() {
		e := w.players[int(c.ID)]
		e.char.Trans, e.char.Level = 5, 140
		e.char.Vital, e.char.Str, e.char.Tgh, e.char.Dex = 100, 150, 50, 100
		w.transReset(e)
		if e.char.Level != 1 || e.char.Points != 185 || e.char.Vital != 0 || e.char.Str != 0 || e.char.Tgh != 0 || e.char.Dex != 0 {
			t.Fatalf("5转1级应为 185 点且四维归零：level=%d points=%d stats=%d,%d,%d,%d", e.char.Level, e.char.Points, e.char.Vital, e.char.Str, e.char.Tgh, e.char.Dex)
		}
	})

	// 现有 5转140（旧规则共 537 点）上线应补到 605。
	c2 := newChar(t, db, "five-trans-existing", 2000, 69, 67)
	c2.Trans, c2.Level = 5, 140
	c2.Vital, c2.Str, c2.Tgh, c2.Dex, c2.Points = 100, 100, 100, 100, 137
	w.Enter(c2, &fakeClient{})
	w.Do(func() {
		e := w.players[int(c2.ID)]
		if got := charStatPoints(&e.char); got != maxCharStatPoints {
			t.Fatalf("5转140上线后总属性点=%d，应为%d", got, maxCharStatPoints)
		}
		if e.char.Points != 205 {
			t.Fatalf("旧 5转140 应补到可分配 205 点，实际 %d", e.char.Points)
		}
	})

	// 新 5转从 139 升到 140：自然 599 + 3 = 602，再补 3 到 605。
	c3 := newChar(t, db, "five-trans-levelup", 2000, 69, 67)
	w.Enter(c3, &fakeClient{})
	w.Do(func() {
		e := w.players[int(c3.ID)]
		e.char.Trans, e.char.Level = 5, 139
		e.char.Vital, e.char.Str, e.char.Tgh, e.char.Dex = 0, 0, 0, 0
		e.char.Points = 599
		w.gainExp(e, 1_224_160_000)
		if e.char.Level != MaxLevel {
			t.Fatalf("应升到 140 级，实际 %d", e.char.Level)
		}
		if got := charStatPoints(&e.char); got != maxCharStatPoints {
			t.Fatalf("新 5转140 总属性点=%d，应为%d", got, maxCharStatPoints)
		}
	})

	// 普通加点上到 605 后不再增加。
	x := &store.Character{Vital: 200, Str: 200, Tgh: 100, Dex: 100}
	if got := addCharStatPoints(x, 20); got != 5 || charStatPoints(x) != 605 {
		t.Fatalf("上限封顶异常：增加 %d，总 %d", got, charStatPoints(x))
	}
	if got := addCharStatPoints(x, 3); got != 0 {
		t.Fatalf("满 605 后不应再加：%d", got)
	}
}
