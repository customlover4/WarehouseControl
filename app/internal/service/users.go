package service

import (
	"errors"
	"fmt"
	"strconv"
	"time"
	"warehouse/internal/entities/user"
	"warehouse/internal/storage"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

var (
	TokenExpirationTime = 3 * time.Hour
)

func (s *Service) CreateUser(u user.User) (uint64, error) {
	const op = "internal.service.CreateUser"

	if u.Username == "" || u.Password == "" || u.Email == "" {
		return 0, fmt.Errorf("%w: %s", ErrNotValidData, "empty fields")
	}
	if u.Role < user.RoleDefault || u.Role > user.RoleAdmin {
		return 0, fmt.Errorf("%w: %s", ErrNotValidData, "wrong role value")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(u.Password), bcrypt.DefaultCost,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	u.Password = string(hashedPassword)

	id, err := s.str.CreateUser(u)
	if errors.Is(err, storage.ErrNotUnique) {
		return 0, fmt.Errorf(
			"%w: %s", ErrNotUnique, "this username already in use",
		)
	} else if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Service) Login(u user.User) (string, error) {
	const op = "internal.service.Login"

	if u.Username == "" || u.Password == "" {
		return "", fmt.Errorf("%w: %s", ErrNotValidData, "empty fields")
	}

	dbU, err := s.str.UserByUsername(u.Username)
	if errors.Is(err, storage.ErrNotFound) {
		return "", fmt.Errorf(
			"%w: %s", ErrNotValidData, "wrong username or password",
		)
	} else if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	hashedPassword := []byte(dbU.Password)
	password := []byte(u.Password)

	err = bcrypt.CompareHashAndPassword(hashedPassword, password)
	if err != nil {
		return "", fmt.Errorf(
			"%w: %s", ErrNotValidData, "wrong username or password",
		)
	}

	claims := &jwt.RegisteredClaims{
		Subject: fmt.Sprintf(
			"%s,%s,%s", dbU.Username, strconv.Itoa(dbU.Role),
			strconv.FormatUint(dbU.ID, 10),
		),
		ExpiresAt: &jwt.NumericDate{
			Time: time.Now().Add(TokenExpirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.JWTSecret)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return "Bearer " + tokenString, nil
}

func (s *Service) UserByUsername(username string) (user.User, error) {
	const op = "internal.service.UserByUsername"

	u, err := s.str.UserByUsername(username)
	if errors.Is(err, storage.ErrNotFound) {
		return u, ErrNotFound
	} else if err != nil {
		return u, fmt.Errorf("%s: %w", op, err)
	}

	return u, nil
}
