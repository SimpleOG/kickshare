package postgres

import (
	"github.com/SimpleOG/kickshare/internal/auth/adapters/postgres/sqlc"
	"github.com/SimpleOG/kickshare/internal/auth/domain"
)

func toDomainUser(sU sqlc.User) *domain.User {
	u := &domain.User{
		ID:           sU.ID,
		Email:        sU.Email,
		PasswordHash: sU.PasswordHash,
		Roles:        stringsToRoles(sU.Roles),
		Status:       domain.Status(sU.Status),
		Version:      sU.Version,
		CreatedAt:    sU.CreatedAt,
		UpdatedAt:    sU.UpdatedAt,
	}
	if sU.BlockedReason != nil {
		u.BlockedReason = *sU.BlockedReason
	}
	return u
}

func rolesToStrings(rs []domain.Role) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = string(r)
	}
	return out
}

func stringsToRoles(ss []string) []domain.Role {
	out := make([]domain.Role, len(ss))
	for i, s := range ss {
		out[i] = domain.Role(s)
	}
	return out
}
func toDomainToken(r sqlc.RefreshToken) *domain.RefreshToken {
	return &domain.RefreshToken{
		ID:         r.ID,
		UserID:     r.UserID,
		FamilyID:   r.FamilyID,
		TokenHash:  r.TokenHash,
		ExpiresAt:  r.ExpiresAt,
		RevokedAt:  r.RevokedAt,  // nullable → уже *time.Time
		ReplacedBy: r.ReplacedBy, // nullable → уже *uuid.UUID
		CreatedAt:  r.CreatedAt,
	}
}
