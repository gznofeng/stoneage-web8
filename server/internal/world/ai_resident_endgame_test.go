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
