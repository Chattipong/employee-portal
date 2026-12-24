// Package worker contains background drivers (not HTTP).
package worker

import (
	"context"
	"log/slog"
	"time"
)

// Publisher is satisfied by *usecase.PublishOutboxUseCase.
type Publisher interface {
	Execute(ctx context.Context) (int, error)
	BatchSize() int
}

const maxBackoff = 30 * time.Second

// RunOutbox publishes pending outbox events until ctx is cancelled. A full
// batch is followed immediately by another; failures back off exponentially.
func RunOutbox(ctx context.Context, uc Publisher, interval time.Duration) {
	wait := interval
	for {
		n, err := uc.Execute(ctx)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			wait = min(wait*2, maxBackoff)
			slog.Error("outbox publish failed", "err", err, "retry_in", wait.String())
		default:
			wait = interval
			if n > 0 {
				slog.Info("outbox published", "events", n)
			}
			if n >= uc.BatchSize() {
				continue // more may be waiting
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
