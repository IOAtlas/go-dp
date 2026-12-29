package errorwrapping

import (
	"fmt"
	"io/fs"
)

func ReadConfig(files fs.FS, path string) (string, error) {
	data, err := fs.ReadFile(files, path)
	if err != nil {
		return "", fmt.Errorf("load config %q: %w", path, err)
	}
	return string(data), nil
}
