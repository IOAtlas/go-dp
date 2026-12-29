package objectpool

import (
	"sync"
	"testing"
)

func TestIndependentLogs(t *testing.T) {
	first := Format("INFO", "start")
	var group sync.WaitGroup
	for range 20 {
		group.Go(func() {
			if got := Format("WARN", "slow"); got != "WARN: slow" {
				t.Error(got)
			}
		})
	}
	group.Wait()
	if first != "INFO: start" {
		t.Fatal(first)
	}
}
