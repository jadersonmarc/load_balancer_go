package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jadersonmarc/load_balancer_go/internal/balancer"
)

func main() {
	var serverList string
	var port int

	flag.StringVar(&serverList, "backends", "", "Load balanced backends, use commas to separate")
	flag.IntVar(&port, "port", 3030, "Port to serve")
	flag.Parse()

	if strings.TrimSpace(serverList) == "" {
		log.Fatal("Please provide one or more backends to load balance")
	}

	pool := balancer.NewServerPool()
	lb := balancer.NewLoadBalancer(pool)

	for _, rawBackend := range strings.Split(serverList, ",") {
		serverURL, err := url.Parse(strings.TrimSpace(rawBackend))
		if err != nil {
			log.Fatal(err)
		}

		pool.AddBackend(lb.NewBackend(serverURL))
		log.Printf("Configured server: %s\n", serverURL)
	}

	server := http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: lb,
	}

	go balancer.StartHealthChecks(context.Background(), time.Minute*2, pool, balancer.IsBackendAlive)

	log.Printf("Load Balancer started at :%d\n", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
