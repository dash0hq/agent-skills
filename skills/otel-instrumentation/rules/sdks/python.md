---
title: "Python Instrumentation"
impact: HIGH
tags:
  - python
  - backend
  - server
---

# Python Instrumentation

Instrument Python applications to generate traces, logs, and metrics for deep insights into behavior and performance.

## Use cases

- **HTTP Request Monitoring**: Understand outgoing and incoming HTTP requests through traces and metrics, with drill-downs to database level
- **Database Performance**: Observe which database statements execute and measure their duration for optimization
- **Error Detection**: Reveal uncaught errors and the context in which they happened

## Choosing a setup

Pick the first row whose condition matches the repository:

| # | Condition | Setup |
|---|-----------|-------|
| 1 | The application is deployed to Kubernetes (the repository contains manifests, a Helm chart, or Kustomize overlays for it) | Zero-code: use the Dash0 Kubernetes Operator per [Kubernetes deployment](../platforms/k8s.md#dash0-kubernetes-operator); do not add the setup module below |
| 2 | The application is an AWS Lambda function | Follow [AWS Lambda](../platforms/aws-lambda.md) |
| 3 | The application runs as a process on a Linux host or VM that the repository provisions (systemd unit, VM image, or configuration-management code) | Follow the decision process in [Linux system packages](../platforms/linux-packages.md) |
| 4 | Anything else (containers outside Kubernetes, PaaS, local processes) | Set up the SDK in code with the [setup module](#1-create-the-setup-module) below |

Never start the application through the `opentelemetry-instrument` command and never install `opentelemetry-distro`: the setup module below configures the SDK, and the command would configure it a second time.

## Installation

```bash
pip install opentelemetry-sdk opentelemetry-exporter-otlp-proto-http
pip install opentelemetry-instrumentation-flask opentelemetry-instrumentation-requests opentelemetry-instrumentation-logging
```

The first line installs the SDK and the OTLP/HTTP exporters for traces, metrics, and logs.
The second line installs one instrumentation package per library the application uses; pick them from [instrumentation libraries](#instrumentation-libraries).
Add every package to `requirements.txt` (or `pyproject.toml`) with the version verified per [verifying dependencies](#verifying-dependencies).

**Note**: Installing the packages alone is insufficient: an instrumentation package does nothing until the setup module calls its instrumentor.

### Verifying dependencies

Never write an `opentelemetry-instrumentation-*` package or version into `requirements.txt` (or `pyproject.toml`) from memory; verify it first, per [verify-dependencies](../verify-dependencies.md).
`opentelemetry-bootstrap` is the authoritative check: it lists only the instrumentation packages the installed contrib release ships, matched against the libraries present in the environment.
Every `opentelemetry-instrumentation-*` package installs the command, so run it after installing at least one of them.

```bash
opentelemetry-bootstrap             # prints package==version for every detected library
pip index versions opentelemetry-instrumentation-flask  # existence and published versions
```

The output always includes a base set (`asyncio`, `dbapi`, `exceptions`, `logging`, `sqlite3`, `threading`, `urllib`, and `wsgi`) whether or not the application uses those libraries.
Install only the packages whose instrumentor the setup module calls; do not run `opentelemetry-bootstrap -a install`, which installs every listed package.

A library missing from the bootstrap output has no current instrumentation — retired instrumentations (such as elasticsearch) still install from PyPI at their last release but are no longer maintained or shipped.
Do not hand-pin such a package; instrument the library manually instead.

pip enforces `Requires-Python` natively, resolving to the newest release compatible with the interpreter — but only the interpreter pip runs under, so run the resolution (or `pip index versions`) under the same Python version the project builds and deploys with (base image, CI), not whatever is on your PATH.

Plain `requirements.txt` carries no lockfile, so there is nothing to regenerate; projects locked with Poetry, uv, or Pipenv follow the manifest-and-lockfile rule in [verify-dependencies](../verify-dependencies.md#keeping-the-lockfile-in-step) — regenerate the lockfile (`poetry lock`, `uv lock`, `pipenv lock`) with every manifest edit.

## Environment variables

The setup module chooses the exporters in code, so only the variables below take effect:

| Variable | Required | Default | Read by | Description |
|----------|----------|---------|---------|-------------|
| `OTEL_SERVICE_NAME` | Yes | `unknown_service:python` | `Resource.create()` | Identifies your service in telemetry data |
| `OTEL_RESOURCE_ATTRIBUTES` | No | - | `Resource.create()` | Additional resource attributes (e.g., `deployment.environment.name=production`) |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Yes | `http://localhost:4318` | OTLP/HTTP exporters | Base URL; each exporter appends `/v1/traces`, `/v1/metrics`, or `/v1/logs` |
| `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`, `OTEL_EXPORTER_OTLP_METRICS_ENDPOINT`, `OTEL_EXPORTER_OTLP_LOGS_ENDPOINT` | No | - | OTLP/HTTP exporters | Full per-signal URL, used as-is without appending a path; overrides `OTEL_EXPORTER_OTLP_ENDPOINT` |
| `OTEL_EXPORTER_OTLP_HEADERS` | No | - | OTLP/HTTP exporters | Headers for authentication (e.g., `Authorization=Bearer TOKEN`); per-signal variants such as `OTEL_EXPORTER_OTLP_TRACES_HEADERS` override it |
| `OTEL_METRIC_EXPORT_INTERVAL` | No | `60000` | `PeriodicExportingMetricReader` | Milliseconds between metric exports |
| `OTEL_SDK_DISABLED` | No | `false` | The providers | `true` turns every provider into a no-op |
| `TELEMETRY_CONSOLE` | No | - | The setup module | `true` prints telemetry to stdout instead of exporting it, see [console exporter](#console-exporter) |

The following variables have **no effect** with this setup; do not set them, and remove them from existing configuration when you add the setup module:

| Variable | Why it has no effect |
|----------|----------------------|
| `OTEL_TRACES_EXPORTER`, `OTEL_METRICS_EXPORTER`, `OTEL_LOGS_EXPORTER` | The setup module constructs the exporters itself |
| `OTEL_EXPORTER_OTLP_PROTOCOL` | The imported exporter package fixes the protocol: `opentelemetry-exporter-otlp-proto-http` always sends `http/protobuf` |
| `OTEL_TRACES_SAMPLER` | The setup module passes `ALWAYS_ON` to the `TracerProvider`, per [sampling](../spans.md#sampling) |
| `OTEL_LOG_LEVEL` | The Python SDK does not read it; see [exporter errors are not printed](#exporter-errors-are-not-printed) |

### Choosing the exporter protocol

Use the OTLP/HTTP exporters (`opentelemetry-exporter-otlp-proto-http`) by default.
Switch to gRPC only when the deployment already sets `OTEL_EXPORTER_OTLP_PROTOCOL=grpc` or the endpoint only accepts gRPC:

| Protocol | Package | Import from | Default endpoint |
|----------|---------|-------------|------------------|
| `http/protobuf` | `opentelemetry-exporter-otlp-proto-http` | `opentelemetry.exporter.otlp.proto.http.trace_exporter`, `.metric_exporter`, `._log_exporter` | `http://localhost:4318` |
| `grpc` | `opentelemetry-exporter-otlp-proto-grpc` | `opentelemetry.exporter.otlp.proto.grpc.trace_exporter`, `.metric_exporter`, `._log_exporter` | `http://localhost:4317` |

Both packages export the same class names (`OTLPSpanExporter`, `OTLPMetricExporter`, `OTLPLogExporter`), so switching changes only the import lines and the package.
The Python SDK has no `http/json` exporter.

### Where to get configuration values

1. **OTLP Endpoint**: Your observability platform's OTLP endpoint
   - In Dash0: [Settings → Organization → Endpoints](https://app.dash0.com/settings/endpoints?s=eJwtyzEOgCAQRNG7TG1Cb29h5REMcVclIUDYsSLcXUxsZ95vcJgbxNObEjNET_9Eok9wY2FIlzlNUnJItM_GYAM2WK7cqmgdlbcDE0yjHlRZfr7KuDJj2W-yoPf-AmNVJ2I%3D)
   - Format: `https://<region>.your-platform.com`
2. **Auth Token**: API token for telemetry ingestion
   - In Dash0: [Settings → Auth Tokens → Create Token](https://app.dash0.com/settings/auth-tokens)
3. **Service Name**: Choose a descriptive name (e.g., `order-api`, `checkout-service`)

## Configuration

### 1. Create the setup module

Create `telemetry.py` next to the application's entry point.
It builds the tracer, meter, and logger providers with OTLP exporters, registers them globally, and calls the instrumentors for the libraries the application uses.
Configuring the module at import time lets the entry point activate it with a single import.

```python
# telemetry.py
import os
import signal
import sys
import threading
from types import FrameType

from opentelemetry import metrics, trace
from opentelemetry._logs import set_logger_provider
from opentelemetry.exporter.otlp.proto.http._log_exporter import OTLPLogExporter
from opentelemetry.exporter.otlp.proto.http.metric_exporter import OTLPMetricExporter
from opentelemetry.exporter.otlp.proto.http.trace_exporter import OTLPSpanExporter
from opentelemetry.instrumentation.logging import LoggingInstrumentor
from opentelemetry.instrumentation.requests import RequestsInstrumentor
from opentelemetry.sdk._logs import LoggerProvider
from opentelemetry.sdk._logs.export import (
    BatchLogRecordProcessor,
    ConsoleLogRecordExporter,
    LogRecordExporter,
)
from opentelemetry.sdk.metrics import MeterProvider
from opentelemetry.sdk.metrics.export import (
    ConsoleMetricExporter,
    MetricExporter,
    PeriodicExportingMetricReader,
)
from opentelemetry.sdk.resources import Resource
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import (
    BatchSpanProcessor,
    ConsoleSpanExporter,
    SpanExporter,
)
from opentelemetry.sdk.trace.sampling import ALWAYS_ON


def _exit_on_sigterm(signum: int, frame: FrameType | None) -> None:
    # SystemExit unwinds the interpreter, so the providers' atexit hooks flush.
    sys.exit(128 + signum)


def configure_telemetry() -> None:
    # Reads OTEL_SERVICE_NAME and OTEL_RESOURCE_ATTRIBUTES.
    resource = Resource.create()

    span_exporter: SpanExporter
    metric_exporter: MetricExporter
    log_exporter: LogRecordExporter
    if os.environ.get("TELEMETRY_CONSOLE") == "true":
        span_exporter = ConsoleSpanExporter()
        metric_exporter = ConsoleMetricExporter()
        log_exporter = ConsoleLogRecordExporter()
    else:
        # Read OTEL_EXPORTER_OTLP_ENDPOINT, OTEL_EXPORTER_OTLP_HEADERS,
        # and their per-signal variants.
        span_exporter = OTLPSpanExporter()
        metric_exporter = OTLPMetricExporter()
        log_exporter = OTLPLogExporter()

    # Export every span and sample in the Collector; see spans.md#sampling.
    tracer_provider = TracerProvider(resource=resource, sampler=ALWAYS_ON)
    tracer_provider.add_span_processor(BatchSpanProcessor(span_exporter))
    trace.set_tracer_provider(tracer_provider)

    meter_provider = MeterProvider(
        resource=resource,
        metric_readers=[PeriodicExportingMetricReader(metric_exporter)],
    )
    metrics.set_meter_provider(meter_provider)

    # Logs: delete from here to LoggingInstrumentor() when stdout is collected;
    # see "Exporting logs over OTLP".
    logger_provider = LoggerProvider(resource=resource)
    logger_provider.add_log_record_processor(BatchLogRecordProcessor(log_exporter))
    set_logger_provider(logger_provider)
    LoggingInstrumentor().instrument()

    # Library instrumentation: one call per library the application uses.
    RequestsInstrumentor().instrument()

    if (
        threading.current_thread() is threading.main_thread()
        and signal.getsignal(signal.SIGTERM) is signal.SIG_DFL
    ):
        signal.signal(signal.SIGTERM, _exit_on_sigterm)


configure_telemetry()
```

Rules for the module:

1. Keep `configure_telemetry()` at module level, so importing the module configures the SDK exactly once.
2. Set the providers before calling any instrumentor: `LoggingInstrumentor` attaches its handler to the logger provider that is global when it runs.
3. Add one instrumentor call per library from [instrumentation libraries](#instrumentation-libraries); call instrumentors that need the application object (Flask, FastAPI) in the entry point instead, see [step 2](#2-import-the-setup-module-first).
4. Keep the `SIGTERM` handler; see [graceful shutdown](#graceful-shutdown).

### 2. Import the setup module first

Make `import telemetry` the first import of the module the process starts from, before the web framework, database drivers, and HTTP clients.
Instrumentors patch library functions, and a name the application imported before the patch (for example `from psycopg2 import connect`) keeps the unpatched function.

```python
# main.py
import telemetry  # noqa: F401  # first import: configures OpenTelemetry

import logging

import requests
from flask import Flask
from opentelemetry.instrumentation.flask import FlaskInstrumentor

app = Flask(__name__)
FlaskInstrumentor().instrument_app(app)
logger = logging.getLogger(__name__)


@app.get("/checkout")
def checkout() -> dict[str, str]:
    requests.get("https://inventory.example.test/stock", timeout=5)
    logger.info("checkout.completed")
    return {"status": "confirmed"}


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=8080)
```

Put the import in the file that matches how the application starts:

| Start command | File that imports `telemetry` first |
|---------------|-------------------------------------|
| `python main.py` | `main.py` |
| `flask --app myapp run`, `gunicorn myapp:app`, `uvicorn myapp:app` | `myapp.py` (the module named before `:app` or after `--app`) |
| `python manage.py runserver` (Django development server) | `manage.py` |
| `gunicorn mysite.wsgi`, `uvicorn mysite.asgi:application` (Django in production) | `mysite/wsgi.py` or `mysite/asgi.py` |
| `celery -A tasks worker` | `tasks.py` |

### 3. Set service name

```bash
export OTEL_SERVICE_NAME="my-service"
```

### 4. Configure endpoint

```bash
export OTEL_EXPORTER_OTLP_ENDPOINT="https://<OTLP_ENDPOINT>"
export OTEL_EXPORTER_OTLP_HEADERS="Authorization=Bearer YOUR_AUTH_TOKEN"
```

Without `OTEL_EXPORTER_OTLP_ENDPOINT`, the exporters send to `http://localhost:4318`, the OTLP/HTTP port of a local Collector.

### 5. Optional: target specific dataset

```bash
export OTEL_EXPORTER_OTLP_HEADERS="Authorization=Bearer YOUR_AUTH_TOKEN,Dash0-Dataset=my-dataset"
```

### Exporting logs over OTLP

The setup module exports `logging` records over OTLP and leaves every existing `logging` handler in place, so records still reach stdout.
Decide whether to keep the logs block of the module with this table, per [stdout vs OTLP for log delivery](../logs.md#stdout-vs-otlp-for-log-delivery):

| Condition | Logs block |
|-----------|------------|
| The repository configures a Collector `filelog` receiver, or another log agent, that collects this application's stdout | Delete it: keeping it delivers every record twice |
| Anything else | Keep it |

When you delete it, also remove `opentelemetry-instrumentation-logging` from the dependencies and the now-unused `log_exporter` lines.

When you keep it, the OTLP handler receives only records at or above the effective level of the logger that emits them, and the root logger defaults to `WARNING`.
Set the level the application logs at, for example `logging.getLogger().setLevel(logging.INFO)`, or `INFO` records are never exported.

## Complete setup

### Using environment variables

```bash
# Service identification
export OTEL_SERVICE_NAME="my-service"

# Configure endpoint
export OTEL_EXPORTER_OTLP_ENDPOINT="https://<OTLP_ENDPOINT>"
export OTEL_EXPORTER_OTLP_HEADERS="Authorization=Bearer YOUR_AUTH_TOKEN"

# main.py imports telemetry first, so a plain start is instrumented
python main.py
```

### Using .env file

Python does not automatically load `.env` files.
Use a library like [python-dotenv](https://pypi.org/project/python-dotenv/) or export variables in your shell before running:

**.env:**
```bash
OTEL_SERVICE_NAME=my-service
OTEL_EXPORTER_OTLP_ENDPOINT=https://<OTLP_ENDPOINT>
OTEL_EXPORTER_OTLP_HEADERS=Authorization=Bearer YOUR_AUTH_TOKEN
```

**Run with:**
```bash
# Using shell export
set -a && source .env && set +a
python main.py
```

When you load the file with python-dotenv instead, call `load_dotenv()` at the top of `telemetry.py`, before `configure_telemetry()` runs, because the exporters read the variables when they are constructed.

### Using a Makefile

Add targets to your `Makefile`:

```makefile
run:
	set -a && source .env && set +a && python main.py

run-console:
	OTEL_SERVICE_NAME=my-service TELEMETRY_CONSOLE=true python main.py
```

**Usage:**
```bash
make run          # Run with OTLP export to backend
make run-console  # Run with console output (no collector needed)
```

## Local development

### Console exporter

For development without a collector, set `TELEMETRY_CONSOLE=true`; the setup module then prints spans, metrics, and log records to stdout instead of exporting them:

```bash
export OTEL_SERVICE_NAME="my-service"
export TELEMETRY_CONSOLE="true"

python main.py
```

`TELEMETRY_CONSOLE` is read by the setup module itself, not by the SDK.
Use it to verify that instrumentation works before configuring a remote backend.

### Without a collector

If you use the OTLP exporters but have no collector running, exports fail with connection errors.
This is expected behavior, and the errors are printed only when the application configures a `logging` handler that writes to the console (see [exporter errors are not printed](#exporter-errors-are-not-printed)):

<!-- eval:skip -->
```
WARNING:opentelemetry.exporter.otlp.proto.http.trace_exporter:Transient error HTTPConnectionPool(host='localhost', port=4318): Max retries exceeded with url: /v1/traces
ERROR:opentelemetry.exporter.otlp.proto.http.trace_exporter:Failed to export spans batch due to timeout, max retries or shutdown.
```

**Options:**
1. Set `TELEMETRY_CONSOLE=true` during development (recommended for quick testing)
2. Run a local OpenTelemetry Collector
3. Point directly to your observability backend

## Resource configuration

Set `service.name`, `service.version`, and `deployment.environment.name` for every deployment.
See [resource attributes](../resources.md) for the full list of required and recommended attributes.

## Kubernetes setup

On Kubernetes, prefer the Dash0 Kubernetes Operator over the setup module, per [choosing a setup](#choosing-a-setup).
See [Kubernetes deployment](../platforms/k8s.md) for pod metadata injection, resource attributes, and Dash0 Kubernetes Operator guidance.

## Instrumentation libraries

Each library needs its instrumentation package installed and its instrumentor called.
Call the instrumentor in `configure_telemetry()` unless the table says to call it in the entry point:

| Library | Package | Call |
|---------|---------|------|
| Flask | `opentelemetry-instrumentation-flask` | `FlaskInstrumentor().instrument_app(app)` in the entry point, after `app = Flask(__name__)` |
| FastAPI | `opentelemetry-instrumentation-fastapi` | `FastAPIInstrumentor.instrument_app(app)` in the entry point, after `app = FastAPI()` |
| Django | `opentelemetry-instrumentation-django` | `DjangoInstrumentor().instrument()` |
| requests | `opentelemetry-instrumentation-requests` | `RequestsInstrumentor().instrument()` |
| urllib3 | `opentelemetry-instrumentation-urllib3` | `URLLib3Instrumentor().instrument()` |
| urllib (`urllib.request`) | `opentelemetry-instrumentation-urllib` | `URLLibInstrumentor().instrument()` |
| httpx | `opentelemetry-instrumentation-httpx` | `HTTPXClientInstrumentor().instrument()` |
| aiohttp (client) | `opentelemetry-instrumentation-aiohttp-client` | `AioHttpClientInstrumentor().instrument()` |
| psycopg2 | `opentelemetry-instrumentation-psycopg2` | `Psycopg2Instrumentor().instrument()` |
| psycopg (3) | `opentelemetry-instrumentation-psycopg` | `PsycopgInstrumentor().instrument()` |
| asyncpg | `opentelemetry-instrumentation-asyncpg` | `AsyncPGInstrumentor().instrument()` |
| mysql-connector | `opentelemetry-instrumentation-mysql` | `MySQLInstrumentor().instrument()` |
| pymongo | `opentelemetry-instrumentation-pymongo` | `PymongoInstrumentor().instrument()` |
| redis | `opentelemetry-instrumentation-redis` | `RedisInstrumentor().instrument()` |
| SQLAlchemy | `opentelemetry-instrumentation-sqlalchemy` | `SQLAlchemyInstrumentor().instrument()` |
| Celery | `opentelemetry-instrumentation-celery` | `CeleryInstrumentor().instrument()` |
| pika (RabbitMQ) | `opentelemetry-instrumentation-pika` | `PikaInstrumentor().instrument()` |
| confluent-kafka | `opentelemetry-instrumentation-confluent-kafka` | `ConfluentKafkaInstrumentor().instrument()` |
| boto3, botocore | `opentelemetry-instrumentation-botocore` | `BotocoreInstrumentor().instrument()` |
| grpcio | `opentelemetry-instrumentation-grpc` | `GrpcInstrumentorServer().instrument()` for servers, `GrpcInstrumentorClient().instrument()` for clients |
| logging (stdlib) | `opentelemetry-instrumentation-logging` | `LoggingInstrumentor().instrument()`, see [exporting logs over OTLP](#exporting-logs-over-otlp) |

Import each class from `opentelemetry.instrumentation.<module>`, where `<module>` is the package name after `opentelemetry-instrumentation-` with dashes replaced by underscores (for example `opentelemetry.instrumentation.aiohttp_client`).
For generative AI libraries such as `openai`, install the `opentelemetry-instrumentation-genai-*` packages per [genai](../genai.md#auto-instrumentation-packages).
`opentelemetry-bootstrap` can still suggest the retired `opentelemetry-instrumentation-openai-v2`; uninstall it if bootstrap installed it.
Refer to the [OpenTelemetry registry](https://opentelemetry.io/ecosystem/registry/?language=python) for the complete list, and verify every package per [verifying dependencies](#verifying-dependencies).

## Database query parameters

Prepared-statement parameter values are off by default.
Read [capturing database query parameters](../capture-database-query-parameters.md) first — it covers the cross-language risks and the Collector-side defence-in-depth that must be in place before enabling capture.

Python does **not** expose an environment variable.
Enable capture per instrumentor at SDK initialization:

```python
from opentelemetry.instrumentation.psycopg2 import Psycopg2Instrumentor

Psycopg2Instrumentor().instrument(capture_parameters=True)
```

The same kwarg exists on `PsycopgInstrumentor`, `AsyncPGInstrumentor`, `TortoiseORMInstrumentor`, and the dbapi-base `trace_integration(..., capture_parameters=True)`.

| | |
|---|---|
| Default | `False` |
| Attribute key | **`db.statement.parameters`** — singular attribute with plural name. Does **not** use the standard `db.query.parameter.<key>` schema. |
| Value shape | The entire DBAPI parameters tuple stringified via `str(args[1])` — one attribute carries everything, with no per-parameter keying. |
| Coverage | `dbapi` base, `psycopg`, `psycopg2`, `asyncpg`, `tortoiseorm`. |
| Silently dropped | `mysql`, `mysqlclient`, `pymysql`, `pymssql`, `sqlite3`, `aiopg` — the dbapi base supports the kwarg, but these wrappers do not forward it. |
| No-op | `sqlalchemy` has no parameter capture at all. |
| Type whitelist | None. |
| Length cap | None. |

**The attribute key is non-standard.**
A consumer or backend that keys off `db.query.parameter.*` will not pick up Python values, and `db.statement.parameters` carries the entire DBAPI parameters tuple as a single language-specific `str()` representation — per-parameter values cannot be reconstructed downstream without parsing Python repr output.
Treat the Python attribute as opaque debugging context, not as a structured replacement for `db.query.parameter.<key>`.

## Custom spans

Add business context to the traces that instrumentation libraries produce:

```python
import traceback

from opentelemetry import trace
from opentelemetry.trace import StatusCode

tracer = trace.get_tracer("my-service")

def process_order(order):
    with tracer.start_as_current_span("order.process") as span:
        try:
            span.set_attribute("order.id", order["id"])
            span.set_attribute("order.total", order["total"])
            result = save_order(order)
            return result
        except Exception as error:
            span.set_status(StatusCode.ERROR, str(error))
            ctx = span.get_span_context()
            logger.error("order.process.failed", extra={
                "trace_id": format(ctx.trace_id, "032x"),
                "span_id": format(ctx.span_id, "016x"),
                "exception.type": type(error).__name__,
                "exception.message": str(error),
                "exception.stacktrace": traceback.format_exc(),
            })
            raise
```

### Retrieving the active span

Instrumentation libraries create spans you do not control directly (e.g., the `SERVER` span for an HTTP request).
To enrich these spans with business context or set their status, retrieve the active span from the current context.
See [adding attributes to auto-instrumented spans](../spans.md#adding-attributes-to-auto-instrumented-spans) for when to use this pattern.

```python
from opentelemetry import trace

@app.route("/api/orders", methods=["POST"])
def create_order():
    span = trace.get_current_span()
    span.set_attribute("order.id", request.json["order_id"])
    span.set_attribute("tenant.id", request.headers.get("X-Tenant-Id"))
    # ... handler logic
```

`trace.get_current_span()` returns a non-recording span if no span is active.
Calling `set_attribute` or `set_status` on a non-recording span is a no-op, so no guard is needed.

### Span status rules

See [span status code](../spans.md#span-status-code) for the full rules.
This section shows how to apply them in Python.

#### Always include a status message with `ERROR`

The second argument to `set_status` is the status message.
It must contain the error type and a short explanation — enough to understand the failure without opening the full trace.

```python
from opentelemetry.trace import StatusCode

# BAD: no status message
span.set_status(StatusCode.ERROR)

# BAD: generic message with no diagnostic value
span.set_status(StatusCode.ERROR, "something went wrong")

# GOOD: specific message with error type and context
span.set_status(StatusCode.ERROR, f"TimeoutError: upstream payment service did not respond within 5s")
```

Do not include tracebacks in the status message.
Record those in a log record with `exception.stacktrace` instead.

```python
import traceback

# BAD: traceback in the status message
span.set_status(StatusCode.ERROR, traceback.format_exc())

# GOOD: short message only
span.set_status(StatusCode.ERROR, str(error))
```

#### Use `OK` only for confirmed success

Set status to `OK` when application logic has explicitly verified the operation succeeded.
Leave status `UNSET` if the code simply did not encounter an error.

```python
# GOOD: explicit confirmation from downstream
response = requests.get(url)
if response.ok:
    span.set_status(StatusCode.OK)

# BAD: setting OK speculatively
span.set_status(StatusCode.OK)
return some_function()  # might still fail after this point
```

## Structured logging

Configure your logging framework to serialize exceptions into a single structured field so that stack traces do not break the one-line-per-record contract.
See [logs](../logs.md) for general guidance on structured logging and exception stack traces.

### python-json-logger

The standard `logging` module prints multi-line stack traces by default.
Use [python-json-logger](https://pypi.org/project/python-json-logger/) to output single-line JSON with the stack trace captured in a structured field.

```python
import logging
from pythonjsonlogger.json import JsonFormatter

handler = logging.StreamHandler()
handler.setFormatter(JsonFormatter(
    fmt="%(asctime)s %(levelname)s %(name)s %(message)s",
    rename_fields={"levelname": "level", "asctime": "timestamp"},
))

logger = logging.getLogger(__name__)
logger.addHandler(handler)
logger.setLevel(logging.INFO)

try:
    process_order(order)
except Exception:
    logger.exception("order.failed", extra={"order_id": order_id})
```

`logger.exception()` automatically captures the stack trace.
The JSON formatter serializes it into an `exc_info` field as a single escaped string, keeping the log record on one line.

### structlog

[structlog](https://www.structlog.org/) produces single-line JSON output by default when configured with its JSON renderer.

```python
import structlog

structlog.configure(
    processors=[
        structlog.processors.add_log_level,
        structlog.processors.TimeStamper(fmt="iso"),
        structlog.processors.format_exc_info,
        structlog.processors.JSONRenderer(),
    ],
)

logger = structlog.get_logger()

try:
    process_order(order)
except Exception:
    logger.exception("order.failed", order_id=order_id)
```

The `format_exc_info` processor converts the stack trace into a single string field before JSON serialization.

## Graceful shutdown

Shut the providers down before the process exits, per [flushing providers on shutdown or crash](../spans.md#flushing-providers-on-shutdown-or-crash).
`TracerProvider`, `MeterProvider`, and `LoggerProvider` each register an `atexit` hook that calls their `shutdown()`, which flushes pending batches and blocks until export completes or times out.
Do not pass `shutdown_on_exit=False` to any provider, and do not register additional `atexit.register(provider.shutdown)` calls.

`atexit` hooks run on a normal exit, on `sys.exit()`, and after an unhandled exception, but **not** when the process dies from a signal it does not handle.
Python's default `SIGTERM` disposition kills the process without running `atexit`, which loses the last batches of every container stop and Kubernetes pod termination.
The setup module therefore installs a `SIGTERM` handler that raises `SystemExit`, under 2 conditions:

1. It runs on the main thread, because Python only accepts signal handlers there.
2. No other handler is installed yet.
   Gunicorn workers install their own handler before importing the application, and Uvicorn installs its own while serving; both end in a normal interpreter exit, so the `atexit` hooks run.

A process that handles `SIGTERM` in its own code must end that handler with `sys.exit()` or call `shutdown()` on the 3 providers itself:

```python
import signal
import sys
from types import FrameType

from opentelemetry import metrics, trace
from opentelemetry._logs import get_logger_provider
from opentelemetry.sdk._logs import LoggerProvider
from opentelemetry.sdk.metrics import MeterProvider
from opentelemetry.sdk.trace import TracerProvider


def handle_sigterm(signum: int, frame: FrameType | None) -> None:
    stop_accepting_work()

    # GOOD: SystemExit runs the providers' atexit hooks.
    sys.exit(0)


def flush_telemetry() -> None:
    # Alternative for a process that must not exit here (for example a worker
    # that drains in-flight jobs first): shut the providers down explicitly.
    tracer_provider = trace.get_tracer_provider()
    if isinstance(tracer_provider, TracerProvider):
        tracer_provider.shutdown()
    meter_provider = metrics.get_meter_provider()
    if isinstance(meter_provider, MeterProvider):
        meter_provider.shutdown()
    logger_provider = get_logger_provider()
    if isinstance(logger_provider, LoggerProvider):
        logger_provider.shutdown()


signal.signal(signal.SIGTERM, handle_sigterm)
```

```python
import os

# BAD: os._exit skips atexit, so the last batches are lost.
os._exit(0)
```

## Troubleshooting

### No telemetry appearing

Check, in order:

1. **The setup module runs**: start the application with `TELEMETRY_CONSOLE=true`; spans printed to stdout prove the module runs and the instrumentors are active.
   If nothing is printed, `import telemetry` is missing or is not the first import of the module the process starts from, see [step 2](#2-import-the-setup-module-first).
2. **The exporter reaches the endpoint**: configure a console `logging` handler and read the exporter errors, see [exporter errors are not printed](#exporter-errors-are-not-printed).
3. **The endpoint matches the exporter**: the OTLP/HTTP exporters need the HTTP endpoint (port 4318 on a Collector), not the gRPC one (port 4317).
4. **The SDK is enabled**: `OTEL_SDK_DISABLED` must be unset or `false`.

Setting `OTEL_TRACES_EXPORTER`, `OTEL_METRICS_EXPORTER`, `OTEL_LOGS_EXPORTER`, or `OTEL_EXPORTER_OTLP_PROTOCOL` changes nothing with this setup, see [environment variables](#environment-variables).

### Exporter errors are not printed

The exporters report failures through the standard `logging` module under the `opentelemetry` logger.
Once `LoggingInstrumentor` attaches its OTLP handler to the root logger, Python no longer falls back to printing warnings to stderr, so export failures disappear silently.
Attach a console handler to the root logger (`logging.getLogger()`), not only to a module logger, for example the JSON handler from [structured logging](#structured-logging).
During debugging, configure one before `import telemetry` runs:

```python
import logging

logging.basicConfig(level=logging.INFO)

import telemetry  # noqa: E402,F401
```

The Python SDK does not read `OTEL_LOG_LEVEL`; set the level of the `opentelemetry` logger instead, for example `logging.getLogger("opentelemetry").setLevel(logging.DEBUG)`.

### Connection errors

<!-- eval:skip -->
```
WARNING:opentelemetry.exporter.otlp.proto.http.trace_exporter:Transient error HTTPConnectionPool(host='localhost', port=4318): Max retries exceeded with url: /v1/traces
```

This means the SDK is working but cannot reach the collector:
- **No collector running**: Start a local collector or set `TELEMETRY_CONSOLE=true`
- **Wrong endpoint**: Check `OTEL_EXPORTER_OTLP_ENDPOINT` is correct
- **Port mismatch**: OTLP/HTTP uses 4318, gRPC uses 4317

### Missing instrumentations

**Symptom**: Telemetry arrives, but a specific library produces no spans.

**Fix**:
1. Run `opentelemetry-bootstrap` in the application's virtual environment and confirm the library's instrumentation package is listed, per [verifying dependencies](#verifying-dependencies).
2. Install the package and add its instrumentor call from [instrumentation libraries](#instrumentation-libraries).
3. Confirm the application does not import the library's functions before `import telemetry`.

## Resources

- [OpenTelemetry Python Documentation](https://opentelemetry.io/docs/languages/python/)
- [OpenTelemetry Python SDK](https://pypi.org/project/opentelemetry-sdk/)
- [OTLP/HTTP exporter](https://pypi.org/project/opentelemetry-exporter-otlp-proto-http/)
- [Environment Variable Specification](https://opentelemetry.io/docs/specs/otel/configuration/sdk-environment-variables/)
- [Dash0 Kubernetes Operator](https://github.com/dash0hq/dash0-operator)
