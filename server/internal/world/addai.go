package world

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"sa/server/internal/battle"
	"sa/server/internal/data"
	"sa/server/internal/store"
)

// GM /addai 的试验模拟玩家。
//
// 出生后按 game.html 的新手路线：使用黑蛙骑套礼包（32807）取得里昂蛙与骑宠证，
// 学骑证并骑上一只黑蛙，另一只黑蛙设为出战，使用新手豆（26143，11 倍经验 1000 小时），
// 之后交给普通居民的训练/移动 AI 从 1 级练到 120 级，最后传送到精灵王房间对话转生。
// 这是玩家要求的试验脚本；后续若要长期保留，可把状态放进存档/独立脚本库。
const (
	addAIStarterPet  = 1624  // 里昂蛙（黑蛙）的敌人编号（宝箱参数）
	addAIStarterTemp = 791   // 里昂蛙的模板编号
	addAIBoxItem     = 32807 // 黑蛙骑套礼包
	addAICertItem    = 32806 // 里昂蛙骑宠证
	addAIExpItem     = 26143 // 新手豆
	addAIWeaponItem  = 24151 // 福利lv5弓（积分商城福利弓，默认直接装备）

	addAIPhaseBox = iota
	addAIPhaseCert
	addAIPhaseMount
	addAIPhaseBean
	addAIPhaseTrain
	addAIPhaseRebirth
)

type addAITrial struct {
	phase       int
	initialDone bool
	postTrans   bool  // 刚转生，等待清掉转生赠送宠物并补一只黑蛙骑乘
	postRidePet *Pet  // 转生后补的骑乘黑蛙
	finished    bool  // 5 转 120 级后停住
	born        int64 // 创建时刻（/removeai 按出生顺序删除）
	seq         int   // 同一时刻的顺序
	ord         int   // /addai 创建顺序，决定终局单双数（0-based）
}

// addAITrialSave 是 /addai 模拟玩家重启后恢复所需的进行中状态。
type addAITrialSave struct {
	Ord         int   `json:"ord,omitempty"`
	Phase       int   `json:"phase,omitempty"`
	InitialDone bool  `json:"initialDone,omitempty"`
	PostTrans   bool  `json:"postTrans,omitempty"`
	Finished    bool  `json:"finished,omitempty"`
	Born        int64 `json:"born,omitempty"`
	Seq         int   `json:"seq,omitempty"`
}

func (st *addAITrial) saveState() *addAITrialSave {
	if st == nil {
		return nil
	}
	return &addAITrialSave{Ord: st.ord, Phase: st.phase, InitialDone: st.initialDone, PostTrans: st.postTrans, Finished: st.finished, Born: st.born, Seq: st.seq}
}

func addAITrialFromSave(s *addAITrialSave) *addAITrial {
	if s == nil {
		return nil
	}
	return &addAITrial{ord: s.Ord, phase: s.Phase, initialDone: s.InitialDone, postTrans: s.PostTrans, finished: s.Finished, born: s.Born, seq: s.Seq}
}

func addAITrialProfile(e *entity) bool {
	return e != nil && e.aiActor != nil && e.aiActor.addai != nil
}

func addAITrialKey(key string) bool {
	return strings.HasPrefix(key, "ai-player:v1:") && strings.Contains(key, ":addai-")
}

func findBagItem(e *entity, id int) (int, *Item) {
	if e == nil || e.inv == nil {
		return -1, nil
	}
	for slot := data.EquipSlots; slot < data.ItemSlots; slot++ {
		if it := e.inv[slot]; it != nil && it.ID == id {
			return slot, it
		}
	}
	return -1, nil
}

