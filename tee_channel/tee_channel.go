package teechannel

import "context"

func Tee[T any](ctx context.Context, in <-chan T) (<-chan T, <-chan T) {
	left, right := make(chan T), make(chan T)
	go func() {
		defer close(left)
		defer close(right)
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-in:
				if !ok {
					return
				}
				// 发送成功后把该分支设为 nil，使第二次 select 只向另一端发送。
				a, b := left, right
				for range 2 {
					select {
					case a <- v:
						a = nil
					case b <- v:
						b = nil
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}()
	return left, right
}
