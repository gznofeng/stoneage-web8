package world

import (
	"strings"
	"testing"

	"sa/server/internal/data"
)

func TestProfessionReportIncludesPassiveGain(t *testing.T) {
	w, db, g := setup(t)
	c, cl := besideNPC(t, w, db, "passivereport", transNPC(t, w))
	if g.ProfessionSkills == nil { g.ProfessionSkills = map[int]data.ProfessionSkill{} }
	g.ProfessionSkills[28] = data.ProfessionSkill{ID: 28, Class: professionFighter, Name: "棍熟练度"}
	id := int(c.ID)
	w.Do(func() {
		p := w.players[id]
		p.char.Profession = professionFighter
		p.char.ProfessionSkills = `[{"ID":28,"Proficiency":1000}]`
		p.char.ProfessionLevel = 2
		p.professionBattle = map[int]*professionBattleStat{28: {Gain: 1}}
		w.reportProfessionBattle(p)
	})
	if got := fmtMsgs(cl.take()); !strings.Contains(got, "棍熟练度") || !strings.Contains(got, "熟练度 +1") {
		t.Fatalf("passive proficiency gain not reported: %q", got)
	}
}