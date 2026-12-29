package sentinelerrors

import "errors"

var ErrNotFound = errors.New("key not found")

func Lookup(values map[string]string, key string) (string, error) {
	v, ok := values[key]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}
