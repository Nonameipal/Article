package domain

import "time"

type UserRole string

const (
	UserRoleAdmin UserRole = "admin"
)

// User — сотрудник с особыми правами в Post (админ новостей). Обычным сотрудникам запись не нужна.
type User struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	EmployeeID int64     `gorm:"not null;uniqueIndex" json:"employee_id"`
	Role       UserRole  `gorm:"type:varchar(20);not null" json:"role"`
	CreatedAt  time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
}

// Author — автор на момент действия: ID сотрудника из auth-service, логин и имя из токена.
// Поле не называется ID: GORM считает любое поле ID первичным ключом, даже во вложенной структуре.
type Author struct {
	EmployeeID int64  `gorm:"not null;default:0" json:"employee_id"`
	Login      string `gorm:"type:varchar(255);not null;default:''" json:"login"`
	Name       string `gorm:"type:varchar(255);not null;default:''" json:"name"`
}
