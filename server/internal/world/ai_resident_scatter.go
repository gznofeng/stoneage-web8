package world

// AI 居民用练级传送到达同一点后，随机走到练级点附近一个没人、同遇敌区、
// 且绝不会踩到传送点（地图 warp）的位置，再开始练级。走路由 aiResidentPath
// 负责，它本身会避开 warp；这里再做目标格与路径双重校验。

func (w *World) residentScatterRand(n int) int {
	if n <= 0 || w.rnd == nil {
		return 0
	}
	return w.rnd.IntN(n)
}

func (w *World) residentScatterSpotFree(e *entity, x, y int) bool {
	if e == nil || !w.residentWalkable(e, x, y) {
		return false
	}
	if _, warp := w.game.WarpAt(e.floor, x, y); warp {
		return false
	}
	for _, other := range w.floors[e.floor] {
		if other == e || other.hidden() || other.x != x || other.y != y {
			continue
		}
		if other.kind == "item" || other.kind == "gold" {
			continue
		}
		return false
	}
	return true
}

func (w *World) residentScatterTargetReserved(e *entity, x, y int) bool {
	for _, other := range w.floors[e.floor] {
		if other == e || other.aiActor == nil || other.aiActor.resident == nil {
			continue
		}
		r := other.aiActor.resident
		if r.trainingScatterFloor == e.floor && r.trainingScatter.x == x && r.trainingScatter.y == y {
			return true
		}
	}
	return false
}

func (w *World) residentScatterCandidate(e *entity, floor, encounter, x, y int) bool {
	if w.trainingTransportArea(trainingTransportStop{floor: floor, x: x, y: y, encounter: encounter}) == nil {
		return false
	}
	if !w.residentScatterSpotFree(e, x, y) || w.residentScatterTargetReserved(e, x, y) {
		return false
	}
	return len(w.searchAIResidentPath(e, e.x, e.y, aiWaypoint{x: x, y: y}, 16)) > 0
}

func (w *World) residentTrainingScatterTarget(e *entity, floor, encounter int) (aiWaypoint, bool) {
	if e == nil || e.aiActor == nil || e.aiActor.resident == nil || e.floor != floor || w.game.Battle == nil || w.game.Floors[floor] == nil {
		return aiWaypoint{}, false
	}
	const maxRadius = 5
	for i := 0; i < 48; i++ {
		dx := w.residentScatterRand(maxRadius*2+1) - maxRadius
		dy := w.residentScatterRand(maxRadius*2+1) - maxRadius
		if dx == 0 && dy == 0 {
			continue
		}
		x, y := e.x+dx, e.y+dy
		if w.residentScatterCandidate(e, floor, encounter, x, y) {
			return aiWaypoint{x: x, y: y}, true
		}
	}
	// 附近格子都被占时，向外按一圈圈找安全空格；仍要求同遇敌区。
	for radius := 1; radius <= 10; radius++ {
		for dx := -radius; dx <= radius; dx++ {
			for dy := -radius; dy <= radius; dy++ {
				if max(abs(dx), abs(dy)) != radius {
					continue
				}
				if dx == 0 && dy == 0 {
					continue
				}
				x, y := e.x+dx, e.y+dy
				if w.residentScatterCandidate(e, floor, encounter, x, y) {
					return aiWaypoint{x: x, y: y}, true
				}
			}
		}
	}
	return aiWaypoint{}, false
}

func (w *World) startResidentTrainingScatter(e *entity, stop trainingTransportStop) {
	if e == nil || e.aiActor == nil || e.aiActor.resident == nil || e.floor != stop.floor {
		return
	}
	r := e.aiActor.resident
	r.trainingScatterFloor, r.trainingScatterEncounter, r.trainingScatterTries = 0, 0, 0
	r.trainingScatter = aiWaypoint{}
	target, ok := w.residentTrainingScatterTarget(e, stop.floor, stop.encounter)
	if !ok {
		return
	}
	r.trainingScatterFloor, r.trainingScatterEncounter = stop.floor, stop.encounter
	r.trainingScatter = target
}

func (w *World) clearResidentTrainingScatter(e *entity) {
	if e == nil || e.aiActor == nil || e.aiActor.resident == nil {
		return
	}
	r := e.aiActor.resident
	r.trainingScatterFloor, r.trainingScatterEncounter, r.trainingScatterTries = 0, 0, 0
	r.trainingScatter = aiWaypoint{}
}

// stepResidentTrainingScatter 每次 AI tick 走一步；到达后清除并让同一 tick 继续进入练级流程。
func (w *World) stepResidentTrainingScatter(e *entity) bool {
	if e == nil || e.aiActor == nil || e.aiActor.resident == nil {
		return false
	}
	r := e.aiActor.resident
	if r.trainingScatterFloor == 0 {
		return false
	}
	if e.floor != r.trainingScatterFloor || e.isFollower() {
		w.clearResidentTrainingScatter(e)
		return false
	}
	if e.busy() {
		return false
	}
	target := r.trainingScatter
	if target.reached(e.x, e.y) {
		w.clearResidentTrainingScatter(e)
		return false
	}
	if !w.residentScatterSpotFree(e, target.x, target.y) {
		next, ok := w.residentTrainingScatterTarget(e, r.trainingScatterFloor, r.trainingScatterEncounter)
		if !ok {
			w.clearResidentTrainingScatter(e)
			return false
		}
		r.trainingScatter = next
		target = next
		r.trainingScatterTries = 0
	}
	r.trainingScatterTries++
	if r.trainingScatterTries > 30 {
		w.clearResidentTrainingScatter(e)
		return false
	}
	w.walkAIResident(e, target)
	if target.reached(e.x, e.y) {
		w.clearResidentTrainingScatter(e)
		return false
	}
	return true
}
