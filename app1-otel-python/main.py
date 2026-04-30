from flask import Flask, Response
from opentelemetry import metrics
from opentelemetry.sdk.metrics import MeterProvider
from opentelemetry.exporter.prometheus import PrometheusMetricReader
from prometheus_client import generate_latest, CONTENT_TYPE_LATEST

# Setup OpenTelemetry with Prometheus pull exporter
reader = PrometheusMetricReader()
provider = MeterProvider(metric_readers=[reader])
metrics.set_meter_provider(provider)

meter = metrics.get_meter("app1")
request_counter = meter.create_counter(
    "http_requests",
    description="Total HTTP requests",
)

app = Flask(__name__)


@app.route("/")
def index():
    request_counter.add(1, {"app": "app1-otel-python"})
    return "Hello from App1 (OpenTelemetry Python)!\n"


@app.route("/metrics")
def metrics_endpoint():
    return Response(generate_latest(), mimetype=CONTENT_TYPE_LATEST)


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8001)
