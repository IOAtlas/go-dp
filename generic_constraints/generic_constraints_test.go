package genericconstraints

import "testing"

func TestSum(t *testing.T) {
	type Cents int64
	var total Cents = Sum([]Cents{125, 75})
	if total != 200 {
		t.Fatal(total)
	}
	if n := Sum([]float64{0.5, 1.25}); n != 1.75 {
		t.Fatal(n)
	}
	if n := Sum([]int{}); n != 0 {
		t.Fatal(n)
	}
}
