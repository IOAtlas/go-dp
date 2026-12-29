package gracefulshutdown

import (
	"context"
	"sync"
)

type Service struct {
	mu      sync.Mutex
	active  sync.WaitGroup
	stopped chan struct{}
}

func (s *Service) Start(task func()) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped != nil {
		return false
	}
	s.active.Go(task)
	return true
}

func (s *Service) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	// 与 Start 共用一把锁，保证开始等待后不会再登记任务。
	if s.stopped == nil {
		s.stopped = make(chan struct{})
		go func() {
			s.active.Wait()
			close(s.stopped)
		}()
	}
	stopped := s.stopped
	s.mu.Unlock()
	select {
	case <-stopped:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
