package domain

import (
	"testing"
	"time"
)

func TestDailyProgress(t *testing.T) {
	now := time.Date(2026, 1, 1, 8, 0, 0, 0, time.Local)
	p := NewPet(now)
	for i, days := range []int{-7, -2, -1, 0, 0} {
		c := Commit{Hash: string(rune('a' + i)), Files: []string{"main.go"}}
		when := now.AddDate(0, 0, days)
		if p.Claim(c, when) != Rewarded || p.Claim(c, now) != AlreadyClaimed {
			t.Fatal(c)
		}
	}
	if p.Claim(Commit{Hash: "empty"}, now) != EmptyCommit || p.XP != 25 {
		t.Fatal(p)
	}
	if got := p.Progress(now); got != (Progress{Today: 2, Week: 4, Total: 5, Streak: 3}) {
		t.Fatal(got)
	}
	if p.Progress(now.AddDate(0, 0, 1)).Streak != 3 || p.Progress(now.AddDate(0, 0, 2)).Streak != 0 {
		t.Fatal("streak")
	}
}

func TestCommit(t *testing.T) {
	p := NewPet(time.Now())
	for _, head := range []string{"", "a", "b", "a"} {
		p.Claim(Commit{Hash: head, Files: []string{"main.go"}}, time.Now())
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
	p.Claim(Commit{Hash: "a", Files: []string{"api_test.go"}}, time.Now())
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
