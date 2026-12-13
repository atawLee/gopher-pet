package domain

import (
	"strings"
	"time"
	"unicode"
)

type Outcome int

const (
	NoCommit Outcome = iota
	EmptyCommit
	AlreadyClaimed
	Rewarded
	CommitXP = 5
)

func (p *Pet) Rename(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 12 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return false
	}
	p.Name = name
	return true
}

type Commit struct {
	Signals Signals
	Hash    string
	Files   []string
}

func (p *Pet) Claim(c Commit, now time.Time) Outcome {
	if c.Hash == "" {
		return NoCommit
	}
	if p.Claimed[c.Hash] {
		return AlreadyClaimed
	}
	if len(c.Files) == 0 {
		return EmptyCommit
	}
	if p.Level() < MaxLevel {
		p.record(c.Files)
	}
	if p.Claimed == nil {
		p.Claimed = make(map[string]bool)
	}
	if p.Daily == nil {
		p.Daily = make(map[string]int)
	}
	if c.Signals != nil {
		p.Remember(c.Signals)
	}
	p.Claimed[c.Hash] = true
	p.Daily[now.Format(time.DateOnly)]++
	p.XP += CommitXP
	return Rewarded
}

type Progress struct {
	Today, Week, Streak, Total int
}

func (p Pet) Progress(now time.Time) Progress {
	count := func(days int) int { return p.Daily[now.AddDate(0, 0, -days).Format(time.DateOnly)] }
	result := Progress{Today: count(0), Total: len(p.Claimed)}
	for i := 0; i < 7; i++ {
		result.Week += count(i)
	}
	start := 0
	if result.Today == 0 {
		start = 1
	}
	for i := start; count(i) > 0; i++ {
		result.Streak++
	}
	return result
}
