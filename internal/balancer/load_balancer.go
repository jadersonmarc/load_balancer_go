package balancer

import (
	"context"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

type contextKey string

const (
	attemptsContextKey contextKey = "attempts"
	retryContextKey    contextKey = "retry"
)

type LoadBalancer struct {
	pool        *ServerPool
	maxAttempts int
	maxRetries  int
	retryDelay  time.Duration
}

func NewLoadBalancer(pool *ServerPool) *LoadBalancer {
	return &LoadBalancer{
		pool:        pool,
		maxAttempts: 3,
		maxRetries:  3,
		retryDelay:  10 * time.Millisecond,
	}
}

func (lb *LoadBalancer) NewBackend(target *url.URL) *Backend {
	proxy := httputil.NewSingleHostReverseProxy(target)
	backend := NewBackend(target, proxy)

	proxy.ErrorHandler = func(writer http.ResponseWriter, request *http.Request, err error) {
		log.Printf("[%s] %s\n", target.Host, err.Error())

		retries := GetRetryFromContext(request)
		if retries < lb.maxRetries {
			time.Sleep(lb.retryDelay)
			ctx := context.WithValue(request.Context(), retryContextKey, retries+1)
			proxy.ServeHTTP(writer, request.WithContext(ctx))
			return
		}

		lb.pool.MarkBackendStatus(target, false)

		attempts := GetAttemptsFromContext(request)
		log.Printf("%s(%s) Attempting retry %d\n", request.RemoteAddr, request.URL.Path, attempts)
		ctx := context.WithValue(request.Context(), attemptsContextKey, attempts+1)
		lb.ServeHTTP(writer, request.WithContext(ctx))
	}

	return backend
}

func (lb *LoadBalancer) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	attempts := GetAttemptsFromContext(request)
	if attempts > lb.maxAttempts {
		log.Printf("%s(%s) Max attempts reached, terminating\n", request.RemoteAddr, request.URL.Path)
		http.Error(writer, "Service not available", http.StatusServiceUnavailable)
		return
	}

	peer := lb.pool.GetNextPeer()
	if peer == nil {
		http.Error(writer, "Service not available", http.StatusServiceUnavailable)
		return
	}

	peer.ReverseProxy.ServeHTTP(writer, request)
}

func GetAttemptsFromContext(request *http.Request) int {
	if attempts, ok := request.Context().Value(attemptsContextKey).(int); ok {
		return attempts
	}

	return 1
}

func GetRetryFromContext(request *http.Request) int {
	if retry, ok := request.Context().Value(retryContextKey).(int); ok {
		return retry
	}

	return 0
}
