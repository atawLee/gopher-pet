package application

import (
	"errors"
	"time"

	"gopher-pet/internal/domain"
)

type Game struct {
	OnEvolution func() error
	Store       PetRepository
	Activity    ActivityCollector
	Now         func() time.Time
}

type Turn struct {
	Pet             domain.Pet
	Outcome         domain.Outcome
	Evolved         bool
	AnalysisStarted bool
}

func (g Game) Status() (domain.Pet, domain.Progress, error) {
	p, err := g.Store.Load()
	return p, p.Progress(g.Now()), err
}

func (g Game) Claim() (Turn, error) {
	c := g.Activity.Latest()
	var result Turn
	err := g.Store.Update(func(p *domain.Pet, fresh bool) {
		now := g.Now()
		if fresh {
			*p = domain.NewPet(now)
		}
		before := p.Level()
		result.Outcome = p.Claim(c, now)
		result.Evolved = p.Evolve(before)
		result.Pet = *p
	})
	if err == nil && result.Evolved && g.OnEvolution != nil {
		result.AnalysisStarted = g.OnEvolution() == nil
	}
	return result, err
}

func (g Game) Rename(name string) error {
	candidate := domain.NewPet(g.Now())
	if !candidate.Rename(name) {
		return errors.New("이름은 1~12자로 입력하세요")
	}
	return g.Store.Update(func(p *domain.Pet, fresh bool) {
		if fresh {
			*p = candidate
		} else {
			p.Name = candidate.Name
		}
	})
}

func (g Game) RecordAgent(provider string, event domain.AgentActivity) error {
	return g.Store.Update(func(p *domain.Pet, fresh bool) {
		if fresh {
			*p = domain.NewPet(g.Now())
		}
		p.RecordAgent(provider, event)
	})
}