// addAITrialPlayers 由 GM /addai N 调用：创建 N 位在线模拟玩家。
func (w *World) addAITrialPlayers(gm *entity, n int) string {
	if n < 1 {
		return "用法：/addai 数量（1..8）"
	}
	if n > 8 {
		n = 8
	}
	line := 1
	if w.aiActors != nil {
		line = w.aiActors.line
	}
	if w.aiActors == nil {
		if err := w.LoadAIActors(context.Background(), line, 0); err != nil {
			return "创建模拟玩家失败：" + err.Error()
		}
	}
	w.EnableAIResidentExpeditions()
	w.EnableFixedResidentLevelingCampaign()
	created := 0
	for i := 0; i < n; i++ {
		p := w.newAddAITrialProfile(gm, line, i)
		if p == nil {
			continue
		}
		w.aiActors.profiles = append(w.aiActors.profiles, p)
		if e := w.spawnAIActor(p, &entity{floor: 2000, x: 69, y: 67}, 3); e != nil {
			created++
		}
	}
	if created == 0 {
		return "没有创建出模拟玩家（出生点附近没有空位）"
	}
	return fmt.Sprintf("已添加 %d 位模拟玩家（/addai），可在渔村看到", created)
}

// removeAITrialPlayers 由 GM /removeai N 调用：按出生顺序从最早到最近删除 N 位 /addai 模拟玩家，
// 同时让实体离线、清掉 profile 存档。只处理带 addai 状态的模拟玩家，不动正常 AI 居民。
func (w *World) removeAITrialPlayers(n int) string {
	if n < 1 {
		return "用法：/removeai 数量（1..1000）"
	}
	if w.aiActors == nil {
		return "当前没有在线 AI 玩家"
	}
	var list []*aiActorProfile
	for _, p := range w.aiActors.profiles {
		if p.addai != nil {
			list = append(list, p)
		}
	}
	if len(list) == 0 {
		return "当前没有 /addai 生成的模拟玩家"
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].addai.born != list[j].addai.born {
			return list[i].addai.born < list[j].addai.born
		}
		return list[i].addai.seq < list[j].addai.seq
	})
	if n > len(list) {
		n = len(list)
	}
	removed := 0
	for _, p := range list[:n] {
		p.retiring = true // 防止离场过程中再排队保存
		w.saveMu.Lock()
		delete(w.saveLatest, p.key) // 丢掉之前排队的存档，免得删除后又被写回
		w.saveMu.Unlock()
		if p.entity != nil {
			w.removeAIActor(p)
		}
		w.saveMu.Lock()
		delete(w.saveLatest, p.key)
		w.saveMu.Unlock()
		if err := w.db.DeleteAIProfile(context.Background(), p.key); err != nil {
			w.log.Warn("删除模拟玩家存档失败", "key", p.key, "err", err)
		}
		for i, x := range w.aiActors.profiles {
			if x == p {
				w.aiActors.profiles = append(w.aiActors.profiles[:i], w.aiActors.profiles[i+1:]...)
				break
			}
		}
		removed++
	}
	return fmt.Sprintf("已删除 %d 位模拟玩家并下线（剩余 %d 位）", removed, len(list)-removed)
}

