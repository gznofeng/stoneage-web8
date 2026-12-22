package world

import (
	"testing"

	"sa/server/internal/data"
	"sa/server/internal/proto"
)

// 装备免气滋润（不耗气的 MAGIC_OtherRecovery，例如 24138 滋润lv2之枪(免气)）时，
// 战外恢复默认用它把人物、战宠和骑宠补满（即使 HP 还在 healHP/petHP 阈值以上），
// 不耗气、也不消耗补血药。
func TestFieldRecoveryFreeOtherSpiritTopsUp(t *testing.T) {
	w, db, game := setup(t)
	x, y := walkableAt(t, game, fishingOutskirts)
	char := newChar(t, db, "free other spirit", fishingOutskirts, x, y)
	w.Enter(char, &fakeClient{})
	id := int(char.ID)
	w.ConfigureAssist(id, proto.AssistConfig{HealHP: 50, PetHP: 50, KeepMP: 80, Spirits: true, Medicine: true})
	w.Do(func() {
		e := w.players[id]
		gun := game.Items[24138]
		if gun == nil {
			t.Fatal("缺少 24138 滋润lv2之枪(免气)")
		}
		e.inv[data.EquipSlot(gun.Type)] = w.newItem(gun)
		potion := game.Items[1500]
		potSlot := w.addItem(e.inv, w.newItem(potion))
		pet := w.petFromEnemy(game.Battle.Enemies[1481])
		pet.Level, pet.Vital = 30, 5
		e.char.Vital = 20
		e.pets.Battle, e.pets.Ride = 0, -1
		e.pets.Pets[0] = pet
		maxHP, _ := w.maxHPMP(e)
		e.char.HP, e.char.MP = maxHP*9/10, 0
		pet.HP = w.petMaxHP(pet) * 9 / 10
		for i := 0; i < 40; i++ {
			if e.char.HP < 0 && pet.HP >= w.petMaxHP(pet) {
				break
			}
			w.tickAssistRecovery(e)
		}
		if e.char.HP >= 0 && e.char.HP < maxHP {
			t.Errorf("人物没有补满：%d/%d", e.char.HP, maxHP)
		}
		if pet.HP != w.petMaxHP(pet) {
			t.Errorf("战宠没有补满：%d/%d", pet.HP, w.petMaxHP(pet))
		}
		if e.char.MP != 0 {
			t.Errorf("免气滋润不应耗气：MP=%d", e.char.MP)
		}
		if e.inv[potSlot] == nil {
			t.Error("有免气滋润时不应消耗补血药")
		}
	})
}

func TestFieldRecoveryFreeOtherSpiritRespectsSwitches(t *testing.T) {
	w, db, game := setup(t)
	x, y := walkableAt(t, game, fishingOutskirts)
	char := newChar(t, db, "free other off", fishingOutskirts, x, y)
	w.Enter(char, &fakeClient{})
	id := int(char.ID)
	for _, tc := range []struct {
		name string
		cfg  proto.AssistConfig
	}{
		{"spirits off", proto.AssistConfig{HealHP: 50, PetHP: 50, Spirits: false}},
		{"threshold off", proto.AssistConfig{HealHP: 0, PetHP: 0, Spirits: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w.ConfigureAssist(id, tc.cfg)
			w.Do(func() {
				e := w.players[id]
				gun := game.Items[24138]
				e.inv = &inventory{}
				e.inv[data.EquipSlot(gun.Type)] = w.newItem(gun)
				pet := w.petFromEnemy(game.Battle.Enemies[1481])
				pet.Level, pet.Vital = 30, 5
				e.char.Vital = 20
				e.pets.Battle, e.pets.Ride = 0, -1
				e.pets.Pets[0] = pet
				maxHP, _ := w.maxHPMP(e)
				e.char.HP, e.char.MP = maxHP*9/10, 0
				pet.HP = w.petMaxHP(pet) * 9 / 10
				heal, petHP := e.char.HP, pet.HP
				for i := 0; i < 5; i++ {
					w.tickAssistRecovery(e)
				}
				if e.char.HP != heal || pet.HP != petHP {
					t.Errorf("开关关闭时不应补血：%d→%d，宠 %d→%d", heal, e.char.HP, petHP, pet.HP)
				}
			})
		})
	}
}
