package item

import "time"

type Item struct {
	ID          uint64
	Name        string
	Price       int
	Description string
}

type ItemRequest struct {
	Name        string `json:"name"`
	Price       int    `json:"price"`
	Description string `json:"description"`
}

const (
	InsertOp = "INSERT"
	UpdateOp = "UPDATE"
	DeleteOp = "DELETE"
)

type History struct {
	ID          uint64
	Operation   string
	ItemID      uint64
	Name        string
	Price       int
	Description string
	UserID      uint64
	ChangeAt    time.Time
}

type Opts struct {
	From      string `form:"from"`
	To        string `form:"to"`
	Operation string `form:"operation"`
	UserID    int    `form:"user_id"`
}
