package world

import (
	"testing"

	"sa/server/internal/proto"
)

func TestRebornPetCanRide(t *testing.T) {
	w, db, _ := setup(t)
	c, cl := petOwner(t, w, db, "转生骑宠", 120, 100)
	id := int(c.ID)
	w.Do(func() {
		e := w.players[id]
		e.char.Sprite = 100020
		pet := &Pet{TempNo: 777, Name: "佩露夏", Sprite: 100872, Level: 1, HP: 101, ModAI: 300, VariableAI: 10000, Trans: 1}
		e.pets.Pets[0] = pet
		e.pets.Licence = [3]uint32{1 << 12, 0, 0}
		e.pets.Ride = -1
		if got := w.rideInfo(e, pet); got != "ok" {
			t.Fatalf("转生宠物 rideInfo = %q, want ok", got)
		}
	})
	cl.take()
	w.PetRide(id, 0)
	w.Do(func() {
		e := w.players[id]
		if e.pets.Ride != 0 {
			t.Fatalf("转生宠物 Ride = %d, want 0", e.pets.Ride)
		}
	})
	sprite, _ := find[*proto.ObjSprite](cl.take())
	if sprite == nil || sprite.Sprite != 104156 {
		t.Fatalf("骑乘形象 = %+v, want 104156", sprite)
	}
}
