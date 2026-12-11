---
title: 'Linux with the upstream OpenTelemetry packages'
impact: HIGH
tags:
  - linux
  - packages
  - deb
  - rpm
  - injector
  - zero-code
---

# Linux with the upstream OpenTelemetry packages

This is path A of [Linux system packages](./linux-packages.md): the packages the [OpenTelemetry packaging project](https://github.com/open-telemetry/opentelemetry-packaging) publishes at `packages.opentelemetry.io`, configured with standard `OTEL_*` environment variables, exporting to any OTLP endpoint.
Read the [decision process](./linux-packages.md#decision-process) first — path A is the right choice when the backend is anything other than Dash0 alone, telemetry must reach more than one backend, or the task requires the vendor-neutral packages.

For the Dash0-specific alternative, which also covers Ruby, older Node.js and .NET versions, and Amazon Linux 2023, see [Linux with the Dash0 packages](./linux-packages-dash0.md).

## Packages

| Package | Contents |
|---------|----------|
| `opentelemetry` | Metapackage: pulls in every package below |
| `opentelemetry-injector` | The `LD_PRELOAD` injector |
| `opentelemetry-java-autoinstrumentation` | The OpenTelemetry Java agent |
| `opentelemetry-nodejs-autoinstrumentation` | The OpenTelemetry Node.js auto-instrumentation |
| `opentelemetry-dotnet-autoinstrumentation` | The OpenTelemetry .NET automatic instrumentation |
| `opentelemetry-python-autoinstrumentation` | The OpenTelemetry Python auto-instrumentation |

The language packages only suggest the injector, and neither apt nor dnf installs suggested packages.
Install `opentelemetry-injector` by name next to each language package, or install the metapackage; a language package without the injector instruments nothing.

Choose the packages by the runtimes the host runs:

1. The host runs services in more than one of the 4 runtimes, or the runtimes are not known in advance — install `opentelemetry`.
2. Otherwise — install `opentelemetry-injector` and one language package per runtime on the host.

## Installing

The repository setup needs `curl` and `ca-certificates`; install them first on minimal images.

### Debian and Ubuntu

Set `<distribution>` to `debian` on Debian and `ubuntu` on Ubuntu, the `ID` field of `/etc/os-release`:

```sh
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://packages.opentelemetry.io/<distribution>/Release.key \
  | sudo tee /etc/apt/keyrings/opentelemetry.asc > /dev/null
sudo tee /etc/apt/sources.list.d/opentelemetry.sources > /dev/null <<EOF
Types: deb
URIs: https://packages.opentelemetry.io/<distribution>/
Suites: ./
Signed-By: /etc/apt/keyrings/opentelemetry.asc
EOF
sudo apt-get update
sudo apt-get install -y opentelemetry-injector opentelemetry-java-autoinstrumentation
```

`Suites: ./` is correct: the repository is flat and has no `stable` suite.

### Fedora, RHEL, and derivatives

```sh
sudo curl -fsSL -o /etc/yum.repos.d/opentelemetry.repo https://packages.opentelemetry.io/rpm/opentelemetry.repo
sudo dnf install -y opentelemetry-injector opentelemetry-java-autoinstrumentation
```

The `.repo` file enables package and repository metadata signature checks and fetches the signing key from the same host.
Do not disable signature checks.

### In a Dockerfile

Keep the whole setup in 1 `RUN` instruction.
Pick the template by the package manager of the final stage's base image: `apt-get` for Debian and Ubuntu, `dnf` for Fedora, RHEL, Red Hat Universal Base Image (UBI), Rocky Linux, and AlmaLinux.

On Debian and Ubuntu, detect the distribution instead of hard-coding it, because the repository path differs between them:

```dockerfile
FROM eclipse-temurin:21-jre
RUN apt-get update \
 && apt-get install -y --no-install-recommends curl ca-certificates \
 && . /etc/os-release \
 && install -d -m 0755 /etc/apt/keyrings \
 && curl -fsSL "https://packages.opentelemetry.io/${ID}/Release.key" -o /etc/apt/keyrings/opentelemetry.asc \
 && printf 'Types: deb\nURIs: https://packages.opentelemetry.io/%s/\nSuites: ./\nSigned-By: /etc/apt/keyrings/opentelemetry.asc\n' "${ID}" \
      > /etc/apt/sources.list.d/opentelemetry.sources \
 && apt-get update \
 && apt-get install -y --no-install-recommends opentelemetry-injector opentelemetry-java-autoinstrumentation \
 && rm -rf /var/lib/apt/lists/*
```

On RPM-based distributions, 1 `.repo` file serves every distribution:

```dockerfile
FROM registry.access.redhat.com/ubi9/ubi:9.9
RUN dnf install -y java-21-openjdk-headless \
 && curl -fsSL -o /etc/yum.repos.d/opentelemetry.repo https://packages.opentelemetry.io/rpm/opentelemetry.repo \
 && dnf install -y opentelemetry-injector opentelemetry-java-autoinstrumentation \
 && dnf clean all
```

Place it in the final stage, after every build step; see [baking the packages into an image](./linux-packages.md#baking-the-packages-into-an-image).

## Configuring where telemetry goes

Without configuration, every agent exports OTLP to `localhost`: `localhost:4317` over gRPC or `localhost:4318` over OTLP/HTTP, depending on the language.
Choose the destination:

1. A Collector runs on the host, or telemetry must reach more than one backend — run a Collector on the host and set only the protocol and the sampler below; see [a local Collector](#a-local-collector).
2. Otherwise — export directly: set the endpoint and the headers below in `default_env.conf`.

```sh
# /etc/opentelemetry/injector/default_env.conf
OTEL_EXPORTER_OTLP_ENDPOINT=https://otlp.example.com
OTEL_EXPORTER_OTLP_HEADERS=Authorization=Bearer%20<token>
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf
OTEL_TRACES_SAMPLER=always_on
```

**Always set `OTEL_EXPORTER_OTLP_PROTOCOL`.**
The language defaults differ: the Python package exports over gRPC unless told otherwise, while Java and Node.js default to OTLP/HTTP, so a host with one endpoint and no protocol leaves one of them talking to the wrong port.
Set `http/protobuf` with an OTLP/HTTP endpoint (port 4318 on a Collector), or `grpc` with an OTLP/gRPC endpoint (port 4317).
The Python package's exporters do not support `http/json`; with it, the Python agent deactivates itself.

Set `OTEL_TRACES_SAMPLER=always_on` here: it is a host-wide policy, and it stops callers from switching off tracing through the sampled flag of an inbound `traceparent`; see [SDK sampling](../spans.md#sampling).

Restart the instrumented services after editing the file.
Set the service identity per service, as in [per-service settings with systemd](./linux-packages.md#per-service-settings-with-systemd).

### A local Collector

Leave `OTEL_EXPORTER_OTLP_ENDPOINT` unset so the agents export to `localhost`, and set `OTEL_EXPORTER_OTLP_PROTOCOL` so they all use the same port.
Install and configure the Collector as described in the `otel-collector` skill's [deployment rule](../../../otel-collector/rules/deployment.md#2-is-the-target-environment-kubernetes), with its `otlp` receiver on loopback ports 4317 and 4318, where the agents export by default.
A local Collector is the only way to fan out to several backends on this path, and it keeps the backend credentials in 1 file that only the Collector reads.

## Declarative configuration

Each language package installs a declarative configuration file at `/etc/opentelemetry/<language>/otel-config.yaml`.
The upstream agents read it **only** when `OTEL_CONFIG_FILE` names it; without that variable they are configured from the environment alone.
The file interpolates `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_HEADERS`, and `OTEL_SERVICE_NAME` from the environment, so `default_env.conf` stays the 1 place for the destination.

Use a declarative configuration file only for a setting that has no environment variable.
Point 1 service at it, in that service's environment:

```ini
# /etc/systemd/system/checkout.service.d/otel.conf
[Service]
Environment=OTEL_CONFIG_FILE=/etc/opentelemetry/java/otel-config.yaml
```

For a .NET service, also set `OTEL_EXPERIMENTAL_FILE_BASED_CONFIGURATION_ENABLED=true`; without it the .NET agent ignores `OTEL_CONFIG_FILE`.
Under a configuration file the .NET agent enables only the instrumentations listed in its `instrumentation/development.dotnet` section, so keep that section when copying the file.

Do not set `OTEL_CONFIG_FILE` in `default_env.conf`: every language would read the same file.

## Runtime-specific behavior

### Java

The injector appends `-javaagent:/usr/lib/opentelemetry/java/opentelemetry-javaagent.jar` to `JAVA_TOOL_OPTIONS` for every JVM that starts.
It skips a JVM whose `JAVA_TOOL_OPTIONS` already loads that jar, but not one that loads another agent: remove a vendor agent from the start command before installing the package.
`OTEL_JAVAAGENT_ENABLED=false` in a service's environment opts that service out.

### Node.js

The injector adds `--require /usr/lib/opentelemetry/nodejs/register.js` to `NODE_OPTIONS`.
The bundled instrumentation supports Node.js 22.15.0 and newer; on older interpreters it may load but is not supported, and the distributions' default `nodejs` packages are often older.
`OTEL_SDK_DISABLED=true` in a service's environment opts that service out.

### .NET

The injector sets the CoreCLR profiler variables for every .NET process whose target framework is .NET 10 or newer, and skips older ones.
It also skips any process that already sets `CORECLR_ENABLE_PROFILING`, `CORECLR_PROFILER`, `DOTNET_STARTUP_HOOKS`, or a related variable, and any whose `deps.json` references OpenTelemetry packages.
Only the glibc build is shipped.
`OTEL_DOTNET_AUTO_INSTRUMENTATION_ENABLED=false` in a service's environment opts that service out.

### Python

The injector prepends `/usr/lib/opentelemetry/python/glibc` to `PYTHONPATH`, where a `sitecustomize.py` starts the SDK before the application.
The bundle ships wheels for CPython 3.10, 3.11, 3.12, and 3.13 only; any other interpreter, older or newer, is skipped.
Before it activates, the agent checks the application and deactivates itself, with a `WARNING` line on standard error starting `[opentelemetry-python-autoinstrumentation]`, when:

- the application already installs OpenTelemetry SDK packages;
- a package the application requires conflicts with a version the bundle ships;
- the OTLP protocol is `http/json`;
- `OTEL_CONFIG_FILE` names a file that is not valid.

An interpreter started with `-E` or `-I` ignores `PYTHONPATH` and is never instrumented.
Set `OTEL_INJECTOR_LOG_LEVEL=debug` in a service's environment to see each check.
`OTEL_PYTHON_DISABLED_INSTRUMENTATIONS` disables single instrumentations.

## Versions

A package version reads `<component version>-<package release>`, for example `2.34.0-6.1`: the version of the bundled agent, then a counter of packaging changes at that agent version.
To keep a tested version, install it explicitly and hold it:

```sh
sudo apt-get install 'opentelemetry-java-autoinstrumentation=2.34.0-*'
sudo apt-mark hold opentelemetry-java-autoinstrumentation
```

```sh
sudo dnf install opentelemetry-java-autoinstrumentation-2.34.0
sudo dnf versionlock add opentelemetry-java-autoinstrumentation
```

On EL 9, install the `versionlock` command first with `sudo dnf install 'dnf-command(versionlock)'`.
Resolve the version from the repository at the time you write the configuration, with `apt list --all-versions <package>` or `dnf list --showduplicates <package>`, rather than copying one out of any documentation, including this file.

## Anti-patterns

- **Installing a language package without `opentelemetry-injector`.**
  The language packages only suggest the injector, so nothing loads the agent.
- **Leaving `OTEL_EXPORTER_OTLP_PROTOCOL` unset.**
  The Python agent defaults to gRPC and the others to OTLP/HTTP, so one of them exports to the wrong port.
- **Expecting the shipped `otel-config.yaml` to be read.**
  Upstream agents read it only when `OTEL_CONFIG_FILE` names it; editing it changes nothing on its own.
- **Instrumenting a .NET 8 or .NET 9 application with the upstream package.**
  The upstream drop-in sets the minimum to .NET 10, and the injector skips the process; use the [Dash0 packages](./linux-packages-dash0.md) when Dash0 is the only backend, or the [.NET SDK rule](../sdks/dotnet.md).
- **Setting `DASH0_*` variables in `default_env.conf`.**
  The upstream injector forwards only `OTEL_*` variables.
- **Pointing the endpoint at port 4317 with `http/protobuf`, or at port 4318 with `grpc`.**
  The protocol and the port must match.

## References

- [Linux system packages](./linux-packages.md)
- [Linux with the Dash0 packages](./linux-packages-dash0.md)
- [open-telemetry/opentelemetry-packaging](https://github.com/open-telemetry/opentelemetry-packaging)
- [OpenTelemetry injector](https://github.com/open-telemetry/opentelemetry-injector)
- [Declarative configuration](https://opentelemetry.io/docs/languages/sdk-configuration/declarative-configuration/)
- [SDK environment variables](https://opentelemetry.io/docs/languages/sdk-configuration/general/)
