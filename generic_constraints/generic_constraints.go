package genericconstraints

type Number interface{ ~int | ~int64 | ~float64 }

func Sum[T Number](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}
