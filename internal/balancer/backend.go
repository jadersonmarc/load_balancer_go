package balancer

import (
	"net/http"
	"net/url"
	"sync"
)

type Backend struct {
	URL          *url.URL
	ReverseProxy http.Handler

	alive bool
	mux   sync.RWMutex
}

func NewBackend(url *url.URL, proxy http.Handler) *Backend {
	return &Backend{
		URL:          url,
		ReverseProxy: proxy,
		alive:        true,
	}
}

func (b *Backend) SetAlive(alive bool) {
	b.mux.Lock()
	b.alive = alive
	b.mux.Unlock()
}

func (b *Backend) IsAlive() bool {
	b.mux.RLock()
	defer b.mux.RUnlock()

	return b.alive
}
