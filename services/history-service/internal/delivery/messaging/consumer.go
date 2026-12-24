// Package messaging is the Kafka delivery layer: it turns broker messages
// into use case calls. It holds no business rules.
package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/employee-portal/history-service/internal/domain"
	kafkago "github.com/segmentio/kafka-go"
)

// EventRecorder is satisfied by *usecase.RecordEventUseCase.
type EventRecorder interface {
	Execute(ctx context.Context, ev domain.Event) (bool, error)
}

// Reader is satisfied by *kafka.Reader (consumer group, manual commit).
type Reader interface {
	FetchMessage(ctx context.Context) (kafkago.Message, error)
	CommitMessages(ctx context.Context, msgs ...kafkago.Message) error
}

type eventDTO struct {
	EventID    string    `json:"event_id"`
	EventType  string    `json:"event_type"`
	EmployeeID string    `json:"employee_id"`
	ChangedBy  string    `json:"changed_by"`
	OccurredAt time.Time `json:"occurred_at"`
	Changes    []struct {
		Field    string `json:"field"`
		OldValue string `json:"old_value"`
		NewValue string `json:"new_value"`
	} `json:"changes"`
}

type Consumer struct {
	recorder EventRecorder
	reader   Reader
	backoff  time.Duration
}

func NewConsumer(rec EventRecorder, r Reader) *Consumer {
	return &Consumer{recorder: rec, reader: r, backoff: time.Second}
}

// permanent means retrying cannot help (bad JSON / invalid event).
func permanent(err error) bool {
	var v *domain.ValidationError
	var syn *json.SyntaxError
	var typ *json.UnmarshalTypeError
	return errors.As(err, &v) || errors.As(err, &syn) || errors.As(err, &typ)
}

// Handle decodes one message and records it. Duplicates are not an error.
func (c *Consumer) Handle(ctx context.Context, value []byte) error {
	var dto eventDTO
	if err := json.Unmarshal(value, &dto); err != nil {
		return err
	}
	ev := domain.Event{ID: dto.EventID, Type: dto.EventType, EmployeeID: dto.EmployeeID,
		ChangedBy: dto.ChangedBy, OccurredAt: dto.OccurredAt}
	for _, ch := range dto.Changes {
		ev.Changes = append(ev.Changes, domain.Change{Field: ch.Field, OldValue: ch.OldValue, NewValue: ch.NewValue})
	}
	recorded, err := c.recorder.Execute(ctx, ev)
	if err != nil {
		return err
	}
	if !recorded {
		slog.Info("duplicate event skipped", "event_id", ev.ID)
	}
	return nil
}

// Run consumes until ctx is cancelled. The offset is committed only after the
// message was stored (or is permanently unprocessable), so a crash or database
// outage never loses an event: transient failures are retried in place.
func (c *Consumer) Run(ctx context.Context) {
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Error("kafka fetch failed", "err", err)
			if !sleep(ctx, c.backoff) {
				return
			}
			continue
		}
		if !c.process(ctx, msg) {
			return
		}
	}
}

// process returns false only when ctx was cancelled.
func (c *Consumer) process(ctx context.Context, msg kafkago.Message) bool {
	for {
		err := c.Handle(ctx, msg.Value)
		if err != nil && permanent(err) {
			slog.Error("dropping invalid event", "err", err, "partition", msg.Partition, "offset", msg.Offset)
			err = nil // skip it, but still commit so the partition is not blocked
		}
		if err == nil {
			err = c.reader.CommitMessages(ctx, msg)
		}
		if err == nil {
			return true
		}
		if ctx.Err() != nil {
			return false
		}
		slog.Error("event processing failed, retrying", "err", err, "offset", msg.Offset)
		if !sleep(ctx, c.backoff) {
			return false
		}
	}
}

func sleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
