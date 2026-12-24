package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"

	"github.com/employee-portal/user-service/internal/usecase"
)

// RefreshTokenGenerator makes 256-bit random tokens; only their SHA-256 is stored.
// A fast hash is right here (unlike passwords): the token is already high-entropy.
type RefreshTokenGenerator struct{}

var _ usecase.RefreshTokenGenerator = RefreshTokenGenerator{}

func (RefreshTokenGenerator) Generate() (raw, hash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, RefreshTokenGenerator{}.Hash(raw), nil
}

func (RefreshTokenGenerator) Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