func (w *World) newAddAITrialProfile(gm *entity, line, ord int) *aiActorProfile {
	bd := w.game.Battle
	if bd == nil {
		return nil
	}
	enemy := bd.Enemies[addAIStarterPet]
	if enemy == nil || bd.Temps[enemy.TempNo] == nil {
		return nil
	}
	var id int64
	for {
		id = int64(aiActorIDBase + 6000000 + line*10000 + int(w.now().UnixNano()%10000) + ord)
		if w.players[int(id)] == nil {
			break
		}
	}
	key := fmt.Sprintf("ai-player:v1:%d:addai-%d", line, id)
	// 用模拟玩家的自然名字生成器（与 AI 居民一致，不显示「模拟玩家·AI」）
	name := w.newAIName(nil)
	w.addaiSeq++
	p := &aiActorProfile{key: key, role: "模拟玩家", starterPet: addAIStarterPet, residentSlot: ord % MaxAIResidents,
		resident: newAIResident(ord % MaxAIResidents), petCareInitialized: true,
		addai: &addAITrial{phase: addAIPhaseBox, born: w.now().UnixNano(), seq: w.addaiSeq, ord: ord}}
	p.resident.circuit = w.fishingResidentCircuit()
	p.resident.disposition = newResidentDisposition(key)
	sprite := 100000
	if len(data.PlayerSprites) > 0 {
		sprite = data.PlayerSprites[ord%len(data.PlayerSprites)]
	}
	c := store.Character{ID: id, Name: name, Sprite: sprite, Hometown: 1, SavePoints: 1 << 1,
		Level: 1, Vital: 8, Str: 8, Tgh: 7, Dex: 7, Earth: 10, Charm: data.InitialCharm,
		Gold: 10000, HP: -1, MP: -1, Elder: 1, Floor: 2000, X: 69, Y: 67, Dir: 4}
	inv := &inventory{}
	if def := w.game.Items[addAIWeaponItem]; def != nil { // 福利lv5弓：按攻略先把武器穿上
		if slot := data.EquipSlot(def.Type); slot >= 0 {
			inv[slot] = w.newItem(def)
		}
	}
	if def := w.game.Items[addAIBoxItem]; def != nil {
		w.addItem(inv, w.newItem(def))
	}
	if def := w.game.Items[addAIExpItem]; def != nil {
		w.addItem(inv, w.newItem(def))
	}
	c.Items = inv.String()
	petBag := parsePets("")
	fighter := battle.NewEnemy(battle.EnemySpec{Enemy: enemy, Temp: bd.Temps[enemy.TempNo], Level: 1}, battle.EnemySlot(0), bd.Skills, w.rnd)
	pet := petFromFighter(fighter, id)
	pet.Owner = id
	pet.VariableAI = battle.MaxVariableAI
	pet.HP = w.petMaxHP(pet)
	petBag.Pets[0] = pet
	petBag.Battle = 0
	p.char = c
	w.initializeAIActorPetCare(p, petBag, false)
	p.petCareInitialized = true
	chooseAIActorBattlePet(petBag, true, &p.char)
	p.char.Pets = petBag.String()
	_ = gm
	return p
}

