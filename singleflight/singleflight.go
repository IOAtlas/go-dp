package singleflight

import "golang.org/x/sync/singleflight"

type Catalog struct {
	Lookup func(string) (int, error)
	group  singleflight.Group
}

func (c *Catalog) Price(id string) (int, error) {
	value, err, _ := c.group.Do(id, func() (any, error) {
		return c.Lookup(id)
	})
	if err != nil {
		return 0, err
	}
	return value.(int), nil
}
