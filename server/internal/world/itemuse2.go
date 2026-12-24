package world

import (
	"fmt"
	"strconv"
	"strings"

	"sa/server/internal/battle"
	"sa/server/internal/data"
)

// 第二批地图上的道具（item_event.c）：
//
//	ITEM_MysteriousGift   "N|敌人编号|…"：随机一种敌人变成宠物给你（同捕获）；宠物栏满了不用掉
//	ITEM_Refresh          地图上没有作用（"什麽也没发生。"），整叠用掉
//	ITEM_Luck             凶 / 一般 / 小吉 / 中吉 / 大吉 → 运气 1..5
//	ITEM_Gold             加石币（超过上限的没了）；ITEM_AddFame 加声望
//	ITEM_useSkup          可分配点数 +1
//	ITEM_useNoenemy       驱魔：约 6 分钟不遇敌；ITEM_useEncounter 诱魔：原地每隔几秒遇敌，走动或传送就停
//	ITEM_useDeathcounter  奇怪的石头 / 恶魔宝石：原地遇敌（石头只在参数的楼层有效，宝石有次数）
//	ITEM_useMaxRedSocks / New  圣诞袜：随机给一样礼物
//	ITEM_changePetOwner   只解除宠物的改名锁
// 乌力化（PETSKILL_BecomePig）的地图部分也在这里：characters.pig 是剩下的秒数。

// pigSprite 是乌力的形象（CHAR_BECOMEPIG_BBI 的预设）。
const pigSprite = 100250

func (w *World) useItem2(e *entity, slot int, def *data.ItemDef, pet *Pet) {
	switch def.UseFunc {
	case "ITEM_MysteriousGift":
		w.mysteriousGift(e, slot, def)
	case "ITEM_Refresh":
		w.sysMsg(e, "什麽也没发生。", colorWhite)
		e.inv[slot] = nil // 原版地图上也把整叠用掉
		w.itemsChanged(e)
	case "ITEM_Luck":
		w.useLuck(e, slot, def)
	case "ITEM_Gold":
		n := data.Atoi(def.Argument)
		// ITEM_Gold consumes one even at the limit. Only the amount that
		// fits is credited, unlike CHAR_AddGold's bank overflow for boxes.
		room := maxGold(e.char.Trans) - e.char.Gold
		if room < 0 || n <= 0 {
			w.sysMsg(e, "当前无法领取石币，道具未消耗。", colorYellow)
			return
		}
		gain := min(room, n)
		e.char.Gold += gain
		if gain < n {
			w.sysMsg(e, fmt.Sprintf("已达石币携带上限，实际到账%dS，超出%dS作废。已消耗一件。", gain, n-gain), colorYellow)
		} else {
			w.sysMsg(e, fmt.Sprintf("你的石币增加%dS", gain), colorYellow)
		}
		w.useUp(e, slot)
		w.itemsChanged(e)
	case "ITEM_AddFame":
		n, old := data.Atoi(def.Argument), e.char.Fame
		w.earnFame(e, n*100)
		w.sysMsg(e, fmt.Sprintf("声望点数提升%d,目前你的声望是%d!", n, old/100+n), colorYellow)
		w.useUp(e, slot)
		w.itemsChanged(e)
	case "ITEM_useSkup":
		if addCharStatPoints(&e.char, 1) == 0 { // 超过人物属性点上限 605 时不再增加、不消耗
			w.sysMsg(e, fmt.Sprintf("属性点已达上限%d点。", maxCharStatPoints), colorWhite)
			return
		}
		w.sysMsg(e, "你感受到自己的能力被提升了。", colorWhite)
		w.useUp(e, slot)
		w.itemsChanged(e)
	case "ITEM_useNoenemy":
		e.noenemy = 6 // setNoenemy：重设为 6（每分钟减一），不累加
		w.sysMsg(e, "你感受到周边的杀气消失了。", colorWhite)
		w.useUp(e, slot)
		w.itemsChanged(e)
	case "ITEM_randEnemyEquipOne":
		w.useRandEnemyOne(e, slot, def)
	case "ITEM_useEncounter":
		w.startStayEncounter(e)
		w.sysMsg(e, "你感受到周边突然充满杀气！", colorYellow)
		w.useUp(e, slot)
		w.itemsChanged(e)
	case "ITEM_useDeathcounter":
		w.deathCounter(e, slot, def)
	case "ITEM_useMaxRedSocks":
		w.redSocks(e, slot, def)
	case "ITEM_useMaxRedSocksNew":
		w.redSocksNew(e, slot, def)
	case "ITEM_useFrogPetBox":
		w.frogPetBox(e, slot, def)
	case "ITEM_NewbieGiftBox":
		w.newbieGiftBox(e, slot)
	case "ITEM_usePetBox": // 额外新功能（MM宝箱）：用掉后得到一只敌人等级范围内的宠物（argument: 敌人编号）
		w.petBox(e, slot, def)
	case "ITEM_PointReset": // 额外新功能（洗点石）：等级不清零，已分配的四项点数全部收回重新加
		w.pointReset(e, slot)
	case "ITEM_useRenameItem":
		w.renameList(e, slot, 0) // 先不用掉，改名成功才扣次数
	case "ITEM_WaterWordStatus":
		w.useWaterBreath(e, slot, def)
	case "ITEM_changePetOwner":
		w.usePetPen(e, slot, pet)
	}
}

