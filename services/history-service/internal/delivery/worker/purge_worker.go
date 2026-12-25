// Package worker runs background jobs.
package worker

import (
	"context"
	"log/slog"
	"time"
)

type Purger interface {
	Execute(ctx context.Context) (int64, error)
}

// RunPurge deletes expired history now and then every interval, until ctx ends.
// A failure is logged and retried at the next tick.
func RunPurge(ctx context.Context, p Purger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if n, err := p.Execute(ctx); err != nil {
			slog.Error("history purge failed", "err", err)
		} else if n > 0 {
			slog.Info("old history deleted", "rows", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
