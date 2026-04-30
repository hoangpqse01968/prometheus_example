from flask import Flask, Response
from prometheus_client import Counter, generate_latest, CONTENT_TYPE_LATEST

app = Flask(__name__)

request_counter = Counter(
    "http_requests_total",
    "Total HTTP requests",
    ["app"],
)


@app.route("/")
def index():
    request_counter.labels(app="app2-prometheus-python").inc()
    return "Hello from App2 (Prometheus Python)!\n"


@app.route("/metrics")
def metrics_endpoint():
    return Response(generate_latest(), mimetype=CONTENT_TYPE_LATEST)


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8002)
