package world

import (
	"testing"
	"time"
)

func TestSoloResidentLeaderWhenHumanRequestsParty(t *testing.T) {
	w, db, g := setup(t)
	x, y := walkableAt(t, g, fishingVillage)
	c := newChar(t, db, "party-human", fishingVillage, x, y)
	cl := &fakeClient{}
	w.Enter(c, cl)
	w.Do(func() {
		if err := w.LoadAIActors(t.Context(), 1, 1); err != nil {
			t.Fatal(err)
		}
		w.aiActors.nextTick = w.now().Add(time.Hour)
		player := w.players[int(c.ID)]
		p := w.aiActors.profiles[aiCompanionProfiles]
		e := w.placeAIActor(p, player.floor, player.x+1, player.y)
		if e == nil {
			t.Fatal("placeAIActor failed")
		}
		if got := w.partyCandidate(player, e); got != e {
			t.Fatalf("solo resident should be a party leader candidate, got %v", got)
		}
		w.joinPartyCandidate(player, e)
		if !e.isLeader() || !player.isFollower() {
			t.Fatalf("resident should be leader and human follower: resident leader=%v human follower=%v", e.isLeader(), player.isFollower())
		}
		if e.aiActor.owner != nil {
			t.Fatal("resident must keep running its own script, owner must stay nil")
		}
	})
}

func TestTrainingTransportScattersResidentToFreeSafeTile(t *testing.T) {
	w, _, _ := setup(t)
	w.Do(func() {
		if err := w.LoadAIActors(t.Context(), 1, 1); err != nil {
			t.Fatal(err)
		}
		w.aiActors.adaptiveTraining = true
		w.aiActors.nextTick = w.now().Add(time.Hour)
		stop, ok := w.trainingTransportLanding(trainingTransportStops[0])
		if !ok {
			t.Fatal("training stop unavailable in test data")
		}
		p := w.aiActors.profiles[aiCompanionProfiles]
		e := w.placeAIActor(p, stop.floor, stop.x, stop.y)
		if e == nil {
			t.Fatal("placeAIActor failed")
		}
		if w.trainingTransportArea(stop) == nil {
			t.Fatal("training stop area invalid")
		}
		w.startResidentTrainingScatter(e, stop)
		r := e.aiActor.resident
		if r.trainingScatterFloor != stop.floor {
			t.Fatalf("scatter not armed: floor=%d", r.trainingScatterFloor)
		}
		target := r.trainingScatter
		if target.x == stop.x && target.y == stop.y {
			t.Fatal("scatter target must differ from the common landing tile")
		}
		if _, warp := w.game.WarpAt(stop.floor, target.x, target.y); warp {
			t.Fatal("scatter target must not be a warp tile")
		}
		if w.trainingTransportArea(trainingTransportStop{floor: stop.floor, x: target.x, y: target.y, encounter: stop.encounter}) == nil {
			t.Fatal("scatter target must stay in the same encounter area")
		}
		if !w.residentScatterSpotFree(e, target.x, target.y) {
			t.Fatal("scatter target must be free")
		}
		// One scatter tick must step toward the target without stepping onto a warp.
		if !w.stepResidentTrainingScatter(e) {
			t.Fatal("scatter should be walking")
		}
		if e.x == stop.x && e.y == stop.y {
			t.Fatal("resident did not move off the common landing tile")
		}
	})
}
