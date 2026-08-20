package domain

type UserRole string

const (
	UserRoleUser  UserRole = "user"
	UserRoleAdmin UserRole = "admin"
)

type User struct {
	ID    int64    `json:"id"`
	Login string   `json:"login"`
	Role  UserRole `json:"role"`
}
