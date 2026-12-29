package errgroup

import (
	"context"

	"golang.org/x/sync/errgroup"
)

type Query func(context.Context) (string, error)

func FetchAll(ctx context.Context, queries ...Query) ([]string, error) {
	group, ctx := errgroup.WithContext(ctx)
	results := make([]string, len(queries))
	for i, query := range queries {
		group.Go(func() error {
			value, err := query(ctx)
			if err != nil {
				return err
			}
			results[i] = value
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return results, nil
}
