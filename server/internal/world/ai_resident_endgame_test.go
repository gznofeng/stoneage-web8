package world

import "testing"

func TestResidentEndgameAssignment(t *testing.T) {
	w := &World{}
	for _, tc := range []struct {
		index       int
		floor, x, y int
	}{
		{0, mineSite.Floor, mineSite.At[0], mineSite.At[1]}, // 1 号 = 单数 -> 挂铜
		{1, 500, 213, 333}, // 2 号 = 双数 -> 水雷龙
		{2, mineSite.Floor, mineSite.At[0], mineSite.At[1]}, // 3 号 = 单数
		{3, 500, 213, 333}, // 4 号 = 双数
	} {
		e := &entity{aiActor: &aiActorProfile{resident: &aiResident{index: tc.index}}}
		floor, x, y, ok := w.residentEndgameTarget(e)
		if !ok || floor != tc.floor || x != tc.x || y != tc.y {
			t.Fatalf("index=%d got %d,%d,%d ok=%v want %d,%d,%d", tc.index, floor, x, y, ok, tc.floor, tc.x, tc.y)
		}
	}
}

func TestResidentEndgameScatterTargets(t *testing.T) {
	w, _, _ := setup(t)
	w.Do(func() {
		for i, tc := range []struct {
			index       int
			floor, x, y int
		}{
			{0, mineSite.Floor, mineSite.At[0], mineSite.At[1]},
			{1, 500, 213, 333},
		} {
			area := w.game.Battle.AreaAt(tc.floor, tc.x, tc.y)
			if area == nil || area.ProbMax <= 0 {
				t.Fatalf("target %d area unavailable at %d,%d,%d", i, tc.floor, tc.x, tc.y)
			}
			e := &entity{id: 990000 + i, kind: "player", floor: tc.floor, x: tc.x, y: tc.y,
				aiActor: &aiActorProfile{resident: &aiResident{index: tc.index}}}
			if w.floors[tc.floor] == nil {
				w.floors[tc.floor] = map[int]*entity{}
			}
			w.floors[tc.floor][e.id] = e
			w.startResidentTrainingScatter(e, trainingTransportStop{floor: tc.floor, x: tc.x, y: tc.y, encounter: area.Index})
			r := e.aiActor.resident
			if r.trainingScatterFloor != tc.floor {
				t.Fatalf("target %d: no scatter target chosen (floor=%d)", i, r.trainingScatterFloor)
			}
			target := r.trainingScatter
			if target.x == tc.x && target.y == tc.y {
				t.Fatalf("target %d: scatter target is the landing tile", i)
			}
			if _, warp := w.game.WarpAt(tc.floor, target.x, target.y); warp {
				t.Fatalf("target %d: scatter target is a warp", i)
			}
			delete(w.floors[tc.floor], e.id)
		}
	})
}
