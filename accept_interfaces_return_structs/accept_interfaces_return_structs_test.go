package acceptinterfacesreturnstructs

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestAnalyze(t *testing.T) {
	for _, r := range []io.Reader{strings.NewReader("one two\nthree"), bytes.NewBufferString("one two\nthree")} {
		got, err := Analyze(r)
		if err != nil || got != (Stats{Lines: 2, Words: 3}) {
			t.Fatal(got, err)
		}
	}
	if _, err := Analyze(iotest.ErrReader(io.ErrUnexpectedEOF)); err != io.ErrUnexpectedEOF {
		t.Fatal(err)
	}
}
