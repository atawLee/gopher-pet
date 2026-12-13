package main

import (
	"testing"
	"time"
)

func TestHunger(t *testing.T) {
	now := time.Now()
	p := newPet(now)
	p.tick(now.Add(5 * time.Hour))
	p.tick(now.Add(6 * time.Hour))
	if p.Food != 5 {
		t.Fatal(p)
	}
	p.tick(now.Add(90 * time.Hour))
	p.act("2", "", 99)
	if p.Food != 0 || p.XP != 0 {
		t.Fatal(p)
	}
	p.act("1", "", 0)
	if p.Food != 4 {
		t.Fatal(p)
	}
}
func TestAdventure(t *testing.T) {
	p := newPet(time.Now())
	p.act("2", "", 90)
	p.act("2", "", 0)
	p.act("2", "", 60)
	if p.XP != 10 || p.stage() != "꼬마 탐험가" || p.Treasures != [3]int{1, 0, 1} {
		t.Fatal(p)
	}
	p.act("3", "", 0)
	p.act("2", "", 60)
	if p.XP != 14 || p.Energy != 7 {
		t.Fatal(p)
	}
}
func TestCommit(t *testing.T) {
	p := newPet(time.Now())
	for _, head := range []string{"", "a", "b", "a"} {
		p.act("4", head, 0)
	}
	if p.XP != 10 {
		t.Fatal(p)
	}
}
