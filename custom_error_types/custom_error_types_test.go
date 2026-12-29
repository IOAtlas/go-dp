package customerrortypes

import (
	"errors"
	"testing"
)

func TestStock(t *testing.T) {
	var stock *StockError
	err := CheckStock(5, 2)
	if !errors.As(err, &stock) || stock.Requested != 5 || stock.Available != 2 {
		t.Fatal(err)
	}
	if errors.As(CheckStock(0, 2), &stock) {
		t.Fatal("invalid quantity reported as shortage")
	}
	if err := CheckStock(2, 2); err != nil {
		t.Fatal(err)
	}
}