// tickPig 是 CONNECT_SysEvent_Loop 的乌力化计时：不在战斗中每 10 秒减 1 并报时；每 60 秒（战斗中也算）减 10，
// 到 0 以下时（不在战斗中）变回来："乌力化失效了。"。
func (w *World) tickPig(e *entity, minute bool) {
	c := &e.char
	if c.Pig <= 0 {
		return
	}
	if !minute {
		if e.fight == nil {
			c.Pig--
			w.sysMsg(e, fmt.Sprintf("乌力时间:%d秒", c.Pig), colorWhite)
		}
		return
	}
	if c.Pig-1 <= 0 {
		c.Pig = 0
		if e.fight == nil {
			c.Pig = -1
			w.updateSprite(e)
			w.sysMsg(e, "乌力化失效了。", colorWhite)
			w.saveProgress(e)
		}
		return
	}
	c.Pig -= 10
}

// Validate the full pool before drawing. Keep repeated IDs as separate tickets.
func (w *World) petBoxEnemies(def *data.ItemDef) []*data.Enemy {
	if def == nil || def.UseFunc != "ITEM_MysteriousGift" || def.Field == 1 || w.game.Battle == nil {
		return nil
	}
	parts := strings.Split(def.Argument, "|")
	n, err := strconv.Atoi(parts[0])
	count := min(n, 20)
	if err != nil || count <= 0 || len(parts) <= count {
		return nil
	}
	enemies := make([]*data.Enemy, 0, count)
	for _, id := range parts[1 : count+1] {
		num, err := strconv.Atoi(id)
		if err != nil || num <= 0 {
			return nil
		}
		enemy := w.game.Battle.Enemies[num]
		if enemy == nil || w.game.Battle.Temps[enemy.TempNo] == nil || enemy.LvMin > enemy.LvMax {
			return nil
		}
		enemies = append(enemies, enemy)
	}
	return enemies
}

func (w *World) mysteriousGift(e *entity, slot int, def *data.ItemDef) {
	enemies := w.petBoxEnemies(def)
	if len(enemies) == 0 {
		w.sysMsg(e, "宠物礼物内容无法确认，未消耗。", colorYellow)
		return
	}
	if e.pets.free() < 0 {
		w.sysMsg(e, "宠物已满！！", colorYellow)
		return
	}
	pet := w.petFromEnemy(enemies[w.rnd.IntN(len(enemies))])
	pet.bindMarefiaOwner(e.char.ID)
	w.addPet(e, pet)
	w.recordAIProfile(e.aiActor, "道具领宠", "使用 "+def.Name+" 获得 "+pet.Name)
	w.sysMsg(e, "拿到"+pet.Name, colorYellow)
	w.useUp(e, slot)
	w.feedChanged(e)
}

func (w *World) useLuck(e *entity, slot int, def *data.ItemDef) {
	names := []string{"凶", "一般", "小吉", "中吉", "大吉"}
	i := 0 // 原版找不到时越界成 6，这里当作凶
	for k, s := range names {
		if strings.Contains(def.Argument, s) {
			i = k
			break
		}
	}
	e.char.Luck = i + 1
	w.sysMsg(e, "你现在的运气为"+names[i], colorYellow)
	w.useUp(e, slot)
	w.itemsChanged(e)
}

