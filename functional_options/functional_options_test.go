package functionaloptions

import (
	"testing"
	"time"
)

func TestOptions(t *testing.T) {
	c, err := NewClient()
	if err != nil || c.Timeout != 5*time.Second || c.Retries != 0 {
		t.Fatal(c, err)
	}
	c, err = NewClient(WithRetries(1), WithTimeout(time.Second), WithRetries(3))
	if err != nil || c.Timeout != time.Second || c.Retries != 3 {
		t.Fatal(c, err)
	}
	if c, err = NewClient(WithRetries(-1)); c != nil || err == nil {
		t.Fatal(c, err)
	}
	if _, err = NewClient(WithTimeout(0)); err == nil {
		t.Fatal("accepted zero timeout")
	}
}
