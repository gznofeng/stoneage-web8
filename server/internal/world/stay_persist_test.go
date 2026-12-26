package world

import (
	"context"
	"testing"
	"time"

	"sa/server/internal/data"
)

// 原地遇敌：开关变化立即落库；每 5 分钟定时落库；下线/关服落库；重新上线恢复。
func TestStayEncounterPersistsAndRestores(t *testing.T) {
	w, db, _ := setup(t)
	h := data.Hometowns[0]
	c := newChar(t, db, "stay-persist", h.Floor, h.X, h.Y)
	id := int(c.ID)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	read := func() string {
		v, err := db.GetKV(ctx, stayEncounterKey(id))
		if err != nil {
			return "ERR:" + err.Error()
		}
		return v
	}
	w.Enter(c, nopClient{})
	w.SetStayEncount(id, true)
	if got := read(); got != "1" {
		t.Fatalf("开启原地遇敌应立即保存 1，实际 %q", got)
	}
	var stayed bool
	w.Do(func() { stayed = w.players[id] != nil && w.players[id].stay })
	if !stayed {
		t.Fatal("开启后实体应处于原地遇敌")
	}
	// 模拟重启：下线 -> 再次上线应恢复为开启。
	<-w.Leave(id, nopClient{})
	w.Enter(c, nopClient{})
	w.Do(func() { stayed = w.players[id] != nil && w.players[id].stay })
	if !stayed {
		t.Fatal("重启/重新上线后应恢复原地遇敌开启状态")
	}
	// 每 5 分钟定时落库：把库里的值改坏，再跑一次定时持久化，应写回当前开启状态。
	if err := db.PutKV(ctx, stayEncounterKey(id), "0"); err != nil {
		t.Fatal(err)
	}
	w.Do(func() { w.persistStayEncounters() })
	if got := read(); got != "1" {
		t.Fatalf("定时持久化应写回当前开启状态 1，实际 %q", got)
	}
	// 关闭后再重启应保持关闭。
	w.SetStayEncount(id, false)
	if got := read(); got != "0" {
		t.Fatalf("关闭原地遇敌应立即保存 0，实际 %q", got)
	}
	<-w.Leave(id, nopClient{})
	w.Enter(c, nopClient{})
	w.Do(func() { stayed = w.players[id] != nil && w.players[id].stay })
	if stayed {
		t.Fatal("关闭原地遇敌后重新上线不应恢复为开启")
	}
}
