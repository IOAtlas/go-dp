package customerrortypes

import "fmt"

type StockError struct{ Requested, Available int }

func (e *StockError) Error() string {
	return fmt.Sprintf("requested %d items, only %d available", e.Requested, e.Available)
}

func CheckStock(requested, available int) error {
	if requested <= 0 || available < 0 {
		return fmt.Errorf("invalid quantity")
	}
	if requested > available {
		return &StockError{Requested: requested, Available: available}
	}
	return nil
}
