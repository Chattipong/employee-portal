package worker

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type fakeUC struct {
	calls   atomic.Int32
	results []int // n per call; error when -1
	batch   int
}

func (f *fakeUC) BatchSize() int { return f.batch }
func (f *fakeUC) Execute(ctx context.Context) (int, error) {
	i := int(f.calls.Add(1)) - 1
	if i >= len(f.results) {
		return 0, nil
	}
	if f.results[i] < 0 {
		return 0, errors.New("boom")
	}
	return f.results[i], nil
}

func TestRunOutboxStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { RunOutbox(ctx, &fakeUC{batch: 10}, 5*time.Millisecond); close(done) }()
	time.Sleep(30 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop after cancel")
	}
}

func TestRunOutboxDrainsFullBatchesWithoutWaiting(t *testing.T) {
	uc := &fakeUC{batch: 2, results: []int{2, 2, 2, 1}} // three full batches then a partial one
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go RunOutbox(ctx, uc, time.Hour) // a long interval proves full batches are not delayed
	deadline := time.After(time.Second)
	for uc.calls.Load() < 4 {
		select {
		case <-deadline:
			t.Fatalf("full batches must be drained immediately, calls=%d", uc.calls.Load())
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func TestRunOutboxRetriesAfterError(t *testing.T) {
	uc := &fakeUC{batch: 10, results: []int{-1, 1}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go RunOutbox(ctx, uc, 5*time.Millisecond)
	deadline := time.After(2 * time.Second)
	for uc.calls.Load() < 2 {
		select {
		case <-deadline:
			t.Fatal("worker must retry after an error")
		case <-time.After(5 * time.Millisecond):
		}
	}
}
