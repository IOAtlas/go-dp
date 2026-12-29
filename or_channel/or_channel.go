package orchannel

import (
	"context"
	"sync"
)

func Any(ctx context.Context, signals ...<-chan struct{}) <-chan struct{} {
	done := make(chan struct{})
	var once sync.Once
	if len(signals) == 0 {
		close(done)
		return done
	}
	for _, signal := range signals {
		go func() {
			select {
			case <-ctx.Done():
			case <-signal:
			case <-done:
				return
			}
			once.Do(func() { close(done) })
		}()
	}
	return done
}
