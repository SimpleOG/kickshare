package usecase

import (
	"context"
	"fmt"

	"github.com/SimpleOG/kickshare/internal/auth/domain"
	"go.uber.org/zap"
)

// Все поля - интерфейсы, никаких зависимостей от внешних уровней
type Register struct {
	users  UserRepo
	hasher PasswordHasher
	ids    IDGen
	clock  Clock
	log    *zap.Logger
}

func NewRegister(users UserRepo, hasher PasswordHasher, ids IDGen, clock Clock, log *zap.Logger) *Register {
	return &Register{users: users, hasher: hasher, ids: ids, clock: clock, log: log}
}
func (r *Register) Handle(ctx context.Context, cmd RegisterCmd) (*domain.User, error) {
	rightEmail := domain.NormalizeEmail(cmd.Email)
	if err := domain.ValidateEmail(rightEmail); err != nil {
		return nil, err
	}
	if err := domain.ValidatePassword(cmd.Password); err != nil {
		return nil, err
	}
	hash, err := r.hasher.Hash(ctx, cmd.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := domain.NewUser(r.ids.New(), rightEmail, hash, r.clock.Now())
	if err := r.users.Create(ctx, u); err != nil {
		return nil, err
	}
	r.log.Info("user registered", zap.String("user_id", u.ID.String()))

	return u, nil
}
