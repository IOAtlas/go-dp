package errorwrapping

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestReadConfig(t *testing.T) {
	files := fstest.MapFS{"app.conf": {Data: []byte("debug=false")}}
	if got, err := ReadConfig(files, "app.conf"); err != nil || got != "debug=false" {
		t.Fatal(got, err)
	}
	_, err := ReadConfig(files, "missing.conf")
	var pathErr *fs.PathError
	if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "load config") {
		t.Fatal(err)
	}
	if !errors.As(err, &pathErr) || pathErr.Path != "missing.conf" {
		t.Fatal(err)
	}
}
