package compiletimeinterfacecheck

import "io"

type Counter int64

var _ io.Writer = (*Counter)(nil)

func (c *Counter) Write(p []byte) (int, error) {
	*c += Counter(len(p))
	return len(p), nil
}
