package objectpool

import (
	"bytes"
	"sync"
)

var buffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func Format(level, message string) string {
	buf := buffers.Get().(*bytes.Buffer)
	defer func() {
		buf.Reset()
		buffers.Put(buf)
	}()
	buf.WriteString(level)
	buf.WriteString(": ")
	buf.WriteString(message)
	return buf.String()
}
