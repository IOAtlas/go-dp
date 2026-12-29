package ordonechannel

import (
	"testing"
	"testing/synctest"
)

func TestForward(t *testing.T) {
	in := make(chan int, 1)
	in <- 7
	close(in)
	out := OrDone(nil, in)
	if <-out != 7 {
		t.Fatal("value lost")
	}
	if _, ok := <-out; ok {
		t.Fatal("output open")
	}
}

func TestCancelBlockedIO(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		in := make(chan int, 1)
		in <- 1
		reading := OrDone(done, make(chan int))
		writing := OrDone(done, in)
		synctest.Wait()
		close(done)
		synctest.Wait()
		for _, out := range []<-chan int{reading, writing} {
			if _, ok := <-out; ok {
				t.Fatal("forwarded after cancellation")
			}
		}
	})
}
