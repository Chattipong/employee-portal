package rest

import "github.com/gin-gonic/gin"

// NewRouter wires routes and middleware.
func NewRouter(h *AuthHandler, verifier TokenVerifier, allowedOrigins []string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), RequestLogger(), CORS(allowedOrigins))

	r.GET("/healthz", Health)

	v1 := r.Group("/api/v1/auth")
	v1.POST("/login", h.Login)
	v1.GET("/me", Authenticate(verifier), h.Me)
	return r
}