// deathCounter 是 ITEM_UseDeathCounter：奇怪的石头（参数是楼层）只在那些楼层原地遇敌；恶魔宝石（没有参数）有次数（damagebreak）。
func (w *World) deathCounter(e *entity, slot int, def *data.ItemDef) {
	it := e.inv[slot]
	spend := func(gone string) {
		if def.Uses == -1 || def.Uses-it.Used-1 < 1 {
			if gone != "" {
				w.sysMsg(e, gone, colorYellow)
			}
			w.useUp(e, slot)
		} else {
			it.Used++
		}
		w.itemsChanged(e)
	}
	if def.Argument != "" {
		spend(def.Name + "消失了。")
		if !deathCounterActivatesOnFloor(def, e.floor) {
			w.sysMsg(e, "没有发生任何事情！", colorYellow)
			return
		}
		w.startStayEncounter(e)
		w.sysMsg(e, "你身边笼罩阴暗气息！", colorYellow)
		return
	}
	if def.Uses == -1 {
		spend("")
		return
	}
	spend("道具 " + def.Name + "消失了。")
	w.startStayEncounter(e)
	w.sysMsg(e, "你感受到周边突然充满杀气！", colorYellow)
}

func deathCounterActivatesOnFloor(def *data.ItemDef, floor int) bool {
	if def.Argument == "" {
		return def.Uses != -1
	}
	for _, allowed := range strings.Split(def.Argument, "|") {
		if data.Atoi(allowed) == floor {
			return true
		}
	}
	return false
}

// redSocks 是 ITEM_useMaxRedSocks：参数是可以用的那一天（unix 时间，可用 24 小时），期间内随机给一样礼物。
func (w *World) redSocks(e *entity, slot int, def *data.ItemDef) {
	start := int64(data.Atoi(def.Argument))
	now := w.now().Unix()
	switch {
	case now < start:
		d := start - now
		w.sysMsg(e, fmt.Sprintf("%s还差%d天%d小时%d分%d秒才可使用!", def.Name, d/86400, d%86400/3600, d%3600/60, d%60), colorYellow)
		return
	case now > start+86400:
		w.sysMsg(e, def.Name+"使用期限已过!", colorYellow)
		return
	}
	present := []int{13061, 13062, 13063, 13064, 13088, 13089, 13090, 13091, 14756, 17256, 13092, 19692, 20594}
	r, k := w.rnd.IntN(100), w.rnd.IntN(8)
	switch {
	case r > 70:
		k = 10 + w.rnd.IntN(3)
	case r > 60:
		k = 8 + w.rnd.IntN(2)
	}
	e.inv[slot] = nil
	w.giveGift(e, present[k])
}

// ITEM_useMaxRedSocksNew consumes the whole slot. Validate every entry
// before drawing so a missing definition cannot eat the box or change odds.
func (w *World) redSocksNew(e *entity, slot int, def *data.ItemDef) {
	rewards, ok := w.boxRewards(def.Argument, 20, false)
	if !ok {
		w.sysMsg(e, "礼包内容无法确认，未消耗。", colorYellow)
		return
	}
	reward := rewards[w.rnd.IntN(len(rewards))]
	next := *e.inv
	next[slot] = nil
	if w.addItem(&next, w.newItem(reward)) < 0 {
		w.sysMsg(e, "礼物置放栏位错误，未消耗。", colorWhite)
		return
	}
	*e.inv = next
	w.sysMsg(e, "拿到"+reward.Name, colorYellow)
	w.itemsChanged(e)
}

