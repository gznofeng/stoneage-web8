package world

import (
	"strings"
	"testing"
)

func TestProfessionReportIncludesPassiveGain(t *testing.T) {
	w, db, _ := setup(t)
	c, cl := besideNPC(t, w, db, "passivereport", transNPC(t, w))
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