package main

import (
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	p := Pet{XP: 85}
	p.record([]string{"ui/main.js", "main.go", "api_test.go", "go.sum"})
	if p.Votes[builder] != 1 || p.leader() != hybrid {
		t.Fatal(p)
	}
	p.record([]string{"tests/test_ui.py"})
	p.act("4", "a", 0)
	p.evolve(9)
	if p.Role != guardian || len(p.Votes) != 0 || !strings.Contains(p.portrait(), "<->") {
		t.Fatal(p)
	}
	p.record([]string{"README.md", "Dockerfile"})
	p.record([]string{".github/workflows/test.yml"})
	p.XP = 190
	p.evolve(19)
	if p.Role != pilot {
		t.Fatal(p)
	}
	p.XP = 290
	p.evolve(29)
	if p.Role != pilot {
		t.Fatal(p)
	}
	for i := 1; i <= 10; i++ {
		portraits := map[string]bool{}
		for r := range forms {
			p.Role = r
			p.XP = i*100 - 10
			portraits[p.portrait()] = true
		}
		if len(portraits) != 5 {
			t.Fatal(i)
		}
	}
}
