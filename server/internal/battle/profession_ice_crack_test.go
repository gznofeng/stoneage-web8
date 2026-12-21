package battle

import (
	"testing"

	"sa/server/internal/data"
)

func TestProfessionIceCrackIsUsable(t *testing.T) {
	skill := &data.ProfessionSkill{ID: 4, Name: "冰爆术", Use: 1, MP: 10, Options: "冰|1|1|320|240|2700|3800|0|320|240", ReadySprite: 101697, AttackSprite: 101651}
	use, ok := ProfessionUse(*skill, 10000)
	if !ok || use.Rank != 10 || use.MP != 50 || use.TargetMode != data.MagicTargetAllOtherSide {
		t.Fatalf("ice burst use = %+v ok=%v", use, ok)
	}
	b := New(rnd(5))
	caster := player(0)
	caster.MP = 100
	e1 := &Fighter{Slot: 10, HP: 5000, MaxHP: 5000}
	e2 := &Fighter{Slot: 11, HP: 5000, MaxHP: 5000}
	b.Add(caster)
	b.Add(e1)
	b.Add(e2)
	trained := 0
	b.OnProfessionPractice = func(f *Fighter, p ProfessionPractice) {
		if f == caster && p == PracticeProfessionIce {
			trained++
		}
	}
	var events []Event
	b.useProfessionSkill(caster, Command{Kind: Profession, Target: 21, ProfessionRank: use.Rank, ProfessionSkill: skill}, &events)
	if len(events) != 2 || trained != 1 {
		t.Fatalf("ice burst events = %+v trained=%d", events, trained)
	}
	for _, ev := range events {
		if ev.Result != MagicDamage || (ev.Target != e1.Slot && ev.Target != e2.Slot) || ev.ActorMP != caster.MP {
			t.Fatalf("bad ice burst event: %+v", ev)
		}
	}
}