// stepAddAITrial 在 stepAIResident 最前面调用。初始动作每 tick 做一步；初始完成后返回 false 交给普通居民 AI 训练。
// 5 转 / 120 级时由这里直接送到精灵王房间并完成原生转生对话。
func (w *World) stepAddAITrial(e *entity) bool {
	if !addAITrialProfile(e) {
		return false
	}
	st := e.aiActor.addai
	if e.fight != nil {
		return true // 战斗中不传送/不做新手动作
	}
	if st.finished {
		// 旧档在 5 转 120 就把试验标记为 finished；继续把它送到 140，
		// 140 之后的挂铜/水雷龙由 stepResidentEndgame 接管。
		if e.char.Trans >= transMax && e.char.Level < MaxLevel {
			st.finished = false
			w.addAITrialTrain(e)
			return true
		}
		return true
	}
	if st.postTrans {
		w.addAITrialEnsurePostTrans(e)
		return true
	}
	if !st.initialDone {
		switch st.phase {
		case addAIPhaseBox:
			if slot, it := findBagItem(e, addAIBoxItem); it != nil {
				w.frogPetBox(e, slot, w.game.Items[addAIBoxItem])
				w.recordAIProfile(e.aiActor, "新手", "使用黑蛙骑套礼包")
			}
			st.phase++
			return true
		case addAIPhaseCert:
			if slot, _ := findBagItem(e, addAICertItem); slot >= 0 {
				w.learnRideItem(e, slot, w.game.Items[addAICertItem])
				w.recordAIProfile(e.aiActor, "新手", "学习里昂蛙骑乘")
			}
			st.phase++
			return true
		case addAIPhaseMount:
			frogs := []int{}
			for i, pet := range e.pets.Pets {
				if pet != nil && pet.TempNo == addAIStarterTemp {
					frogs = append(frogs, i)
				}
			}
			if len(frogs) >= 2 {
				ride, fight := frogs[0], frogs[1]
				if w.rideInfo(e, e.pets.Pets[ride]) == "ok" {
					w.setMountedPet(e, ride)
					e.pets.Battle = fight
					e.pets.Standby &^= 1 << fight
					w.petsChanged(e)
					w.recordAIProfile(e.aiActor, "新手", fmt.Sprintf("骑上黑蛙（格位%d），另一只黑蛙（格位%d）设为战宠", ride+1, fight+1))
					st.phase++
				}
			} else if len(frogs) == 1 {
				st.phase++
			}
			return true
		case addAIPhaseBean:
			if slot, _ := findBagItem(e, addAIExpItem); slot >= 0 {
				w.useAddExp(e, slot, w.game.Items[addAIExpItem], nil)
				w.recordAIProfile(e.aiActor, "新手", "使用新手豆（11倍经验1000小时）")
			}
			st.phase = addAIPhaseTrain
			st.initialDone = true
			return true
		}
	}
	if e.char.Level < transMinLevel {
		w.addAITrialTrain(e)
		return true
	}
	// 120 级：先加完点数；1~4 转去渔村精灵王转生，5 转 120 则结束脚本。
	if e.char.Points > 0 {
		w.distributeResidentPoints(e, e.char.Points, e.char.Level)
	}
	if e.char.Points > 0 {
		return true // 还有点数未分配，下个 tick 再试
	}
	if e.char.Trans >= transMax {
		if e.char.Level < MaxLevel {
			w.addAITrialTrain(e)
			return true
		}
		st.finished = true
		w.recordAIProfile(e.aiActor, "满级", fmt.Sprintf("5 转 Lv.%d，试验脚本完成", e.char.Level))
		return true
	}
	{
		if e.floor != fishingVillage || abs(e.x-70) > 4 || abs(e.y-66) > 4 {
			// 试验脚本直接回渔村找 70,66 的精灵王（本服与漆黑 20 楼相同的转生 NPC）
			w.placeOnFloor(e, fishingVillage, 70, 67, 0)
			return true
		}
		var npc *entity
		for _, actor := range w.floors[fishingVillage] {
			if actor.npc != nil && actor.npc.Function == "Transmigration" && !actor.hidden() {
				npc = actor
				break
			}
		}
		if npc != nil {
			before := map[*Pet]bool{}
			for _, pet := range e.pets.Pets {
				if pet != nil {
					before[pet] = true
				}
			}
			var oldRide *Pet
			if e.pets.Ride >= 0 && e.pets.Ride < PetSlots {
				oldRide = e.pets.Pets[e.pets.Ride]
			}
			if ok, reason := w.stepResidentRebirth(e, npc); ok {
				removed := 0
				for i, pet := range e.pets.Pets {
					if pet != nil && !before[pet] {
						w.removePet(e, i)
						removed++
					}
				}
				// 旧骑乘黑蛙在转生后等级太高骑不了，和转生赠送宠物一起清掉，给新的 1 级黑蛙腾位置。
				for i, pet := range e.pets.Pets {
					if pet != nil && pet == oldRide {
						w.removePet(e, i)
						removed++
						break
					}
				}
				st.postTrans = true
				st.postRidePet = nil
				w.recordAIProfile(e.aiActor, "转生", fmt.Sprintf("完成第 %d 转；清掉转生赠送/旧骑乘宠物 %d 只，准备下一轮", e.char.Trans, removed))
				w.addAITrialEnsurePostTrans(e)
				w.petsChanged(e)
				return true
			} else if reason != "" {
				w.recordAIProfile(e.aiActor, "转生等待", reason)
			}
		}
		return true
	}
}

// addAITrialBlackFrog 给模拟玩家补一只 1 级里昂蛙（用于转生后重新骑乘）。
func (w *World) addAITrialBlackFrog(e *entity) *Pet {
	bd := w.game.Battle
	if bd == nil {
		return nil
	}
	enemy := bd.Enemies[addAIStarterPet]
	if enemy == nil || bd.Temps[enemy.TempNo] == nil {
		return nil
	}
	fighter := battle.NewEnemy(battle.EnemySpec{Enemy: enemy, Temp: bd.Temps[enemy.TempNo], Level: 1}, battle.EnemySlot(0), bd.Skills, w.rnd)
	pet := petFromFighter(fighter, e.char.ID)
	pet.Owner = e.char.ID
	pet.VariableAI = battle.MaxVariableAI
	pet.HP = w.petMaxHP(pet)
	if w.addPet(e, pet) < 0 {
		return nil
	}
	return pet
}

