package functionaladapter

import (
	"errors"
	"slices"
	"testing"
)

func TestDispatch(t *testing.T) {
	var received []string
	stop := errors.New("stop")
	handler := HandlerFunc(func(event string) error {
		if event == "stop" {
			return stop
		}
		received = append(received, event)
		return nil
	})
	err := Dispatch(handler, "a", "b", "stop", "c")
	if err != stop || !slices.Equal(received, []string{"a", "b"}) {
		t.Fatal(received, err)
	}
}
