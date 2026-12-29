package embedding

import (
	"io"
	"testing"
)

func TestLog(t *testing.T) {
	var log Log
	var w io.Writer = &log
	io.WriteString(w, "INFO ")
	log.Line("ready")
	if log.String() != "INFO ready\n" {
		t.Fatal(log.String())
	}
	log.Reset()
	if log.Len() != 0 {
		t.Fatal("reset failed")
	}
}
