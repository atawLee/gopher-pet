package domain

import (
	"testing"
	"time"
)

func TestHunger(t *testing.T) {
	now := time.Now()
	p := NewPet(now)
	p.Tick(now.Add(5 * time.Hour))
	p.Tick(now.Add(6 * time.Hour))
	if p.Food != 5 {
		t.Fatal(p)
	}
	p.Tick(now.Add(90 * time.Hour))
	p.Dig(99)
	if p.Food != 0 || p.XP != 0 {
		t.Fatal(p)
	}
	p.Feed()
	if p.Food != 4 {
		t.Fatal(p)
	}
}

func TestAdventure(t *testing.T) {
	p := NewPet(time.Now())
	p.Dig(90)
	p.Dig(0)
	p.Dig(60)
	if p.XP != 10 || p.Level() != 2 || p.Treasures != [3]int{1, 0, 1} {
		t.Fatal(p)
	}
	p.Nap()
	p.Dig(60)
	if p.XP != 14 || p.Energy != 7 {
		t.Fatal(p)
	}
}

func TestCommit(t *testing.T) {
	p := NewPet(time.Now())
	for _, head := range []string{"", "a", "b", "a"} {
		p.Claim(Commit{Hash: head})
	}
	if p.XP != 10 {
		t.Fatal(p)
	}
}

func TestRoutes(t *testing.T) {
	p := Pet{XP: 85}
	p.record([]string{"ui/main.js", "main.go", "api_test.go", "go.sum"})
	if p.Votes[Builder] != 1 || p.Leader() != Hybrid {
		t.Fatal(p)
	}
	p.record([]string{"tests/test_ui.py"})
	p.Claim(Commit{Hash: "a"})
	p.Evolve(9)
	if p.Role != Guardian || len(p.Votes) != 0 {
		t.Fatal(p)
	}
	p.record([]string{"README.md", "Dockerfile"})
	p.record([]string{".github/workflows/test.yml"})
	p.XP = 190
	p.Evolve(19)
	if p.Role != Pilot {
		t.Fatal(p)
	}
	p.XP = 290
	p.Evolve(29)
	if p.Role != Pilot {
		t.Fatal(p)
	}
}
