package rest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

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
	Execute(ctx context.Context, caller usecase.Identity, newEmail, currentPassword, keepRefresh string) (*domain.User, error)
}

type MeGetter interface {
	Execute(ctx context.Context, caller usecase.Identity) (*domain.User, error)
}

// refreshTokenHeader names the caller's own session on an email change. A header
// (not the body) so a client replaying the request can send its renewed token.
const refreshTokenHeader = "X-Refresh-Token"

type loginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type changeEmailRequest struct {
	Email           string `json:"email" binding:"required"`
	CurrentPassword string `json:"currentPassword" binding:"required"`
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type sessionResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	TokenType    string `json:"tokenType"`
	ExpiresIn    int    `json:"expiresIn"`
}

type meResponse struct {
	UserID string `json:"userId"`
	Role   string `json:"role"`
	Email  string `json:"email"` // sign-in email (not the editable contact email)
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
		respondError(c, http.StatusUnauthorized, unauthorized.Error())
	case err != nil:
		slog.Error("auth request failed", "err", err)
		respondError(c, http.StatusInternalServerError, "internal server error")
	default:
		c.Header("Cache-Control", "no-store")
		respond(c, http.StatusOK, sessionResponse{AccessToken: s.AccessToken, RefreshToken: s.RefreshToken,
			TokenType: "Bearer", ExpiresIn: h.ttlSeconds})
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "email and password are required")
		return
	}
	s, err := h.login.Execute(c.Request.Context(), req.Email, req.Password)
	logLogin(c, req.Email, s, err)
	h.respond(c, s, err, domain.ErrInvalidCredentials)
}

// logLogin records who tried to sign in, from where, and the outcome. The email
// is masked and the password is never logged.
func logLogin(c *gin.Context, email string, s *usecase.Session, err error) {
	ip := c.RemoteIP()
	switch {
	case err == nil:
		slog.Info("login succeeded", "user_id", s.Identity.UserID, "ip", ip)
	case errors.Is(err, domain.ErrInvalidCredentials):
		slog.Warn("login failed", "email", maskEmail(email), "ip", ip)
	}
}

func maskEmail(e string) string {
	local, host, ok := strings.Cut(usecase.NormalizeEmail(e), "@")
	if !ok || local == "" {
		return "***"
	}
	return string([]rune(local)[:1]) + "***@" + host
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "refreshToken is required")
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
		respondError(c, http.StatusInternalServerError, "internal server error")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) Me(c *gin.Context) {
	id, ok := IdentityFrom(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "unauthenticated")
		return
	}
	u, err := h.me.Execute(c.Request.Context(), *id)
	if errors.Is(err, domain.ErrUserNotFound) {
		respondError(c, http.StatusUnauthorized, "unauthenticated")
		return
	}
	if err != nil {
		slog.Error("me failed", "err", err)
		respondError(c, http.StatusInternalServerError, "internal server error")
		return
	}
	c.Header("Cache-Control", "no-store")
	respond(c, http.StatusOK, meResponse{UserID: u.ID, Role: u.Role, Email: u.Email.String()})
}

// ChangeEmail changes the sign-in email (also the email shown on the profile).
// It needs the current password; a wrong one is 403, not 401, so the client
// does not mistake it for an expired session.
func (h *AuthHandler) ChangeEmail(c *gin.Context) {
	id, ok := IdentityFrom(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "unauthenticated")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	var req changeEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "email and currentPassword are required")
		return
	}
	u, err := h.changeMail.Execute(c.Request.Context(), *id, req.Email, req.CurrentPassword,
		c.GetHeader(refreshTokenHeader))
	var invalid *domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		respondError(c, http.StatusBadRequest, invalid.Error())
	case errors.Is(err, domain.ErrIncorrectPassword):
		respondError(c, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrEmailTaken):
		respondError(c, http.StatusConflict, err.Error())
	case errors.Is(err, domain.ErrUserNotFound):
		respondError(c, http.StatusUnauthorized, "unauthenticated")
	case err != nil:
		slog.Error("change email failed", "err", err)
		respondError(c, http.StatusInternalServerError, "internal server error")
	default:
		c.Header("Cache-Control", "no-store")
		respond(c, http.StatusOK, meResponse{UserID: u.ID, Role: u.Role, Email: u.Email.String()})
	}
}
