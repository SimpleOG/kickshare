package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/SimpleOG/kickshare/internal/auth/adapters/postgres/sqlc"
	"github.com/SimpleOG/kickshare/internal/auth/domain"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) q() *sqlc.Queries {
	return sqlc.New(r.pool)
}

func (r *UserRepo) Create(ctx context.Context, u *domain.User) error {
	row, err := r.q().InsertUser(ctx, sqlc.InsertUserParams{
		ID:           u.ID,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		Roles:        rolesToStrings(u.Roles),
		Status:       string(u.Status),
		CreatedAt:    u.CreatedAt,
	})
	if err != nil {
		// 23505 — стандартный код Postgres для нарушения уникальности.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrEmailTaken
		}
		return fmt.Errorf("insert user: %w", err)
	}

	// Забираем значения, которые проставила база (created_at, version).
	*u = *toDomainUser(row)
	return nil
}

func (r *UserRepo) ByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	row, err := r.q().GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return toDomainUser(row), nil
}

func (r *UserRepo) ByEmail(ctx context.Context, email string) (*domain.User, error) {
	row, err := r.q().GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return toDomainUser(row), nil
}
