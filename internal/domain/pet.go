package domain

import "time"

type Pet struct {
	Recent  []Signals             `json:",omitempty"`
	Profile *Profile              `json:",omitempty"`
	Agents  map[string]AgentStats `json:",omitempty"`
	Role    Role
	Votes   map[Role]int
	Name    string
	XP      int
	Daily   map[string]int `json:",omitempty"`
	// Keep legacy fields when rewriting existing saves.
	Food, Energy int
	LastMealTick time.Time
	Treasures    [3]int
	Claimed      map[string]bool
}

func NewPet(now time.Time) Pet {
	return Pet{Name: "고순이", Food: 7, Energy: 8, LastMealTick: now}
}

const (
	XPPerLevel = 10
	MaxLevel   = 100
)

func (p Pet) Level() int {
	return min(MaxLevel, max(1, p.XP/XPPerLevel+1))
}
