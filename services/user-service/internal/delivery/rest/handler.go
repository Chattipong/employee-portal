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
	Execute(ctx context.Context, caller usecase.Identity) (*domain.Employee, error)
}

type ProfileUpdater interface {
	Execute(ctx context.Context, caller usecase.Identity, in domain.ContactUpdate) (*domain.Employee, error)
}

type SkillsUpdater interface {
	Execute(ctx context.Context, caller usecase.Identity, skillIDs []string) (*domain.Employee, error)
}

type PhotoUploader interface {
	Execute(ctx context.Context, caller usecase.Identity, data []byte) (*domain.Employee, error)
}

type ProfileHandler struct {
	get      ProfileGetter
	update   ProfileUpdater
	skills   SkillsUpdater
	photo    PhotoUploader
	photoURL func(key string) string
	me       MeGetter // supplies the account email for the read model
}

func NewProfileHandler(get ProfileGetter, update ProfileUpdater, skills SkillsUpdater, photo PhotoUploader, photoURL func(string) string, me MeGetter) *ProfileHandler {
	return &ProfileHandler{get: get, update: update, skills: skills, photo: photo, photoURL: photoURL, me: me}
}

func (h *ProfileHandler) Get(c *gin.Context) {
	id, ok := caller(c)
	if !ok {
		return
	}
	e, err := h.get.Execute(c.Request.Context(), *id)
	h.respond(c, *id, e, err)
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
	e, err := h.update.Execute(c.Request.Context(), *id,
		domain.ContactUpdate{MobilePhone: req.MobilePhone, Address: req.Address})
	h.respond(c, *id, e, err)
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
		c.JSON(http.StatusBadRequest, errorResponse{"skill_ids is required (use [] to clear)"})
		return
	}
	e, err := h.skills.Execute(c.Request.Context(), *id, req.SkillIDs)
	h.respond(c, *id, e, err)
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
			c.JSON(http.StatusRequestEntityTooLarge, errorResponse{"file must be at most 5 MB"})
			return
		}
		c.JSON(http.StatusBadRequest, errorResponse{"multipart field \"photo\" is required"})
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxPhotoField+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{"could not read upload"})
		return
	}
	e, err := h.photo.Execute(c.Request.Context(), *id, data)
	h.respond(c, *id, e, err)
}

func caller(c *gin.Context) (*usecase.Identity, bool) {
	id, ok := IdentityFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, errorResponse{"unauthenticated"})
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
		c.JSON(http.StatusBadRequest, errorResponse{"field " + strings.Trim(field, `"`) + " cannot be updated"})
	} else {
		c.JSON(http.StatusBadRequest, errorResponse{"invalid request body"})
	}
	return false
}

func (h *ProfileHandler) respond(c *gin.Context, id usecase.Identity, e *domain.Employee, err error) {
	var invalid *domain.ValidationError
	switch {
	case err == nil:
		u, uerr := h.me.Execute(c.Request.Context(), id)
		if uerr != nil {
			slog.Error("profile: reading account email failed", "err", uerr)
			c.JSON(http.StatusInternalServerError, errorResponse{"internal server error"})
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, toProfile(e, u.Email.String(), h.photoURL))
	case errors.As(err, &invalid):
		c.JSON(http.StatusBadRequest, errorResponse{invalid.Error()})
	case errors.Is(err, domain.ErrNoChanges):
		c.JSON(http.StatusBadRequest, errorResponse{err.Error()})
	case errors.Is(err, domain.ErrEmployeeNotFound):
		c.JSON(http.StatusNotFound, errorResponse{err.Error()})
	case errors.Is(err, domain.ErrCatalogUnavailable):
		slog.Error("catalog unavailable", "err", err)
		c.JSON(http.StatusServiceUnavailable, errorResponse{"skill catalog is unavailable, try again later"})
	default:
		slog.Error("profile request failed", "err", err)
		c.JSON(http.StatusInternalServerError, errorResponse{"internal server error"})
	}
}

func Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
