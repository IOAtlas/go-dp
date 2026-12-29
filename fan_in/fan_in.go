package fanin

import (
	"context"
	"sync"
)

func Merge[T any](ctx context.Context, streams ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	for _, stream := range streams {
		wg.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return
				case v, ok := <-stream:
					if !ok {
						return
					}
					select {
					case out <- v:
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
