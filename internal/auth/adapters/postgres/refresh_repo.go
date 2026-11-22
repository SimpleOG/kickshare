package postgres

import (
	"context"
	"fmt"

	"github.com/SimpleOG/kickshare/internal/auth/adapters/postgres/sqlc"
	"github.com/SimpleOG/kickshare/internal/auth/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshRepo struct {
	pool *pgxpool.Pool
}

func NewRefreshRepo(pool *pgxpool.Pool) *RefreshRepo {
	return &RefreshRepo{pool: pool}
}

func (r *RefreshRepo) q() *sqlc.Queries { return sqlc.New(r.pool) }

func (r *RefreshRepo) Insert(ctx context.Context, t *domain.RefreshToken) error {
	row, err := r.q().InsertRefreshToken(ctx, sqlc.InsertRefreshTokenParams{
		ID:        t.ID,
		UserID:    t.UserID,
		FamilyID:  t.FamilyID,
		TokenHash: t.TokenHash,
		ExpiresAt: t.ExpiresAt,
		CreatedAt: t.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("insert refresh token: %w", err)
	}
	*t = *toDomainToken(row)
	return nil
}
