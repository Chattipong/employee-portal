package rest

import (
	"time"

	"github.com/gin-gonic/gin"
)

// NewRouter wires routes and middleware. files (may be nil) serves the photos.
func NewRouter(h *ProfileHandler, auth *AuthHandler, verifier TokenVerifier, allowedOrigins []string, files Files, trustedHops int) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), SecurityHeaders(), RequestLogger(), ClientIP(trustedHops), CORS(allowedOrigins))

	r.GET("/healthz", Health)
	if files != nil {
		// Public, unguessable keys (uuid).
		files(r.Group("/files", noSniff()))
	}

	limited := newRateLimiter(time.Now).limit()
	a := r.Group("/api/v1/auth")
	a.POST("/login", limited, auth.Login)
	a.POST("/refresh", auth.Refresh)
	a.POST("/logout", auth.Logout)
	a.GET("/me", Authenticate(verifier), auth.Me)
	a.PATCH("/me/email", limited, Authenticate(verifier), auth.ChangeEmail)

	v1 := r.Group("/api/v1/profile", Authenticate(verifier))
	v1.GET("/me", h.Get)
	v1.PATCH("/me", h.Patch)
	v1.PUT("/me/skills", h.PutSkills)
	v1.PUT("/me/photo", h.PutPhoto)
	return r
}

func noSniff() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
		c.Next()
	}
}
