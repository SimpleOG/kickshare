package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/SimpleOG/kickshare/internal/auth/domain"
	"go.uber.org/zap"
)

type Login struct {
	users  UserRepo
	tokens RefreshRepo
	hasher PasswordHasher
	issuer TokenIssuer
	ids    IDGen
	clock  Clock
	log    *zap.Logger
}

func NewLogin(users UserRepo, tokens RefreshRepo, hasher PasswordHasher,
	issuer TokenIssuer, ids IDGen, clock Clock, log *zap.Logger) *Login {
	return &Login{users: users, tokens: tokens, hasher: hasher,
		issuer: issuer, ids: ids, clock: clock, log: log}
}

func (uc *Login) Handle(ctx context.Context, cmd LoginCmd) (domain.TokenPair, error) {
	var zero domain.TokenPair

	email := domain.NormalizeEmail(cmd.Email)

	u, err := uc.users.ByEmail(ctx, email)
	if errors.Is(err, domain.ErrUserNotFound) {
		uc.hasher.VerifyDummy(ctx)
		return zero, domain.ErrInvalidCredentials
	}
	if err != nil {
		return zero, fmt.Errorf("find user: %w", err)
	}
	ok, err := uc.hasher.Verify(ctx, cmd.Password, u.PasswordHash)
	if err != nil {
		return zero, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		return zero, domain.ErrInvalidCredentials
	}

	if !u.IsActive() {
		return zero, domain.ErrUserBlocked
	}
	now := uc.clock.Now()
	familyID := uc.ids.New()

	access, accessExp, err := uc.issuer.IssueAccess(u, familyID, now)
	if err != nil {
		return zero, fmt.Errorf("issue access token: %w", err)
	}

	plain, hash, err := uc.issuer.NewRefresh()
	if err != nil {
		return zero, fmt.Errorf("new refresh token: %w", err)
	}
	rt := &domain.RefreshToken{
		ID:        uc.ids.New(),
		UserID:    u.ID,
		FamilyID:  familyID,
		TokenHash: hash,
		ExpiresAt: now.Add(uc.issuer.RefreshTTL()),
		CreatedAt: now,
	}
	if err := uc.tokens.Insert(ctx, rt); err != nil {
		return zero, fmt.Errorf("save refresh token: %w", err)
	}

	uc.log.Info("user logged in",
		zap.String("user_id", u.ID.String()),
		zap.String("family_id", familyID.String()))

	return domain.TokenPair{
		AccessToken:      access,
		AccessExpiresAt:  accessExp,
		RefreshToken:     plain,
		RefreshExpiresAt: rt.ExpiresAt,
	}, nil
}
