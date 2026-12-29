package lazyinitialization

import (
	"regexp"
	"sync"
)

type Matcher struct {
	load func() (*regexp.Regexp, error)
}

func NewMatcher(pattern string) *Matcher {
	return &Matcher{load: sync.OnceValues(func() (*regexp.Regexp, error) {
		return regexp.Compile(pattern)
	})}
}

func (m *Matcher) Match(s string) (bool, error) {
	re, err := m.load()
	if err != nil {
		return false, err
	}
	return re.MatchString(s), nil
}
