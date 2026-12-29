package semaphore

import (
	"context"
	"errors"
	"testing"
)

func TestBudget(t *testing.T) {
	budget := New(3)
	failure := errors.New("failed")
	err := budget.Do(t.Context(), 2, func() error {
		if err := budget.Do(t.Context(), 1, func() error { return nil }); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := budget.Do(ctx, 2, func() error { return nil }); err != context.Canceled {
			t.Fatal(err)
		}
		return failure
	})
	if err != failure {
		t.Fatal(err)
	}
	if err := budget.Do(t.Context(), 3, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := budget.Do(t.Context(), 4, nil); err == nil {
		t.Fatal("oversized work accepted")
	}
}
