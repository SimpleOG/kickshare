package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/SimpleOG/kickshare/internal/auth/domain"
)

type JWK struct {
	Kid string
	Kty string
	Crv string
	X   string
	Alg string
	Use string
}

type Issuer struct {
	priv       ed25519.PrivateKey
	pub        ed25519.PublicKey
	kid        string
	issuer     string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewIssuer(seedB64 string, accessTTL, refreshTTL time.Duration, log *zap.Logger) (*Issuer, error) {
	var priv ed25519.PrivateKey

	if seedB64 == "" {
		var err error
		_, priv, err = ed25519.GenerateKey(nil)
		if err != nil {
			return nil, fmt.Errorf("generate key: %w", err)
		}
		log.Warn("jwt_private_key не задан — сгенерирован временный ключ; " +
			"после перезапуска все выданные токены перестанут работать")
	} else {
		seed, err := base64.StdEncoding.DecodeString(seedB64)
		if err != nil {
			return nil, fmt.Errorf("decode jwt key: %w", err)
		}
		if len(seed) != ed25519.SeedSize {
			return nil, fmt.Errorf("jwt key seed must be %d bytes, got %d", ed25519.SeedSize, len(seed))
		}
		priv = ed25519.NewKeyFromSeed(seed)
	}

	pub := priv.Public().(ed25519.PublicKey)
	sum := sha256.Sum256(pub)
	kid := base64.RawURLEncoding.EncodeToString(sum[:8])

	return &Issuer{
		priv:       priv,
		pub:        pub,
		kid:        kid,
		issuer:     "kickshare-auth",
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}, nil
}

func (i *Issuer) IssueAccess(u *domain.User, familyID uuid.UUID, now time.Time) (string, time.Time, error) {
	exp := now.Add(i.accessTTL)

	roles := make([]string, len(u.Roles))
	for idx, r := range u.Roles {
		roles[idx] = string(r)
	}

	claims := jwt.MapClaims{
		"sub":   u.ID.String(),
		"iss":   i.issuer,
		"iat":   now.Unix(),
		"exp":   exp.Unix(),
		"jti":   uuid.Must(uuid.NewV7()).String(),
		"sid":   familyID.String(),
		"roles": roles,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	token.Header["kid"] = i.kid

	signed, err := token.SignedString(i.priv)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign token: %w", err)
	}
	return signed, exp, nil
}

func (i *Issuer) NewRefresh() (string, []byte, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, fmt.Errorf("generate refresh token: %w", err)
	}
	plain := base64.RawURLEncoding.EncodeToString(buf)
	return plain, i.HashRefresh(plain), nil
}

func (i *Issuer) HashRefresh(plain string) []byte {
	sum := sha256.Sum256([]byte(plain))
	return sum[:]
}

func (i *Issuer) RefreshTTL() time.Duration { return i.refreshTTL }

func (i *Issuer) JWKS() []JWK {
	return []JWK{{
		Kid: i.kid,
		Kty: "OKP",
		Crv: "Ed25519",
		X:   base64.RawURLEncoding.EncodeToString(i.pub),
		Alg: "EdDSA",
		Use: "sig",
	}}
}
