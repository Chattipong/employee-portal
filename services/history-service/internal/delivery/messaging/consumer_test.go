package messaging

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/employee-portal/history-service/internal/domain"
	kafkago "github.com/segmentio/kafka-go"
)

const goodJSON = `{"event_id":"11111111-1111-1111-1111-111111111111","event_type":"EmployeeProfileUpdated",
 "employee_id":"e0000000-0000-0000-0000-000000000001","changed_by":"c0000000-0000-0000-0000-000000000001",
 "occurred_at":"2026-12-24T12:41:35.583008Z",
 "changes":[{"field":"mobile_phone","old_value":"0811111111","new_value":"0899999999"}]}`

type fakeRecorder struct {
	mu    sync.Mutex
	got   []domain.Event
	fails int // transient failures before succeeding
}

func (f *fakeRecorder) Execute(_ context.Context, ev domain.Event) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fails > 0 {
		f.fails--
		return false, errors.New("db down")
	}
	if err := ev.Validate(); err != nil {
		return false, err
	}
	f.got = append(f.got, ev)
	return true, nil
}

type fakeReader struct {
	mu        sync.Mutex
	msgs      []kafkago.Message
	committed []int64
	done      chan struct{}
}

func newReader(vals ...string) *fakeReader {
	r := &fakeReader{done: make(chan struct{})}
	for i, v := range vals {
		r.msgs = append(r.msgs, kafkago.Message{Offset: int64(i), Value: []byte(v)})
	}
	return r
}

func (r *fakeReader) FetchMessage(ctx context.Context) (kafkago.Message, error) {
	r.mu.Lock()
	if len(r.msgs) > 0 {
		m := r.msgs[0]
		r.msgs = r.msgs[1:]
		r.mu.Unlock()
		return m, nil
	}
	r.mu.Unlock()
	<-ctx.Done()
	return kafkago.Message{}, ctx.Err()
}

func (r *fakeReader) CommitMessages(_ context.Context, ms ...kafkago.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, m := range ms {
		r.committed = append(r.committed, m.Offset)
	}
	return nil
}

func (r *fakeReader) committedCount() int { r.mu.Lock(); defer r.mu.Unlock(); return len(r.committed) }

func run(t *testing.T, c *Consumer, r *fakeReader, wantCommits int) {
	t.Helper()
	c.backoff = time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { c.Run(ctx); close(done) }()
	deadline := time.After(2 * time.Second)
	for r.committedCount() < wantCommits {
		select {
		case <-deadline:
			t.Fatalf("expected %d commits, got %d", wantCommits, r.committedCount())
		case <-time.After(2 * time.Millisecond):
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("consumer did not stop")
	}
}

func TestHandleDecodesEvent(t *testing.T) {
	rec := &fakeRecorder{}
	if err := NewConsumer(rec, nil).Handle(context.Background(), []byte(goodJSON)); err != nil || len(rec.got) != 1 {
		t.Fatalf("%v %d", err, len(rec.got))
	}
	ev := rec.got[0]
	if ev.Type != "EmployeeProfileUpdated" || len(ev.Changes) != 1 || ev.Changes[0].Field != "mobile_phone" ||
		ev.Changes[0].NewValue != "0899999999" || ev.OccurredAt.Year() != 2026 {
		t.Fatalf("%+v", ev)
	}
}

func TestConsumeCommitsAfterStoring(t *testing.T) {
	rec, r := &fakeRecorder{}, newReader(goodJSON)
	run(t, NewConsumer(rec, r), r, 1)
	if len(rec.got) != 1 || r.committed[0] != 0 {
		t.Fatalf("stored=%d committed=%v", len(rec.got), r.committed)
	}
}

func TestPoisonMessagesAreSkippedNotBlocking(t *testing.T) {
	rec := &fakeRecorder{}
	r := newReader("not json", `{"event_id":"x"}`, goodJSON) // bad JSON, invalid event, then a good one
	run(t, NewConsumer(rec, r), r, 3)
	if len(rec.got) != 1 || len(r.committed) != 3 {
		t.Fatalf("stored=%d committed=%v: bad messages must be committed so the partition is not blocked", len(rec.got), r.committed)
	}
}

func TestTransientFailureIsRetriedAndNotLost(t *testing.T) {
	rec, r := &fakeRecorder{fails: 3}, newReader(goodJSON)
	run(t, NewConsumer(rec, r), r, 1)
	if len(rec.got) != 1 {
		t.Fatalf("event lost after transient failures: stored=%d", len(rec.got))
	}
}

func TestNothingCommittedWhileFailing(t *testing.T) {
	rec, r := &fakeRecorder{fails: 1 << 30}, newReader(goodJSON)
	c := NewConsumer(rec, r)
	c.backoff = time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	c.Run(ctx)
	if r.committedCount() != 0 {
		t.Fatalf("offset committed although the event was never stored: %v", r.committed)
	}
}