// addAITrialEnsurePostTrans 转生后清完赠送宠物，补一只黑蛙重新骑上；失败则每个 tick 重试。
func (w *World) addAITrialEnsurePostTrans(e *entity) {
	st := e.aiActor.addai
	if st == nil || !st.postTrans {
		return
	}
	if e.pets.Ride >= 0 && e.pets.Ride < PetSlots && e.pets.Pets[e.pets.Ride] != nil {
		st.postTrans = false
		w.addAITrialEnsureBattlePet(e, e.pets.Ride)
		return
	}
	slot := -1
	if st.postRidePet != nil {
		for i, pet := range e.pets.Pets {
			if pet == st.postRidePet {
				slot = i
				break
			}
		}
	}
	if slot < 0 {
		st.postRidePet = w.addAITrialBlackFrog(e)
		for i, pet := range e.pets.Pets {
			if pet != nil && pet == st.postRidePet {
				slot = i
				break
			}
		}
	}
	if slot < 0 {
		return
	}
	if w.rideInfo(e, e.pets.Pets[slot]) != "ok" {
		return
	}
	w.setMountedPet(e, slot)
	st.postTrans = false
	w.addAITrialEnsureBattlePet(e, slot)
	w.recordAIProfile(e.aiActor, "转生后", "补一只黑蛙重新骑乘")
}

// addAITrialEnsureBattlePet 保证转生后仍有非骑乘的黑蛙作为战宠。
func (w *World) addAITrialEnsureBattlePet(e *entity, rideSlot int) {
	if e.pets.Battle >= 0 && e.pets.Battle < PetSlots && e.pets.Battle != rideSlot && e.pets.Pets[e.pets.Battle] != nil {
		e.pets.Standby &^= 1 << e.pets.Battle
		w.petsChanged(e)
		return
	}
	for i, pet := range e.pets.Pets {
		if i != rideSlot && pet != nil && pet.TempNo == addAIStarterTemp {
			e.pets.Battle = i
			e.pets.Standby &^= 1 << i
			w.petsChanged(e)
			return
		}
	}
	if pet := w.addAITrialBlackFrog(e); pet != nil {
		for i, got := range e.pets.Pets {
			if got == pet {
				e.pets.Battle = i
				e.pets.Standby &^= 1 << i
				w.petsChanged(e)
				return
			}
		}
	}
}

// addAITrialDestination 只能从「便捷传送」练级白名单（warpSpots 的 lv.*）里选点，按 game.html 的等级段切换。
func addAITrialDestination(level, trans int) string {
	switch {
	case level < 15:
		return "lv.keao" // 柯奥山小洞窟（1～15）
	case level < 25:
		return "lv.abu" // 阿布的洞窟地下 1 楼（15～20，安全练到 25）
	case level < 45:
		return "lv.haidi" // 奇努伊海底通路（25～45）
	case level < 55:
		return "lv.wubr1" // 五兄弟洞窟 1 楼入口（45～60）
	case level < 63:
		return "lv.caishi" // 吉鲁采石场（55～61）
	case level < 90:
		return "lv.fengcheng" // 亚伊欧城区（65～75，稳妥练到 90）
	case trans >= transMax && level >= 125:
		// 5 转 125 级后直接去波拉岛打 140 水雷龙，快速练到 140 再分流。
		return "lv.bola"
	case trans >= transMax && level >= transMinLevel:
		// 5 转 120～124：先在凯菈村北边（101～110 级怪）过渡到 125。
		return "lv.kaila100"
	default:
		return "lv.bola" // 五十年前的波拉岛（90～120）
	}
}

// addAITrialShouldEscape 控制波拉岛的避险逃跑：比人物高 10 级以上就逃；
// 但 5 转 125 级后要留下打 140 水雷龙，不能再触发逃跑。
func addAITrialShouldEscape(level, trans, maxEnemy int) bool {
	if trans >= transMax && level >= 125 {
		return false
	}
	return maxEnemy > level+10
}

