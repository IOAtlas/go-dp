package generator

import "context"

// Range 按顺序生成 [start, end) 中的整数。
func Range(ctx context.Context, start, end int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := start; i < end; i++ {
			select {
			case <-ctx.Done():
				return
			case out <- i:
			}
		}
	}()
	return out
}
