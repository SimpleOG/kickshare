package postgres

import (
	"github.com/SimpleOG/kickshare/internal/auth/adapters/postgres/sqlc"
	"github.com/SimpleOG/kickshare/internal/auth/domain"
)

func toDomainUser(r sqlc.User) *domain.User {
	u := &domain.User{
		ID:           r.ID,
		Email:        r.Email,
		PasswordHash: r.PasswordHash,
		Roles:        stringsToRoles(r.Roles),
		Status:       domain.Status(r.Status),
		Version:      r.Version,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
	// blocked_reason может быть NULL, поэтому в sqlc это *string
	if r.BlockedReason != nil {
		u.BlockedReason = *r.BlockedReason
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
