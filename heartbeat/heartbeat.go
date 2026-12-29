package heartbeat

import (
	"context"
	"time"
)

func Run(ctx context.Context, interval time.Duration, jobs <-chan func(context.Context)) <-chan struct{} {
	ticker := time.NewTicker(interval)
	pulse := make(chan struct{})
	go func() {
		defer close(pulse)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				select {
				case pulse <- struct{}{}:
				default:
				}
			case job, ok := <-jobs:
				if !ok {
					return
				}
				job(ctx)
			}
		}
	}()
	return pulse
}
