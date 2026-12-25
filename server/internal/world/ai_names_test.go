package world

import (
	"math/rand/v2"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestAINamesLookLikePlayers(t *testing.T) {
	g := aiNameGenerator{rng: rand.New(rand.NewPCG(1, 2)), used: map[string]bool{}}
	for i := 0; i < 200; i++ {
		name := g.next()
		if name == "" || strings.Contains(name, "AI") || strings.Contains(name, "模拟玩家") || utf8.RuneCountInString(name) > 8 {
			t.Fatalf("bad generated name %q", name)
		}
	}
	for _, tmpl := range aiActorTemplates {
		if strings.Contains(tmpl.name, "AI") || strings.Contains(tmpl.name, "模拟玩家") || tmpl.name != aiTemplateName(tmpl.key) {
			t.Errorf("bad template name %q for %s", tmpl.name, tmpl.key)
		}
	}
	if got := cleanAIResidentName("石芽·AI", "sprout"); got != "小仓鼠" {
		t.Errorf("legacy template name = %q", got)
	}
	if got := cleanAIResidentName("山风·AI", "reef"); got != "山风" {
		t.Errorf("legacy custom name = %q", got)
	}
	if got := cleanAIResidentName("模拟玩家3·AI", "reef"); got != aiTemplateName("reef") {
		t.Errorf("legacy simulated name = %q", got)
	}
}
