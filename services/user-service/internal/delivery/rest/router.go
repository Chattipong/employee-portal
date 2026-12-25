package rest

import (
	"time"

	"github.com/gin-gonic/gin"
)

// NewRouter wires routes and middleware. photoDir is served read-only at /files.
func NewRouter(h *ProfileHandler, auth *AuthHandler, verifier TokenVerifier, allowedOrigins []string, photoDir string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), SecurityHeaders(), RequestLogger(), CORS(allowedOrigins))

	r.GET("/healthz", Health)
	if photoDir != "" {
		// Public, unguessable keys (uuid); directory listing is disabled.
		r.Group("/files", noSniff()).StaticFS("/", gin.Dir(photoDir, false))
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