// addAITrialBattleCommands 是试验模拟玩家的简单指令：人宠都攻击血量最少的敌人，不逃跑不捕捉。
func (w *World) addAITrialBattleCommands(e *entity) {
	ft := e.fight
	if ft == nil || ft.rescuePending {
		return
	}
	player := ft.b.F[ft.slot]
	target := -1
	for _, f := range ft.b.F {
		if f.Alive() && f.Enemy() && (target < 0 || f.HP < ft.b.F[target].HP) {
			target = f.Slot
		}
	}
	maxEnemy := 0
	for _, f := range ft.b.F {
		if f.Alive() && f.Enemy() && f.Level > maxEnemy {
			maxEnemy = f.Level
		}
	}
	if target < 0 {
		return
	}
	if e.floor == 500 && addAITrialShouldEscape(e.char.Level, e.char.Trans, maxEnemy) {
		// 五十年前的波拉岛混有 140 级怪；5 转 125 级前遇到比人物高 10 级以上的就逃跑，避免被压级；
		// 5 转 125 级后按用户要求留下打 140 水雷龙，不再逃跑。
		if player.Alive() && ft.cmd == nil {
			ft.cmd = &battle.Command{Kind: battle.Escape, Target: -1}
		}
		if pet := ft.b.F[ft.slot+5]; ft.pet >= 0 && pet.Alive() && ft.petCmd == nil {
			ft.petCmd = &battle.Command{Kind: battle.Guard, Target: -1}
		}
		return
	}
	if player.Alive() && ft.cmd == nil {
		ft.cmd = &battle.Command{Kind: battle.Attack, Target: target}
	}
	if pet := ft.b.F[ft.slot+5]; ft.pet >= 0 && pet.Alive() && ft.petCmd == nil {
		ft.petCmd = &battle.Command{Kind: battle.Attack, Target: target}
	}
}

// addAITrialTrain 是试验用的练级循环：按等级到攻略落点，满状态后自动遇敌；战斗由专用简单指令处理。
func (w *World) addAITrialTrain(e *entity) {
	if e.fight != nil {
		return
	}
	maxHP, maxMP := w.maxHPMP(e)
	if e.char.HP < maxHP {
		e.char.HP = maxHP
	}
	if e.char.MP == 0 || e.char.MP < maxMP {
		e.char.MP = maxMP
	}
	for _, pet := range e.pets.Pets {
		if pet == nil || pet.Egg != nil {
			continue
		}
		if mh := w.petMaxHP(pet); pet.HP < mh {
			pet.HP = mh
		}
	}
	spot, ok := warpSpots[addAITrialDestination(e.char.Level, e.char.Trans)]
	if !ok {
		return
	}
	floor, x, y := spot.floor, spot.x, spot.y
	area := w.game.Battle.AreaAt(floor, x, y)
	if area == nil {
		// 锚点本身不是遇敌格：在附近 8 格找一个可走的遇敌格。
		for r := 1; r <= 8 && area == nil; r++ {
			for dy := -r; dy <= r && area == nil; dy++ {
				for dx := -r; dx <= r && area == nil; dx++ {
					if max(abs(dx), abs(dy)) != r || !w.aiWalkable(floor, x+dx, y+dy) {
						continue
					}
					if a := w.game.Battle.AreaAt(floor, x+dx, y+dy); a != nil {
						x, y, area = x+dx, y+dy, a
					}
				}
			}
		}
	}
	if area == nil {
		return
	}
	here := w.game.Battle.AreaAt(e.floor, e.x, e.y)
	if e.floor != floor || here == nil || here.Index != area.Index {
		w.placeOnFloor(e, floor, x, y, 0)
		w.startResidentTrainingScatter(e, trainingTransportStop{floor: floor, x: x, y: y, encounter: area.Index})
		return
	}
	w.startWildBattle(e, area, wildEncounterGem)
	if e.fight == nil {
		w.startBattle(e, area)
	}
}
