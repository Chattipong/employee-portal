package rest

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/employee-portal/user-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

const identityKey = "identity"

// TokenVerifier is satisfied by *usecase.VerifyTokenUseCase.
type TokenVerifier interface {
	Execute(raw string) (*usecase.Identity, error)
}

func bearerToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	const p = "Bearer "
	if len(h) > len(p) && strings.EqualFold(h[:len(p)], p) {
		return strings.TrimSpace(h[len(p):])
	}
	return ""
}

// Authenticate rejects requests without a valid bearer token and stores the
// caller identity in the Gin context.
//
// This middleware (with RequireRole and IdentityFrom) is what the other
// services reuse to validate the same JWT.
func Authenticate(v TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := bearerToken(c)
		if raw == "" {
			abortError(c, http.StatusUnauthorized, "missing bearer token")
			return
		}
		id, err := v.Execute(raw)
		if err != nil {
			abortError(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		c.Set(identityKey, id)
		c.Next()
	}
}

// RequireRole must be used after Authenticate.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := IdentityFrom(c)
		if !ok {
			abortError(c, http.StatusUnauthorized, "unauthenticated")
			return
		}
		for _, r := range roles {
			if id.Role == r {
				c.Next()
				return
			}
		}
		abortError(c, http.StatusForbidden, "insufficient permissions")
	}
}

func IdentityFrom(c *gin.Context) (*usecase.Identity, bool) {
	v, ok := c.Get(identityKey)
	if !ok {
		return nil, false
	}
	id, ok := v.(*usecase.Identity)
	return id, ok
}

// CORS allows the configured browser origins.
func CORS(allowed []string) gin.HandlerFunc {
	set := make(map[string]bool, len(allowed))
	for _, o := range allowed {
		set[o] = true
	}
	return func(c *gin.Context) {
		if o := c.GetHeader("Origin"); o != "" && set[o] {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", o)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, "+refreshTokenHeader)
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// RequestLogger logs one structured line per request.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("request", "method", c.Request.Method, "path", c.FullPath(),
			"status", c.Writer.Status(), "duration_ms", time.Since(start).Milliseconds())
	}
}

// SecurityHeaders hardens every response. The API serves JSON and images only,
// so nothing may be framed, sniffed or allowed to load other resources.
// HSTS is left to whatever terminates TLS.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("Referrer-Policy", "no-referrer")
		c.Next()
	}
}
