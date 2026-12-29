package pipeline

import (
	"context"
	"strings"
	"testing"
)

func TestStages(t *testing.T) {
	lines := make(chan string, 2)
	lines <- " go "
	lines <- " lang"
	close(lines)
	clean := Stage(t.Context(), lines, strings.TrimSpace)
	upper := Stage(t.Context(), clean, strings.ToUpper)
	if <-upper != "GO" || <-upper != "LANG" {
		t.Fatal("incorrect transform")
	}
	if _, ok := <-upper; ok {
		t.Fatal("stream not closed")
	}
}

func TestCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	clean := Stage(ctx, make(chan string), strings.TrimSpace)
	upper := Stage(ctx, clean, strings.ToUpper)
	cancel()
	if _, ok := <-upper; ok {
		t.Fatal("unexpected output")
	}
}
