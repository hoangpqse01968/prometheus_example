package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var requestCounter = promauto.NewCounterVec(
	prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total HTTP requests",
	},
	[]string{"app"},
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		requestCounter.WithLabelValues("app4-prometheus-golang").Inc()
		fmt.Fprintln(w, "Hello from App4 (Prometheus Golang)!")
	})

	http.Handle("/metrics", promhttp.Handler())

	log.Println("App4 (Prometheus Golang) listening on :8004")
	log.Fatal(http.ListenAndServe(":8004", nil))
}
