package app

import (
	"context"
	"time"
)

type LoopFunc func(context.Context) error

func RunEvery(ctx context.Context, interval time.Duration, run LoopFunc) error {
	if interval <= 0 {
		interval = time.Second
	}
	if err := run(ctx); err != nil {
		return err
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := run(ctx); err != nil {
				return err
			}
		}
	}
}
