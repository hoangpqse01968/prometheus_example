#!/usr/bin/env bash
set -e

echo "Sending 30 requests to each app..."
echo ""

for i in $(seq 1 30); do
  curl -sf http://localhost:8001/ > /dev/null
  curl -sf http://localhost:8002/ > /dev/null
  curl -sf http://localhost:8003/ > /dev/null
  curl -sf http://localhost:8004/ > /dev/null
  printf "."
  sleep 0.1
done

echo ""
echo ""
echo "Done — 30 requests sent to each app."
echo ""
echo "  Prometheus : http://localhost:9090"
echo "  Grafana    : http://localhost:3000  (admin / admin)"
