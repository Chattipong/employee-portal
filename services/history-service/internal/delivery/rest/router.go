package rest

import "github.com/gin-gonic/gin"

// NewRouter wires routes and middleware.
func NewRouter(h *HistoryHandler, verifier TokenVerifier, allowedOrigins []string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), SecurityHeaders(), RequestLogger(), CORS(allowedOrigins))
	r.GET("/healthz", Health)
	r.GET("/api/v1/profile/me/history", Authenticate(verifier), h.Get)
	return r
}
