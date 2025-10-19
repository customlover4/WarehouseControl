package postgres

import (
	"context"
	"time"

	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/retry"
)

const (
	UsersTable        = "users"
	ItemsTable        = "items"
	ItemsHistoryTable = "items_history"
)

var (
	strategy = retry.Strategy{
		Attempts: 5,
		Delay:    time.Second,
		Backoff:  1.25,
	}
)

type Postgres struct {
	conn *dbpg.DB
}

func New(conn string) *Postgres {
	db, err := dbpg.New(conn, nil, &dbpg.Options{
		MaxOpenConns:    100,
		MaxIdleConns:    20,
		ConnMaxLifetime: 1 * time.Hour,
	})
	if err != nil {
		panic(err)
	}

	err = db.Master.PingContext(context.Background())
	if err != nil {
		panic(err)
	}

	return &Postgres{
		conn: db,
	}
}

func (p *Postgres) Shutdown() {
	_ = p.conn.Master.Close()
}
