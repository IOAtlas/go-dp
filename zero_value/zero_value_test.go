package zerovalue

import "testing"

func TestZeroValue(t *testing.T) {
	var c Counter
	if c.Count("go") != 0 {
		t.Fatal("new counter is not empty")
	}
	c.Add("go")
	c.Add("go")
	if c.Count("go") != 2 || c.Count("js") != 0 {
		t.Fatal(c)
	}
}
