package world

import (
	"context"
	"strings"
	"testing"

	"sa/server/internal/data"
)

func TestAddAITrialStartsAndRebirths(t *testing.T) {
	w, _, _ := setup(t)
	msg := ""
	w.Do(func() {
		msg = w.addAITrialPlayers(nil, 1)
		if w.aiActors == nil || len(w.aiActors.profiles) == 0 {
			t.Fatalf("没有创建 AI roster：%s", msg)
		}
	})
	var p *aiActorProfile
	w.Do(func() {
		for _, x := range w.aiActors.profiles {
			if x.addai != nil {
				p = x
				break
			}
		}
		if p == nil || p.entity == nil {
			t.Fatalf("没有在线模拟玩家：%s", msg)
		}
		e := p.entity
		if strings.HasPrefix(e.name, "模拟玩家") || strings.HasSuffix(e.name, "·AI") {
			t.Errorf("模拟玩家应使用自然名字，不应带 模拟玩家/·AI：%q", e.name)
		}
		if e.fs&fsParty == 0 {
			t.Error("模拟玩家应默认打开组队")
		}
		if it := e.inv[data.SlotArm]; it == nil || it.ID != addAIWeaponItem {
			t.Errorf("初始应装备福利lv5弓（%d），实际=%v", addAIWeaponItem, it)
		}
		for i := 0; i < 4; i++ {
			w.stepAIResident(e)
		}
		frogs := 0
		for _, pet := range e.pets.Pets {
			if pet != nil && pet.TempNo == addAIStarterTemp {
				frogs++
			}
		}
		if frogs != 2 {
			var invIDs []int
			for i := data.EquipSlots; i < data.ItemSlots; i++ {
				if it := e.inv[i]; it != nil {
					invIDs = append(invIDs, it.ID)
				}
			}
			t.Fatalf("应打开黑蛙骑套得到两只黑蛙：%d（items=%v）", frogs, invIDs)
		}
		if e.pets.Ride < 0 || e.pets.Battle < 0 || e.pets.Ride == e.pets.Battle {
			t.Fatalf("应一只黑蛙骑乘、另一只黑蛙出战：ride=%d battle=%d", e.pets.Ride, e.pets.Battle)
		}
		if e.addExp.power != 1000 || e.addExp.secs <= 0 {
			t.Fatalf("新手豆应生效：%+v", e.addExp)
		}
		if _, it := findBagItem(e, addAIBoxItem); it != nil {
			t.Error("黑蛙骑套礼包应用掉")
		}
		if _, it := findBagItem(e, addAIExpItem); it != nil {
			t.Error("新手豆应用掉")
		}
		if !p.addai.initialDone {
			t.Fatalf("初始动作未完成：phase=%d", p.addai.phase)
		}
		// 模拟练到 120 级后，脚本应传送到精灵王房间并对话转生。
		e.char.Level = 120
		e.char.Points = 100
		for i := 0; i < 8 && e.char.Trans == 0; i++ {
			w.stepAIResident(e)
		}
		if e.char.Trans != 1 || e.char.Level != 1 {
			t.Fatalf("120 级后应完成第 1 次转生：trans=%d level=%d points=%d", e.char.Trans, e.char.Level, e.char.Points)
		}
		if p.addai.finished {
			t.Error("只完成第 1 转不应结束整个脚本")
		}
		if p.addai.postTrans {
			t.Error("转生后应已补好黑蛙并骑上")
		}
		// 转生后：转生赠送宠物和旧骑乘黑蛙被清掉，旧的出战黑蛙 + 新补的骑乘黑蛙 = 2 只。
		pets, frogs := 0, 0
		for _, pet := range e.pets.Pets {
			if pet != nil {
				pets++
				if pet.TempNo == addAIStarterTemp {
					frogs++
				}
			}
		}
		if pets != 2 || frogs != 2 {
			t.Fatalf("转生后应清掉赠送宠物并保留/补足黑蛙：pets=%d frogs=%d", pets, frogs)
		}
		if e.pets.Ride < 0 || e.pets.Battle < 0 || e.pets.Ride == e.pets.Battle || e.pets.Pets[e.pets.Ride] == nil {
			t.Fatalf("转生后应重新骑上黑蛙且另有战宠：ride=%d battle=%d", e.pets.Ride, e.pets.Battle)
		}
		// 继续练级：再给到 120 级应能完成第 2 转。
		e.char.Level = 120
		e.char.Points = 100
		for i := 0; i < 8 && e.char.Trans == 1; i++ {
			w.stepAIResident(e)
		}
		if e.char.Trans != 2 {
			t.Fatalf("转生后脚本应继续练级并完成第 2 转：trans=%d level=%d", e.char.Trans, e.char.Level)
		}
	})
}

