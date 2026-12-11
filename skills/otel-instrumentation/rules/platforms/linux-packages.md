---
title: 'Linux system packages'
impact: HIGH
tags:
  - linux
  - packages
  - deb
  - rpm
  - injector
  - zero-code
  - deployment
---

# Linux system packages

Applications that run as plain processes on a Linux host — a virtual machine, a bare-metal server, or a cloud instance — can be instrumented by installing DEB or RPM system packages instead of changing their code or their start commands.
The packages install the OpenTelemetry injector, a shared library listed in `/etc/ld.so.preload` that the dynamic linker loads into every process on the host.
When the process is a runtime the injector supports, the injector loads that runtime's auto-instrumentation agent into it and applies the environment variables in `/etc/opentelemetry/injector/default_env.conf`.

This file is the entry point.
It carries the decision process and everything that is the same for both package sets; the set-specific configuration lives in one of two files:

| Path | File |
|------|------|
| A — upstream OpenTelemetry packages | [Linux with the upstream OpenTelemetry packages](./linux-packages-opentelemetry.md) |
| B — Dash0 packages | [Linux with the Dash0 packages](./linux-packages-dash0.md) |

Both sets are built from the same packaging code, so they share the file layout, the injector configuration files, and the install paths under `/usr/lib/opentelemetry/`.
Each Dash0 package replaces its upstream counterpart: installing it removes the upstream package.

## Decision process

Follow these steps in order.
Stop at the first match.

1. The application runs on Kubernetes.
   Do not use system packages: packages installed on a node do not reach into the pods on it.
   Use the [Dash0 Kubernetes Operator or the pod-spec setup](./k8s.md).
