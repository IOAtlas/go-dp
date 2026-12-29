package defercleanup

import (
	"errors"
	"io"
)

func ReadAndClose(src io.ReadCloser) (data []byte, err error) {
	defer func() {
		if closeErr := src.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()
	return io.ReadAll(src)
}
