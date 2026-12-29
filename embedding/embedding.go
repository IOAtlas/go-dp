package embedding

import "bytes"

type Log struct{ bytes.Buffer }

func (l *Log) Line(text string) {
	l.WriteString(text)
	l.WriteByte('\n')
}
