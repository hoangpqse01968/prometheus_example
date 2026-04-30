# Prometheus Metrics Demo

Demonstrates how to expose a **request count metric** using four different approaches, all scraped by Prometheus and visualised in Grafana.

| App | Language | Library |
|-----|----------|---------|
| App1 | Python | OpenTelemetry SDK |
| App2 | Python | prometheus_client |
| App3 | Go | OpenTelemetry SDK |
| App4 | Go | prometheus/client_golang |

Each app exposes one HTTP endpoint (`GET /`) that increments a counter, and a `/metrics` endpoint in Prometheus text format.

---

## Quick start

```bash
docker compose up --build
```

Wait for all containers to be healthy, then generate traffic:

```bash
chmod +x generate_traffic.sh
./generate_traffic.sh
```

---

## URLs

| Service | URL | Credentials |
|---------|-----|-------------|
| App1 (OTel Python) | http://localhost:8001 | — |
| App2 (Prometheus Python) | http://localhost:8002 | — |
| App3 (OTel Golang) | http://localhost:8003 | — |
| App4 (Prometheus Golang) | http://localhost:8004 | — |
| Prometheus | http://localhost:9090 | — |
| Grafana | http://localhost:3000 | admin / admin |

---

## PromQL examples

Open Prometheus at http://localhost:9090/graph and try:

```promql
# Raw counter — all apps
http_requests_total

# Total requests, grouped by app (job label set by Prometheus scrape config)
sum by (job) (http_requests_total)

# Per-second request rate over the last minute, per app
sum by (job) (rate(http_requests_total[1m]))

# Total requests across all apps combined
sum(http_requests_total)

# Only one specific app
http_requests_total{job="app1-otel-python"}

# Compare OTel vs native Prometheus library
sum by (job) (increase(http_requests_total[5m]))
```

---

## Grafana dashboard

The **Metrics Demo** dashboard is auto-provisioned at startup.

- **Top panel** — live request rate (req/s) for all four apps on one time-series chart.
- **Bottom row** — total request count per app as stat panels.

---

## Metric naming notes

OTel counters are named without the `_total` suffix in code; the Prometheus exporter appends it automatically.  
The Prometheus Go client does **not** auto-append `_total`, so it is included explicitly in the counter name.

| App | Counter name in code | Exposed in Prometheus |
|-----|---------------------|----------------------|
| App1 (OTel Python) | `http_requests` | `http_requests_total` |
| App2 (Prometheus Python) | `http_requests_total` | `http_requests_total` |
| App3 (OTel Golang) | `http_requests` | `http_requests_total` |
| App4 (Prometheus Golang) | `http_requests_total` | `http_requests_total` |

---

## Architecture

```
curl / browser
      │
      ├──> App1 :8001  (OTel Python)        ──┐
      ├──> App2 :8002  (Prometheus Python)   ──┤
      ├──> App3 :8003  (OTel Golang)         ──┼──> Prometheus :9090 ──> Grafana :3000
      └──> App4 :8004  (Prometheus Golang)   ──┘
                │
           GET /metrics   (scraped every 15 s)
```

## Stop

```bash
docker compose down
```
