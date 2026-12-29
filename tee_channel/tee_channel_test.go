package teechannel

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestTee(t *testing.T) {
	in := make(chan int, 2)
	in <- 1
	in <- 2
	close(in)
	a, b := Tee(t.Context(), in)
	if <-a != 1 || <-b != 1 || <-b != 2 || <-a != 2 {
		t.Fatal("branches differ")
	}
	for _, out := range []<-chan int{a, b} {
		if _, ok := <-out; ok {
			t.Fatal("extra value")
		}
	}
}

func TestCancelSlowBranch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		in := make(chan int, 1)
		in <- 9
		a, b := Tee(ctx, in)
		<-a
		cancel()
		synctest.Wait()
		if _, ok := <-b; ok {
			t.Fatal("slow branch still open")
		}
	})
}
