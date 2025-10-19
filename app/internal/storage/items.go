package storage

import (
	"errors"
	"fmt"
	"warehouse/internal/entities/item"
	"warehouse/pkg/errs"
)

func (s *Storage) CreateItem(userID uint64, i item.Item) (uint64, error) {
	const op = "internal.storage.CreateItem"

	id, err := s.db.CreateItem(userID, i)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) Item(id uint64) (item.Item, error) {
	const op = "internal.storage.Item"

	i, err := s.db.Item(id)
	if errors.Is(err, errs.ErrDBNotFound) {
		return i, ErrNotFound
	} else if err != nil {
		return i, fmt.Errorf("%s: %w", op, err)
	}

	return i, nil
}

func (s *Storage) Items(offset, limit int) ([]item.Item, error) {
	const op = "internal.storage.Items"

	items, err := s.db.Items(offset, limit)
	if errors.Is(err, errs.ErrDBNotFound) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return items, nil
}

func (s *Storage) UpdateItem(userID uint64, i item.Item) error {
	const op = "internal.storage.postgres.UpdateItem"

	err := s.db.UpdateItem(userID, i)
	if errors.Is(err, errs.ErrDBNotAffected) {
		return ErrNotAffected
	} else if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Storage) DeleteItem(userID, id uint64) error {
	const op = "internal.storage.postgres.DeleteItem"

	err := s.db.DeleteItem(userID, id)
	if errors.Is(err, errs.ErrDBNotAffected) {
		return ErrNotAffected
	} else if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Storage) History(opts item.Opts, itemID uint64) ([]item.History, error) {
	const op = "internal.storage.History"

	history, err := s.db.History(opts, itemID)
	if errors.Is(err, errs.ErrDBNotFound) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return history, nil
}
