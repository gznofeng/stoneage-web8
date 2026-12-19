package world

import "sa/server/internal/data"

// 右下角「仓库」悬浮钮（OpenDepot）：打开道具仓库 / 宠物仓库的选择菜单，再进入存放 / 领取。
// 三个虚拟 NPC 不在任何地图上，只用来复用现有寄存窗口的 NPC 上下文（窗口回传需要 NPC 编号、
// 参数给费用与提示语）；ID 取 NPC 编号起点以下的保留值，不会和真实 NPC / 玩家冲突。
const (
	remoteDepotMenuID  = npcIDBase - 3
	remoteItemDepotID  = npcIDBase - 2
	remotePetDepotID   = npcIDBase - 1
	seqRemoteDepotMenu = 701
)

func (w *World) virtualDepotNPC(id int, p *entity) *entity {
	var e *entity
	switch id {
	case remoteDepotMenuID:
		e = &entity{id: id, kind: "npc", name: "仓库", npc: &data.NPC{Name: "仓库", Function: "RemoteDepot"}}
	case remoteItemDepotID:
		// cost:0 = 不收寄放费用（poolCost 读取参数 cost）
		e = &entity{id: id, kind: "npc", name: "道具仓库", npc: &data.NPC{Name: "道具仓库", Function: "PoolItemShop", Arg: "cost:0"}}
	case remotePetDepotID:
		e = &entity{id: id, kind: "npc", name: "宠物仓库", npc: &data.NPC{Name: "宠物仓库", Function: "PetShop", Arg: "pool_flg:1"}}
	default:
		return nil
	}
	if p != nil {
		e.floor, e.x, e.y = p.floor, p.x, p.y
	}
	return e
}

// petDepotPoolCost：宠物仓库寄放费；右下角随时仓库不收费用。
func (w *World) petDepotPoolCost(p, n *entity) int {
	if n != nil && n.id == remotePetDepotID {
		return 0
	}
	return petPoolCost(p)
}

// OpenDepot 是客户端 OpenDepot：右下角仓库按钮。
func (w *World) OpenDepot(charID int) {
	w.Do(func() {
		p := w.players[charID]
		if p == nil {
			return
		}
		if p.busy() {
			if p.fight != nil {
				w.sysMsg(p, "战斗中不能打开仓库。", colorYellow)
			} else {
				w.sysMsg(p, "现在不能打开仓库。", colorYellow)
			}
			return
		}
		if p.char.AccountID <= 0 || p.aiActor != nil {
			w.sysMsg(p, "这个角色不能使用仓库。", colorYellow)
			return
		}
		w.remoteDepotMenu(p)
	})
}

func (w *World) remoteDepotMenu(p *entity) {
	n := w.virtualDepotNPC(remoteDepotMenuID, p)
	w.sendWindow(p, n, "select", BtnCancel, seqRemoteDepotMenu,
		"3\n\n          仓库\n\n          ＜道具仓库＞\n          ＜宠物仓库＞")
}

func (w *World) remoteDepotReply(p, n *entity, win *npcWindow, button int, text string) {
	if win.seq != seqRemoteDepotMenu || button != 0 {
		return // 取消按钮（button 非 0）直接关窗
	}
	switch data.Atoi(text) {
	case 1:
		w.itemDepotMenu(p, w.virtualDepotNPC(remoteItemDepotID, p))
	case 2:
		w.openPetDepot(p, w.virtualDepotNPC(remotePetDepotID, p))
	}
}
