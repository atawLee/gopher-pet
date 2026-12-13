package storage

import (
	"encoding/json"
	"errors"
	"os"
	"syscall"

	"gopher-pet/internal/atomicfile"
	"gopher-pet/internal/domain"
)

type JSON struct{ Path string }

func (s JSON) Update(change func(*domain.Pet, bool)) error {
	lock, err := os.OpenFile(s.Path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	var p domain.Pet
	data, err := os.ReadFile(s.Path)
	fresh := errors.Is(err, os.ErrNotExist)
	if !fresh {
		if err != nil {
			return err
		}
		if err = json.Unmarshal(data, &p); err != nil {
			return err
		}
	}
	change(&p, fresh)
	data, err = json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(s.Path, data, 0600)
}
