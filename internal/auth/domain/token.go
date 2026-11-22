package domain

import (
	"time"

	"github.com/google/uuid"
)

type RefreshToken struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	FamilyID   uuid.UUID
	TokenHash  []byte
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	ReplacedBy *uuid.UUID
	CreatedAt  time.Time
}

func (t *RefreshToken) IsExpired(now time.Time) bool { return now.After(t.ExpiresAt) }
func (t *RefreshToken) IsRevoked() bool              { return t.RevokedAt != nil }

func (t *RefreshToken) IsUsed() bool { return t.ReplacedBy != nil }

func (t *RefreshToken) IsUsable(now time.Time) bool {
	return !t.IsExpired(now) && !t.IsRevoked() && !t.IsUsed()
}

type TokenPair struct {
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
}
