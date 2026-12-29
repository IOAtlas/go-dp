package boundedparallelism

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
)

func TestLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := make(chan int, 3)
		release := make(chan struct{})
		go func() {
			synctest.Wait()
			if len(started) != 2 {
				t.Errorf("started %d tasks", len(started))
			}
			close(release)
		}()
		got, err := Map(t.Context(), 2, []int{1, 2, 3}, func(_ context.Context, pixels int) (int, error) {
			started <- pixels
			<-release
			return pixels * 2, nil
		})
		if err != nil || !slices.Equal(got, []int{2, 4, 6}) {
			t.Fatal(got, err)
		}
	})
}

func TestInvalidLimit(t *testing.T) {
	if _, err := Map[int, int](t.Context(), 0, nil, nil); err == nil {
		t.Fatal("accepted zero limit")
	}
}
