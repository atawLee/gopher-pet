package application

import (
	"context"
	"testing"
	"time"

	"gopher-pet/internal/domain"
)

type fakeAnalyzer string

func (a fakeAnalyzer) Analyze(context.Context, domain.Signals) (string, error) { return string(a), nil }

func TestEvolutionAnalysis(t *testing.T) {
	store := &memory{pet: domain.Pet{XP: 85}}
	calls := 0
	g := Game{Store: store, Now: time.Now, Activity: activity{domain.Commit{Hash: "abc", Files: []string{"main.ts"}, Signals: domain.Signals{"server_api": 1}}}, OnEvolution: func() error { calls++; return nil }}
	for i := 0; i < 2; i++ {
		if _, err := g.Claim(); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 || store.pet.XP != 90 {
		t.Fatal(calls, store.pet)
	}
	if _, err := g.Analyze(context.Background(), fakeAnalyzer("backend")); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Analyze(context.Background(), fakeAnalyzer("frontend")); err == nil || store.pet.Profile.Job != "백엔드 엔지니어" {
		t.Fatal(err, store.pet)
	}
	store.pet.Remember(domain.Signals{"react_vue_ui": 1})
	if _, err := g.Analyze(context.Background(), fakeAnalyzer("fullstack")); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		store.pet.Remember(domain.Signals{"browser": 1})
	}
	if len(store.pet.Recent) != 20 || store.pet.Evidence()["server_api"] != 0 {
		t.Fatal(store.pet.Recent)
	}
}
