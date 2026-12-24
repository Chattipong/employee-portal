package rest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/employee-portal/user-service/internal/domain"
	"github.com/employee-portal/user-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type Loginer interface {
	Execute(ctx context.Context, email, password string) (*usecase.Session, error)
}

type Refresher interface {
	Execute(ctx context.Context, rawRefresh string) (*usecase.Session, error)
}

type Logouter interface {
	Execute(ctx context.Context, rawRefresh string) error
}

type EmailChanger interface {
	Execute(ctx context.Context, caller usecase.Identity, newEmail, currentPassword string) (*domain.User, error)
}

type MeGetter interface {
	Execute(ctx context.Context, caller usecase.Identity) (*domain.User, error)
}

type loginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type changeEmailRequest struct {
	Email           string `json:"email" binding:"required"`
	CurrentPassword string `json:"current_password" binding:"required"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type sessionResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

type meResponse struct {
	UserID     string `json:"user_id"`
	EmployeeID string `json:"employee_id"`
	Role       string `json:"role"`
	Email      string `json:"email"` // sign-in email (not the editable contact email)
}

type AuthHandler struct {
	login      Loginer
	refresh    Refresher
	logout     Logouter
	me         MeGetter
	changeMail EmailChanger
	ttlSeconds int
}

func NewAuthHandler(l Loginer, r Refresher, lo Logouter, me MeGetter, ce EmailChanger, accessTTLSeconds int) *AuthHandler {
	return &AuthHandler{login: l, refresh: r, logout: lo, me: me, changeMail: ce, ttlSeconds: accessTTLSeconds}
}

func (h *AuthHandler) respond(c *gin.Context, s *usecase.Session, err error, unauthorized error) {
	switch {
	case errors.Is(err, unauthorized):
		c.JSON(http.StatusUnauthorized, errorResponse{unauthorized.Error()})
	case err != nil:
		slog.Error("auth request failed", "err", err)
		c.JSON(http.StatusInternalServerError, errorResponse{"internal server error"})
	default:
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, sessionResponse{AccessToken: s.AccessToken, RefreshToken: s.RefreshToken,
			TokenType: "Bearer", ExpiresIn: h.ttlSeconds})
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{"email and password are required"})
		return
	}
	s, err := h.login.Execute(c.Request.Context(), req.Email, req.Password)
	h.respond(c, s, err, domain.ErrInvalidCredentials)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{"refresh_token is required"})
		return
	}
	s, err := h.refresh.Execute(c.Request.Context(), req.RefreshToken)
	h.respond(c, s, err, domain.ErrInvalidRefreshToken)
}

// Logout revokes the refresh token. Always 204: it must not reveal whether a token existed.
func (h *AuthHandler) Logout(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	var req refreshRequest
	_ = c.ShouldBindJSON(&req)
	if err := h.logout.Execute(c.Request.Context(), req.RefreshToken); err != nil {
		slog.Error("logout failed", "err", err)
		c.JSON(http.StatusInternalServerError, errorResponse{"internal server error"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) Me(c *gin.Context) {
	id, ok := IdentityFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, errorResponse{"unauthenticated"})
		return
	}
	u, err := h.me.Execute(c.Request.Context(), *id)
	if errors.Is(err, domain.ErrUserNotFound) {
		c.JSON(http.StatusUnauthorized, errorResponse{"unauthenticated"})
		return
	}
	if err != nil {
		slog.Error("me failed", "err", err)
		c.JSON(http.StatusInternalServerError, errorResponse{"internal server error"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, meResponse{UserID: u.ID, EmployeeID: u.EmployeeID, Role: u.Role, Email: u.Email.String()})
}

// ChangeEmail changes the sign-in email (also the email shown on the profile).
// It needs the current password; a wrong one is 403, not 401, so the client
// does not mistake it for an expired session.
func (h *AuthHandler) ChangeEmail(c *gin.Context) {
	id, ok := IdentityFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, errorResponse{"unauthenticated"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	var req changeEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{"email and current_password are required"})
		return
	}
	u, err := h.changeMail.Execute(c.Request.Context(), *id, req.Email, req.CurrentPassword)
	var invalid *domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		c.JSON(http.StatusBadRequest, errorResponse{invalid.Error()})
	case errors.Is(err, domain.ErrIncorrectPassword):
		c.JSON(http.StatusForbidden, errorResponse{err.Error()})
	case errors.Is(err, domain.ErrEmailTaken):
		c.JSON(http.StatusConflict, errorResponse{err.Error()})
	case errors.Is(err, domain.ErrUserNotFound):
		c.JSON(http.StatusUnauthorized, errorResponse{"unauthenticated"})
	case err != nil:
		slog.Error("change email failed", "err", err)
		c.JSON(http.StatusInternalServerError, errorResponse{"internal server error"})
	default:
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, meResponse{UserID: u.ID, EmployeeID: u.EmployeeID, Role: u.Role, Email: u.Email.String()})
	}
}
