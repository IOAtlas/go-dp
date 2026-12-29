package futurepromise

import (
	"context"
	"errors"
	"testing"
)

func TestAwait(t *testing.T) {
	release := make(chan struct{})
	f := Async(func() (int, error) {
		<-release
		return 42, nil
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := f.Await(ctx); err != context.Canceled {
		t.Fatal(err)
	}
	close(release)
	for range 2 {
		if v, err := f.Await(t.Context()); v != 42 || err != nil {
			t.Fatal(v, err)
		}
	}
}

func TestFailure(t *testing.T) {
	want := errors.New("failed")
	f := Async(func() (int, error) { return 0, want })
	if _, err := f.Await(t.Context()); err != want {
		t.Fatal(err)
	}
}
