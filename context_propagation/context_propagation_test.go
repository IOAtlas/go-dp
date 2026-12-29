package contextpropagation

import (
	"context"
	"testing"
)

func TestPropagation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	err := Handle(ctx, "req-42", func(child context.Context) error {
		if id, ok := RequestID(child); !ok || id != "req-42" {
			t.Fatal(id)
		}
		cancel()
		<-child.Done()
		return child.Err()
	})
	if err != context.Canceled {
		t.Fatal(err)
	}
	if _, ok := RequestID(ctx); ok {
		t.Fatal("modified parent")
	}
}
