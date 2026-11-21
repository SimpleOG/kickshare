package domain

// Пакет без внешних зависимостей - описывает предметную область  сущностей и логику без привязки к бд
import (
	"slices"
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusActive  Status = "active"
	StatusBlocked Status = "blocked"
)

type Role string

const (
	RoleRider Role = "rider"
	RoleOps   Role = "ops"
	RoleAdmin Role = "admin"
)

type User struct {
	ID            uuid.UUID
	Email         string
	PasswordHash  string
	Roles         []Role
	Status        Status
	BlockedReason string
	Version       int32
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func NewUser(id uuid.UUID, email, passwordHash string, now time.Time) *User {
	return &User{
		ID:           id,
		Email:        email,
		PasswordHash: passwordHash, //ловим уже хеш паспорта. Опять же - избегаем внешних зависимостей
		Roles:        []Role{RoleRider},
		Status:       StatusActive,
		Version:      0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func (u *User) IsActive() bool { return u.Status == StatusActive }

func (u *User) HasRole(r Role) bool { return slices.Contains(u.Roles, r) }

// Идемпотентные методы блока разблока
func (u *User) Block(reason string, now time.Time) {
	if u.Status == StatusBlocked {
		return
	}
	u.Status = StatusBlocked
	u.BlockedReason = reason
	u.UpdatedAt = now
}

func (u *User) Unblock(now time.Time) {
	if u.Status == StatusActive {
		return
	}
	u.Status = StatusActive
	u.UpdatedAt = now
	u.BlockedReason = ""
}
