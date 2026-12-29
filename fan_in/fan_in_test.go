package fanin

import (
	"context"
	"testing"
)

func TestMerge(t *testing.T) {
	slow, fast := make(chan int), make(chan int, 1)
	fast <- 2
	close(fast)
	out := Merge(t.Context(), slow, fast)
	if <-out != 2 {
		t.Fatal("fast input should be ready")
	}
	slow <- 1
	close(slow)
	if <-out != 1 {
		t.Fatal("missing slow input")
	}
	if _, ok := <-out; ok {
		t.Fatal("stream not closed")
	}
}

func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	out := Merge(ctx, make(chan int), make(chan int))
	cancel()
	if _, ok := <-out; ok {
		t.Fatal("stream not closed")
	}
}
