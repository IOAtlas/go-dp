package typeassertion

import (
	"bufio"
	"bytes"
	"testing"
)

func TestWriteLine(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteLine(&buf, "one"); err != nil {
		t.Fatal(err)
	}
	if err := WriteLine(bufio.NewWriter(&buf), "two"); err != nil {
		t.Fatal(err)
	}
	if got := buf.String(); got != "one\ntwo\n" {
		t.Fatal(got)
	}
}
