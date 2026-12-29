package dependencyinjection

import (
	"errors"
	"testing"
)

type recorder struct {
	message string
	err     error
}

func (r *recorder) Send(message string) error {
	r.message = message
	return r.err
}

func TestConfirm(t *testing.T) {
	r := &recorder{}
	service := NewService(r)
	if err := service.Confirm("A42"); err != nil || r.message != "confirmed: A42" {
		t.Fatal(r, err)
	}
	r.err = errors.New("offline")
	if err := service.Confirm("B13"); err != r.err {
		t.Fatal(err)
	}
}
