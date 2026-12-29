package orchannel

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestAny(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := make(chan struct{}), make(chan struct{})
		done := Any(t.Context(), a, b, nil)
		synctest.Wait()
		select {
		case <-done:
			t.Fatal("early close")
		default:
		}
		close(b)
		<-done
	})
}

func TestStopWaiting(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	done := Any(ctx, nil)
	cancel()
	<-done
	<-Any(t.Context())
}
