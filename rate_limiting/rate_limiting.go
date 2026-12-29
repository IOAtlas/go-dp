package ratelimiting

import (
	"context"
	"errors"
	"time"
)

func Process(ctx context.Context, interval time.Duration, requests []string, send func(string)) error {
	if interval <= 0 {
		return errors.New("interval must be positive")
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for i, req := range requests {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		send(req)
	}
	return nil
}
