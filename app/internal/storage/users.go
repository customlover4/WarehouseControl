package storage

import (
	"errors"
	"fmt"
	"warehouse/internal/entities/user"
	"warehouse/pkg/errs"
)

func (s *Storage) CreateUser(u user.User) (uint64, error) {
	const op = "internal.storage.CreateUser"

	id, err := s.db.CreateUser(u)
	err = s.err(err)
	if errors.Is(err, ErrNotUnique) {
		return 0, ErrNotUnique
	} else if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) UserByUsername(username string) (user.User, error) {
	const op = "internal.storage.UserByUsername"

	u, err := s.db.UserByUsername(username)
	if errors.Is(err, errs.ErrDBNotFound) {
		return u, ErrNotFound
	} else if err != nil {
		return u, fmt.Errorf("%s: %w", op, err)
	}

	return u, nil
}
