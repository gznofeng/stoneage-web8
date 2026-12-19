package data

import "testing"

func TestRideWhiteTigerMapping(t *testing.T) {
	r := LoadRide("../../../gamedata")
	if r == nil { t.Fatal("no ride") }
	lic := [3]uint32{41947136, 0, 0}
	if s := r.Sprite(100020, 100020, 100872, lic); s != 104156 {
		t.Fatalf("sprite=%d", s)
	}
	if !r.Rideable(100872) { t.Fatal("100872 not rideable") }
	if idx := r.LicenceIndex(100872); idx != 12 { t.Fatalf("licence index=%d", idx) }
}
