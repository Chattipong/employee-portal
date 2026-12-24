package rest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/employee-portal/auth-service/internal/domain"
	"github.com/employee-portal/auth-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

const maxBodyBytes = 1 << 20

// Loginer is satisfied by *usecase.LoginUseCase.
type Loginer interface {
	Execute(ctx context.Context, email, password string) (*usecase.LoginOutput, error)
}

type AuthHandler struct {
	login      Loginer
	ttlSeconds int
}

func NewAuthHandler(login Loginer, ttlSeconds int) *AuthHandler {
	return &AuthHandler{login: login, ttlSeconds: ttlSeconds}
}

func (h *AuthHandler) Login(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{"email and password are required"})
		return
	}

	out, err := h.login.Execute(c.Request.Context(), req.Email, req.Password)
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		c.JSON(http.StatusUnauthorized, errorResponse{domain.ErrInvalidCredentials.Error()})
	case err != nil:
		slog.Error("login failed", "err", err)
		c.JSON(http.StatusInternalServerError, errorResponse{"internal server error"})
	default:
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, loginResponse{AccessToken: out.AccessToken, TokenType: "Bearer", ExpiresIn: h.ttlSeconds})
	}
}

// Me returns the identity carried by the validated token.
func (h *AuthHandler) Me(c *gin.Context) {
	id, ok := IdentityFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, errorResponse{"unauthenticated"})
		return
	}
	c.JSON(http.StatusOK, meResponse{UserID: id.UserID, EmployeeID: id.EmployeeID, Role: id.Role})
}

func Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
