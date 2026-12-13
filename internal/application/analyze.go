package application

import (
	"context"
	"errors"

	"gopher-pet/internal/domain"
)

type ProfileAnalyzer interface {
	Analyze(context.Context, domain.Signals) (string, error)
}

func (g Game) Analyze(ctx context.Context, a ProfileAnalyzer) (domain.Profile, error) {
	p, err := g.Store.Load()
	if err != nil {
		return domain.Profile{}, err
	}
	signals := p.Evidence()
	samples := len(p.Recent)
	if samples == 0 {
		signals = g.Activity.Latest().Signals
		samples = 1
	}
	if len(signals) == 0 {
		return domain.Profile{}, errors.New("직업을 판단할 변경 단서가 부족합니다. 기존 진화를 유지합니다")
	}
	job, err := a.Analyze(ctx, signals)
	if err != nil {
		return domain.Profile{}, err
	}
	title, ok := domain.JobTitle(job, signals)
	if !ok {
		return domain.Profile{}, errors.New("분류 근거가 부족하여 기존 진화를 유지합니다")
	}
	profile := domain.Profile{Job: title, Level: p.Level(), Commits: samples}
	stale := false
	err = g.Store.Update(func(current *domain.Pet, fresh bool) {
		if current.Level()/10 != p.Level()/10 {
			stale = true
			return
		}
		if fresh {
			*current = domain.NewPet(g.Now())
		}
		current.Profile = &profile
	})
	if stale {
		return profile, errors.New("분석 중 진화 단계가 바뀌었습니다")
	}
	return profile, err
}