func TestAddAITrialRemoveOldest(t *testing.T) {
	w, _, _ := setup(t)
	keys := make([]string, 3)
	ids := make([]int, 3)
	w.Do(func() {
		w.addAITrialPlayers(nil, 3)
		n := 0
		for _, p := range w.aiActors.profiles {
			if p.addai == nil || p.entity == nil {
				continue
			}
			if p.entity.fs&fsParty == 0 {
				t.Error("模拟玩家应默认打开组队")
			}
			if n < 3 {
				keys[n] = p.key
				ids[n] = p.entity.id
			}
			n++
		}
		if n != 3 {
			t.Fatalf("应有 3 位模拟玩家：%d", n)
		}
	})
	remaining := 0
	w.Do(func() {
		msg := w.removeAITrialPlayers(2)
		t.Log(msg)
		for _, p := range w.aiActors.profiles {
			if p.addai != nil {
				remaining++
				if p.key != keys[2] {
					t.Errorf("应保留最新的模拟玩家，实际保留 %s", p.key)
				}
				if p.entity == nil {
					t.Error("最新的模拟玩家被下线了")
				}
			}
		}
		if remaining != 1 {
			t.Fatalf("应剩 1 位模拟玩家：%d", remaining)
		}
		for i := 0; i < 2; i++ {
			if _, ok := w.players[ids[i]]; ok {
				t.Errorf("最早的模拟玩家应已下线：id=%d", ids[i])
			}
			if v, _ := w.db.GetKV(context.Background(), keys[i]); v != "" {
				t.Errorf("最早的模拟玩家存档应删除：%s", keys[i])
			}
		}
		if v, _ := w.db.GetKV(context.Background(), keys[2]); v == "" {
			t.Error("最新模拟玩家的存档不应删除")
		}
	})
}

// 5 转 120～124 先在凯菈村北边过渡，125 级后转去波拉岛打 140 水雷龙练到 140，
// 由 stepResidentEndgame 分流挂铜/水雷龙。
func TestAddAITrialFifthRebirthTrainingDestination(t *testing.T) {
	if got := addAITrialDestination(124, transMax); got != "lv.kaila100" {
		t.Fatalf("5转124级应去 lv.kaila100，实际 %q", got)
	}
	if got := addAITrialDestination(125, transMax); got != "lv.bola" {
		t.Fatalf("5转125级应去 lv.bola 打140水雷龙，实际 %q", got)
	}
	if got := addAITrialDestination(139, transMax); got != "lv.bola" {
		t.Fatalf("5转139级应去 lv.bola，实际 %q", got)
	}
	if got := addAITrialDestination(119, transMax); got != "lv.bola" {
		t.Fatalf("5转119级仍走 lv.bola，实际 %q", got)
	}
	if got := addAITrialDestination(120, transMax-1); got != "lv.bola" {
		t.Fatalf("4转120级不走5转分支，实际 %q", got)
	}
}

// 5 转 125 级后在波拉岛遇到 140 水雷龙不能逃跑，否则又会卡在 125 级。
func TestAddAITrialFifthRebirthStaysForPolaDragon(t *testing.T) {
	if !addAITrialShouldEscape(124, transMax, 140) {
		t.Fatal("5转124级在波拉岛遇到140怪仍应逃跑")
	}
	if addAITrialShouldEscape(125, transMax, 140) {
		t.Fatal("5转125级在波拉岛不应逃跑，应打140水雷龙")
	}
	if addAITrialShouldEscape(139, transMax, 140) {
		t.Fatal("5转139级在波拉岛不应逃跑")
	}
	if !addAITrialShouldEscape(120, transMax-1, 140) {
		t.Fatal("4转120级在波拉岛仍应按等级差逃跑")
	}
}
