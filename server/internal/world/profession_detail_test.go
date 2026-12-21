package world

import (
	"strings"
	"testing"
)

func TestProfessionTreeDetailedDescription(t *testing.T) {
	w, db, _ := setupWithGame(t, professionTreeTestGame(t, testWorldGame(t)))
	c, _ := petOwner(t, w, db, "detail student", 80, 60)
	p := w.players[int(c.ID)]
	w.Do(func() {
		p.char.Profession = professionFighter
		p.char.ProfessionLevel = 1
		p.char.ProfessionSkills = `[{"ID":25,"Proficiency":1000}]`
	})
	res := w.professionTreeResponse(p, "")
	byID := map[int]string{}
	for _, s := range res.Skills {
		byID[s.ID] = s.Desc
	}
	learned := byID[25]
	if !strings.Contains(learned, "类型：被动") || !strings.Contains(learned, "当前效果") || !strings.Contains(learned, "物理回避") {
		t.Fatalf("learned passive detail = %q", learned)
	}
	unlearned := byID[22]
	if !strings.Contains(unlearned, "类型：主动技能") || !strings.Contains(unlearned, "MP消耗") || !strings.Contains(unlearned, "学习后从 Lv.1") {
		t.Fatalf("unlearned active detail = %q", unlearned)
	}
}