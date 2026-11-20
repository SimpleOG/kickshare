package crypto

import (
	"context"
	"strings"
	"testing"
)

func TestArgon2_HashVerify(t *testing.T) {
	h, err := NewArgon2Hasher(2)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	hash, err := h.Hash(ctx, "password123")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Errorf("неожиданный формат: %s", hash)
	}

	ok, err := h.Verify(ctx, "password123", hash)
	if err != nil || !ok {
		t.Errorf("верный пароль не прошёл: ok=%v err=%v", ok, err)
	}

	ok, err = h.Verify(ctx, "wrong", hash)
	if err != nil || ok {
		t.Errorf("неверный пароль прошёл: ok=%v err=%v", ok, err)
	}
}

func TestArgon2_DifferentSalts(t *testing.T) {
	h, _ := NewArgon2Hasher(2)
	ctx := context.Background()

	a, _ := h.Hash(ctx, "same")
	b, _ := h.Hash(ctx, "same")

	if a == b {
		t.Error("два хеша одного пароля совпали — соль не работает")
	}
}