// frogPetBox 是 ITEM_useFrogPetBox（里昂蛙/黑蛙骑宠宝箱）：argument 是"敌人编号[|证书道具ID]"，
// 用掉后得到一只 1 级宠物和一张骑宠证（argument 只写敌人编号时给里昂蛙骑宠证 32806，RIDE_PET25；
// 写两个参数时给第二参数指定的证书；写 0 不给证书）。放不下时宠物与道具都不生成、宝箱不用掉。
func (w *World) frogPetBox(e *entity, slot int, def *data.ItemDef) {
	arg := strings.Split(def.Argument, "|")
	en := w.game.Battle.Enemies[data.Atoi(arg[0])]
	if en == nil || w.game.Battle.Temps[en.TempNo] == nil {
		w.sysMsg(e, "宝箱坏了，什么也没有。", colorWhite)
		return
	}
	certID := 32806
	if len(arg) > 1 {
		certID = data.Atoi(arg[1])
	}
	var cert *data.ItemDef
	if certID > 0 {
		cert = w.game.Items[certID]
		if cert == nil {
			w.sysMsg(e, "宝箱坏了，什么也没有。", colorWhite)
			return
		}
	}
	free := -1
	needFree := 1
	if cert != nil {
		needFree = 2
	}
	for i := data.EquipSlots; i < data.ItemSlots; i++ {
		if e.inv[i] == nil {
			needFree--
			if needFree == 0 {
				free = i
				break
			}
		}
	}
	if free < 0 {
		w.sysMsg(e, "道具栏的空位不够！", colorYellow)
		return
	}
	pet := w.petFromEnemy(en)
	pet.Owner = e.char.ID
	pet.VariableAI = battle.MaxVariableAI // 宝箱开的宠直接忠诚满 100
	if t := w.game.Battle.Temps[en.TempNo]; t != nil {
		grow := float64(en.LvMin-1)*float64(t.LvUpPoint) + float64(t.InitNum)
		copy(pet.Alloc[:], t.Base[:])
		pet.Vital = int(grow * float64(pet.Alloc[0]))
		pet.Str = int(grow * float64(pet.Alloc[1]))
		pet.Tgh = int(grow * float64(pet.Alloc[2]))
		pet.Dex = int(grow * float64(pet.Alloc[3]))
		pet.Born = &[4]int{pet.Vital, pet.Str, pet.Tgh, pet.Dex}
		pet.HP = w.petMaxHP(pet)
	}
	if w.addPet(e, pet) < 0 {
		w.sysMsg(e, "宠物栏的空位不够！", colorYellow)
		return
	}
	w.useUp(e, slot)
	msg := fmt.Sprintf("获得一只%s（Lv%d）！", pet.Name, pet.Level)
	if cert != nil {
		e.inv[free] = w.newItem(cert)
		msg = fmt.Sprintf("获得一只%s（Lv%d）和【%s】！", pet.Name, pet.Level, cert.Name)
	}
	w.itemsChanged(e)
	w.petsChanged(e)
	w.sysMsg(e, msg, colorYellow)
}

// petBox 是 ITEM_usePetBox（额外新功能，MM宝箱）：argument 是敌人编号，用掉后得到一只
// 该敌人等级范围内的宠物（宠物栏满了不用掉）。开出来的宠物是最极品的三维成长：ALLOCPOINT 照
// ENEMY_createEnemy 的满随机（每项 +2、再全给 +10），档次拉到最高档 5（petLevelUp 的 5.5..6.0 倍率）。
// 宝箱照 ITEM_useMaxRedSocksNew 的整叠先扣。
func (w *World) petBox(e *entity, slot int, def *data.ItemDef) {
	en := w.game.Battle.Enemies[data.Atoi(strings.Split(def.Argument, "|")[0])]
	if en == nil || w.game.Battle.Temps[en.TempNo] == nil {
		w.sysMsg(e, "宝箱坏了，什么也没有。", colorWhite)
		return
	}
	pet := w.petFromEnemy(en)
	pet.Owner = e.char.ID // 宝箱开出来的 MM 要记到开箱人名下：宠物转生查 Owner（transTalk 的"并不是你的啊"）
	pet.LimitLevel = 79   // 同原私服：MM 宝箱开出的 1 级 MM 上限直接 79，不用带去看风景逐段抬上限
	// 最极品：ALLOCPOINT 照满随机的上限重算（原版每项 ±2、再随机 +10；这里全取 +2、10 点按 3/3/2/2 分），
	// 初始三维按同样的满配 grow 重算，档次最高档 5（petLevelUp 用 5.5..6.0 倍率）
	base := w.game.Battle.Temps[en.TempNo].Base
	grow := float64(en.LvMin-1)*float64(w.game.Battle.Temps[en.TempNo].LvUpPoint) + float64(w.game.Battle.Temps[en.TempNo].InitNum)
	for i, add := range []int{3, 3, 2, 2} {
		pet.Alloc[i] = base[i] + 2 + add
	}
	pet.Vital, pet.Str, pet.Tgh, pet.Dex = int(grow*float64(pet.Alloc[0])), int(grow*float64(pet.Alloc[1])), int(grow*float64(pet.Alloc[2])), int(grow*float64(pet.Alloc[3]))
	pet.Born = &[4]int{pet.Vital, pet.Str, pet.Tgh, pet.Dex}
	pet.Rank = 5
	pet.HP = w.petMaxHP(pet)
	if w.addPet(e, pet) < 0 {
		w.sysMsg(e, "宠物栏的空位不够！", colorYellow)
		return
	}
	w.useUp(e, slot)
	w.petsChanged(e)
	w.itemsChanged(e) // 宝箱已用掉：道具栏要发给客户端并存档（漏了的话客户端还看到箱子）
	w.sysMsg(e, fmt.Sprintf("从宝箱里跳出了一只%s（Lv%d，极品成长）！", pet.Name, pet.Level), colorYellow)
}

