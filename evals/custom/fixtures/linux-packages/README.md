# Linux system package fixtures

These fixtures back the Linux system package scenarios in `evals/custom/scenarios/linux_packages.go`.
Each scenario treats the final stage of a fixture's Dockerfile as the Linux host the service runs on, and the agent instruments the service by installing the upstream OpenTelemetry or the Dash0 system packages into it, without changing the application.

The Java, Python, and Ruby scenarios reuse `java-service`, `python-service`, and `ruby-service`, whose base images are already Debian or Ubuntu.
The 2 fixtures here exist because the plain service fixtures cannot host the packages:

| Fixture | Application | Why it differs from the service fixture |
| --- | --- | --- |
| `nodejs-host` | `nodejs-service`, unchanged | `node:22-bookworm-slim` instead of `node:22-alpine`: the packages exist only for glibc distributions |
| `dotnet-host` | `dotnet-service`, retargeted to `net10.0` | The upstream .NET package instruments only .NET 10 and newer |
