package rest

import (
	"github.com/employee-portal/catalog-service/internal/domain"
	"github.com/gin-gonic/gin"
)

// NewRouter wires routes. Reads are public (non-sensitive configuration, also
// called server-to-server); writes require the admin role.
func NewRouter(h *CatalogHandler, verifier TokenVerifier, allowedOrigins []string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), RequestLogger(), CORS(allowedOrigins))

	r.GET("/healthz", Health)

	v1 := r.Group("/api/v1")
	v1.GET("/skills", h.ListSkills)
	v1.GET("/departments", h.ListDepartments)
	v1.GET("/positions", h.ListPositions)

	admin := v1.Group("", Authenticate(verifier), RequireRole(domain.RoleAdmin))
	admin.POST("/skills", h.CreateSkill)
	admin.PATCH("/skills/:skillId", h.UpdateSkill)
	return r
}
