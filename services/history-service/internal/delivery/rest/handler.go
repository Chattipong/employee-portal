// Package rest is the HTTP delivery layer (Gin); no business rules here.
package rest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/employee-portal/history-service/internal/domain"
	"github.com/employee-portal/history-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type HistoryGetter interface {
	Execute(ctx context.Context, caller usecase.Identity, rawPage, rawSize string) (*usecase.HistoryResult, error)
}

type HistoryHandler struct{ get HistoryGetter }

func NewHistoryHandler(g HistoryGetter) *HistoryHandler { return &HistoryHandler{get: g} }

type itemResponse struct {
	ID        string    `json:"id"`
	FieldName string    `json:"fieldName"`
	OldValue  *string   `json:"oldValue"`
	NewValue  *string   `json:"newValue"`
	ChangedBy string    `json:"changedBy"`
	ChangedAt time.Time `json:"changedAt"`
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (h *HistoryHandler) Get(c *gin.Context) {
	id, ok := IdentityFrom(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "unauthenticated")
		return
	}
	res, err := h.get.Execute(c.Request.Context(), *id, c.Query("page"), c.Query("pageSize"))
	var invalid *domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		respondError(c, http.StatusBadRequest, invalid.Error())
		return
	case err != nil:
		slog.Error("history request failed", "err", err)
		respondError(c, http.StatusInternalServerError, "internal server error")
		return
	}
	items := make([]itemResponse, len(res.Entries)) // never null in JSON
	for i, e := range res.Entries {
		items[i] = itemResponse{ID: e.ID, FieldName: e.FieldName, OldValue: nullable(e.OldValue),
			NewValue: nullable(e.NewValue), ChangedBy: e.ChangedBy, ChangedAt: e.ChangedAt}
	}
	c.Header("Cache-Control", "no-store")
	respondPage(c, items, res.Page.Number, res.Page.Size, res.Total)
}

func Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
