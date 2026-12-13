package application

import (
	"time"

	"gopher-pet/internal/domain"
)

type Game struct {
	Store    PetRepository
	Activity ActivityCollector
	Now      func() time.Time
	Roll     func() int
}

type Turn struct {
	Pet     domain.Pet
	Outcome domain.Outcome
	Evolved bool
}

func (g Game) Play(action domain.Action, name string) (Turn, error) {
	var commit domain.Commit
	if action == domain.Claim {
		// Git I/O must finish before we acquire the save lock.
		commit = g.Activity.Latest()
	}
	var result Turn
	err := g.Store.Update(func(p *domain.Pet, fresh bool) {
		now := g.Now()
		if fresh {
			*p = domain.NewPet(now)
		}
		p.Tick(now)
		before := p.Level()
		switch action {
		case domain.Refresh:
			result.Outcome = domain.WelcomeBack
			if fresh {
				result.Outcome = domain.Welcome
			}
		case domain.Rename:
			result.Outcome = p.Rename(name)
		case domain.Feed:
			result.Outcome = p.Feed()
		case domain.Dig:
			result.Outcome = p.Dig(g.Roll())
		case domain.Nap:
			result.Outcome = p.Nap()
		case domain.Claim:
			result.Outcome = p.Claim(commit)
		default:
			result.Outcome = domain.Invalid
		}
		result.Evolved = p.Evolve(before)
		result.Pet = *p
	})
	return result, err
}
