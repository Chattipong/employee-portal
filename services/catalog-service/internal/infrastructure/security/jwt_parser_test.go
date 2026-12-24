package security

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secret = "test-secret-at-least-16-chars"

func sign(method jwt.SigningMethod, key any, issuer string, ttl time.Duration) string {
	raw, _ := jwt.NewWithClaims(method, claims{EmployeeID: "e1", Role: "employee",
		RegisteredClaims: jwt.RegisteredClaims{Issuer: issuer, Subject: "u1",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl))}}).SignedString(key)
	return raw
}

func TestParse(t *testing.T) {
	p := NewJWTParser(secret)
	id, err := p.Parse(sign(jwt.SigningMethodHS256, []byte(secret), Issuer, time.Hour))
	if err != nil || id.UserID != "u1" || id.EmployeeID != "e1" {
		t.Fatalf("valid token: %+v %v", id, err)
	}
	bad := map[string]string{
		"expired":      sign(jwt.SigningMethodHS256, []byte(secret), Issuer, -time.Hour),
		"wrong secret": sign(jwt.SigningMethodHS256, []byte("another-secret-16-chars"), Issuer, time.Hour),
		"wrong issuer": sign(jwt.SigningMethodHS256, []byte(secret), "x", time.Hour),
		"alg none":     sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, Issuer, time.Hour),
		"garbage":      "a.b.c",
	}
	for name, raw := range bad {
		if _, err := p.Parse(raw); err == nil {
			t.Errorf("%s must be rejected", name)
		}
	}
}
