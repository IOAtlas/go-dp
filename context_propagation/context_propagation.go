package contextpropagation

import "context"

type requestIDKey struct{}

func RequestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey{}).(string)
	return id, ok
}

func Handle(ctx context.Context, id string, next func(context.Context) error) error {
	return next(context.WithValue(ctx, requestIDKey{}, id))
}
