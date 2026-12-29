package timeout

import (
	"context"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

func TestReceive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int, 1)
		if _, err := Receive(t.Context(), ch, time.Minute); err != context.DeadlineExceeded {
			t.Fatal(err)
		}
		ch <- 42
		close(ch)
		if v, err := Receive(t.Context(), ch, time.Minute); v != 42 || err != nil {
			t.Fatal(v, err)
		}
		if _, err := Receive(t.Context(), ch, time.Minute); err != io.EOF {
			t.Fatal(err)
		}
	})
}
