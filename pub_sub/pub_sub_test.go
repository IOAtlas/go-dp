package pubsub

import (
	"sync"
	"testing"
)

func TestPublish(t *testing.T) {
	var b Broker
	a, off := b.Subscribe("news")
	slow, stop := b.Subscribe("news")
	defer stop()
	other, leave := b.Subscribe("sports")
	defer leave()
	if b.Publish("news", "first") != 2 || <-a != "first" {
		t.Fatal("missed broadcast")
	}
	if b.Publish("news", "second") != 1 || <-a != "second" || <-slow != "first" {
		t.Fatal("slow subscriber")
	}
	off()
	off()
	if _, ok := <-a; ok || len(other) != 0 {
		t.Fatal("unexpected delivery")
	}
}

func TestConcurrentUnsubscribe(t *testing.T) {
	var b Broker
	_, off := b.Subscribe("news")
	var wg sync.WaitGroup
	wg.Go(off)
	wg.Go(func() { b.Publish("news", "update") })
	wg.Wait()
	if b.Publish("news", "late") != 0 {
		t.Fatal("still subscribed")
	}
}
