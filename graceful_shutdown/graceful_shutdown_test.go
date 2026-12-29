package gracefulshutdown

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s Service
		release := make(chan struct{})
		finished := false
		if !s.Start(func() {
			<-release
			finished = true
		}) {
			t.Fatal("rejected first task")
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		if err := s.Shutdown(ctx); err != context.DeadlineExceeded {
			t.Fatal(err)
		}
		if s.Start(func() {}) {
			t.Fatal("accepted late task")
		}
		close(release)
		if err := s.Shutdown(t.Context()); err != nil || !finished {
			t.Fatal(err)
		}
	})
}
