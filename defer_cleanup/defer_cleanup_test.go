package defercleanup

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

type tracked struct {
	io.Reader
	closed bool
	err    error
}

func (t *tracked) Close() error {
	t.closed = true
	return t.err
}

func TestReadAndClose(t *testing.T) {
	good := &tracked{Reader: strings.NewReader("go")}
	if data, err := ReadAndClose(good); err != nil || string(data) != "go" || !good.closed {
		t.Fatal(string(data), err)
	}
	bad := &tracked{Reader: iotest.ErrReader(io.ErrUnexpectedEOF), err: errors.New("close failed")}
	_, err := ReadAndClose(bad)
	if !bad.closed || !errors.Is(err, io.ErrUnexpectedEOF) || !errors.Is(err, bad.err) {
		t.Fatal(err)
	}
}
