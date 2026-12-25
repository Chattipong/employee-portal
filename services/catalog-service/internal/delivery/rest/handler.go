package rest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/employee-portal/catalog-service/internal/domain"
	"github.com/gin-gonic/gin"
)

const maxBodyBytes = 16 << 10

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type SkillLister interface {
	Execute(ctx context.Context, includeInactive bool) ([]domain.Skill, error)
}
type SkillPageLister interface {
	Execute(ctx context.Context, page, pageSize int, search string) (*domain.SkillPage, error)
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
	skillPages  SkillPageLister
	createSkill SkillCreator
	updateSkill SkillUpdater
	listDepts   DepartmentLister
	listPos     PositionLister
	org         OrgAdmin
}

func NewCatalogHandler(ls SkillLister, sp SkillPageLister, cs SkillCreator, us SkillUpdater, ld DepartmentLister, lp PositionLister, org OrgAdmin) *CatalogHandler {
	return &CatalogHandler{ls, sp, cs, us, ld, lp, org}
}

// includeInactive parses ?include_inactive (default false); invalid -> 400.
func includeInactive(c *gin.Context) (bool, bool) {
	switch strings.ToLower(c.Query("include_inactive")) {
	case "", "false", "0":
		return false, true
	case "true", "1":
		return true, true
	}
	respondError(c, http.StatusBadRequest, "include_inactive: must be true or false")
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
	respond(c, http.StatusOK, toSkills(list))
}

// intQuery reads an optional integer query parameter; a malformed one is a 400.
func intQuery(c *gin.Context, name string, def int) (int, bool) {
	raw := c.Query(name)
	if raw == "" {
		return def, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		respondError(c, http.StatusBadRequest, name+": must be a number")
		return 0, false
	}
	return n, true
}

// ListSkillsPage is the admin view: all skills, inactive included, newest first.
func (h *CatalogHandler) ListSkillsPage(c *gin.Context) {
	page, ok := intQuery(c, "page", 1)
	if !ok {
		return
	}
	size, ok := intQuery(c, "pageSize", domain.DefaultPageSize)
	if !ok {
		return
	}
	res, err := h.skillPages.Execute(c.Request.Context(), page, size, c.Query("search"))
	if err != nil {
		fail(c, err)
		return
	}
	respondPage(c, toSkills(res.Items), res.Page, res.PageSize, res.Total)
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
	respond(c, http.StatusCreated, toSkill(*s))
}

func (h *CatalogHandler) UpdateSkill(c *gin.Context) {
	id := c.Param("skillId")
	if !uuidPattern.MatchString(id) {
		respondError(c, http.StatusBadRequest, "skillId: must be a valid id")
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
	respond(c, http.StatusOK, toSkill(*s))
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
	respond(c, http.StatusOK, toDepartments(list))
}

func (h *CatalogHandler) ListPositions(c *gin.Context) {
	inc, ok := includeInactive(c)
	if !ok {
		return
	}
	dept := strings.ToLower(c.Query("department_id"))
	if dept != "" && !uuidPattern.MatchString(dept) {
		respondError(c, http.StatusBadRequest, "department_id: must be a valid id")
		return
	}
	list, err := h.listPos.Execute(c.Request.Context(), dept, inc)
	if err != nil {
		fail(c, err)
		return
	}
	respond(c, http.StatusOK, toPositions(list))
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
		respondError(c, http.StatusBadRequest, "field "+strings.Trim(field, `"`)+" is not allowed")
	} else {
		respondError(c, http.StatusBadRequest, "invalid request body")
	}
	return false
}

func fail(c *gin.Context, err error) {
	var invalid *domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		respondError(c, http.StatusBadRequest, invalid.Error())
	case errors.Is(err, domain.ErrNotFound):
		respondError(c, http.StatusNotFound, "not found")
	case errors.Is(err, domain.ErrInUse):
		respondError(c, http.StatusConflict, domain.ErrInUse.Error())
	case errors.Is(err, domain.ErrConflict):
		respondError(c, http.StatusConflict, domain.ErrConflict.Error())
	default:
		slog.Error("request failed", "err", err)
		respondError(c, http.StatusInternalServerError, "internal server error")
	}
}

func Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
