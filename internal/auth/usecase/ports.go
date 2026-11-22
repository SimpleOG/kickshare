package usecase

//Интерфейсы на все методы сервиса
import (
	"context"
	"time"

	"github.com/SimpleOG/kickshare/internal/auth/domain"
	"github.com/google/uuid"
)

type UserRepo interface {
	Create(ctx context.Context, u *domain.User) error                // domain.ErrEmailTaken если email занят
	ByID(ctx context.Context, id uuid.UUID) (*domain.User, error)    // domain.ErrUserNotFound
	ByEmail(ctx context.Context, email string) (*domain.User, error) // domain.ErrUserNotFound
}

type PasswordHasher interface {
	Hash(ctx context.Context, plain string) (string, error)
	Verify(ctx context.Context, plain, hash string) (bool, error)
	VerifyDummy(ctx context.Context)
}
type Clock interface {
	Now() time.Time
}

type IDGen interface {
	New() uuid.UUID
}

type RefreshRepo interface {
	Insert(ctx context.Context, t *domain.RefreshToken) error
}

type TokenIssuer interface {
	IssueAccess(u *domain.User, familyID uuid.UUID, now time.Time) (string, time.Time, error)
	NewRefresh() (plain string, hash []byte, err error)
	HashRefresh(plain string) []byte
	RefreshTTL() time.Duration
}
