package bridgechannel

import "context"

func Bridge[T any](ctx context.Context, streams <-chan (<-chan T)) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for {
			var stream <-chan T
			select {
			case <-ctx.Done():
				return
			case next, ok := <-streams:
				if !ok {
					return
				}
				stream = next
			}
			for stream != nil {
				select {
				case <-ctx.Done():
					return
				case v, ok := <-stream:
					if !ok {
						stream = nil
						continue
					}
					select {
					case out <- v:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}()
	return out
}
