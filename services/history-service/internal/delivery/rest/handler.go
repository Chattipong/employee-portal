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
	Execute(ctx context.Context, caller usecase.Identity, rawDays string) (*usecase.HistoryResult, error)
}

type HistoryHandler struct{ get HistoryGetter }

func NewHistoryHandler(g HistoryGetter) *HistoryHandler { return &HistoryHandler{get: g} }

type itemResponse struct {
	ID        string    `json:"id"`
	FieldName string    `json:"field_name"`
	OldValue  *string   `json:"old_value"`
	NewValue  *string   `json:"new_value"`
	ChangedBy string    `json:"changed_by"`
	ChangedAt time.Time `json:"changed_at"`
}

type historyResponse struct {
	Days  int            `json:"days"`
	From  time.Time      `json:"from"`
	Items []itemResponse `json:"items"`
}

type errorResponse struct {
	Error string `json:"error"`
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
		c.JSON(http.StatusUnauthorized, errorResponse{"unauthenticated"})
		return
	}
	res, err := h.get.Execute(c.Request.Context(), *id, c.Query("days"))
	var invalid *domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		c.JSON(http.StatusBadRequest, errorResponse{invalid.Error()})
		return
	case err != nil:
		slog.Error("history request failed", "err", err)
		c.JSON(http.StatusInternalServerError, errorResponse{"internal server error"})
		return
	}
	items := make([]itemResponse, len(res.Entries)) // never null in JSON
	for i, e := range res.Entries {
		items[i] = itemResponse{ID: e.ID, FieldName: e.FieldName, OldValue: nullable(e.OldValue),
			NewValue: nullable(e.NewValue), ChangedBy: e.ChangedBy, ChangedAt: e.ChangedAt}
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, historyResponse{Days: res.Days, From: res.From, Items: items})
}

func Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
