package user

const (
	RoleDefault = 1 + iota
	RoleManager
	RoleAdmin
)

// func Claims()

type User struct {
	Role     int
	ID       uint64
	Username string
	Password string
	Email    string
}

type UserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
	Role     int    `json:"role"`
}
