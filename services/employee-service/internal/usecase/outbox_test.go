package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/employee-portal/employee-service/internal/domain"
)

type fakeOutbox struct {
	pending []domain.OutboxMessage
	sent    []string
}

// Same contract as the Postgres version: only mark SENT when publish succeeds.
func (f *fakeOutbox) PublishPending(ctx context.Context, limit int, publish func(context.Context, []domain.OutboxMessage) error) (int, error) {
	n := min(limit, len(f.pending))
	if n == 0 {
		return 0, nil
	}
	batch := f.pending[:n]
	if err := publish(ctx, batch); err != nil {
		return 0, err
	}
	for _, m := range batch {
		f.sent = append(f.sent, m.ID)
	}
	f.pending = f.pending[n:]
	return n, nil
}

type fakePublisher struct {
	got []domain.OutboxMessage
	err error
}

func (f *fakePublisher) Publish(_ context.Context, msgs []domain.OutboxMessage) error {
	if f.err != nil {
		return f.err
	}
	f.got = append(f.got, msgs...)
	return nil
}

func TestPublishOutbox(t *testing.T) {
	o := &fakeOutbox{pending: []domain.OutboxMessage{{ID: "1"}, {ID: "2"}, {ID: "3"}}}
	p := &fakePublisher{}
	uc := NewPublishOutboxUseCase(o, p, 2)

	if n, err := uc.Execute(context.Background()); n != 2 || err != nil {
		t.Fatalf("first batch: %d %v", n, err)
	}
	if n, _ := uc.Execute(context.Background()); n != 1 {
		t.Fatalf("second batch: %d", n)
	}
	if n, _ := uc.Execute(context.Background()); n != 0 || len(p.got) != 3 || len(o.sent) != 3 {
		t.Fatalf("drained: n=%d published=%d sent=%d", n, len(p.got), len(o.sent))
	}
}

func TestPublishOutboxFailureLeavesEventsPending(t *testing.T) {
	boom := errors.New("kafka down")
	o := &fakeOutbox{pending: []domain.OutboxMessage{{ID: "1"}}}
	n, err := NewPublishOutboxUseCase(o, &fakePublisher{err: boom}, 10).Execute(context.Background())
	if n != 0 || !errors.Is(err, boom) || len(o.sent) != 0 || len(o.pending) != 1 {
		t.Fatalf("n=%d err=%v sent=%v pending=%d", n, err, o.sent, len(o.pending))
	}
}

func TestBatchSizeDefault(t *testing.T) {
	if got := NewPublishOutboxUseCase(nil, nil, 0).BatchSize(); got != 50 {
		t.Fatalf("default batch = %d", got)
	}
}
