package domain

import "time"

type Pet struct {
	Role             Role
	Votes            map[Role]int
	Name             string
	Food, Energy, XP int
	LastMealTick     time.Time
	Treasures        [3]int
	Claimed          map[string]bool
}

func NewPet(now time.Time) Pet {
	return Pet{Name: "고순이", Food: 7, Energy: 8, LastMealTick: now}
}

func (p *Pet) Tick(now time.Time) {
	const period = 3 * time.Hour
	if n := now.Sub(p.LastMealTick) / period; n > 0 {
		p.Food = max(0, p.Food-int(n))
		p.LastMealTick = p.LastMealTick.Add(n * period)
	}
}

const (
	XPPerLevel = 10
	MaxLevel   = 100
)

func (p Pet) Level() int {
	return min(MaxLevel, max(1, p.XP/XPPerLevel+1))
}
