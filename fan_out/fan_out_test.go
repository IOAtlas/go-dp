package fanout

import (
	"slices"
	"sync"
	"testing"
)

func TestSplit(t *testing.T) {
	in := make(chan int, 4)
	for i := range 4 {
		in <- i
	}
	close(in)
	branches := Split(t.Context(), in, 2)
	if len(branches) != 2 {
		t.Fatal(len(branches))
	}
	seen := make(chan int, 4)
	var group sync.WaitGroup
	for _, branch := range branches {
		group.Go(func() {
			for v := range branch {
				seen <- v
			}
		})
	}
	group.Wait()
	close(seen)
	var got []int
	for v := range seen {
		got = append(got, v)
	}
	slices.Sort(got)
	if !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Fatal(got)
	}
}
