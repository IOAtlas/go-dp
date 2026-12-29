package semaphore

import (
	"context"
	"errors"

	"golang.org/x/sync/semaphore"
)

type Budget struct {
	capacity int64
	sem      *semaphore.Weighted
}

func New(capacity int64) *Budget {
	if capacity < 1 {
		panic("capacity must be positive")
	}
	return &Budget{capacity, semaphore.NewWeighted(capacity)}
}

func (b *Budget) Do(ctx context.Context, cost int64, work func() error) error {
	if cost < 1 || cost > b.capacity {
		return errors.New("invalid resource cost")
	}
	if err := b.sem.Acquire(ctx, cost); err != nil {
		return err
	}
	defer b.sem.Release(cost)
	return work()
}
