package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"warehouse/internal/entities/item"
	"warehouse/pkg/errs"
)

func (p *Postgres) CreateItem(userID uint64, i item.Item) (uint64, error) {
	const op = "internal.storage.postgres.CreateItem"

	tx, err := p.conn.Master.Begin()
	if err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	_, err = tx.ExecContext(
		context.Background(), fmt.Sprintf(
			"SET LOCAL myapp.user_id = %d;", userID,
		),
	)
	if err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	q := fmt.Sprintf(
		`insert into %s (name, price, description) 
		values ($1, $2, $3) returning id;`, ItemsTable,
	)

	var id uint64
	err = tx.QueryRowContext(
		context.Background(), q, i.Name, i.Price, i.Description,
	).Scan(&id)
	if err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (p *Postgres) Item(id uint64) (item.Item, error) {
	const op = "internal.storage.postgres.Item"

	q := fmt.Sprintf("select * from %s where id = $1;", ItemsTable)

	var i item.Item
	err := p.conn.QueryRowContext(context.Background(), q, id).
		Scan(&i.ID, &i.Name, &i.Price, &i.Description)
	if errors.Is(err, sql.ErrNoRows) {
		return i, errs.ErrDBNotFound
	} else if err != nil {
		return i, fmt.Errorf("%s: %w", op, err)
	}

	return i, nil
}

func (p *Postgres) Items(offset, limit int) ([]item.Item, error) {
	const op = "internal.storage.postgres.Items"

	q := fmt.Sprintf(
		"select * from %s order by id offset %d limit %d", ItemsTable, offset, limit,
	)

	var res []item.Item
	rows, err := p.conn.QueryContext(context.Background(), q)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		_ = rows.Close()
	}()

	for rows.Next() {
		var tmp item.Item
		err := rows.Scan(&tmp.ID, &tmp.Name, &tmp.Price, &tmp.Description)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrDBNotFound
		} else if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		res = append(res, tmp)
	}
	if len(res) == 0 {
		return nil, errs.ErrDBNotFound
	}

	return res, nil
}

func (p *Postgres) UpdateItem(userID uint64, i item.Item) error {
	const op = "internal.storage.postgres.UpdateItem"

	tx, err := p.conn.Master.Begin()
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%s: %w", op, err)
	}

	_, err = tx.ExecContext(
		context.Background(), fmt.Sprintf(
			"SET LOCAL myapp.user_id = %d;", userID,
		),
	)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%s: %w", op, err)
	}

	q := fmt.Sprintf(
		`update %s set name = $1, price = $2, description = $3 
		where id = $4`, ItemsTable,
	)
	res, err := tx.ExecContext(
		context.Background(), q, i.Name, i.Price, i.Description, i.ID,
	)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%s: %w", op, err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%s: %w", op, err)
	} else if affected == 0 {
		_ = tx.Rollback()
		return errs.ErrDBNotAffected
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (p *Postgres) DeleteItem(userID, id uint64) error {
	const op = "internal.storage.postgres.DeleteItem"

	tx, err := p.conn.Master.Begin()
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%s: %w", op, err)
	}

	_, err = tx.ExecContext(
		context.Background(), fmt.Sprintf(
			"SET LOCAL myapp.user_id = %d;", userID,
		),
	)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%s: %w", op, err)
	}

	q := fmt.Sprintf(
		`delete from %s where id = $1`, ItemsTable,
	)
	res, err := tx.ExecContext(context.Background(), q, id)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%s: %w", op, err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%s: %w", op, err)
	} else if affected == 0 {
		_ = tx.Rollback()
		return errs.ErrDBNotAffected
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (p *Postgres) History(opts item.Opts, itemID uint64) ([]item.History, error) {
	const op = "internal.storage.postgres.history"

	args := make([]any, 0)
	q := fmt.Sprintf(
		"select * from %s where item_id = $1 ",
		ItemsHistoryTable,
	)
	args = append(args, itemID)

	i := 2
	if opts.UserID > 0 {
		q += fmt.Sprintf("and user_id = $%d ", i)
		args = append(args, opts.UserID)
		i++
	}
	if opts.Operation != "" {
		q += fmt.Sprintf(" and operation = $%d ", i)
		args = append(args, opts.Operation)
		i++
	}
	if opts.From != "" {
		from, err := time.Parse(time.DateOnly, opts.From)
		if err == nil {
			q += fmt.Sprintf(" and changed_at >= $%d ", i)
			args = append(args, from)
			i++
		}
	}
	if opts.To != "" {
		to, err := time.Parse(time.DateOnly, opts.To)
		if err == nil {
			q += fmt.Sprintf(" and changed_at <= $%d ", i)
			args = append(args, to)
		}
	}

	q += "order by changed_at"

	fmt.Println(q)

	var res []item.History
	rows, err := p.conn.QueryContext(context.Background(), q, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		_ = rows.Close()
	}()
	for rows.Next() {
		var tmp item.History
		err := rows.Scan(
			&tmp.ID, &tmp.Operation, &tmp.ItemID, &tmp.Name, &tmp.Price,
			&tmp.Description, &tmp.UserID, &tmp.ChangeAt,
		)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrDBNotFound
		} else if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		res = append(res, tmp)
	}
	if len(res) == 0 {
		return nil, errs.ErrDBNotFound
	}
	fmt.Println(res)
	fmt.Println(args)
	fmt.Println(opts)

	return res, nil
}
