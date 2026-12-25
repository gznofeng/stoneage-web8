package world

import (
	"testing"

	"sa/server/internal/store"
)

func TestProfessionAgilityCaps(t *testing.T) {
	if got := professionStatCap(professionFighter, 3); got != 200 {
		t.Fatalf("白狼敏捷上限=%d，期望200", got)
	}
	if got := professionStatCap(professionWizard, 3); got != 200 {
		t.Fatalf("法师敏捷上限=%d，期望200", got)
	}
	if got := professionStatCap(professionHunter, 3); got != 400 {
		t.Fatalf("猎人敏捷上限=%d，期望400", got)
	}
	if got := professionStatCap(professionWizard, 1); got != 200 {
		t.Fatalf("法师腕力上限=%d，期望200", got)
	}
}

func TestClampProfessionDexCaps(t *testing.T) {
	c := &store.Character{Profession: professionWizard, Dex: 287, Points: 5, HP: 10}
	if !clampProfessionDexCaps(c) || c.Dex != 200 || c.Points != 92 || c.HP != -1 {
		t.Fatalf("wizard clamp = %+v", c)
	}
	c = &store.Character{Profession: professionFighter, Dex: 201, Points: 0}
	if !clampProfessionDexCaps(c) || c.Dex != 200 || c.Points != 1 {
		t.Fatalf("fighter clamp = %+v", c)
	}
	c = &store.Character{Profession: professionHunter, Dex: 400, Points: 0}
	if clampProfessionDexCaps(c) || c.Dex != 400 {
		t.Fatalf("hunter must keep 400 dex: %+v", c)
	}
}
