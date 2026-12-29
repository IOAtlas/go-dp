package singleflight

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
)

func TestOnlyConcurrentCallsShareResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		release := make(chan struct{})
		c := Catalog{Lookup: func(string) (int, error) {
			calls.Add(1)
			<-release
			return 42, nil
		}}
		results := make(chan int, 2)
		for range 2 {
			go func() {
				price, err := c.Price("tea")
				if err != nil {
					t.Error(err)
				}
				results <- price
			}()
		}
		synctest.Wait()
		close(release)
		if <-results != 42 || <-results != 42 || calls.Load() != 1 {
			t.Fatal(calls.Load())
		}
		if _, err := c.Price("tea"); err != nil || calls.Load() != 2 {
			t.Fatal("completed request was cached")
		}
	})
}
