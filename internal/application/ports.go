package application

import "gopher-pet/internal/domain"

// PetRepository serializes each read-modify-write operation. New saves start
// with a zero Pet and fresh=true.
type PetRepository interface {
	Load() (domain.Pet, error)
	Update(change func(p *domain.Pet, fresh bool)) error
}

type ActivityCollector interface {
	Latest() domain.Commit
}

type Hooks interface {
	Configure(action string) error
}
