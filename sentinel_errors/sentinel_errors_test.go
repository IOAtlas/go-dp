package sentinelerrors

import (
	"errors"
	"fmt"
	"testing"
)

func TestLookup(t *testing.T) {
	values := map[string]string{"title": ""}
	if v, err := Lookup(values, "title"); v != "" || err != nil {
		t.Fatal(v, err)
	}
	_, err := Lookup(values, "author")
	if !errors.Is(fmt.Errorf("read author: %w", err), ErrNotFound) {
		t.Fatal(err)
	}
}
