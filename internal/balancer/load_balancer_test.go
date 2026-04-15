package balancer

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()

	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}

	return parsed
}

func TestBackendAliveState(t *testing.T) {
	backend := NewBackend(mustURL(t, "http://backend-1"), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	if !backend.IsAlive() {
		t.Fatal("expected backend to start alive")
	}

	backend.SetAlive(false)

	if backend.IsAlive() {
		t.Fatal("expected backend to be marked down")
	}
}

func TestGetNextPeerSkipsUnavailableBackends(t *testing.T) {
	pool := NewServerPool()
	backend1 := NewBackend(mustURL(t, "http://backend-1"), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	backend2 := NewBackend(mustURL(t, "http://backend-2"), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	backend3 := NewBackend(mustURL(t, "http://backend-3"), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	backend1.SetAlive(false)
	backend2.SetAlive(true)
	backend3.SetAlive(false)

	pool.AddBackend(backend1)
	pool.AddBackend(backend2)
	pool.AddBackend(backend3)

	peer := pool.GetNextPeer()
	if peer == nil {
		t.Fatal("expected a backend")
	}

	if peer.URL.String() != backend2.URL.String() {
		t.Fatalf("expected %s, got %s", backend2.URL, peer.URL)
	}
}

func TestHealthCheckUpdatesBackendStatuses(t *testing.T) {
	pool := NewServerPool()
	backend1 := NewBackend(mustURL(t, "http://backend-1"), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	backend2 := NewBackend(mustURL(t, "http://backend-2"), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	pool.AddBackend(backend1)
	pool.AddBackend(backend2)

	pool.HealthCheck(func(target *url.URL) bool {
		return target.Host == "backend-2"
	})

	if backend1.IsAlive() {
		t.Fatal("expected backend-1 to be down")
	}

	if !backend2.IsAlive() {
		t.Fatal("expected backend-2 to be up")
	}
}

func TestServeHTTPReturnsServiceUnavailableWithoutHealthyBackends(t *testing.T) {
	pool := NewServerPool()
	lb := NewLoadBalancer(pool)

	backend := NewBackend(mustURL(t, "http://backend-1"), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	backend.SetAlive(false)
	pool.AddBackend(backend)

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()

	lb.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, recorder.Code)
	}
}
