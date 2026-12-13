package storage

import (
	"os"
	"path/filepath"
	"testing"

	"gopher-pet/internal/domain"
)

func TestConcurrentUpdates(t *testing.T) {
	s := JSON{Path: filepath.Join(t.TempDir(), "pet.json")}
	const writers = 12
	results := make(chan error, writers)
	for i := 0; i < writers; i++ {
		go func() { results <- s.Update(func(p *domain.Pet, _ bool) { p.XP++ }) }()
	}
	for i := 0; i < writers; i++ {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Update(func(p *domain.Pet, _ bool) {
		if p.XP != writers {
			t.Errorf("XP = %d", p.XP)
		}
	}); err != nil {
		t.Fatal(err)
	}
}

func TestMalformedSaveIsPreserved(t *testing.T) {
	s := JSON{Path: filepath.Join(t.TempDir(), "pet.json")}
	if err := os.WriteFile(s.Path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.Update(func(*domain.Pet, bool) { t.Fatal("unexpected write") }); err == nil {
		t.Fatal("expected invalid JSON error")
	}
	if data, err := os.ReadFile(s.Path); err != nil || string(data) != "{" {
		t.Fatal(string(data), err)
	}
}
