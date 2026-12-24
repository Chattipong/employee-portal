package security

import (
	"testing"
	"time"

	"github.com/employee-portal/auth-service/internal/domain"
	"github.com/employee-portal/auth-service/internal/usecase"
	"github.com/golang-jwt/jwt/v5"
)

const secret = "test-secret-at-least-16-chars"

var ident = usecase.Identity{UserID: "user-1", EmployeeID: "emp-1", Role: "employee"}

func TestIssueAndParse(t *testing.T) {
	s := NewJWTService(secret, time.Hour)
	raw, err := s.Issue(ident)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if *got != ident {
		t.Fatalf("got %+v, want %+v", *got, ident)
	}
}

func TestParseRejects(t *testing.T) {
	good := func() *JWTService { return NewJWTService(secret, time.Hour) }
	sign := func(c claims, key []byte) string {
		raw, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(key)
		return raw
	}
	exp := jwt.NewNumericDate(time.Now().Add(time.Hour))

	expired := NewJWTService(secret, time.Hour)
	expired.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	expiredTok, _ := expired.Issue(ident)

	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claims{EmployeeID: "e", Role: "admin",
		RegisteredClaims: jwt.RegisteredClaims{Issuer: Issuer, Subject: "u", ExpiresAt: exp}}).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	otherSecret, _ := NewJWTService("another-secret-16-chars-x", time.Hour).Issue(ident)

	tests := map[string]string{
		"expired":        expiredTok,
		"wrong secret":   otherSecret,
		"garbage":        "not.a.jwt",
		"alg none":       none,
		"wrong issuer":   sign(claims{EmployeeID: "e", RegisteredClaims: jwt.RegisteredClaims{Issuer: "x", Subject: "u", ExpiresAt: exp}}, []byte(secret)),
		"missing expiry": sign(claims{EmployeeID: "e", RegisteredClaims: jwt.RegisteredClaims{Issuer: Issuer, Subject: "u"}}, []byte(secret)),
		"missing emp id": sign(claims{RegisteredClaims: jwt.RegisteredClaims{Issuer: Issuer, Subject: "u", ExpiresAt: exp}}, []byte(secret)),
	}
	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := good().Parse(raw); err != domain.ErrInvalidToken {
				t.Fatalf("want ErrInvalidToken, got %v", err)
			}
		})
	}
}
