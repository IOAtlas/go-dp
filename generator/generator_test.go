package generator

import (
	"context"
	"slices"
	"testing"
)

func TestRange(t *testing.T) {
	var got []int
	for n := range Range(t.Context(), 2, 5) {
		got = append(got, n)
	}
	if !slices.Equal(got, []int{2, 3, 4}) {
		t.Fatal(got)
	}
	if _, ok := <-Range(t.Context(), 2, 2); ok {
		t.Fatal("empty interval produced data")
	}
}

func TestStopEarly(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	out := Range(ctx, 0, 100)
	<-out
	cancel()
	for range out {
	}
}
