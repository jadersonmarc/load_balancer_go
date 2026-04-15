package balancer

import (
	"net/url"
	"sync/atomic"
)

type ServerPool struct {
	backends []*Backend
	current  uint64
}

func NewServerPool() *ServerPool {
	return &ServerPool{}
}

func (s *ServerPool) AddBackend(backend *Backend) {
	s.backends = append(s.backends, backend)
}

func (s *ServerPool) Backends() []*Backend {
	return s.backends
}

func (s *ServerPool) NextIndex() int {
	if len(s.backends) == 0 {
		return 0
	}

	return int(atomic.AddUint64(&s.current, 1) % uint64(len(s.backends)))
}

func (s *ServerPool) MarkBackendStatus(backendURL *url.URL, alive bool) {
	for _, backend := range s.backends {
		if backend.URL.String() == backendURL.String() {
			backend.SetAlive(alive)
			return
		}
	}
}

func (s *ServerPool) GetNextPeer() *Backend {
	total := len(s.backends)
	if total == 0 {
		return nil
	}

	next := s.NextIndex()
	for i := next; i < next+total; i++ {
		idx := i % total
		if s.backends[idx].IsAlive() {
			if i != next {
				atomic.StoreUint64(&s.current, uint64(idx))
			}
			return s.backends[idx]
		}
	}

	return nil
}

func (s *ServerPool) HealthCheck(checker func(*url.URL) bool) {
	for _, backend := range s.backends {
		backend.SetAlive(checker(backend.URL))
	}
}
