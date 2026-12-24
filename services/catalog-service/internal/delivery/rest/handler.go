package rest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"

	"github.com/employee-portal/catalog-service/internal/domain"
	"github.com/gin-gonic/gin"
)

const maxBodyBytes = 16 << 10

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type SkillLister interface {
	Execute(ctx context.Context, includeInactive bool) ([]domain.Skill, error)
}
type SkillCreator interface {
	Execute(ctx context.Context, name, description string) (*domain.Skill, error)
}
type SkillUpdater interface {
	Execute(ctx context.Context, id string, in domain.SkillUpdate) (*domain.Skill, error)
}
type DepartmentLister interface {
	Execute(ctx context.Context, includeInactive bool) ([]domain.Department, error)
}
type PositionLister interface {
	Execute(ctx context.Context, departmentID string, includeInactive bool) ([]domain.Position, error)
}

type CatalogHandler struct {
	listSkills  SkillLister
	createSkill SkillCreator
	updateSkill SkillUpdater
	listDepts   DepartmentLister
	listPos     PositionLister
}

func NewCatalogHandler(ls SkillLister, cs SkillCreator, us SkillUpdater, ld DepartmentLister, lp PositionLister) *CatalogHandler {
	return &CatalogHandler{ls, cs, us, ld, lp}
}

// includeInactive parses ?include_inactive (default false); invalid -> 400.
func includeInactive(c *gin.Context) (bool, bool) {
	switch strings.ToLower(c.Query("include_inactive")) {
	case "", "false", "0":
		return false, true
	case "true", "1":
		return true, true
	}
	c.JSON(http.StatusBadRequest, errorResponse{"include_inactive: must be true or false"})
	return false, false
}

func (h *CatalogHandler) ListSkills(c *gin.Context) {
	inc, ok := includeInactive(c)
	if !ok {
		return
	}
	list, err := h.listSkills.Execute(c.Request.Context(), inc)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toSkills(list))
}

func (h *CatalogHandler) CreateSkill(c *gin.Context) {
	var req createSkillRequest
	if !decodeStrict(c, &req) {
		return
	}
	desc := ""
	if req.Description != nil {
		desc = *req.Description
	}
	s, err := h.createSkill.Execute(c.Request.Context(), req.Name, desc)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toSkill(*s))
}

func (h *CatalogHandler) UpdateSkill(c *gin.Context) {
	id := c.Param("skillId")
	if !uuidPattern.MatchString(id) {
		c.JSON(http.StatusBadRequest, errorResponse{"skillId: must be a valid id"})
		return
	}
	var req updateSkillRequest
	if !decodeStrict(c, &req) {
		return
	}
	s, err := h.updateSkill.Execute(c.Request.Context(), strings.ToLower(id),
		domain.SkillUpdate{Name: req.Name, Description: req.Description, IsActive: req.IsActive})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toSkill(*s))
}

func (h *CatalogHandler) ListDepartments(c *gin.Context) {
	inc, ok := includeInactive(c)
	if !ok {
		return
	}
	list, err := h.listDepts.Execute(c.Request.Context(), inc)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toDepartments(list))
}

func (h *CatalogHandler) ListPositions(c *gin.Context) {
	inc, ok := includeInactive(c)
	if !ok {
		return
	}
	dept := strings.ToLower(c.Query("department_id"))
	if dept != "" && !uuidPattern.MatchString(dept) {
		c.JSON(http.StatusBadRequest, errorResponse{"department_id: must be a valid id"})
		return
	}
	list, err := h.listPos.Execute(c.Request.Context(), dept, inc)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toPositions(list))
}

func decodeStrict(c *gin.Context, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	if err == nil {
		if _, e2 := dec.Token(); !errors.Is(e2, io.EOF) {
			err = errors.New("unexpected data after JSON object")
		}
	}
	if err == nil {
		return true
	}
	if field, found := strings.CutPrefix(err.Error(), "json: unknown field "); found {
		c.JSON(http.StatusBadRequest, errorResponse{"field " + strings.Trim(field, `"`) + " is not allowed"})
	} else {
		c.JSON(http.StatusBadRequest, errorResponse{"invalid request body"})
	}
	return false
}

func fail(c *gin.Context, err error) {
	var invalid *domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		c.JSON(http.StatusBadRequest, errorResponse{invalid.Error()})
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, errorResponse{"skill not found"})
	case errors.Is(err, domain.ErrConflict):
		c.JSON(http.StatusConflict, errorResponse{domain.ErrConflict.Error()})
	default:
		slog.Error("request failed", "err", err)
		c.JSON(http.StatusInternalServerError, errorResponse{"internal server error"})
	}
}

func Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
