package application

import (
	"testing"
	"time"

	"gopher-pet/internal/domain"
)

type memory struct{ pet domain.Pet }

func (m *memory) Load() (domain.Pet, error)                   { return m.pet, nil }
func (m *memory) Update(change func(*domain.Pet, bool)) error { change(&m.pet, false); return nil }

type activity struct{ commit domain.Commit }

func (a activity) Latest() domain.Commit { return a.commit }

func TestCommitEvolution(t *testing.T) {
	now := time.Unix(123, 0)
	store := &memory{pet: domain.NewPet(now)}
	store.pet.XP = 85
	g := Game{Store: store, Activity: activity{domain.Commit{Hash: "abc", Files: []string{"README.md"}}}, Now: func() time.Time { return now }}
	turn, err := g.Claim()
	if err != nil || !turn.Evolved || turn.Pet.Role != domain.Writer || turn.Pet.XP != 90 {
		t.Fatal(turn, err)
	}
	turn, err = g.Claim()
	if err != nil || turn.Evolved || turn.Outcome != domain.AlreadyClaimed || len(turn.Pet.Votes) != 0 || turn.Pet.XP != 90 {
		t.Fatal(turn, err)
	}
}
