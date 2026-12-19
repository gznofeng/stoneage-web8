package data

import (
	"strings"
	"testing"
)

// 8.0 服新增的两个渔村 NPC：黑暗精灵王（练魔法抗性，NPCEnemy 1690）与精灵王（转生，Transmigration）。
func TestFishingVillageCustomNPCs(t *testing.T) {
	npcs, err := LoadNPCs("../../../gamedata/npc")
	if err != nil {
		t.Fatal(err)
	}
	var dark, king *NPC
	for i := range npcs {
		n := &npcs[i]
		if n.Floor == 2000 && n.Name == "黑暗精灵王" {
			dark = n
		}
		if n.Floor == 2000 && n.Name == "精灵王" {
			king = n
		}
	}
	if dark == nil || dark.Function != "NPCEnemy" || dark.X != 70 || dark.Y != 73 || dark.Sprite != 100444 {
		t.Fatalf("黑暗精灵王：%+v", dark)
	}
	if got, _ := ArgField(dark.Arg, "enemyno"); got != "1690" {
		t.Fatalf("黑暗精灵王 enemyno = %q", got)
	}
	if king == nil || king.Function != "Transmigration" || king.X != 70 || king.Y != 66 || king.Sprite != 100444 {
		t.Fatalf("精灵王：%+v", king)
	}
	if !strings.Contains(king.Arg, "TENSEI") {
		t.Fatalf("精灵王参数没有 TENSEI 段：%q", king.Arg[:min(len(king.Arg), 60)])
	}
	game := loadReal(t)
	if game.Battle == nil || game.Battle.Enemies[1690] == nil || game.Battle.Temps[843] == nil {
		t.Fatal("缺敌人 1690 / 模板 843（黑暗精灵王）")
	}
	if game.Floors[2000] == nil {
		t.Fatal("缺 2000 层（渔村）")
	}
}
