package service

import (
	"errors"
	"warehouse/internal/entities/item"
	"warehouse/internal/entities/user"
)

type str interface {
	CreateUser(u user.User) (uint64, error)
	UserByUsername(username string) (user.User, error)
	User(id uint64) (user.User, error)

	CreateItem(userID uint64, i item.Item) (uint64, error)
	Item(id uint64) (item.Item, error)
	Items(offset, limit int) ([]item.Item, error)
	UpdateItem(userID uint64, i item.Item) error
	DeleteItem(userID, id uint64) error

	History(opts item.Opts, itemID uint64) ([]item.History, error)
}

var (
	ErrNotValidData = errors.New("not valid data")
	ErrNotUnique    = errors.New("not unique")
	ErrNotFound     = errors.New("err not found")
	ErrNotAffected  = errors.New("not affected")
	ErrConflict     = errors.New("conflict")
)

type Service struct {
	str

	JWTSecret      []byte
	ElemetsPerPage int
}

func New(str str, jwtSecret []byte) *Service {
	return &Service{
		str:            str,
		JWTSecret:      jwtSecret,
		ElemetsPerPage: 2,
	}
}

func (s *Service) Shutdown() {}
