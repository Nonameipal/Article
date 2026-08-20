package domain

const (
	UserRole  = "USER"
	AdminRole = "ADMIN"
)

type User struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Role  string `json:"role"`
}
