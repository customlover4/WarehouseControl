package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"warehouse/internal/entities/user"
	"warehouse/pkg/errs"
)

func (p *Postgres) CreateUser(u user.User) (uint64, error) {
	const op = "internal.storage.postgres.CreateUser"

	q := fmt.Sprintf(
		`insert into %s (username, password, email, role) 
		values ($1, $2, $3, $4) returning id;`,
		UsersTable,
	)

	var id uint64
	err := p.conn.QueryRowContext(
		context.Background(), q, u.Username, u.Password, u.Email, u.Role,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (p *Postgres) UserByUsername(username string) (user.User, error) {
	const op = "internal.storage.postgres.UserByUsername"

	q := fmt.Sprintf("select * from %s where username = $1;", UsersTable)

	var u user.User

	err := p.conn.QueryRowContext(
		context.Background(), q, username,
	).Scan(&u.ID, &u.Username, &u.Password, &u.Role, &u.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return user.User{}, errs.ErrDBNotFound
	} else if err != nil {
		return user.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return u, nil
}

func (p *Postgres) User(id uint64) (user.User, error) {
	const op = "internal.storage.postgres.UserByUsername"

	q := fmt.Sprintf("select * from %s where id = $1;", UsersTable)

	var u user.User

	err := p.conn.QueryRowContext(
		context.Background(), q, id,
	).Scan(&u.ID, &u.Username, &u.Password, &u.Role, &u.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return user.User{}, errs.ErrDBNotFound
	} else if err != nil {
		return user.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return u, nil
}
