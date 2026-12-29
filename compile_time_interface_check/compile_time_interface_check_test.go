package compiletimeinterfacecheck

import (
	"io"
	"strings"
	"testing"
)

func TestCounter(t *testing.T) {
	var c Counter
	for _, s := range []string{"go", "语言"} {
		if _, err := io.Copy(&c, strings.NewReader(s)); err != nil {
			t.Fatal(err)
		}
	}
	if c != Counter(len("go语言")) {
		t.Fatal(c)
	}
}
