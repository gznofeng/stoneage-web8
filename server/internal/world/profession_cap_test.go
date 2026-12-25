package world

import "testing"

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
