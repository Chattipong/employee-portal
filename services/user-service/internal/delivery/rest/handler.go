package rest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/employee-portal/user-service/internal/domain"
	"github.com/employee-portal/user-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

const (
	maxBodyBytes  = 16 << 10
	maxPhotoField = domain.MaxPhotoBytes
	// multipart envelope overhead allowed on top of the photo itself
	maxUploadBody = domain.MaxPhotoBytes + 64<<10
)

type ProfileGetter interface {
	Execute(ctx context.Context, caller usecase.Identity) (*domain.User, error)
}

type ProfileUpdater interface {
	Execute(ctx context.Context, caller usecase.Identity, in domain.ProfileUpdate) (*domain.User, error)
}

type SkillsUpdater interface {
	Execute(ctx context.Context, caller usecase.Identity, skillIDs []string) (*domain.User, error)
}

type PhotoUploader interface {
	Execute(ctx context.Context, caller usecase.Identity, data []byte) (*domain.User, error)
}

type ProfileHandler struct {
	get      ProfileGetter
	update   ProfileUpdater
	skills   SkillsUpdater
	photo    PhotoUploader
	photoURL func(key string) string
}

func NewProfileHandler(get ProfileGetter, update ProfileUpdater, skills SkillsUpdater, photo PhotoUploader, photoURL func(string) string) *ProfileHandler {
	return &ProfileHandler{get: get, update: update, skills: skills, photo: photo, photoURL: photoURL}
}

func (h *ProfileHandler) Get(c *gin.Context) {
	id, ok := caller(c)
	if !ok {
		return
	}
	u, err := h.get.Execute(c.Request.Context(), *id)
	h.respond(c, u, err)
}

func (h *ProfileHandler) Patch(c *gin.Context) {
	id, ok := caller(c)
	if !ok {
		return
	}
	var req updateProfileRequest
	if !decodeStrict(c, &req) {
		return
	}
	u, err := h.update.Execute(c.Request.Context(), *id,
		domain.ProfileUpdate{MobilePhone: req.MobilePhone, Address: req.Address,
			DepartmentID: req.DepartmentID, PositionID: req.PositionID})
	h.respond(c, u, err)
}

func (h *ProfileHandler) PutSkills(c *gin.Context) {
	id, ok := caller(c)
	if !ok {
		return
	}
	var req updateSkillsRequest
	if !decodeStrict(c, &req) {
		return
	}
	if req.SkillIDs == nil {
		respondError(c, http.StatusBadRequest, "skillIds is required (use [] to clear)")
		return
	}
	u, err := h.skills.Execute(c.Request.Context(), *id, req.SkillIDs)
	h.respond(c, u, err)
}

func (h *ProfileHandler) PutPhoto(c *gin.Context) {
	id, ok := caller(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadBody)
	file, _, err := c.Request.FormFile("photo")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			respondError(c, http.StatusRequestEntityTooLarge, "file must be at most 5 MB")
			return
		}
		respondError(c, http.StatusBadRequest, "multipart field \"photo\" is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxPhotoField+1))
	if err != nil {
		respondError(c, http.StatusBadRequest, "could not read upload")
		return
	}
	u, err := h.photo.Execute(c.Request.Context(), *id, data)
	h.respond(c, u, err)
}

func caller(c *gin.Context) (*usecase.Identity, bool) {
	id, ok := IdentityFrom(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "unauthenticated")
	}
	return id, ok
}

// decodeStrict rejects unknown fields (first_name, id, ...) instead of ignoring them.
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
		respondError(c, http.StatusBadRequest, "field "+strings.Trim(field, `"`)+" cannot be updated")
	} else {
		respondError(c, http.StatusBadRequest, "invalid request body")
	}
	return false
}

func (h *ProfileHandler) respond(c *gin.Context, u *domain.User, err error) {
	var invalid *domain.ValidationError
	switch {
	case err == nil:
		c.Header("Cache-Control", "no-store")
		respond(c, http.StatusOK, toProfile(u, h.photoURL))
	case errors.As(err, &invalid):
		respondError(c, http.StatusBadRequest, invalid.Error())
	case errors.Is(err, domain.ErrNoChanges):
		respondError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrUserNotFound):
		respondError(c, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrCatalogUnavailable):
		slog.Error("catalog unavailable", "err", err)
		respondError(c, http.StatusServiceUnavailable, "catalog is unavailable, try again later")
	default:
		slog.Error("profile request failed", "err", err)
		respondError(c, http.StatusInternalServerError, "internal server error")
	}
}

func Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
