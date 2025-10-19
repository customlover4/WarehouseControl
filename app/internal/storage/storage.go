package storage

import (
	"errors"
	"warehouse/internal/entities/item"
	"warehouse/internal/entities/user"

	"github.com/lib/pq"
)

const (
	NotUniquePostgresCode = "23505"
)

var (
	ErrNotUnique   = errors.New("not unique")
	ErrNotFound    = errors.New("not found")
	ErrConflict    = errors.New("conflict")
	ErrNotAffected = errors.New("not affected")
)

type usersDB interface {
	CreateUser(u user.User) (uint64, error)
	UserByUsername(username string) (user.User, error)
	User(id uint64) (user.User, error)
}

type itemsDB interface {
	CreateItem(userID uint64, i item.Item) (uint64, error)
	Item(id uint64) (item.Item, error)
	Items(offset, limit int) ([]item.Item, error)
	UpdateItem(userID uint64, i item.Item) error
	DeleteItem(userID, id uint64) error

	History(opts item.Opts, itemID uint64) ([]item.History, error)
}

type db interface {
	usersDB
	itemsDB
	Shutdown()
}

type Storage struct {
	db
}

func New(db db) *Storage {
	return &Storage{
		db: db,
	}
}

func (s *Storage) Shutdown() {
	s.db.Shutdown()
}

func (s *Storage) err(err error) error {
	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case NotUniquePostgresCode:
			return ErrNotUnique
		}
	}

	return err
}
