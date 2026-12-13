package rendering

import (
	"strings"
	"testing"

	"gopher-pet/internal/domain"
)

func TestEvolution(t *testing.T) {
	seen := map[string]bool{}
	for xp := 0; xp <= 1100; xp++ {
		p := domain.Pet{XP: xp, Food: 7, Energy: 8}
		level := min(100, xp/10+1)
		if p.Level() != level || Stage(p) != outfits[level/10].name {
			t.Fatal(xp, Stage(p))
		}
		seen[Portrait(p)] = true
	}
	if len(seen) != 11 {
		t.Fatal(len(seen))
	}
}

func TestForms(t *testing.T) {
	p := domain.Pet{Role: domain.Guardian, XP: 90, Food: 10}
	if !strings.Contains(ActivePortrait(p, 1), "<^>") {
		t.Fatal(p)
	}
	for i := 1; i <= 10; i++ {
		portraits := map[string]bool{}
		for r := range forms {
			p.Role = r
			p.XP = i*100 - 10
			portraits[Portrait(p)] = true
		}
		if len(portraits) != 5 {
			t.Fatal(i)
		}
	}
}