2. The application runs in a container image you build, and the image is not a stand-in for a host.
   Packages installed on the container host do not instrument the containers on it, because each container has its own filesystem and its own `/etc/ld.so.preload`.
   Instrument the application with the SDK rule for its language, listed in the [skill index](../../SKILL.md).
   When a Dockerfile builds what is effectively a host — a machine image, or a test environment that simulates a host — follow [baking the packages into an image](#baking-the-packages-into-an-image) instead.
3. The host distribution is not in the [supported distributions](#supported-distributions) table for either path: Alpine and other musl-based distributions, Debian 11, Ubuntu 20.04, Enterprise Linux 8, SUSE, and so on.
   Use the SDK rule for the application's language.
4. The application's runtime has no package: Go, Rust, PHP, C, C++, or any statically linked binary.
   The injector never instruments statically linked binaries.
   Use the SDK rule for the application's language.
5. The application already carries an OpenTelemetry SDK, or another vendor's agent.
   Do not install a language package for it: the Python, Node.js, .NET, and Ruby agents detect the existing SDK and stand down, and the Java injector does not detect another Java agent, so a JVM ends up with two agents.
   Keep the existing instrumentation, or remove it before installing the packages.
6. The host or runtime is supported only by the Dash0 packages — Ruby, Node.js 16.0.0 to 22.14.x, .NET 6 to 9, or Amazon Linux 2023 — **and** the backend is not Dash0 alone.
   No package covers this combination; use the SDK rule for the application's language.
7. Dash0 is the only backend.
   Use [path B: the Dash0 packages](./linux-packages-dash0.md).
8. The backend is not Dash0, telemetry must fan out to more than one backend, or the task requires the vendor-neutral upstream packages.
   Use [path A: the upstream OpenTelemetry packages](./linux-packages-opentelemetry.md).

| | Path A: upstream packages | Path B: Dash0 packages |
|---|---|---|
| Repository | `packages.opentelemetry.io` | `packages.dash0.com` |
| Metapackage | `opentelemetry` | `dash0-opentelemetry` |
| Runtimes | Java, Node.js, .NET, Python | Java, Node.js, .NET, Python, Ruby |
| SDK configuration | Environment variables; a declarative configuration file only when `OTEL_CONFIG_FILE` names it | The shipped declarative configuration file, read by default |
| Default export | OTLP to `localhost`; the protocol depends on the language | OTLP/HTTP to the endpoint in `OTEL_EXPORTER_OTLP_ENDPOINT` |
| Backends | Any OTLP endpoint; several at once through a local Collector | Dash0 |
| Variables the injector forwards from `default_env.conf` | `OTEL_*` | `OTEL_*` and `DASH0_*` |
| Marker resource attribute | None | `dash0.package.name` |

## Supported distributions

| Path | Distributions | Architectures |
|------|---------------|---------------|
| A — upstream | Debian 12 and newer, Ubuntu 22.04 and newer, Fedora, RHEL-compatible 9 and newer | `x86_64`, `aarch64` |
| B — Dash0 | Debian 12 and 13, Ubuntu 22.04, 24.04, and 26.04, Fedora 44 and 45, RHEL, Rocky Linux, and AlmaLinux 9 and 10, Amazon Linux 2023 | `amd64`, `arm64` |

Read the distribution from `/etc/os-release` on the host, or from the base image of the Dockerfile that builds it.

## Supported runtimes

The packages instrument the runtime the application actually runs, which is often not the one the distribution ships.
Check the version of the interpreter or virtual machine named in the service's start command, not the distribution default.

| Runtime | Path A: upstream | Path B: Dash0 |
|---------|------------------|---------------|
| Java | 8 or newer | 8 or newer |
| Node.js | 22.15.0 or newer | 16.0.0 or newer |
| .NET | 10 or newer | 6 or newer |
| Python | CPython 3.10 to 3.13 | CPython 3.10 or newer |
| Ruby | No package | 3.3 or newer |

Distribution defaults that fall below these floors:

| Distribution | Unsupported default | Supported alternative |
|--------------|---------------------|-----------------------|
| RHEL-compatible 9 | Python 3.9, Ruby 3.0 | `python3.11` or `python3.12` from AppStream; the `ruby:3.3` module stream (path B) |
| Amazon Linux 2023 | Python 3.9, Ruby 3.2 | `python3.11`, `python3.12`, or `python3.13` |
| Ubuntu 22.04 | Node.js 12, Ruby 3.0 | Node.js from NodeSource or the official binaries |
| Debian 12 | Node.js 18 (path A only), Ruby 3.1 | Node.js 22 from NodeSource or the official binaries; Ruby 3.3 or newer from a version manager or the official images (path B) |

The upstream .NET drop-in, `/etc/opentelemetry/injector/conf.d/dotnet.conf`, sets `dotnet_auto_instrumentation_minimum_dotnet_major_version=10`, so the upstream injector skips every application that targets .NET 9 or older without logging anything at the default level.

## How the injector applies configuration

The injector reads 3 kinds of files, all under `/etc/opentelemetry/injector/`:

| File | Owner | Purpose |
|------|-------|---------|
| `injector.conf` | You; a conffile kept on upgrade | Injector settings |
| `conf.d/<language>.conf` | The language package; replaced on upgrade | Where the agent of that language is installed |
| `default_env.conf` | You; a conffile kept on upgrade | Environment variables applied to every instrumented process |

**A variable in `default_env.conf` replaces the value the process sets itself**, for example in its systemd unit.
Set only host-wide values there — the endpoint, the headers, and on path A the protocol and the sampler.
Set everything that identifies one service in that service's own environment.

| Variable | Where to set it |
|----------|-----------------|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `default_env.conf` |
| `OTEL_EXPORTER_OTLP_HEADERS` | `default_env.conf` |
| `OTEL_SERVICE_NAME` | The service's environment |
| `OTEL_RESOURCE_ATTRIBUTES` | The service's environment |
| `OTEL_CONFIG_FILE` | The service's environment |
| `DASH0_DISABLE` (path B) | The service's environment |

`default_env.conf` holds one `NAME=value` per line, without quotes and without `export`.
Write every space in `OTEL_EXPORTER_OTLP_HEADERS` as `%20`, so `Authorization=Bearer <token>` becomes `Authorization=Bearer%20<token>`.
Write the endpoint without a trailing slash; the SDKs append `/v1/traces`, `/v1/metrics`, and `/v1/logs` to it.

Override a value of a `conf.d` file in a file that sorts after it: the injector reads `conf.d` in byte order and the last setting wins, so name the file `zz-local-<language>.conf`.
A digit prefix such as `99-` sorts before the language name and is overridden by the package's own file.

### Per-service settings with systemd

Set the service identity in a drop-in for the service's unit, never in `default_env.conf`:

```ini
# /etc/systemd/system/checkout.service.d/otel.conf
[Service]
Environment=OTEL_SERVICE_NAME=checkout
Environment=OTEL_RESOURCE_ATTRIBUTES=service.namespace=shop,service.version=1.4.2,deployment.environment.name=production
```

Reload systemd and restart the service:

```sh
sudo systemctl daemon-reload && sudo systemctl restart checkout
```

See [resource attributes](../resources.md) for the attributes every service needs, and [resolving configuration values](../resolve-values.md) for how to derive each value from the codebase.

### Restarting processes

The injector acts only when a process starts.
Processes that were already running when the packages were installed, or when `default_env.conf` changed, stay as they were until they restart.
Restart every service that must be instrumented after installing the packages and after every edit of `default_env.conf`.

## Baking the packages into an image

When a Dockerfile, a Packer template, or another image build provisions what stands in for a host, install the packages in the image the application runs from — the final stage of a multi-stage Dockerfile — and after every build step.
Once the injector is in `/etc/ld.so.preload`, every later `RUN` step that starts Java, Node.js, .NET, Python, or Ruby is instrumented too, and tries to export telemetry from the build.

```dockerfile
FROM eclipse-temurin:21-jre
# Install the packages for the path you chose; see linux-packages-opentelemetry.md or
# linux-packages-dash0.md for the repository setup.
RUN apt-get update \
 && apt-get install -y --no-install-recommends curl ca-certificates \
 && rm -rf /var/lib/apt/lists/*
COPY install-otel-packages.sh /tmp/
RUN sh /tmp/install-otel-packages.sh && rm /tmp/install-otel-packages.sh
ENV OTEL_SERVICE_NAME=checkout
COPY --from=build /src/target/checkout.jar /app/checkout.jar
ENTRYPOINT ["java", "-jar", "/app/checkout.jar"]
```

`ENV` in the image plays the role of the systemd drop-in: it is the service's own environment.
Values the image cannot know at build time — the endpoint and the token of the environment it will run in — come from the runtime environment of the container, or from a boot step that writes them into `default_env.conf` before the application starts.
Never bake a token into an image.

Minimal base images often lack `curl` and `ca-certificates`, which the repository setup needs; install them first, as above.

## Validation

1. Confirm the injector is active: `cat /etc/ld.so.preload` lists `/usr/lib/opentelemetry/injector/libotelinject.so`.
   An empty file after replacing one injector package with the other on an RPM host is the [RPM injector swap](./linux-packages-dash0.md#replacing-the-upstream-packages) problem.
2. Confirm the language package registered itself: `/etc/opentelemetry/injector/conf.d/` contains `<language>.conf`.
3. Restart the service, then read its standard error.
   Start it once with `OTEL_INJECTOR_LOG_LEVEL=info` in its environment to see why the injector skipped it, if it did; injector lines start with `[otel-injector]`.
4. Confirm spans arrive in the backend with the expected `service.name`.
   On path B, `dash0.package.name` names the package that instrumented the process, for example `dash0-java-autoinstrumentation`.
   See [validation](../validation.md) for the full backend validation gate.

## Anti-patterns

These apply on both paths.
For path-specific mistakes see the [upstream packages](./linux-packages-opentelemetry.md#anti-patterns) and [Dash0 packages](./linux-packages-dash0.md#anti-patterns) anti-pattern lists.

- **Setting `OTEL_SERVICE_NAME` or `OTEL_RESOURCE_ATTRIBUTES` in `default_env.conf`.**
  The file replaces each process's own value, so every service on the host reports the same identity.
  Set them in each service's environment.
- **Setting `OTEL_CONFIG_FILE` in `default_env.conf`.**
  Every instrumented process of every language then reads the same file, and a file written for one SDK breaks the others: a Java agent with an unknown resource detector does not start, and Node.js and Python export nothing.
  Set it in the environment of the one service it is written for.
- **Writing a literal space in `OTEL_EXPORTER_OTLP_HEADERS`.**
  `Authorization=Bearer <token>` is cut at the space; write `Authorization=Bearer%20<token>`.
- **Expecting running processes to be instrumented.**
  The injector acts at process start; restart the services.
- **Adding an OpenTelemetry SDK dependency to the application as well.**
  The language agents stand down when they detect an SDK in the application, and Java runs two agents.
  Choose one: packages or SDK.
- **Mixing upstream and Dash0 packages on one host.**
  Each Dash0 package replaces its upstream counterpart, the upstream injector drops the `DASH0_*` variables, and an RPM injector swap can leave nothing instrumented.
  Install one set.
- **Installing the packages on a container host to instrument its containers.**
  The containers have their own filesystems and are not affected.
- **Checking the distribution's default interpreter instead of the one the service runs.**
  The packages instrument the runtime named in the start command; check its version against the [supported runtimes](#supported-runtimes).
- **Installing the packages before the build steps of an image.**
  Every later build step that starts a supported runtime is instrumented; install them last.

## References

- [Linux with the upstream OpenTelemetry packages](./linux-packages-opentelemetry.md)
- [Linux with the Dash0 packages](./linux-packages-dash0.md)
- [open-telemetry/opentelemetry-packaging](https://github.com/open-telemetry/opentelemetry-packaging)
- [dash0hq/dash0-packages](https://github.com/dash0hq/dash0-packages)
- [OpenTelemetry injector](https://github.com/open-telemetry/opentelemetry-injector)
- [Dash0 Linux packages documentation](https://www.dash0.com/docs/dash0/opentelemetry/linux-packages/overview)
- [Resource attributes](../resources.md)
