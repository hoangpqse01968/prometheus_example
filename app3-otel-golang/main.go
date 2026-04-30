package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
)

func main() {
	// Setup OpenTelemetry with Prometheus pull exporter
	exporter, err := prometheus.New()
	if err != nil {
		log.Fatal(err)
	}
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(exporter))
	defer provider.Shutdown(context.Background())
	otel.SetMeterProvider(provider)

	meter := otel.Meter("app3")
	requestCounter, err := meter.Int64Counter(
		"http_requests",
		metric.WithDescription("Total HTTP requests"),
	)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		requestCounter.Add(r.Context(), 1, metric.WithAttributes(
			attribute.String("app", "app3-otel-golang"),
		))
		fmt.Fprintln(w, "Hello from App3 (OpenTelemetry Golang)!")
	})

	http.Handle("/metrics", promhttp.Handler())

	log.Println("App3 (OpenTelemetry Golang) listening on :8003")
	log.Fatal(http.ListenAndServe(":8003", nil))
}
