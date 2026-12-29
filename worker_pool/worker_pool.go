package workerpool

import (
	"context"
	"sync"
)

func Start[T, R any](ctx context.Context, workers int, jobs <-chan T, handle func(context.Context, T) R) <-chan R {
	if workers < 1 {
		panic("worker count must be positive")
	}
	out := make(chan R)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					result := handle(ctx, job)
					select {
					case out <- result:
					case <-ctx.Done():
						return
					}
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
