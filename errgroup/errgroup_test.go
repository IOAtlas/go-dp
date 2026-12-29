package errgroup

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestFetchAll(t *testing.T) {
	values, err := FetchAll(t.Context(),
		func(context.Context) (string, error) { return "name", nil },
		func(context.Context) (string, error) { return "price", nil },
	)
	if err != nil || !slices.Equal(values, []string{"name", "price"}) {
		t.Fatal(values, err)
	}
}

func TestErrorCancelsSiblings(t *testing.T) {
	failed := errors.New("query failed")
	stopped := false
	_, err := FetchAll(t.Context(), func(ctx context.Context) (string, error) {
		<-ctx.Done()
		stopped = true
		return "", ctx.Err()
	}, func(context.Context) (string, error) { return "", failed })
	if err != failed || !stopped {
		t.Fatal(err, stopped)
	}
}
