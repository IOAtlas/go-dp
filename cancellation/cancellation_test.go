package cancellation

import (
	"context"
	"errors"
	"testing"
)

func TestStopAll(t *testing.T) {
	ctx, stop := context.WithCancelCause(t.Context())
	reason := errors.New("session ended")
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- Watch(ctx, make(chan string), func(context.Context, string) {}) }()
	}
	stop(reason)
	for range 2 {
		if err := <-results; err != reason {
			t.Fatal(err)
		}
	}
}

func TestDrain(t *testing.T) {
	events := make(chan string, 1)
	events <- "saved"
	close(events)
	var last string
	err := Watch(t.Context(), events, func(_ context.Context, s string) { last = s })
	if err != nil || last != "saved" {
		t.Fatal(last, err)
	}
}
