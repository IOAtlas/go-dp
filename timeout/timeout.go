package timeout

import (
	"context"
	"io"
	"time"
)

func Receive[T any](ctx context.Context, in <-chan T, limit time.Duration) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	select {
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	case v, ok := <-in:
		if !ok {
			return v, io.EOF
		}
		return v, nil
	}
}
