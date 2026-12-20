---
title: 'GenAI and agent instrumentation'
impact: HIGH
tags:
  - genai
  - llm
  - agents
  - tools
  - mcp
  - sensitive-data
---

# GenAI and agent instrumentation

Apply this rule when the application calls a large language model (LLM), an embeddings model, or a hosted agent, or runs an agent loop that executes tools.
Detect this from the dependencies: a provider SDK such as `openai`, `anthropic`, `@anthropic-ai/sdk`, `google-genai`, or `boto3` with `bedrock-runtime` calls, or an agent framework such as LangChain, LangGraph, LlamaIndex, CrewAI, or the OpenAI Agents SDK.
Set up the base SDK first by following the language rule in [sdks](./sdks); this rule adds GenAI-specific spans, attributes, metrics, and content-capture policy on top.

The conventions are the [OpenTelemetry GenAI semantic conventions](https://github.com/open-telemetry/semantic-conventions-genai), which moved out of the main semantic-conventions repository and restarted versioning at `v0.1.0`.
They have `Development` status and change often, so the attribute and metric names below follow `v0.1.0`.
Auto-instrumentation packages lag behind the specification; see [Spec and package drift](#spec-and-package-drift) before asserting on a name.
For the attribute reference and the renames from older GenAI names, see [GenAI attributes](../../otel-semantic-conventions/rules/attributes.md#genai) and [GenAI conventions versioning](../../otel-semantic-conventions/rules/versioning.md#genai-conventions-versioning) in the `otel-semantic-conventions` skill.

## Decision process

Evaluate these steps in order for each GenAI call site in the codebase:

1. **Find an auto-instrumentation package for the provider SDK or framework.**
   Look the library up in the [package table](#auto-instrumentation-packages).
   If a package exists, install it after verifying it per [verify-dependencies](./verify-dependencies.md), and do not create manual spans for the calls it covers.
2. **Instrument the remaining calls manually.**
   Wrap every model call, embeddings call, tool execution, and agent invocation that no package covers in a span from the [span types table](#span-types).
3. **Set `gen_ai.conversation.id` wherever the application has a conversation identifier.**
   Follow [Conversation ID](#conversation-id).
4. **Leave content capture off.**
   Enable it only under the conditions in [Content capture](#content-capture), and choose the signal that carries the content per [Choosing spans or log records for content](#choosing-spans-or-log-records-for-content).
5. **Shut the providers down before the process exits.**
   Follow [flushing providers on shutdown or crash](./spans.md#flushing-providers-on-shutdown-or-crash); a CLI agent or batch job loses its last spans and log records otherwise.

## Auto-instrumentation packages

Use the official OpenTelemetry packages in this table.
Do not substitute packages from third-party projects such as OpenLLMetry or OpenLIT: several of them publish under the same `opentelemetry-instrumentation-*` prefix (for example `opentelemetry-instrumentation-anthropic` and `opentelemetry-instrumentation-langchain` on PyPI) but follow different attribute names.

| Language | Library | Package | Notes |
|---|---|---|---|
| Python | `openai` | `opentelemetry-instrumentation-genai-openai` | Replaces `opentelemetry-instrumentation-openai-v2`. |
| Python | `anthropic` | `opentelemetry-instrumentation-genai-anthropic` | |
| Python | `google-genai` | `opentelemetry-instrumentation-google-genai` | |
| Python | `boto3` (Bedrock) | `opentelemetry-instrumentation-genai-bedrock` | |
| Python | LangChain, LangGraph | `opentelemetry-instrumentation-genai-langchain` | |
| Python | LlamaIndex | `opentelemetry-instrumentation-genai-llama-index` | |
| Python | OpenAI Agents SDK | `opentelemetry-instrumentation-genai-openai-agents` | |
| Node.js | `openai` | `@opentelemetry/instrumentation-openai` | Emits older convention names; see [Spec and package drift](#spec-and-package-drift). |
| Node.js | `@anthropic-ai/sdk` below `0.134.0` | `@opentelemetry/instrumentation-anthropic` | Records only provider, operation, model, and errors. |
| Node.js | `@anthropic-ai/sdk` `0.134.0` and later | none | The SDK emits GenAI spans itself when a tracer provider is registered. |

The Python packages live in the [opentelemetry-python-genai](https://github.com/open-telemetry/opentelemetry-python-genai) repository and are pre-releases (`b` versions), so pin the exact version that `pip index versions <package> --pre` reports.
They use the latest GenAI conventions unconditionally: do not set `OTEL_SEMCONV_STABILITY_OPT_IN=gen_ai_latest_experimental` for them.
Set that variable only when the installed package's README documents it.

In Python, install the package and call its instrumentor in code, in `configure_telemetry()` per [Python instrumentation libraries](./sdks/python.md#instrumentation-libraries), so it runs before the application creates its provider client:

<!-- eval:skip -->
```bash
pip install "opentelemetry-instrumentation-genai-openai==<verified version>"
```

<!-- eval:fragment -->
```python
from opentelemetry.instrumentation.genai.openai import OpenAIInstrumentor

OpenAIInstrumentor().instrument()
```

<!-- eval:fragment -->
```typescript
import { NodeSDK } from '@opentelemetry/sdk-node';
import { OpenAIInstrumentation } from '@opentelemetry/instrumentation-openai';

const sdk = new NodeSDK({
  instrumentations: [new OpenAIInstrumentation()],
});
sdk.start();
```

For Go, Java, .NET, Ruby, PHP, Rust, and Scala, no official GenAI instrumentation exists; use [Manual instrumentation](#manual-instrumentation).

## Span types

Every GenAI span sets `gen_ai.operation.name`, and the span name starts with that value.
Use the first name pattern for which all attributes are known, and fall back to the bare operation name.

| Operation | `gen_ai.operation.name` | Span kind | Span name | Required attributes |
|---|---|---|---|---|
| Chat completion | `chat` | `CLIENT` | `chat {gen_ai.request.model}` | `gen_ai.operation.name`, `gen_ai.provider.name` |
| Legacy text completion | `text_completion` | `CLIENT` | `text_completion {gen_ai.request.model}` | `gen_ai.operation.name`, `gen_ai.provider.name` |
| Multimodal generation (Gemini) | `generate_content` | `CLIENT` | `generate_content {gen_ai.request.model}` | `gen_ai.operation.name`, `gen_ai.provider.name` |
| Embeddings | `embeddings` | `CLIENT` | `embeddings {gen_ai.request.model}` | `gen_ai.operation.name`, `gen_ai.provider.name` |
| Retrieval in the application or framework | `retrieval` | `INTERNAL` | `retrieval` | `gen_ai.operation.name` |
| Tool execution | `execute_tool` | `INTERNAL` | `execute_tool {gen_ai.tool.name}` | `gen_ai.operation.name`, `gen_ai.tool.name` |
| Agent creation on a remote service | `create_agent` | `CLIENT` | `create_agent {gen_ai.agent.name}` | `gen_ai.operation.name`, `gen_ai.provider.name` |
| Agent invocation in the same process, model-driven control flow | `invoke_agent` | `INTERNAL` | `invoke_agent {gen_ai.agent.name}` | `gen_ai.operation.name` |
| Agent invocation in the same process, application-defined control flow (graph, crew, workflow) | `invoke_workflow` | `INTERNAL` | `invoke_workflow {gen_ai.agent.name}` | `gen_ai.operation.name` |
| Agent invocation on a remote service | `invoke_agent` | `CLIENT` | `invoke_agent {gen_ai.agent.name}` | `gen_ai.operation.name` |
| Planning or task decomposition step | `plan` | `INTERNAL` | `plan {gen_ai.agent.name}` | `gen_ai.operation.name` |

Apply these rules to every GenAI span:

- **Set the sampling-relevant attributes at span creation.**
  Pass `gen_ai.operation.name`, `gen_ai.provider.name`, `gen_ai.request.model`, `gen_ai.agent.name`, `gen_ai.tool.name`, `server.address`, and `server.port` in the start-span call, not afterwards.
- **Use the well-known `gen_ai.provider.name` values.**
  Use `openai`, `anthropic`, `aws.bedrock`, `azure.ai.openai`, `azure.ai.inference`, `gcp.gemini` (AI Studio endpoint), `gcp.vertex_ai`, `gcp.gen_ai` (Google endpoint unknown), `cohere`, `mistral`, `groq`, `deepseek`, `perplexity`, `x_ai`, `ollama`, `ibm.watsonx.ai`, or `moonshot_ai`.
  In manual spans for an OpenAI-compatible client pointed at another vendor, use that vendor's value, not `openai`.
  Auto-instrumentation packages set the value themselves and offer no override; do not post-process it.
- **Cover retries in one span.**
  The span covers the logical call as the caller observes it, including SDK retries; do not open a span per HTTP attempt.
- **Record request attributes before the call and response attributes after it.**
  Response attributes are `gen_ai.response.id`, `gen_ai.response.model`, `gen_ai.response.finish_reasons`, `gen_ai.usage.input_tokens`, and `gen_ai.usage.output_tokens`.
  Set cache and reasoning token counts (`gen_ai.usage.cache_read.input_tokens`, `gen_ai.usage.cache_write.input_tokens`, `gen_ai.usage.reasoning.output_tokens`) only when the provider reports them and they are non-zero.
- **Set `error.type` and `ERROR` status on failure.**
  Use the provider's error code or the exception class name as `error.type`, set the span status message per [span status code](./spans.md#span-status-code), and record the exception as a log record per [recording exceptions](./spans.md#recording-exceptions).
  When a tool returns a result that signals failure without raising, still set `error.type` and `ERROR` status on the `execute_tool` span.
- **Do not sum `gen_ai.usage.*` across spans of different types.**
  An `invoke_agent` span's token counts already include its `chat` children; use the token metrics for totals.

### Trace shapes

Produce these parent and child structures.
An agent loop with tool calls:

<!-- eval:skip -->
```
invoke_agent support-agent            INTERNAL  gen_ai.conversation.id=TEST-0001
├── chat gpt-4o                       CLIENT    finish_reasons=["tool_calls"]
├── execute_tool lookup_order         INTERNAL  gen_ai.tool.call.id=call_1
│   └── GET /orders/{id}              CLIENT    (HTTP auto-instrumentation)
├── execute_tool refund_order         INTERNAL  gen_ai.tool.call.id=call_2
└── chat gpt-4o                       CLIENT    finish_reasons=["stop"]
```

Retrieval-augmented generation:

<!-- eval:skip -->
```
invoke_workflow answer-question       INTERNAL
├── embeddings text-embedding-3-small CLIENT
├── retrieval                         INTERNAL  gen_ai.retrieval.top_k=5
│   └── SELECT documents              CLIENT    (database auto-instrumentation)
└── chat gpt-4o                       CLIENT
```

In a CLI, job, or worker that runs an agent, the `INTERNAL` `invoke_agent` or `invoke_workflow` span is the root span.
It satisfies [root spans must not be CLIENT](./spans.md#root-spans-must-not-be-client); do not wrap it in an extra `SERVER` span.

Calls to a vector store or search service from a `retrieval` span follow the database or HTTP conventions; do not give them GenAI attributes.
Parallel tool calls are sibling `execute_tool` spans under the same parent.
A nested agent is an `invoke_agent` span under the parent agent's `execute_tool` span; set `gen_ai.agent.invocation.root=true` only on the outermost `invoke_agent` span.

## Manual instrumentation

Use this pattern for every model call and tool execution that no package covers.
The block below shows an agent loop with `invoke_agent`, `chat`, and `execute_tool` spans; `ModelClient` stands in for the provider SDK.

```python
# genai_agent.py
import logging
import traceback
from dataclasses import dataclass, field
from typing import Any, Callable

from opentelemetry import trace
from opentelemetry.trace import Span, SpanKind, StatusCode

tracer = trace.get_tracer("support-agent", "1.0.0")
logger = logging.getLogger(__name__)


@dataclass
class ToolCall:
    id: str
    name: str
    arguments: dict[str, Any]


@dataclass
class ModelResponse:
    id: str
    model: str
    finish_reason: str
    input_tokens: int
    output_tokens: int
    text: str
    tool_calls: list[ToolCall] = field(default_factory=list)


class ModelClient:
    """Stand-in for the provider SDK client."""

    server_address = "api.openai.com"

    def complete(self, model: str, messages: list[dict[str, Any]]) -> ModelResponse:
        raise NotImplementedError


def record_failure(span: Span, operation: str, error: Exception) -> None:
    span.set_attribute("error.type", type(error).__qualname__)
    span.set_status(StatusCode.ERROR, f"{type(error).__name__}: {error}")
    ctx = span.get_span_context()
    logger.error(f"{operation}.failed", extra={
        "trace_id": format(ctx.trace_id, "032x"),
        "span_id": format(ctx.span_id, "016x"),
        "exception.type": type(error).__name__,
        "exception.message": str(error),
        "exception.stacktrace": traceback.format_exc(),
    })


def chat(client: ModelClient, conversation_id: str, model: str,
         messages: list[dict[str, Any]]) -> ModelResponse:
    with tracer.start_as_current_span(
        f"chat {model}",
        kind=SpanKind.CLIENT,
        attributes={
            "gen_ai.operation.name": "chat",
            "gen_ai.provider.name": "openai",
            "gen_ai.request.model": model,
            "gen_ai.conversation.id": conversation_id,
            "server.address": client.server_address,
            "server.port": 443,
        },
        record_exception=False,
        set_status_on_exception=False,
    ) as span:
        try:
            response = client.complete(model, messages)
        except Exception as error:
            record_failure(span, "gen_ai.chat", error)
            raise
        span.set_attributes({
            "gen_ai.response.id": response.id,
            "gen_ai.response.model": response.model,
            "gen_ai.response.finish_reasons": [response.finish_reason],
            "gen_ai.usage.input_tokens": response.input_tokens,
            "gen_ai.usage.output_tokens": response.output_tokens,
        })
        return response


def execute_tool(conversation_id: str, call: ToolCall,
                 tools: dict[str, Callable[..., dict[str, Any]]]) -> dict[str, Any]:
    with tracer.start_as_current_span(
        f"execute_tool {call.name}",
        kind=SpanKind.INTERNAL,
        attributes={
            "gen_ai.operation.name": "execute_tool",
            "gen_ai.tool.name": call.name,
            "gen_ai.tool.call.id": call.id,
            "gen_ai.tool.type": "function",
            "gen_ai.agent.name": "support-agent",
            "gen_ai.conversation.id": conversation_id,
        },
        record_exception=False,
        set_status_on_exception=False,
    ) as span:
        try:
            result = tools[call.name](**call.arguments)
        except Exception as error:
            record_failure(span, "gen_ai.execute_tool", error)
            raise
        if "error" in result:
            # The tool reported a failure without raising.
            span.set_attribute("error.type", "_OTHER")
            span.set_status(StatusCode.ERROR, f"tool {call.name} returned an error result")
        return result


def invoke_agent(client: ModelClient, conversation_id: str, user_message: str,
                 tools: dict[str, Callable[..., dict[str, Any]]]) -> str:
    with tracer.start_as_current_span(
        "invoke_agent support-agent",
        kind=SpanKind.INTERNAL,
        attributes={
            "gen_ai.operation.name": "invoke_agent",
            "gen_ai.agent.name": "support-agent",
            "gen_ai.agent.invocation.root": True,
            "gen_ai.conversation.id": conversation_id,
            "gen_ai.request.model": "gpt-4o",
        },
        record_exception=False,
        set_status_on_exception=False,
    ) as span:
        messages: list[dict[str, Any]] = [{"role": "user", "content": user_message}]
        try:
            while True:
                response = chat(client, conversation_id, "gpt-4o", messages)
                if not response.tool_calls:
                    return response.text
                for call in response.tool_calls:
                    result = execute_tool(conversation_id, call, tools)
                    messages.append({"role": "tool", "tool_call_id": call.id, "content": str(result)})
        except Exception as error:
            record_failure(span, "gen_ai.invoke_agent", error)
            raise
```

The same `chat` span in TypeScript:

```typescript
import { SpanKind, SpanStatusCode, trace } from '@opentelemetry/api';

const tracer = trace.getTracer('support-agent', '1.0.0');

interface ModelResponse {
  id: string;
  model: string;
  finishReason: string;
  inputTokens: number;
  outputTokens: number;
  text: string;
}

interface ModelClient {
  serverAddress: string;
  complete(model: string, messages: Array<{ role: string; content: string }>): Promise<ModelResponse>;
}

export async function chat(
  client: ModelClient,
  conversationId: string,
  model: string,
  messages: Array<{ role: string; content: string }>,
): Promise<ModelResponse> {
  return tracer.startActiveSpan(
    `chat ${model}`,
    {
      kind: SpanKind.CLIENT,
      attributes: {
        'gen_ai.operation.name': 'chat',
        'gen_ai.provider.name': 'openai',
        'gen_ai.request.model': model,
        'gen_ai.conversation.id': conversationId,
        'server.address': client.serverAddress,
        'server.port': 443,
      },
    },
    async (span) => {
      try {
        const response = await client.complete(model, messages);
        span.setAttributes({
          'gen_ai.response.id': response.id,
          'gen_ai.response.model': response.model,
          'gen_ai.response.finish_reasons': [response.finishReason],
          'gen_ai.usage.input_tokens': response.inputTokens,
          'gen_ai.usage.output_tokens': response.outputTokens,
        });
        return response;
      } catch (err) {
        const error = err as Error;
        span.setAttribute('error.type', error.name);
        span.setStatus({ code: SpanStatusCode.ERROR, message: `${error.name}: ${error.message}` });
        throw err;
      } finally {
        span.end();
      }
    },
  );
}
```

The same `execute_tool` span in Go:

```go
package agent

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("support-agent")

type ToolCall struct {
	ID        string
	Name      string
	Arguments map[string]any
}

type Tool func(ctx context.Context, args map[string]any) (map[string]any, error)

func ExecuteTool(ctx context.Context, conversationID string, call ToolCall, tools map[string]Tool) (map[string]any, error) {
	ctx, span := tracer.Start(ctx, "execute_tool "+call.Name,
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("gen_ai.operation.name", "execute_tool"),
			attribute.String("gen_ai.tool.name", call.Name),
			attribute.String("gen_ai.tool.call.id", call.ID),
			attribute.String("gen_ai.tool.type", "function"),
			attribute.String("gen_ai.agent.name", "support-agent"),
			attribute.String("gen_ai.conversation.id", conversationID),
		),
	)
	defer span.End()

	tool, ok := tools[call.Name]
	if !ok {
		span.SetAttributes(attribute.String("error.type", "unknown_tool"))
		span.SetStatus(codes.Error, "unknown tool "+call.Name)
		return nil, fmt.Errorf("unknown tool %q", call.Name)
	}
	result, err := tool(ctx, call.Arguments)
	if err != nil {
		span.SetAttributes(attribute.String("error.type", fmt.Sprintf("%T", err)))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	return result, nil
}
```

### Streaming responses

For a streamed model response, keep the span open until the stream is fully consumed, the caller stops reading, or the stream fails:

1. Start the span before sending the request and set `gen_ai.request.stream=true`.
2. On the first chunk, set `gen_ai.response.time_to_first_chunk` to the seconds elapsed since the span started.
3. When the stream completes, set the response and usage attributes from the final chunk, then end the span.
4. When the stream fails mid-way, set `error.type` and `ERROR` status, then end the span.
   Report the finish reason `error` for an unexpected end and `interrupted` when the caller closed the stream without an error.

<!-- eval:fragment -->
```python
start = time.monotonic()
first_chunk_seen = False
with tracer.start_as_current_span(f"chat {model}", kind=SpanKind.CLIENT, attributes={
    "gen_ai.operation.name": "chat",
    "gen_ai.provider.name": "openai",
    "gen_ai.request.model": model,
    "gen_ai.request.stream": True,
}) as span:
    for chunk in client.stream(model, messages):
        if not first_chunk_seen:
            span.set_attribute("gen_ai.response.time_to_first_chunk", time.monotonic() - start)
            first_chunk_seen = True
        yield chunk.text
    span.set_attributes({
        "gen_ai.response.finish_reasons": [chunk.finish_reason],
        "gen_ai.usage.input_tokens": chunk.usage.input_tokens,
        "gen_ai.usage.output_tokens": chunk.usage.output_tokens,
    })
```

### Recording content as log records

When the capture mode is `EVENT_ONLY` per [Choosing spans or log records for content](#choosing-spans-or-log-records-for-content), emit one `gen_ai.client.inference.operation.details` log record per model call through the OpenTelemetry Logs API, not through the language's logging library.
Follow these rules:

1. Emit the record inside the `chat` span, after the response attributes are set, so the record carries the span's trace and span IDs.
2. Set the event name to `gen_ai.client.inference.operation.details` and the severity to `DEBUG`.
3. Copy the span's request and response attributes onto the record.
4. Add `gen_ai.input.messages` and `gen_ai.output.messages` only when the mode is `EVENT_ONLY`, as structured values that follow the [input](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/model/gen-ai/gen-ai-input-messages.json) and [output](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/model/gen-ai/gen-ai-output-messages.json) message schemas: a list of messages, each with a `role` and a list of typed `parts`.
   Do not serialize them to a JSON string.
5. Emit nothing in the other modes: the span already carries the request and response attributes.

```python
# genai_events.py
import os
from typing import Any

from opentelemetry._logs import SeverityNumber, get_logger

event_logger = get_logger("support-agent", "1.0.0")


def content_on_events() -> bool:
    mode = os.environ.get("OTEL_INSTRUMENTATION_GENAI_CAPTURE_CONTENT", "NO_CONTENT")
    return mode.upper() == "EVENT_ONLY"


def to_message(role: str, text: str) -> dict[str, Any]:
    return {"role": role, "parts": [{"type": "text", "content": text}]}


def emit_inference_details(span_attributes: dict[str, Any],
                           input_messages: list[dict[str, Any]],
                           output_text: str) -> None:
    """Call inside the chat span, after setting the response attributes on it."""
    if not content_on_events():
        return
    attributes: dict[str, Any] = dict(span_attributes)
    attributes["gen_ai.input.messages"] = [
        to_message(message["role"], str(message["content"])) for message in input_messages
    ]
    attributes["gen_ai.output.messages"] = [to_message("assistant", output_text)]
    event_logger.emit(
        event_name="gen_ai.client.inference.operation.details",
        severity_number=SeverityNumber.DEBUG,
        attributes=attributes,
    )
```

The `to_message` helper covers text only; map tool calls and tool results to the `tool_call` and `tool_call_response` part types of the schema.

## Conversation ID

`gen_ai.conversation.id` groups every span of one conversation or session across traces.
A conversation spans many user turns, and each turn is usually its own trace, so this attribute is the only link between them.

1. **Use the identifier the application already has.**
   Look for a chat thread ID, session ID, ticket ID, or the conversation ID the provider returns (for example an OpenAI Responses `conversation` ID or an Assistants `thread_id`).
2. **If the application has none, create one where the conversation starts and store it with the conversation state.**
   A CLI creates it at invocation, a chat backend when the thread is created, and a bot when the thread or direct message starts.
3. **Set the same value on every `invoke_agent`, `chat`, and `execute_tool` span of the conversation.**
   Pass it as a parameter or read it from the conversation state; for auto-instrumented spans, follow [Conversation ID on auto-instrumented spans](#conversation-id-on-auto-instrumented-spans).
4. **Do not use a fallback value.**
   Never use the trace ID, a per-call UUID, or a hash of the prompt: each produces a different value per call and splits the conversation.

```python
# BAD: a new ID per model call splits one conversation into many
response = chat(client, str(uuid.uuid4()), "gpt-4o", messages)

# GOOD: the ID comes from the stored conversation
response = chat(client, session.conversation_id, "gpt-4o", messages)
```

### Conversation ID on auto-instrumented spans

Auto-instrumented `chat` spans do not read the conversation ID from your manual spans.
Apply the row for the language in use:

| Language | Mechanism |
|---|---|
| Python, with an `opentelemetry-instrumentation-genai-*` package | Open the agent span with `TelemetryHandler.invoke_local_agent(...)` from `opentelemetry-util-genai`, which the package already depends on, and pass `conversation_id`; the package's `chat` spans inside it inherit the value. |
| Node.js | No mechanism exists; set the attribute on manual spans only, and expect the auto-instrumented `chat` spans to lack it. |

<!-- eval:fragment -->
```python
from opentelemetry.util.genai.handler import TelemetryHandler

handler = TelemetryHandler(instrumentation_scope_name="support-agent")

with handler.invoke_local_agent(
    agent_name="support-agent",
    request_model="gpt-4o",
    conversation_id=session.conversation_id,
):
    # chat spans from the auto-instrumented openai client inherit gen_ai.conversation.id
    response = client.chat.completions.create(model="gpt-4o", messages=messages, tools=tool_specs)
```

The handler also emits the `invoke_agent` span and `gen_ai.invoke_agent.duration`, so do not create a second manual `invoke_agent` span around it.
Its `tool(...)` spans do not carry `gen_ai.conversation.id`; set the attribute on them yourself.

### Agent-to-agent calls over HTTP

When one agent calls another over HTTP, including the [A2A protocol](https://a2a-protocol.org/), propagate both the trace context and the conversation ID:

1. Use the HTTP client's auto-instrumentation, or `propagation.inject()` on the request headers when the client is not instrumented.
2. Send the conversation ID in the request payload field that the protocol defines (for A2A, `contextId`), not in a custom header.
3. On the receiving agent, rely on the HTTP server's auto-instrumentation to extract the context, and read the conversation ID from the payload.

## Content capture

Prompts, model responses, system instructions, tool definitions, tool arguments, and tool results are request and response bodies.
They are covered by the [sensitive-data](./sensitive-data.md) rules and are off by default in every instrumentation.

Leave content capture off unless one of these conditions is true:

1. The code, environment files, or deployment manifests already enable it.
2. The request explicitly asks for prompt, response, or tool-argument capture.

When either condition is true, enable capture only for environments that are not production (identify them by `deployment.environment.name` per [resources](./resources.md)), and record the decision in the configuration file next to the setting.

Content capture governs these attributes; never set any of them by hand in manual instrumentation unless capture is enabled:

| Attribute | Span types |
|---|---|
| `gen_ai.input.messages`, `gen_ai.output.messages` | `chat`, `text_completion`, `generate_content`, `invoke_agent` |
| `gen_ai.system_instructions`, `gen_ai.tool.definitions` | `chat`, `text_completion`, `generate_content`, `invoke_agent`, `create_agent` |
| `gen_ai.tool.call.arguments`, `gen_ai.tool.call.result` | `execute_tool`, MCP spans |
| `gen_ai.retrieval.query.text`, `gen_ai.retrieval.documents` | `retrieval` |
| `gen_ai.prompt.variables` | `chat`, MCP `prompts/get` spans |

### Choosing spans or log records for content

The specification lets content travel on the spans, on a log-based event, or on both.
The event for model calls is `gen_ai.client.inference.operation.details`: a log record with `DEBUG` severity, emitted in the context of the inference span so it carries that span's trace and span IDs.
It holds the same request and response attributes as the span, plus the content attributes when capture includes events.

| Mode | Content goes to |
|---|---|
| `NO_CONTENT` (default) | Neither signal. |
| `SPAN_ONLY` | Span attributes. |
| `EVENT_ONLY` | `gen_ai.client.inference.operation.details` log records. |
| `SPAN_AND_EVENT` | Both; this duplicates every prompt and response. |

Choose the mode with these criteria, in order:

1. **Use `EVENT_ONLY` when the application exports logs over OTLP**: a logger provider with an OTLP exporter is configured in code, or, for instrumentation that an operator injects, the container environment sets `OTEL_LOGS_EXPORTER` to `otlp`.
   Content in log records can be dropped by severity, routed, and retained separately from traces, which keeps large bodies off the spans.
2. **Use `SPAN_ONLY` when the application exports no logs over OTLP.**
3. **Never use `SPAN_AND_EVENT`.**

In manual instrumentation, never record messages as span events (`span.add_event(...)`), and never emit the per-message events `gen_ai.system.message`, `gen_ai.user.message`, `gen_ai.assistant.message`, `gen_ai.tool.message`, or `gen_ai.choice`: the conventions deprecated them in favour of `gen_ai.client.inference.operation.details`.

Node.js `@opentelemetry/instrumentation-openai` `0.24.1` still emits the deprecated per-message events for the Chat Completions API, with `INFO` severity, on every call; their body carries the content only when capture is enabled.
It emits `gen_ai.client.inference.operation.details` only for the Responses API, and never puts content on spans.
Do not filter these events out in the application, and query their event names, not the specification's, when validating a Node.js service.

### Content-capture variables

The specification names the variable `OTEL_INSTRUMENTATION_GENAI_CAPTURE_CONTENT` with the values above, but the current Python and Node.js packages read `OTEL_INSTRUMENTATION_GENAI_CAPTURE_MESSAGE_CONTENT`.
Set the variable that the installed package's README documents; manual instrumentation reads the specification variable, as in [Recording content as log records](#recording-content-as-log-records).

| Package | Variable | `SPAN_ONLY` value | `EVENT_ONLY` value |
|---|---|---|---|
| Python `opentelemetry-instrumentation-genai-*`, `opentelemetry-instrumentation-google-genai` | `OTEL_INSTRUMENTATION_GENAI_CAPTURE_MESSAGE_CONTENT` | `span_only` | `event_only` |
| Node.js `@opentelemetry/instrumentation-openai` | `OTEL_INSTRUMENTATION_GENAI_CAPTURE_MESSAGE_CONTENT` | not supported | `true` (log records only) |
| Manual instrumentation | `OTEL_INSTRUMENTATION_GENAI_CAPTURE_CONTENT` | `SPAN_ONLY` | `EVENT_ONLY` |

<!-- eval:skip -->
```bash
# .env.development: content capture is enabled for local development only
OTEL_INSTRUMENTATION_GENAI_CAPTURE_MESSAGE_CONTENT=event_only
```

The Python packages emit `gen_ai.client.inference.operation.details` whenever a logger provider is configured, also under `NO_CONTENT`; those records carry no content, only the request and response attributes.
Content values are large; also add a Collector-side redaction or truncation rule for `gen_ai.input.messages` and `gen_ai.output.messages`, on spans or on log records depending on the mode, per [defence in depth with the Collector](./sensitive-data.md#defence-in-depth-with-the-collector).

## Metrics

Auto-instrumentation packages emit their own metrics; do not duplicate them.
For manual instrumentation, emit these histograms with the bucket boundaries shown:

| Metric | Unit | Record | Bucket boundaries |
|---|---|---|---|
| `gen_ai.client.inference.duration` | `s` | Once per `chat`, `text_completion`, or `generate_content` call, including failures | `[0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60]` |
| `gen_ai.client.inference.operation.input_tokens` | `{token}` | Input tokens per inference call; record `0` when usage is missing | `[1, 4, 16, 64, 256, 1024, 4096, 16384, 65536, 262144, 1048576, 4194304, 16777216, 67108864]` |
| `gen_ai.client.inference.operation.output_tokens` | `{token}` | Output tokens per inference call; record `0` when usage is missing | Same as input tokens |
| `gen_ai.execute_tool.duration` | `s` | Once per tool execution | `[0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60]` |
| `gen_ai.invoke_agent.duration` | `s` | Once per in-process agent invocation | `[0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300, 600, 1800, 3600, 7200, 21600, 43200, 86400]` |

Use `gen_ai.client.inference.time_to_first_chunk` (`s`) for streamed calls.
Set these metric attributes, plus `error.type` on failure:

| Metric | Attributes |
|---|---|
| `gen_ai.client.inference.*` | `gen_ai.operation.name`, `gen_ai.provider.name`, `gen_ai.request.model`, `gen_ai.response.model`, `server.address`, `server.port` |
| `gen_ai.execute_tool.duration` | `gen_ai.operation.name`, `gen_ai.tool.name`, `gen_ai.tool.type`, `gen_ai.agent.name` |
| `gen_ai.invoke_agent.duration` | `gen_ai.operation.name`, `gen_ai.agent.name`, `gen_ai.request.model` |

Never put `gen_ai.conversation.id`, `gen_ai.response.id`, or `gen_ai.tool.call.id` on a metric: they are unbounded, per [cardinality](./metrics.md).

```python
# genai_metrics.py
from opentelemetry import metrics

meter = metrics.get_meter("support-agent", "1.0.0")

inference_duration = meter.create_histogram(
    "gen_ai.client.inference.duration",
    unit="s",
    description="GenAI client inference operation duration.",
    explicit_bucket_boundaries_advisory=[0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60],
)


def record_inference(duration_s: float, model: str, error_type: str | None) -> None:
    attributes: dict[str, str] = {
        "gen_ai.operation.name": "chat",
        "gen_ai.provider.name": "openai",
        "gen_ai.request.model": model,
    }
    if error_type is not None:
        attributes["error.type"] = error_type
    inference_duration.record(duration_s, attributes)
```

## MCP

For [Model Context Protocol](https://modelcontextprotocol.io/) clients and servers, use the MCP SDK's built-in OpenTelemetry support when it has one; otherwise create spans as follows:

| Side | Span kind | Span name | Required attributes |
|---|---|---|---|
| Client | `CLIENT` | `{mcp.method.name} {gen_ai.tool.name}` for `tools/call`, `{mcp.method.name} {gen_ai.prompt.name}` for `prompts/get`, else `{mcp.method.name}` | `mcp.method.name`; `jsonrpc.request.id` for requests; `gen_ai.tool.name` or `gen_ai.prompt.name` when applicable |
| Server | `SERVER` | Same as the client | Same as the client |

- Propagate the trace context in the request's `params._meta` object under the unprefixed keys `traceparent`, `tracestate`, and `baggage`.
- Set `mcp.session.id`, `mcp.protocol.version`, and `network.transport` (`pipe` for stdio, `tcp` for HTTP) when known.
- Use `mcp.resource.uri` as an attribute, never in the span name: it is high-cardinality.
- On a JSON-RPC error, set `rpc.status_code` to the error code and `error.type`; when a tool returns `isError: true`, set `error.type` to `_OTHER`.
- An MCP client `tools/call` span is a child of the agent's `execute_tool` span: the `execute_tool` span records the GenAI meaning and the MCP span records the transport.

## Spec and package drift

The packages implement different versions of the conventions:

| Emitted by | Inference duration metric | Token metric | Streaming metrics | Content-capture variable |
|---|---|---|---|---|
| Specification `v0.1.0` | `gen_ai.client.inference.duration` | `gen_ai.client.inference.operation.input_tokens` and `.output_tokens` | `gen_ai.client.inference.time_to_first_chunk`, `gen_ai.client.inference.time_per_output_chunk` | `OTEL_INSTRUMENTATION_GENAI_CAPTURE_CONTENT` |
| Python `opentelemetry-util-genai` `1.3b0` and the packages built on it | `gen_ai.client.operation.duration` | `gen_ai.client.token.usage` with `gen_ai.token.type` | `gen_ai.client.operation.time_to_first_chunk`, `gen_ai.client.operation.time_per_output_chunk` | `OTEL_INSTRUMENTATION_GENAI_CAPTURE_MESSAGE_CONTENT` |
| Node.js `@opentelemetry/instrumentation-openai` | `gen_ai.client.operation.duration` | `gen_ai.client.token.usage` with `gen_ai.token.type` | not emitted | `OTEL_INSTRUMENTATION_GENAI_CAPTURE_MESSAGE_CONTENT` |

When validating auto-instrumented telemetry, query the names the installed package emits, not the specification names.
When manual and auto-instrumented spans coexist in one service, use the specification names in the manual code.

## Validation

Verify the instrumentation per [validation](./validation.md), and additionally check:

1. Every span whose name starts with `chat`, `embeddings`, `execute_tool`, or `invoke_agent` has a matching `gen_ai.operation.name`.
2. Every `chat` span has `gen_ai.provider.name`, `gen_ai.request.model`, and `gen_ai.usage.input_tokens`.
3. `execute_tool` spans are children of an `invoke_agent` span or of the span that runs the agent loop.
4. Spans from two turns of the same conversation carry the same `gen_ai.conversation.id`.
5. No span or log record carries `gen_ai.input.messages` or `gen_ai.output.messages` unless content capture is enabled for that environment, and the content appears only on the signal the chosen mode names.
6. Every `gen_ai.client.inference.operation.details` log record has the trace and span IDs of a `chat` span.

Dash0 normalizes `gen_ai.response.model` to the model family (for example `gpt-4o-2024-08-06` becomes `gpt-4o`) and keeps the value the instrumentation sent in `dash0.gen_ai.response.model.original`; assert on the latter when checking the exact model version.

## References

- [GenAI semantic conventions repository](https://github.com/open-telemetry/semantic-conventions-genai)
- [Client inference spans and metrics](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/client-inference.md)
- [Agent spans](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/gen-ai-agent-spans.md)
- [Execute tool spans](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/execute-tool.md)
- [MCP spans and metrics](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/mcp.md)
- [Content capture configuration](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/gen-ai-spans.md#capturing-instructions-inputs-and-outputs)
- [Inference operation details event](https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/client-inference.md#event-gen_aiclientinferenceoperationdetails)
- [opentelemetry-python-genai packages](https://github.com/open-telemetry/opentelemetry-python-genai)
