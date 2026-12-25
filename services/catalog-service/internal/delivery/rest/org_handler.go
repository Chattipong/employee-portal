package rest

import (
	"context"
	"net/http"
	"strings"

	"github.com/employee-portal/catalog-service/internal/domain"
	"github.com/gin-gonic/gin"
)

type OrgAdmin interface {
	Delete(ctx context.Context, kind domain.Kind, id string) error
	DepartmentPage(ctx context.Context, page, pageSize int, search string) (*domain.Page[domain.Department], error)
	PositionPage(ctx context.Context, page, pageSize int, search string) (*domain.Page[domain.Position], error)
	CreateDepartment(ctx context.Context, name, description string) (*domain.Department, error)
	CreatePosition(ctx context.Context, departmentID, name, description string) (*domain.Position, error)
	UpdateDepartment(ctx context.Context, id string, in domain.SkillUpdate) (*domain.Department, error)
	UpdatePosition(ctx context.Context, id string, in domain.SkillUpdate) (*domain.Position, error)
}

type createPositionRequest struct {
	DepartmentID string  `json:"departmentId"`
	Name         string  `json:"name"`
	Description  *string `json:"description"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func paging(c *gin.Context) (page, size int, ok bool) {
	if page, ok = intQuery(c, "page", 1); !ok {
		return
	}
	size, ok = intQuery(c, "pageSize", domain.DefaultPageSize)
	return
}

func pathID(c *gin.Context, name string) (string, bool) {
	id := c.Param(name)
	if !uuidPattern.MatchString(id) {
		respondError(c, http.StatusBadRequest, name+": must be a valid id")
		return "", false
	}
	return strings.ToLower(id), true
}

func reply(c *gin.Context, status int, body any, err error) {
	if err != nil {
		fail(c, err)
		return
	}
	respond(c, status, body)
}

func (h *CatalogHandler) ListDepartmentsPage(c *gin.Context) {
	page, size, ok := paging(c)
	if !ok {
		return
	}
	res, err := h.org.DepartmentPage(c.Request.Context(), page, size, c.Query("search"))
	if err != nil {
		fail(c, err)
		return
	}
	respondPage(c, toDepartments(res.Items), res.Page, res.PageSize, res.Total)
}

func (h *CatalogHandler) ListPositionsPage(c *gin.Context) {
	page, size, ok := paging(c)
	if !ok {
		return
	}
	res, err := h.org.PositionPage(c.Request.Context(), page, size, c.Query("search"))
	if err != nil {
		fail(c, err)
		return
	}
	respondPage(c, toPositions(res.Items), res.Page, res.PageSize, res.Total)
}

func (h *CatalogHandler) CreateDepartment(c *gin.Context) {
	var req createSkillRequest
	if !decodeStrict(c, &req) {
		return
	}
	d, err := h.org.CreateDepartment(c.Request.Context(), req.Name, deref(req.Description))
	if err != nil {
		fail(c, err)
		return
	}
	reply(c, http.StatusCreated, toDepartments([]domain.Department{*d})[0], nil)
}

func (h *CatalogHandler) CreatePosition(c *gin.Context) {
	var req createPositionRequest
	if !decodeStrict(c, &req) {
		return
	}
	dept := strings.ToLower(req.DepartmentID)
	if dept != "" && !uuidPattern.MatchString(dept) {
		respondError(c, http.StatusBadRequest, "departmentId: must be a valid id")
		return
	}
	p, err := h.org.CreatePosition(c.Request.Context(), dept, req.Name, deref(req.Description))
	if err != nil {
		fail(c, err)
		return
	}
	reply(c, http.StatusCreated, toPositions([]domain.Position{*p})[0], nil)
}

func (h *CatalogHandler) UpdateDepartment(c *gin.Context) {
	id, ok := pathID(c, "departmentId")
	var req updateSkillRequest
	if !ok || !decodeStrict(c, &req) {
		return
	}
	d, err := h.org.UpdateDepartment(c.Request.Context(), id, domain.SkillUpdate{Name: req.Name, Description: req.Description, IsActive: req.IsActive})
	if err != nil {
		fail(c, err)
		return
	}
	reply(c, http.StatusOK, toDepartments([]domain.Department{*d})[0], nil)
}

func (h *CatalogHandler) UpdatePosition(c *gin.Context) {
	id, ok := pathID(c, "positionId")
	var req updateSkillRequest
	if !ok || !decodeStrict(c, &req) {
		return
	}
	p, err := h.org.UpdatePosition(c.Request.Context(), id, domain.SkillUpdate{Name: req.Name, Description: req.Description, IsActive: req.IsActive})
	if err != nil {
		fail(c, err)
		return
	}
	reply(c, http.StatusOK, toPositions([]domain.Position{*p})[0], nil)
}

// Delete handles DELETE for one kind; param is the name of the id in the path.
func (h *CatalogHandler) Delete(kind domain.Kind, param string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathID(c, param)
		if !ok {
			return
		}
		reply(c, http.StatusOK, nil, h.org.Delete(c.Request.Context(), kind, id))
	}
}
