package zerovalue

type Counter struct{ counts map[string]int }

func (c *Counter) Add(key string) {
	if c.counts == nil {
		c.counts = make(map[string]int)
	}
	c.counts[key]++
}

func (c *Counter) Count(key string) int { return c.counts[key] }