// pointReset 是洗点石（ITEM_PointReset，额外新功能）：等级与转生不变，把已分配到体力 / 腕力 / 耐力 / 敏捷的
// 点数全部收回（加回 c.Points），玩家重新加。转生的基础值也一并收回（转生次数多的收回得多），HP 记 -1 按
// 新点数重算。战斗 / 交易中不用掉。
func (w *World) pointReset(e *entity, slot int) {
	if e.fight != nil {
		w.sysMsg(e, "战斗中不能使用。", colorYellow)
		return
	}
	if e.trade != nil || e.stall != nil || e.buying != nil {
		w.sysMsg(e, "交易中不能使用。", colorYellow)
		return
	}
	c := &e.char
	total := c.Vital + c.Str + c.Tgh + c.Dex
	c.Points += total
	c.Vital, c.Str, c.Tgh, c.Dex = 0, 0, 0, 0
	c.HP = -1 // 满血并按新点数重算（与转生 / 五转石头一致）
	w.sysMsg(e, fmt.Sprintf("洗点成功！收回%d点可分配点数，等级与转生次数不变，请重新加点。", total), colorYellow)
	w.useUp(e, slot)
	w.sendStatus(e)
	w.itemsChanged(e)
}

// newbieGiftBoxContents 是新手套装礼包（ITEM_NewbieGiftBox）开出的道具：新手套装七件
// （兜 / 铠 / 棍棒 / 盾 / 腰带 / 鞋 / 手套，ITEM_suitEquip 套装）加新手回复药 5 瓶。
var newbieGiftBoxContents = []int{2997, 2994, 2998, 2999, 2995, 2996, 2993, 20628, 20628, 20628, 20628, 20628}

// newbieGiftBox 打开新手套装礼包：道具栏要放得下全部内容才打开，一件不动。
func (w *World) newbieGiftBox(e *entity, slot int) {
	free := 0
	for i := data.EquipSlots; i < data.ItemSlots; i++ {
		if e.inv[i] == nil {
			free++
		}
	}
	need := len(newbieGiftBoxContents) - 1
	if free < need {
		w.sysMsg(e, fmt.Sprintf("道具栏空位不够%d格，请清理后再打开。", need), colorYellow)
		return
	}
	e.inv[slot] = nil
	for _, id := range newbieGiftBoxContents {
		if gd := w.game.Items[id]; gd != nil {
			w.addItem(e.inv, w.newItem(gd))
		}
	}
	w.itemsChanged(e)
	w.sysMsg(e, "打开了新手套装礼包，获得新手装备一套与新手回复药×5！", colorYellow)
}

// giveGift：礼物（ITEM_makeItemAndRegist + CHAR_addItemSpecificItemIndex）；放不下时袜子照样没了。
func (w *World) giveGift(e *entity, id int) {
	gd := w.game.Items[id]
	switch {
	case gd == nil:
		w.sysMsg(e, "礼物无效!", colorWhite)
	case w.addItem(e.inv, w.newItem(gd)) < 0:
		w.sysMsg(e, "礼物置放栏位错误!", colorWhite)
	default:
		w.sysMsg(e, "拿到"+gd.Name, colorYellow)
	}
	w.itemsChanged(e)
}
