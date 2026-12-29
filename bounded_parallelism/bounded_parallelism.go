package boundedparallelism

import (
	"context"
	"errors"

	"golang.org/x/sync/errgroup"
)

func Map[T, R any](ctx context.Context, limit int, items []T, fn func(context.Context, T) (R, error)) ([]R, error) {
	if limit < 1 {
		return nil, errors.New("limit must be positive")
	}
	group, work := errgroup.WithContext(ctx)
	group.SetLimit(limit)
	results := make([]R, len(items))
	for i, item := range items {
		if work.Err() != nil {
			break
		}
		group.Go(func() error {
			if err := work.Err(); err != nil {
				return err
			}
			v, err := fn(work, item)
			results[i] = v
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return results, nil
}
