package heartbeat

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestHeartbeat(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		jobs := make(chan func(context.Context))
		pulse := Run(t.Context(), time.Second, jobs)
		if _, ok := <-pulse; !ok {
			t.Fatal("no heartbeat")
		}
		time.Sleep(3 * time.Second)
		ran := false
		jobs <- func(context.Context) { ran = true }
		close(jobs)
		for range pulse {
		}
		if !ran {
			t.Fatal("dropped heartbeat blocked work")
		}
	})
}
