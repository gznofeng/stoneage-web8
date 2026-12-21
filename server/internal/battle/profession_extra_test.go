package battle

import (
	"testing"

	"sa/server/internal/data"
)

func TestProfessionSignPossessAndPlunder(t *testing.T) {
	// 针针相对：敌方全体无属性伤害，吸血回蓝
	b := New(rnd(5))
	caster := player(0)
	caster.HP, caster.MaxHP, caster.MP, caster.MaxMP = 100, 1000, 0, 1000
	e1 := &Fighter{Slot: 10, HP: 1000, MaxHP: 1000, MP: 50}
	e2 := &Fighter{Slot: 11, HP: 1000, MaxHP: 1000, MP: 50}
	b.Add(caster)
	b.Add(e1)
	b.Add(e2)
	sign := &data.ProfessionSkill{ID: 2, Name: "针针相对", Use: 1, MP: 10, Options: "无|0|1|0|0|0|0|0", ReadySprite: 101697, AttackSprite: 101633}
	use, ok := ProfessionUse(*sign, 10000)
	if !ok || use.Rank != 10 || use.TargetMode != data.MagicTargetAllOtherSide || use.MP != 30 {
		t.Fatalf("sign use=%+v ok=%v", use, ok)
	}
	var events []Event
	b.useProfessionSkill(caster, Command{Kind: Profession, Target: 21, ProfessionRank: use.Rank, ProfessionSkill: sign}, &events)
	if len(events) != 3 || events[0].Result != MagicDamage || events[1].Result != MagicDamage || events[2].Kind != Regen || caster.HP <= 100 || caster.MP <= 0 || e1.MP >= 50 || e2.MP >= 50 {
		t.Fatalf("sign events=%+v caster hp=%d mp=%d e1mp=%d e2mp=%d", events, caster.HP, caster.MP, e1.MP, e2.MP)
	}

	// 附身术：单体目标进入附身昏迷
	b2 := New(rnd(7))
	c2 := player(0)
	c2.MP = 100
	tgt := &Fighter{Slot: 10, HP: 1000, MaxHP: 1000}
	b2.Add(c2)
	b2.Add(tgt)
	possess := &data.ProfessionSkill{ID: 5, Name: "附身术", Use: 1, MP: 10, Options: "无|0|1|0|-60|0|0|0|0|60", ReadySprite: 101697, AttackSprite: 101643}
	use5, ok := ProfessionUse(*possess, 10000)
	if !ok || use5.TargetMode != data.MagicTargetOther {
		t.Fatalf("possess use=%+v ok=%v", use5, ok)
	}
	var ev5 []Event
	b2.useProfessionSkill(c2, Command{Kind: Profession, Target: 10, ProfessionRank: use5.Rank, ProfessionSkill: possess}, &ev5)
	if len(ev5) != 1 || ev5[0].Result != MagicHit || tgt.status[StEncloseShock] <= 0 || tgt.canMove() {
		t.Fatalf("possess event=%+v status=%d canMove=%v", ev5, tgt.status[StEncloseShock], tgt.canMove())
	}

	// 尸体掠夺：从死亡敌人身上取走一件掉落
	b3 := New(rnd(9))
	c3 := player(0)
	dead := &Fighter{Slot: 10, HP: 0, MaxHP: 1000, Drops: []int{20235, 19629}}
	b3.Add(c3)
	b3.Add(dead)
	plunder := &data.ProfessionSkill{ID: 49, Name: "尸体掠夺", Use: 1, MP: 10, Options: "效%1", ReadySprite: 101698, AttackSprite: 101411}
	use49, ok := ProfessionUse(*plunder, 10000)
	if !ok || use49.TargetMode != ProfessionTargetDeadEnemy {
		t.Fatalf("plunder use=%+v ok=%v", use49, ok)
	}
	if !b3.ValidProfessionTarget(c3, 10, use49) || b3.ValidProfessionTarget(c3, 0, use49) {
		t.Fatal("plunder target validation wrong")
	}
	var ev49 []Event
	b3.useProfessionSkill(c3, Command{Kind: Profession, Target: 10, ProfessionRank: use49.Rank, ProfessionSkill: plunder}, &ev49)
	if len(ev49) != 1 || ev49[0].Result != MagicHit || len(c3.Loot) != 1 || len(dead.Drops) != 1 {
		t.Fatalf("plunder events=%+v loot=%v drops=%v", ev49, c3.Loot, dead.Drops)
	}
}
