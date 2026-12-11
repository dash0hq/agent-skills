---
title: "Deployment"
impact: HIGH
tags:
  - deployment
  - kubernetes
  - docker
  - agent
  - gateway
---

# Deployment

The OpenTelemetry Collector can be deployed in a variety of ways.
Choose the pattern based on what telemetry you collect and how you process it.

## Decision process

Follow these steps in order.
Stop at the first match.

### 1. Is the target environment AWS Lambda?

If **yes**, answer one more question: **is Dash0 the observability backend?**

If **yes** and the runtime is Node.js, Python, or Java — use the **[Dash0 Lambda Extension](../../otel-instrumentation/rules/platforms/aws-lambda-dash0-layers.md)**.
It is a single layer that auto-instruments the function and exports to Dash0 directly, so no Collector runs in the function at all: there is no Collector layer, no configuration layer, and no Collector YAML to write or maintain.
Configure it with `DASH0_ENDPOINT`, `DASH0_DATASET`, and `DASH0_TOKEN_SECRET_ARN` on the function.

If **yes** and the runtime is Go, .NET, or Rust — use the Dash0 Lambda Extension's `dash0-extension-manual` layer, also without a Collector.
These runtimes have no auto-instrumentation layer, so the function is instrumented in code; see [runtimes without an auto-instrumentation layer](../../otel-instrumentation/rules/platforms/aws-lambda.md#runtimes-without-an-auto-instrumentation-layer).

If **no**, or the runtime is Ruby, or telemetry must fan out to more than one backend — use the **[Collector Lambda layer](./deployment/aws-lambda.md)**.
It runs as a Lambda extension inside the function and needs a different component set from a long-lived Collector.

Either way, the remaining steps do not apply.

### 2. Is the target environment Kubernetes?

If **no** — use [Docker Compose or a binary](./deployment/raw-manifests.md#docker-compose-for-local-development) for local development, or a system service for bare-metal hosts.
The remaining steps apply only to Kubernetes.

On a Linux host whose applications are instrumented with [system packages](../../otel-instrumentation/rules/platforms/linux-packages.md), decide whether the host needs a Collector at all:

- The applications use the [Dash0 packages](../../otel-instrumentation/rules/platforms/linux-packages-dash0.md) — no Collector: each process exports to Dash0 directly.
- The applications use the [upstream OpenTelemetry packages](../../otel-instrumentation/rules/platforms/linux-packages-opentelemetry.md) and telemetry must fan out to more than one backend, or the host's services must share 1 egress point — run the Collector as a system service on the host.
  Install the `otelcol-contrib` DEB or RPM from the [opentelemetry-collector-releases](https://github.com/open-telemetry/opentelemetry-collector-releases/releases) page; it installs the `otelcol-contrib` systemd service, which reads `/etc/otelcol-contrib/config.yaml`.
  Keep the `otlp` receiver on `127.0.0.1:4317` and `127.0.0.1:4318`, where the agents export by default, and restart the service with `sudo systemctl restart otelcol-contrib` after every configuration change.

### 3. Is Dash0 the observability backend?

If **yes** and you do not need custom Collector pipelines (custom processors, connectors, or non-standard receivers) — use the **[Dash0 Kubernetes Operator](./deployment/dash0-operator.md)**.
It deploys and manages Collectors automatically, injects instrumentation without per-workload annotations, and synchronises dashboards and alert rules.

If **yes** but you need full control over the Collector pipeline — continue to step 4.
Configure the Collector to export to Dash0 via OTLP (see [exporters](./exporters.md)).

### 4. Do you need automatic SDK instrumentation injected into application pods?

If **yes** — use the **[OpenTelemetry Operator](./deployment/opentelemetry-operator.md)**.
It manages Collector instances via the `OpenTelemetryCollector` CRD and injects language-specific auto-instrumentation via the `Instrumentation` CRD.

If **no** — continue to step 5.

### 5. Is Helm available in the cluster?

If **yes** — use the **[Collector Helm chart](./deployment/collector-helm-chart.md)**.
Presets handle RBAC, volumes, and common receivers automatically.
Set `mode` to `daemonset` for an agent or `deployment` for a gateway.

If **no** — use **[raw Kubernetes manifests](./deployment/raw-manifests.md)**.

### Summary

<!-- eval:skip -->
```
Is the target AWS Lambda?
├─ Yes
│  └─ Is Dash0 the backend?
│     ├─ Yes, Node.js / Python / Java  → Dash0 Lambda Extension (no Collector)
│     ├─ Yes, Go / .NET / Rust         → dash0-extension-manual layer (no Collector)
│     └─ No, or Ruby                   → Collector Lambda layer
└─ No
   └─ Is the target Kubernetes?
      ├─ No  → Docker Compose / binary
      └─ Yes
         └─ Is Dash0 the backend?
            ├─ Yes, standard pipelines  → Dash0 Operator
            ├─ Yes, custom pipelines    → continue ↓
            └─ No                       → continue ↓
               └─ Need auto-instrumentation?
                  ├─ Yes  → OpenTelemetry Operator
                  └─ No
                     └─ Helm available?
                        ├─ Yes  → Collector Helm chart
                        └─ No   → Raw manifests
```

## Deployment method comparison

The methods below are the Kubernetes ones.
AWS Lambda is not comparable on these axes: either the Collector runs as a Lambda extension in the function's own execution environment (see [AWS Lambda Collector layer](./deployment/aws-lambda.md)), or no Collector runs there at all because the [Dash0 Lambda Extension](../../otel-instrumentation/rules/platforms/aws-lambda-dash0-layers.md) exports directly.

| Capability | [Dash0 Operator](./deployment/dash0-operator.md) | [OTel Operator](./deployment/opentelemetry-operator.md) | [Helm chart](./deployment/collector-helm-chart.md) | [Raw manifests](./deployment/raw-manifests.md) |
|------------|:-:|:-:|:-:|:-:|
| Automatic Collector deployment | Yes | Yes (via CRD) | Yes | Manual |
| Auto-instrumentation injection | Yes (automatic) | Yes (per-workload annotation) | No | No |
| Custom Collector pipelines | No | Yes | Yes | Yes |
| Sidecar Collector mode | No | Yes | No | Manual |
| Dashboard and alert sync | Yes | No | No | No |
| Prometheus CRD support (ServiceMonitor) | Yes (opt-in) | Yes | No | No |
| Requires Helm | Yes | No | Yes | No |
| Requires cert-manager | No | Yes | No | No |

## Agent vs gateway

For agent vs gateway pattern selection (DaemonSet, Deployment, or both), see [raw manifests](./deployment/raw-manifests.md#agent-vs-gateway).
The same decision applies when deploying with the [Collector Helm chart](./deployment/collector-helm-chart.md) or the [OpenTelemetry Operator](./deployment/opentelemetry-operator.md).
The [Dash0 Kubernetes Operator](./deployment/dash0-operator.md) manages this topology automatically.

## References

- [Raw manifests](./deployment/raw-manifests.md)
- [Collector Helm chart](./deployment/collector-helm-chart.md)
- [OpenTelemetry Operator](./deployment/opentelemetry-operator.md)
- [Dash0 Kubernetes Operator](./deployment/dash0-operator.md)
- [AWS Lambda Collector layer](./deployment/aws-lambda.md)
- [AWS Lambda deployment](../../otel-instrumentation/rules/platforms/aws-lambda.md)
- [AWS Lambda with upstream OpenTelemetry layers](../../otel-instrumentation/rules/platforms/aws-lambda-otel-layers.md)
- [AWS Lambda with the Dash0 Lambda Extension](../../otel-instrumentation/rules/platforms/aws-lambda-dash0-layers.md)
- [Collector deployment](https://opentelemetry.io/docs/collector/deployment/)
- [Collector on Kubernetes](https://opentelemetry.io/docs/collector/deployment/kubernetes/)
- [Kubernetes attributes best practices](https://www.dash0.com/guides/opentelemetry-kubernetes-attributes-best-practices)
