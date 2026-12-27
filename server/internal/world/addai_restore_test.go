package world

import (
	"context"
	"testing"
	"time"
)

func TestAddAITrialProfilesRestoreAfterRestart(t *testing.T) {
	w, _, _ := setup(t)
	w.Do(func() {
		w.addAITrialPlayers(nil, 2)
		var made []*aiActorProfile
		for _, p := range w.aiActors.profiles {
			if p.addai != nil {
				made = append(made, p)
			}
		}
		if len(made) != 2 || made[0].entity == nil || made[1].entity == nil {
			t.Fatalf("fixture addai=%d", len(made))
		}
		for i, p := range made {
			p.entity.char.Level = 130
			p.entity.char.Trans = 5
			p.entity.char.Points = 0
			p.addai.ord = i
			p.addai.phase = addAIPhaseTrain
			p.addai.initialDone = true
			w.saveAIActor(p.entity)
		}
	})
	if !w.Flush(3 * time.Second) {
		t.Fatal("save flush timeout")
	}
	w.Do(func() {
		roster := &aiActorRoster{}
		if err := w.loadAddAITrialProfiles(context.Background(), roster, w.aiActors.line); err != nil {
			t.Fatal(err)
		}
		if len(roster.profiles) != 2 {
			t.Fatalf("restored addai profiles=%d, want 2", len(roster.profiles))
		}
		ords := map[int]bool{}
		for i, p := range roster.profiles {
			if p.addai == nil || p.entity != nil || p.char.ID == 0 || p.char.Level != 130 || p.char.Trans != 5 {
				t.Fatalf("profile %d not restored: addai=%v level=%d trans=%d id=%d", i, p.addai != nil, p.char.Level, p.char.Trans, p.char.ID)
			}
			ords[p.addai.ord] = true
		}
		if !ords[0] || !ords[1] {
			t.Fatalf("saved ords not restored: %v", ords)
		}
	})
}
