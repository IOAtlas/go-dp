package ratelimiting

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestRate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		n := 0
		err := Process(t.Context(), time.Second, []string{"a", "b", "c"}, func(string) {
			if time.Since(start) != time.Duration(n)*time.Second {
				t.Fatal("unexpected tick")
			}
			n++
		})
		if err != nil || n != 3 {
			t.Fatal(n, err)
		}
	})
}

func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	n := 0
	err := Process(ctx, time.Hour, []string{"a", "b"}, func(string) {
		n++
		cancel()
	})
	if err != context.Canceled || n != 1 {
		t.Fatal(n, err)
	}
}
