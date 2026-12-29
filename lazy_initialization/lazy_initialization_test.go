package lazyinitialization

import (
	"sync"
	"testing"
)

func TestSharedMatcher(t *testing.T) {
	m := NewMatcher("^go[0-9]+$")
	var group sync.WaitGroup
	for range 10 {
		group.Go(func() {
			if ok, err := m.Match("go25"); !ok || err != nil {
				t.Error(ok, err)
			}
		})
	}
	group.Wait()
}

func TestCachedError(t *testing.T) {
	m := NewMatcher("[")
	_, first := m.Match("a")
	_, second := m.Match("b")
	if first == nil || first != second {
		t.Fatal(first, second)
	}
}
