// Package security validates JWTs issued by the auth service (verify only).
package security

import (
	"time"

	"github.com/employee-portal/employee-service/internal/domain"
	"github.com/employee-portal/employee-service/internal/usecase"
	"github.com/golang-jwt/jwt/v5"
)

// Issuer must match the auth service.
const Issuer = "employee-portal-auth"

type claims struct {
	EmployeeID string `json:"employee_id"`
	Role       string `json:"role"`
	jwt.RegisteredClaims
}

type JWTParser struct {
	secret []byte
	now    func() time.Time
}

var _ usecase.TokenParser = (*JWTParser)(nil)

func NewJWTParser(secret string) *JWTParser { return &JWTParser{secret: []byte(secret), now: time.Now} }

func (p *JWTParser) Parse(raw string) (*usecase.Identity, error) {
	var c claims
	tok, err := jwt.ParseWithClaims(raw, &c, func(*jwt.Token) (any, error) { return p.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(Issuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(p.now),
	)
	if err != nil || !tok.Valid || c.Subject == "" || c.EmployeeID == "" {
		return nil, domain.ErrInvalidToken
	}
	return &usecase.Identity{UserID: c.Subject, EmployeeID: c.EmployeeID, Role: c.Role}, nil
}
