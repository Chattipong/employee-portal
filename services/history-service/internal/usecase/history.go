// Package usecase contains application rules. It depends only on domain.
package usecase

import (
	"context"
	"time"

	"github.com/employee-portal/history-service/internal/domain"
)

type Identity struct {
	UserID     string
	EmployeeID string
	Role       string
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
	Entries []domain.Entry
}

type GetHistoryUseCase struct {
	repo        domain.HistoryRepository
	now         Clock
	defaultDays int
}

func NewGetHistoryUseCase(r domain.HistoryRepository, now Clock, defaultDays int) *GetHistoryUseCase {
	return &GetHistoryUseCase{repo: r, now: now, defaultDays: defaultDays}
}

// Execute returns the caller's own changes within the window; rawDays is the
// raw query value ("" = configured default).
func (uc *GetHistoryUseCase) Execute(ctx context.Context, caller Identity, rawDays string) (*HistoryResult, error) {
	days, err := domain.ResolveDays(rawDays, uc.defaultDays)
	if err != nil {
		return nil, err
	}
	from := uc.now().UTC().AddDate(0, 0, -days)
	entries, err := uc.repo.ListSince(ctx, caller.EmployeeID, from)
	if err != nil {
		return nil, err
	}
	return &HistoryResult{Days: days, From: from, Entries: entries}, nil
}
