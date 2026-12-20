---
title: "Versioning, Stability, and Migration"
impact: MEDIUM
tags:
  - versioning
  - migration
  - stability
  - semconv-upgrades
---

# Versioning

Use the rename table below when writing or reviewing attribute names.
Always use the current (new) name — not the deprecated one.
If you encounter a deprecated name in existing code, replace it with the current name.

## Stability levels

| Level | Meaning |
|---|---|
| **Stable** | Will not change in breaking ways. Safe to depend on. |
| **Experimental** | May change or be removed. Use with caution. |
| **Deprecated** | Replaced by a newer attribute. Migrate away. |

Always use stable attributes.
Only use experimental attributes when no stable alternative exists, and add a code comment noting the attribute is experimental so it can be updated when it stabilizes.

## Key renames to know

| Old Name | New Name |
|---|---|
| `http.method` | `http.request.method` |
| `http.status_code` | `http.response.status_code` |
| `http.url` | `url.full` |
| `http.target` | `url.path` + `url.query` |
| `http.scheme` | `url.scheme` |
| `http.flavor` | `network.protocol.version` |
| `http.user_agent` | `user_agent.original` |
| `http.client_ip` | `client.address` |
| `net.peer.name` | `server.address` |
| `net.peer.port` | `server.port` |
| `net.host.name` | `server.address` |
| `net.host.port` | `server.port` |
| `db.system` | `db.system.name` |
| `db.name` | `db.namespace` |
| `db.statement` | `db.query.text` |
| `db.operation` | `db.operation.name` |
| `deployment.environment` | `deployment.environment.name` |
| `http.server.duration` | `http.server.request.duration` (unit: ms → s) |
| `http.client.duration` | `http.client.request.duration` (unit: ms → s) |

For the full list of attribute changes, see the [common attributes reference](./attributes.md#most-common-span-attributes).

## GenAI conventions versioning

The `gen_ai`, `openai`, and `mcp` conventions moved out of the main semantic conventions repository into the [GenAI semantic conventions repository](https://github.com/open-telemetry/semantic-conventions-genai).
That repository has its own version line, which restarted at `v0.1.0`; a main-repository version such as `v1.41.0` says nothing about the GenAI names.
Every GenAI attribute, metric, and event has `Development` status, so treat each name as experimental per [stability levels](#stability-levels).

Use the current name in new code, and replace the old name when you find it in existing code:

| Old Name | New Name |
|---|---|
| `gen_ai.system` | `gen_ai.provider.name` |
| `gen_ai.usage.prompt_tokens` | `gen_ai.usage.input_tokens` |
| `gen_ai.usage.completion_tokens` | `gen_ai.usage.output_tokens` |
| `gen_ai.prompt`, `gen_ai.completion` | `gen_ai.input.messages`, `gen_ai.output.messages` (opt-in) |
| `gen_ai.openai.request.seed` | `gen_ai.request.seed` |
| `gen_ai.openai.request.response_format` | `gen_ai.output.type` |
| `gen_ai.openai.response.system_fingerprint` | `openai.response.system_fingerprint` |
| `gen_ai.usage.cache_creation.input_tokens` | `gen_ai.usage.cache_write.input_tokens` |
| `gen_ai.provider.name` value `mistral_ai` | `mistral` |
| `gen_ai.client.operation.duration` (model calls) | `gen_ai.client.inference.duration` |
| `gen_ai.client.operation.duration` (embeddings calls) | `gen_ai.client.embeddings.duration` |
| `gen_ai.client.operation.duration` (tool calls, agent calls) | `gen_ai.execute_tool.duration`, `gen_ai.invoke_agent.duration`, `gen_ai.client.invoke_agent.duration` |
| `gen_ai.client.token.usage` (model calls) | `gen_ai.client.inference.operation.input_tokens`, `gen_ai.client.inference.operation.output_tokens` |
| `gen_ai.client.token.usage` (embeddings calls) | `gen_ai.client.embeddings.operation.input_tokens` |
| `gen_ai.client.operation.time_to_first_chunk` | `gen_ai.client.inference.time_to_first_chunk` |
| `gen_ai.client.operation.time_per_output_chunk` | `gen_ai.client.inference.time_per_output_chunk` |
| `gen_ai.system.message`, `gen_ai.user.message`, `gen_ai.assistant.message`, `gen_ai.tool.message`, `gen_ai.choice` events | `gen_ai.client.inference.operation.details` event |

GenAI instrumentation packages lag behind the specification and still emit several old names.
When validating telemetry from a package, query the names that package emits; the [otel-instrumentation genai rule](../../otel-instrumentation/rules/genai.md#spec-and-package-drift) lists them per package.

## Dash0 semantic convention upgrades

Dash0 automatically normalizes incoming telemetry to a configured semantic convention version at ingestion time. This means:

- **Attribute renames** are applied automatically (e.g., `http.status_code` → `http.response.status_code`)
- **Attribute relocation** moves attributes to their correct level (e.g., `service.name` from span to resource)
- **Metric names** are standardized (e.g., `http.server.duration` → `http.server.request.duration`)
- **Type conversions** are applied where required by the spec

Dash0 offers three upgrade strategies per dataset:

| Strategy | Behavior |
|---|---|
| **Latest** | Continuously migrates to the most recent semantic convention version |
| **Specific version** | Locks to a stable version (e.g., 1.20.0) for consistency |
| **Disabled** | Preserves raw telemetry without transformation |

This means you can upgrade your instrumentation libraries at your own pace — Dash0 handles the normalization. See [Dash0 Semantic Convention Upgrades](https://www.dash0.com/documentation/dash0/semantic-conventions/opentelemetry-semantic-convention-upgrades) for configuration details.

## References

- [Semantic Conventions Repository](https://github.com/open-telemetry/semantic-conventions) — source YAML models, version tags, and changelogs
- [Dash0 Semantic Convention Upgrades](https://www.dash0.com/documentation/dash0/semantic-conventions/opentelemetry-semantic-convention-upgrades) — automatic convention version management
