package data

import (
	"strings"
	"testing"
)

// 渔村积分兑换 NPC（61,67）：npcgen_pointex → PointEx，服务端 pointex.go 已实现对话。
func TestFishingVillagePointExNPC(t *testing.T) {
	npcs, err := LoadNPCs("../../../gamedata/npc")
	if err != nil {
		t.Fatal(err)
	}
	var px *NPC
	for i := range npcs {
		n := &npcs[i]
		if n.Floor == 2000 && n.Name == "积分兑换" {
			px = n
		}
	}
	if px == nil || px.Function != "PointEx" || px.X != 61 || px.Y != 67 || px.Sprite != 16018 {
		t.Fatalf("积分兑换 NPC：%+v", px)
	}
	if !strings.Contains(px.Arg, "npcgen_pointex") && px.Arg != "" {
		t.Logf("积分兑换参数：%q", px.Arg)
	}
	if Implemented["PointEx"] {
		// 8.0 的 Implemented 里 PointEx 走 world.go 的 Talk case，不需要列在 npcFunctions 之外的列表
	}
}
