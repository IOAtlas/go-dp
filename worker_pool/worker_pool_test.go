package workerpool

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestWork(t *testing.T) {
	jobs := make(chan string, 3)
	for _, id := range []string{"a", "b", "c"} {
		jobs <- id
	}
	close(jobs)
	var got []string
	results := Start(t.Context(), 2, jobs, func(_ context.Context, id string) string {
		return strings.ToUpper(id)
	})
	for result := range results {
		got = append(got, result)
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"A", "B", "C"}) {
		t.Fatal(got)
	}
}

func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	out := Start(ctx, 2, make(chan int), func(context.Context, int) int { return 0 })
	cancel()
	if _, ok := <-out; ok {
		t.Fatal("unexpected job")
	}
}
