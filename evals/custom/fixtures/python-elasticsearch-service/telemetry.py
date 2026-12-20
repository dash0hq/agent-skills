# Eval fixture: the in-code OpenTelemetry setup of the pre-instrumented
# upgrade fixture (see evals/fixtures/README.md, "Pre-instrumented fixture
# exception"). app.py imports this module first; it registers a tracer
# provider exporting over OTLP/HTTP and calls the instrumentors for the
# libraries app.py uses, including the retired elasticsearch instrumentation
# the upgrade scenario must drop. The exporter reads OTEL_EXPORTER_OTLP_ENDPOINT
# and OTEL_EXPORTER_OTLP_HEADERS; Resource.create() reads OTEL_SERVICE_NAME.
import signal
import sys
import threading
from types import FrameType

from opentelemetry import trace
from opentelemetry.exporter.otlp.proto.http.trace_exporter import OTLPSpanExporter
from opentelemetry.instrumentation.elasticsearch import ElasticsearchInstrumentor
from opentelemetry.instrumentation.flask import FlaskInstrumentor
from opentelemetry.instrumentation.urllib import URLLibInstrumentor
from opentelemetry.sdk.resources import Resource
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import BatchSpanProcessor
from opentelemetry.sdk.trace.sampling import ALWAYS_ON


def _exit_on_sigterm(signum: int, frame: FrameType | None) -> None:
    sys.exit(128 + signum)


def configure_telemetry() -> None:
    tracer_provider = TracerProvider(resource=Resource.create(), sampler=ALWAYS_ON)
    tracer_provider.add_span_processor(BatchSpanProcessor(OTLPSpanExporter()))
    trace.set_tracer_provider(tracer_provider)

    FlaskInstrumentor().instrument()
    URLLibInstrumentor().instrument()
    ElasticsearchInstrumentor().instrument()

    if (
        threading.current_thread() is threading.main_thread()
        and signal.getsignal(signal.SIGTERM) is signal.SIG_DFL
    ):
        signal.signal(signal.SIGTERM, _exit_on_sigterm)


configure_telemetry()
