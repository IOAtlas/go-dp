package cancellation

import "context"

func Watch(ctx context.Context, events <-chan string, handle func(context.Context, string)) error {
	for {
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case event, ok := <-events:
			if !ok {
				return nil
			}
			handle(ctx, event)
		}
	}
}
