package service

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"warehouse/internal/entities/item"
	"warehouse/internal/storage"
)

func (s *Service) CreateItem(userID uint64, i item.Item) (uint64, error) {
	const op = "internal.service.CreateItem"

	if i.Name == "" || i.Description == "" {
		return 0, fmt.Errorf(
			"%w: %s", ErrNotValidData, "empty string fields",
		)
	} else if i.Price < 0 {
		return 0, fmt.Errorf(
			"%w: %s", ErrNotValidData, "price can't be negative",
		)
	} else if userID < 1 {
		return 0, fmt.Errorf(
			"%w: %s", ErrNotValidData, "userID can't be negative",
		)
	}

	id, err := s.str.CreateItem(userID, i)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Service) Item(id uint64) (item.Item, error) {
	const op = "internal.service.Item"

	if id < 1 {
		return item.Item{}, fmt.Errorf(
			"%w: %s", ErrNotValidData, "id should be > 0",
		)
	}

	i, err := s.str.Item(id)
	if errors.Is(err, storage.ErrNotFound) {
		return i, ErrNotFound
	} else if err != nil {
		return i, fmt.Errorf("%s: %w", op, err)
	}

	return i, nil
}

func (s *Service) Items(page int) ([]item.Item, error) {
	const op = "internal.service.Items"

	if page < 1 {
		page = 1
	}

	offset := (page - 1) * s.ElemetsPerPage
	items, err := s.str.Items(offset, s.ElemetsPerPage)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return items, nil
}

func (s *Service) UpdateItem(userID uint64, i item.Item) error {
	const op = "internal.service.UpdateItem"

	if i.Name == "" || i.Description == "" {
		return fmt.Errorf(
			"%w: %s", ErrNotValidData, "empty string fields",
		)
	} else if i.Price < 0 {
		return fmt.Errorf(
			"%w: %s", ErrNotValidData, "price can't be negative",
		)
	} else if i.ID < 1 {
		return fmt.Errorf(
			"%w: %s", ErrNotValidData, "id should be > 0",
		)
	} else if userID < 1 {
		return fmt.Errorf(
			"%w: %s", ErrNotValidData, "user id should be > 0",
		)
	}

	err := s.str.UpdateItem(userID, i)
	if errors.Is(err, storage.ErrNotAffected) {
		return ErrNotAffected
	} else if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) DeleteItem(userID, id uint64) error {
	const op = "internal.service.DeleteItem"

	if id < 1 {
		return fmt.Errorf(
			"%w: %s", ErrNotValidData, "id should be > 0",
		)
	} else if userID < 1 {
		return fmt.Errorf(
			"%w: %s", ErrNotValidData, "user id should be > 0",
		)
	}

	err := s.str.DeleteItem(userID, id)
	if errors.Is(err, ErrNotAffected) {
		return ErrNotAffected
	} else if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) History(opts item.Opts, itemID uint64) ([]item.History, error) {
	const op = "internal.service.History"

	if itemID < 1 {
		return nil, fmt.Errorf("%w: %s", ErrNotValidData, "wrong item id")
	}

	history, err := s.str.History(opts, itemID)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return history, nil
}

func (s *Service) WriteHistory(to io.Writer, history []item.History) {
	const op = "internal.service.ExportHistory"

	writer := csv.NewWriter(to)
	defer func() {
		writer.Flush()
	}()

	writer.Write(
		[]string{
			"ID", "Operation", "Old Name", "Old Price", "Old Description",
			"User ID", "Changed at",
		},
	)
	for _, h := range history {
		writer.Write(
			[]string{
				strconv.FormatUint(h.ID, 10), h.Operation, h.Name,
				strconv.Itoa(h.Price), h.Description,
				strconv.FormatUint(h.UserID, 10), h.ChangeAt.String(),
			},
		)
	}
}
