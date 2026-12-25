// Package usecase contains application rules. It depends only on domain.
package usecase

import (
	"context"
	"time"

	"github.com/employee-portal/history-service/internal/domain"
)

type Identity struct {
	UserID string
	Role   string
}

type TokenParser interface {
	Parse(raw string) (*Identity, error)
}

type IDGenerator interface{ NewID() string }

type Clock func() time.Time

type VerifyTokenUseCase struct{ tokens TokenParser }

func NewVerifyTokenUseCase(t TokenParser) *VerifyTokenUseCase { return &VerifyTokenUseCase{tokens: t} }

func (uc *VerifyTokenUseCase) Execute(raw string) (*Identity, error) { return uc.tokens.Parse(raw) }

// RecordEventUseCase stores an event's changes exactly once (idempotent).
type RecordEventUseCase struct {
	repo domain.HistoryRepository
	ids  IDGenerator
}

func NewRecordEventUseCase(r domain.HistoryRepository, ids IDGenerator) *RecordEventUseCase {
	return &RecordEventUseCase{repo: r, ids: ids}
}

// Execute returns recorded=false for a duplicate delivery. A *ValidationError
// means the event is permanently bad; any other error is transient.
func (uc *RecordEventUseCase) Execute(ctx context.Context, ev domain.Event) (recorded bool, err error) {
	if err := ev.Validate(); err != nil {
		return false, err
	}
	return uc.repo.Record(ctx, ev.ID, ev.Entries(uc.ids.NewID))
}

type HistoryResult struct {
	Days    int
	From    time.Time
	Page    domain.Page
	Total   int
	Entries []domain.Entry
}

type GetHistoryUseCase struct {
	repo domain.HistoryRepository
	now  Clock
	days int
}

func NewGetHistoryUseCase(r domain.HistoryRepository, now Clock, retentionDays int) *GetHistoryUseCase {
	return &GetHistoryUseCase{repo: r, now: now, days: retentionDays}
}

// Execute returns one page of the caller's own changes within the retention
// window. The window also applies before the purge has removed older rows.
func (uc *GetHistoryUseCase) Execute(ctx context.Context, caller Identity, rawPage, rawSize string) (*HistoryResult, error) {
	page, err := domain.ResolvePage(rawPage, rawSize)
	if err != nil {
		return nil, err
	}
	from := domain.RetentionCutoff(uc.now(), uc.days)
	entries, total, err := uc.repo.ListSince(ctx, caller.UserID, from, page)
	if err != nil {
		return nil, err
	}
	return &HistoryResult{Days: uc.days, From: from, Page: page, Total: total, Entries: entries}, nil
}

// PurgeHistoryUseCase permanently deletes history older than the retention window.
type PurgeHistoryUseCase struct {
	repo domain.HistoryRepository
	now  Clock
	days int
}

func NewPurgeHistoryUseCase(r domain.HistoryRepository, now Clock, retentionDays int) *PurgeHistoryUseCase {
	return &PurgeHistoryUseCase{repo: r, now: now, days: retentionDays}
}

func (uc *PurgeHistoryUseCase) Execute(ctx context.Context) (int64, error) {
	return uc.repo.DeleteBefore(ctx, domain.RetentionCutoff(uc.now(), uc.days))
}
