package futurepromise

import "context"

type Future[T any] struct {
	done  chan struct{}
	value T
	err   error
}

func Async[T any](fn func() (T, error)) *Future[T] {
	f := &Future[T]{done: make(chan struct{})}
	go func() {
		f.value, f.err = fn()
		// 先写结果再关闭通道，让所有等待者都能读到完整的结果。
		close(f.done)
	}()
	return f
}

func (f *Future[T]) Await(ctx context.Context) (T, error) {
	select {
	case <-f.done:
		return f.value, f.err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}
