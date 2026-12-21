package battle

import "fmt"

// useProfessionSign 是职业技能「针针相对」（ID2）：对敌方全体造成无属性伤害，并吸取伤害的一半转化为自身 HP，同时抽取少量敌方 MP。
func (b *Battle) useProfessionSign(f *Fighter, c Command, ev *[]Event) {
	skill, rank := c.ProfessionSkill, c.ProfessionRank
	targets := b.magicTargets(c.Target, false)
	if len(targets) > rank {
		for i := 0; i < rank; i++ {
			j := b.randi(i, len(targets)-1)
			targets[i], targets[j] = targets[j], targets[i]
		}
		targets = targets[:rank]
	}
	if len(targets) == 0 {
		return
	}
	power := 100 + rank*20
	recoverHP, recoverMP := 0, 0
	for i, slot := range targets {
		t := b.F[slot]
		e := Event{Actor: f.Slot, Kind: Magic, Target: t.Slot, Guardian: -1, Skill: skill.Name,
			Result: MagicDamage, Effect: skill.AttackSprite, ActorMP: f.MP, ActorHP: f.HP, HP: t.HP,
			Status: t.Status(), RideHP: t.rideHP(), Att: fmt.Sprintf("0|0|0|0|0|%d", skill.ReadySprite), Combo: i+1 < len(targets)}
		if t.hidden || b.randi(1, 100) <= professionMagicDodge(f, t, -1) {
			e.Result = Dodge
		} else {
			hit := professionMagicDamage(f, t, -1, power, false)
			recoverHP += hit / 2
			if steal := min(max(0, t.MP), max(1, rank*2)); steal > 0 {
				t.MP -= steal
				e.MPDamage = steal
				recoverMP += steal
			}
			b.applyProfessionMagicDamage(f, t, hit, &e)
			e.Status = t.Status()
		}
		*ev = append(*ev, e)
	}
	b.restoreProfessionBlood(f, recoverHP, recoverMP, ev)
}

// useProfessionPossess 是职业技能「附身术」（ID5）：机率使单体目标进入附身昏迷（StEncloseShock），无法行动。
func (b *Battle) useProfessionPossess(f, target *Fighter, c Command, ev *[]Event) {
	skill, rank := c.ProfessionSkill, c.ProfessionRank
	e := Event{Actor: f.Slot, Target: target.Slot, Guardian: -1, Kind: Magic, Skill: skill.Name,
		Effect: skill.AttackSprite, ActorMP: f.MP, HP: target.HP, Status: target.Status(), RideHP: target.rideHP(),
		Att: fmt.Sprintf("0|0|0|0|0|%d", skill.ReadySprite), Result: MagicFail}
	chance := min(100, 60+5*rank)
	if b.randi(1, 100) > chance || target.hasBattleStatus() {
		*ev = append(*ev, e)
		return
	}
	turns := 2
	if rank >= 10 {
		turns = 4
	} else if rank >= 5 {
		turns = 3
	}
	target.status[StEncloseShock] = turns + 1
	e.Result, e.Status = MagicHit, StEncloseShock
	*ev = append(*ev, e)
}

// useProfessionPlunder 是职业技能「尸体掠夺」（ID49）：从敌方尸体上取走一件尚未被取走的掉落物（每具尸体最多一件）。
func (b *Battle) useProfessionPlunder(f, target *Fighter, c Command, ev *[]Event) {
	skill := c.ProfessionSkill
	e := Event{Actor: f.Slot, Target: -1, Guardian: -1, Kind: Magic, Skill: skill.Name, Effect: skill.AttackSprite,
		ActorMP: f.MP, HP: 0, Status: StNone, Att: fmt.Sprintf("0|0|0|0|0|%d", skill.ReadySprite), Result: MagicFail}
	if target == nil || target.Slot < SideOffset || target.HP > 0 || target.hidden || len(target.Drops) == 0 || len(f.Loot) >= battleLootLimit {
		*ev = append(*ev, e)
		return
	}
	e.Target, e.HP, e.Status, e.RideHP = target.Slot, target.HP, target.Status(), target.rideHP()
	i := b.randi(0, len(target.Drops)-1)
	item := target.Drops[i]
	target.Drops = append(target.Drops[:i], target.Drops[i+1:]...)
	f.Loot = append(f.Loot, item)
	e.Result = MagicHit
	*ev = append(*ev, e)
}
