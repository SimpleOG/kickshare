package crypto

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/SimpleOG/kickshare/internal/auth/domain"
)

func TestIssuer_IssueAccess(t *testing.T) {
	iss, err := NewIssuer("", 15*time.Minute, 720*time.Hour, zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}

	u := &domain.User{ID: uuid.Must(uuid.NewV7()), Roles: []domain.Role{domain.RoleRider}}
	now := time.Now().UTC()

	token, exp, err := iss.IssueAccess(u, uuid.Must(uuid.NewV7()), now)
	if err != nil {
		t.Fatal(err)
	}
	if token == "" {
		t.Fatal("пустой токен")
	}
	if !exp.After(now) {
		t.Fatal("exp в прошлом")
	}
}

func TestIssuer_RefreshHashStable(t *testing.T) {
	iss, _ := NewIssuer("", time.Minute, time.Hour, zap.NewNop())

	plain, hash, err := iss.NewRefresh()
	if err != nil {
		t.Fatal(err)
	}
	// хеш от того же токена должен совпадать — иначе не найдём строку в базе
	again := iss.HashRefresh(plain)
	if string(hash) != string(again) {
		t.Fatal("хеш нестабилен")
	}
}
