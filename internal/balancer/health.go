package balancer

import (
	"context"
	"log"
	"net"
	"net/url"
	"time"
)

func IsBackendAlive(target *url.URL) bool {
	timeout := 2 * time.Second
	conn, err := net.DialTimeout("tcp", target.Host, timeout)
	if err != nil {
		log.Println("Site unreachable error:", err)
		return false
	}
	defer conn.Close()

	return true
}

func StartHealthChecks(ctx context.Context, interval time.Duration, pool *ServerPool, checker func(*url.URL) bool) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			log.Println("Starting health check...")
			pool.HealthCheck(checker)
			for _, backend := range pool.Backends() {
				status := "up"
				if !backend.IsAlive() {
					status = "down"
				}
				log.Printf("%s [%s]\n", backend.URL, status)
			}
			log.Println("Health check completed")
		}
	}
}
