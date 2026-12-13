package domain

import "strings"

type Action int

const (
	Unknown Action = iota
	Refresh
	Rename
	Feed
	Dig
	Nap
	Claim
)

type Outcome int

const (
	Invalid Outcome = iota
	Welcome
	WelcomeBack
	Renamed
	InvalidName
	Full
	Fed
	Hungry
	Tired
	Pebble
	Clover
	Acorn
	Rested
	NoCommit
	AlreadyClaimed
	Rewarded
)

func (p *Pet) Rename(name string) Outcome {
	if name == "" || len([]rune(name)) > 12 || strings.ContainsAny(name, "\x1b\t\r") {
		return InvalidName
	}
	p.Name = name
	return Renamed
}

func (p *Pet) Feed() Outcome {
	if p.Food == 10 {
		return Full
	}
	p.Food = min(10, p.Food+4)
	return Fed
}

func (p *Pet) Nap() Outcome { p.Energy = 10; return Rested }

func (p *Pet) Dig(roll int) Outcome {
	if p.Food < 2 {
		return Hungry
	}
	if p.Energy < 3 {
		return Tired
	}
	p.Food -= 2
	p.Energy -= 3
	i := 0
	if roll >= 90 {
		i = 2
	} else if roll >= 60 {
		i = 1
	}
	p.Treasures[i]++
	p.XP += [...]int{2, 4, 8}[i]
	return [...]Outcome{Pebble, Clover, Acorn}[i]
}

type Commit struct {
	Hash  string
	Files []string
}

func (p *Pet) Claim(c Commit) Outcome {
	if c.Hash == "" {
		return NoCommit
	}
	if p.Claimed[c.Hash] {
		return AlreadyClaimed
	}
	if p.Level() < MaxLevel {
		p.record(c.Files)
	}
	if p.Claimed == nil {
		p.Claimed = make(map[string]bool)
	}
	p.Claimed[c.Hash] = true
	p.Food = 10
	p.XP += 5
	return Rewarded
}
