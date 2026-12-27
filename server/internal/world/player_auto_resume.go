package world

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"sa/server/internal/battle"
)

func onlineStateKey(line, charID int) string {
	return fmt.Sprintf("player-online:%d:%d", line, charID)
}

// BeginShutdown 标记 World 正在关服：之后即使 WebSocket 断开触发 Leave，
// 也不要删除 player-online 标记，下一次启动才能自动恢复玩家在线。
func (w *World) BeginShutdown() {
	w.shuttingDown.Store(true)
}

func (w *World) saveOnlineState(e *entity) {
	if !isRealPlayer(e) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := w.db.PutKV(ctx, onlineStateKey(w.line, e.id), strconv.FormatInt(e.char.AccountID, 10)); err != nil {
		w.log.Warn("保存在线玩家状态失败", "char", e.name, "err", err)
	}
}

func (w *World) clearOnlineState(e *entity) {
	if !isRealPlayer(e) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := w.db.PutKV(ctx, onlineStateKey(w.line, e.id), "0"); err != nil {
		w.log.Warn("清除在线玩家状态失败", "char", e.name, "err", err)
	}
}

func (w *World) persistOnlinePlayers() {
	for _, e := range w.players {
		if isRealPlayer(e) {
			w.saveOnlineState(e)
		}
	}
}

// restoreOnlinePlayers 在启动时恢复重启前在线的真实玩家；客户端未重连前用 nopClient 保持在线，
// 真实玩家再次登录时 Enter 会顶掉这个无人会话并接管。
func (w *World) restoreOnlinePlayers() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	prefix := fmt.Sprintf("player-online:%d:", w.line)
	rows, err := w.db.KVWithPrefix(ctx, prefix)
	if err != nil {
		w.log.Warn("读取在线玩家恢复列表失败", "line", w.line, "err", err)
		return
	}
	for key, account := range rows {
		if account == "" || account == "0" {
			continue
		}
		charID, err := strconv.Atoi(strings.TrimPrefix(key, prefix))
		if err != nil || charID <= 0 {
			continue
		}
		accountID, err := strconv.ParseInt(account, 10, 64)
		if err != nil || accountID <= 0 {
			continue
		}
		c, err := w.db.GetCharacter(ctx, accountID, int64(charID))
		if err != nil || c.ID == 0 {
			continue
		}
		w.Enter(c, nopClient{})
		w.Do(func() {
			if e := w.players[charID]; e != nil && e.aiActor == nil {
				e.autoResume = true
			}
		})
	}
}

// tickAutoResumePlayers 为重启后自动在线、没有真实客户端的玩家自动下达战斗指令，
// 让原地遇敌能继续打下去；真实玩家重新登录后 Enter 会替换这个会话。
func (w *World) tickAutoResumePlayers() {
	for _, e := range w.players {
		if e.aiActor != nil || !e.autoResume || e.fight == nil {
			continue
		}
		w.autoResumeBattleCommands(e)
	}
}

func (w *World) autoResumeBattleCommands(e *entity) {
	ft := e.fight
	if ft == nil || ft.rescuePending {
		return
	}
	player := ft.b.F[ft.slot]
	if player == nil {
		return
	}
	target := -1
	for _, f := range ft.b.F {
		if f != nil && f.Alive() && f.Enemy() && (target < 0 || f.HP < ft.b.F[target].HP) {
			target = f.Slot
		}
	}
	if player.Alive() && ft.cmd == nil && target >= 0 {
		ft.cmd = &battle.Command{Kind: battle.Attack, Target: target}
	}
	if ft.pet >= 0 && target >= 0 {
		if pet := ft.b.F[ft.slot+5]; pet != nil && pet.Alive() && ft.petCmd == nil {
			ft.petCmd = &battle.Command{Kind: battle.Attack, Target: target}
		}
	}
	w.tryResolve(ft.room)
}
