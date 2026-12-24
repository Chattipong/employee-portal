package security

import (
	"fmt"
	"time"

	"github.com/employee-portal/user-service/internal/domain"
	"github.com/employee-portal/user-service/internal/usecase"
	"github.com/golang-jwt/jwt/v5"
)

const Issuer = "employee-portal-auth"

type claims struct {
	EmployeeID string `json:"employee_id"`
	Role       string `json:"role"`
	jwt.RegisteredClaims
}

// JWTService implements usecase.TokenService with HS256.
type JWTService struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

var (
	_ usecase.TokenIssuer = (*JWTService)(nil)
	_ usecase.TokenParser = (*JWTService)(nil)
)

func NewJWTService(secret string, ttl time.Duration) *JWTService {
	return &JWTService{secret: []byte(secret), ttl: ttl, now: time.Now}
}

func (s *JWTService) Issue(id usecase.Identity) (string, error) {
	now := s.now()
	c := claims{
		EmployeeID: id.EmployeeID,
		Role:       id.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    Issuer,
			Subject:   id.UserID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.secret)
}

func (s *JWTService) Parse(raw string) (*usecase.Identity, error) {
	var c claims
	tok, err := jwt.ParseWithClaims(raw, &c, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		return s.secret, nil
	},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(Issuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(s.now),
	)
	if err != nil || !tok.Valid || c.Subject == "" || c.EmployeeID == "" {
		return nil, domain.ErrInvalidToken
	}
	return &usecase.Identity{UserID: c.Subject, EmployeeID: c.EmployeeID, Role: c.Role}, nil
}
