package interfacesegregation

import "fmt"

type Reader interface{ Stock(string) int }
type Writer interface{ SetStock(string, int) }
type Store interface {
	Reader
	Writer
}

func Report(r Reader, item string) string {
	return fmt.Sprintf("%s: %d", item, r.Stock(item))
}

func Update(w Writer, item string, n int) { w.SetStock(item, n) }
