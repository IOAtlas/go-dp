package bridgechannel

import (
	"context"
	"strings"
	"testing"
)

func TestBridge(t *testing.T) {
	streams := make(chan (<-chan string), 3)
	for _, word := range []string{"go", "", "lang"} {
		stream := make(chan string, 1)
		if word != "" {
			stream <- word
		}
		close(stream)
		streams <- stream
	}
	close(streams)
	var got strings.Builder
	for v := range Bridge(t.Context(), streams) {
		got.WriteString(v)
	}
	if got.String() != "golang" {
		t.Fatal(got.String())
	}
}

func TestCancelInnerStream(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	streams := make(chan (<-chan int))
	out := Bridge(ctx, streams)
	streams <- make(chan int)
	cancel()
	if _, ok := <-out; ok {
		t.Fatal("unexpected value")
	}
}
