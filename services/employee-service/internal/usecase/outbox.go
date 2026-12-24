package usecase

import (
	"context"

	"github.com/employee-portal/employee-service/internal/domain"
)

// EventPublisher sends outbox messages to the message broker.
type EventPublisher interface {
	Publish(ctx context.Context, msgs []domain.OutboxMessage) error
}

type PublishOutboxUseCase struct {
	outbox    domain.OutboxRepository
	publisher EventPublisher
	batchSize int
}

func NewPublishOutboxUseCase(o domain.OutboxRepository, p EventPublisher, batchSize int) *PublishOutboxUseCase {
	if batchSize <= 0 {
		batchSize = 50
	}
	return &PublishOutboxUseCase{outbox: o, publisher: p, batchSize: batchSize}
}

func (uc *PublishOutboxUseCase) BatchSize() int { return uc.batchSize }

// Execute publishes one batch and returns how many events were sent.
func (uc *PublishOutboxUseCase) Execute(ctx context.Context) (int, error) {
	return uc.outbox.PublishPending(ctx, uc.batchSize, uc.publisher.Publish)
}
