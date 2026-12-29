package fanout

import "context"

func Split[T any](ctx context.Context, in <-chan T, n int) []<-chan T {
	if n < 1 {
		panic("branch count must be positive")
	}
	branches := make([]<-chan T, n)
	for i := range branches {
		out := make(chan T)
		branches[i] = out
		go func() {
			defer close(out)
			for {
				select {
				case <-ctx.Done():
					return
				case v, ok := <-in:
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
		}()
	}
	return branches
}
