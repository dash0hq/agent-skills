---
title: 'Linux with the Dash0 packages'
impact: HIGH
tags:
  - linux
  - packages
  - deb
  - rpm
  - injector
  - zero-code
  - dash0
---

# Linux with the Dash0 packages

This is path B of [Linux system packages](./linux-packages.md): the packages Dash0 publishes at `packages.dash0.com`, which load the Dash0 distributions of the OpenTelemetry SDKs into every Java, .NET, Node.js, Python, and Ruby process on the host and export to Dash0.
Read the [decision process](./linux-packages.md#decision-process) first — path B is the right choice when Dash0 is the only backend.

When the backend is not Dash0, or telemetry must fan out to more than one backend, use the [upstream OpenTelemetry packages](./linux-packages-opentelemetry.md) instead.

## Packages

| Package | Contents |
|---------|----------|
| `dash0-opentelemetry` | Metapackage: requires the injector and the keyring, recommends every language package |
| `dash0-injector` | The OpenTelemetry injector, built to forward `DASH0_*` variables as well as `OTEL_*` ones |
| `dash0-keyring` | The repository signing key, owned by a package so it upgrades |
| `dash0-java-autoinstrumentation` | The Dash0 distribution of the OpenTelemetry Java agent |
| `dash0-nodejs-autoinstrumentation` | The Dash0 distribution of OpenTelemetry for Node.js |
| `dash0-dotnet-autoinstrumentation` | The Dash0 distribution of OpenTelemetry for .NET |
| `dash0-python-autoinstrumentation` | The Dash0 distribution of OpenTelemetry for Python |
| `dash0-ruby-autoinstrumentation` | The Dash0 distribution of OpenTelemetry for Ruby |

Choose the packages by the runtimes the host runs:

1. The host runs services in more than one of the 5 runtimes, or the runtimes are not known in advance — install `dash0-opentelemetry`.
2. Otherwise — install `dash0-injector` and one language package per runtime on the host.

A language package without the injector instruments nothing: it only suggests `dash0-injector`, and neither apt nor dnf installs suggested packages.

## Installing

The repository setup needs `curl` and `ca-certificates`; install them first on minimal images.

### Debian and Ubuntu

```sh
sudo curl -fsSL https://packages.dash0.com/dash0-archive-keyring.pgp \
  -o /usr/share/keyrings/dash0-archive-keyring.pgp
sudo tee /etc/apt/sources.list.d/dash0.sources > /dev/null <<'EOF'
Types: deb
URIs: https://packages.dash0.com/apt
Suites: stable
Components: main
Signed-By: /usr/share/keyrings/dash0-archive-keyring.pgp
EOF
sudo apt-get update
sudo apt-get install -y dash0-injector dash0-java-autoinstrumentation
```

### Fedora, RHEL, and Amazon Linux 2023

```sh
sudo mkdir -p /etc/pki/rpm-gpg
sudo curl -fsSL https://packages.dash0.com/dash0.asc -o /etc/pki/rpm-gpg/RPM-GPG-KEY-dash0
sudo tee /etc/yum.repos.d/dash0.repo > /dev/null <<'EOF'
[dash0]
name=Dash0
baseurl=https://packages.dash0.com/rpm/packages
enabled=1
gpgcheck=1
repo_gpgcheck=1
gpgkey=file:///etc/pki/rpm-gpg/RPM-GPG-KEY-dash0
EOF
sudo dnf install -y dash0-injector dash0-java-autoinstrumentation
```

Do not disable `gpgcheck` or `repo_gpgcheck`.

### In a Dockerfile

Keep the whole setup in 1 `RUN` instruction:

```dockerfile
FROM eclipse-temurin:21-jre
RUN apt-get update \
 && apt-get install -y --no-install-recommends curl ca-certificates \
 && curl -fsSL https://packages.dash0.com/dash0-archive-keyring.pgp -o /usr/share/keyrings/dash0-archive-keyring.pgp \
 && printf 'Types: deb\nURIs: https://packages.dash0.com/apt\nSuites: stable\nComponents: main\nSigned-By: /usr/share/keyrings/dash0-archive-keyring.pgp\n' \
      > /etc/apt/sources.list.d/dash0.sources \
 && apt-get update \
 && apt-get install -y --no-install-recommends dash0-injector dash0-java-autoinstrumentation \
 && rm -rf /var/lib/apt/lists/*
```

Place it in the final stage, after every build step; see [baking the packages into an image](./linux-packages.md#baking-the-packages-into-an-image).

## Configuring the Dash0 endpoint and token

Set the OTLP/HTTP endpoint, the auth token, and the dataset in `default_env.conf`:

```sh
# /etc/opentelemetry/injector/default_env.conf
OTEL_EXPORTER_OTLP_ENDPOINT=https://ingress.eu-west-1.aws.dash0.com
OTEL_EXPORTER_OTLP_HEADERS=Authorization=Bearer%20<auth token>,Dash0-Dataset=<dataset>
```

| Variable | Required | Value |
|----------|:--------:|-------|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Yes | The Dash0 **OTLP/HTTP** endpoint, without a trailing slash and without a signal path |
| `OTEL_EXPORTER_OTLP_HEADERS` | Yes | `Authorization=Bearer%20<auth token>`, plus `,Dash0-Dataset=<dataset>` whenever the organization uses more than one dataset |

Find the endpoint under [Settings → Endpoints](https://app.dash0.com/goto/settings/endpoints?endpoint_type=otlp_http) and the token under [Settings → Auth Tokens](https://app.dash0.com/settings/auth-tokens).
The [Linux packages integration](https://app.dash0.com/hub/integration/int_dash0_linux_packages/overview#setup) shows this file with the organization's values filled in.

Without an endpoint, the Python distribution disables itself and the others export to `http://localhost:4318`.
Set the endpoint before restarting the services.

The injector reads `default_env.conf` from inside every instrumented process, as the user that process runs as, so the file must stay readable by every user that runs an instrumented service.
Use an auth token that is only allowed to ingest telemetry.

Restart the instrumented services after editing the file.
Set the service identity per service, as in [per-service settings with systemd](./linux-packages.md#per-service-settings-with-systemd).
When `OTEL_SERVICE_NAME` is unset, each distribution derives a service name from the application — the jar or Spring Boot application name, `package.json`, the entry assembly, or the Rack application class; set it explicitly whenever the derived name is not the service's name.

## The shipped declarative configuration

Each language package installs a declarative configuration file at `/etc/opentelemetry/<language>/otel-config.yaml`, and **the distribution reads it whenever `OTEL_CONFIG_FILE` is unset or empty**.
The file is the whole SDK configuration: it interpolates the variables below from the environment, and the SDK reads no other `OTEL_*` variable of its own.

| Variable | Interpolated by |
|----------|-----------------|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Every file |
| `OTEL_EXPORTER_OTLP_HEADERS` | Every file |
| `OTEL_EXPORTER_OTLP_COMPRESSION` | Every file |
| `OTEL_RESOURCE_ATTRIBUTES` | Every file |
| `OTEL_METRIC_EXPORT_INTERVAL`, `OTEL_METRIC_EXPORT_TIMEOUT` | Java, Node.js, .NET, Python; write them as milliseconds without a unit |

`OTEL_SERVICE_NAME` keeps working through the service-name detector every file lists.

These variables have **no effect** under the shipped file:

| Variable | Edit instead |
|----------|--------------|
| `OTEL_EXPORTER_OTLP_PROTOCOL` | The exporters: every file exports over `otlp_http` and appends `/v1/<signal>` to the endpoint |
| `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` and the other per-signal endpoints | The `endpoint` of that signal's exporter |
| `OTEL_TRACES_SAMPLER`, `OTEL_TRACES_SAMPLER_ARG` | `tracer_provider.sampler` |
| `OTEL_PROPAGATORS` | The `propagator` list |
| `OTEL_SDK_DISABLED` | Use `DASH0_DISABLE=true` |

**Point the endpoint at an OTLP/HTTP port.**
A Collector's OTLP/gRPC port 4317 receives HTTP requests it cannot parse, and the services report nothing.

### Sampling

The Java and Python files pin `always_on`.
The Node.js, .NET, and Ruby files declare no sampler, so their SDKs fall back to `parentbased_always_on` and drop every trace whose inbound `traceparent` carries an unsampled flag.
To apply the `always_on` sampler the skill prescribes (see [SDK sampling](../spans.md#sampling)), add it under `tracer_provider` in each of those files:

<!-- eval:skip -->
```yaml
# /etc/opentelemetry/nodejs/otel-config.yaml (excerpt)
tracer_provider:
  sampler:
    always_on: {}
  processors:
    # unchanged
```

The files are conffiles, so the package manager keeps the edit on upgrade.
In an image build, apply the edit right after installing the package:

```dockerfile
RUN sed -i 's/^tracer_provider:$/tracer_provider:\n  sampler:\n    always_on: {}/' /etc/opentelemetry/nodejs/otel-config.yaml
```

### Using a configuration file of your own

Set `OTEL_CONFIG_FILE` in the environment of the 1 service the file is written for, never in `default_env.conf`.
Start from a copy of the shipped file for that language, and keep its `${OTEL_*}` interpolations, its resource detectors, and its `attributes_list` line; a file that drops `attributes_list` also drops `OTEL_RESOURCE_ATTRIBUTES` and the `dash0.package.*` attributes.
The detector names differ by language: never copy a `dash0_*` detector into the Java file, because the Java agent does not know it and does not start, while the JVM runs uninstrumented and exits zero.

## The `DASH0_*` variables

| Variable | Where | Effect |
|----------|-------|--------|
| `DASH0_DISABLE` | A service's environment | `true` leaves that service uninstrumented without uninstalling anything; no other setting overrides it |
| `DASH0_OTEL_COLLECTOR_BASE_URL` | `default_env.conf` | The endpoint when `OTEL_EXPORTER_OTLP_ENDPOINT` is unset or empty |

The `DASH0_*` variables in `default_env.conf` reach the processes only through `dash0-injector`; the upstream `opentelemetry-injector` forwards only `OTEL_*` variables.
Prefer `OTEL_EXPORTER_OTLP_ENDPOINT` over `DASH0_OTEL_COLLECTOR_BASE_URL`.

## Runtime-specific behavior

| Runtime | How the injector loads it | Where it reports why it did not instrument |
|---------|---------------------------|-------------------------------------------|
| Java | `-javaagent:` in `JAVA_TOOL_OPTIONS` | Standard error; a configuration file it cannot build logs `OpenTelemetry Javaagent failed to start` and the JVM runs uninstrumented |
| Node.js | `--require` in `NODE_OPTIONS` | A standard error line starting `[Dash0 OpenTelemetry Distribution]` |
| .NET | The CoreCLR profiler variables | Log files in `/var/log/opentelemetry/dotnet/`, not standard error |
| Python | `/usr/lib/opentelemetry/python/glibc` on `PYTHONPATH` | A JSON line on standard error saying `cannot auto-instrument Python process` |
| Ruby | `-r` in `RUBYOPT` | A standard error line starting `[Dash0 OpenTelemetry Distribution]` |

The distributions stand down when the application already carries OpenTelemetry: Node.js and Ruby when the SDK is already loaded, .NET when `deps.json` references OpenTelemetry packages, and Python when an `opentelemetry-*` or `dash0-*` distribution other than the API and the semantic conventions is installed.
The Python distribution also stands down when a package the application requires conflicts with a version the bundle ships, including general-purpose packages such as `wrapt`, `psutil`, and `packaging`; `/usr/lib/opentelemetry/python/glibc/all-dependencies.txt` lists the bundled versions.

### Ruby applications on plain Rack

The Ruby distribution instruments Rails and Sinatra request handling with no code change, but a plain Rack application — a `config.ru` whose `run` target is the application's own class — has no framework that inserts the Rack middleware, so it produces no SERVER spans.
Insert the middleware in `config.ru` before the `run` line, guarded so the application still starts on a host without the package:

```ruby
# config.ru (end of file)
if defined?(OpenTelemetry::Instrumentation::Rack::Instrumentation)
  use(*OpenTelemetry::Instrumentation::Rack::Instrumentation.instance.middleware_args)
end
run CheckoutApp.new
```

This is the only code change path B needs, and only for plain Rack.
Do not add OpenTelemetry gems to the `Gemfile`: the distribution brings its own, and an SDK the application loads first makes the distribution stand down.

## Resource attributes

Every process a Dash0 package instruments reports which package did it:

| Attribute | Value |
|-----------|-------|
| `dash0.package.name` | `dash0-<language>-autoinstrumentation`, for example `dash0-python-autoinstrumentation` |
| `dash0.package.version` | The installed package version, packaging revision included |
| `telemetry.distro.name` | The Dash0 distribution, for example `dash0-java` |

Filter on `dash0.package.name` to confirm that telemetry came from the packages rather than from instrumentation inside the application.

## Replacing the upstream packages

Each Dash0 package conflicts with and replaces its upstream counterpart, so installing `dash0-java-autoinstrumentation` removes `opentelemetry-java-autoinstrumentation`.

**On RPM hosts, remove the upstream injector before installing the Dash0 one.**
dnf swaps the two in 1 transaction that succeeds but leaves `/etc/ld.so.preload` without an injector entry, so nothing is instrumented:

```sh
sudo dnf remove -y opentelemetry-injector && sudo dnf install -y dash0-injector
```

To repair a host where it already happened, run `sudo dnf reinstall -y dash0-injector`; it is safe at any time.
DEB hosts are not affected.

An edited upstream `otel-config.yaml` at the same path is kept, and the Dash0 file is written beside it as `otel-config.yaml.dpkg-dist` or `otel-config.yaml.rpmnew`.
On DEB hosts dpkg then asks which file to keep, a prompt `DEBIAN_FRONTEND=noninteractive` does not answer: pass `-o Dpkg::Options::=--force-confnew` to `apt-get install` to take the Dash0 file in an unattended install.

## Anti-patterns

- **Pointing `OTEL_EXPORTER_OTLP_ENDPOINT` at an OTLP/gRPC endpoint.**
  The shipped files export over OTLP/HTTP only and ignore `OTEL_EXPORTER_OTLP_PROTOCOL`.
- **Setting `OTEL_TRACES_SAMPLER`, `OTEL_PROPAGATORS`, or `OTEL_SDK_DISABLED` and expecting an effect.**
  The shipped declarative configuration file ignores them; edit the file, or use `DASH0_DISABLE`.
- **Copying the endpoint with a trailing slash or a `/v1/traces` path.**
  The files append `/v1/<signal>` to the endpoint as written.
- **Keeping `dash0_*` detectors in a file that a Java service or an upstream agent reads.**
  An unknown detector stops the Java agent and the upstream SDKs from starting.
- **Instrumenting a plain Rack application without the Rack middleware.**
  Only CLIENT and INTERNAL spans arrive; add the guarded `use` line to `config.ru`.
- **Swapping the injector on an RPM host in 1 dnf transaction.**
  Remove `opentelemetry-injector` first, or reinstall `dash0-injector` afterwards.
- **Putting a token with more than ingest permissions in `default_env.conf`.**
  Every user that runs an instrumented process can read the file.

## References

- [Linux system packages](./linux-packages.md)
- [Linux with the upstream OpenTelemetry packages](./linux-packages-opentelemetry.md)
- [dash0hq/dash0-packages](https://github.com/dash0hq/dash0-packages)
- [Dash0 Linux packages documentation](https://www.dash0.com/docs/dash0/opentelemetry/linux-packages/overview)
- [Dash0 OpenTelemetry distributions](https://www.dash0.com/docs/dash0/opentelemetry/distributions/java/overview)
