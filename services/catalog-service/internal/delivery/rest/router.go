package rest

import (
	"github.com/employee-portal/catalog-service/internal/domain"
	"github.com/gin-gonic/gin"
)

// NewRouter wires routes. Reads are public (non-sensitive configuration, also
// called server-to-server); writes require the admin role.
func NewRouter(h *CatalogHandler, verifier TokenVerifier, allowedOrigins []string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), SecurityHeaders(), RequestLogger(), CORS(allowedOrigins))

	r.GET("/healthz", Health)

	v1 := r.Group("/api/v1")
	v1.GET("/skills", h.ListSkills)
	v1.GET("/departments", h.ListDepartments)
	v1.GET("/positions", h.ListPositions)

	admin := v1.Group("", Authenticate(verifier), RequireRole(domain.RoleAdmin))
	admin.GET("/admin/skills", h.ListSkillsPage)
	admin.POST("/skills", h.CreateSkill)
	admin.PATCH("/skills/:skillId", h.UpdateSkill)
	admin.DELETE("/skills/:skillId", h.Delete(domain.KindSkill, "skillId"))
	admin.GET("/admin/departments", h.ListDepartmentsPage)
	admin.POST("/departments", h.CreateDepartment)
	admin.PATCH("/departments/:departmentId", h.UpdateDepartment)
	admin.DELETE("/departments/:departmentId", h.Delete(domain.KindDepartment, "departmentId"))
	admin.GET("/admin/positions", h.ListPositionsPage)
	admin.POST("/positions", h.CreatePosition)
	admin.PATCH("/positions/:positionId", h.UpdatePosition)
	admin.DELETE("/positions/:positionId", h.Delete(domain.KindPosition, "positionId"))
	return r
}
